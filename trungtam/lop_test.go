package trungtam

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/goi"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// lopMau là danh sách một lớp, số báo danh 01, 02… như giáo viên thường đánh theo sổ điểm.
func lopMau(lop string, n int) (ds []ThiSinh) {
	for i := 1; i <= n; i++ {
		ds = append(ds, ThiSinh{SBD: fmt.Sprintf("%02d", i), HoTen: fmt.Sprintf("Em %s số %d", lop, i), Lop: lop})
	}
	return
}

func coCauHoi(t *testing.T) (*TrungTam, string) {
	t.Helper()
	tt, id := dung(t)
	if _, err := tt.NhapCauHoi(id, bytes.NewReader(excel.MauCauHoi())); err != nil {
		t.Fatal(err)
	}
	return tt, id
}

func tenLop(ds []LopThi) (r []string) {
	for _, x := range ds {
		r = append(r, fmt.Sprintf("%s:%d", x.Ten, x.SoEm))
	}
	return
}

func TestGanDeChoNhieuLop(t *testing.T) {
	tt, id := coCauHoi(t)
	if err := tt.ThemLop(id, lopMau("10A", 3), false); err != nil {
		t.Fatal(err)
	}
	k, _ := tt.Ky(id)
	if k.CaiDat.TheoLop || len(k.Truong) != 1 {
		t.Fatalf("mới có một lớp: %+v", k)
	}
	err := tt.ThemLop(id, lopMau("9 b", 2), false)
	var trung *TrungSBD
	if !errors.As(err, &trung) || !slices.Equal(trung.Lop, []string{"9 b"}) {
		t.Fatal("hai lớp cùng đánh số 01, 02 thì phải hỏi lại:", err)
	}
	if err := tt.ThemLop(id, lopMau("9 b", 2), true); err != nil {
		t.Fatal(err)
	}
	k, _ = tt.Ky(id)
	if !k.CaiDat.TheoLop || !slices.Equal(tenLop(k.Lop), []string{"9 b:2", "10A:3"}) || k.Truong[0].SoEm != 5 {
		t.Fatalf("%+v", k)
	}
	ts, _ := tt.ThiSinh(id, "", false)
	var sbd []string
	for _, s := range ts {
		sbd = append(sbd, s.SBD)
		if len(s.MaRieng) != 6 {
			t.Fatalf("%+v", s)
		}
	}
	if !slices.Equal(sbd, []string{"01", "02", "03", "9B01", "9B02"}) {
		t.Fatal(sbd)
	}
	if err := tt.ThemLop(id, lopMau("9B", 1), true); err == nil || !strings.Contains(err.Error(), "đã có") {
		t.Fatal("gán trùng lớp:", err)
	}
	if err := tt.ThemLop(id, []ThiSinh{{SBD: "77", HoTen: "Không lớp"}}, false); err == nil {
		t.Fatal("em không ghi lớp mà vẫn gán được")
	}
}

func TestThemLopSauKhiTronVaSauKhiCoKetQua(t *testing.T) {
	tt, id := coCauHoi(t)
	if err := tt.ThemLop(id, lopMau("6A", 4), false); err != nil {
		t.Fatal(err)
	}
	if err := tt.Tron(id); err != nil {
		t.Fatal(err)
	}
	ma, _ := tt.Ma(id)
	if _, err := tt.db.Exec("INSERT INTO ket_qua VALUES (?,?,?,?)", id, "01", "{}", 5.0); err != nil {
		t.Fatal(err)
	}
	if err := tt.ThemLop(id, lopMau("6B", 5), true); err != nil {
		t.Fatal("lớp 6A thi xong vẫn phải gán thêm được lớp 6B:", err)
	}
	k, _ := tt.Ky(id)
	sau, _ := tt.Ma(id)
	if !k.DaTron || sau.MoDe != ma.MoDe {
		t.Fatal("thêm lớp không được làm đổi đề đã trộn")
	}
	b, err := tt.Goi(id, k.Truong[0].Ma, "6B")
	if err != nil {
		t.Fatal(err)
	}
	g, err := goi.Mo(b, sau.Nap[k.Truong[0].Ma])
	if err != nil {
		t.Fatal(err)
	}
	if len(g.ThiSinh) != 5 || !g.GioRieng || g.GiaoDien != GiaoDienGioRieng {
		t.Fatalf("%d em, %+v", len(g.ThiSinh), g.ThongTin)
	}
	truoc := ""
	for _, s := range g.ThiSinh {
		if s.Lop != "6B" || g.De[s.MaDe] == nil || s.MaDe == truoc {
			t.Fatalf("%+v", s)
		}
		truoc = s.MaDe
	}
	if err := tt.BoLop(id, "6A"); err == nil {
		t.Fatal("lớp đã có điểm mà vẫn bỏ được")
	}
	if err := tt.BoLop(id, "6 b"); err != nil {
		t.Fatal(err)
	}
	if k, _ = tt.Ky(id); !slices.Equal(tenLop(k.Lop), []string{"6A:4"}) || !k.DaTron {
		t.Fatalf("%+v", k)
	}
}

func TestGioChungKhiChon(t *testing.T) {
	tt, id := daTron(t)
	if _, err := tt.SuaMot(id, func(k *KyThi) error { k.CaiDat.GioChung = true; return nil }); err != nil {
		t.Fatal(err)
	}
	b, _ := tt.Goi(id, "MAU01")
	ma, _ := tt.Ma(id)
	g, err := goi.Mo(b, ma.Nap["MAU01"])
	if err != nil || g.GioRieng || g.GiaoDien == GiaoDienGioRieng {
		t.Fatalf("%+v %v", g.ThongTin, err)
	}
}

func TestLopTruocDay(t *testing.T) {
	tt, cu := coCauHoi(t)
	moi := func(ten, chu string) string {
		k, _ := tt.ThongTin(cu)
		k.Ten, k.Chu = ten, chu
		id, err := tt.TaoKy(*k)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	a, b, c := moi("Bài 1", "co-lan"), moi("Bài 2", "co-lan"), moi("Bài của người khác", "thay-ba")
	for i, x := range []struct {
		id  string
		lop string
		n   int
	}{{a, "6A", 3}, {a, "6B", 2}, {b, "6a", 4}, {c, "7C", 2}} {
		if err := tt.ThemLop(x.id, lopMau(x.lop, x.n), true); err != nil {
			t.Fatal(err)
		}
		if _, err := tt.db.Exec("UPDATE ky_thi SET tao_luc=? WHERE id=?", 100+i, x.id); err != nil {
			t.Fatal(err)
		}
	}
	ds, err := tt.LopTruocDay("co-lan", "")
	if err != nil || len(ds) != 2 || ds[0].Lop != "6a" || ds[0].Ky != b || ds[0].SoEm != 4 || ds[1].Lop != "6B" || ds[1].TenKy != "Bài 1" {
		t.Fatalf("mỗi lớp lấy danh sách mới nhất của chính giáo viên đó: %+v %v", ds, err)
	}
	em, err := tt.ThiSinhLop(b, "6A")
	if err != nil || len(em) != 4 || em[0].HoTen != "Em 6a số 1" {
		t.Fatalf("%+v %v", em, err)
	}
	if ds, _ = tt.LopTruocDay("co-lan", b); len(ds) != 2 || ds[0].Ky != a {
		t.Fatalf("không lấy lớp từ chính kỳ thi đang mở: %+v", ds)
	}
}

func TestKetQuaTungLopKhongXoaLopKhac(t *testing.T) {
	tt, id := coCauHoi(t)
	if err := errors.Join(tt.ThemLop(id, lopMau("6A", 2), false), tt.ThemLop(id, lopMau("6B", 2), true), tt.Tron(id)); err != nil {
		t.Fatal(err)
	}
	ma, _ := tt.Ma(id)
	for _, lop := range []string{"6A", "6B"} {
		b, err := tt.Goi(id, "TRUONG", lop)
		if err != nil {
			t.Fatal(err)
		}
		g, err := goi.Mo(b, ma.Nap["TRUONG"])
		if err != nil {
			t.Fatal(err)
		}
		kq := KetQua{KyThi: id, Truong: "TRUONG"}
		for _, s := range g.ThiSinh {
			kq.Bai = append(kq.Bai, KetQuaBai{SBD: s.SBD, MaDe: s.MaDe, TraLoi: map[int]string{}})
		}
		f, err := goi.DongKetQua(kq, g.KhoaKy, g.KhoaTrungTam)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tt.NhapKetQua(id, f); err != nil {
			t.Fatal(err)
		}
	}
	ds, err := tt.BangDiem(id)
	if err != nil || len(ds) != 4 {
		t.Fatal(len(ds), err)
	}
	for _, d := range ds {
		if d.Diem == nil {
			t.Fatalf("mất điểm của %s lớp %s", d.SBD, d.Lop)
		}
	}
	k, _ := tt.Ky(id)
	if k.Lop[0].SoBai != 2 || k.Lop[1].SoBai != 2 {
		t.Fatalf("%+v", k.Lop)
	}
}

func TestDiemKhiNhapCau(t *testing.T) {
	tt, id := dung(t)
	ds := []CauHoi{cauTN("một"), cauTN("hai")}
	if err := DatDiem(ds, []float64{0.5, 1.3}); err == nil {
		t.Fatal("điểm lẻ hơn 0,25 mà vẫn nhận")
	}
	if err := DatDiem(ds, []float64{0.5}); err == nil {
		t.Fatal("thiếu điểm mà vẫn nhận")
	}
	if err := errors.Join(DatDiem(ds, []float64{0.5, 1.25}), tt.ThemCauHoi(id, ds, false)); err != nil {
		t.Fatal(err)
	}
	c, _ := tt.CauHoi(id)
	if c[0].Diem != 0.5 || c[1].Diem != 1.25 {
		t.Fatalf("%+v", c)
	}
	// Câu có các ý chấm: điểm là tổng các ý, không đặt riêng được.
	tl := []CauHoi{{Loai: TuLuan, NoiDung: "?", Diem: 1, TieuChi: []TieuChi{{Ten: "a", Diem: 0.5}, {Ten: "b", Diem: 0.5}}}}
	if err := DatDiem(tl, []float64{1}); err != nil {
		t.Fatal(err)
	}
	if err := DatDiem(tl, []float64{3}); err == nil {
		t.Fatal("điểm khác tổng các ý mà vẫn nhận")
	}
}
