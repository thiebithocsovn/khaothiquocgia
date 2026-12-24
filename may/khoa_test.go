package may

import (
	"os"
	"testing"
)

func TestBietThuMucDangDung(t *testing.T) {
	d := t.TempDir()
	if DangDung(d) {
		t.Error("thư mục chưa ai dùng")
	}
	if ds, _ := os.ReadDir(d); len(ds) != 0 {
		t.Error("chỉ hỏi mà đã ghi vào thư mục:", ds)
	}
	k, err := KhoaThuMuc(d)
	if err != nil {
		t.Fatal(err)
	}
	if !DangDung(d) {
		t.Error("đang có chương trình chạy mà không biết")
	}
	if _, err := KhoaThuMuc(d); err == nil {
		t.Error("hai bản cùng dùng một thư mục")
	}
	k.Close()
	if DangDung(d) {
		t.Error("đã tắt mà vẫn báo đang dùng")
	}
}
