package trungtam

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

func moThu(t *testing.T) *TrungTam {
	tt, err := Mo(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tt.Dong)
	return tt
}

func kyThu(t *testing.T, tt *TrungTam) string {
	id, err := tt.TaoKy(KyThi{Ten: "Kỳ thi mới", GioDuKien: time.Now(), ThoiLuong: 2700, SoMaDe: 4, MaDeDau: 101, CaiDat: CaiDat{LoaiHinh: TaiTruong, Thang10: true}})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func cauTN(nd string) CauHoi {
	return CauHoi{Loai: TracNghiem, NoiDung: nd, PhuongAn: []LuaChon{{NoiDung: "1"}, {NoiDung: "2"}}, DapAn: "A", Diem: 0.25}
}

// Nhiều cửa sổ cùng sửa, mỗi nơi một trường: không trường nào bị mất, và mỗi lần sửa tăng đúng một phiên bản.
func TestHaiCuaSoSuaHaiTruong(t *testing.T) {
	tt := moThu(t)
	id := kyThu(t, tt)
	var g sync.WaitGroup
	viec := []func(k *KyThi) error{
		func(k *KyThi) error { k.Ten = "Kiểm tra học kỳ"; return nil },
		func(k *KyThi) error { k.Mon = "Toán 8"; return nil },
		func(k *KyThi) error { k.ThoiLuong = 3600; return nil },
		func(k *KyThi) error { k.CaiDat.LamTron = true; return nil },
		func(k *KyThi) error { k.CaiDat.Phieu.GiamThi = "Nguyễn Văn A"; return nil },
		func(k *KyThi) error { k.CaiDat.Phieu.TuIn = true; return nil },
	}
	for _, f := range viec {
		g.Go(func() {
			if m, err := tt.SuaMot(id, f); err != nil || m == KhongDoi {
				t.Error(m, err)
			}
		})
	}
	g.Wait()
	k, err := tt.Ky(id)
	if err != nil {
		t.Fatal(err)
	}
	if k.Ten != "Kiểm tra học kỳ" || k.Mon != "Toán 8" || k.ThoiLuong != 3600 || !k.CaiDat.LamTron || k.CaiDat.Phieu.GiamThi != "Nguyễn Văn A" || !k.CaiDat.Phieu.TuIn || !k.CaiDat.Thang10 {
		t.Fatalf("mất trường: %+v", k)
	}
	if k.Ban != int64(len(viec)) {
		t.Errorf("phiên bản %d", k.Ban)
	}
	if m, _ := tt.SuaMot(id, func(k *KyThi) error { k.Mon = "Toán 8"; return nil }); m != KhongDoi {
		t.Error("ghi lại y nguyên không được tính là thay đổi")
	}
	if m, _ := tt.SuaMot(id, func(k *KyThi) error { k.CaiDat.Phieu.InDapAn = true; return nil }); m != DoiPhieu {
		t.Error("đổi phiếu không được tính là đổi đề")
	}
	if _, err := tt.SuaMot(id, func(k *KyThi) error { k.ThoiLuong = 0; return nil }); err == nil {
		t.Error("nhận thời gian 0 phút")
	}
}

func TestSoanTungCau(t *testing.T) {
	tt := moThu(t)
	id := kyThu(t, tt)
	var ma []string
	for _, x := range []string{"một", "hai", "ba"} {
		c, err := tt.LuuCau(id, cauTN(x+"<script>x</script>"), false)
		if err != nil {
			t.Fatal(err)
		}
		ma = append(ma, c.ID)
	}
	ds, _ := tt.CauHoi(id)
	if len(ds) != 3 || ds[0].NoiDung != "mộtx" || ds[2].So != 3 {
		t.Fatalf("%+v", ds)
	}
	// Hai cửa sổ cùng mở câu 1.
	a, b := ds[0], ds[0]
	a.NoiDung, b.NoiDung = "sửa ở localhost", "sửa ở GitHub"
	if _, err := tt.LuuCau(id, a, false); err != nil {
		t.Fatal(err)
	}
	if _, err := tt.LuuCau(id, b, false); !errors.Is(err, ErrCauDaSua) {
		t.Fatalf("ghi đè im lặng: %v", err)
	}
	if _, err := tt.LuuCau(id, b, true); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChuyenCau(id, ma[2], -1); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChepCau(id, ma[0]); err != nil {
		t.Fatal(err)
	}
	ds, _ = tt.CauHoi(id)
	var nd []string
	for i, c := range ds {
		nd = append(nd, c.NoiDung)
		if c.So != i+1 {
			t.Error("đánh số sai")
		}
	}
	if s := strings.Join(nd, ","); s != "sửa ở GitHub,sửa ở GitHub,bax,haix" {
		t.Error(s)
	}
	if err := tt.XoaCau(id, ma[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := tt.LuuCau(id, CauHoi{ID: ma[1], Lan: 1, Loai: TuLuan, NoiDung: "x", Diem: 1}, false); !errors.Is(err, ErrCauDaXoa) {
		t.Error(err)
	}
	for _, c := range []CauHoi{{Loai: TuLuan, NoiDung: "x", Diem: 0.3}, {Loai: TuLuan, NoiDung: "x"}, {Loai: "XX", Diem: 1}, {Loai: TuLuan, NoiDung: "x", Diem: 1, Anh: "https://a/b.png"}} {
		if _, err := tt.LuuCau(id, c, false); err == nil {
			t.Errorf("nhận câu sai %+v", c)
		}
	}
}

func TestSuaDeThiPhaiTronLai(t *testing.T) {
	tt := moThu(t)
	id, err := tt.TaoMau(8, "gv")
	if err != nil {
		t.Fatal(err)
	}
	if k, _ := tt.Ky(id); !k.DaTron || len(k.SanSang(time.Now(), "Trường")) != 0 {
		t.Fatalf("kỳ thi thử phải sẵn sàng ngay: %+v", k.SanSang(time.Now(), "Trường"))
	}
	if _, err := tt.SuaMot(id, func(k *KyThi) error { k.CaiDat.Phieu.GiamThi = "B"; return nil }); err != nil {
		t.Fatal(err)
	}
	if k, _ := tt.Ky(id); !k.DaTron {
		t.Error("đổi phiếu mà phải trộn lại")
	}
	if _, err := tt.LuuCau(id, cauTN("thêm"), false); err != nil {
		t.Fatal(err)
	}
	k, _ := tt.Ky(id)
	if k.DaTron {
		t.Error("thêm câu mà không phải trộn lại")
	}
	if s := k.SanSang(time.Now(), "Trường"); len(s) != 1 || s[0].Den != "tron" {
		t.Errorf("%+v", s)
	}
}

func TestSanSangCaMoi(t *testing.T) {
	tt := moThu(t)
	id := kyThu(t, tt)
	k, _ := tt.Ky(id)
	s := k.SanSang(time.Now(), "")
	if len(s) != 2 || s[0].Chu != "Kỳ thi chưa có câu hỏi." || s[0].Kieu != "loi" {
		t.Errorf("%+v", s)
	}
	k.CaiDat.Phieu = PhieuNop{TuIn: true, InDapAn: true}
	n := 0
	for _, x := range k.SanSang(time.Now(), "") {
		if x.Kieu == "canh" && x.Den == "phieu" {
			n++
		}
	}
	if n != 4 {
		t.Errorf("cần 4 cảnh báo về phiếu, có %d", n)
	}
}

// Mở file của bản 3.5.0: thêm cột, giữ đề, và câu cũ sửa được ngay.
func TestNangCapDuLieuCu(t *testing.T) {
	f := filepath.Join(t.TempDir(), "cu.db")
	tt, err := Mo(f)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := tt.TaoKy(KyThi{Ten: "Kỳ thi cũ", Mon: "Toán", GioDuKien: time.Now().Add(-1000 * time.Hour), ThoiLuong: 2700, SoMaDe: 2, MaDeDau: 101, Chu: "gv"})
	tt.NhapCauHoi(id, strings.NewReader(string(excel.MauCauHoi())))
	tt.Dong()
	db, _ := sql.Open("sqlite3", f)
	for _, q := range []string{"ALTER TABLE ky_thi DROP COLUMN cai_dat", "ALTER TABLE ky_thi DROP COLUMN ban",
		`UPDATE ky_thi SET cau_hoi=(SELECT json_group_array(json_remove(value,'$.id','$.lan')) FROM json_each(CAST(cau_hoi AS TEXT)))`} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	if tt, err = Mo(f); err != nil {
		t.Fatal(err)
	}
	defer tt.Dong()
	k, err := tt.Ky(id)
	if err != nil || k.SoCau != 10 || k.CaiDat != (CaiDat{}) || k.Chu != "gv" {
		t.Fatalf("%+v %v", k, err)
	}
	for _, x := range k.SanSang(time.Now(), "") {
		if x.Kieu == "canh" {
			t.Errorf("kỳ thi cũ không được hỏi thêm: %+v", x)
		}
	}
	ds, _ := tt.CauHoi(id)
	ds[3].NoiDung = "đã sửa"
	if _, err := tt.LuuCau(id, ds[3], false); err != nil {
		t.Fatal(err)
	}
	if ds, _ = tt.CauHoi(id); ds[3].NoiDung != "đã sửa" || ds[4].ID != "g5" {
		t.Errorf("%+v", ds[3])
	}
}

// Đề tạo từ các bản trước mang tên mặc định “Ca thi mới”, “Ca thi thử”: mở bằng bản này thì đổi sang “Kỳ thi”.
func TestDoiTenMacDinhCu(t *testing.T) {
	f := filepath.Join(t.TempDir(), "tt.db")
	tt, err := Mo(f)
	if err != nil {
		t.Fatal(err)
	}
	var id [2]string
	for i, ten := range []string{"Ca thi mới", "Ca thi tối thứ hai"} {
		if id[i], err = tt.TaoKy(KyThi{Ten: ten, Mon: "Toán", GioDuKien: time.Now(), ThoiLuong: 2700, SoMaDe: 1, MaDeDau: 101}); err != nil {
			t.Fatal(err)
		}
	}
	tt.Dong()
	if tt, err = Mo(f); err != nil {
		t.Fatal(err)
	}
	defer tt.Dong()
	for i, muon := range []string{"Kỳ thi mới", "Ca thi tối thứ hai"} {
		if k, err := tt.Ky(id[i]); err != nil || k.Ten != muon {
			t.Error(k.Ten, err)
		}
	}
}
