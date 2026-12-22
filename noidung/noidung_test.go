package noidung

import (
	"math/rand/v2"
	"sort"
	"strings"
	"testing"
)

func TestChamTracNghiem(t *testing.T) {
	c := DapAnCau{Loai: TracNghiem, Dung: "C", Diem: 0.25}
	for tl, muon := range map[string]float64{"C": 0.25, "c": 0.25, "A": 0, "": 0} {
		if got := ChamCau(c, tl); got != muon {
			t.Errorf("trả lời %q: được %v, cần %v", tl, got, muon)
		}
	}
}

func TestChamDungSaiTheoBacThang(t *testing.T) {
	c := DapAnCau{Loai: DungSai, Dung: "DSDS", Diem: 1}
	for tl, muon := range map[string]float64{
		"DSDS": 1, "DSDD": 0.5, "DSSD": 0.25, "DDSD": 0.1, "SDSD": 0,
		"DSD-": 0.5, "----": 0, "": 0,
	} {
		if got := ChamCau(c, tl); got != muon {
			t.Errorf("trả lời %q: được %v, cần %v", tl, got, muon)
		}
	}
}

func TestChamTraLoiNgan(t *testing.T) {
	so := DapAnCau{Loai: TraLoiNgan, Dung: "-2,5", Diem: 0.5}
	for tl, muon := range map[string]float64{
		"-2,5": 0.5, "-2.5": 0.5, " -2,50 ": 0.5, "−2,5": 0.5, "2,5": 0, "": 0, "-2,5x": 0,
	} {
		if got := ChamCau(so, tl); got != muon {
			t.Errorf("trả lời %q: được %v, cần %v", tl, got, muon)
		}
	}
	chu := DapAnCau{Loai: TraLoiNgan, Dung: "Hà Nội | Thăng Long", Diem: 0.5}
	for tl, muon := range map[string]float64{"hà  nội": 0.5, "THĂNG LONG": 0.5, "Huế": 0} {
		if got := ChamCau(chu, tl); got != muon {
			t.Errorf("trả lời %q: được %v, cần %v", tl, got, muon)
		}
	}
	// NaN, Inf và số mũ không được coi là số hợp lệ trùng đáp án.
	if ChamCau(DapAnCau{Loai: TraLoiNgan, Dung: "100", Diem: 1}, "1e2") != 0 {
		t.Error("1e2 không phải cách viết đáp số được chấp nhận")
	}
}

func TestChamBaiCongTronHaiSo(t *testing.T) {
	da := DapAnDe{MaDe: "101", Cau: []DapAnCau{
		{So: 1, Loai: TracNghiem, Dung: "A", Diem: 0.1},
		{So: 2, Loai: TracNghiem, Dung: "A", Diem: 0.2},
		{So: 3, Loai: TracNghiem, Dung: "B", Diem: 0.25},
	}}
	tong, ct := ChamBai(da, map[int]string{1: "A", 2: "A", 3: "C"})
	if tong != 0.3 {
		t.Errorf("tổng %v, cần đúng 0.3", tong)
	}
	if ct[1] != 0.1 || ct[3] != 0 {
		t.Errorf("chi tiết sai: %v", ct)
	}
}

func nganHang() []CauHoi {
	pa := func(s string) (r []LuaChon) {
		for _, x := range strings.Split(s, " ") {
			r = append(r, LuaChon{NoiDung: x})
		}
		return
	}
	var ds []CauHoi
	for i := 1; i <= 12; i++ {
		ds = append(ds, CauHoi{So: i, Loai: TracNghiem, NoiDung: "tn", PhuongAn: pa("dung sai1 sai2 sai3"), DapAn: "A", Diem: 0.25, KhongDao: i == 12})
	}
	ds[3].Nhom, ds[4].Nhom, ds[5].Nhom = "doc", "doc", "doc"
	ds[3].Dan = "Đoạn văn"
	ds = append(ds, CauHoi{So: 13, Loai: DungSai, NoiDung: "ds", PhuongAn: pa("d1 s1 d2 s2"), DapAn: "DSDS", Diem: 1})
	ds = append(ds, CauHoi{So: 14, Loai: TraLoiNgan, NoiDung: "tln", DapAn: "5", Diem: 0.5})
	return ds
}

func TestTronDeGiuDungDapAn(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	khacNhau := false
	var truoc string
	for lan := 0; lan < 40; lan++ {
		de, da := TronDe(nganHang(), "101", r)
		if len(de.Cau) != 14 || len(da.Cau) != 14 {
			t.Fatal("thiếu câu")
		}
		var goc []int
		var thuTu strings.Builder
		for i, c := range de.Cau {
			d := da.Cau[i]
			if c.So != i+1 || d.So != i+1 {
				t.Fatal("số câu phải liên tục từ 1")
			}
			goc = append(goc, d.Goc)
			thuTu.WriteString(d.Dung)
			switch c.Loai {
			case TracNghiem:
				if c.PhuongAn[int(d.Dung[0]-'A')].NoiDung != "dung" {
					t.Fatalf("câu %d: đáp án %s trỏ sai phương án", c.So, d.Dung)
				}
				if d.Goc == 12 && d.Dung != "A" {
					t.Fatal("câu đánh dấu không đảo đã bị đảo")
				}
			case DungSai:
				for k, p := range c.PhuongAn {
					if strings.ToUpper(p.NoiDung[:1]) != d.Dung[k:k+1] {
						t.Fatalf("ý %d sai đáp án", k)
					}
				}
			}
		}
		if de.Cau[12].Loai != DungSai || de.Cau[13].Loai != TraLoiNgan {
			t.Fatal("phải giữ thứ tự phần: nhiều lựa chọn, đúng/sai, trả lời ngắn")
		}
		// Câu cùng nhóm phải đứng liền nhau, đúng thứ tự, và cùng có đoạn dẫn.
		for i, g := range goc {
			if g == 4 {
				if goc[i+1] != 5 || goc[i+2] != 6 {
					t.Fatalf("nhóm bị tách: %v", goc)
				}
				if de.Cau[i].Dan != "Đoạn văn" || de.Cau[i+2].Dan != "Đoạn văn" {
					t.Fatal("câu trong nhóm thiếu đoạn dẫn")
				}
			}
		}
		khacNhau = khacNhau || (truoc != "" && truoc != thuTu.String())
		truoc = thuTu.String()
		sort.Ints(goc)
		for i, g := range goc {
			if g != i+1 {
				t.Fatal("mất hoặc lặp câu")
			}
		}
	}
	if !khacNhau {
		t.Fatal("trộn mà các đề giống hệt nhau")
	}
}

func TestKiemTraNganHang(t *testing.T) {
	if l := KiemTra(nganHang()); len(l) != 0 {
		t.Fatalf("ngân hàng đúng mà báo lỗi: %v", l)
	}
	hong := nganHang()
	hong[0].DapAn = "E"
	hong[1].DapAn = ""
	hong[12].DapAn = "DS"
	hong[13].DapAn = " "
	hong[2].Diem = -1
	if l := KiemTra(hong); len(l) != 5 {
		t.Fatalf("cần báo đúng 5 lỗi, được %d: %v", len(l), l)
	}
}
