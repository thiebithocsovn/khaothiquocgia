// Package word đọc đề thi soạn trong Word (.docx): câu hỏi, phương án, đáp án, hình và công thức Equation.
package word

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"path"
	"strconv"
	"strings"
)

var ErrKhongPhaiWord = errors.New("không đọc được file này; hãy lưu ở dạng Word .docx rồi thử lại")

// LaWord nhìn vào trong file, không tin phần đuôi tên.
func LaWord(b []byte) bool {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return false
	}
	for _, f := range z.File {
		if f.Name == "word/document.xml" {
			return true
		}
	}
	return false
}

// ---- Cây XML ----

type nut struct {
	ten string // không kèm tiền tố, trừ phần công thức có dạng "m:f"
	tt  map[string]string
	con []*nut
	chu string
}

const nsToan = "http://schemas.openxmlformats.org/officeDocument/2006/math"

func docXML(r io.Reader) (*nut, error) {
	d := xml.NewDecoder(r)
	goc := &nut{}
	chong := []*nut{goc}
	for {
		t, err := d.Token()
		if err == io.EOF {
			return goc, nil
		}
		if err != nil {
			return nil, err
		}
		dinh := chong[len(chong)-1]
		switch x := t.(type) {
		case xml.StartElement:
			n := &nut{ten: x.Name.Local}
			if x.Name.Space == nsToan {
				n.ten = "m:" + n.ten
			}
			for _, a := range x.Attr {
				if n.tt == nil {
					n.tt = map[string]string{}
				}
				n.tt[a.Name.Local] = a.Value
			}
			dinh.con = append(dinh.con, n)
			if len(chong) > 400 {
				return nil, errors.New("file lồng quá sâu")
			}
			chong = append(chong, n)
		case xml.EndElement:
			chong = chong[:len(chong)-1]
		case xml.CharData:
			if dinh.ten == "t" || dinh.ten == "m:t" {
				dinh.chu += string(x)
			}
		}
	}
}

func (n *nut) mot(ten ...string) *nut {
	for _, t := range ten {
		if n == nil {
			return nil
		}
		var k *nut
		for _, c := range n.con {
			if c.ten == t {
				k = c
				break
			}
		}
		n = k
	}
	return n
}

func (n *nut) val() string {
	if n == nil {
		return ""
	}
	return n.tt["val"]
}

// bat: thẻ bật tắt của Word. Có mặt mà không ghi giá trị là bật.
func (n *nut) bat() bool {
	if n == nil {
		return false
	}
	v, co := n.tt["val"]
	return !co || v != "0" && v != "false" && v != "none"
}

func (n *nut) quet(f func(*nut) bool) {
	for _, c := range n.con {
		if f(c) {
			c.quet(f)
		}
	}
}

// ---- Dòng chữ có định dạng ----

type kieu struct {
	dam, nghieng, gach bool
	viTri              int8 // 1: chỉ số trên, -1: chỉ số dưới
	to                 bool // tô nền
	mau                string
	toan               bool
	anh                []byte
}

// kyTu là một chữ kèm định dạng. Hình là chữ U+FFFC, công thức là chuỗi $…$ có cờ toan.
type kyTu struct {
	r rune
	k *kieu
}

type dong []kyTu

func (d dong) chu() string {
	var b strings.Builder
	for _, x := range d {
		switch {
		case x.k.toan: // không để dấu trong công thức bị nhận nhầm thành phương án
			b.WriteRune('\u2063')
		case x.r == '\t' || x.r == '\u00a0':
			b.WriteByte(' ')
		default:
			b.WriteRune(x.r)
		}
	}
	return b.String()
}

// cat đổi vị trí byte trong chu() sang vị trí chữ.
func (d dong) viTri(i int) int {
	n := 0
	for j := range d.chu() {
		if j >= i {
			return n
		}
		n++
	}
	return len(d)
}

func (d dong) gon() dong {
	trang := func(x kyTu) bool { return !x.k.toan && strings.ContainsRune(" \t\u00a0", x.r) }
	for len(d) > 0 && trang(d[0]) {
		d = d[1:]
	}
	for len(d) > 0 && trang(d[len(d)-1]) {
		d = d[:len(d)-1]
	}
	return d
}

func (d dong) moi(f func(kyTu) bool) bool {
	co := false
	for _, x := range d {
		if x.r == ' ' || x.r == '\t' || x.r == '\u00a0' || x.k.toan || x.r == '\ufffc' {
			continue
		}
		co = true
		if !f(x) {
			return false
		}
	}
	return co
}

// html đổi ra dạng lưu trong đề: chữ đã thoát ký tự và sáu thẻ định dạng.
func (d dong) html() string {
	var b strings.Builder
	for i := 0; i < len(d); {
		k := d[i].k
		var s strings.Builder
		for ; i < len(d) && giongKieu(d[i].k, k); i++ {
			switch d[i].r {
			case '\ufffc':
			case '\t':
				s.WriteString("  ")
			default:
				s.WriteRune(d[i].r)
			}
		}
		x := html.EscapeString(s.String())
		if !k.toan && strings.TrimSpace(x) != "" {
			for _, t := range []struct {
				co bool
				t  string
			}{{k.dam, "b"}, {k.nghieng, "i"}, {k.gach, "u"}, {k.viTri > 0, "sup"}, {k.viTri < 0, "sub"}} {
				if t.co {
					x = "<" + t.t + ">" + x + "</" + t.t + ">"
				}
			}
		}
		b.WriteString(x)
	}
	return strings.TrimSpace(b.String())
}

func giongKieu(a, b *kieu) bool {
	return a == b || a.dam == b.dam && a.nghieng == b.nghieng && a.gach == b.gach && a.viTri == b.viTri && a.toan == b.toan
}

func (d dong) hinh() (r [][]byte) {
	for _, x := range d {
		if x.r == '\ufffc' && x.k.anh != nil {
			r = append(r, x.k.anh)
		}
	}
	return
}

// ---- Đọc file ----

type capSo struct {
	dang, mau string
	dau       int
}

type taiLieu struct {
	quanHe  map[string]string
	tep     map[string]*zip.File
	so      map[string]map[string]capSo // numId -> cấp -> cách đánh số
	truuSo  map[string]string           // numId -> abstractNum, để các danh sách nối tiếp nhau
	kieuSo  map[string][2]string        // kiểu đoạn -> numId, cấp
	dem     map[string]map[string]int
	hinhHoi int // hình vector hoặc MathType không đọc được, tính theo dòng đang đọc
}

const lonNhat = 200 << 20

func (t *taiLieu) doc(ten string) (*nut, error) {
	f := t.tep[ten]
	if f == nil {
		return &nut{}, nil
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return docXML(io.LimitReader(r, lonNhat))
}

type khoi struct {
	d    []dong
	bang [][]string // chữ trong từng ô, khi khối này là một bảng
	hoi  int
}

func docFile(b []byte) ([]khoi, error) {
	t, than, err := moFile(b)
	if err != nil {
		return nil, err
	}
	return t.docKhoi(than), nil
}

// moFile mở file và trả về phần thân của văn bản.
func moFile(b []byte) (*taiLieu, *nut, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, nil, ErrKhongPhaiWord
	}
	t := &taiLieu{quanHe: map[string]string{}, tep: map[string]*zip.File{}, so: map[string]map[string]capSo{}, truuSo: map[string]string{}, kieuSo: map[string][2]string{}, dem: map[string]map[string]int{}}
	for _, f := range z.File {
		t.tep[f.Name] = f
	}
	if t.tep["word/document.xml"] == nil {
		return nil, nil, ErrKhongPhaiWord
	}
	if q, err := t.doc("word/_rels/document.xml.rels"); err == nil {
		q.quet(func(n *nut) bool {
			if n.ten == "Relationship" && n.tt["TargetMode"] != "External" {
				d := n.tt["Target"]
				if strings.HasPrefix(d, "/") {
					t.quanHe[n.tt["Id"]] = strings.TrimPrefix(d, "/")
				} else {
					t.quanHe[n.tt["Id"]] = path.Join("word", d)
				}
			}
			return true
		})
	}
	t.docDanhSo()
	g, err := t.doc("word/document.xml")
	if err != nil {
		return nil, nil, ErrKhongPhaiWord
	}
	than := g.mot("document", "body")
	if than == nil {
		return nil, nil, ErrKhongPhaiWord
	}
	return t, than, nil
}

func (t *taiLieu) docDanhSo() {
	g, err := t.doc("word/numbering.xml")
	if err != nil {
		return
	}
	truu := map[string]map[string]capSo{}
	cap := func(n *nut) capSo {
		c := capSo{dang: n.mot("numFmt").val(), mau: n.mot("lvlText").val(), dau: 1}
		if s, err := strconv.Atoi(n.mot("start").val()); err == nil {
			c.dau = s
		}
		return c
	}
	g.quet(func(n *nut) bool {
		switch n.ten {
		case "abstractNum":
			m := map[string]capSo{}
			for _, c := range n.con {
				if c.ten == "lvl" {
					m[c.tt["ilvl"]] = cap(c)
				}
			}
			truu[n.tt["abstractNumId"]] = m
			return false
		case "num":
			id, a := n.tt["numId"], n.mot("abstractNumId").val()
			m := map[string]capSo{}
			for k, v := range truu[a] {
				m[k] = v
			}
			rieng := false
			for _, c := range n.con {
				if c.ten != "lvlOverride" {
					continue
				}
				k := c.tt["ilvl"]
				x := m[k]
				if l := c.mot("lvl"); l != nil {
					x = cap(l)
				}
				if s, err := strconv.Atoi(c.mot("startOverride").val()); err == nil {
					x.dau, rieng = s, true
				}
				m[k] = x
			}
			t.so[id], t.truuSo[id] = m, "a"+a
			if rieng {
				t.truuSo[id] = "n" + id
			}
			return false
		}
		return true
	})
	if g, err = t.doc("word/styles.xml"); err == nil {
		g.quet(func(n *nut) bool {
			if n.ten == "style" {
				if p := n.mot("pPr", "numPr"); p != nil {
					t.kieuSo[n.tt["styleId"]] = [2]string{p.mot("numId").val(), p.mot("ilvl").val()}
				}
				return false
			}
			return true
		})
	}
}

func soThanhChu(n int, dang string) string {
	switch dang {
	case "upperLetter", "lowerLetter":
		if n < 1 || n > 26 {
			return "?"
		}
		if dang == "upperLetter" {
			return string(rune('A' + n - 1))
		}
		return string(rune('a' + n - 1))
	case "upperRoman", "lowerRoman":
		s := ""
		for _, x := range []struct {
			n int
			s string
		}{{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}} {
			for n >= x.n {
				s, n = s+x.s, n-x.n
			}
		}
		if dang == "lowerRoman" {
			return strings.ToLower(s)
		}
		return s
	case "bullet", "none":
		return ""
	}
	return strconv.Itoa(n)
}

// nhanSo dựng lại phần số tự động ở đầu đoạn, như “Câu 3.” hay “B.”, vì Word không lưu nó thành chữ.
func (t *taiLieu) nhanSo(p *nut) string {
	id, cap := "", "0"
	if n := p.mot("pPr", "numPr"); n != nil {
		id = n.mot("numId").val()
		if c := n.mot("ilvl").val(); c != "" {
			cap = c
		}
	} else if k, co := t.kieuSo[p.mot("pPr", "pStyle").val()]; co {
		id = k[0]
		if k[1] != "" {
			cap = k[1]
		}
	}
	m := t.so[id]
	x, co := m[cap]
	if id == "" || id == "0" || !co {
		return ""
	}
	ten := t.truuSo[id]
	d := t.dem[ten]
	if d == nil {
		d = map[string]int{}
		t.dem[ten] = d
	}
	if _, co := d[cap]; !co {
		d[cap] = x.dau - 1
	}
	d[cap]++
	c, _ := strconv.Atoi(cap)
	for i := c + 1; i < 10; i++ {
		delete(d, strconv.Itoa(i))
	}
	if x.dang == "bullet" || x.dang == "none" {
		return ""
	}
	s := x.mau
	for i := 0; i <= c; i++ {
		k := strconv.Itoa(i)
		s = strings.ReplaceAll(s, "%"+strconv.Itoa(i+1), soThanhChu(max(d[k], 1), m[k].dang))
	}
	return s
}

func (t *taiLieu) docKhoi(g *nut) (r []khoi) {
	for _, n := range g.con {
		switch n.ten {
		case "p":
			t.hinhHoi = 0
			d := t.docDoan(n)
			r = append(r, khoi{d: d, hoi: t.hinhHoi})
		case "tbl":
			b := khoi{}
			t.hinhHoi = 0
			for _, h := range n.con {
				if h.ten != "tr" {
					continue
				}
				var o []string
				for _, c := range h.con {
					if c.ten != "tc" {
						continue
					}
					var s []string
					for _, k := range t.docKhoi(c) {
						b.d = append(b.d, k.d...)
						for _, d := range k.d {
							s = append(s, strings.TrimSpace(d.chu()))
						}
					}
					o = append(o, strings.TrimSpace(strings.Join(s, " ")))
				}
				b.bang = append(b.bang, o)
			}
			r = append(r, b)
		case "sdt":
			if c := n.mot("sdtContent"); c != nil {
				r = append(r, t.docKhoi(c)...)
			}
		case "ins", "smartTag", "customXml":
			r = append(r, t.docKhoi(n)...)
		}
	}
	return
}

func docKieu(rp *nut) *kieu {
	k := &kieu{}
	if rp == nil {
		return k
	}
	k.dam, k.nghieng, k.gach = rp.mot("b").bat(), rp.mot("i").bat(), rp.mot("u") != nil && rp.mot("u").bat()
	switch rp.mot("vertAlign").val() {
	case "superscript":
		k.viTri = 1
	case "subscript":
		k.viTri = -1
	}
	if h := rp.mot("highlight").val(); h != "" && h != "none" {
		k.to = true
	}
	if s := rp.mot("shd"); s != nil {
		if f := strings.ToUpper(s.tt["fill"]); f != "" && f != "AUTO" && f != "FFFFFF" {
			k.to = true
		}
	}
	if m := strings.ToUpper(rp.mot("color").val()); m != "AUTO" && m != "000000" {
		k.mau = m
	}
	return k
}

// docDoan trả về các dòng của một đoạn; xuống dòng bằng Shift+Enter cũng tách thành dòng mới.
func (t *taiLieu) docDoan(p *nut) (r []dong) {
	var d dong
	viet := func(s string, k *kieu) {
		for _, c := range s {
			d = append(d, kyTu{c, k})
		}
	}
	if s := t.nhanSo(p); s != "" {
		viet(s+" ", docKieu(p.mot("pPr", "rPr")))
	}
	var di func(n *nut)
	chay := func(n *nut) {
		k := docKieu(n.mot("rPr"))
		for _, c := range n.con {
			switch c.ten {
			case "t":
				viet(c.chu, k)
			case "tab":
				viet("\t", k)
			case "noBreakHyphen":
				viet("-", k)
			case "br", "cr":
				if c.tt["type"] == "" || c.tt["type"] == "textWrapping" {
					r, d = append(r, d), nil
				}
			case "sym":
				if x, err := strconv.ParseUint(c.tt["char"], 16, 32); err == nil {
					viet(kyHieu(rune(x)), k)
				}
			case "drawing", "pict", "object":
				t.docHinh(c, &d)
			case "AlternateContent":
				if x := c.mot("Choice"); x != nil {
					t.docHinh(x, &d)
				}
			}
		}
	}
	di = func(n *nut) {
		for _, c := range n.con {
			switch c.ten {
			case "r":
				chay(c)
			case "m:oMath":
				viet("$"+strings.TrimSpace(latex(c))+"$", &kieu{toan: true})
			case "m:oMathPara", "hyperlink", "ins", "smartTag", "sdt", "sdtContent", "fldSimple", "customXml", "moveTo":
				di(c)
			}
		}
	}
	di(p)
	return append(r, d)
}

func (t *taiLieu) docHinh(n *nut, d *dong) {
	n.quet(func(c *nut) bool {
		id := ""
		switch c.ten {
		case "blip":
			id = c.tt["embed"]
		case "imagedata":
			id = c.tt["id"]
		case "txbxContent", "Fallback":
			return false
		}
		if id == "" {
			return true
		}
		f := t.tep[t.quanHe[id]]
		if f == nil {
			return true
		}
		switch strings.ToLower(path.Ext(f.Name)) {
		case ".png", ".jpg", ".jpeg", ".gif":
			if r, err := f.Open(); err == nil {
				b, err := io.ReadAll(io.LimitReader(r, 40<<20))
				r.Close()
				if err == nil {
					*d = append(*d, kyTu{'\ufffc', &kieu{anh: b}})
					return true
				}
			}
		}
		t.hinhHoi++
		return true
	})
}

// kyHieu đổi vài ký tự hay gặp của phông Symbol và Wingdings.
func kyHieu(r rune) string {
	if r >= 0xf000 && r <= 0xf0ff {
		r -= 0xf000
	}
	if s, co := map[rune]string{0x61: "α", 0x62: "β", 0x67: "γ", 0x64: "δ", 0x44: "Δ", 0x70: "π", 0x71: "θ", 0x6c: "λ", 0x6d: "μ", 0x57: "Ω", 0xb0: "°", 0xb1: "±", 0xb4: "×", 0xa3: "≤", 0xb3: "≥", 0xb9: "≠", 0xd0: "∠", 0x5e: "⊥", 0xce: "∈", 0xe0: "→", 0xae: "→", 0xde: "⇒", 0xdb: "⇔", 0xd7: "⋅", 0xa5: "∞", 0xd6: "√", 0x7e: "∼", 0xbb: "≈"}[r]; co {
		return s
	}
	if r < 32 {
		return ""
	}
	return fmt.Sprintf("%c", r)
}
