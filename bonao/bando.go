package bonao

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// YeuCau là một yêu cầu cần đạt. Chu là nguyên văn trong văn bản, không ai viết lại, kể cả AI.
type YeuCau struct {
	Ma      string `json:"ma"` // không đổi khi nạp lại file
	ChuDe   string `json:"chu_de"`
	NoiDung string `json:"noi_dung,omitempty"` // đơn vị kiến thức, nếu file có ghi
	Chu     string `json:"chu"`
	Muc     Muc    `json:"muc"`          // mức cao nhất nên hỏi, gợi ý theo động từ rồi giáo viên sửa
	Bo      bool   `json:"bo,omitempty"` // không còn trong file nạp gần nhất
}

// Bai là một bài trong phân phối chương trình.
type Bai struct {
	ID     string   `json:"id"`
	Ten    string   `json:"ten"`
	ChuDe  string   `json:"chu_de,omitempty"`
	SoTiet int      `json:"so_tiet"`
	Tuan   [2]int   `json:"tuan"` // tuần đầu, tuần cuối; 0 là file không ghi
	YC     []string `json:"yc"`
	DaNhan bool     `json:"da_nhan"`       // phần nối do giáo viên ghi hoặc đã xác nhận, không phải máy đoán
	Phu    bool     `json:"phu,omitempty"` // tiết ôn tập, kiểm tra: không cần yêu cầu cần đạt
}

// BanDo nối chương trình với tiến độ dạy của một môn, một lớp.
type BanDo struct {
	ID     string   `json:"id"`
	Chu    string   `json:"chu"`
	Mon    string   `json:"mon"`
	Lop    string   `json:"lop"`
	Ten    string   `json:"ten"`     // bộ sách, năm học
	ChiaSe bool     `json:"chia_se"` // giáo viên cùng trường được dùng
	Ban    int64    `json:"ban"`
	YC     []YeuCau `json:"yc"`
	Bai    []Bai    `json:"bai"`
	So     int      `json:"so"` // số đã cấp cho bài
}

func (b *BanDo) TimYC(ma string) *YeuCau {
	for i := range b.YC {
		if b.YC[i].Ma == ma {
			return &b.YC[i]
		}
	}
	return nil
}

func (b *BanDo) timBai(id string) *Bai {
	for i := range b.Bai {
		if b.Bai[i].ID == id {
			return &b.Bai[i]
		}
	}
	return nil
}

// KetNap tóm tắt một lần nạp file, để giáo viên xem trước khi lưu.
type KetNap struct {
	YCMoi  int      `json:"yc_moi"`
	YCGiu  int      `json:"yc_giu"`
	YCBo   int      `json:"yc_bo"`
	SoBai  int      `json:"so_bai"`
	GhiChu []string `json:"ghi_chu"`
}

// ---- Đọc bảng ----

type cotBang struct{ yc, bai, chuDe, noiDung, soTiet, tiet, tuan int }

var reSoCuoi = regexp.MustCompile(`(\s\d+)+$`)

// nhanCot tìm các cột cần đọc trong một dòng tiêu đề.
func nhanCot(h []string) (c cotBang, ok bool) {
	c = cotBang{-1, -1, -1, -1, -1, -1, -1}
	dat := func(noi *int, j int) {
		if *noi < 0 {
			*noi = j
		}
	}
	for j, o := range h {
		if len([]rune(o)) > 60 {
			return c, false
		}
		s := reSoCuoi.ReplaceAllString(excel.KhongDau(o), "")
		switch {
		case strings.HasPrefix(s, "bai kiem tra"):
			return c, false // bảng kế hoạch kiểm tra định kì của Phụ lục I
		case strings.Contains(s, "yeu cau can dat"), s == "muc tieu", s == "yccd":
			dat(&c.yc, j)
		case strings.Contains(s, "so tiet"), s == "thoi luong":
			dat(&c.soTiet, j)
		case s == "tiet", strings.HasPrefix(s, "tiet thu"), strings.HasPrefix(s, "tiet ppct"), s == "tiet so", s == "tiet ct", s == "tiet pp":
			dat(&c.tiet, j)
		case strings.HasPrefix(s, "tuan"), s == "thoi diem", s == "thoi gian":
			dat(&c.tuan, j)
		case s == "bai", strings.HasPrefix(s, "bai hoc"), strings.HasPrefix(s, "bai day"), strings.Contains(s, "ten bai"), strings.HasPrefix(s, "chuyen de"), s == "tiet hoc", strings.HasSuffix(s, "bai hoc"), strings.HasSuffix(s, "bai day"):
			dat(&c.bai, j)
		case strings.HasPrefix(s, "chu de"), strings.HasPrefix(s, "chuong"), strings.HasPrefix(s, "mach"), s == "phan":
			dat(&c.chuDe, j)
		case strings.Contains(s, "don vi kien thuc"), strings.HasPrefix(s, "noi dung"):
			if c.noiDung >= 0 && c.chuDe < 0 { // cột “Nội dung” gộp hai cột: cột trước là chủ đề lớn
				c.chuDe = c.noiDung
				c.noiDung = j
			}
			dat(&c.noiDung, j)
		}
	}
	coTien := c.soTiet >= 0 || c.tiet >= 0 || c.tuan >= 0
	if c.bai < 0 && c.noiDung >= 0 && coTien {
		c.bai, c.noiDung = c.noiDung, -1
	}
	return c, c.yc >= 0 || c.bai >= 0 && coTien
}

type dongYC struct{ chuDe, noiDung, chu string }

type dongBai struct {
	Bai
	yc   []dongYC
	tiet map[int]bool
}

var (
	reTiet   = regexp.MustCompile(`\s*[(\[]\s*\d+\s*(?:tiết|tiet)[^)\]]*[)\]]\s*$`)
	reHocKi  = regexp.MustCompile(`(?i)^\s*(học\s*k[ìỳ]|hk\s*[i12]|cả năm|tổng)`)
	reTenBai = regexp.MustCompile(`(?i)^\s*(?:bài|tiết|§|chủ đề)\s*\d+`)
	rePhu    = regexp.MustCompile(`(?i)ôn tập|kiểm tra|trả bài|dự phòng|luyện tập chung|bài tập cuối chương|đánh giá (?:giữa|cuối)`)
	reKhoang = regexp.MustCompile(`(\d+)(?:\s*(?:-|–|—|đến|→)\s*(?:tuần\s*|tiết\s*)?(\d+))?`)
)

func o(h []string, j int) string {
	if j < 0 || j >= len(h) {
		return ""
	}
	return strings.TrimSpace(h[j])
}

func motDong(s string) string { return strings.Join(strings.Fields(s), " ") }

// cacSo đọc “1, 2”, “4-6”, “Tuần 3” thành danh sách số.
func cacSo(s string) (ds []int) {
	for _, m := range reKhoang.FindAllStringSubmatch(s, -1) {
		a, _ := strconv.Atoi(m[1])
		b := a
		if m[2] != "" {
			b, _ = strconv.Atoi(m[2])
		}
		for x := a; x <= b && x-a < 60; x++ {
			ds = append(ds, x)
		}
	}
	return
}

func docBang(bs [][][]string) (yc []dongYC, bai []dongBai, coYC, coBai bool) {
	for _, b := range bs {
		dau, c := -1, cotBang{}
		for i := 0; i < len(b) && i < 15; i++ {
			if x, ok := nhanCot(b[i]); ok {
				dau, c = i, x
				break
			}
		}
		if dau < 0 {
			continue
		}
		coYC, coBai = coYC || c.yc >= 0, coBai || c.bai >= 0
		chuDe, noiDung := "", ""
		var tieuDe []string
		for _, x := range b[dau] {
			tieuDe = append(tieuDe, excel.KhongDau(x))
		}
		for _, h := range b[dau+1:] {
			khac, trungDau := []string{}, true
			for j, x := range h {
				if x = motDong(x); x != "" {
					if !slices.Contains(khac, x) {
						khac = append(khac, x)
					}
					trungDau = trungDau && j < len(tieuDe) && excel.KhongDau(x) == tieuDe[j]
				}
			}
			if len(khac) == 0 || trungDau { // dòng trống, hoặc tiêu đề lặp lại ở đầu trang
				continue
			}
			if len(khac) == 1 && len(h) > 1 && !(reTenBai.MatchString(khac[0]) && c.bai >= 0) && !(len(b[dau]) == 1) { // dòng tên chương
				if !reHocKi.MatchString(khac[0]) && strings.IndexFunc(khac[0], unicode.IsLetter) >= 0 {
					chuDe, noiDung = reTiet.ReplaceAllString(khac[0], ""), ""
				}
				continue
			}
			if x := motDong(o(h, c.chuDe)); x != "" {
				if x = reTiet.ReplaceAllString(x, ""); x != chuDe {
					chuDe, noiDung = x, ""
				}
			}
			if x := motDong(o(h, c.noiDung)); x != "" {
				noiDung = reTiet.ReplaceAllString(x, "")
				if c.chuDe < 0 && c.bai < 0 { // bảng của Bộ: Nội dung | Yêu cầu cần đạt
					chuDe, noiDung = noiDung, ""
				}
			}
			var cua []dongYC
			for _, s := range tachYC(o(h, c.yc)) {
				cua = append(cua, dongYC{chuDe, noiDung, s})
			}
			yc = append(yc, cua...)
			ten := motDong(o(h, c.bai))
			if ten == "" || strings.IndexFunc(ten, unicode.IsLetter) < 0 {
				continue
			}
			tuan, tiet := cacSo(o(h, c.tuan)), cacSo(o(h, c.tiet))
			soTiet := 0
			if ds := cacSo(o(h, c.soTiet)); len(ds) > 0 {
				soTiet = ds[0]
			}
			var x *dongBai
			if n := len(bai); n > 0 && gonTen(bai[n-1].Ten) == gonTen(ten) {
				x = &bai[n-1]
			} else {
				bai = append(bai, dongBai{Bai: Bai{Ten: ten, ChuDe: chuDe, Phu: rePhu.MatchString(ten)}, tiet: map[int]bool{}})
				x = &bai[n]
			}
			x.yc = append(x.yc, cua...)
			for _, t := range tiet {
				x.tiet[t] = true
			}
			x.SoTiet = max(x.SoTiet, soTiet)
			if soTiet == 0 && c.soTiet < 0 {
				x.SoTiet = len(x.tiet)
			}
			for _, t := range tuan {
				if x.Tuan[0] == 0 || t < x.Tuan[0] {
					x.Tuan[0] = t
				}
				x.Tuan[1] = max(x.Tuan[1], t)
			}
		}
	}
	return
}

var (
	reGachDau = regexp.MustCompile(`^\s*[-–—•·+*▪●○]\s*`)
	reMucYC   = regexp.MustCompile(`(?i)^\s*(?:[-–+*•]\s*)?(?:(?:\d+|[IVX]+|[a-e])\s*[.)]\s*)?(?:về\s+)?(kiến thức|k[ĩỹ] năng|năng lực|phẩm chất|thái độ|yêu cầu cần đạt)(?:\s+(?:chung|đặc thù|cốt lõi|chuyên biệt|[^\s:]+\s+học|[^:]{0,30}))?\s*(?::|$)`)
	reTachGiu = regexp.MustCompile(`[.;:]\s+[-–—•+]\s+|\s[-–—•+]\s+`)
)

// tachYC tách một ô “Yêu cầu cần đạt” thành từng yêu cầu. Phần năng lực chung và phẩm chất trong kế hoạch của tổ được bỏ qua.
func tachYC(s string) (ds []string) {
	var dong []string
	for _, d := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		dong = append(dong, tachGiuaDong(d)...)
	}
	coGach := slices.ContainsFunc(dong, func(d string) bool { return reGachDau.MatchString(d) })
	nhan := true
	for _, d := range dong {
		if d = motDong(d); d == "" {
			continue
		}
		if m := reMucYC.FindStringSubmatch(d); m != nil {
			k := excel.KhongDau(m[1])
			nhan = !strings.HasPrefix(k, "nang luc") && !strings.HasPrefix(k, "pham chat") && !strings.HasPrefix(k, "thai do")
			continue
		}
		if !nhan {
			continue
		}
		gach := reGachDau.MatchString(d)
		d = strings.TrimSpace(reGachDau.ReplaceAllString(d, ""))
		if d == "" {
			continue
		}
		if n := len(ds); n > 0 && !gach {
			dau, cuoi := []rune(d)[0], ds[n-1][len(ds[n-1])-1]
			if unicode.IsLower(dau) || coGach && !strings.ContainsRune(".;:", rune(cuoi)) {
				ds[n-1] += " " + d
				continue
			}
		}
		if len([]rune(d)) < 8 || strings.HasSuffix(d, ":") && len([]rune(d)) < 60 && !gach {
			continue
		}
		ds = append(ds, d)
	}
	return
}

// tachGiuaDong tách khi nhiều yêu cầu bị dồn vào một dòng. Dấu gạch trong tên riêng như “Rutherford – Bohr” thì giữ nguyên.
func tachGiuaDong(d string) (r []string) {
	cuoi := 0
	for _, m := range reTachGiu.FindAllStringIndex(d, -1) {
		if m[0] == 0 {
			continue
		}
		sau := d[m[1]:]
		if x := []rune(sau); len(x) == 0 || !unicode.IsUpper(x[0]) {
			continue
		}
		if cham := strings.ContainsRune(".;:", rune(d[m[0]])); cham {
			r = append(r, d[cuoi:m[0]+1])
		} else if _, co := dongTu(sau); co {
			r = append(r, d[cuoi:m[0]])
		} else {
			continue
		}
		cuoi = m[1]
		r[len(r)-1] = strings.TrimSpace(r[len(r)-1])
	}
	x := d[cuoi:]
	if cuoi > 0 {
		x = "– " + x
	}
	return append(r, x)
}

// Các động từ mở đầu yêu cầu cần đạt trong Chương trình 2018 và mức thường gặp.
var cacDongTu = []struct {
	tu string
	m  Muc
}{
	{"vận dụng", VanDung}, {"giải quyết", VanDung}, {"áp dụng", VanDung}, {"thiết kế", VanDung}, {"đề xuất", VanDung}, {"chế tạo", VanDung}, {"sáng tạo", VanDung}, {"lập kế hoạch", VanDung}, {"dự đoán", VanDung}, {"đánh giá", VanDung}, {"thực hành", VanDung},
	{"nhận biết", Biet}, {"nhận ra", Biet}, {"nhận dạng", Biet}, {"nêu", Biet}, {"phát biểu", Biet}, {"kể", Biet}, {"liệt kê", Biet}, {"trình bày", Biet}, {"gọi", Biet}, {"chỉ ra", Biet}, {"nhắc lại", Biet}, {"biết", Biet}, {"đọc", Biet}, {"viết được kí hiệu", Biet},
	{"hiểu", Hieu}, {"giải thích", Hieu}, {"mô tả", Hieu}, {"phân biệt", Hieu}, {"so sánh", Hieu}, {"phân tích", Hieu}, {"tính", Hieu}, {"thực hiện", Hieu}, {"xác định", Hieu}, {"biểu diễn", Hieu}, {"sử dụng", Hieu}, {"giải", Hieu}, {"vẽ", Hieu}, {"tìm", Hieu}, {"lấy", Hieu}, {"cho", Hieu}, {"viết", Hieu}, {"tạo", Hieu}, {"lập", Hieu}, {"chứng minh", Hieu}, {"phân loại", Hieu}, {"tóm tắt", Hieu}, {"đo", Hieu}, {"tiến hành", Hieu}, {"làm", Hieu}, {"rút ra", Hieu}, {"thu thập", Hieu}, {"minh họa", Hieu}, {"minh hoạ", Hieu}, {"thể hiện", Hieu}, {"có", Hieu}, {"quan sát", Hieu},
}

func dongTu(s string) (Muc, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, d := range cacDongTu {
		if x, co := strings.CutPrefix(s, d.tu); co && (x == "" || !unicode.IsLetter([]rune(x)[0])) {
			return d.m, true
		}
	}
	return Hieu, false
}

func mucTheoDongTu(s string) Muc { m, _ := dongTu(s); return m }

// ---- Ghép vào bản đồ ----

var reSoBai = regexp.MustCompile(`(?i)^\s*(?:bài|tiết|§)\s*\d+\s*[.:)\-–]?\s*`)

// gonTen bỏ số bài, dấu câu và hoa thường để so hai tên bài.
func gonTen(s string) string { return gonYC(reSoBai.ReplaceAllString(s, "")) }

func gonYC(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

func (b *BanDo) dauMa() string {
	tu := strings.Fields(strings.ToUpper(excel.KhongDau(b.Mon)))
	s := ""
	switch {
	case len(tu) == 1:
		s = tu[0][:min(4, len(tu[0]))]
	default:
		for _, x := range tu {
			s += x[:1]
		}
	}
	for _, r := range b.Lop {
		if r >= '0' && r <= '9' {
			s += string(r)
		}
	}
	if s == "" {
		s = "YC"
	}
	return s
}

// capMa cấp mã cho một yêu cầu mới: đầu mã, số thứ tự chủ đề, số thứ tự trong chủ đề. Mã đã cấp thì không dùng lại.
func (b *BanDo) capMa(chuDe string) string {
	cd, lon, stt := 0, 0, 0
	for _, y := range b.YC {
		p := strings.Split(y.Ma, ".")
		if len(p) < 3 {
			continue
		}
		n, _ := strconv.Atoi(p[len(p)-2])
		lon = max(lon, n)
		if y.ChuDe == chuDe {
			cd = n
		}
	}
	if cd == 0 {
		cd = lon + 1
	}
	for _, y := range b.YC {
		p := strings.Split(y.Ma, ".")
		if len(p) < 3 {
			continue
		}
		if n, _ := strconv.Atoi(p[len(p)-2]); n == cd {
			x, _ := strconv.Atoi(p[len(p)-1])
			stt = max(stt, x)
		}
	}
	return fmt.Sprintf("%s.%d.%02d", b.dauMa(), cd, stt+1)
}

const (
	ycToiDa  = 1500
	baiToiDa = 600
)

// Nap ghép các bảng vừa đọc vào bản đồ. File được coi là đủ cả chương trình: yêu cầu không còn trong file thì đánh dấu.
func (b *BanDo) Nap(bs [][][]string) (KetNap, error) { return b.nap(bs, false) }

// NapThem ghép một phần, như phân phối chương trình của một học kỳ, và giữ nguyên phần đang có.
func (b *BanDo) NapThem(bs [][][]string) (KetNap, error) { return b.nap(bs, true) }

func (b *BanDo) nap(bs [][][]string, them bool) (k KetNap, err error) {
	k.GhiChu = []string{}
	yc, bai, coYC, coBai := docBang(bs)
	if len(yc) == 0 && len(bai) == 0 {
		if coYC || coBai {
			return k, errors.New("bảng có đúng cột nhưng các dòng bên dưới đều trống")
		}
		return k, errors.New("không thấy bảng nào có cột “Yêu cầu cần đạt”, hoặc cột “Bài học” đi cùng “Số tiết”, “Tiết” hay “Tuần”. File PDF thì mở bằng Word rồi lưu dạng .docx. Có thể dùng file mẫu")
	}
	if len(yc) > ycToiDa || len(bai) > baiToiDa {
		return k, errors.New("file có quá nhiều dòng cho một môn, một lớp. Tách riêng từng lớp rồi nạp lại")
	}
	co := map[string]string{} // câu chữ -> mã
	for _, y := range b.YC {
		co[gonYC(y.Chu)] = y.Ma
	}
	thay := map[string]bool{}
	for _, x := range yc {
		g := gonYC(x.chu)
		ma := co[g]
		if ma == "" {
			ma = b.capMa(x.chuDe)
			co[g] = ma
			b.YC = append(b.YC, YeuCau{Ma: ma, ChuDe: x.chuDe, NoiDung: x.noiDung, Chu: x.chu, Muc: mucTheoDongTu(x.chu)})
			k.YCMoi++
		} else if !thay[ma] {
			y := b.TimYC(ma)
			if y.Bo = false; y.ChuDe == "" {
				y.ChuDe = x.chuDe
			}
		}
		thay[ma] = true
	}
	k.YCGiu = len(thay) - k.YCMoi
	for i := range b.YC {
		if y := &b.YC[i]; coYC && len(yc) > 0 && !them && !thay[y.Ma] {
			if !y.Bo {
				k.YCBo++
			}
			y.Bo = true
		}
	}
	if len(bai) > 0 {
		b.ghepBai(bai, co, them)
		k.SoBai = len(bai)
	}
	b.gonNoi()
	thieu := 0
	for _, x := range b.Bai {
		if !x.Phu && x.SoTiet == 0 {
			thieu++
		}
	}
	if thieu > 0 {
		k.GhiChu = append(k.GhiChu, fmt.Sprintf("%d bài chưa có số tiết. Ma trận chia điểm theo số tiết, nên điền thêm; bài chưa có thì tạm tính 1 tiết.", thieu))
	}
	if n := len(b.chuaNoi()); n > 0 && len(b.Bai) > 0 {
		k.GhiChu = append(k.GhiChu, fmt.Sprintf("%d yêu cầu cần đạt chưa nối với bài nào.", n))
	}
	if len(b.YC) == 0 {
		k.GhiChu = append(k.GhiChu, "File này chưa có yêu cầu cần đạt. Nạp thêm file chương trình môn học của Bộ, hoặc kế hoạch dạy học của tổ có cột đó.")
	}
	return k, nil
}

func (b *BanDo) ghepBai(moi []dongBai, co map[string]string, them bool) {
	cu := map[string]Bai{}
	for _, x := range b.Bai {
		if _, trung := cu[gonTen(x.Ten)]; !trung {
			cu[gonTen(x.Ten)] = x
		}
	}
	var ds []Bai
	if them {
		ds = b.Bai
	}
	for _, m := range moi {
		x, g := m.Bai, gonTen(m.Ten)
		x.YC = []string{}
		for _, y := range m.yc {
			if ma := co[gonYC(y.chu)]; !slices.Contains(x.YC, ma) {
				x.YC = append(x.YC, ma)
			}
		}
		x.DaNhan = len(x.YC) > 0
		if c, trung := cu[g]; trung {
			x.ID = c.ID
			if len(x.YC) == 0 {
				x.YC, x.DaNhan = c.YC, c.DaNhan
			}
			delete(cu, g)
			if them {
				if i := slices.IndexFunc(ds, func(y Bai) bool { return y.ID == x.ID }); i >= 0 {
					ds[i] = x
					continue
				}
			}
		} else {
			b.So++
			x.ID = fmt.Sprintf("b%d", b.So)
		}
		ds = append(ds, x)
	}
	b.Bai = ds
}

// gonNoi bỏ các nối trỏ tới mã không còn dùng.
func (b *BanDo) gonNoi() {
	con := map[string]bool{}
	for _, y := range b.YC {
		con[y.Ma] = !y.Bo
	}
	for i := range b.Bai {
		b.Bai[i].YC = slices.DeleteFunc(append([]string{}, b.Bai[i].YC...), func(ma string) bool { return !con[ma] })
	}
}

func (b *BanDo) chuaNoi() (ds []*YeuCau) {
	noi := map[string]bool{}
	for _, x := range b.Bai {
		for _, ma := range x.YC {
			noi[ma] = true
		}
	}
	for i := range b.YC {
		if y := &b.YC[i]; !y.Bo && !noi[y.Ma] {
			ds = append(ds, y)
		}
	}
	return
}

// ---- Gợi ý nối bài với yêu cầu cần đạt bằng cách so chữ, không cần AI ----

var tuThua = map[string]bool{"bài": true, "một": true, "và": true, "của": true, "các": true, "được": true, "với": true, "trong": true, "có": true, "cho": true, "về": true, "những": true, "là": true, "để": true, "chủ": true, "đề": true, "chương": true}

func tapTu(ds ...string) map[string]bool {
	r := map[string]bool{}
	for _, s := range ds {
		for _, x := range strings.Fields(gonYC(s)) {
			if !tuThua[x] {
				r[x] = true
			}
		}
	}
	return r
}

// GoiYNoi nối mỗi yêu cầu chưa có bài vào bài có tên gần nhất. Nối kiểu này là đề xuất, giáo viên phải xác nhận.
func (b *BanDo) GoiYNoi() (n int) {
	dem, tong := map[string]float64{}, 0.0
	for _, x := range b.Bai {
		for t := range tapTu(reSoBai.ReplaceAllString(x.Ten, "")) {
			dem[t]++
		}
		tong++
	}
	nang := func(t string) float64 { return math.Log(1 + (tong+1)/(dem[t]+0.5)) }
	for _, y := range b.chuaNoi() {
		chu, dau := tapTu(y.Chu, y.NoiDung), tapTu(y.ChuDe)
		tot, diem := -1, 0.0
		for i, x := range b.Bai {
			if x.Phu {
				continue
			}
			khop, het := 0.0, 0.0
			for t := range tapTu(reSoBai.ReplaceAllString(x.Ten, "")) {
				het += nang(t)
				if chu[t] {
					khop += nang(t)
				} else if dau[t] {
					khop += 0.6 * nang(t)
				}
			}
			if het == 0 || khop/het < 0.34 {
				continue
			}
			d := khop * khop / het
			if y.ChuDe != "" && gonYC(x.ChuDe) == gonYC(y.ChuDe) {
				d *= 1.5
			}
			if d > diem {
				tot, diem = i, d
			}
		}
		if tot >= 0 {
			b.Bai[tot].YC = append(b.Bai[tot].YC, y.Ma)
			b.Bai[tot].DaNhan = false
			n++
		}
	}
	return
}

var reMaHop = regexp.MustCompile(`^[A-Z0-9]{1,12}\.\d{1,4}\.\d{1,4}$`)

// Kiem soát bản đồ do trang gửi lên trước khi lưu.
func (b *BanDo) Kiem() error {
	b.Mon, b.Lop, b.Ten = motDong(b.Mon), motDong(b.Lop), motDong(b.Ten)
	switch {
	case b.Mon == "" || b.Lop == "":
		return errors.New("bản đồ cần có môn và lớp")
	case len([]rune(b.Mon)) > 60 || len([]rune(b.Lop)) > 20 || len([]rune(b.Ten)) > 120:
		return errors.New("tên môn, lớp hoặc ghi chú quá dài")
	case len(b.YC) > ycToiDa || len(b.Bai) > baiToiDa:
		return errors.New("bản đồ có quá nhiều dòng")
	}
	ma, id := map[string]bool{}, map[string]bool{}
	for i := range b.YC {
		y := &b.YC[i]
		y.Chu, y.ChuDe, y.NoiDung = motDong(y.Chu), motDong(y.ChuDe), motDong(y.NoiDung)
		if y.Chu == "" {
			return errors.New("có yêu cầu cần đạt để trống. Điền nội dung hoặc xóa dòng đó")
		}
		if len([]rune(y.Chu)) > 2000 {
			return fmt.Errorf("yêu cầu %s quá dài", y.Ma)
		}
		if !y.Muc.HopLe() {
			y.Muc = mucTheoDongTu(y.Chu)
		}
		if !reMaHop.MatchString(y.Ma) {
			y.Ma = ""
			y.Ma = b.capMa(y.ChuDe)
		}
		if ma[y.Ma] {
			return fmt.Errorf("hai yêu cầu cùng mã %s", y.Ma)
		}
		ma[y.Ma] = true
	}
	for i := range b.Bai {
		x := &b.Bai[i]
		if x.Ten = motDong(x.Ten); x.Ten == "" {
			return errors.New("có bài chưa ghi tên. Điền tên hoặc xóa dòng đó")
		}
		if x.SoTiet < 0 || x.SoTiet > 200 || x.Tuan[0] < 0 || x.Tuan[1] < 0 || x.Tuan[1] > 60 {
			return fmt.Errorf("số tiết hoặc tuần của “%s” không hợp lệ", x.Ten)
		}
		if x.Tuan[1] < x.Tuan[0] {
			x.Tuan[1] = x.Tuan[0]
		}
		if x.ID == "" || id[x.ID] {
			b.So++
			x.ID = fmt.Sprintf("b%d", b.So)
		}
		id[x.ID] = true
	}
	b.gonNoi()
	return nil
}
