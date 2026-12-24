package may

import "golang.org/x/sys/windows"

// MoThuMuc mở một thư mục bằng File Explorer trên máy đang chạy chương trình. Gọi thẳng bản Unicode của Windows để
// đường dẫn có dấu tiếng Việt không bị hỏng.
func MoThuMuc(d string) error {
	p, err := windows.UTF16PtrFromString(d)
	if err != nil {
		return err
	}
	lenh, _ := windows.UTF16PtrFromString("explore")
	return windows.ShellExecute(0, lenh, p, nil, nil, windows.SW_SHOWNORMAL)
}
