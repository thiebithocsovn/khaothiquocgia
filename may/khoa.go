package may

import (
	"errors"
	"os"
	"path/filepath"
)

const tepKhoa = "dang-chay.khoa"

// KhoaThuMuc không cho hai bản chương trình cùng dùng một thư mục dữ liệu.
func KhoaThuMuc(d string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(d, tepKhoa), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if giuKhoa(f) != nil {
		f.Close()
		return nil, errors.New("chương trình đang chạy sẵn trong một cửa sổ khác")
	}
	return f, nil
}

// DangDung cho biết có chương trình nào đang chạy trên thư mục dữ liệu này không. Không ghi gì vào thư mục đó.
func DangDung(d string) bool {
	f, err := os.OpenFile(filepath.Join(d, tepKhoa), os.O_RDWR, 0)
	if err != nil {
		return false // chưa chạy bao giờ, hoặc nằm trên đĩa chỉ đọc
	}
	defer f.Close()
	return giuKhoa(f) != nil
}
