package trungtam

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/goi"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

func dung(t *testing.T) (*TrungTam, string) {
	t.Helper()
	tt, err := Mo(filepath.Join(t.TempDir(), "tt.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tt.Dong)
	id, err := tt.TaoKy(KyThi{Ten: "Thi HK1", Mon: "Toán 9", GioDuKien: time.Now(), ThoiLuong: 5400, SoMaDe: 4, MaDeDau: 101})
	if err != nil {
		t.Fatal(err)
	}
	return tt, id
}

func daTron(t *testing.T) (*TrungTam, string) {
	tt, id := dung(t)
	if _, err := tt.NhapCauHoi(id, bytes.NewReader(excel.MauCauHoi())); err != nil {
		t.Fatal(err)
	}
	if _, err := tt.NhapThiSinh(id, bytes.NewReader(excel.DanhSachThu(30))); err != nil {
		t.Fatal(err)
	}
	if err := tt.Tron(id); err != nil {
		t.Fatal(err)
	}
	return tt, id
}

func TestTronCanDuDuLieu(t *testing.T) {
	tt, id := dung(t)
	if err := tt.Tron(id); err == nil {
		t.Fatal("chưa có câu hỏi mà trộn được")
	}
}

func TestVongTronVenTuExcelDenBangDiem(t *testing.T) {
	tt, id := daTron(t)
	k, err := tt.Ky(id)
	if err != nil || !k.DaTron || len(k.Truong) != 1 || k.Truong[0].SoEm != 30 {
		t.Fatalf("%+v %v", k, err)
	}
	ma, err := tt.Ma(id)
	if err != nil {
		t.Fatal(err)
	}
	b, err := tt.Goi(id, "MAU01")
	if err != nil {
		t.Fatal(err)
	}
	g, err := goi.Mo(b, ma.Nap["MAU01"])
	if err != nil {
		t.Fatal(err)
	}
	if g.ThoiLuong != 5400 || g.TenTruong != "Trường THCS Mẫu" || len(g.De) != 4 {
		t.Fatalf("%+v", g.ThongTin)
	}
	var truoc ThiSinh
	for _, s := range g.ThiSinh {
		if s.Phong == truoc.Phong && s.MaDe == truoc.MaDe {
			t.Fatal("hai em liền nhau trong cùng phòng có cùng mã đề")
		}
		truoc = s
		if len(s.MaRieng) != 6 || g.De[s.MaDe] == nil {
			t.Fatalf("%+v", s)
		}
	}
	da, err := g.MoDapAn(ma.DapAn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.MoDe(ma.MoDe); err != nil {
		t.Fatal(err)
	}

	// Em đầu làm đúng hết, em thứ hai vắng, em thứ ba bị trường báo sai điểm.
	dung := map[string]map[int]string{}
	for _, d := range da {
		dung[d.MaDe] = map[int]string{}
		for _, c := range d.Cau {
			dung[d.MaDe][c.So] = c.Dung
		}
	}
	kq := KetQua{KyThi: id, Truong: "MAU01", XuatLuc: time.Now()}
	for i, s := range g.ThiSinh {
		b := KetQuaBai{SBD: s.SBD, MaDe: s.MaDe, TraLoi: map[int]string{}}
		switch i {
		case 0:
			b.TraLoi, b.Diem = dung[s.MaDe], 10
		case 1:
			b.Vang = true
		case 2:
			b.Diem = 9
		}
		kq.Bai = append(kq.Bai, b)
	}
	f, err := goi.DongKetQua(kq, g.KhoaKy, g.KhoaTrungTam)
	if err != nil {
		t.Fatal(err)
	}
	for lan := 0; lan < 2; lan++ { // nạp hai lần không bị trùng
		r, err := tt.NhapKetQua(id, f)
		if err != nil {
			t.Fatal(err)
		}
		if r.SoBai != 30 || r.LechDiem != 1 {
			t.Fatalf("%+v", r)
		}
	}
	bd, err := tt.BangDiem(id)
	if err != nil || len(bd) != 30 {
		t.Fatal(err, len(bd))
	}
	if *bd[0].Diem != 10 || !bd[1].Vang || *bd[2].Diem != 0 {
		t.Fatalf("trung tâm phải tự chấm lại: %+v", bd[:3])
	}
	hong := bytes.Replace(f, []byte(`"noi_dung":"`), []byte(`"noi_dung":"AAAA`), 1)
	if _, err := tt.NhapKetQua(id, hong); err == nil {
		t.Fatal("file bị sửa mà vẫn nhận")
	}
	// File cũ hơn không được đè lên file mới.
	kq.XuatLuc = kq.XuatLuc.Add(-time.Hour)
	cu, _ := goi.DongKetQua(kq, g.KhoaKy, g.KhoaTrungTam)
	if _, err := tt.NhapKetQua(id, cu); err == nil || !strings.Contains(err.Error(), "cũ hơn") {
		t.Fatalf("cần báo file cũ hơn: %v", err)
	}
	if x, err := tt.XuatBangDiem(id); err != nil || len(x) < 1000 {
		t.Fatal(err)
	}
}

func TestDoiCauHoiThiPhaiTronLaiVaDoiMa(t *testing.T) {
	tt, id := daTron(t)
	cu, _ := tt.Ma(id)
	tt.NhapCauHoi(id, bytes.NewReader(excel.MauCauHoi()))
	if k, _ := tt.Ky(id); k.DaTron {
		t.Fatal("đổi câu hỏi mà vẫn coi là đã trộn")
	}
	if _, err := tt.Goi(id, "MAU01"); err == nil {
		t.Fatal("chưa trộn lại mà xuất được gói")
	}
	tt.Tron(id)
	if moi, _ := tt.Ma(id); moi.MoDe == cu.MoDe || moi.Nap["MAU01"] == cu.Nap["MAU01"] {
		t.Fatal("trộn lại phải đổi mã, để gói cũ không mở được bằng mã mới")
	}
}

func TestMaDeChiDinhTrongExcel(t *testing.T) {
	tt, id := dung(t)
	tt.NhapCauHoi(id, bytes.NewReader(excel.MauCauHoi()))
	x := excel.Viet(excel.Trang{Ten: "a", TieuDe: []string{"SBD", "Họ tên", "Mã đề", "Mã riêng"}, Hang: [][]any{{"1", "A", "103", "998877"}, {"2", "B", "999", ""}}})
	if _, err := tt.NhapThiSinh(id, bytes.NewReader(x)); err != nil {
		t.Fatal(err)
	}
	if err := tt.Tron(id); err == nil || !strings.Contains(err.Error(), "999") {
		t.Fatalf("mã đề không có phải báo rõ: %v", err)
	}
}
