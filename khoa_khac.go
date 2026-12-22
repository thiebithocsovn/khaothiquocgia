//go:build !windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// khoaThuMuc không cho hai bản chương trình cùng dùng một thư mục dữ liệu.
func khoaThuMuc(d string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(d, "dang-chay.khoa"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		return nil, errors.New("chương trình đang chạy sẵn trong một cửa sổ khác")
	}
	return f, nil
}
