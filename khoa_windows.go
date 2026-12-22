package main

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// khoaThuMuc không cho hai bản chương trình cùng dùng một thư mục dữ liệu.
func khoaThuMuc(d string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(d, "dang-chay.khoa"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, new(windows.Overlapped)) != nil {
		f.Close()
		return nil, errors.New("chương trình đang chạy sẵn trong một cửa sổ khác")
	}
	return f, nil
}
