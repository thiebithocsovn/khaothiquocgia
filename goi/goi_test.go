package goi

import (
	"bytes"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

func mau(t *testing.T) (ThongTin, []byte, Ma, KhoaTruong) {
	t.Helper()
	tt := ThongTin{KyThi: "k1", Ten: "Thi thử", Mon: "Toán", MaTruong: "T01", TenTruong: "Trường A", GioDuKien: time.Unix(1e9, 0).UTC(), ThoiLuong: 5400}
	de := []DeThi{{MaDe: "101", Cau: []CauThi{{So: 1, Loai: TracNghiem, NoiDung: "BÍ MẬT ĐỀ"}}}, {MaDe: "102", Cau: []CauThi{{So: 1, Loai: TraLoiNgan, NoiDung: "x"}}}}
	da := []DapAnDe{{MaDe: "101", Cau: []DapAnCau{{So: 1, Loai: TracNghiem, Dung: "B", Diem: 1}}}, {MaDe: "102"}}
	ma := Ma{Nap: matma.TaoMa(), MoDe: matma.TaoMa(), DapAn: matma.TaoMa()}
	dk, err := KhoaDe(de)
	if err != nil {
		t.Fatal(err)
	}
	kt := TaoKhoaTruong()
	cong, _ := TaoKhoaTrungTam()
	b, err := Dong(tt, dk, da, []ThiSinh{{SBD: "001", HoTen: "Nguyễn Văn A", MaDe: "101", MaRieng: "123456"}}, ma, kt.Rieng, cong)
	if err != nil {
		t.Fatal(err)
	}
	return tt, b, ma, kt
}

func TestGoiBaLopMa(t *testing.T) {
	tt, b, ma, _ := mau(t)
	for _, s := range []string{"Nguyễn", "BÍ MẬT", "123456"} {
		if bytes.Contains(b, []byte(s)) {
			t.Fatalf("file gói lộ %q", s)
		}
	}
	if _, err := Mo(b, ma.MoDe); err == nil {
		t.Fatal("mã mở đề không được mở gói")
	}
	g, err := Mo(b, ma.Nap)
	if err != nil {
		t.Fatal(err)
	}
	if g.ThongTin != tt || len(g.ThiSinh) != 1 || g.ThiSinh[0].HoTen != "Nguyễn Văn A" {
		t.Fatalf("sai thông tin: %+v", g.ThongTin)
	}
	if _, err := g.MoDe(ma.Nap); err == nil {
		t.Fatal("mã nạp gói không được mở đề")
	}
	if _, err := g.MoDe(ma.DapAn); err == nil {
		t.Fatal("mã đáp án không được mở đề")
	}
	if _, err := g.MoDapAn(ma.MoDe); err == nil {
		t.Fatal("mã mở đề không được mở đáp án")
	}
	khoa, err := g.MoDe(ma.MoDe)
	if err != nil {
		t.Fatal(err)
	}
	de, err := GiaiMaDe(g.KyThi, "101", khoa["101"], g.De["101"])
	if err != nil || de.Cau[0].NoiDung != "BÍ MẬT ĐỀ" {
		t.Fatal("không đọc được đề", err)
	}
	if _, err := GiaiMaDe(g.KyThi, "102", khoa["101"], g.De["102"]); err == nil {
		t.Fatal("khóa của mã đề này mở được mã đề khác")
	}
	da, err := g.MoDapAn(ma.DapAn)
	if err != nil || da[0].Cau[0].Dung != "B" {
		t.Fatal("không mở được đáp án", err)
	}
}

func TestGoiHong(t *testing.T) {
	_, b, ma, _ := mau(t)
	for _, x := range [][]byte{nil, []byte("linh tinh"), b[:len(b)/2], append(append([]byte{}, b...), 1)} {
		if _, err := Mo(x, ma.Nap); err == nil {
			t.Fatal("file hỏng mà vẫn mở được")
		}
	}
}

func TestKetQuaKyVaNiemPhong(t *testing.T) {
	kt := TaoKhoaTruong()
	cong, rieng := TaoKhoaTrungTam()
	kq := KetQua{KyThi: "k1", Truong: "T01", Bai: []KetQuaBai{{SBD: "001", Diem: 9.75, TraLoi: map[int]string{1: "B"}}}}
	f, err := DongKetQua(kq, kt.Rieng, cong)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(f, []byte("9.75")) {
		t.Fatal("file kết quả lộ điểm")
	}
	if ky, tr, err := DocNhanKetQua(f); err != nil || ky != "k1" || tr != "T01" {
		t.Fatal("không đọc được nhãn", err)
	}
	r, err := MoKetQua(f, kt.Cong, rieng)
	if err != nil || r.Bai[0].Diem != 9.75 || r.Bai[0].TraLoi[1] != "B" {
		t.Fatal(err)
	}
	if _, err := MoKetQua(f, TaoKhoaTruong().Cong, rieng); err == nil {
		t.Fatal("chữ ký của trường khác mà vẫn nhận")
	}
	if _, err := MoKetQua(bytes.Replace(f, []byte(`"T01"`), []byte(`"T02"`), 1), kt.Cong, rieng); err == nil {
		t.Fatal("sửa tên trường mà không phát hiện")
	}
}
