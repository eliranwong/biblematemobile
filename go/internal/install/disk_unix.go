//go:build !windows

package install

import (
	"os"
	"path/filepath"
	"syscall"
)

func existingDir(dir string) string {
	for dir != "" {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "/"
}

func diskFreeBytes(dir string) int64 {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(existingDir(dir), &stat); err != nil {
		return 0
	}
	return int64(stat.Bavail) * int64(stat.Bsize)
}
