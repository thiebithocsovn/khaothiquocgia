package word

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

var (
	reCau     = regexp.MustCompile(`(?i)^\s*(?:câu|bài)\s*(?:hỏi\s*)?(\d{1,3})\s*(?:[.:)\-–]|\s|$)\s*`)
	reDiem    = regexp.MustCompile(`(?i)^\s*[(\[]\s*(\d+(?:[.,]\d+)?)\s*(?:điểm|đ)\s*[)\]]\s*[.:]?\s*`)
	reThe     = regexp.MustCompile(`(?i)^\s*\[\s*(TN|DS|ĐS|TLN|GN|TL|TH|trắc nghiệm|đúng\s*[/ ]\s*sai|trả lời ngắn|ghép nối|tự luận|thực hành)\s*\]\s*[.:]?\s*`)
	rePhan    = regexp.MustCompile(`(?i)^\s*(?:phần|part)\s+([IVX]+|\d+|[A-D])\b`)
	rePhanTen = regexp.MustCompile(`^\s*(?:[IVX]+|[A-D])\s*[.:)\-–]\s*(?:PHẦN\s+)?(TRẮC NGHIỆM|TỰ LUẬN|THỰC HÀNH|GHÉP NỐI|TRẢ LỜI NGẮN|ĐÚNG[ /-]*SAI)`)
	reMoiCau  = regexp.MustCompile(`(?i)mỗi câu[^\d]{0,40}?(\d+(?:[.,]\d+)?)\s*(?:điểm|đ)`)
	reLua     = regexp.MustCompile(`(?:^|\s)(\*?)([A-H])\s*[.)]`)
	reY       = regexp.MustCompile(`^\s*(\*?)([a-h])\s*[.)]\s*`)
	reDapAn   = regexp.MustCompile(`(?i)^\s*(?:đáp\s*án|đáp\s*số|trả\s*lời|chọn)\s*(?:đúng)?\s*(?:là)?\s*[:.]?\s+(.+?)\s*$|^\s*(?:đáp\s*án|đáp\s*số|trả\s*lời)\s*(?:đúng)?\s*:\s*(.+?)\s*$`)
	reHuong   = regexp.MustCompile(`(?i)^\s*(?:hướng\s*dẫn\s*(?:chấm|giải)?|lời\s*giải|gợi\s*ý\s*(?:chấm|đáp\s*án))\s*[:.]?\s*`)
	reNopBai  = regexp.MustCompile(`(?i)^\s*(?:cách\s*)?(?:nộp|nhận)\s*bài\s*:\s*(.*?)\s*$`)
	reTieuChi = regexp.MustCompile(`(?i)^\s*(?:(?:các\s*)?tiêu\s*chí(?:\s*chấm)?|(?:các\s*)?ý\s*chấm)\s*(?:\([^)]*\)\s*)?:\s*`)
	reNoi     = regexp.MustCompile(`\s*(?:=>|⇒|→|⟶)\s*`)
	reSoDau   = regexp.MustCompile(`^\s*(\d{1,2})\s*[.)]\s*`)
	reChuDau  = regexp.MustCompile(`^\s*([a-lA-L])\s*[.)]\s*`)
	reCapDA   = regexp.MustCompile(`(\d{1,2})\s*[-–:.]?\s*([a-lA-L])\b`)
	reBangDA  = regexp.MustCompile(`(?i)^\s*(?:bảng\s*)?đáp\s*án(?:\s+(?:và|chi tiết|trắc nghiệm|đề|phần).*)?\s*[:.]?\s*$`)
	reDaCau   = regexp.MustCompile(`(?i)(?:câu\s*)?(\d{1,3})\s*[.\-–:)]?\s*([A-H])\b`)
	reHet     = regexp.MustCompile(`(?i)^\s*[-–_.\s]*(?:hết|---+)[-–_.\s]*$`)
)

// luaTho là một phương án hoặc một ý, còn giữ định dạng để tìm ra phương án được đánh dấu đúng.
type luaTho struct {
	sao bool
	dau *kieu // định dạng của chữ cái đầu phương án
	d   dong
	kem []dong // các dòng nối tiếp
}

type cauTho struct {
	so      string
	phan    int
	loai    Loai // theo tên phần hoặc thẻ [TL]; trống: tự nhận
	chac    bool // có thẻ ghi rõ loại
	diem    float64
	nd      []dong
	lua, y  []luaTho
	noi     [][2]dong
	trai    []dong
	phai    []dong
	dapAn   string
	huong   []dong
	coHuong bool
	hoi     int
	nop     string // chữ sau “Nộp bài:”
	coNop   bool
	tc      []string // các dòng tiêu chí
	coTC    bool     // đang đọc các dòng tiêu chí

	chacDiem bool // điểm ghi ngay ở câu, không phải điểm chung của phần
}

func docSo(s string) float64 {
	x, _ := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	return x
}

// loaiPhan nhận loại câu từ dòng tên phần. Đề cấu trúc mới của Bộ: phần I nhiều lựa chọn, II đúng sai, III trả lời ngắn.
func loaiPhan(s, so string) Loai {
	s = strings.ToLower(s)
	for _, x := range []struct {
		tu string
		l  Loai
	}{{"trả lời ngắn", TraLoiNgan}, {"thực hành", ThucHanh}, {"tự luận", TuLuan}, {"ghép", GhepNoi}, {"nối", GhepNoi},
		{"đúng sai", DungSai}, {"đúng/sai", DungSai}, {"đúng, sai", DungSai}, {"đúng hoặc sai", DungSai}, {"đúng - sai", DungSai},
		{"nhiều phương án", TracNghiem}, {"nhiều lựa chọn", TracNghiem}, {"một phương án", TracNghiem}, {"trắc nghiệm", TracNghiem}} {
		if strings.Contains(s, x.tu) {
			return x.l
		}
	}
	switch strings.ToUpper(so) {
	case "I", "1":
		return TracNghiem
	case "II", "2":
		return DungSai
	case "III", "3":
		return TraLoiNgan
	}
	return ""
}

func the(s string) Loai {
	s = strings.ToUpper(s)
	if s == "ĐS" {
		return DungSai
	}
	if l := loaiPhan(s, ""); l != "" {
		return l
	}
	return Loai(s)
}

// tachLua cắt một dòng “A. … B. … C. … D. …” thành từng phương án, bắt đầu từ chữ cái chờ sẵn.
func tachLua(d dong, cho int) (dau dong, ds []luaTho) {
	s := d.chu()
	var moc [][]int
	for _, m := range reLua.FindAllStringSubmatchIndex(s, -1) {
		if int(s[m[4]]-'A') == cho+len(moc) {
			moc = append(moc, m)
		}
	}
	if len(moc) == 0 {
		return d, nil
	}
	dau = d[:d.viTri(moc[0][0])].gon()
	for i, m := range moc {
		het := len(d)
		if i+1 < len(moc) {
			het = d.viTri(moc[i+1][0])
		}
		ds = append(ds, luaTho{sao: m[3] > m[2], dau: d[d.viTri(m[4])].k, d: d[d.viTri(m[1]):het].gon()})
	}
	return
}

// Doc đọc cả đề. ghiChu là những chỗ thầy cô cần xem lại, không phải lỗi chặn.
func Doc(b []byte) (ds []CauHoi, ghiChu []string, err error) {
	ks, err := docFile(b)
	if err != nil {
		return nil, nil, err
	}
	return docKhoi(ks)
}

func docKhoi(ks []khoi) (ds []CauHoi, ghiChu []string, err error) {
	var cs []*cauTho
	var c *cauTho
	phan, loaiNay, diemNay := 0, Loai(""), 0.0
	bangDA := false
	dapAnBang := map[[2]int]string{} // phần, câu -> chữ cái
	phanDA := 0

	xuLy := func(d dong, hoi int) {
		s := strings.TrimSpace(d.chu())
		if s == "" && len(d.hinh()) == 0 {
			if c != nil {
				c.hoi += hoi
			}
			return
		}
		if m := rePhan.FindStringSubmatch(s); m != nil || rePhanTen.MatchString(s) {
			so := ""
			if m != nil {
				so = m[1]
			}
			if bangDA {
				phanDA++
			} else {
				phan++
				c = nil
			}
			loaiNay, diemNay = loaiPhan(s, so), 0
			if x := reMoiCau.FindStringSubmatch(s); x != nil {
				diemNay = docSo(x[1])
			}
			return
		}
		if len(cs) > 0 && reBangDA.MatchString(s) {
			bangDA, c = true, nil
			return
		}
		if bangDA {
			for _, m := range reDaCau.FindAllStringSubmatch(s, -1) {
				n, _ := strconv.Atoi(m[1])
				if k := [2]int{max(phanDA, min(1, phan)), n}; dapAnBang[k] == "" {
					dapAnBang[k] = strings.ToUpper(m[2])
				}
			}
			return
		}
		if m := reCau.FindStringSubmatchIndex(d.chu()); m != nil {
			c = &cauTho{so: d.chu()[m[2]:m[3]], phan: phan, loai: loaiNay, diem: diemNay}
			cs = append(cs, c)
			d = d[d.viTri(m[1]):]
			for range 2 { // thẻ loại và điểm đứng trước hay sau đều được
				if m := reThe.FindStringSubmatchIndex(d.chu()); m != nil {
					c.loai, c.chac = the(d.chu()[m[2]:m[3]]), true
					d = d[d.viTri(m[1]):]
				}
				if m := reDiem.FindStringSubmatchIndex(d.chu()); m != nil {
					c.diem, c.chacDiem = docSo(d.chu()[m[2]:m[3]]), true
					d = d[d.viTri(m[1]):]
				}
			}
			d = d.gon()
			if len(d) == 0 {
				c.hoi += hoi
				return
			}
			s = d.chu()
		}
		if c == nil {
			if x := reMoiCau.FindStringSubmatch(s); x != nil && diemNay == 0 {
				diemNay = docSo(x[1])
			}
			return // tiêu đề, tên trường, lời dặn
		}
		c.hoi += hoi
		if reHet.MatchString(s) {
			return
		}
		if m := reNopBai.FindStringSubmatch(d.chu()); m != nil && (c.loai == "" || c.loai == ThucHanh) {
			c.nop, c.coNop, c.coTC = m[1], true, false
			return
		}
		if m := reTieuChi.FindStringIndex(d.chu()); m != nil && (c.loai == "" || c.loai.ChamTay()) {
			c.coTC = true
			for _, x := range strings.Split(d[d.viTri(m[1]):].thuan(), ";") {
				if strings.TrimSpace(x) != "" {
					c.tc = append(c.tc, x)
				}
			}
			return
		}
		if m := reHuong.FindStringIndex(d.chu()); m != nil {
			c.coHuong, c.coTC = true, false
			if x := d[d.viTri(m[1]):].gon(); len(x) > 0 {
				c.huong = append(c.huong, x)
			}
			return
		}
		if m := reDapAn.FindStringSubmatchIndex(d.chu()); m != nil && !(c.loai == TuLuan || c.loai == ThucHanh) {
			i, j := m[2], m[3]
			if i < 0 {
				i, j = m[4], m[5]
			}
			c.dapAn = d[d.viTri(i):d.viTri(j)].thuan()
			return
		}
		if c.coTC {
			c.tc = append(c.tc, d.dongTieuChi())
			return
		}
		if c.coHuong {
			c.huong = append(c.huong, d.gon())
			return
		}
		if c.loai == GhepNoi {
			if m := reNoi.FindStringIndex(d.chu()); m != nil {
				t, p := boDau(d[:d.viTri(m[0])], reSoDau, reChuDau), boDau(d[d.viTri(m[1]):], reChuDau, reSoDau)
				c.noi = append(c.noi, [2]dong{t, p})
				return
			}
			if m := reSoDau.FindStringIndex(d.chu()); m != nil {
				c.trai = append(c.trai, d[d.viTri(m[1]):].gon())
				return
			}
			if m := reChuDau.FindStringIndex(d.chu()); m != nil && len(c.trai) > 0 {
				c.phai = append(c.phai, d[d.viTri(m[1]):].gon())
				return
			}
		}
		if (c.loai == "" || c.loai == TracNghiem) && len(c.y) == 0 {
			dau, moi := tachLua(d, len(c.lua))
			if len(moi) > 0 && (len(c.lua) > 0 || len(dau) == 0 || len(moi) > 1) {
				if len(dau) > 0 {
					c.themDong(dau)
				}
				c.lua = append(c.lua, moi...)
				return
			}
		}
		if (c.loai == "" || c.loai == DungSai || c.loai == ThucHanh) && len(c.lua) == 0 {
			if m := reY.FindStringSubmatchIndex(d.chu()); m != nil && int(d.chu()[m[4]]-'a') == len(c.y) {
				c.y = append(c.y, luaTho{sao: m[3] > m[2], dau: d[d.viTri(m[4])].k, d: d[d.viTri(m[1]):].gon()})
				return
			}
		}
		c.themDong(d.gon())
	}

	for _, k := range ks {
		if k.bang != nil && len(cs) > 0 {
			if bangDA || laBangDapAn(k.bang) {
				c = nil
				docBangDapAn(k.bang, dapAnBang, max(phanDA, min(1, phan)))
				continue
			}
			if c != nil && c.loai == GhepNoi && docBangNoi(c, k) {
				continue
			}
			if c != nil && !coLuaTrongBang(k) { // bảng số liệu: giữ thành từng dòng, báo để thầy cô xem lại
				ghiChu = append(ghiChu, fmt.Sprintf("Câu %s có bảng: đã chuyển thành chữ, nên dán bảng thành hình nếu cần giữ khung.", c.so))
				for _, h := range k.bang {
					var d dong
					for i, o := range h {
						if i > 0 {
							o = "  |  " + o
						}
						for _, r := range o {
							d = append(d, kyTu{r, &kieu{}})
						}
					}
					c.themDong(d)
				}
				continue
			}
		}
		for _, d := range k.d {
			xuLy(d, k.hoi)
			k.hoi = 0
		}
	}
	if len(cs) == 0 {
		return nil, nil, errors.New("không thấy câu hỏi nào. Mỗi câu cần bắt đầu bằng “Câu 1.”, “Câu 2.”… như trong file mẫu")
	}
	for _, c := range cs {
		q, gc := c.dung(dapAnBang)
		q.So = len(ds) + 1
		ds = append(ds, q)
		for _, x := range gc {
			ghiChu = append(ghiChu, fmt.Sprintf("Câu %d: %s", q.So, x))
		}
	}
	return ds, ghiChu, nil
}

// thuan lấy chữ thường, công thức giữ nguyên dạng $…$.
func (d dong) thuan() string {
	var b strings.Builder
	for _, x := range d {
		if x.r != '\ufffc' {
			b.WriteRune(x.r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// dongTieuChi giữ dấu tab, vì điểm hay được căn sang phải bằng tab.
func (d dong) dongTieuChi() string {
	i := len(d) - 1
	for i >= 0 && d[i].r != '\t' {
		i--
	}
	if i < 0 {
		return d.thuan()
	}
	return d[:i].thuan() + "\t" + d[i+1:].thuan()
}

func soViet(x float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(x, 'f', -1, 64), ".", ",")
}

func boDau(d dong, res ...*regexp.Regexp) dong {
	for _, re := range res {
		if m := re.FindStringIndex(d.chu()); m != nil {
			return d[d.viTri(m[1]):].gon()
		}
	}
	return d.gon()
}

// themDong nối một dòng vào phần đang đọc: phương án cuối, ý cuối, hoặc nội dung câu.
func (c *cauTho) themDong(d dong) {
	switch {
	case len(c.lua) > 0:
		x := &c.lua[len(c.lua)-1]
		x.kem = append(x.kem, d)
	case len(c.y) > 0:
		x := &c.y[len(c.y)-1]
		x.kem = append(x.kem, d)
	default:
		c.nd = append(c.nd, d)
	}
}

func laChuCai(s string) bool { return len(s) == 1 && s[0] >= 'A' && s[0] <= 'H' }

func laBangDapAn(b [][]string) bool {
	n := 0
	for i := 0; i+1 < len(b); i++ {
		for j, o := range b[i] {
			if _, err := strconv.Atoi(o); err == nil && j < len(b[i+1]) && laChuCai(strings.ToUpper(b[i+1][j])) {
				n++
			}
		}
	}
	return n >= 3
}

func docBangDapAn(b [][]string, ra map[[2]int]string, phan int) {
	for i, h := range b {
		for j, o := range h {
			o = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(o), "câu"))
			if n, err := strconv.Atoi(strings.Trim(o, ". ")); err == nil {
				for _, x := range []string{o2(b, i+1, j), o2(b, i, j+1)} {
					if x = strings.ToUpper(x); laChuCai(x) {
						ra[[2]int{phan, n}] = x
						break
					}
				}
			} else if m := reDaCau.FindStringSubmatch(h[j]); m != nil {
				n, _ := strconv.Atoi(m[1])
				ra[[2]int{phan, n}] = strings.ToUpper(m[2])
			}
		}
	}
}

func o2(b [][]string, i, j int) string {
	if i < len(b) && j < len(b[i]) {
		return strings.TrimSpace(b[i][j])
	}
	return ""
}

func coLuaTrongBang(k khoi) bool {
	n := 0
	for _, d := range k.d {
		if s := d.chu(); reLua.MatchString(s) || reY.MatchString(s) || reCau.MatchString(s) {
			n++
		}
	}
	return n >= 2
}

// docBangNoi đọc bảng hai cột “1. … | a. …” của câu ghép nối.
func docBangNoi(c *cauTho, k khoi) bool {
	truoc := len(c.trai) + len(c.phai)
	for _, d := range k.d {
		if m := reSoDau.FindStringIndex(d.chu()); m != nil {
			c.trai = append(c.trai, d[d.viTri(m[1]):].gon())
		} else if m := reChuDau.FindStringIndex(d.chu()); m != nil {
			c.phai = append(c.phai, d[d.viTri(m[1]):].gon())
		}
	}
	return len(c.trai)+len(c.phai) > truoc
}

func ghepDong(ds []dong) (string, [][]byte) {
	var s []string
	var a [][]byte
	for _, d := range ds {
		if x := d.html(); x != "" {
			s = append(s, x)
		}
		a = append(a, d.hinh()...)
	}
	return strings.Join(s, "<br>"), a
}

// boDanhDau xóa gạch chân, đậm phủ kín cả phương án: đó là cách đánh dấu đáp án, giữ lại là lộ đề.
func boDanhDau(d dong) dong {
	r := slices.Clone(d)
	gach, dam, ng := d.moi(func(x kyTu) bool { return x.k.gach }), d.moi(func(x kyTu) bool { return x.k.dam }), d.moi(func(x kyTu) bool { return x.k.nghieng })
	for i := range r {
		k := *r[i].k
		k.gach, k.dam, k.nghieng = k.gach && !gach, k.dam && !dam, k.nghieng && !ng
		r[i].k = &k
	}
	return r
}

// danhDau tìm các phương án được đánh dấu: dấu *, gạch chân, tô nền, khác màu, rồi mới đến chữ đậm.
func danhDau(ds []luaTho, nhieu bool) []bool {
	n := len(ds)
	thu := func(f func(x luaTho) bool) []bool {
		r, dem := make([]bool, n), 0
		for i, x := range ds {
			if f(x) {
				r[i] = true
				dem++
			}
		}
		if dem == 1 || nhieu && dem > 0 && dem < n {
			return r
		}
		return nil
	}
	mau := map[string]int{}
	for _, x := range ds {
		mau[x.dau.mau]++
	}
	pho := ""
	for m, d := range mau {
		if d > mau[pho] {
			pho = m
		}
	}
	for _, f := range []func(luaTho) bool{
		func(x luaTho) bool { return x.sao },
		func(x luaTho) bool { return x.dau.gach },
		func(x luaTho) bool { return x.dau.to },
		func(x luaTho) bool { return x.dau.mau != pho },
		func(x luaTho) bool { return x.dau.dam },
	} {
		if r := thu(f); r != nil {
			return r
		}
	}
	return nil
}

func (c *cauTho) dung(bang map[[2]int]string) (q CauHoi, gc []string) {
	n, _ := strconv.Atoi(c.so)
	if c.dapAn == "" {
		c.dapAn = bang[[2]int{c.phan, n}]
		if c.dapAn == "" && c.phan <= 1 {
			c.dapAn = bang[[2]int{1 - c.phan, n}]
		}
	}
	dsHopLe := regexp.MustCompile(`^(?i)(?:[a-h]\s*[).:\-–]?\s*)?(?:đ|s|đúng|sai)(?:[\s,;.\-–/]+(?:[a-h]\s*[).:\-–]?\s*)?(?:đ|s|đúng|sai))+$`)
	switch {
	case c.chac:
		q.Loai = c.loai
	case c.coNop || len(c.tc) > 0:
		if q.Loai = c.loai; !q.Loai.ChamTay() {
			q.Loai = map[bool]Loai{true: ThucHanh, false: TuLuan}[c.coNop]
		}
	case len(c.lua) >= 2:
		q.Loai = TracNghiem
	case c.loai == GhepNoi && (len(c.noi) >= 2 || len(c.trai) >= 2):
		q.Loai = GhepNoi
	case len(c.y) >= 2 && (c.loai == DungSai || dsHopLe.MatchString(c.dapAn) || danhDau(c.y, true) != nil):
		q.Loai = DungSai
	case c.loai != "" && c.loai != TracNghiem && c.loai != DungSai:
		q.Loai = c.loai
	case c.dapAn != "":
		q.Loai = TraLoiNgan
	default:
		q.Loai = TuLuan
	}
	if q.Loai != DungSai && q.Loai != ThucHanh { // các ý a, b, c của câu tự luận là nội dung câu
		for i, x := range c.y {
			d := append(dong{}, chuThuong(string(rune('a'+i))+") ")...)
			c.nd = append(append(c.nd, append(d, x.d...)), x.kem...)
		}
	}
	if q.Loai != TracNghiem {
		for i, x := range c.lua {
			c.nd = append(append(c.nd, append(chuThuong(string(rune('A'+i))+". "), x.d...)), x.kem...)
		}
	}
	var hinh [][]byte
	q.NoiDung, hinh = ghepDong(c.nd)
	anh := func(ds [][]byte, rong int, cho string) string {
		if len(ds) == 0 {
			return ""
		}
		b := ds[0]
		if len(ds) > 1 {
			if x := chongHinh(ds); x != nil {
				b = x
			} else {
				gc = append(gc, cho+" có nhiều hình, chỉ giữ được hình đầu.")
			}
		}
		s, err := excel.AnhNho(b, rong)
		if err != nil {
			gc = append(gc, cho+": "+err.Error()+".")
		}
		return s
	}
	q.Anh = anh(hinh, 1400, "nội dung câu")
	lua := func(ds []luaTho) (r []LuaChon) {
		for i, x := range ds {
			nd, h := ghepDong(append([]dong{boDanhDau(x.d)}, x.kem...))
			r = append(r, LuaChon{NoiDung: nd, Anh: anh(h, 700, fmt.Sprintf("phương án %d", i+1))})
		}
		return
	}
	canDapAn := false
	switch q.Loai {
	case TracNghiem:
		q.PhuongAn = lua(c.lua)
		if s := strings.ToUpper(strings.Trim(c.dapAn, " .")); laChuCai(s) {
			q.DapAn = s
		} else if m := regexp.MustCompile(`^([A-H])\b`).FindString(s); m != "" {
			q.DapAn = m
		} else if d := danhDau(c.lua, false); d != nil {
			q.DapAn = string(rune('A' + slices.Index(d, true)))
		}
		canDapAn = true
	case DungSai:
		q.PhuongAn = lua(c.y)
		if dsHopLe.MatchString(c.dapAn) {
			for _, m := range regexp.MustCompile(`(?i)đúng|sai|đ|s`).FindAllString(c.dapAn, -1) {
				if strings.HasPrefix(strings.ToLower(m), "s") {
					q.DapAn += "S"
				} else {
					q.DapAn += "D"
				}
			}
		} else if d := danhDau(c.y, true); d != nil {
			for _, x := range d {
				q.DapAn += map[bool]string{true: "D", false: "S"}[x]
			}
		}
		canDapAn = true
	case GhepNoi:
		mot := func(d dong, cho string) LuaChon {
			nd, h := ghepDong([]dong{d})
			return LuaChon{NoiDung: nd, Anh: anh(h, 700, cho)}
		}
		for i, x := range c.noi {
			if t := x[0]; len(t) > 0 { // vế trái trống: ý nhiễu ở cột phải
				q.PhuongAn = append(q.PhuongAn, mot(t, "cột trái"))
				q.DapAn += string(rune('A' + i))
			}
			q.Phai = append(q.Phai, mot(x[1], "cột phải"))
		}
		if len(c.noi) == 0 {
			for _, d := range c.trai {
				q.PhuongAn = append(q.PhuongAn, mot(d, "cột trái"))
			}
			for _, d := range c.phai {
				q.Phai = append(q.Phai, mot(d, "cột phải"))
			}
			theo := map[int]string{}
			for _, m := range reCapDA.FindAllStringSubmatch(c.dapAn, -1) {
				k, _ := strconv.Atoi(m[1])
				theo[k] = strings.ToUpper(m[2])
			}
			for i := range q.PhuongAn {
				q.DapAn += theo[i+1]
			}
		}
		canDapAn = true
	case TraLoiNgan:
		q.DapAn = strings.Trim(strings.ReplaceAll(c.dapAn, "$", ""), " .")
		canDapAn = true
	default:
		var s []string
		for _, d := range c.huong {
			s = append(s, d.thuan())
		}
		q.DapAn = strings.Join(s, "\n")
		if q.Loai == ThucHanh {
			q.Y = lua(c.y)
			if len(q.Y) > 0 || len(c.tc) > 0 || c.coNop {
				var ro bool
				if q.Nop, q.LoaiTep, ro = DocNopBai(c.nop); c.coNop && !ro {
					gc = append(gc, fmt.Sprintf("chưa rõ cách nộp bài “%s”, tạm để nộp tệp hoặc liên kết.", c.nop))
				}
			}
		}
		for _, x := range c.tc {
			t, _ := DocTieuChi(x)
			q.TieuChi = append(q.TieuChi, t)
		}
	}
	if canDapAn && q.DapAn == "" {
		gc = append(gc, "chưa thấy đáp án. Gạch chân phương án đúng, hoặc thêm dòng “Đáp án: …”.")
	}
	q.Diem = c.diem
	if q.Diem == 0 {
		q.Diem = map[Loai]float64{TracNghiem: 0.25, DungSai: 1, TraLoiNgan: 0.5, GhepNoi: 1, TuLuan: 1, ThucHanh: 2}[q.Loai]
	}
	if q.Loai.ChamTay() && len(q.TieuChi) == 0 {
		if ds := TachHuongDan(q.DapAn, q.Diem, c.chacDiem); ds != nil {
			q.TieuChi, q.DapAn = ds, ""
		}
	}
	if tong := TongTieuChi(q.TieuChi); len(q.TieuChi) > 0 {
		if c.chacDiem && tong != q.Diem {
			gc = append(gc, fmt.Sprintf("đề ghi %s điểm nhưng các tiêu chí cộng lại là %s. Lấy theo tiêu chí.", soViet(q.Diem), soViet(tong)))
		}
		q.Diem = tong
	}
	if c.hoi > 0 {
		gc = append(gc, "có công thức MathType hoặc hình vẽ của Word chưa đọc được. Chụp lại thành hình, hoặc gõ bằng Equation của Word.")
	}
	return
}

func chuThuong(s string) (d dong) {
	for _, r := range s {
		d = append(d, kyTu{r, &kieu{}})
	}
	return
}

// chongHinh xếp nhiều hình của một câu thành một hình, từ trên xuống.
func chongHinh(ds [][]byte) []byte {
	var hs []image.Image
	rong, cao := 0, 0
	for _, b := range ds {
		c, _, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil || c.Width > 6000 || c.Height > 6000 {
			return nil
		}
		h, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			return nil
		}
		hs = append(hs, h)
		rong, cao = max(rong, c.Width), cao+c.Height+12
	}
	if cao > 12000 {
		return nil
	}
	m := image.NewRGBA(image.Rect(0, 0, rong, cao-12))
	draw.Draw(m, m.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	y := 0
	for _, h := range hs {
		r := h.Bounds()
		draw.Draw(m, image.Rect(0, y, r.Dx(), y+r.Dy()), h, r.Min, draw.Over)
		y += r.Dy() + 12
	}
	var b bytes.Buffer
	if png.Encode(&b, m) != nil {
		return nil
	}
	return b.Bytes()
}
