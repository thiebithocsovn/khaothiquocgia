package noidung

import (
	"html"
	"math"
	"regexp"
	"strings"
)

// CaiDat là phần tùy chọn của một ca thi. Ca tạo từ bản cũ không có phần này: mọi giá trị trống nghĩa là chạy như trước.
type CaiDat struct {
	LoaiHinh string   `json:"loai_hinh,omitempty"` // trống: cả đề trên một trang; TaiTruong: từng câu một
	Thang10  bool     `json:"thang_10,omitempty"`  // quy tổng điểm của đề về thang 10
	LamTron  bool     `json:"lam_tron,omitempty"`  // làm tròn điểm cuối về số nguyên
	GioChung bool     `json:"gio_chung,omitempty"` // cả ca bắt đầu và hết giờ cùng lúc; trống: giờ mỗi em tính từ lúc em bấm “Làm bài”
	TheoLop  bool     `json:"theo_lop,omitempty"`  // mỗi lớp trong danh sách là một ca riêng, có mã và giờ mở đề của mình
	Phieu    PhieuNop `json:"phieu,omitzero"`

	ThucHanhChung bool `json:"thuc_hanh_chung,omitempty"` // làm câu thực hành lúc nào cũng được; trống: nộp các phần khác xong mới mở phần thực hành
}

// TaiTruong: giao diện từng câu, đi lại tự do giữa các câu.
const TaiTruong = "tai_truong"

// PhieuNop là cách in phiếu xác nhận nộp bài. Môn lấy từ ca thi.
type PhieuNop struct {
	Truong   string `json:"truong,omitempty"`
	GiamThi  string `json:"giam_thi,omitempty"`
	TuIn     bool   `json:"tu_in,omitempty"`
	InDapAn  bool   `json:"in_dap_an,omitempty"`
	InCauHoi bool   `json:"in_cau_hoi,omitempty"`
}

// BuocDiem là bước nhỏ nhất khi đặt điểm và khi chấm tay.
const BuocDiem = 0.25

// DungBuoc cho biết số điểm có theo bước 0,25 không.
func DungBuoc(x float64) bool { return math.Abs(x/BuocDiem-math.Round(x/BuocDiem)) < 1e-9 }

// ChamTay đúng với loại câu máy không tự chấm được.
func (l Loai) ChamTay() bool { return l == TuLuan || l == ThucHanh }

// KetQuaCham là điểm của một bài sau khi gộp phần máy chấm và phần giáo viên chấm.
type KetQuaCham struct {
	Diem    float64         // điểm cuối, đã quy đổi và làm tròn theo CaiDat
	Tho     float64         // tổng điểm từng câu
	Toi     float64         // điểm tối đa của đề
	TheoCau map[int]float64 // điểm từng câu; câu chờ chấm không có trong này
	ChoCham []int           // các câu có bài làm mà giáo viên chưa chấm
}

// ChamDu chấm một bài. tay là điểm giáo viên cho từng câu tự luận, thực hành.
func ChamDu(da DapAnDe, traLoi map[int]string, tay map[int]float64, cd CaiDat) KetQuaCham {
	k := KetQuaCham{TheoCau: make(map[int]float64, len(da.Cau))}
	tho, toi := 0.0, 0.0
	for _, c := range da.Cau {
		toi += c.Diem
		d := 0.0
		if c.Loai.ChamTay() {
			if strings.TrimSpace(traLoi[c.So]) != "" || c.Nop == NopTrucTiep { // chấm tại lớp: không có bài nộp vẫn phải chờ giáo viên
				x, co := tay[c.So]
				if !co {
					k.ChoCham = append(k.ChoCham, c.So)
					continue
				}
				d = max(0, min(x, c.Diem))
			}
		} else {
			d = ChamCau(c, traLoi[c.So])
		}
		k.TheoCau[c.So] = d
		tho += d
	}
	k.Tho, k.Toi, k.Diem = tron2(tho), tron2(toi), tron2(tho)
	if cd.Thang10 && toi > 0 {
		k.Diem = tron2(tho / toi * 10)
	}
	if cd.LamTron {
		k.Diem = math.Floor(k.Diem + 0.5)
	}
	return k
}

var (
	theHTML = regexp.MustCompile(`</?([a-zA-Z][a-zA-Z0-9]*)(?:[\s/][^<>]*)?>|<!--.*?-->`)
	anhHop  = regexp.MustCompile(`^data:image/(png|jpeg|gif|webp);base64,[A-Za-z0-9+/]+=*$`)
)

var theDuoc = map[string]bool{"b": true, "i": true, "u": true, "sup": true, "sub": true, "br": true}

// LamSach chỉ giữ chữ và sáu thẻ định dạng, bỏ mọi thuộc tính. Nội dung câu hỏi soạn trên trang phải qua đây.
func LamSach(s string) string {
	var b strings.Builder
	chu := func(x string) { b.WriteString(html.EscapeString(html.UnescapeString(x))) }
	cuoi := 0
	for _, m := range theHTML.FindAllStringSubmatchIndex(s, -1) {
		chu(s[cuoi:m[0]])
		cuoi = m[1]
		if m[2] < 0 {
			continue
		}
		ten := strings.ToLower(s[m[2]:m[3]])
		switch {
		case !theDuoc[ten]:
		case ten == "br":
			b.WriteString("<br>")
		case s[m[0]+1] == '/':
			b.WriteString("</" + ten + ">")
		default:
			b.WriteString("<" + ten + ">")
		}
	}
	chu(s[cuoi:])
	x := strings.ReplaceAll(b.String(), "\u00a0", " ")
	for {
		y := strings.TrimSpace(x)
		y = strings.TrimSuffix(strings.TrimPrefix(y, "<br>"), "<br>")
		if y == x {
			return x
		}
		x = y
	}
}

// AnhHopLe kiểm hình gửi kèm câu hỏi: đúng dạng và không quá 1,5 MB.
func AnhHopLe(s string) bool { return s == "" || len(s) < 2<<20 && anhHop.MatchString(s) }

// GonCau làm sạch một câu soạn trên trang trước khi lưu, và bỏ những phần không thuộc loại câu đó.
func GonCau(c CauHoi) CauHoi {
	c.NoiDung, c.Dan, c.Nhom = LamSach(c.NoiDung), LamSach(c.Dan), strings.TrimSpace(c.Nhom)
	gon := func(ds []LuaChon) (r []LuaChon) {
		for _, p := range ds {
			r = append(r, LuaChon{NoiDung: LamSach(p.NoiDung), Anh: p.Anh})
		}
		return
	}
	c.PhuongAn, c.Phai, c.DapAn = gon(c.PhuongAn), gon(c.Phai), strings.TrimSpace(c.DapAn)
	if c.Loai != GhepNoi {
		c.Phai = nil
	}
	if c.Loai == TraLoiNgan || c.Loai.ChamTay() {
		c.PhuongAn, c.KhongDao = nil, false
	} else {
		c.DapAn = strings.ToUpper(c.DapAn)
	}
	gonTay(&c, gon)
	c.Gan = GonGan(c.Gan, c)
	return c
}

// GonGan bỏ phần gắn không dùng được. Câu đúng sai gắn từng ý thì số mục phải khớp số ý.
func GonGan(ds []GanYC, c CauHoi) (r []GanYC) {
	for _, g := range ds {
		if g.YC == "" || len(g.YC) > 40 || !g.Muc.HopLe() {
			return nil
		}
		r = append(r, g)
	}
	if len(r) > 1 && (c.Loai != DungSai || len(r) != len(c.PhuongAn)) {
		return r[:1]
	}
	return
}
