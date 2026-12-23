package trungtam

import (
	"encoding/json"
	"strings"
	"testing"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// Mỗi em một mã đề, phương án bị đảo. Đưa về đề gốc thì phải ra đúng phương án em đã chọn.
func TestBaiTheoGoc(t *testing.T) {
	tt := moThu(t)
	id, err := tt.TaoMau(12, "gv")
	if err != nil {
		t.Fatal(err)
	}
	cau, _ := tt.CauHoi(id)
	goc := map[int]CauHoi{}
	for _, c := range cau {
		goc[c.So] = c
	}
	ds, _ := tt.BangDiem(id)
	muon := map[int]string{} // câu gốc -> trả lời theo đề gốc, giống nhau ở mọi em
	for _, c := range cau {
		switch c.Loai {
		case TracNghiem:
			muon[c.So] = "C"
		case DungSai:
			muon[c.So] = "DSSD"
		default:
			muon[c.So] = "7"
		}
	}
	for _, d := range ds {
		de, da, err := tt.XemDe(id, d.MaDe)
		if err != nil {
			t.Fatal(err)
		}
		tl := map[int]string{}
		for i, c := range de.Cau {
			g, s := goc[da.Cau[i].Goc], muon[da.Cau[i].Goc]
			switch c.Loai {
			case TracNghiem:
				for j, p := range c.PhuongAn {
					if p.NoiDung == g.PhuongAn[2].NoiDung {
						tl[c.So] = string(rune('A' + j))
					}
				}
			case DungSai:
				for _, p := range c.PhuongAn {
					for k, q := range g.PhuongAn {
						if p.NoiDung == q.NoiDung {
							tl[c.So] += s[k : k+1]
						}
					}
				}
			default:
				tl[c.So] = s
			}
		}
		j, _ := json.Marshal(KetQuaBai{SBD: d.SBD, MaDe: d.MaDe, TraLoi: tl})
		if _, err := tt.db.Exec("INSERT INTO ket_qua VALUES (?,?,?,0)", id, d.SBD, string(j)); err != nil {
			t.Fatal(err)
		}
	}
	bai, err := tt.BaiTheoGoc(id)
	if err != nil || len(bai) != 12 {
		t.Fatal(len(bai), err)
	}
	for _, b := range bai {
		for so, s := range muon {
			if b.TraLoi[so] != s {
				t.Fatalf("câu %d: %q, phải là %q", so, b.TraLoi[so], s)
			}
		}
		if len(b.Diem) != 10 || b.Lop == "" {
			t.Errorf("%+v", b)
		}
	}
}

// Sửa câu trong khung soạn không làm mất phần gắn yêu cầu cần đạt; đề gửi cho học sinh không có phần đó.
func TestGanYeuCauDiTheoCau(t *testing.T) {
	tt := moThu(t)
	id, _ := tt.TaoMau(2, "gv")
	cau, _ := tt.CauHoi(id)
	if err := tt.GanYC(id, map[string][]GanYC{cau[0].ID: {{YC: "TOAN6.1.01", Muc: Biet}}, cau[6].ID: {{YC: "TOAN6.1.02", Muc: Hieu}}}); err != nil {
		t.Fatal(err)
	}
	k, _ := tt.Ky(id)
	if !k.DaTron {
		t.Error("gắn yêu cầu cần đạt không đổi đề, không được bắt trộn lại")
	}
	c := cau[0]
	c.NoiDung = "Sửa chữ"
	if _, err := tt.LuuCau(id, c, false); err != nil {
		t.Fatal(err)
	}
	cau, _ = tt.CauHoi(id)
	if len(cau[0].Gan) != 1 || cau[0].Gan[0].YC != "TOAN6.1.01" || cau[0].NoiDung != "Sửa chữ" {
		t.Errorf("%+v", cau[0])
	}
	if err := tt.Tron(id); err != nil {
		t.Fatal(err)
	}
	de, _, _ := tt.XemDe(id, "101")
	j, _ := json.Marshal(de)
	if strings.Contains(string(j), "TOAN6") {
		t.Error("đề của học sinh lộ mã yêu cầu cần đạt")
	}
}
