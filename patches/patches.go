package patches

// PatchSite is a targeted replacement at a specific offset.
type PatchSite struct {
	Offset  int
	Search  []byte // expected original bytes at offset
	Replace []byte // replacement bytes (must be same length)
}

// PatchDef describes how to locate and apply a binary patch.
type PatchDef struct {
	Name        string
	Description string
	// Find examines the binary and returns the patch sites.
	// Must work on both patched and unpatched binaries.
	Find func(data []byte) ([]PatchSite, error)
}

// All contains every registered patch.
var All []PatchDef

func register(p PatchDef) {
	All = append(All, p)
}
