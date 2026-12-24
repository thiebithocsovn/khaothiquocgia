//go:build !windows

package may

import (
	"os/exec"
	"runtime"
)

// MoThuMuc mở một thư mục trên máy đang chạy chương trình.
func MoThuMuc(d string) error {
	lenh := "xdg-open"
	if runtime.GOOS == "darwin" {
		lenh = "open"
	}
	return exec.Command(lenh, d).Start()
}
