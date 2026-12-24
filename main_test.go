package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/may"
)

func TestNoiDuLieu(t *testing.T) {
	cucBo := t.TempDir()
	tao := func(ten string) string {
		d := t.TempDir()
		if ten != "" {
			if err := os.Mkdir(filepath.Join(d, ten), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		return d
	}
	// Tải thẳng file .exe về rồi mở: dữ liệu nằm một chỗ cố định, mở file từ đâu cũng gặp lại.
	muon := filepath.Join(cucBo, "KhaoThi", "KhaoThi-DuLieu")
	if a, b := noiDuLieu(tao(""), cucBo), noiDuLieu(tao(""), cucBo); a != muon || b != muon {
		t.Fatal(a, b)
	}
	// Bản đang dùng từ trước, hoặc bản giải nén từ .zip: giữ dữ liệu cạnh chương trình như cũ.
	for _, ten := range []string{"KhaoThi-DuLieu", "HUONG-DAN.txt"} {
		d := tao(ten)
		if a := noiDuLieu(d, cucBo); a != filepath.Join(d, "KhaoThi-DuLieu") {
			t.Fatal(ten, a)
		}
	}
	// Hệ điều hành khác: cạnh chương trình.
	d := tao("")
	if a := noiDuLieu(d, ""); a != filepath.Join(d, "KhaoThi-DuLieu") {
		t.Fatal(a)
	}
}

// Đóng chương trình rồi mở lại ngay: bản cũ còn đang tắt thì bản mới phải chờ, không được tưởng là đang chạy sẵn mà thoát.
func TestGiuThuMucChoBanCuTat(t *testing.T) {
	d := t.TempDir()
	cu, err := may.KhoaThuMuc(d)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(d, tepDiaChi), []byte("http://localhost:1/may-chu"), 0o600) // không còn ai trả lời
	time.AfterFunc(700*time.Millisecond, func() { cu.Close() })
	k, trang, err := giuThuMuc(d, 5*time.Second)
	if err != nil || trang != "" || k == nil {
		t.Fatal(k, trang, err)
	}
	k.Close()
}

// Lỡ mở lần hai khi máy chủ đang chạy tốt: trả về trang của bản đang chạy, không chờ.
func TestGiuThuMucDangChay(t *testing.T) {
	d := t.TempDir()
	cu, err := may.KhoaThuMuc(d)
	if err != nil {
		t.Fatal(err)
	}
	defer cu.Close()
	may := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/toi" {
			w.WriteHeader(404)
		}
	}))
	defer may.Close()
	muon := strings.Replace(may.URL, "127.0.0.1", "localhost", 1) + "/may-chu"
	os.WriteFile(filepath.Join(d, tepDiaChi), []byte(muon), 0o600)
	luc := time.Now()
	if k, trang, err := giuThuMuc(d, 5*time.Second); k != nil || trang != muon || err != nil || time.Since(luc) > 2*time.Second {
		t.Fatal(k, trang, err)
	}
	// Bị giữ mãi mà không có máy chủ nào trả lời thì báo lỗi, không chờ vô hạn.
	may.Close()
	if k, _, err := giuThuMuc(d, 600*time.Millisecond); k != nil || err == nil {
		t.Fatal("phải báo lỗi")
	}
}
