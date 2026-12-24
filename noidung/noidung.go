// Package noidung định nghĩa câu hỏi, đề thi, đáp án; trộn mã đề và chấm điểm.
package noidung

import (
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Loai string

const (
	TracNghiem Loai = "TN"  // chọn một phương án
	DungSai    Loai = "DS"  // mỗi ý chọn Đúng hoặc Sai
	TraLoiNgan Loai = "TLN" // gõ đáp số hoặc cụm từ ngắn
	GhepNoi    Loai = "GN"  // nối mỗi ý bên trái với một ý bên phải
	TuLuan     Loai = "TL"  // viết bài, giáo viên chấm
	ThucHanh   Loai = "TH"  // làm trên máy rồi nộp tệp, giáo viên chấm
)

// ThuTuPhan là thứ tự các phần trong mỗi mã đề.
var ThuTuPhan = []Loai{TracNghiem, DungSai, TraLoiNgan, GhepNoi, TuLuan, ThucHanh}

// Muc là mức độ của câu hỏi theo Công văn 7991: Biết, Hiểu, Vận dụng.
type Muc string

const (
	Biet    Muc = "B"
	Hieu    Muc = "H"
	VanDung Muc = "V"
)

// CacMuc xếp từ thấp đến cao.
var CacMuc = []Muc{Biet, Hieu, VanDung}

func (m Muc) HopLe() bool { return slices.Contains(CacMuc, m) }

// GanYC cho biết câu này kiểm tra yêu cầu cần đạt nào, ở mức nào.
type GanYC struct {
	YC  string `json:"yc"`
	Muc Muc    `json:"muc"`
}

// LuaChon là một phương án (TN) hoặc một ý (DS). NoiDung là HTML đã làm sạch.
type LuaChon struct {
	NoiDung string `json:"nd"`
	Anh     string `json:"anh,omitempty"` // data URL
}

// CauHoi là câu gốc trong ngân hàng của trung tâm.
type CauHoi struct {
	ID       string    `json:"id,omitempty"`  // không đổi khi xếp lại câu
	Lan      int       `json:"lan,omitempty"` // số lần sửa, để hai cửa sổ không ghi đè nhau
	So       int       `json:"so"`
	Loai     Loai      `json:"loai"`
	Nhom     string    `json:"nhom,omitempty"`
	Dan      string    `json:"dan,omitempty"` // đoạn dẫn chung của nhóm
	NoiDung  string    `json:"nd"`
	Anh      string    `json:"anh,omitempty"`
	PhuongAn []LuaChon `json:"pa,omitempty"`
	Phai     []LuaChon `json:"phai,omitempty"` // GN: cột bên phải, có thể nhiều hơn cột trái
	DapAn    string    `json:"dap_an"`         // GN: "BAC" là ý 1 nối B, ý 2 nối A, ý 3 nối C. TL, TH: hướng dẫn chấm
	Diem     float64   `json:"diem"`
	KhongDao bool      `json:"khong_dao,omitempty"`

	Y       []LuaChon `json:"y,omitempty"`        // TH: các ý a, b, c
	Nop     string    `json:"nop,omitempty"`      // TH: cách nhận bài
	LoaiTep string    `json:"loai_tep,omitempty"` // TH: loại tệp được nộp, trống là mọi loại
	TieuChi []TieuChi `json:"tieu_chi,omitempty"` // TL, TH: có thì điểm câu bằng tổng các tiêu chí
	Gan     []GanYC   `json:"gan,omitempty"`      // yêu cầu cần đạt: một mục cho cả câu, hoặc mỗi ý của câu đúng sai một mục. Không gửi cho học sinh
	Kho     string    `json:"kho,omitempty"`      // mã câu trong kho của bản đồ chương trình
	Tach    []TieuChi `json:"tach,omitempty"`     // các ý tách từ hướng dẫn chấm của câu cũ, chỉ để khung soạn điền sẵn, không lưu
}

// CauThi là câu trong một mã đề, gửi xuống máy học sinh. Không mang đáp án hay số câu gốc.
type CauThi struct {
	So       int       `json:"so"`
	Loai     Loai      `json:"loai"`
	Dan      string    `json:"dan,omitempty"`
	NoiDung  string    `json:"nd"`
	Anh      string    `json:"anh,omitempty"`
	PhuongAn []LuaChon `json:"pa,omitempty"`
	Phai     []LuaChon `json:"phai,omitempty"`
	Diem     float64   `json:"diem"`
	Y        []LuaChon `json:"y,omitempty"`
	Nop      string    `json:"nop,omitempty"`
	LoaiTep  string    `json:"loai_tep,omitempty"`
}

type DeThi struct {
	MaDe  string   `json:"ma_de"`
	Cau   []CauThi `json:"cau"`
	KinTH []byte   `json:"kin_th,omitempty"` // các câu thực hành còn niêm phong, ở đề chia hai phần
}

type DapAnCau struct {
	So   int     `json:"so"`
	Goc  int     `json:"goc"`
	Loai Loai    `json:"loai"`
	Dung string  `json:"dung"`
	Diem float64 `json:"diem"`

	Nop     string    `json:"nop,omitempty"`
	TieuChi []TieuChi `json:"tieu_chi,omitempty"`
}

type DapAnDe struct {
	MaDe string     `json:"ma_de"`
	Cau  []DapAnCau `json:"cau"`
}

type ThiSinh struct {
	SBD      string `json:"sbd"`
	HoTen    string `json:"ho_ten"`
	NgaySinh string `json:"ngay_sinh,omitempty"`
	Lop      string `json:"lop,omitempty"`
	Phong    string `json:"phong"`
	MaDe     string `json:"ma_de"`
	MaRieng  string `json:"ma_rieng,omitempty"`
	Anh      []byte `json:"anh,omitempty"`
	Truong   string `json:"truong,omitempty"`
}

// KetQuaBai là bài của một em trong file kết quả gửi về trung tâm.
type KetQuaBai struct {
	SBD        string          `json:"sbd"`
	MaDe       string          `json:"ma_de"`
	Vang       bool            `json:"vang,omitempty"`
	LamLuc     int64           `json:"lam_luc,omitempty"` // lúc em bấm “Làm bài”, chỉ có ở ca tính giờ riêng từng em
	NopLuc     int64           `json:"nop_luc,omitempty"`
	NopKieu    string          `json:"nop_kieu,omitempty"`
	CongGio    int64           `json:"cong_gio,omitempty"` // giây
	RoiManHinh int             `json:"roi_man_hinh,omitempty"`
	ViPham     int             `json:"vi_pham,omitempty"` // số lần bị cảnh báo gian lận, gồm cả các lần rời màn hình
	BaiMuon    bool            `json:"bai_muon,omitempty"`
	TraLoi     map[int]string  `json:"tra_loi"`
	Diem       float64         `json:"diem"`
	DiemTay    map[int]float64 `json:"diem_tay,omitempty"` // câu trong mã đề của em -> điểm giáo viên chấm
	ChoCham    int             `json:"cho_cham,omitempty"`
}

type DongNhatKy struct {
	Luc     int64  `json:"luc"`
	SBD     string `json:"sbd,omitempty"`
	Nguoi   string `json:"nguoi,omitempty"`
	Loai    string `json:"loai"`
	ChiTiet string `json:"chi_tiet,omitempty"`
}

type KetQua struct {
	KyThi   string       `json:"ky_thi"`
	Truong  string       `json:"truong"`
	BatDau  int64        `json:"bat_dau"`
	XuatLuc time.Time    `json:"xuat_luc"`
	Bai     []KetQuaBai  `json:"bai"`
	NhatKy  []DongNhatKy `json:"nhat_ky"`
}

func tron2(x float64) float64 { return math.Round(x*100) / 100 }

// Thang điểm câu đúng/sai 4 ý: 1 ý 10%, 2 ý 25%, 3 ý 50%, 4 ý 100%.
var bacThang = [5]float64{0, 0.1, 0.25, 0.5, 1}

// ChamCau trả về điểm của một câu.
func ChamCau(c DapAnCau, traLoi string) float64 {
	switch c.Loai {
	case TracNghiem:
		if tl := strings.ToUpper(strings.TrimSpace(traLoi)); tl != "" && tl == c.Dung {
			return c.Diem
		}
	case DungSai:
		dung, n := 0, len(c.Dung)
		for i := 0; i < n && i < len(traLoi); i++ {
			if traLoi[i] == c.Dung[i] {
				dung++
			}
		}
		if n == 4 {
			return c.Diem * bacThang[dung]
		}
		if n > 0 {
			return c.Diem * float64(dung) / float64(n)
		}
	case GhepNoi:
		dung, n := 0, len(c.Dung)
		for i := 0; i < n && i < len(traLoi); i++ {
			if traLoi[i] == c.Dung[i] {
				dung++
			}
		}
		if n > 0 {
			return c.Diem * float64(dung) / float64(n)
		}
	case TraLoiNgan:
		if strings.TrimSpace(traLoi) == "" {
			return 0
		}
		for _, d := range strings.Split(c.Dung, "|") {
			if trungDapSo(d, traLoi) {
				return c.Diem
			}
		}
	}
	return 0
}

var soThapPhan = regexp.MustCompile(`^[+-]?\d+(\.\d+)?$`)

func trungDapSo(a, b string) bool {
	a, b = chuanHoa(a), chuanHoa(b)
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	sa, sb := strings.ReplaceAll(a, ",", "."), strings.ReplaceAll(b, ",", ".")
	if soThapPhan.MatchString(sa) && soThapPhan.MatchString(sb) {
		x, _ := strconv.ParseFloat(sa, 64)
		y, _ := strconv.ParseFloat(sb, 64)
		return x == y
	}
	return false
}

func chuanHoa(s string) string {
	s = strings.NewReplacer("−", "-", "–", "-", "\u00a0", " ").Replace(s)
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// ChamBai chấm cả bài, trả về tổng điểm và điểm từng câu.
func ChamBai(da DapAnDe, traLoi map[int]string) (float64, map[int]float64) {
	tong, ct := 0.0, make(map[int]float64, len(da.Cau))
	for _, c := range da.Cau {
		d := ChamCau(c, traLoi[c.So])
		ct[c.So] = d
		tong += d
	}
	return tron2(tong), ct
}

func TongDiem(ds []CauHoi) float64 {
	t := 0.0
	for _, c := range ds {
		t += c.Diem
	}
	return tron2(t)
}

// KiemTra trả về danh sách lỗi khiến ngân hàng câu hỏi chưa thể trộn đề.
func KiemTra(ds []CauHoi) (loi []string) {
	bao := func(so int, s string, a ...any) { loi = append(loi, fmt.Sprintf("Câu %d: ", so)+fmt.Sprintf(s, a...)) }
	for _, c := range ds {
		if strings.TrimSpace(c.NoiDung) == "" && c.Anh == "" {
			bao(c.So, "chưa có nội dung")
		}
		if c.Diem < 0 || math.IsNaN(c.Diem) || c.Diem > 100 {
			bao(c.So, "điểm không hợp lệ")
		}
		n := len(c.PhuongAn)
		switch c.Loai {
		case TracNghiem:
			if n < 2 {
				bao(c.So, "cần ít nhất 2 phương án")
			} else if len(c.DapAn) != 1 || c.DapAn[0] < 'A' || int(c.DapAn[0]-'A') >= n {
				bao(c.So, "đáp án “%s” không khớp với %d phương án", c.DapAn, n)
			}
		case DungSai:
			if n < 2 {
				bao(c.So, "cần các ý để chọn đúng/sai")
			} else if len(c.DapAn) != n || strings.Trim(c.DapAn, "DS") != "" {
				bao(c.So, "đáp án cần đủ %d ý, ghi như Đ,S,Đ,S", n)
			}
		case TraLoiNgan:
			if strings.TrimSpace(c.DapAn) == "" {
				bao(c.So, "chưa có đáp án")
			}
		case GhepNoi:
			p := len(c.Phai)
			if n < 2 || p < n {
				bao(c.So, "cần ít nhất 2 cặp để ghép nối")
			} else if n > 10 || p > 12 {
				bao(c.So, "nhiều nhất 10 cặp và 12 ý bên phải")
			} else if len(c.DapAn) != n || strings.IndexFunc(c.DapAn, func(r rune) bool { return r < 'A' || int(r-'A') >= p }) >= 0 {
				bao(c.So, "chưa nối đủ %d ý bên trái", n)
			}
		case TuLuan, ThucHanh:
			if c.Diem == 0 && len(c.TieuChi) == 0 {
				bao(c.So, "chưa đặt điểm")
			}
			for _, x := range LoiTay(c) {
				bao(c.So, "%s", x)
			}
		default:
			bao(c.So, "loại “%s” không có (dùng TN, DS, TLN, GN, TL hoặc TH)", c.Loai)
		}
	}
	return
}

// TronDe tạo một mã đề: giữ thứ tự các phần, đảo câu trong từng phần, đảo phương án.
// Câu cùng nhóm luôn đi liền nhau theo thứ tự gốc.
func TronDe(nguon []CauHoi, maDe string, r *rand.Rand) (DeThi, DapAnDe) {
	de, da := DeThi{MaDe: maDe}, DapAnDe{MaDe: maDe}
	for _, phan := range ThuTuPhan {
		var khoi [][]CauHoi
		viTri := map[string]int{}
		for _, c := range nguon {
			if c.Loai != phan {
				continue
			}
			if c.Nhom != "" {
				if i, co := viTri[c.Nhom]; co {
					khoi[i] = append(khoi[i], c)
					continue
				}
				viTri[c.Nhom] = len(khoi)
			}
			khoi = append(khoi, []CauHoi{c})
		}
		r.Shuffle(len(khoi), func(i, j int) { khoi[i], khoi[j] = khoi[j], khoi[i] })
		for _, k := range khoi {
			dan := ""
			for _, c := range k {
				if c.Dan != "" {
					dan = c.Dan
					break
				}
			}
			for _, c := range k {
				so := len(de.Cau) + 1
				pa, dung := daoPhuongAn(c, r)
				var phai []LuaChon
				if c.Loai == GhepNoi {
					pa, phai, dung = daoGhep(c, r)
				}
				de.Cau = append(de.Cau, CauThi{So: so, Loai: c.Loai, Dan: dan, NoiDung: c.NoiDung, Anh: c.Anh, PhuongAn: pa, Phai: phai, Diem: c.Diem, Y: c.Y, Nop: c.Nop, LoaiTep: c.LoaiTep})
				da.Cau = append(da.Cau, DapAnCau{So: so, Goc: c.So, Loai: c.Loai, Dung: dung, Diem: c.Diem, Nop: c.Nop, TieuChi: c.TieuChi})
			}
		}
	}
	return de, da
}

func daoPhuongAn(c CauHoi, r *rand.Rand) ([]LuaChon, string) {
	n := len(c.PhuongAn)
	if c.Loai == TraLoiNgan || c.Loai == GhepNoi || c.Loai.ChamTay() || n == 0 {
		return nil, c.DapAn
	}
	if c.KhongDao {
		return append([]LuaChon(nil), c.PhuongAn...), c.DapAn
	}
	thuTu := r.Perm(n)
	pa := make([]LuaChon, n)
	dung := make([]byte, 0, n)
	for moi, cu := range thuTu {
		pa[moi] = c.PhuongAn[cu]
		if c.Loai == DungSai {
			dung = append(dung, c.DapAn[cu])
		} else if cu == int(c.DapAn[0]-'A') {
			dung = append(dung, byte('A'+moi))
		}
	}
	return pa, string(dung)
}

// daoGhep đảo cả hai cột. Cột phải luôn đảo: giữ nguyên thì nối theo thứ tự là trúng hết.
func daoGhep(c CauHoi, r *rand.Rand) (trai, phai []LuaChon, dung string) {
	tt, tp := r.Perm(len(c.PhuongAn)), r.Perm(len(c.Phai))
	if c.KhongDao {
		slices.Sort(tt)
	}
	o := make([]byte, len(c.Phai)) // chữ cũ -> chữ mới
	for moi, cu := range tp {
		phai = append(phai, c.Phai[cu])
		o[cu] = byte('A' + moi)
	}
	d := make([]byte, 0, len(tt))
	for _, cu := range tt {
		trai = append(trai, c.PhuongAn[cu])
		d = append(d, o[c.DapAn[cu]-'A'])
	}
	return trai, phai, string(d)
}
