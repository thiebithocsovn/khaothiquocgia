package noidung

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestLamSachChiGiuDinhDang(t *testing.T) {
	for vao, ra := range map[string]string{
		`Tính <b>x</b><sup>2</sup>`:                                  `Tính <b>x</b><sup>2</sup>`,
		`<B onclick="x()">đậm</B>`:                                   `<b>đậm</b>`,
		`<img src=x onerror=alert(1)>a`:                              `a`,
		`<script>alert(1)</script>`:                                  `alert(1)`,
		`$a &lt; b$ và $c &gt; d$`:                                   `$a &lt; b$ và $c &gt; d$`,
		`dòng 1<br/>dòng 2<br>`:                                      `dòng 1<br>dòng 2`,
		`<svg/onload=alert(1)><a href="javascript:alert(1)">bấm</a>`: `bấm`,
		`&lt;script&gt;`:                                             `&lt;script&gt;`,
		`a <!-- ẩn --> b`:                                            `a  b`,
		"x < y":                                                      "x &lt; y",
		`<b <script>>`:                                               `&lt;b &gt;`,
	} {
		if got := LamSach(vao); got != ra {
			t.Errorf("%q: được %q, cần %q", vao, got, ra)
		}
	}
	if AnhHopLe("data:image/svg+xml;base64,AAAA") || AnhHopLe("https://a.b/c.png") || !AnhHopLe("data:image/png;base64,AAAA") || !AnhHopLe("") {
		t.Error("kiểm hình sai")
	}
}

func TestGhepNoiTronVanDungCap(t *testing.T) {
	lc := func(s ...string) (r []LuaChon) {
		for _, x := range s {
			r = append(r, LuaChon{NoiDung: x})
		}
		return
	}
	c := CauHoi{So: 1, Loai: GhepNoi, NoiDung: "Nối", PhuongAn: lc("Việt Nam", "Lào", "Nhật Bản"), Phai: lc("Hà Nội", "Viêng Chăn", "Tokyo", "Seoul"), DapAn: "ABC", Diem: 1.5}
	if l := KiemTra([]CauHoi{c}); l != nil {
		t.Fatal(l)
	}
	cap := map[string]string{"Việt Nam": "Hà Nội", "Lào": "Viêng Chăn", "Nhật Bản": "Tokyo"}
	r := rand.New(rand.NewPCG(1, 2))
	khac := map[string]bool{}
	for i := 0; i < 50; i++ {
		de, da := TronDe([]CauHoi{c}, "101", r)
		q, d := de.Cau[0], da.Cau[0].Dung
		if len(q.PhuongAn) != 3 || len(q.Phai) != 4 || len(d) != 3 {
			t.Fatalf("thiếu ý: %+v %s", q, d)
		}
		for j, x := range q.PhuongAn {
			if y := q.Phai[d[j]-'A'].NoiDung; cap[x.NoiDung] != y {
				t.Fatalf("%s nối với %s", x.NoiDung, y)
			}
		}
		khac[d] = true
		if ChamCau(da.Cau[0], d) != 1.5 || ChamCau(da.Cau[0], d[:2]+"-") != 1 || ChamCau(da.Cau[0], "---") != 0 {
			t.Fatal("chấm ghép nối sai")
		}
	}
	if len(khac) < 5 {
		t.Error("cột phải không được đảo")
	}
	c.DapAn = "AB"
	if KiemTra([]CauHoi{c}) == nil {
		t.Error("nối thiếu mà không báo")
	}
}

func TestChamDuGopDiemTay(t *testing.T) {
	da := DapAnDe{Cau: []DapAnCau{
		{So: 1, Loai: TracNghiem, Dung: "A", Diem: 1}, {So: 2, Loai: TuLuan, Dung: "ý 1: 0,5", Diem: 2},
		{So: 3, Loai: ThucHanh, Diem: 2}, {So: 4, Loai: TraLoiNgan, Dung: "5", Diem: 1},
	}}
	tl := map[int]string{1: "A", 2: "bài làm", 3: "", 4: "5"}
	k := ChamDu(da, tl, nil, CaiDat{Thang10: true})
	if len(k.ChoCham) != 1 || k.ChoCham[0] != 2 || k.Tho != 2 || k.Toi != 6 {
		t.Fatalf("%+v", k)
	}
	if d, co := k.TheoCau[3]; !co || d != 0 {
		t.Error("câu thực hành bỏ trống phải được 0 điểm, không chờ chấm")
	}
	k = ChamDu(da, tl, map[int]float64{2: 1.25}, CaiDat{Thang10: true})
	if len(k.ChoCham) != 0 || k.Tho != 3.25 || k.Diem != 5.42 {
		t.Fatalf("%+v", k)
	}
	if k = ChamDu(da, tl, map[int]float64{2: 99}, CaiDat{Thang10: true, LamTron: true}); k.Tho != 4 || k.Diem != 7 {
		t.Fatalf("điểm tay vượt điểm câu: %+v", k)
	}
}

// Ca tạo từ bản cũ không có cài đặt: điểm phải y như trước.
func TestCaiDatTrongChamNhuCu(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for i := 0; i < 200; i++ {
		var da DapAnDe
		tl := map[int]string{}
		for so := 1; so <= 12; so++ {
			c := DapAnCau{So: so, Diem: float64(r.IntN(9)) / 7}
			switch so % 3 {
			case 0:
				c.Loai, c.Dung, tl[so] = TracNghiem, "B", string(rune('A'+r.IntN(4)))
			case 1:
				c.Loai, c.Dung, tl[so] = DungSai, "DSDS", strings.Repeat("D", r.IntN(5))
			case 2:
				c.Loai, c.Dung, tl[so] = TraLoiNgan, "2,5", []string{"2.5", "3"}[r.IntN(2)]
			}
			da.Cau = append(da.Cau, c)
		}
		cu, _ := ChamBai(da, tl)
		if moi := ChamDu(da, tl, nil, CaiDat{}); moi.Diem != cu {
			t.Fatalf("điểm đổi từ %v thành %v", cu, moi.Diem)
		}
	}
	j, _ := json.Marshal(struct {
		C CaiDat `json:"c,omitzero"`
	}{})
	if string(j) != "{}" {
		t.Errorf("cài đặt trống phải không ghi ra: %s", j)
	}
}

func TestDungBuoc(t *testing.T) {
	for x, y := range map[float64]bool{0.25: true, 1: true, 0.75: true, 0.1: false, 0.3: false, 0: true} {
		if DungBuoc(x) != y {
			t.Error(x)
		}
	}
}
