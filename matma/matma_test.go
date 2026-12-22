package matma

import (
	"bytes"
	"strings"
	"testing"
)

func TestMaMoDocDuocQuaDienThoai(t *testing.T) {
	m := TaoMa()
	if len(m) != 24 || strings.Count(m, " ") != 4 {
		t.Fatalf("mã %q cần 5 nhóm 4 chữ số", m)
	}
	if _, err := DocMa(m); err != nil {
		t.Fatal(err)
	}
	if a, _ := DocMa(m); a != strings.ReplaceAll(m, " ", "") {
		t.Fatal("phải bỏ khoảng trắng")
	}
	if m == TaoMa() {
		t.Fatal("hai mã trùng nhau")
	}
}

// Gõ sai một chữ số hoặc đảo hai chữ số liền nhau phải bị phát hiện ngay.
func TestMaGoSaiBiPhatHien(t *testing.T) {
	m, _ := DocMa(TaoMa())
	for i := range m {
		b := []byte(m)
		b[i] = '0' + (b[i]-'0'+3)%10
		if _, err := DocMa(string(b)); err == nil {
			t.Fatalf("sai chữ số thứ %d mà không báo", i+1)
		}
		if i > 0 && m[i] != m[i-1] {
			b = []byte(m)
			b[i], b[i-1] = b[i-1], b[i]
			if _, err := DocMa(string(b)); err == nil {
				t.Fatalf("đảo chữ số %d và %d mà không báo", i, i+1)
			}
		}
	}
	if _, err := DocMa("1234"); err == nil {
		t.Fatal("mã thiếu chữ số phải báo lỗi")
	}
}

func TestNiemPhong(t *testing.T) {
	k := NgauNhien(32)
	kin := NiemPhong(k, []byte("đề thi"), "de:101")
	if bytes.Contains(kin, []byte("đề thi")) {
		t.Fatal("lộ nội dung")
	}
	if r, err := MoNiemPhong(k, kin, "de:101"); err != nil || string(r) != "đề thi" {
		t.Fatal(err)
	}
	if _, err := MoNiemPhong(k, kin, "de:102"); err == nil {
		t.Fatal("đổi nhãn mà vẫn mở được")
	}
	if _, err := MoNiemPhong(NgauNhien(32), kin, "de:101"); err == nil {
		t.Fatal("sai khóa mà vẫn mở được")
	}
	kin[len(kin)-1] ^= 1
	if _, err := MoNiemPhong(k, kin, "de:101"); err == nil {
		t.Fatal("bị sửa mà vẫn mở được")
	}
	if _, err := MoNiemPhong(k, []byte("ngắn"), "x"); err == nil {
		t.Fatal("dữ liệu cụt phải báo lỗi")
	}
}

func TestMatKhau(t *testing.T) {
	h := BamMatKhau("mậtkhẩu dài")
	if !DungMatKhau(h, "mậtkhẩu dài") || DungMatKhau(h, "khác") || DungMatKhau("", "") {
		t.Fatal("so mật khẩu sai")
	}
}
