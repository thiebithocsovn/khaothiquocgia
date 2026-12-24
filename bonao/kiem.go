package bonao

import (
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

/*
Bộ kiểm định. Mỗi câu đi qua các lớp khác loại nhau, vì một AI tự khen bài của mình không chứng minh được gì:

	hình thức   code   thiếu ý, trùng ý, công thức hỏng, nhắc tới hình không có
	tính lại    code   sai đáp số, hai đáp án đúng
	trùng lặp   code   giống câu đã có trong kho hoặc trong cùng đợt
	giải mù     AI thứ hai, không được xem đáp án
	duyệt       giáo viên
*/

// YThao là một ý của câu đúng sai. Kiem là mệnh đề tính được, trống nếu ý đó không kiểm bằng phép tính.
type YThao struct {
	NoiDung string `json:"noi_dung"`
	Dung    bool   `json:"dung"`
	Kiem    string `json:"kiem"`
}

// KiemTinh cho code biết cách tự tính lại đáp án.
//
//	tinh       BieuThuc ra đúng giá trị của đáp án
//	dieu_kien  BieuThuc là mệnh đề theo x, chỉ đáp án đúng thỏa mãn
//	khong      câu lý thuyết, không tính được
type KiemTinh struct {
	Cach     string   `json:"cach"`
	BieuThuc string   `json:"bieu_thuc"`
	GiaTri   []string `json:"gia_tri"` // giá trị số của từng phương án
}

// BanThao là câu AI vừa soạn, chưa thành câu hỏi của đề.
type BanThao struct {
	NoiDung  string    `json:"noi_dung"`
	PhuongAn []string  `json:"phuong_an,omitempty"`
	Y        []YThao   `json:"y,omitempty"`
	DapAn    string    `json:"dap_an"` // A đến D; đáp số; hoặc lời giải mẫu của câu tự luận
	DapSo    string    `json:"dap_so,omitempty"`
	LoiGiai  string    `json:"loi_giai"`
	TieuChi  []TieuChi `json:"tieu_chi,omitempty"`
	Kiem     KiemTinh  `json:"kiem_tinh"`
}

// GiaiMu là kết quả của AI thứ hai, chỉ được thấy đề.
type GiaiMu struct {
	DapAn string `json:"dap_an"`
	Chac  bool   `json:"chac"`
	VanDe string `json:"van_de"`
}

const (
	Dat   = "dat"
	Hong  = "hong"   // phải sửa, không tới tay giáo viên
	Canh  = "canh"   // giáo viên nên xem kỹ
	BoQua = "bo_qua" // lớp này không áp dụng được cho câu này
)

// LopKiem là kết quả của một lớp kiểm.
type LopKiem struct {
	Lop     string   `json:"lop"`
	KQ      string   `json:"kq"`
	ChiTiet []string `json:"chi_tiet,omitempty"`
}

func ketLop(lop string, loi []string) LopKiem {
	if len(loi) > 0 {
		return LopKiem{lop, Hong, loi}
	}
	return LopKiem{Lop: lop, KQ: Dat}
}

var (
	reTatCa  = regexp.MustCompile(`(?i)(?:tất cả|cả)\s+(?:các\s+)?(?:đáp án|phương án|ý|câu|[a-d](?:\s*,\s*[a-d])*\s*(?:và|,)\s*[a-d]\b|ba|bốn|hai)|(?:đáp án|phương án|kết quả)\s+khác$|không có (?:đáp án|phương án) (?:nào )?đúng`)
	reHinh   = regexp.MustCompile(`(?i)(?:hình|biểu đồ|đồ thị|bảng|sơ đồ|bản đồ)(?:\s+(?:vẽ|ảnh))?\s+(?:bên|dưới|sau|trên|đã cho|kèm|minh họa|minh hoạ)`)
	reSach   = regexp.MustCompile(`(?i)\bSGK\b|sách giáo khoa|\btrang \d+|yêu cầu cần đạt|YCCĐ`)
	reMaYC   = regexp.MustCompile(`\b[A-Z]{2,6}\d{0,2}\.\d+\.\d{2}\b`)
	reNhanPA = regexp.MustCompile(`^\s*[A-Da-d]\s*[.)]\s+`)
)

func khongTrang(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), "")) }

func loiCongThuc(s string) string {
	if strings.Count(strings.ReplaceAll(s, `\$`, ""), "$")%2 != 0 {
		return "công thức thiếu một dấu $"
	}
	sau := 0
	for i, r := range s {
		if i > 0 && s[i-1] == '\\' {
			continue
		}
		switch r {
		case '{':
			sau++
		case '}':
			sau--
		}
		if sau < 0 {
			break
		}
	}
	if sau != 0 && strings.Contains(s, "$") {
		return "công thức lệch dấu ngoặc nhọn"
	}
	for i, x := range strings.Split(s, "$") {
		if i%2 == 0 && regexp.MustCompile(`\\(?:d?frac|sqrt|cdot|times|le|ge|pi|circ|widehat|overline)\b`).MatchString(x) {
			return "công thức nằm ngoài dấu $"
		}
	}
	return ""
}

func doDai(s string) int { return len([]rune(strings.TrimSpace(s))) }

// KiemHinhThuc soát những gì nhìn mặt chữ là biết.
func KiemHinhThuc(o O, b BanThao) LopKiem {
	loi := []string{}
	bao := func(s string, a ...any) { loi = append(loi, fmt.Sprintf(s, a...)) }
	if n := doDai(b.NoiDung); n < 8 {
		bao("phần dẫn trống hoặc quá ngắn")
	} else if n > 3000 {
		bao("phần dẫn quá dài")
	}
	het := []string{b.NoiDung}
	het = append(het, b.PhuongAn...)
	for _, y := range b.Y {
		het = append(het, y.NoiDung)
	}
	for _, s := range het {
		if x := loiCongThuc(s); x != "" {
			bao("%s: “%s”", x, catChu(s, 60))
		}
	}
	chung := strings.Join(het, "\n")
	if reHinh.MatchString(chung) {
		bao("câu nhắc tới hình, bảng hay đồ thị nhưng không kèm được. Mô tả đủ dữ kiện bằng lời")
	}
	if reSach.MatchString(chung) || reMaYC.MatchString(chung) {
		bao("câu nhắc tới sách giáo khoa hoặc mã yêu cầu cần đạt")
	}
	switch o.Loai {
	case TracNghiem:
		if len(b.PhuongAn) != 4 {
			bao("cần đúng 4 phương án, đang có %d", len(b.PhuongAn))
			break
		}
		for i, p := range b.PhuongAn {
			if strings.TrimSpace(p) == "" {
				bao("phương án %c để trống", 'A'+i)
			}
			if reTatCa.MatchString(p) {
				bao("không dùng phương án kiểu “tất cả đều đúng”, vì phương án sẽ bị đảo")
			}
			for j := range i {
				if khongTrang(p) == khongTrang(b.PhuongAn[j]) {
					bao("phương án %c và %c trùng nhau", 'A'+j, 'A'+i)
				}
			}
		}
		i := chiSoPA(b.DapAn)
		if i < 0 {
			bao("đáp án phải là A, B, C hoặc D")
			break
		}
		dai := 0
		for j, p := range b.PhuongAn {
			if j != i {
				dai = max(dai, doDai(p))
			}
		}
		if n := doDai(b.PhuongAn[i]); n > dai+20 && n*2 > dai*3 {
			bao("phương án đúng dài hơn hẳn các phương án khác, học sinh đoán được")
		}
	case DungSai:
		if len(b.Y) != soYDungSai {
			bao("câu đúng sai cần đủ %d ý, đang có %d", soYDungSai, len(b.Y))
			break
		}
		dung := 0
		for i, y := range b.Y {
			if doDai(y.NoiDung) < 3 {
				bao("ý %c) để trống", 'a'+i)
			}
			if y.Dung {
				dung++
			}
			for j := range i {
				if khongTrang(y.NoiDung) == khongTrang(b.Y[j].NoiDung) {
					bao("ý %c) và %c) trùng nhau", 'a'+j, 'a'+i)
				}
			}
		}
		if dung == 0 || dung == soYDungSai {
			bao("cả bốn ý cùng đúng hoặc cùng sai. Cần có cả ý đúng và ý sai")
		}
	case TraLoiNgan:
		if d := strings.TrimSpace(b.DapAn); d == "" || strings.ContainsAny(d, "$\\") || doDai(d) > 40 {
			bao("đáp án phải là một số hoặc cụm từ ngắn học sinh gõ được, không có công thức")
		}
	case TuLuan:
		if doDai(b.DapAn) < 10 {
			bao("thiếu lời giải mẫu")
		}
		if n := len(b.TieuChi); n < 1 || n > 8 {
			bao("cần từ 1 đến 8 tiêu chí chấm")
		}
		tong := 0.0
		for _, t := range b.TieuChi {
			tong += t.Diem
			if doDai(t.Ten) < 3 || t.Diem <= 0 || !DungBuoc(t.Diem) {
				bao("tiêu chí “%s” cần có nội dung và điểm theo bước 0,25", catChu(t.Ten, 40))
			}
		}
		if !GanBang(tong, o.Diem) {
			bao("tổng điểm các tiêu chí là %s, phải bằng %s", soViet(tong), soViet(o.Diem))
		}
	}
	return ketLop("hinh_thuc", loi)
}

func catChu(s string, n int) string {
	if r := []rune(motDong(s)); len(r) > n {
		return string(r[:n]) + "…"
	}
	return motDong(s)
}

func chiSoPA(s string) int {
	if s = strings.ToUpper(strings.TrimSpace(s)); len(s) == 1 && s[0] >= 'A' && s[0] <= 'D' {
		return int(s[0] - 'A')
	}
	return -1
}

var (
	reSoThuan = regexp.MustCompile(`^([+-]?\d+(?:[.,]\d+)?)(?:\\?%|[a-zA-Zµ°Ω²³/\\{}^]*)$`)
	rePhanSo  = regexp.MustCompile(`^([+-]?)\\?d?t?frac\{([+-]?\d+)\}\{(\d+)\}$|^([+-]?\d+)/(\d+)$`)
)

// docGiaTri đọc giá trị của một phương án khi chữ hiện ra chỉ là một số hay phân số, có thể kèm đơn vị.
func docGiaTri(s string) (float64, bool) {
	s = regexp.MustCompile(`\\(?:text|mathrm|mbox)\{[^}]*\}`).ReplaceAllString(s, "")
	s = strings.NewReplacer("$", "", `\,`, "", `\;`, "", `\ `, "", "−", "-", "–", "-", "{,}", ",", " ", "", "\u00a0", "").Replace(s)
	if m := rePhanSo.FindStringSubmatch(s); m != nil {
		so := func(x string) float64 { y, _ := strconv.ParseFloat(x, 64); return y }
		if m[4] != "" {
			return so(m[4]) / so(m[5]), so(m[5]) != 0
		}
		x := so(m[2]) / so(m[3])
		if m[1] == "-" {
			x = -x
		}
		return x, so(m[3]) != 0
	}
	if m := reSoThuan.FindStringSubmatch(s); m != nil && !strings.ContainsAny(s, "^{}") {
		x, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
		return x, err == nil
	}
	return 0, false
}

func docDapSo(s string) (float64, bool) {
	s, _, _ = strings.Cut(s, "|")
	return docGiaTri(s)
}

// KiemTinhLai tự tính lại đáp án bằng máy tính biểu thức.
func KiemTinhLai(o O, b BanThao) LopKiem {
	const lop = "tinh_lai"
	if o.Loai == DungSai {
		loi, canh, so := []string{}, []string{}, 0
		for i, y := range b.Y {
			if strings.TrimSpace(y.Kiem) == "" {
				continue
			}
			d, err := TinhDungSai(y.Kiem, nil)
			if err != nil {
				canh = append(canh, fmt.Sprintf("ý %c) không tính được “%s”: %v", 'a'+i, catChu(y.Kiem, 40), err))
				continue
			}
			so++
			if d != y.Dung {
				loi = append(loi, fmt.Sprintf("ý %c) tính ra là %s, đáp án ghi %s", 'a'+i, dungSai(d), dungSai(y.Dung)))
			}
		}
		switch {
		case len(loi) > 0:
			return LopKiem{lop, Hong, loi}
		case len(canh) > 0:
			return LopKiem{lop, Canh, canh}
		case so == 0:
			return LopKiem{lop, BoQua, []string{"không ý nào kiểm được bằng phép tính"}}
		}
		return LopKiem{lop, Dat, []string{fmt.Sprintf("đã tính lại %d/%d ý", so, len(b.Y))}}
	}

	k := b.Kiem
	if k.Cach != "tinh" && k.Cach != "dieu_kien" || strings.TrimSpace(k.BieuThuc) == "" {
		return LopKiem{lop, BoQua, []string{"câu này không kiểm được bằng phép tính"}}
	}
	dung := func(x float64) (bool, error) {
		if k.Cach == "dieu_kien" {
			return TinhDungSai(k.BieuThuc, map[string]float64{"x": x})
		}
		y, err := TinhSo(k.BieuThuc, nil)
		return GanBang(x, y), err
	}
	canh := func(s string, a ...any) LopKiem { return LopKiem{lop, Canh, []string{fmt.Sprintf(s, a...)}} }
	hong := func(s string, a ...any) LopKiem { return LopKiem{lop, Hong, []string{fmt.Sprintf(s, a...)}} }

	if o.Loai != TracNghiem {
		s := b.DapAn
		if o.Loai == TuLuan {
			s = b.DapSo
		}
		x, co := docDapSo(s)
		if !co {
			if o.Loai == TuLuan {
				return LopKiem{lop, BoQua, []string{"đáp án không phải một con số"}}
			}
			return hong("đáp án “%s” không phải số nhưng lại kèm phép tính", catChu(s, 40))
		}
		d, err := dung(x)
		if err != nil {
			return canh("không tính được “%s”: %v", catChu(k.BieuThuc, 60), err)
		}
		if !d {
			if y, err := TinhSo(k.BieuThuc, nil); err == nil && k.Cach == "tinh" {
				return hong("tính lại ra %s, đáp án ghi %s", soGon(y), s)
			}
			return hong("đáp án %s không thỏa mãn “%s”", s, catChu(k.BieuThuc, 60))
		}
		return LopKiem{lop, Dat, []string{"tính lại khớp đáp án"}}
	}

	if len(k.GiaTri) != len(b.PhuongAn) || len(b.PhuongAn) == 0 {
		return canh("thiếu giá trị của từng phương án nên không tính lại được")
	}
	var trung []string
	for i, s := range k.GiaTri {
		x, err := TinhSo(s, nil)
		if err != nil {
			return canh("không tính được giá trị phương án %c “%s”: %v", 'A'+i, catChu(s, 40), err)
		}
		if y, co := docGiaTri(b.PhuongAn[i]); co && !GanBang(x, y) {
			return hong("phương án %c hiện là %s nhưng giá trị để kiểm lại là %s", 'A'+i, motDong(b.PhuongAn[i]), soGon(x))
		}
		d, err := dung(x)
		if err != nil {
			return canh("không tính được “%s”: %v", catChu(k.BieuThuc, 60), err)
		}
		if d {
			trung = append(trung, string(rune('A'+i)))
		}
	}
	switch da := strings.ToUpper(strings.TrimSpace(b.DapAn)); {
	case len(trung) == 0:
		return hong("tính lại thì không phương án nào đúng")
	case len(trung) > 1:
		return hong("tính lại thì có %d phương án cùng đúng: %s", len(trung), strings.Join(trung, ", "))
	case trung[0] != da:
		return hong("tính lại thì phương án đúng là %s, đáp án ghi %s", trung[0], da)
	}
	return LopKiem{lop, Dat, []string{"tính lại khớp đáp án, ba phương án còn lại đều sai"}}
}

func dungSai(d bool) string {
	if d {
		return "Đúng"
	}
	return "Sai"
}

func soGon(x float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(x, 'g', 10, 64), ".", ",")
}

// ---- Trùng lặp ----

// ChuCau gom phần chữ của câu để so trùng.
func (b BanThao) ChuCau() string {
	s := append([]string{b.NoiDung}, b.PhuongAn...)
	for _, y := range b.Y {
		s = append(s, y.NoiDung)
	}
	return strings.Join(s, " ")
}

func chuCauHoi(c CauHoi) string {
	s := []string{c.NoiDung}
	for _, p := range c.PhuongAn {
		s = append(s, p.NoiDung)
	}
	return html.UnescapeString(reTheHTML.ReplaceAllString(strings.Join(s, " "), " "))
}

var reTheHTML = regexp.MustCompile(`</?(?:b|i|u|sup|sub|br)>`)

func capTu(s string) map[string]bool {
	r := map[string]bool{}
	t := strings.Fields(gonYC(s))
	for i := range t {
		r[t[i]] = true
		if i > 0 {
			r[t[i-1]+" "+t[i]] = true
		}
	}
	return r
}

// Giong cho biết hai câu giống nhau tới đâu, từ 0 đến 1.
func Giong(a, b string) float64 {
	x, y := capTu(a), capTu(b)
	chung := 0
	for t := range x {
		if y[t] {
			chung++
		}
	}
	if hop := len(x) + len(y) - chung; hop > 0 {
		return float64(chung) / float64(hop)
	}
	return 0
}

const nguongTrung = 0.8

func KiemTrung(b BanThao, khac []string) LopKiem {
	c := b.ChuCau()
	for _, k := range khac {
		if g := Giong(c, k); g >= nguongTrung {
			return LopKiem{"trung_lap", Hong, []string{fmt.Sprintf("giống %d%% với một câu đã có: “%s”", int(g*100), catChu(k, 90))}}
		}
	}
	return LopKiem{Lop: "trung_lap", KQ: Dat}
}

// ---- Giải mù ----

// SoGiaiMu so đáp án của người soạn với đáp án của AI thứ hai.
func SoGiaiMu(o O, b BanThao, g GiaiMu) LopKiem {
	const lop = "giai_mu"
	da, vanDe := strings.TrimSpace(g.DapAn), motDong(g.VanDe)
	loi := []string{}
	switch thap := strings.ToLower(da); {
	case o.Loai == TuLuan:
		x, c1 := docDapSo(b.DapSo)
		if y, c2 := docDapSo(da); c1 && c2 && !GanBang(x, y) {
			loi = append(loi, fmt.Sprintf("AI thứ hai ra %s, đáp án ghi %s", da, b.DapSo))
		}
	case thap == "khong":
		loi = append(loi, "AI thứ hai thấy không có phương án nào đúng")
	case thap == "nhieu":
		loi = append(loi, "AI thứ hai thấy có nhiều phương án cùng đúng")
	case da == "":
		loi = append(loi, "AI thứ hai không giải được đề này")
	case o.Loai == DungSai:
		x := []rune(strings.Map(func(r rune) rune {
			switch unicode.ToUpper(r) {
			case 'D', 'Đ':
				return 'D'
			case 'S':
				return 'S'
			}
			return -1
		}, da))
		if len(x) != len(b.Y) {
			loi = append(loi, "AI thứ hai không trả lời đủ các ý")
			break
		}
		for i, y := range b.Y {
			if (x[i] == 'D') != y.Dung {
				loi = append(loi, fmt.Sprintf("ý %c) AI thứ hai chọn %s, đáp án ghi %s", 'a'+i, dungSai(!y.Dung), dungSai(y.Dung)))
			}
		}
	case ChamCau(DapAnCau{Loai: o.Loai, Dung: strings.ToUpper(strings.TrimSpace(b.DapAn)), Diem: 1}, strings.ToUpper(da)) != 1:
		loi = append(loi, fmt.Sprintf("AI thứ hai chọn %s, đáp án ghi %s", da, b.DapAn))
	}
	if len(loi) > 0 {
		if vanDe != "" {
			loi = append(loi, vanDe)
		}
		return LopKiem{lop, Hong, loi}
	}
	if vanDe != "" {
		if !g.Chac {
			return LopKiem{lop, Hong, []string{vanDe}}
		}
		return LopKiem{lop, Canh, []string{vanDe}}
	}
	return LopKiem{lop, Dat, []string{"AI thứ hai giải độc lập, ra cùng đáp án"}}
}

// ---- Thành câu hỏi của đề ----

var reDam = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)

// chuThanhHTML: mọi ký tự được thoát, nên AI không chèn được mã vào trang.
func chuThanhHTML(s string) string {
	s = html.EscapeString(strings.TrimSpace(strings.ReplaceAll(s, "\r", "")))
	s = reDam.ReplaceAllString(s, "<b>$1</b>")
	return LamSach(strings.ReplaceAll(s, "\n", "<br>"))
}

// ThanhCau đổi bản thảo ra câu hỏi đúng khuôn của Khảo Thí Số EDU.
func (b BanThao) ThanhCau(o O) CauHoi {
	c := CauHoi{Loai: o.Loai, NoiDung: chuThanhHTML(b.NoiDung), Diem: o.Diem, Gan: o.CacGan()}
	switch o.Loai {
	case TracNghiem:
		for _, p := range b.PhuongAn {
			c.PhuongAn = append(c.PhuongAn, LuaChon{NoiDung: chuThanhHTML(reNhanPA.ReplaceAllString(p, ""))})
		}
		c.DapAn = strings.ToUpper(strings.TrimSpace(b.DapAn))
	case DungSai:
		for _, y := range b.Y {
			c.PhuongAn = append(c.PhuongAn, LuaChon{NoiDung: chuThanhHTML(y.NoiDung)})
			c.DapAn += map[bool]string{true: "D", false: "S"}[y.Dung]
		}
	case TraLoiNgan:
		c.DapAn = strings.TrimSpace(b.DapAn)
		if x, co := docDapSo(c.DapAn); co && !strings.Contains(c.DapAn, "|") && !strings.Contains(c.DapAn, "/") {
			if g := soGon(x); khongTrang(g) == khongTrang(strings.ReplaceAll(c.DapAn, ".", ",")) {
				c.DapAn = g
			} else { // có kèm đơn vị: học sinh gõ số trần hay cả đơn vị đều được
				c.DapAn = g + "|" + c.DapAn
			}
		}
	case TuLuan:
		c.DapAn, c.TieuChi = strings.TrimSpace(b.DapAn), slices.Clone(b.TieuChi)
	}
	return c
}
