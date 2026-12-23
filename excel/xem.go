package excel

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// Đọc file Excel học sinh nộp để giáo viên xem ngay khi chấm. Chỉ trả về chữ, số và kiểu ô; trang web tự vẽ lại.

const (
	xemHang, xemCot = 200, 40
	xemTrang        = 12
	xemLau          = 8 * time.Second
)

type BangXem struct {
	Trang  []TrangXem `json:"trang"`
	Kieu   []KieuO    `json:"kieu"`
	BieuDo []BieuDo   `json:"bieu_do,omitempty"`
}

type TrangXem struct {
	Ten  string    `json:"ten"`
	Rong []float64 `json:"rong"` // bề rộng cột, theo số chữ
	Hang [][]OXem  `json:"hang"`
	Gop  [][4]int  `json:"gop,omitempty"`  // hàng, cột, số hàng, số cột
	Hinh []string  `json:"hinh,omitempty"` // data URL
	Cat  bool      `json:"cat,omitempty"`  // bảng lớn, chỉ hiện phần đầu
}

type OXem struct {
	Chu     string `json:"c,omitempty"`
	CongThu string `json:"f,omitempty"`
	Kieu    int    `json:"k,omitempty"` // vị trí trong BangXem.Kieu
	So      bool   `json:"s,omitempty"`
}

type KieuO struct {
	Dam     bool    `json:"dam,omitempty"`
	Nghieng bool    `json:"nghieng,omitempty"`
	Gach    bool    `json:"gach,omitempty"`
	Vien    bool    `json:"vien,omitempty"`
	Xuong   bool    `json:"xuong,omitempty"`
	Mau     string  `json:"mau,omitempty"`
	Nen     string  `json:"nen,omitempty"`
	Canh    string  `json:"canh,omitempty"`
	Co      float64 `json:"co,omitempty"`
}

type BieuDo struct {
	Loai   string   `json:"loai"` // cot, thanh, duong, tron, vung, diem, khac
	TieuDe string   `json:"tieu_de,omitempty"`
	TrucX  string   `json:"truc_x,omitempty"`
	TrucY  string   `json:"truc_y,omitempty"`
	Nhan   []string `json:"nhan"`
	Chuoi  []Chuoi  `json:"chuoi"`
}

type Chuoi struct {
	Ten string    `json:"ten,omitempty"`
	So  []float64 `json:"so"`
}

var (
	ErrKhongXemDuoc = errors.New("file này hỏng, có mật khẩu, hoặc không phải Excel .xlsx")
	reMau           = regexp.MustCompile(`^[0-9A-Fa-f]{6}$`)
)

func XemBang(b []byte) (r *BangXem, err error) {
	defer func() { // file lạ có thể làm thư viện đọc hỏng giữa chừng
		if recover() != nil {
			r, err = nil, ErrKhongXemDuoc
		}
	}()
	f, err := excelize.OpenReader(bytes.NewReader(b), excelize.Options{UnzipSizeLimit: 120 << 20, UnzipXMLSizeLimit: 16 << 20, MaxCalcIterations: 20})
	if err != nil {
		return nil, ErrKhongXemDuoc
	}
	defer f.Close()
	r = &BangXem{Kieu: []KieuO{{}}, Trang: []TrangXem{}}
	het := time.Now().Add(xemLau)
	kieu := map[int]int{0: 0}
	for _, ten := range f.GetSheetList() {
		if hien, _ := f.GetSheetVisible(ten); !hien || len(r.Trang) == xemTrang {
			continue
		}
		r.Trang = append(r.Trang, xemTrangTinh(f, ten, r, kieu, het))
	}
	r.BieuDo = docBieuDo(b)
	return r, nil
}

func xemTrangTinh(f *excelize.File, ten string, r *BangXem, kieu map[int]int, het time.Time) TrangXem {
	t := TrangXem{Ten: ten, Rong: []float64{}, Hang: [][]OXem{}}
	hang, cot := 0, 0
	if d, err := f.GetSheetDimension(ten); err == nil {
		o := strings.Split(d, ":")
		if c, h, err := excelize.CellNameToCoordinates(o[len(o)-1]); err == nil {
			hang, cot = h, c
		}
	}
	if ds, err := f.GetRows(ten); err == nil { // vùng ghi trong file có khi thiếu
		hang = max(hang, len(ds))
		for _, x := range ds {
			cot = max(cot, len(x))
		}
	}
	hangCuoi, cotCuoi := 0, 0
	for h := 1; h <= min(hang, xemHang); h++ {
		var d []OXem
		for c := 1; c <= min(cot, xemCot); c++ {
			o := xemO(f, ten, c, h, r, kieu, het)
			if o != (OXem{}) {
				hangCuoi, cotCuoi = h, max(cotCuoi, c)
			}
			d = append(d, o)
		}
		t.Hang = append(t.Hang, d)
	}
	t.Cat = hang > xemHang && hangCuoi == xemHang || cot > xemCot && cotCuoi == xemCot || time.Now().After(het)
	t.Hang = t.Hang[:hangCuoi]
	for i := range t.Hang {
		t.Hang[i] = t.Hang[i][:cotCuoi]
	}
	for c := 1; c <= cotCuoi; c++ {
		n, _ := excelize.ColumnNumberToName(c)
		w, _ := f.GetColWidth(ten, n)
		t.Rong = append(t.Rong, min(max(w, 1), 80))
	}
	if ds, err := f.GetMergeCells(ten, true); err == nil {
		for _, m := range ds {
			c1, h1, e1 := excelize.CellNameToCoordinates(m.GetStartAxis())
			c2, h2, e2 := excelize.CellNameToCoordinates(m.GetEndAxis())
			if e1 == nil && e2 == nil && h1 <= hangCuoi && c1 <= cotCuoi {
				t.Gop = append(t.Gop, [4]int{h1 - 1, c1 - 1, min(h2, hangCuoi) - h1 + 1, min(c2, cotCuoi) - c1 + 1})
			}
		}
	}
	if os, err := f.GetPictureCells(ten); err == nil {
		for _, o := range os {
			ps, _ := f.GetPictures(ten, o)
			for _, p := range ps {
				if s, err := AnhNho(p.File, 900); err == nil && len(t.Hinh) < 6 {
					t.Hinh = append(t.Hinh, s)
				}
			}
		}
	}
	return t
}

func xemO(f *excelize.File, ten string, c, h int, r *BangXem, kieu map[int]int, het time.Time) (o OXem) {
	if time.Now().After(het) {
		return
	}
	n, _ := excelize.CoordinatesToCellName(c, h)
	o.Chu, _ = f.GetCellValue(ten, n)
	if ct, _ := f.GetCellFormula(ten, n); ct != "" {
		o.CongThu = "=" + strings.TrimPrefix(ct, "=")
		if o.Chu == "" { // file không lưu sẵn kết quả
			o.Chu, _ = f.CalcCellValue(ten, n)
		}
	}
	if o.Chu != "" {
		if l, _ := f.GetCellType(ten, n); l == excelize.CellTypeUnset || l == excelize.CellTypeNumber || l == excelize.CellTypeFormula {
			_, err := strconv.ParseFloat(strings.NewReplacer(",", "", "%", "", " ", "").Replace(o.Chu), 64)
			o.So = err == nil
		}
	}
	if len([]rune(o.Chu)) > 2000 {
		o.Chu = string([]rune(o.Chu)[:2000]) + "…"
	}
	id, _ := f.GetCellStyle(ten, n)
	k, co := kieu[id]
	if !co {
		k = 0
		if x := docKieuO(f, id); x != (KieuO{}) {
			if k = slices.Index(r.Kieu, x); k < 0 {
				k = len(r.Kieu)
				r.Kieu = append(r.Kieu, x)
			}
		}
		kieu[id] = k
	}
	o.Kieu = k
	return
}

func docKieuO(f *excelize.File, id int) (k KieuO) {
	s, err := f.GetStyle(id)
	if err != nil || s == nil {
		return
	}
	mau := func(hex string, chiSo int, chuDe *int, tint float64) string {
		m := f.GetBaseColor(hex, chiSo, chuDe)
		if len(m) == 8 {
			m = m[2:]
		}
		if !reMau.MatchString(m) {
			return ""
		}
		if tint != 0 {
			if m = excelize.ThemeColor(m, tint); len(m) == 8 {
				m = m[2:]
			}
		}
		return "#" + strings.ToLower(m)
	}
	if x := s.Font; x != nil {
		k.Dam, k.Nghieng, k.Gach = x.Bold, x.Italic, x.Underline != "" && x.Underline != "none"
		if k.Mau = mau(x.Color, x.ColorIndexed, x.ColorTheme, x.ColorTint); k.Mau == "#000000" {
			k.Mau = ""
		}
		if x.Size > 0 && x.Size != 11 {
			k.Co = min(max(x.Size, 6), 36)
		}
	}
	if s.Fill.Type == "pattern" && s.Fill.Pattern > 0 && len(s.Fill.Color) > 0 {
		k.Nen = mau(s.Fill.Color[0], 0, nil, 0)
	}
	for _, v := range s.Border {
		k.Vien = k.Vien || v.Style > 0 && !strings.HasPrefix(v.Type, "diagonal")
	}
	if a := s.Alignment; a != nil {
		k.Xuong = a.WrapText
		switch a.Horizontal {
		case "center", "centerContinuous":
			k.Canh = "center"
		case "right":
			k.Canh = "right"
		case "left":
			k.Canh = "left"
		}
	}
	return
}

// ---- Biểu đồ: lấy loại, tiêu đề và số liệu Excel đã lưu sẵn trong file ----

type nutXML struct {
	XMLName xml.Name
	TT      []xml.Attr `xml:",any,attr"`
	Con     []nutXML   `xml:",any"`
	Chu     string     `xml:",chardata"`
}

func (n *nutXML) mot(ten ...string) *nutXML {
	for _, t := range ten {
		if n == nil {
			return nil
		}
		i := slices.IndexFunc(n.Con, func(c nutXML) bool { return c.XMLName.Local == t })
		if i < 0 {
			return nil
		}
		n = &n.Con[i]
	}
	return n
}

func (n *nutXML) val() string {
	if n != nil {
		for _, a := range n.TT {
			if a.Name.Local == "val" {
				return a.Value
			}
		}
	}
	return ""
}

// chuHien gom chữ của các thẻ <a:t>, hoặc các ô đã lưu của một tham chiếu.
func (n *nutXML) chuHien() string {
	if n == nil {
		return ""
	}
	if n.XMLName.Local == "t" || n.XMLName.Local == "v" {
		return n.Chu
	}
	s := ""
	for i := range n.Con {
		s += n.Con[i].chuHien()
	}
	return s
}

func (n *nutXML) diem() (ds []string) {
	if n == nil {
		return
	}
	for _, g := range []string{"strRef", "numRef", ""} {
		x := n
		if g != "" {
			if x = n.mot(g); x == nil {
				continue
			}
		}
		for _, l := range []string{"strCache", "numCache", "strLit", "numLit"} {
			c := x.mot(l)
			if c == nil {
				continue
			}
			for _, p := range c.Con {
				if p.XMLName.Local != "pt" {
					continue
				}
				i := 0
				for _, a := range p.TT {
					if a.Name.Local == "idx" {
						i, _ = strconv.Atoi(a.Value)
					}
				}
				if i < 0 || i > 200 {
					continue
				}
				for len(ds) <= i {
					ds = append(ds, "")
				}
				ds[i] = p.mot("v").chuHien()
			}
			return
		}
	}
	return
}

var (
	reBieuDo = regexp.MustCompile(`^xl/charts/chart\d*\.xml$`)
	loaiBD   = map[string]string{"barChart": "cot", "bar3DChart": "cot", "lineChart": "duong", "line3DChart": "duong", "pieChart": "tron", "pie3DChart": "tron", "doughnutChart": "tron", "ofPieChart": "tron", "areaChart": "vung", "area3DChart": "vung", "scatterChart": "diem"}
)

func docBieuDo(b []byte) (ds []BieuDo) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return
	}
	for _, f := range z.File {
		if !reBieuDo.MatchString(f.Name) || len(ds) == 8 {
			continue
		}
		r, err := f.Open()
		if err != nil {
			continue
		}
		var goc nutXML
		err = xml.NewDecoder(io.LimitReader(r, 4<<20)).Decode(&goc)
		r.Close()
		if err == nil {
			ds = append(ds, motBieuDo(&goc))
		}
	}
	return
}

func motBieuDo(goc *nutXML) BieuDo {
	d := BieuDo{Loai: "khac", Nhan: []string{}, Chuoi: []Chuoi{}}
	bd := goc.mot("chart")
	d.TieuDe = strings.TrimSpace(bd.mot("title").chuHien())
	vung := bd.mot("plotArea")
	if vung == nil {
		return d
	}
	for i := range vung.Con {
		x := &vung.Con[i]
		switch x.XMLName.Local {
		case "catAx", "dateAx":
			d.TrucX = strings.TrimSpace(x.mot("title").chuHien())
		case "valAx":
			if t := strings.TrimSpace(x.mot("title").chuHien()); d.TrucY == "" {
				d.TrucY = t
			}
		}
		l := loaiBD[x.XMLName.Local]
		if l == "" {
			continue
		}
		if l == "cot" && x.mot("barDir").val() == "bar" {
			l = "thanh"
		}
		if d.Loai == "khac" {
			d.Loai = l
		}
		for j := range x.Con {
			s := &x.Con[j]
			if s.XMLName.Local != "ser" || len(d.Chuoi) == 10 {
				continue
			}
			c := Chuoi{Ten: strings.Join(s.mot("tx").diem(), " "), So: []float64{}}
			if c.Ten == "" {
				c.Ten = s.mot("tx", "v").chuHien()
			}
			nhan, so := s.mot("cat").diem(), s.mot("val").diem()
			if l == "diem" {
				nhan, so = s.mot("xVal").diem(), s.mot("yVal").diem()
			}
			for _, v := range so {
				n, _ := strconv.ParseFloat(v, 64)
				c.So = append(c.So, n)
			}
			if len(nhan) > len(d.Nhan) {
				d.Nhan = nhan
			}
			d.Chuoi = append(d.Chuoi, c)
		}
	}
	return d
}
