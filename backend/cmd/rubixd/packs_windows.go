package main

import (
	"path/filepath"

	"golang.org/x/sys/windows"
)

// machinePacks asks Windows where ProgramData is. The environment variable of
// that name could have been changed by whoever starts Rubix.
func machinePacks() string {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Rubix", "packs")
}
