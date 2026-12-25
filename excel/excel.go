// Package excel đọc ngân hàng câu hỏi, danh sách thí sinh và viết các file Excel mẫu, bảng điểm.
package excel

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"

	_ "image/gif"

	"github.com/xuri/excelize/v2"
	xdraw "golang.org/x/image/draw"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

var ErrKhongPhaiExcel = errors.New("không đọc được file này; hãy lưu ở dạng Excel .xlsx rồi thử lại")

// khongDau đưa tiêu đề cột về chữ thường không dấu để so khớp.
func khongDau(s string) string {
	bo := map[string]string{
		"a": "àáảãạăằắẳẵặâầấẩẫậ", "e": "èéẻẽẹêềếểễệ", "i": "ìíỉĩị", "o": "òóỏõọôồốổỗộơờớởỡợ",
		"u": "ùúủũụưừứửữự", "y": "ỳýỷỹỵ", "d": "đ",
	}
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		thay := string(r)
		for k, v := range bo {
			if strings.ContainsRune(v, r) {
				thay = k
				break
			}
		}
		if unicode.Is(unicode.Mn, r) {
			continue // dấu tổ hợp (Unicode tổ hợp hay gặp khi gõ trên máy Mac)
		}
		b.WriteString(thay)
	}
	return strings.Join(strings.FieldsFunc(b.String(), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

type bang struct {
	f    *excelize.File
	ten  string
	hang [][]string
	cot  map[string]int
	dau  int // dòng tiêu đề, tính từ 0
	anh  map[string][]byte
	o2   [][]string // HTML từng ô, khi bảng được dán vào chứ không đọc từ file
}

// moBang mở sheet đầu tiên có dòng tiêu đề chứa đủ các cột bắt buộc.
func moBang(r io.Reader, tenCot map[string]string, batBuoc ...string) (*bang, error) {
	f, err := excelize.OpenReader(r, excelize.Options{UnzipSizeLimit: 2 << 30})
	if err != nil {
		return nil, ErrKhongPhaiExcel
	}
	for _, sh := range f.GetSheetList() {
		hang, err := f.GetRows(sh)
		if err != nil {
			continue
		}
		for i := 0; i < len(hang) && i < 15; i++ {
			cot := map[string]int{}
			for j, o := range hang[i] {
				if k, co := tenCot[khongDau(o)]; co {
					if _, trung := cot[k]; !trung {
						cot[k] = j
					}
				}
			}
			du := true
			for _, b := range batBuoc {
				_, co := cot[b]
				du = du && co
			}
			if du {
				b := &bang{f: f, ten: sh, hang: hang, cot: cot, dau: i, anh: map[string][]byte{}}
				b.docAnh()
				return b, nil
			}
		}
	}
	return nil, fmt.Errorf("không tìm thấy dòng tiêu đề có đủ các cột: %s. Hãy dùng file mẫu", strings.Join(batBuoc, ", "))
}

func (b *bang) docAnh() {
	os, err := b.f.GetPictureCells(b.ten)
	if err != nil {
		return
	}
	for _, o := range os {
		if ps, err := b.f.GetPictures(b.ten, o); err == nil && len(ps) > 0 {
			b.anh[o] = ps[0].File
		}
	}
}

func (b *bang) o(hang int, cot string) string {
	j, co := b.cot[cot]
	if !co {
		return ""
	}
	n, _ := excelize.CoordinatesToCellName(j+1, hang+1)
	return n
}

func (b *bang) chu(hang int, cot string) string {
	j, co := b.cot[cot]
	if !co || j >= len(b.hang[hang]) {
		return ""
	}
	return strings.TrimSpace(b.hang[hang][j])
}

// html giữ lại chữ đậm, nghiêng, gạch chân, chỉ số trên/dưới đã định dạng trong ô.
func (b *bang) html(hang int, cot string) string {
	if b.o2 != nil {
		if j, co := b.cot[cot]; co && j < len(b.o2[hang]) {
			return b.o2[hang][j]
		}
		return ""
	}
	doan, err := b.f.GetCellRichText(b.ten, b.o(hang, cot))
	coKieu := false
	for _, d := range doan {
		coKieu = coKieu || d.Font != nil
	}
	if err != nil || !coKieu {
		return xuongDong(html.EscapeString(b.chu(hang, cot)))
	}
	var s strings.Builder
	for _, d := range doan {
		x := xuongDong(html.EscapeString(d.Text))
		if d.Font != nil && strings.TrimSpace(d.Text) != "" {
			boc := func(co bool, the string) {
				if co {
					x = "<" + the + ">" + x + "</" + the + ">"
				}
			}
			boc(d.Font.Bold, "b")
			boc(d.Font.Italic, "i")
			boc(d.Font.Underline != "" && d.Font.Underline != "none", "u")
			boc(d.Font.VertAlign == "superscript", "sup")
			boc(d.Font.VertAlign == "subscript", "sub")
		}
		s.WriteString(x)
	}
	return strings.TrimSpace(s.String())
}

func xuongDong(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "<br>")
}

func (b *bang) hinh(hang int, cot string, rong int) (string, error) {
	du := b.anh[b.o(hang, cot)]
	if du == nil {
		return "", nil
	}
	loai, du, err := thuNho(du, rong, rong)
	if err != nil {
		return "", err
	}
	return "data:" + loai + ";base64," + base64.StdEncoding.EncodeToString(du), nil
}

// thuNho giữ nguyên ảnh đã đủ nhỏ, còn lại thu về khung cho phép.
func thuNho(b []byte, rong, cao int) (string, []byte, error) {
	c, kieu, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return "", nil, errors.New("hình không đọc được, hãy dùng PNG hoặc JPG")
	}
	if c.Width > 12000 || c.Height > 12000 {
		return "", nil, errors.New("hình quá lớn")
	}
	if c.Width <= rong && c.Height <= cao && len(b) < 600<<10 && kieu != "gif" {
		return "image/" + kieu, b, nil
	}
	anh, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return "", nil, errors.New("hình không đọc được, hãy dùng PNG hoặc JPG")
	}
	tl := min(1, float64(rong)/float64(c.Width), float64(cao)/float64(c.Height))
	m := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(c.Width)*tl)), max(1, int(float64(c.Height)*tl))))
	draw.Draw(m, m.Bounds(), image.White, image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(m, m.Bounds(), anh, anh.Bounds(), xdraw.Over, nil)
	var r bytes.Buffer
	if kieu == "png" {
		if png.Encode(&r, m) == nil && r.Len() < 600<<10 {
			return "image/png", r.Bytes(), nil
		}
		r.Reset()
	}
	err = jpeg.Encode(&r, m, &jpeg.Options{Quality: 85})
	return "image/jpeg", r.Bytes(), err
}

var cotCauHoi = map[string]string{
	"cau": "cau", "stt": "cau", "so cau": "cau", "loai": "loai", "loai cau": "loai", "dang": "loai",
	"noi dung": "noi dung", "cau hoi": "noi dung", "noi dung cau hoi": "noi dung",
	"a": "a", "b": "b", "c": "c", "d": "d", "e": "e", "f": "f",
	"phuong an a": "a", "phuong an b": "b", "phuong an c": "c", "phuong an d": "d",
	"dap an": "dap an", "dap an dung": "dap an", "diem": "diem", "hinh": "hinh", "hinh anh": "hinh",
	"nop bai": "nop", "cach nop bai": "nop", "cach nhan bai": "nop", "tieu chi": "tieu chi", "tieu chi cham": "tieu chi", "cac y cham": "tieu chi",
	"nhom": "nhom", "doan dan": "dan", "doan dan chung": "dan", "khong dao": "khong dao",
}

func DocCauHoi(r io.Reader) ([]CauHoi, error) {
	b, err := moBang(r, cotCauHoi, "noi dung", "dap an")
	if err != nil {
		if errors.Is(err, ErrKhongPhaiExcel) {
			return nil, err
		}
		return nil, errors.New("không tìm thấy dòng tiêu đề có cột “Nội dung” và “Đáp án”. Hãy dùng file mẫu")
	}
	ds, loi := b.docCau()
	return ds, gop(loi)
}

func (b *bang) docCau() (ds []CauHoi, loi []string) {
	var err error
	for h := b.dau + 1; h < len(b.hang); h++ {
		_, coHinh := b.anh[b.o(h, "noi dung")]
		_, coHinh2 := b.anh[b.o(h, "hinh")]
		if b.chu(h, "noi dung") == "" && b.chu(h, "dap an") == "" && !coHinh && !coHinh2 {
			continue
		}
		c := CauHoi{So: len(ds) + 1, NoiDung: b.html(h, "noi dung"), Nhom: khongDau(b.chu(h, "nhom")), Dan: b.html(h, "dan"), KhongDao: b.chu(h, "khong dao") != ""}
		for _, k := range []string{"hinh", "noi dung"} {
			if c.Anh == "" {
				if c.Anh, err = b.hinh(h, k, 1400); err != nil {
					loi = append(loi, fmt.Sprintf("Dòng %d: %v", h+1, err))
				}
			}
		}
		loai := docLoai(b.chu(h, "loai"), "", 0)
		for _, k := range []string{"a", "b", "c", "d", "e", "f"} {
			if loai == GhepNoi {
				b.docCap(h, k, &c)
				continue
			}
			l := LuaChon{NoiDung: b.html(h, k)}
			if l.Anh, err = b.hinh(h, k, 700); err != nil {
				loi = append(loi, fmt.Sprintf("Dòng %d: %v", h+1, err))
			}
			if l.NoiDung == "" && l.Anh == "" {
				break
			}
			c.PhuongAn = append(c.PhuongAn, l)
		}
		c.Loai = docLoai(b.chu(h, "loai"), b.chu(h, "dap an"), len(c.PhuongAn))
		if c.Loai == GhepNoi {
			for _, x := range strings.Split(b.chu(h, "dap an"), "|") { // ý nhiễu thêm vào cột phải
				if x = strings.TrimSpace(x); x != "" {
					c.Phai = append(c.Phai, LuaChon{NoiDung: html.EscapeString(x)})
				}
			}
		} else {
			c.DapAn = docDapAn(c.Loai, b.chu(h, "dap an"))
		}
		c.Diem = map[Loai]float64{TracNghiem: 0.25, DungSai: 1, TraLoiNgan: 0.5, GhepNoi: 1, TuLuan: 1, ThucHanh: 2}[c.Loai]
		if s := b.chu(h, "diem"); s != "" {
			if c.Diem, err = strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64); err != nil {
				loi = append(loi, fmt.Sprintf("Dòng %d: điểm “%s” không phải là số", h+1, s))
			}
		}
		if c.Loai == ThucHanh { // các cột A, B, C, D là các ý a, b, c, d
			c.Y = c.PhuongAn
		}
		if c.Loai == TraLoiNgan || c.Loai.ChamTay() {
			c.PhuongAn = nil
		}
		if c.Loai.ChamTay() {
			for _, d := range strings.Split(b.chu(h, "tieu chi"), "\n") {
				if strings.TrimSpace(d) != "" {
					t, _ := DocTieuChi(d)
					c.TieuChi = append(c.TieuChi, t)
				}
			}
			if len(c.TieuChi) == 0 {
				if ds := TachHuongDan(c.DapAn, c.Diem, b.chu(h, "diem") != ""); ds != nil {
					c.TieuChi, c.DapAn, c.Diem = ds, "", TongTieuChi(ds)
				}
			}
		}
		if nop := b.chu(h, "nop"); c.Loai == ThucHanh && (nop != "" || len(c.Y) > 0 || len(c.TieuChi) > 0) {
			var ro bool
			if c.Nop, c.LoaiTep, ro = DocNopBai(nop); nop != "" && !ro {
				loi = append(loi, fmt.Sprintf("Dòng %d: chưa rõ cách nộp bài “%s”. Ghi như: Word, Excel, liên kết, chấm trực tiếp", h+1, nop))
			}
		}
		ds = append(ds, c)
	}
	if len(ds) == 0 {
		loi = append(loi, "file không có câu hỏi nào dưới dòng tiêu đề")
	}
	return ds, loi
}

// docCap đọc một ô “vế trái => vế phải” của câu ghép nối.
func (b *bang) docCap(h int, k string, c *CauHoi) {
	s := b.html(h, k)
	for _, d := range []string{"=&gt;", "→", "⇒"} {
		if t, p, co := strings.Cut(s, d); co {
			t, p = strings.TrimSpace(t), strings.TrimSpace(p)
			if t != "" {
				c.PhuongAn = append(c.PhuongAn, LuaChon{NoiDung: t})
				c.DapAn += string(rune('A' + len(c.Phai)))
			}
			c.Phai = append(c.Phai, LuaChon{NoiDung: p})
			return
		}
	}
	if s != "" { // thiếu dấu => thì để lỗi hiện ở khung kiểm tra, không đoán
		c.PhuongAn = append(c.PhuongAn, LuaChon{NoiDung: s})
	}
}

func gop(loi []string) error {
	if len(loi) == 0 {
		return nil
	}
	if len(loi) > 12 {
		loi = append(loi[:12], fmt.Sprintf("… và %d lỗi khác", len(loi)-12))
	}
	return errors.New(strings.Join(loi, "\n"))
}

func docLoai(s, dapAn string, soPA int) Loai {
	switch khongDau(s) {
	case "tn", "trac nghiem", "nhieu lua chon", "i", "1":
		return TracNghiem
	case "ds", "dung sai", "ii", "2":
		return DungSai
	case "tln", "tra loi ngan", "ngan", "iii", "3":
		return TraLoiNgan
	case "gn", "ghep noi", "ghep", "noi", "iv", "4":
		return GhepNoi
	case "tl", "tu luan", "v", "5":
		return TuLuan
	case "th", "thuc hanh", "vi", "6":
		return ThucHanh
	case "":
		if soPA == 0 {
			return TraLoiNgan
		}
		if len(strings.TrimSpace(dapAn)) == 1 {
			return TracNghiem
		}
		return DungSai
	}
	return Loai(strings.ToUpper(s))
}

func docDapAn(l Loai, s string) string {
	switch l {
	case TracNghiem:
		return strings.ToUpper(strings.TrimSpace(s))
	case DungSai:
		k := khongDau(s)
		k = strings.NewReplacer("dung", "d", "sai", "s").Replace(k)
		return strings.ToUpper(strings.ReplaceAll(k, " ", ""))
	}
	return strings.TrimSpace(s)
}

var cotThiSinh = map[string]string{
	"sbd": "sbd", "so bao danh": "sbd", "ho va ten": "ten", "ho ten": "ten", "ho ten thi sinh": "ten", "ho va ten thi sinh": "ten",
	"ngay sinh": "ngay sinh", "lop": "lop", "ma truong": "truong", "ten truong": "ten truong", "truong": "ten truong",
	"phong": "phong", "phong thi": "phong", "ma de": "ma de", "ma rieng": "ma rieng", "anh": "anh", "anh the": "anh",
}

// ThiSinhExcel là một dòng danh sách; Truong là mã trường, TenTruong có thể trống.
type ThiSinhExcel struct {
	ThiSinh
	TenTruong string
}

// chiaTruong đặt mã trường cho danh sách chỉ ghi Tên trường, là mẫu chung hiện nay. Cả danh sách ghi một tên, hay không ghi, thì để nguyên:
// đó là danh sách của một trường. dong là số dòng trong file của từng em.
func chiaTruong(ds []ThiSinhExcel, dong []int) (loi []string) {
	gon := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
	ma, coMa := map[string]string{}, false
	for _, t := range ds {
		if t.Truong != "" {
			coMa = true
			if t.TenTruong != "" {
				ma[gon(t.TenTruong)] = t.Truong // file cũ có cột Mã trường
			}
		}
	}
	so := map[string]bool{}
	for _, t := range ds {
		if t.Truong == "" && t.TenTruong != "" {
			so[gon(t.TenTruong)] = true
		}
	}
	if !coMa && len(so) < 2 {
		return nil
	}
	for i := range ds {
		t := &ds[i]
		switch k := gon(t.TenTruong); {
		case t.Truong != "":
		case k == "":
			if !coMa {
				loi = append(loi, fmt.Sprintf("Dòng %d: chưa ghi tên trường, mà danh sách có nhiều trường", dong[i]))
			}
		default:
			if ma[k] == "" {
				ma[k] = fmt.Sprintf("TRUONG%d", len(ma)+1)
			}
			t.Truong = ma[k]
		}
	}
	return loi
}

func DocThiSinh(r io.Reader) ([]ThiSinhExcel, error) {
	b, err := moBang(r, cotThiSinh, "sbd", "ten")
	if err != nil {
		if errors.Is(err, ErrKhongPhaiExcel) {
			return nil, err
		}
		return nil, errors.New("file này không theo mẫu: không thấy cột “SBD” và “Họ và tên”. Bấm “Tải file mẫu”, chép danh sách vào rồi nhập lại")
	}
	var ds []ThiSinhExcel
	var loi []string
	var dong []int
	daCo := map[string]int{}
	for h := b.dau + 1; h < len(b.hang); h++ {
		t := ThiSinhExcel{ThiSinh: ThiSinh{
			SBD: strings.ToUpper(strings.ReplaceAll(b.chu(h, "sbd"), " ", "")), HoTen: b.chu(h, "ten"), NgaySinh: b.ngay(h, "ngay sinh"), Lop: b.chu(h, "lop"),
			Truong: strings.ToUpper(b.chu(h, "truong")), Phong: b.chu(h, "phong"), MaDe: b.chu(h, "ma de"), MaRieng: b.chu(h, "ma rieng"),
		}, TenTruong: b.chu(h, "ten truong")}
		if t.SBD == "" && t.HoTen == "" {
			continue
		}
		switch {
		case t.SBD == "":
			loi = append(loi, fmt.Sprintf("Dòng %d: thiếu số báo danh", h+1))
			continue
		case t.HoTen == "":
			loi = append(loi, fmt.Sprintf("Dòng %d: thiếu họ tên", h+1))
		case len(t.SBD) > 30:
			loi = append(loi, fmt.Sprintf("Dòng %d: số báo danh quá dài", h+1))
		}
		if d, co := daCo[t.SBD]; co {
			loi = append(loi, fmt.Sprintf("Dòng %d: số báo danh %s trùng với dòng %d", h+1, t.SBD, d))
		}
		daCo[t.SBD] = h + 1
		if a := b.anh[b.o(h, "anh")]; a != nil {
			if _, t.Anh, err = thuNho(a, 240, 320); err != nil {
				loi = append(loi, fmt.Sprintf("Dòng %d: ảnh %v", h+1, err))
			}
		}
		ds, dong = append(ds, t), append(dong, h+1)
	}
	loi = append(loi, chiaTruong(ds, dong)...)
	if len(ds) == 0 && len(loi) == 0 {
		loi = append(loi, "file không có học sinh nào dưới dòng tiêu đề")
	}
	return ds, gop(loi)
}

// ngay trả về dd/mm/yyyy, kể cả khi ô được lưu ở kiểu ngày của Excel.
func (b *bang) ngay(h int, cot string) string {
	s := b.chu(h, cot)
	if s == "" {
		return ""
	}
	tho, err := b.f.GetCellValue(b.ten, b.o(h, cot), excelize.Options{RawCellValue: true})
	if err == nil && tho != s {
		if x, err := strconv.ParseFloat(tho, 64); err == nil && x > 1 && x < 100000 {
			if t, err := excelize.ExcelDateToTime(x, false); err == nil {
				return t.Format("02/01/2006")
			}
		}
	}
	if t, err := time.Parse("2/1/2006", s); err == nil {
		return t.Format("02/01/2006")
	}
	return s
}

// AnhNho đưa một hình về khung cho phép và trả ra dạng data URL để nằm ngay trong đề.
func AnhNho(b []byte, rong int) (string, error) {
	loai, du, err := thuNho(b, rong, rong)
	if err != nil {
		return "", err
	}
	return "data:" + loai + ";base64," + base64.StdEncoding.EncodeToString(du), nil
}
