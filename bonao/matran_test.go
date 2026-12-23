package bonao

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/word"
)

// banDoThu có hai chủ đề, 6 tiết và 3 tiết, đủ ba mức.
func banDoThu() *BanDo {
	b := &BanDo{Mon: "Toán", Lop: "6"}
	them := func(cd string, i int, m Muc) string {
		ma := b.capMa(cd)
		b.YC = append(b.YC, YeuCau{Ma: ma, ChuDe: cd, Chu: fmt.Sprintf("Yêu cầu %s số %d mức %s", cd, i, m), Muc: m})
		return ma
	}
	for i, x := range []struct {
		cd   string
		tiet int
	}{{"Số tự nhiên", 3}, {"Số tự nhiên", 3}, {"Số nguyên", 3}} {
		b.Bai = append(b.Bai, Bai{ID: fmt.Sprint("b", i+1), Ten: fmt.Sprint("Bài ", i+1), ChuDe: x.cd, SoTiet: x.tiet, YC: []string{them(x.cd, i, Biet), them(x.cd, i, Hieu), them(x.cd, i, VanDung)}, DaNhan: true})
	}
	b.Bai = append(b.Bai, Bai{ID: "b9", Ten: "Ôn tập", SoTiet: 9, Phu: true, YC: []string{}})
	return b
}

func TestMaTranDungKhungDungTiLe(t *testing.T) {
	b := banDoThu()
	m, err := b.LapMaTran(nil, KhungChuan())
	if err != nil {
		t.Fatal(err)
	}
	s := m.Tong()
	if s.Diem != 10 || s.Loai[TracNghiem].Diem != 3 || s.Loai[DungSai].Diem != 2 || s.Loai[TraLoiNgan].Diem != 2 || s.Loai[TuLuan].Diem != 3 {
		t.Fatalf("%+v", s)
	}
	if s.Muc[Biet] != 4 || s.Muc[Hieu] != 3 || s.Muc[VanDung] != 3 {
		t.Errorf("tỉ lệ mức độ lệch: %+v", s.Muc)
	}
	if s.Loai[TracNghiem].So != 12 || s.Loai[DungSai].So != 2 || s.Loai[TraLoiNgan].So != 4 || s.Loai[TuLuan].So != 3 {
		t.Errorf("%+v", s.Loai)
	}
	// 6 tiết trên 9 tiết thì khoảng hai phần ba số điểm.
	d := map[string]float64{}
	for _, o := range m.O {
		d[b.TimYC(o.YC).ChuDe] += o.Diem
		if o.Loai == DungSai && len(o.Y) != 4 {
			t.Errorf("câu đúng sai phải có 4 ý: %+v", o)
		}
		for _, g := range o.CacGan() {
			y := b.TimYC(g.YC)
			if y == nil || bac(g.Muc) > bac(y.Muc) {
				t.Errorf("hỏi mức %s ở yêu cầu mức %s", g.Muc, y.Muc)
			}
		}
	}
	if math.Abs(d["Số tự nhiên"]-6.67) > 0.6 {
		t.Errorf("điểm theo chủ đề lệch số tiết: %v", d)
	}
	if len(m.CanhBao) != 0 {
		t.Error(m.CanhBao)
	}
}

// Dù khung và phạm vi thế nào, tổng điểm luôn đúng và không ô nào thiếu yêu cầu cần đạt.
func TestMaTranMoiKhungDeuCongDung(t *testing.T) {
	b := banDoThu()
	for _, k := range []Khung{
		{TN: Phan{20, 5}, DS: Phan{0, 0}, TLN: Phan{4, 2}, TL: Phan{2, 3}, TiLe: [3]int{40, 30, 30}},
		{TN: Phan{0, 0}, DS: Phan{0, 0}, TLN: Phan{0, 0}, TL: Phan{5, 10}, TiLe: [3]int{30, 40, 30}},
		{TN: Phan{40, 10}, TiLe: [3]int{50, 30, 20}},
		{TN: Phan{12, 3}, DS: Phan{4, 4}, TLN: Phan{6, 3}, TiLe: [3]int{40, 30, 30}},
	} {
		for _, bai := range [][]string{nil, {"b1"}, {"b3", "b9"}} {
			m, err := b.LapMaTran(bai, k)
			if err != nil {
				t.Fatalf("%+v: %v", k, err)
			}
			s := m.Tong()
			if s.Diem != 10 || !GanBang(s.Muc[Biet]+s.Muc[Hieu]+s.Muc[VanDung], 10) {
				t.Errorf("%+v %v: %+v", k, bai, s)
			}
			for i, c := range CacMuc {
				if math.Abs(s.Muc[c]*10-float64(k.TiLe[i])) > 10 {
					t.Errorf("%+v %v: mức %s được %v điểm", k, bai, c, s.Muc[c])
				}
			}
			for _, o := range m.O {
				if b.TimYC(o.YC) == nil || o.ID == 0 {
					t.Fatalf("ô thiếu yêu cầu: %+v", o)
				}
			}
		}
	}
}

func TestMaTranThieuDieuKien(t *testing.T) {
	b := banDoThu()
	if _, err := b.LapMaTran([]string{"b9"}, KhungChuan()); err == nil {
		t.Error("bài ôn tập không có yêu cầu nào mà vẫn lập được")
	}
	k := KhungChuan()
	k.TN.Diem = 2
	if _, err := b.LapMaTran(nil, k); err == nil {
		t.Error("tổng điểm 9 mà không báo")
	}
	k = KhungChuan()
	k.TN = Phan{7, 3}
	if _, err := b.LapMaTran(nil, k); err == nil || !strings.Contains(err.Error(), "0,25") {
		t.Error("3 điểm chia 7 câu không theo bước 0,25:", err)
	}
	// Chỉ có yêu cầu mức Biết thì vẫn lập, kèm lời báo.
	b.Bai = []Bai{{ID: "x", Ten: "Bài lẻ", SoTiet: 1, YC: []string{b.YC[0].Ma}}}
	m, err := b.LapMaTran(nil, KhungChuan())
	if err != nil || len(m.CanhBao) == 0 {
		t.Error("không báo khi thiếu yêu cầu ở mức cao", err)
	}
}

func TestXuatMaTranVaDacTa(t *testing.T) {
	b := banDoThu()
	m, _ := b.LapMaTran(nil, KhungChuan())
	bs, err := word.DocBang(b.XuatWord(m, "KIỂM TRA GIỮA HỌC KÌ I"))
	if err != nil || len(bs) != 2 {
		t.Fatal(len(bs), err)
	}
	mt, dt := bs[0], bs[1]
	cuoi := mt[len(mt)-1]
	if !slices.Contains(cuoi, "100%") {
		t.Errorf("%q", cuoi)
	}
	for _, h := range append(slices.Clone(mt), dt...) {
		if len(h) != len(mt[0]) && len(h) != len(dt[0]) {
			t.Errorf("hàng lệch cột: %q", h)
		}
	}
	thay := false
	for _, h := range dt {
		for _, o := range h {
			thay = thay || strings.Contains(o, "Yêu cầu Số tự nhiên số 0 mức B")
		}
	}
	if !thay {
		t.Error("bản đặc tả thiếu nguyên văn yêu cầu cần đạt")
	}
}
