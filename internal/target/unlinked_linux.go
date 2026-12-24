package target

import (
	"io/fs"
	"syscall"
)

// unlinked reports whether a file no longer has a name in its file system. A path only finds such a file through a
// mount of the file itself: the host replaced or removed it, and the mount keeps the old one (ADR-0271).
func unlinked(fi fs.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Nlink == 0
}
