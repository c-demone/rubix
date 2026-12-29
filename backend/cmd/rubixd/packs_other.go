//go:build !windows

package main

import "runtime"

func machinePacks() string {
	if runtime.GOOS == "darwin" {
		return "/Library/Application Support/Rubix/packs"
	}
	return "/etc/rubix/packs"
}
