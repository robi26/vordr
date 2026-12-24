//go:build !linux

package target

import "io/fs"

// unlinked: synology-dsm-files reads a NAS from a Linux container; elsewhere no file is mounted by itself.
func unlinked(fs.FileInfo) bool { return false }
