# claude-patch

Reusable binary patcher for Claude Code. Reapply patches after `claude update` overwrites the binary.

Patches locate their targets dynamically using stable API-level names (like `verbose`, `content`) rather than fragile minified variable names, so they survive across versions.

## Build & Install

```bash
cd ~/Code/claude-patch
go build -o claude-patch .
# optionally:
cp claude-patch ~/.local/bin/
```

## Usage

```bash
# List all registered patches
claude-patch list

# Apply all patches (creates .bak backup first)
claude-patch apply

# Verify which patches are applied
claude-patch verify

# Revert to backup (undo all patches)
claude-patch revert
```

## Included Patches

| Name | Description |
|------|-------------|
| `full-output` | Show full tool output instead of truncating to 3 lines |

## Adding a New Patch

1. Create a new file in `patches/`, e.g. `patches/my_patch.go`
2. Register the patch with a `Find` function in `init()`:

```go
package patches

func init() {
	register(PatchDef{
		Name:        "my-patch",
		Description: "What this patch does",
		Find:        findMyPatch,
	})
}

func findMyPatch(data []byte) ([]PatchSite, error) {
	// Use stable landmarks (API names, keywords) to locate the patch site.
	// Return PatchSite with exact Offset, Search (original), Replace (patched).
	// Search and Replace must be the same length.
}
```

3. Rebuild: `go build -o claude-patch .`
