// Package noidung định nghĩa câu hỏi, đề thi, đáp án; trộn mã đề và chấm điểm.
package noidung

import (
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Loai string

const (
	TracNghiem Loai = "TN"  // chọn một phương án
	DungSai    Loai = "DS"  // mỗi ý chọn Đúng hoặc Sai
	TraLoiNgan Loai = "TLN" // gõ đáp số hoặc cụm từ ngắn
)

var thuTuPhan = []Loai{TracNghiem, DungSai, TraLoiNgan}

// LuaChon là một phương án (TN) hoặc một ý (DS). NoiDung là HTML đã làm sạch.
type LuaChon struct {
	NoiDung string `json:"nd"`
	Anh     string `json:"anh,omitempty"` // data URL
}

// CauHoi là câu gốc trong ngân hàng của trung tâm.
type CauHoi struct {
	So       int       `json:"so"`
	Loai     Loai      `json:"loai"`
	Nhom     string    `json:"nhom,omitempty"`
	Dan      string    `json:"dan,omitempty"` // đoạn dẫn chung của nhóm
	NoiDung  string    `json:"nd"`
	Anh      string    `json:"anh,omitempty"`
	PhuongAn []LuaChon `json:"pa,omitempty"`
	DapAn    string    `json:"dap_an"`
	Diem     float64   `json:"diem"`
	KhongDao bool      `json:"khong_dao,omitempty"`
}

// CauThi là câu trong một mã đề, gửi xuống máy học sinh. Không mang đáp án hay số câu gốc.
type CauThi struct {
	So       int       `json:"so"`
	Loai     Loai      `json:"loai"`
	Dan      string    `json:"dan,omitempty"`
	NoiDung  string    `json:"nd"`
	Anh      string    `json:"anh,omitempty"`
	PhuongAn []LuaChon `json:"pa,omitempty"`
	Diem     float64   `json:"diem"`
}

type DeThi struct {
	MaDe string   `json:"ma_de"`
	Cau  []CauThi `json:"cau"`
}

type DapAnCau struct {
	So   int     `json:"so"`
	Goc  int     `json:"goc"`
	Loai Loai    `json:"loai"`
	Dung string  `json:"dung"`
	Diem float64 `json:"diem"`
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
	SBD        string         `json:"sbd"`
	MaDe       string         `json:"ma_de"`
	Vang       bool           `json:"vang,omitempty"`
	NopLuc     int64          `json:"nop_luc,omitempty"`
	NopKieu    string         `json:"nop_kieu,omitempty"`
	CongGio    int64          `json:"cong_gio,omitempty"` // giây
	RoiManHinh int            `json:"roi_man_hinh,omitempty"`
	BaiMuon    bool           `json:"bai_muon,omitempty"`
	TraLoi     map[int]string `json:"tra_loi"`
	Diem       float64        `json:"diem"`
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
		default:
			bao(c.So, "loại “%s” không có (dùng TN, DS hoặc TLN)", c.Loai)
		}
	}
	return
}

// TronDe tạo một mã đề: giữ thứ tự các phần, đảo câu trong từng phần, đảo phương án.
// Câu cùng nhóm luôn đi liền nhau theo thứ tự gốc.
func TronDe(nguon []CauHoi, maDe string, r *rand.Rand) (DeThi, DapAnDe) {
	de, da := DeThi{MaDe: maDe}, DapAnDe{MaDe: maDe}
	for _, phan := range thuTuPhan {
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
				de.Cau = append(de.Cau, CauThi{So: so, Loai: c.Loai, Dan: dan, NoiDung: c.NoiDung, Anh: c.Anh, PhuongAn: pa, Diem: c.Diem})
				da.Cau = append(da.Cau, DapAnCau{So: so, Goc: c.So, Loai: c.Loai, Dung: dung, Diem: c.Diem})
			}
		}
	}
	return de, da
}

func daoPhuongAn(c CauHoi, r *rand.Rand) ([]LuaChon, string) {
	n := len(c.PhuongAn)
	if c.Loai == TraLoiNgan || n == 0 {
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
