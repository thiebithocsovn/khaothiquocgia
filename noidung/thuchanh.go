package noidung

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Câu thực hành và tự luận chấm theo tiêu chí.

// TieuChi là một điều giáo viên tích khi chấm. Ten là chữ thường, không phải HTML.
type TieuChi struct {
	Y    int     `json:"y,omitempty"` // thuộc ý nào của câu: 1 là a), 2 là b); 0 là chung cả câu
	Ten  string  `json:"ten"`
	Diem float64 `json:"diem"`
}

// Cách nhận bài của câu thực hành. Trống là câu soạn từ bản 3.6: chỉ nộp tệp, loại nào cũng được.
const (
	NopTep      = "tep"       // nộp tệp hoặc liên kết
	NopLienKet  = "lien_ket"  // chỉ nộp liên kết
	NopTrucTiep = "truc_tiep" // giáo viên chấm tại lớp, không nộp gì
)

const (
	SoYToiDa       = 10
	SoTieuChiToiDa = 20
	SoLienKet      = 5
)

// LoaiTep là loại tệp học sinh được nộp. Danh sách này phải khớp LOAI_TEP trong web/tinh/chung.js.
type LoaiTep struct {
	Ma, Ten string
	Duoi    []string
	tim     *regexp.Regexp
}

var CacLoaiTep = []LoaiTep{
	{"word", "Word (.docx)", []string{".docx"}, regexp.MustCompile(`(?i)\bword\b|docx`)},
	{"excel", "Excel (.xlsx)", []string{".xlsx"}, regexp.MustCompile(`(?i)\bexcel\b|xlsx|bảng tính`)},
	{"powerpoint", "PowerPoint (.pptx)", []string{".pptx"}, regexp.MustCompile(`(?i)power\s*point|pptx|trình chiếu`)},
	{"pdf", "PDF (.pdf)", []string{".pdf"}, regexp.MustCompile(`(?i)\bpdf\b`)},
	{"anh", "Hình ảnh (.png, .jpg)", []string{".png", ".jpg", ".jpeg", ".bmp", ".gif", ".webp"}, regexp.MustCompile(`(?i)\bhình|\bảnh|\.?png|\.?jpe?g`)},
	{"video", "Video (.mp4, .webm, .mov)", []string{".mp4", ".webm", ".mov", ".m4v"}, regexp.MustCompile(`(?i)\bvideo\b|\bphim\b|\.?mp4|webm`)},
	{"scratch", "Scratch (.sb3)", []string{".sb3"}, regexp.MustCompile(`(?i)scratch|\.?sb3`)},
	{"python", "Python (.py)", []string{".py"}, regexp.MustCompile(`(?i)python|\.py\b`)},
}

func TimLoaiTep(ma string) *LoaiTep {
	if i := slices.IndexFunc(CacLoaiTep, func(l LoaiTep) bool { return l.Ma == ma }); i >= 0 {
		return &CacLoaiTep[i]
	}
	return nil
}

var (
	reTrucTiep = regexp.MustCompile(`(?i)trực\s*tiếp|tại\s*lớp|không\s*nộp`)
	reLienKet  = regexp.MustCompile(`(?i)liên\s*kết|đường\s*dẫn|\blink\b|\burl\b`)
	reTep      = regexp.MustCompile(`(?i)\btệp\b|\bfile\b|mọi\s*loại`)
)

// DocNopBai đọc phần sau “Nộp bài:”, ví dụ “Word (.docx)”, “liên kết”, “chấm trực tiếp tại lớp”.
func DocNopBai(s string) (nop, loaiTep string, ok bool) {
	if reTrucTiep.MatchString(s) {
		return NopTrucTiep, "", true
	}
	for _, l := range CacLoaiTep {
		if l.tim.MatchString(s) {
			return NopTep, l.Ma, true
		}
	}
	if reTep.MatchString(s) {
		return NopTep, "", true
	}
	if reLienKet.MatchString(s) {
		return NopLienKet, "", true
	}
	return NopTep, "", false
}

var (
	reDauTC  = regexp.MustCompile(`^\s*(?:[-–•*+]\s*)?`)
	reYTC    = regexp.MustCompile(`^(?:ý\s*)?([a-jA-J])\s*[).:]\s*`)
	reSoTC   = regexp.MustCompile(`(?i)^(?:tiêu\s*chí\s*)?\d{1,2}\s*[).:]\s+`)
	reManh   = regexp.MustCompile(`^\s*(.+?)[\s:,–-]+[(\[]?` + soTC + `\s*(?:điểm|đ)?\s*[)\]]?\s*(?:[.;\n]+|$)`)
	soTC     = `(\d+(?:[.,]\d+)?)`
	reVachTC = regexp.MustCompile(`(?i)^(.*?)\s*(?:\||\t)\s*` + soTC + `\s*(?:điểm|đ)?\s*\.?\s*$`)
	reDonTC  = regexp.MustCompile(`(?i)^(.*?)\s*[:;,–-]?\s*[(\[]?\s*` + soTC + `\s*(?:điểm|đ)\s*[)\]]?\s*\.?\s*$`)
	reNgoac  = regexp.MustCompile(`^(.*?)\s*[(\[]\s*` + soTC + `\s*[)\]]\s*\.?\s*$`)
	reHaiCh  = regexp.MustCompile(`^(.*?)\s*[:=]\s*` + soTC + `\s*\.?\s*$`)
)

// DocTieuChi đọc một dòng như “a) Có chữ in đậm | 0,5”, “- Căn giữa tiêu đề (0,5 điểm)”. Không thấy điểm thì
// coDiem là false: để người soạn điền, không đoán. Số cuối câu không có dấu phân cách, như “gõ đúng số 5”, không phải điểm.
func DocTieuChi(s string) (t TieuChi, coDiem bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\u00a0", " "))
	s = reDauTC.ReplaceAllString(s, "")
	if m := reYTC.FindStringSubmatch(s); m != nil {
		t.Y = int(strings.ToLower(m[1])[0]-'a') + 1
		s = s[len(m[0]):]
	} else {
		s = reSoTC.ReplaceAllString(s, "")
	}
	t.Ten = s
	for _, re := range []*regexp.Regexp{reVachTC, reDonTC, reNgoac, reHaiCh} {
		if m := re.FindStringSubmatch(s); m != nil {
			t.Ten = m[1]
			t.Diem, _ = strconv.ParseFloat(strings.ReplaceAll(m[2], ",", "."), 64)
			coDiem = true
			break
		}
	}
	t.Ten = strings.Join(strings.Fields(t.Ten), " ")
	return
}

// TachHuongDan đổi hướng dẫn chấm viết liền, như “Đặt ẩn 0,5. Lập phương trình 1.”, thành từng ý có điểm.
// chac: điểm của câu do người soạn ghi rõ. Chỉ tách khi mọi phần đều có điểm và cộng lại khớp điểm của câu; không thì trả về nil.
func TachHuongDan(s string, diem float64, chac bool) []TieuChi {
	dung := func(ds []TieuChi) bool {
		for _, t := range ds {
			if t.Ten == "" || !(t.Diem > 0) || !DungBuoc(t.Diem) {
				return false
			}
		}
		return len(ds) > 1 && len(ds) <= SoTieuChiToiDa
	}
	var ds []TieuChi
	ro := true
	for _, d := range strings.Split(s, "\n") {
		if strings.TrimSpace(d) == "" {
			continue
		}
		t, co := DocTieuChi(d)
		ro = ro && co
		ds = append(ds, t)
	}
	if ro && dung(ds) && (!chac || TongTieuChi(ds) == diem) {
		return ds
	}
	ds = nil
	for strings.TrimSpace(s) != "" {
		m := reManh.FindStringSubmatchIndex(s)
		if m == nil {
			return nil
		}
		t := TieuChi{Ten: strings.Join(strings.Fields(s[m[2]:m[3]]), " ")}
		t.Diem, _ = strconv.ParseFloat(strings.ReplaceAll(s[m[4]:m[5]], ",", "."), 64)
		ds, s = append(ds, t), s[m[1]:]
	}
	if dung(ds) && TongTieuChi(ds) == diem {
		return ds
	}
	return nil
}

// TongTieuChi cộng điểm các tiêu chí.
func TongTieuChi(ds []TieuChi) float64 {
	t := 0.0
	for _, x := range ds {
		t += x.Diem
	}
	return tron2(t)
}

// CacLienKet lọc các dòng là địa chỉ web trong bài làm. Tên tệp không thể chứa “://” nên không lẫn với liên kết.
func CacLienKet(s string) (ds []string) {
	for _, d := range strings.Split(s, "\n") {
		d = strings.TrimSpace(d)
		if !strings.HasPrefix(d, "http://") && !strings.HasPrefix(d, "https://") || len(d) > 2000 || strings.ContainsAny(d, " \t\"<>") {
			continue
		}
		if u, err := url.Parse(d); err != nil || u.User != nil || !strings.Contains(strings.Trim(u.Hostname(), "."), ".") || slices.Contains(ds, d) {
			continue
		}
		if ds = append(ds, d); len(ds) == SoLienKet {
			break
		}
	}
	return
}

// gonTay chỉnh phần riêng của câu tự luận, thực hành; câu loại khác thì bỏ hết phần này.
func gonTay(c *CauHoi, gon func([]LuaChon) []LuaChon) {
	c.Tach = nil
	if c.Loai != ThucHanh {
		c.Y, c.Nop, c.LoaiTep = nil, "", ""
	}
	if !c.Loai.ChamTay() {
		c.TieuChi = nil
		return
	}
	c.Y = gon(c.Y)
	if !slices.Contains([]string{"", NopTep, NopLienKet, NopTrucTiep}, c.Nop) {
		c.Nop = NopTep
	}
	if c.Nop != NopTep || TimLoaiTep(c.LoaiTep) == nil {
		c.LoaiTep = ""
	}
	var ds []TieuChi
	for _, t := range c.TieuChi {
		t.Ten = strings.Join(strings.Fields(t.Ten), " ")
		if c.Loai == TuLuan && t.Y > 0 && t.Y <= SoYToiDa { // câu tự luận có các ý a, b nằm trong nội dung: giữ chữ a) ở tên ý chấm
			t.Ten = fmt.Sprintf("%c) %s", 'a'+t.Y-1, t.Ten)
		}
		if t.Y < 0 || t.Y > len(c.Y) {
			t.Y = 0
		}
		ds = append(ds, t)
	}
	if c.TieuChi = ds; len(ds) > 0 {
		c.Diem = TongTieuChi(ds)
	}
}

// LoiTay trả về lỗi của phần các ý và tiêu chí. Nhập từ file thì vẫn lưu để sửa, nhưng chặn mở ca.
func LoiTay(c CauHoi) (loi []string) {
	bao := func(s string, a ...any) { loi = append(loi, fmt.Sprintf(s, a...)) }
	if len(c.Y) > SoYToiDa {
		bao("nhiều nhất %d ý", SoYToiDa)
	}
	for i, y := range c.Y {
		if y.NoiDung == "" && y.Anh == "" {
			bao("ý %c) chưa có nội dung", 'a'+i)
		}
	}
	if len(c.TieuChi) > SoTieuChiToiDa {
		bao("nhiều nhất %d tiêu chí", SoTieuChiToiDa)
	}
	for i, t := range c.TieuChi {
		switch {
		case t.Ten == "":
			bao("tiêu chí %d chưa có nội dung", i+1)
		case len([]rune(t.Ten)) > 300:
			bao("tiêu chí %d dài quá 300 ký tự", i+1)
		case !(t.Diem > 0):
			bao("tiêu chí “%s” chưa có điểm", t.Ten)
		case t.Diem > 100 || !DungBuoc(t.Diem):
			bao("điểm của tiêu chí “%s” phải theo bước 0,25", t.Ten)
		}
	}
	return
}
