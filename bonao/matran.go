package bonao

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/word"
)

/*
Ma trận và bản đặc tả theo Công văn 7991. Mọi con số ở đây do code tính, AI không đụng tới:

	khung điểm + tỉ lệ mức độ  →  mỗi dạng câu có bao nhiêu câu ở từng mức
	số tiết đã dạy             →  mỗi chủ đề, mỗi bài được bao nhiêu điểm
	mức của yêu cầu cần đạt    →  ô nào hỏi yêu cầu nào, không hỏi quá mức của yêu cầu
*/

// Phan là số câu và tổng điểm của một dạng câu.
type Phan struct {
	So   int     `json:"so"`
	Diem float64 `json:"diem"`
}

type Khung struct {
	TN   Phan   `json:"tn"`
	DS   Phan   `json:"ds"`
	TLN  Phan   `json:"tln"`
	TL   Phan   `json:"tl"`
	TiLe [3]int `json:"ti_le"` // Biết, Hiểu, Vận dụng, phần trăm
}

// KhungChuan là khung tham khảo của Công văn 7991: trắc nghiệm 7 điểm, tự luận 3 điểm.
func KhungChuan() Khung {
	return Khung{TN: Phan{12, 3}, DS: Phan{2, 2}, TLN: Phan{4, 2}, TL: Phan{3, 3}, TiLe: [3]int{40, 30, 30}}
}

// CacLoaiMT là các dạng câu có trong ma trận, theo thứ tự cột.
var CacLoaiMT = []Loai{TracNghiem, DungSai, TraLoiNgan, TuLuan}

func (k Khung) phan(l Loai) Phan {
	return map[Loai]Phan{TracNghiem: k.TN, DungSai: k.DS, TraLoiNgan: k.TLN, TuLuan: k.TL}[l]
}

// O là một ô của bản đặc tả: một câu hỏi cần có.
type O struct {
	ID   int     `json:"id"`
	Loai Loai    `json:"loai"`
	Diem float64 `json:"diem"`
	Muc  Muc     `json:"muc"`
	YC   string  `json:"yc"`
	Bai  string  `json:"bai"`
	Y    []OY    `json:"y,omitempty"` // câu đúng sai: mỗi ý một yêu cầu, một mức
}

type OY struct {
	YC  string `json:"yc"`
	Muc Muc    `json:"muc"`
	Bai string `json:"bai"`
}

// CacGan là phần gắn yêu cầu cần đạt sẽ đi theo câu hỏi vào đề.
func (o O) CacGan() (ds []GanYC) {
	for _, y := range o.Y {
		ds = append(ds, GanYC{YC: y.YC, Muc: y.Muc})
	}
	if len(ds) == 0 {
		ds = []GanYC{{YC: o.YC, Muc: o.Muc}}
	}
	return
}

type MaTran struct {
	O       []O      `json:"o"`
	CanhBao []string `json:"canh_bao"`
}

type TongMT struct {
	Diem float64         `json:"diem"`
	Loai map[Loai]Phan   `json:"loai"`
	Muc  map[Muc]float64 `json:"muc"`
}

func tron4(x float64) float64 { return math.Round(x*1e4) / 1e4 }

// Tong cộng lại từ các ô, nên đúng cả sau khi giáo viên thêm bớt.
func (m MaTran) Tong() TongMT {
	t := TongMT{Loai: map[Loai]Phan{}, Muc: map[Muc]float64{}}
	for _, o := range m.O {
		p := t.Loai[o.Loai]
		t.Loai[o.Loai] = Phan{p.So + 1, tron4(p.Diem + o.Diem)}
		t.Diem = tron4(t.Diem + o.Diem)
		g := o.CacGan()
		for _, x := range g {
			t.Muc[x.Muc] = tron4(t.Muc[x.Muc] + o.Diem/float64(len(g)))
		}
	}
	return t
}

func bac(m Muc) int { return slices.Index(CacMuc, m) }

const soYDungSai = 4

func (k Khung) kiem() error {
	toiDa := map[Loai]int{TracNghiem: 60, DungSai: 8, TraLoiNgan: 12, TuLuan: 10}
	ten := map[Loai]string{TracNghiem: "nhiều lựa chọn", DungSai: "đúng sai", TraLoiNgan: "trả lời ngắn", TuLuan: "tự luận"}
	tong, so := 0.0, 0
	for _, l := range CacLoaiMT {
		p := k.phan(l)
		if p.So < 0 || p.So > toiDa[l] || p.Diem < 0 || (p.So == 0) != (p.Diem == 0) {
			return fmt.Errorf("phần %s cần có cả số câu và số điểm, nhiều nhất %d câu", ten[l], toiDa[l])
		}
		if p.So > 0 && !DungBuoc(p.Diem/float64(p.So)) {
			return fmt.Errorf("phần %s: %s điểm chia cho %d câu không ra bước 0,25. Đổi số câu hoặc số điểm", ten[l], soViet(p.Diem), p.So)
		}
		tong, so = tong+p.Diem, so+p.So
	}
	switch {
	case so == 0:
		return errors.New("đề chưa có phần nào")
	case !GanBang(tong, 10):
		return fmt.Errorf("tổng điểm các phần là %s, cần đúng 10", soViet(tong))
	case k.TiLe[0]+k.TiLe[1]+k.TiLe[2] != 100 || min(k.TiLe[0], k.TiLe[1], k.TiLe[2]) < 0:
		return errors.New("tỉ lệ Biết, Hiểu, Vận dụng phải cộng lại bằng 100%")
	}
	return nil
}

func soViet(x float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(tron2(x), 'f', -1, 64), ".", ",")
}

func tron2(x float64) float64 { return math.Round(x*100) / 100 }

// thoiQuen: khi có nhiều cách chia cùng đúng tỉ lệ thì chọn cách gần thói quen ra đề nhất.
var thoiQuen = map[Loai][3]float64{TracNghiem: {.65, .35, 0}, DungSai: {.5, .25, .25}, TraLoiNgan: {0, .5, .5}, TuLuan: {0, .35, .65}}

// chiaMuc quyết định mỗi dạng có bao nhiêu câu (đúng sai: bao nhiêu ý) ở từng mức, sao cho tổng điểm sát tỉ lệ nhất.
func (k Khung) chiaMuc() map[Loai][3]int {
	type dv struct {
		l    Loai
		n    int
		diem float64
	}
	var ds []dv
	for _, l := range CacLoaiMT {
		n := k.phan(l).So
		if l == DungSai {
			n *= soYDungSai
		}
		d := dv{l: l, n: n}
		if n > 0 {
			d.diem = k.phan(l).Diem / float64(n)
		}
		ds = append(ds, d)
	}
	dich := [3]float64{float64(k.TiLe[0]) / 10, float64(k.TiLe[1]) / 10, float64(k.TiLe[2]) / 10}
	phu := func(d dv, c [3]int) (r float64) {
		for i := range c {
			if d.n > 0 {
				r += math.Abs(float64(c[i])/float64(d.n)-thoiQuen[d.l][i]) * d.diem * float64(d.n)
			}
		}
		return
	}
	tot, nho := map[Loai][3]int{}, math.Inf(1)
	var chon [4][3]int
	var thu func(i int, con [3]float64, gia float64)
	thu = func(i int, con [3]float64, gia float64) {
		if gia >= nho {
			return
		}
		if i == 0 { // nhiều lựa chọn có bước điểm nhỏ nhất nên xếp sau cùng để bù cho đủ
			d := ds[0]
			b0, h0 := 0, 0
			if d.n > 0 {
				b0, h0 = int(math.Round(con[0]/d.diem)), int(math.Round(con[1]/d.diem))
			}
			for b := max(0, b0-2); b <= min(d.n, b0+2); b++ {
				for h := max(0, h0-2); h <= h0+2; h++ {
					hh := min(h, d.n-b)
					c := [3]int{b, hh, d.n - b - hh}
					g := gia + phu(d, c)
					for j := range c {
						g += 100 * math.Abs(con[j]-float64(c[j])*d.diem)
					}
					if g < nho-1e-9 {
						nho, chon[0] = g, c
						for x, y := range ds {
							tot[y.l] = chon[x]
						}
					}
				}
			}
			if d.n == 0 || b0-2 > d.n { // không có phần này, hoặc phần còn thiếu quá lớn
				c := [3]int{d.n, 0, 0}
				g := gia + phu(d, c)
				for j := range c {
					g += 100 * math.Abs(con[j]-float64(c[j])*d.diem)
				}
				if g < nho-1e-9 {
					nho, chon[0] = g, c
					for x, y := range ds {
						tot[y.l] = chon[x]
					}
				}
			}
			return
		}
		d := ds[i]
		for b := 0; b <= d.n; b++ {
			for h := 0; h <= d.n-b; h++ {
				c := [3]int{b, h, d.n - b - h}
				chon[i] = c
				x := con
				for j := range c {
					x[j] -= float64(c[j]) * d.diem
				}
				thu(i-1, x, gia+phu(d, c))
			}
		}
	}
	thu(len(ds)-1, dich, 0)
	return tot
}

// ungVien là một yêu cầu cần đạt trong phạm vi kiểm tra, kèm bài dạy nó.
type ungVien struct {
	yc     *YeuCau
	bai    *Bai
	dung   int // đã hỏi mấy lần
	dungMu [3]int
}

type chuDeMT struct {
	ten       string
	dich, da  float64
	uv        []*ungVien
	dichB, dB map[string]float64
}

// LapMaTran chia các ô của bản đặc tả. bai trống là mọi bài.
func (b *BanDo) LapMaTran(bai []string, k Khung) (m MaTran, err error) {
	m.O, m.CanhBao = []O{}, []string{}
	if err = k.kiem(); err != nil {
		return
	}
	var cds []*chuDeMT
	tongTiet := 0.0
	coYC := map[string]bool{}
	for i := range b.Bai {
		x := &b.Bai[i]
		if len(bai) > 0 && !slices.Contains(bai, x.ID) || len(x.YC) == 0 {
			continue
		}
		var ds []*ungVien
		for _, ma := range x.YC {
			if y := b.TimYC(ma); y != nil && !y.Bo && !coYC[ma] {
				coYC[ma] = true
				ds = append(ds, &ungVien{yc: y, bai: x})
			}
		}
		if len(ds) == 0 {
			continue
		}
		ten := cmp.Or(x.ChuDe, ds[0].yc.ChuDe, "Nội dung đã học")
		j := slices.IndexFunc(cds, func(c *chuDeMT) bool { return c.ten == ten })
		if j < 0 {
			j = len(cds)
			cds = append(cds, &chuDeMT{ten: ten, dichB: map[string]float64{}, dB: map[string]float64{}})
		}
		t := float64(max(1, x.SoTiet))
		tongTiet += t
		cds[j].dich += t
		cds[j].dichB[x.ID] = t
		cds[j].uv = append(cds[j].uv, ds...)
	}
	if len(cds) == 0 {
		return m, errors.New("các bài đã chọn chưa nối với yêu cầu cần đạt nào. Nối ở phần Chương trình trước")
	}
	for _, c := range cds {
		c.dich *= 10 / tongTiet
		for id := range c.dichB {
			c.dichB[id] *= 10 / tongTiet
		}
	}

	// Các câu cần có, câu nhiều điểm xếp chỗ trước.
	muc := k.chiaMuc()
	var can []O
	for _, l := range CacLoaiMT {
		p := k.phan(l)
		if p.So == 0 {
			continue
		}
		var ds []Muc
		for i, n := range muc[l] {
			for range n {
				ds = append(ds, CacMuc[i])
			}
		}
		for i := range p.So {
			o := O{Loai: l, Diem: tron4(p.Diem / float64(p.So))}
			if l == DungSai { // chia các ý theo vòng để câu nào cũng có ý dễ, ý khó
				for j := range soYDungSai {
					o.Y = append(o.Y, OY{Muc: ds[i+j*p.So]})
				}
				o.Muc = o.Y[soYDungSai-1].Muc
			} else {
				o.Muc = ds[len(ds)-1-i]
			}
			can = append(can, o)
		}
	}
	slices.SortStableFunc(can, func(a, b O) int {
		return cmp.Or(cmp.Compare(b.Diem, a.Diem), cmp.Compare(bac(b.Muc), bac(a.Muc)))
	})

	thieu := map[Muc]int{}
	for i := range can {
		o := &can[i]
		var c *chuDeMT
		for _, x := range cds {
			if x.co(o.Muc) && (c == nil || x.dich-x.da > c.dich-c.da+1e-9) {
				c = x
			}
		}
		if c == nil {
			for _, x := range cds {
				if c == nil || x.dich-x.da > c.dich-c.da+1e-9 {
					c = x
				}
			}
		}
		c.da += o.Diem
		if o.Loai == DungSai {
			for j := range o.Y {
				u := c.chon(o.Y[j].Muc, o.Diem/soYDungSai, thieu)
				o.Y[j].YC, o.Y[j].Bai = u.yc.Ma, u.bai.ID
			}
			o.YC, o.Bai = o.Y[soYDungSai-1].YC, o.Y[soYDungSai-1].Bai
		} else {
			u := c.chon(o.Muc, o.Diem, thieu)
			o.YC, o.Bai = u.yc.Ma, u.bai.ID
		}
	}
	m.O = can
	b.Xep(&m)
	for _, x := range CacMuc {
		if thieu[x] > 0 {
			m.CanhBao = append(m.CanhBao, fmt.Sprintf("%d câu hoặc ý mức %s phải đặt vào yêu cầu cần đạt có mức thấp hơn, vì phạm vi đã chọn không có yêu cầu nào ở mức đó. Xem lại mức của yêu cầu, thêm bài, hoặc giảm tỉ lệ %s.", thieu[x], TenMuc[x], TenMuc[x]))
		}
	}
	return m, nil
}

// TenMuc là tên đầy đủ của từng mức.
var TenMuc = map[Muc]string{Biet: "Biết", Hieu: "Hiểu", VanDung: "Vận dụng"}

func (c *chuDeMT) co(m Muc) bool {
	return slices.ContainsFunc(c.uv, func(u *ungVien) bool { return bac(u.yc.Muc) >= bac(m) })
}

// chon lấy yêu cầu ít bị hỏi nhất, đúng mức nhất, thuộc bài còn thiếu điểm nhất.
func (c *chuDeMT) chon(m Muc, diem float64, thieu map[Muc]int) *ungVien {
	duoc := c.co(m)
	if !duoc {
		thieu[m]++
	}
	u := slices.MinFunc(c.uv, func(a, b *ungVien) int {
		if duoc {
			if x, y := bac(a.yc.Muc) >= bac(m), bac(b.yc.Muc) >= bac(m); x != y {
				return map[bool]int{true: -1, false: 1}[x]
			}
		} else if x := cmp.Compare(bac(b.yc.Muc), bac(a.yc.Muc)); x != 0 {
			return x
		}
		// Hỏi lại một yêu cầu đúng mức vẫn hơn hỏi mức Biết ở một yêu cầu Vận dụng.
		gia := func(u *ungVien) float64 {
			return 1.5*float64(u.dungMu[bac(m)]) + 2*float64(max(0, bac(u.yc.Muc)-bac(m))) + 0.3*float64(u.dung) - 0.5*(c.dichB[u.bai.ID]-c.dB[u.bai.ID])
		}
		return cmp.Compare(tron4(gia(a)), tron4(gia(b)))
	})
	u.dung++
	u.dungMu[bac(m)]++
	c.dB[u.bai.ID] += diem
	return u
}

// Xep đưa các ô về thứ tự trong đề: theo dạng câu, theo bài đã dạy, từ dễ đến khó; rồi đánh số lại.
func (b *BanDo) Xep(m *MaTran) {
	vt := map[string]int{}
	for i, x := range b.Bai {
		vt[x.ID] = i
	}
	slices.SortStableFunc(m.O, func(x, y O) int {
		return cmp.Or(cmp.Compare(slices.Index(CacLoaiMT, x.Loai), slices.Index(CacLoaiMT, y.Loai)), cmp.Compare(vt[x.Bai], vt[y.Bai]), cmp.Compare(bac(x.Muc), bac(y.Muc)))
	})
	for i := range m.O {
		m.O[i].ID = i + 1
	}
}

// KiemMaTran soát các ô do trang gửi lên sau khi giáo viên sửa.
func (b *BanDo) KiemMaTran(m *MaTran) error {
	if len(m.O) == 0 || len(m.O) > 90 {
		return errors.New("bản đặc tả cần từ 1 đến 90 câu")
	}
	bai := map[string]string{}
	for _, x := range b.Bai {
		for _, y := range x.YC {
			if bai[y] == "" {
				bai[y] = x.ID
			}
		}
	}
	for i := range m.O {
		o := &m.O[i]
		if !slices.Contains(CacLoaiMT, o.Loai) || !DungBuoc(o.Diem) || o.Diem <= 0 || o.Diem > 10 {
			return fmt.Errorf("ô thứ %d có dạng câu hoặc số điểm không hợp lệ", i+1)
		}
		if o.Loai != DungSai {
			o.Y = nil
		} else if len(o.Y) != soYDungSai {
			return fmt.Errorf("ô thứ %d: câu đúng sai cần đủ %d ý", i+1, soYDungSai)
		}
		gan := func(yc string, muc Muc, noi *string) error {
			if y := b.TimYC(yc); y == nil || y.Bo || !muc.HopLe() {
				return fmt.Errorf("ô thứ %d chưa chọn yêu cầu cần đạt hoặc mức độ", i+1)
			}
			if x := b.timBai(*noi); x == nil || !slices.Contains(x.YC, yc) {
				*noi = bai[yc]
			}
			return nil
		}
		if len(o.Y) > 0 {
			o.YC, o.Muc, o.Bai = o.Y[len(o.Y)-1].YC, o.Y[len(o.Y)-1].Muc, o.Y[len(o.Y)-1].Bai
		}
		for j := range o.Y {
			if err := gan(o.Y[j].YC, o.Y[j].Muc, &o.Y[j].Bai); err != nil {
				return err
			}
		}
		if err := gan(o.YC, o.Muc, &o.Bai); err != nil {
			return err
		}
	}
	return nil
}

// ---- Bảng ma trận và bản đặc tả ----

// DongMT là một dòng của ma trận: một bài, với số câu của từng dạng ở từng mức.
type DongMT struct {
	ChuDe string    `json:"chu_de"`
	Ten   string    `json:"ten"`
	So    [4][3]int `json:"so"` // dạng câu theo CacLoaiMT, mức theo CacMuc; đúng sai đếm theo ý
	Diem  float64   `json:"diem"`
	YC    [3][]string
}

func (b *BanDo) Bang(m MaTran) (ds []DongMT) {
	vt := map[string]int{}
	for _, o := range m.O {
		g := o.Y
		if len(g) == 0 {
			g = []OY{{YC: o.YC, Muc: o.Muc, Bai: o.Bai}}
		}
		for _, x := range g {
			khoa := x.Bai
			if khoa == "" {
				khoa = "?" + x.YC
			}
			i, co := vt[khoa]
			if !co {
				i = len(ds)
				vt[khoa] = i
				d := DongMT{Ten: "Chưa xếp vào bài"}
				if y := b.TimYC(x.YC); y != nil {
					d.ChuDe, d.Ten = y.ChuDe, cmp.Or(y.NoiDung, y.ChuDe)
				}
				if z := b.timBai(x.Bai); z != nil {
					d.Ten, d.ChuDe = z.Ten, cmp.Or(z.ChuDe, d.ChuDe)
				}
				ds = append(ds, d)
			}
			j := bac(x.Muc)
			ds[i].So[slices.Index(CacLoaiMT, o.Loai)][j]++
			ds[i].Diem = tron4(ds[i].Diem + o.Diem/float64(len(g)))
			if y := b.TimYC(x.YC); y != nil && !slices.Contains(ds[i].YC[j], y.Chu) {
				ds[i].YC[j] = append(ds[i].YC[j], y.Chu)
			}
		}
	}
	thu := func(d DongMT) int { return slices.IndexFunc(b.Bai, func(x Bai) bool { return x.Ten == d.Ten }) }
	slices.SortStableFunc(ds, func(x, y DongMT) int { return cmp.Compare(uint(thu(x)), uint(thu(y))) })
	return
}

func soO(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// XuatWord viết ma trận và bản đặc tả theo mẫu của Công văn 7991.
func (b *BanDo) XuatWord(m MaTran, ten string) []byte {
	ds, tong := b.Bang(m), m.Tong()
	g := func(s string, ngang, doc int) word.O {
		return word.O{Chu: s, Dam: true, Giua: true, Ngang: ngang, Doc: doc}
	}
	dau := func(truoc []word.O, sau ...word.O) [][]word.O {
		h := [][]word.O{append(append(slices.Clone(truoc), g("Mức độ đánh giá", 12, 0)), sau...), {g("Trắc nghiệm khách quan", 9, 0), g("Tự luận", 3, 2)}, {g("Nhiều lựa chọn", 3, 0), g("Đúng – Sai (ý)", 3, 0), g("Trả lời ngắn", 3, 0)}, {}}
		so := 12
		if len(sau) > 0 {
			so = 15
		}
		for i := range so {
			h[3] = append(h[3], g([]string{"Biết", "Hiểu", "VD"}[i%3], 0, 0))
		}
		return h
	}
	giua := func(s string) word.O { return word.O{Chu: s, Giua: true} }

	// Bảng 1: ma trận.
	mt := &word.Bang{Dau: 4, Rong: []int{500, 1700, 2300}}
	for range 12 {
		mt.Rong = append(mt.Rong, 590)
	}
	mt.Rong = append(mt.Rong, 640, 640, 640, 900)
	mt.Hang = dau([]word.O{g("TT", 0, 4), g("Chủ đề/Chương", 0, 4), g("Nội dung/đơn vị kiến thức", 0, 4)}, g("Tổng", 3, 3), g("Tỉ lệ % điểm", 0, 4))
	dt := &word.Bang{Dau: 4, Rong: []int{500, 1500, 1900, 4150}}
	for range 12 {
		dt.Rong = append(dt.Rong, 590)
	}
	dt.Hang = dau([]word.O{g("TT", 0, 4), g("Chủ đề/Chương", 0, 4), g("Nội dung/đơn vị kiến thức", 0, 4), g("Yêu cầu cần đạt", 0, 4)})

	var cot [15]int
	chuDe, stt := "", 0
	for i, d := range ds {
		var hm, hd []word.O
		if i == 0 || d.ChuDe != chuDe {
			chuDe = d.ChuDe
			stt++
			n := 1
			for i+n < len(ds) && ds[i+n].ChuDe == chuDe {
				n++
			}
			hm = []word.O{{Chu: strconv.Itoa(stt), Giua: true, Doc: n}, {Chu: chuDe, Doc: n}}
			hd = slices.Clone(hm)
		}
		var yc []string
		for j, x := range CacMuc {
			if len(d.YC[j]) > 0 {
				yc = append(yc, TenMuc[x]+":")
				for _, s := range d.YC[j] {
					yc = append(yc, "– "+s)
				}
			}
		}
		hm, hd = append(hm, word.O{Chu: d.Ten}), append(hd, word.O{Chu: d.Ten}, word.O{Chu: strings.Join(yc, "\n")})
		var cong [3]int
		for l := range 4 {
			for j := range 3 {
				n := d.So[l][j]
				cot[l*3+j] += n
				cong[j] += n
				cot[12+j] += n
				hm, hd = append(hm, giua(soO(n))), append(hd, giua(soO(n)))
			}
		}
		for _, n := range cong {
			hm = append(hm, giua(soO(n)))
		}
		mt.Hang = append(mt.Hang, append(hm, giua(soViet(d.Diem/tong.Diem*100)+"%")))
		dt.Hang = append(dt.Hang, hd)
	}
	hang := func(ten string, ngang int) []word.O { return []word.O{{Chu: ten, Dam: true, Ngang: ngang}} }
	sc, sd := hang("Tổng số câu, ý", 3), hang("Tổng số câu, ý", 4)
	for i, n := range cot {
		sc = append(sc, g(soO(n), 0, 0))
		if i < 12 {
			sd = append(sd, g(soO(n), 0, 0))
		}
	}
	diem, tl := hang("Tổng số điểm", 3), hang("Tỉ lệ %", 3)
	for _, l := range CacLoaiMT {
		x := tong.Loai[l].Diem
		diem, tl = append(diem, g(soViet(x), 3, 0)), append(tl, g(soViet(x/tong.Diem*100)+"%", 3, 0))
	}
	for _, x := range CacMuc {
		diem, tl = append(diem, g(soViet(tong.Muc[x]), 0, 0)), append(tl, g(soViet(tong.Muc[x]/tong.Diem*100)+"%", 0, 0))
	}
	mt.Hang = append(mt.Hang, append(sc, g("", 0, 0)), append(diem, g(soViet(tong.Diem), 0, 0)), append(tl, g("100%", 0, 0)))
	dt.Hang = append(dt.Hang, sd)

	mon := strings.ToUpper(b.Mon) + " – LỚP " + strings.TrimSpace(strings.TrimPrefix(strings.ToUpper(b.Lop), "LỚP"))
	return word.Viet(word.VanBan{Ngang: true, Doan: []word.Doan{
		{Chu: "MA TRẬN " + strings.ToUpper(ten), Dam: true, Giua: true}, {Chu: mon, Dam: true, Giua: true}, {Bang: mt},
		{Chu: "BẢN ĐẶC TẢ " + strings.ToUpper(ten), Dam: true, Giua: true, SangTrang: true}, {Chu: mon, Dam: true, Giua: true}, {Bang: dt},
	}})
}
