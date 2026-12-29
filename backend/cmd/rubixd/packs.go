package main

import (
	"os"
	"slices"
)

// institutionPacks are the folders of rule packs that are always on: the
// machine-wide one, which only an administrator can write to, then
// RUBIX_PACKS_DIR. The variable adds a folder and never takes the company's
// away, because anyone can set it.
func institutionPacks() []string {
	var dirs []string
	for _, d := range []string{machinePacks(), os.Getenv("RUBIX_PACKS_DIR")} {
		if d != "" && !slices.Contains(dirs, d) {
			dirs = append(dirs, d)
		}
	}
	return dirs
}
