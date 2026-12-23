package may

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

const CoTuongLua = true

// XinMoTuongLua chạy lại chính chương trình với quyền quản trị, chỉ để đặt luật tường lửa. Windows hỏi người dùng trước.
func XinMoTuongLua() error {
	tep, err := os.Executable()
	if err != nil {
		return err
	}
	chu := func(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
	return windows.ShellExecute(0, chu("runas"), chu(tep), chu("-mo-tuong-lua"), nil, windows.SW_HIDE)
}

// MoTuongLua đặt luật. Chỉ có tác dụng khi chạy bằng quyền quản trị.
func MoTuongLua() error {
	tep, err := os.Executable()
	if err != nil {
		return err
	}
	he, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	for i, l := range lenhTuongLua(tep) {
		c := exec.Command(filepath.Join(he, "netsh.exe"), l...)
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := c.Run(); err != nil && i > 0 { // chưa có luật cũ để gỡ thì netsh cũng báo lỗi
			return err
		}
	}
	return nil
}
