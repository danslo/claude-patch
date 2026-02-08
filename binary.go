package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const defaultSymlink = "/.local/bin/claude"

// discoverBinary resolves ~/.local/bin/claude to the real versioned binary.
func discoverBinary() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	link := filepath.Join(home, ".local", "bin", "claude")
	target, err := filepath.EvalSymlinks(link)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", link, err)
	}
	return target, nil
}

// backupPath returns the .bak path for a given binary path.
func backupPath(binaryPath string) string {
	return binaryPath + ".bak"
}

// createBackup copies the binary to .bak. Refuses if backup already exists.
func createBackup(binaryPath string) error {
	bak := backupPath(binaryPath)
	if _, err := os.Stat(bak); err == nil {
		return fmt.Errorf("backup already exists: %s (use 'revert' first or delete manually)", bak)
	}
	return copyFile(binaryPath, bak)
}

// atomicWrite writes data to a .tmp file then renames into place.
// This avoids ETXTBSY errors when the binary is running.
func atomicWrite(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("rename into place: %w", err)
	}
	return nil
}

func copyFile(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, info.Mode())
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

// restoreBackup copies .bak back to the original path and removes the backup.
func restoreBackup(binaryPath string) error {
	bak := backupPath(binaryPath)
	if _, err := os.Stat(bak); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no backup found: %s", bak)
	}

	data, err := os.ReadFile(bak)
	if err != nil {
		return fmt.Errorf("read backup: %w", err)
	}

	info, err := os.Stat(binaryPath)
	if err != nil {
		return fmt.Errorf("stat binary: %w", err)
	}

	if err := atomicWrite(binaryPath, data, info.Mode()); err != nil {
		return fmt.Errorf("restore binary: %w", err)
	}

	if err := os.Remove(bak); err != nil {
		return fmt.Errorf("remove backup: %w", err)
	}
	return nil
}
