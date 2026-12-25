package maychu

import (
	"cmp"
	"crypto/hmac"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

/*
Nhiều trường dùng chung một máy chủ, mỗi trường là một vùng riêng. Có ba cấp quyền:

	quản trị hệ thống  duyệt và khóa trường, đặt hạn mức, mở ca thi chung cho nhiều trường, trông coi máy chủ
	quản trị trường    duyệt giáo viên, cấp quyền mở ca thi, xem mọi ca thi của trường mình
	giáo viên          soạn đề, mở ca (khi được phép), theo dõi và chấm ca của mình

Mọi kiểm tra quyền đi qua các hàm quanLyTruong, laChu và dieuHanh ở cuối file này.
*/

// Truong là một nhà trường dùng hệ thống.
type Truong struct {
	ID        string `json:"id"`
	Ma        string `json:"ma"`                 // mã ngắn để ghi trong file Excel khi nhiều trường thi chung đề
	MaChung   string `json:"ma_chung,omitempty"` // mã do trang trung tâm cấp, không trùng với trường ở máy khác
	Ten       string `json:"ten"`
	Noi       string `json:"noi,omitempty"`
	LienHe    string `json:"lien_he,omitempty"`
	TrangThai string `json:"trang_thai"`
	TaoLuc    int64  `json:"tao_luc"`
	MaDangKy  string `json:"ma_dang_ky,omitempty"` // giáo viên có mã này thì đăng ký xong dùng được ngay
	DuyetCa   bool   `json:"duyet_ca,omitempty"`   // giáo viên phải được quản trị trường cho phép mới mở ca được
	ToiDaEm   int    `json:"toi_da_em,omitempty"`  // số em nhiều nhất trong các ca đang mở cùng lúc; 0 là không giới hạn
	Tinh      string `json:"tinh,omitempty"`       // tỉnh, thành phố; trống là chưa khai, không đoán từ tên hay địa chỉ
}

const banCauHinh = 3 // từ bản 3 mọi tài khoản gắn với một trường

func timTruong(ds []Truong, id string) *Truong {
	if i := slices.IndexFunc(ds, func(t Truong) bool { return t.ID == id }); i >= 0 && id != "" {
		return &ds[i]
	}
	return nil
}

const tenTruongTam = "Trường của tôi"

// tenTruongCua: tên trường hiện cho học sinh và in trên phiếu. Tên trong hệ thống được ưu tiên hơn tên ghi trong file Excel.
func (ch *CauHinh) tenTruongCua(t TheCa, trongDe string) string {
	if x := timTruong(ch.Truong, ch.truongCuaCa(t)); x != nil && x.Ten != tenTruongTam {
		return x.Ten
	}
	return trongDe
}

// maHien là mã hiện cho người dùng: mã của trang trung tâm, chưa nối thì mã của máy này.
func (t *Truong) maHien() string { return cmp.Or(t.MaChung, t.Ma) }

// nhanMaTruong ghi mã trang trung tâm cấp. Mã cũ vẫn giữ, vì có thể đã ghi trong danh sách học sinh.
func (m *MayChu) nhanMaTruong(ma map[string]string) error {
	if ma == nil || !slices.ContainsFunc(m.CauHinh().Truong, func(t Truong) bool { return t.MaChung != ma[t.ID] }) {
		return nil // trung tâm bản cũ, hoặc không có gì đổi
	}
	return m.suaChung(func(ch *CauHinh) error {
		for i := range ch.Truong {
			ch.Truong[i].MaChung = ma[ch.Truong[i].ID]
		}
		return nil
	})
}

func gonChu(s string) string { return strings.Join(strings.Fields(s), " ") }

func (ch *CauHinh) maTruongMoi() string {
	for i := len(ch.Truong) + 1; ; i++ {
		ma := fmt.Sprintf("T%03d", i)
		if !slices.ContainsFunc(ch.Truong, func(t Truong) bool { return t.Ma == ma }) {
			return ma
		}
	}
}

// themTruong kiểm và thêm một trường. Gọi trong suaChung hoặc khi giữ m.mu.
func (ch *CauHinh) themTruong(t Truong) (Truong, error) {
	t.Ten, t.Noi, t.LienHe = gonChu(t.Ten), gonChu(t.Noi), gonChu(t.LienHe)
	if n := len([]rune(t.Ten)); n < 3 || n > 80 {
		return t, loi(400, "Tên trường cần từ 3 đến 80 ký tự.")
	}
	if !tinhHopLe(t.Tinh) {
		return t, errTinh
	}
	if len([]rune(t.Noi)) > 120 || len([]rune(t.LienHe)) > 80 {
		return t, loi(400, "Địa chỉ hoặc số liên hệ quá dài.")
	}
	cho := 0
	for _, x := range ch.Truong {
		if soTen(x.Ten) == soTen(t.Ten) && soTen(x.Noi) == soTen(t.Noi) {
			return t, loi(400, "Trường này đã có trong hệ thống. Giáo viên của trường chọn tên trường ở trang đăng ký tài khoản.")
		}
		if x.TrangThai == ChoDuyet {
			cho++
		}
	}
	if t.TrangThai == ChoDuyet && cho >= 200 || len(ch.Truong) >= 3000 {
		return t, loi(400, "Đang có quá nhiều trường chờ duyệt. Hãy đăng ký lại sau.")
	}
	t.ID, t.Ma, t.TaoLuc = fmt.Sprintf("%x", matma.NgauNhien(5)), ch.maTruongMoi(), time.Now().UnixMilli()
	ch.Truong = append(ch.Truong, t)
	return t, nil
}

// soTen đưa tên về dạng để so khớp: không phân biệt hoa thường, dấu cách, dấu chấm, gạch nối.
func soTen(s string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(" .,-–_'\"()", r) {
			return -1
		}
		return r
	}, strings.ToLower(strings.TrimSpace(s)))
}

// doiTenCu đổi tên mặc định “Ca thi …” ghi trong danh sách các kỳ thi đã cất từ bản trước.
func (ch *CauHinh) doiTenCu() {
	for _, t := range ch.Ca {
		if t.Cat != nil {
			t.Cat.Ten = TenKyThi(t.Cat.Ten)
		}
	}
}

// nangCap đưa dữ liệu của bản trước về dạng hiện tại: cả máy chủ là một trường. Trả về true nếu có đổi.
func (m *MayChu) nangCap() bool {
	if m.ch.Vai == "" || m.ch.Vai == VaiDuPhong || m.ch.Ban >= banCauHinh {
		return false
	}
	if len(m.ch.Truong) == 0 {
		m.motTruong()
	}
	m.ch.Ban = banCauHinh
	return true
}

// motTruong lập trường đầu tiên và xếp mọi tài khoản đang có vào trường đó.
func (m *MayChu) motTruong() {
	ten := m.ch.TrangChu.TenTruong
	if len([]rune(ten)) < 3 {
		ten = tenTruongTam
	}
	t, err := m.ch.themTruong(Truong{Ten: ten, TrangThai: HoatDong, MaDangKy: m.ch.MaDangKy})
	if err != nil {
		return
	}
	m.ch.MaDangKy = ""
	m.ch.TaiKhoan, m.ch.Ca = slices.Clone(m.ch.TaiKhoan), maps.Clone(m.ch.Ca)
	for i := range m.ch.TaiKhoan {
		m.ch.TaiKhoan[i].Truong = t.ID
	}
	for ky, x := range m.ch.Ca {
		x.Truong = t.ID
		m.ch.Ca[ky] = x
	}
}

// suaChung đổi trường, tài khoản hoặc phiếu duyệt rồi ghi xuống đĩa; hỏng giữa chừng thì giữ nguyên như cũ.
func (m *MayChu) suaChung(f func(ch *CauHinh) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ch.Vai == VaiDuPhong || m.ch.BiThayThe {
		return loi(409, "Trường và tài khoản được quản lý trên máy chính. Làm việc này ở máy đó.")
	}
	cu := m.ch
	m.ch.TaiKhoan, m.ch.Truong, m.ch.Duyet = slices.Clone(cu.TaiKhoan), slices.Clone(cu.Truong), maps.Clone(cu.Duyet)
	err := f(&m.ch)
	if err == nil {
		err = m.luuCH()
	}
	if err != nil {
		m.ch = cu
	} else {
		m.baoThayDoi()
	}
	return err
}

// ---- Quyền ----

// quanLyTruong: người này quản trị được trường đó không.
func (n nguoiDung) quanLyTruong(id string) bool {
	return n.QuanTri() || n.Vai == QuanTriTruong && id != "" && n.TaiKhoan.Truong == id
}

func (ch *CauHinh) truongCuaNguoi(id string) string {
	if id == idTrungTam {
		return ch.truongDuyNhat()
	}
	for i := range ch.TaiKhoan {
		if ch.TaiKhoan[i].ID == id {
			return ch.TaiKhoan[i].Truong
		}
	}
	return ""
}

// truongCuaCa: trường tổ chức ca này. Ca mở từ bản trước thì theo trường của người mở.
func (ch *CauHinh) truongCuaCa(t TheCa) string {
	if t.Truong != "" {
		return t.Truong
	}
	return ch.truongCuaNguoi(t.Chu)
}

// laChuDe: người soạn đề, quản trị của trường người đó, hoặc quản trị hệ thống. Xem và sửa được đề.
func (ch *CauHinh) laChuDe(n nguoiDung, chu string) bool {
	return n.QuanTri() || chu != "" && chu == n.ID || n.Vai == QuanTriTruong && n.quanLyTruong(ch.truongCuaNguoi(chu))
}

// dieuHanh: người được trông coi một ca đang mở. Với đề chung nhiều trường thì trường điều hành ca của mình mà không xem được đề.
func (ch *CauHinh) dieuHanh(n nguoiDung, t TheCa) bool {
	return ch.laChuDe(n, t.Chu) || t.PhuTrach != "" && t.PhuTrach == n.ID || n.quanLyTruong(ch.truongCuaCa(t))
}

// ---- Đường dẫn ----

var soDienThoai = regexp.MustCompile(`^[0-9+() .-]{8,20}$|^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func (m *MayChu) duongTruong(x *http.ServeMux) {
	x.Handle("GET /api/truong-mo", ham(func(w http.ResponseWriter, r *http.Request) (any, error) {
		ch := m.CauHinh()
		ds := []map[string]string{}
		if ch.NhieuTruong {
			for _, t := range ch.Truong {
				if t.TrangThai == HoatDong {
					ds = append(ds, map[string]string{"id": t.ID, "ten": t.Ten, "noi": t.Noi, "tinh": t.Tinh})
				}
			}
		}
		return map[string]any{"nhieu_truong": ch.NhieuTruong, "ds": ds, "cac_tinh": cacTinh}, nil
	}))
	x.Handle("POST /api/truong/dang-ky", ham(m.dangKyTruong))
	x.Handle("GET /api/qt/truong", m.gv(m.danhSachTruong))
	x.Handle("POST /api/qt/truong", m.gv(m.lenhTruong))
}

// dangKyTruong: một trường mới xin vào hệ thống, kèm tài khoản người quản trị của trường.
func (m *MayChu) dangKyTruong(w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		TenTruong string `json:"ten_truong"`
		Noi       string `json:"noi"`
		Tinh      string `json:"tinh"`
		LienHe    string `json:"lien_he"`
		HoTen     string `json:"ho_ten"`
		DangNhap  string `json:"dang_nhap"`
		MatKhau   string `json:"mat_khau"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if !m.CauHinh().NhieuTruong {
		return nil, loi(403, "Máy chủ này chỉ dành cho một trường.")
	}
	k := "dk" + ipKhach(r)
	if !m.chanDo.duoc(k, 20) {
		return nil, loi(429, "Có quá nhiều lượt đăng ký từ máy này. Chờ một phút rồi thử lại.")
	}
	m.chanDo.sai(k)
	if !soDienThoai.MatchString(strings.TrimSpace(y.LienHe)) {
		return nil, loi(400, "Cần số điện thoại hoặc email của trường, để quản trị hệ thống gọi xác minh.")
	}
	t, err := taoTaiKhoan(y.HoTen, "", y.DangNhap)
	if err != nil {
		return nil, err
	}
	if err := kiemMatKhau(y.MatKhau); err != nil {
		return nil, err
	}
	t.Vai, t.TrangThai, t.MatKhau = QuanTriTruong, HoatDong, m.bamMatKhau(y.MatKhau)
	var tr Truong
	if err := m.suaChung(func(ch *CauHinh) (err error) {
		if tr, err = ch.themTruong(Truong{Ten: y.TenTruong, Noi: y.Noi, Tinh: y.Tinh, LienHe: y.LienHe, TrangThai: ChoDuyet, DuyetCa: true}); err != nil {
			return err
		}
		t.Truong = tr.ID
		return ch.themTaiKhoan(t)
	}); err != nil {
		return nil, err
	}
	m.ghiQT(nguoiDung{TaiKhoan: t}, tr.ID, "truong_dang_ky", tr.Ten)
	return map[string]string{"trang_thai": ChoDuyet}, nil
}

func (m *MayChu) danhSachTruong(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	ch := m.CauHinh()
	type dong struct {
		Truong
		GiaoVien int    `json:"giao_vien"`
		ChoDuyet int    `json:"cho_duyet"`
		NguoiQT  string `json:"nguoi_qt"`
		SoCa     int    `json:"so_ca"`
	}
	ds, vi := []*dong{}, map[string]*dong{}
	for _, t := range ch.Truong {
		if n.quanLyTruong(t.ID) {
			d := &dong{Truong: t}
			ds, vi[t.ID] = append(ds, d), d
		}
	}
	for _, t := range ch.TaiKhoan {
		d := vi[t.Truong]
		if d == nil {
			continue
		}
		if t.TrangThai == ChoDuyet {
			d.ChoDuyet++
		} else {
			d.GiaoVien++
		}
		if t.Vai == QuanTriTruong && d.NguoiQT == "" {
			d.NguoiQT = t.Ten + ", " + t.DangNhap
		}
	}
	for _, t := range ch.Ca {
		if d := vi[ch.truongCuaCa(t)]; d != nil {
			d.SoCa++
		}
	}
	return map[string]any{"ds": ds, "nhieu_truong": ch.NhieuTruong, "cac_tinh": cacTinh}, nil
}

func (m *MayChu) lenhTruong(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		ID       string `json:"id"`
		Lenh     string `json:"lenh"`
		Ten      string `json:"ten"`
		Noi      string `json:"noi"`
		Tinh     string `json:"tinh"`
		LienHe   string `json:"lien_he"`
		ToiDaEm  int    `json:"toi_da_em"`
		Bat      bool   `json:"bat"`
		HoTen    string `json:"ho_ten"`
		DangNhap string `json:"dang_nhap"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if cuaTruong := (y.Lenh == "duyet_ca" || y.Lenh == "tinh") && n.quanLyTruong(y.ID); !n.QuanTri() && !cuaTruong {
		return nil, loi(403, "Việc này chỉ quản trị hệ thống làm được.")
	}
	mk, bam, ct := "", "", ""
	if y.Lenh == "them" {
		mk = matma.ChuSo(8)
		bam = m.bamMatKhau(mk)
	}
	err := m.suaChung(func(ch *CauHinh) error {
		if y.Lenh == "them" { // quản trị hệ thống lập sẵn trường và tài khoản quản trị trường
			if !ch.NhieuTruong {
				return loi(400, "Bật “Nhiều trường dùng chung” ở mục Máy chủ trước.")
			}
			t, err := taoTaiKhoan(y.HoTen, "", y.DangNhap)
			if err != nil {
				return err
			}
			tr, err := ch.themTruong(Truong{Ten: y.Ten, Noi: y.Noi, Tinh: y.Tinh, LienHe: y.LienHe, TrangThai: HoatDong, DuyetCa: true})
			if err != nil {
				return err
			}
			t.Vai, t.TrangThai, t.Truong, t.MatKhau, t.PhaiDoi = QuanTriTruong, HoatDong, tr.ID, bam, true
			y.ID, ct = tr.ID, tr.Ten
			return ch.themTaiKhoan(t)
		}
		t := timTruong(ch.Truong, y.ID)
		if t == nil {
			return loi(404, "Không có trường này.")
		}
		ct = t.Ten
		switch y.Lenh {
		case "duyet", "mo":
			t.TrangThai = HoatDong
		case "khoa":
			if n.TaiKhoan.Truong == t.ID {
				return loi(400, "Tài khoản của bạn thuộc trường này, nên không khóa được.")
			}
			if t.TrangThai != HoatDong {
				return loi(400, "Trường này chưa hoạt động.")
			}
			t.TrangThai = DaKhoa
		case "tu_choi":
			if t.TrangThai != ChoDuyet {
				return loi(400, "Trường đã dùng thì chỉ khóa, không xóa, để còn giữ bài thi và nhật ký.")
			}
			ch.TaiKhoan = slices.DeleteFunc(ch.TaiKhoan, func(x TaiKhoan) bool { return x.Truong == y.ID })
			ch.Truong = slices.DeleteFunc(ch.Truong, func(x Truong) bool { return x.ID == y.ID })
		case "sua":
			ten, noi, lh := gonChu(y.Ten), gonChu(y.Noi), gonChu(y.LienHe)
			if c := len([]rune(ten)); c < 3 || c > 80 || len([]rune(noi)) > 120 || len([]rune(lh)) > 80 {
				return loi(400, "Tên trường cần từ 3 đến 80 ký tự; địa chỉ và liên hệ đừng quá dài.")
			}
			if y.ToiDaEm < 0 || y.ToiDaEm > 100_000 {
				return loi(400, "Hạn mức không hợp lệ.")
			}
			if !tinhHopLe(y.Tinh) {
				return errTinh
			}
			t.Ten, t.Noi, t.Tinh, t.LienHe, t.ToiDaEm = ten, noi, y.Tinh, lh, y.ToiDaEm
			ct = fmt.Sprintf("%s, hạn mức %d em", ten, y.ToiDaEm)
		case "tinh":
			if !tinhHopLe(y.Tinh) {
				return errTinh
			}
			t.Tinh = y.Tinh
			ct = strings.TrimSuffix(t.Ten+": "+y.Tinh, ": ")
		case "duyet_ca":
			t.DuyetCa = y.Bat
			ct = map[bool]string{true: "bật", false: "tắt"}[y.Bat]
		default:
			return loi(400, "Không có lệnh này.")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	m.ghiQT(n, y.ID, "truong_"+y.Lenh, ct)
	return map[string]string{"id": y.ID, "mat_khau": mk}, nil
}

// maDangKyDung so mã đăng ký, không lộ thời gian so.
func maDangKyDung(t *Truong, ma string) bool {
	return t.MaDangKy != "" && hmac.Equal([]byte(t.MaDangKy), []byte(chiSo(ma)))
}
