package main

import (
	"fmt"
	"os"

	"claude-patch/patches"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: claude-patch <apply|revert|list|verify>\n")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "apply":
		cmdApply()
	case "revert":
		cmdRevert()
	case "list":
		cmdList()
	case "verify":
		cmdVerify()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		fmt.Fprintf(os.Stderr, "usage: claude-patch <apply|revert|list|verify>\n")
		os.Exit(1)
	}
}

func cmdApply() {
	binaryPath, err := discoverBinary()
	if err != nil {
		fatal(err)
	}
	fmt.Printf("binary: %s\n", binaryPath)

	data, err := os.ReadFile(binaryPath)
	if err != nil {
		fatal(err)
	}

	// Find all patch sites before making any changes.
	type pending struct {
		name string
		site patches.PatchSite
	}
	var toApply []pending
	for _, p := range patches.All {
		sites, err := p.Find(data)
		if err != nil {
			fmt.Printf("  [WARN] %s: %v\n", p.Name, err)
			continue
		}
		for _, site := range sites {
			switch checkSite(data, site) {
			case statusApplied:
				fmt.Printf("  [skip] %s (already applied, offset %d)\n", p.Name, site.Offset)
			case statusCanApply:
				toApply = append(toApply, pending{p.Name, site})
			case statusUnknown:
				fmt.Printf("  [WARN] %s: unexpected bytes at offset %d\n", p.Name, site.Offset)
			}
		}
	}

	if len(toApply) == 0 {
		fmt.Println("no patches to apply")
		return
	}

	// Backup before modifying.
	if err := createBackup(binaryPath); err != nil {
		fatal(err)
	}
	fmt.Printf("backup: %s\n", backupPath(binaryPath))

	for _, p := range toApply {
		applySite(data, p.site)
		fmt.Printf("  [ok]   %s (offset %d)\n", p.name, p.site.Offset)
	}

	info, err := os.Stat(binaryPath)
	if err != nil {
		fatal(err)
	}
	if err := atomicWrite(binaryPath, data, info.Mode()); err != nil {
		fatal(err)
	}
	fmt.Printf("applied %d patch site(s)\n", len(toApply))
}

func cmdRevert() {
	binaryPath, err := discoverBinary()
	if err != nil {
		fatal(err)
	}
	fmt.Printf("binary: %s\n", binaryPath)

	if err := restoreBackup(binaryPath); err != nil {
		fatal(err)
	}
	fmt.Println("reverted to backup")
}

func cmdList() {
	for _, p := range patches.All {
		fmt.Printf("  %-20s %s\n", p.Name, p.Description)
	}
}

func cmdVerify() {
	binaryPath, err := discoverBinary()
	if err != nil {
		fatal(err)
	}
	fmt.Printf("binary: %s\n", binaryPath)

	data, err := os.ReadFile(binaryPath)
	if err != nil {
		fatal(err)
	}

	for _, p := range patches.All {
		sites, err := p.Find(data)
		if err != nil {
			fmt.Printf("  [error]       %s: %v\n", p.Name, err)
			continue
		}
		for _, site := range sites {
			switch checkSite(data, site) {
			case statusApplied:
				fmt.Printf("  [applied]     %s (offset %d)\n", p.Name, site.Offset)
			case statusCanApply:
				fmt.Printf("  [not applied] %s (offset %d)\n", p.Name, site.Offset)
			case statusUnknown:
				fmt.Printf("  [unknown]     %s (unexpected bytes at offset %d)\n", p.Name, site.Offset)
			}
		}
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "error: %s\n", err)
	os.Exit(1)
}
