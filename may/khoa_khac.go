//go:build !windows

package may

import (
	"os"
	"syscall"
)

func giuKhoa(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

// ODia chỉ có nghĩa trên Windows.
func ODia() []string { return nil }
