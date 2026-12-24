package may

import (
	"os"

	"golang.org/x/sys/windows"
)

func giuKhoa(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, new(windows.Overlapped))
}

// ODia liệt kê ổ cứng và USB đang cắm. Bỏ ổ mạng, vì ổ mạng đang mất kết nối làm chương trình đứng chờ.
func ODia() (ds []string) {
	co, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	for i := range 26 {
		if co&(1<<i) == 0 {
			continue
		}
		d := string(rune('A'+i)) + `:\`
		p, err := windows.UTF16PtrFromString(d)
		if err != nil {
			continue
		}
		if k := windows.GetDriveType(p); k == windows.DRIVE_FIXED || k == windows.DRIVE_REMOVABLE {
			ds = append(ds, d)
		}
	}
	return
}
