package trungtam

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
)

func moTam(t *testing.T) (*TrungTam, string) {
	t.Helper()
	f := filepath.Join(t.TempDir(), "tt.db")
	tt, err := Mo(f)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tt.Dong)
	return tt, f
}

func (t2 *TrungTam) taoThu(t *testing.T, ten, chu string) string {
	t.Helper()
	id, err := t2.TaoKy(KyThi{Ten: ten, Chu: chu, Mon: "Toán 9", GioDuKien: time.Now(), ThoiLuong: 5400, SoMaDe: 4, MaDeDau: 101})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestNhapKyThiTuMayCu(t *testing.T) {
	cu, tep := moTam(t)
	moi, _ := moTam(t)
	a, b := cu.taoThu(t, "Kỳ A", "gv1"), cu.taoThu(t, "Kỳ B", "ai-do")
	if _, err := cu.NhapCauHoi(a, bytes.NewReader(excel.MauCauHoi())); err != nil {
		t.Fatal(err)
	}
	if err := cu.ThemLop(a, lopMau("6A", 3), false); err != nil {
		t.Fatal(err)
	}
	if err := cu.Tron(a); err != nil {
		t.Fatal(err)
	}
	co := moi.taoThu(t, "Kỳ đang có", "qt")
	cu.Dong()
	doi := func(id string) string {
		if id == "gv1" {
			return "gv-moi"
		}
		return "qt"
	}
	n, err := moi.NhapTu(tep, doi, nil, nil)
	if err != nil || len(n) != 2 {
		t.Fatal(n, err)
	}
	ds, _ := moi.CacKy(nil)
	if len(ds) != 3 || !slices.ContainsFunc(ds, func(k MucKy) bool { return k.ID == co }) {
		t.Fatalf("%+v", ds)
	}
	k, err := moi.Ky(a)
	if err != nil || k.Chu != "gv-moi" || k.SoCau == 0 || !k.DaTron || len(k.Truong) != 1 || k.Truong[0].SoEm != 3 {
		t.Fatalf("%+v %v", k, err)
	}
	if c, err := moi.Ma(a); err != nil || c.MoDe == "" || c.DapAn == "" {
		t.Fatal(c, err)
	}
	if s, _ := moi.Chu(b); s != "qt" {
		t.Error("đề không rõ chủ:", s)
	}
	// Nhập lại lần nữa không sinh thêm và không đè lên phần đã sửa ở máy này.
	if _, err := moi.SuaMot(a, func(k *KyThi) error { k.Ten = "Đã sửa"; return nil }); err != nil {
		t.Fatal(err)
	}
	if n, err := moi.NhapTu(tep, doi, nil, nil); err != nil || len(n) != 0 {
		t.Fatal(n, err)
	}
	if k, _ := moi.Ky(a); k.Ten != "Đã sửa" {
		t.Error("nhập lại làm mất phần sửa:", k.Ten)
	}
	// Trừ khi nơi gọi cho phép thay: máy cũ đã thi, còn ở đây mới là bản nháp chép từ trước.
	if n, err := moi.NhapTu(tep, doi, func(id string) bool { return id == a }, nil); err != nil || !slices.Equal(n, []string{a}) {
		t.Fatal(n, err)
	}
	if k, _ := moi.Ky(a); k.Ten != "Kỳ A" || k.Truong[0].SoEm != 3 {
		t.Errorf("%+v", k)
	}
}

// File của bản trước chưa có vài cột: vẫn nhập được, đề cũ thuộc về người đang nhập.
func TestNhapFileCuaBanTruoc(t *testing.T) {
	cu, tep := moTam(t)
	moi, _ := moTam(t)
	id := cu.taoThu(t, "Kỳ cũ", "")
	for _, c := range []string{"chu", "cai_dat", "ban"} {
		if _, err := cu.db.Exec("ALTER TABLE ky_thi DROP COLUMN " + c); err != nil {
			t.Fatal(err)
		}
	}
	cu.Dong()
	if n, err := moi.NhapTu(tep, func(string) string { return "qt" }, nil, nil); err != nil || len(n) != 1 {
		t.Fatal(n, err)
	}
	if k, err := moi.Ky(id); err != nil || k.Ten != "Kỳ cũ" || k.Chu != "qt" {
		t.Fatalf("%+v %v", k, err)
	}
}

// Thêm cột mới vào bảng mà quên chép khi nhập thì ca cũ mất dữ liệu mà không ai biết.
func TestNhapDuMoiCot(t *testing.T) {
	tt, _ := moTam(t)
	for _, b := range cotNhap {
		r, err := tt.db.Query("SELECT name FROM pragma_table_info(?)", b.bang)
		if err != nil {
			t.Fatal(err)
		}
		co := strings.Split(b.cot, ", ")
		n := 0
		for r.Next() {
			var s string
			r.Scan(&s)
			if n++; !slices.Contains(co, s) {
				t.Errorf("bảng %s có cột %s mà không được chép", b.bang, s)
			}
		}
		if n != len(co) {
			t.Errorf("bảng %s có %d cột, chép %d", b.bang, n, len(co))
		}
	}
}
