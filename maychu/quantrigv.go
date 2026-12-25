package maychu

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

/*
Quản trị giáo viên: xem danh sách, thêm, sửa hồ sơ, cấp quyền, khóa, đặt lại mật khẩu. Quản trị trường làm việc này với
giáo viên trường mình, quản trị hệ thống làm với mọi người. Mỗi việc ghi một dòng vào nhật ký quản trị.
*/

// lanVaoNho nhớ lần đăng nhập gần nhất của từng tài khoản, đọc ra từ nhật ký quản trị nên không phải lưu riêng.
type lanVaoNho struct {
	mu sync.Mutex
	m  map[string]int64
}

func (v *lanVaoNho) ghi(d dongQT) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if d.Viec == "dang_nhap" && v.m != nil {
		v.m[d.ID] = d.Luc
	}
}

func (m *MayChu) lanVao() map[string]int64 {
	m.vao.mu.Lock()
	defer m.vao.mu.Unlock()
	if m.vao.m == nil {
		m.vao.m = map[string]int64{}
		if f, err := os.Open(m.tepNhatKy()); err == nil {
			defer f.Close()
			if s, _ := f.Stat(); s != nil && s.Size() > 32<<20 {
				f.Seek(-32<<20, io.SeekEnd)
			}
			q := bufio.NewScanner(f)
			q.Buffer(nil, 1<<20)
			for q.Scan() {
				var d dongQT
				if json.Unmarshal(q.Bytes(), &d) == nil && d.Viec == "dang_nhap" {
					m.vao.m[d.ID] = d.Luc
				}
			}
		}
	}
	k := make(map[string]int64, len(m.vao.m))
	for id, luc := range m.vao.m {
		k[id] = luc
	}
	return k
}

// taiKhoanCua tìm một tài khoản mà người n quản trị được.
func (ch *CauHinh) taiKhoanCua(n nguoiDung, id string) (*TaiKhoan, error) {
	i := slices.IndexFunc(ch.TaiKhoan, func(x TaiKhoan) bool { return x.ID == id })
	if i < 0 {
		return nil, loi(404, "Không có tài khoản này.")
	}
	t := &ch.TaiKhoan[i]
	if !n.quanLyTruong(t.Truong) || t.Vai == QuanTri && !n.QuanTri() {
		return nil, loi(403, "Tài khoản này không thuộc quyền của bạn.")
	}
	return t, nil
}

type dongTaiKhoan struct {
	ID        string `json:"id"`
	Ten       string `json:"ten"`
	DonVi     string `json:"don_vi"`
	DangNhap  string `json:"dang_nhap"`
	Vai       string `json:"vai"`
	TrangThai string `json:"trang_thai"`
	TaoLuc    int64  `json:"tao_luc"`
	Truong    string `json:"truong"`
	TenTruong string `json:"ten_truong"`
	Tinh      string `json:"tinh"`
	CapHoc    string `json:"cap_hoc"`
	TuMoCa    bool   `json:"tu_mo_ca"`
	KhongChia bool   `json:"khong_chia"`
	PhaiDoi   bool   `json:"phai_doi"`
	KhoaLyDo  string `json:"khoa_ly_do"`
	KhoaLuc   int64  `json:"khoa_luc"`
	VaoLuc    int64  `json:"vao_luc"` // lần đăng nhập gần nhất
	SoDe      int    `json:"so_de"`
	CaDangMo  int    `json:"ca_dang_mo"`
}

// danhSachTaiKhoan: quản trị trường thấy tài khoản của trường mình; quản trị hệ thống thấy tất cả, lọc được theo trường.
func (m *MayChu) danhSachTaiKhoan(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	if n.Vai == GiaoVien {
		return nil, loi(403, "Việc này chỉ quản trị làm được.")
	}
	ch := m.CauHinh()
	loc := r.URL.Query().Get("truong")
	if !n.QuanTri() {
		loc = n.TaiKhoan.Truong
	}
	so := map[string]int{}
	if t := m.trungTam(); t != nil {
		var err error
		if so, err = t.SoDeCua(); err != nil {
			return nil, err
		}
	}
	dangMo := map[string]int{}
	for ky, t := range ch.Ca {
		m.mu.RLock()
		c := m.ca[ky]
		m.mu.RUnlock()
		if c == nil {
			continue
		}
		if tt, _ := c.TrangThai(); tt == truong.Cho || tt == truong.DangThi {
			dangMo[t.Chu]++
		}
	}
	truongs := map[string]*Truong{}
	for i := range ch.Truong {
		truongs[ch.Truong[i].ID] = &ch.Truong[i]
	}
	vao, ds := m.lanVao(), []dongTaiKhoan{}
	for _, t := range ch.TaiKhoan {
		if loc != "" && t.Truong != loc {
			continue
		}
		d := dongTaiKhoan{ID: t.ID, Ten: t.Ten, DonVi: t.DonVi, DangNhap: t.DangNhap, Vai: t.Vai, TrangThai: t.TrangThai, TaoLuc: t.TaoLuc, Truong: t.Truong, CapHoc: t.CapHoc,
			TuMoCa: t.TuMoCa, KhongChia: t.KhongChia, PhaiDoi: t.PhaiDoi, KhoaLyDo: t.KhoaLyDo, KhoaLuc: t.KhoaLuc, VaoLuc: vao[t.ID], SoDe: so[t.ID], CaDangMo: dangMo[t.ID]}
		if tr := truongs[t.Truong]; tr != nil {
			d.TenTruong, d.Tinh = tr.Ten, tr.Tinh
		}
		ds = append(ds, d)
	}
	k := map[string]any{"ds": ds}
	if loc == "" {
		loc = n.TaiKhoan.Truong
	}
	if t := timTruong(ch.Truong, loc); t != nil {
		k["truong"] = t // có mã đăng ký và cách duyệt ca của trường đang xem
	}
	return k, nil
}

// suaHoSo: giáo viên tự sửa họ tên, tổ và cấp học của mình.
func (m *MayChu) suaHoSo(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y lenhTK
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if n.ID == idTrungTam {
		return nil, loi(400, "Tài khoản quản trị tổng sửa ở trang quản trị trung tâm.")
	}
	err := m.suaChung(func(ch *CauHinh) error {
		for i := range ch.TaiKhoan {
			if ch.TaiKhoan[i].ID == n.ID {
				return ch.TaiKhoan[i].suaHoSo(y)
			}
		}
		return errDangNhap
	})
	if err == nil {
		m.ghiQT(n, n.TaiKhoan.Truong, "sua_ho_so", y.HoTen)
	}
	return nil, err
}

func (t *TaiKhoan) suaHoSo(y lenhTK) error {
	x, err := taoTaiKhoan(y.HoTen, y.DonVi, t.DangNhap)
	if err != nil {
		return err
	}
	cap, err := kiemCapHoc(y.CapHoc)
	if err != nil {
		return err
	}
	t.Ten, t.DonVi, t.CapHoc = x.Ten, x.DonVi, cap
	return nil
}

type lenhTK struct {
	ID       string   `json:"id"`
	IDs      []string `json:"ids"` // làm cùng một việc cho nhiều người
	Lenh     string   `json:"lenh"`
	VaiMoi   string   `json:"vai_moi"`
	Bat      bool     `json:"bat"`
	Truong   string   `json:"truong"`
	HoTen    string   `json:"ho_ten"`
	DonVi    string   `json:"don_vi"`
	DangNhap string   `json:"dang_nhap"`
	CapHoc   string   `json:"cap_hoc"`
	LyDo     string   `json:"ly_do"`
}

var tenVai = map[string]string{QuanTri: "quản trị hệ thống", QuanTriTruong: "quản trị trường", GiaoVien: "giáo viên"}

const nhieuTKNhat = 200 // số tài khoản nhiều nhất trong một lần làm hàng loạt

func (m *MayChu) lenhTaiKhoan(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y lenhTK
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if n.Vai == GiaoVien {
		return nil, loi(403, "Việc này chỉ quản trị làm được.")
	}
	if y.LyDo = gonChu(y.LyDo); len([]rune(y.LyDo)) > 200 {
		return nil, loi(400, "Lý do dài quá 200 ký tự.")
	}
	switch y.Lenh {
	case "ma_dang_ky", "bo_ma_dang_ky":
		return m.doiMaDangKy(n, y)
	case "them":
		return m.themGiaoVien(n, y)
	case "duyet", "mo", "khoa", "vai", "tu_mo_ca", "chia_de", "cap_hoc", "dat_lai", "dang_xuat", "sua", "tu_choi", "xoa":
	default:
		return nil, loi(400, "Không có lệnh này.")
	}
	if len(y.IDs) == 0 {
		return m.motLenhTK(n, y)
	}
	if len(y.IDs) > nhieuTKNhat {
		return nil, loi(400, fmt.Sprintf("Mỗi lần làm nhiều nhất %d người.", nhieuTKNhat))
	}
	type matKhau struct {
		Ten      string `json:"ten"`
		DangNhap string `json:"dang_nhap"`
		MatKhau  string `json:"mat_khau"`
	}
	k := struct {
		Xong     int       `json:"xong"`
		Chua     []string  `json:"chua"`
		MatKhaus []matKhau `json:"mat_khaus,omitempty"`
	}{Chua: []string{}}
	ch := m.CauHinh()
	for _, id := range y.IDs {
		z := y
		z.ID = id
		r, err := m.motLenhTK(n, z)
		var t TaiKhoan
		if i := slices.IndexFunc(ch.TaiKhoan, func(x TaiKhoan) bool { return x.ID == id }); i >= 0 {
			t = ch.TaiKhoan[i]
		}
		if err != nil {
			ten := t.Ten
			if !n.quanLyTruong(t.Truong) {
				ten = "Người ngoài trường"
			}
			k.Chua = append(k.Chua, ten+": "+cauDay(err))
			continue
		}
		k.Xong++
		if r["mat_khau"] != "" {
			k.MatKhaus = append(k.MatKhaus, matKhau{t.Ten, t.DangNhap, r["mat_khau"]})
		}
	}
	return k, nil
}

func (m *MayChu) doiMaDangKy(n nguoiDung, y lenhTK) (any, error) {
	if y.Truong == "" {
		y.Truong = n.TaiKhoan.Truong
	}
	if !n.quanLyTruong(y.Truong) {
		return nil, loi(403, "Đây không phải trường của bạn.")
	}
	ma := ""
	err := m.suaChung(func(ch *CauHinh) error {
		t := timTruong(ch.Truong, y.Truong)
		if t == nil {
			return loi(404, "Không có trường này.")
		}
		if y.Lenh == "ma_dang_ky" {
			ma = matma.ChuSo(8)
		}
		t.MaDangKy = ma
		return nil
	})
	if err != nil {
		return nil, err
	}
	m.ghiQT(n, y.Truong, y.Lenh, "")
	return map[string]string{"ma": ma}, nil
}

// themGiaoVien: quản trị lập sẵn tài khoản kèm mật khẩu tạm, giáo viên không phải tự đăng ký.
func (m *MayChu) themGiaoVien(n nguoiDung, y lenhTK) (any, error) {
	t, err := taoTaiKhoan(y.HoTen, y.DonVi, y.DangNhap)
	if err != nil {
		return nil, err
	}
	if t.CapHoc, err = kiemCapHoc(y.CapHoc); err != nil {
		return nil, err
	}
	switch {
	case y.VaiMoi == "":
	case y.VaiMoi == QuanTri && m.CauHinh().MotQuanTri:
		return nil, errMotQuanTri
	case y.VaiMoi == GiaoVien, y.VaiMoi == QuanTriTruong, y.VaiMoi == QuanTri && n.QuanTri():
		t.Vai = y.VaiMoi
	default:
		return nil, loi(403, "Bạn không cấp được quyền này.")
	}
	t.Truong = y.Truong
	if !n.QuanTri() {
		t.Truong = n.TaiKhoan.Truong
	}
	mk := matma.ChuSo(8)
	t.TrangThai, t.MatKhau, t.PhaiDoi = HoatDong, m.bamMatKhau(mk), true
	if err := m.suaChung(func(ch *CauHinh) error {
		if t.Truong == "" && !ch.NhieuTruong && len(ch.Truong) > 0 {
			t.Truong = ch.Truong[0].ID
		}
		if tr := timTruong(ch.Truong, t.Truong); tr == nil && (t.Vai != QuanTri || t.Truong != "") {
			return loi(400, "Chọn trường của giáo viên này.")
		}
		return ch.themTaiKhoan(t)
	}); err != nil {
		return nil, err
	}
	m.ghiQT(n, t.Truong, "tk_them", t.Ten+" ("+t.DangNhap+"), "+tenVai[t.Vai])
	return map[string]string{"id": t.ID, "dang_nhap": t.DangNhap, "mat_khau": mk}, nil
}

func (m *MayChu) motLenhTK(n nguoiDung, y lenhTK) (map[string]string, error) {
	mk, bam := "", ""
	if y.Lenh == "dat_lai" {
		mk = matma.ChuSo(8)
		bam = m.bamMatKhau(mk)
	}
	if y.Lenh == "xoa" {
		if t := m.trungTam(); t != nil {
			ds, err := t.CacKy([]string{y.ID})
			if err != nil {
				return nil, err
			}
			if len(ds) > 0 {
				return nil, loi(400, fmt.Sprintf("Người này còn %d đề và kỳ thi. Khóa tài khoản thì vẫn giữ được đề, bài làm và điểm.", len(ds)))
			}
		}
	}
	truong, ct := "", ""
	err := m.suaChung(func(ch *CauHinh) error {
		t, err := ch.taiKhoanCua(n, y.ID)
		if err != nil {
			return err
		}
		if t.ID == n.ID { // nhờ vậy lúc nào cũng còn ít nhất một quản trị
			return loi(400, "Không tự đổi quyền hay khóa tài khoản của chính mình được.")
		}
		truong, ct = t.Truong, t.Ten+" ("+t.DangNhap+")"
		switch y.Lenh {
		case "duyet", "mo":
			t.TrangThai, t.KhoaLyDo, t.KhoaLuc = HoatDong, "", 0
		case "khoa":
			if t.TrangThai == ChoDuyet {
				return loi(400, "Tài khoản này đang chờ duyệt. Từ chối nếu không nhận.")
			}
			t.TrangThai, t.Doi, t.KhoaLyDo, t.KhoaLuc = DaKhoa, t.Doi+1, y.LyDo, time.Now().UnixMilli()
			if y.LyDo != "" {
				ct += ": " + y.LyDo
			}
		case "dang_xuat":
			t.Doi++
		case "vai":
			if t.TrangThai != HoatDong {
				return loi(400, "Duyệt tài khoản trước đã.")
			}
			switch {
			case y.VaiMoi == QuanTri && ch.MotQuanTri:
				return errMotQuanTri
			case y.VaiMoi == QuanTri && n.QuanTri():
			case y.VaiMoi == GiaoVien || y.VaiMoi == QuanTriTruong:
				if t.Truong == "" {
					return loi(400, "Tài khoản này không thuộc trường nào.")
				}
			default:
				return loi(403, "Bạn không cấp được quyền này.")
			}
			t.Vai = y.VaiMoi
			ct += " thành " + tenVai[y.VaiMoi]
		case "tu_mo_ca":
			t.TuMoCa = y.Bat
			ct += map[bool]string{true: ": được tự mở kỳ thi", false: ": phải xin duyệt từng kỳ thi"}[y.Bat]
		case "chia_de":
			t.KhongChia = !y.Bat
			ct += map[bool]string{true: ": được chia sẻ đề", false: ": không được chia sẻ đề"}[y.Bat]
		case "cap_hoc":
			if t.CapHoc, err = kiemCapHoc(y.CapHoc); err != nil {
				return err
			}
		case "sua":
			cu := *t
			dn := strings.ToLower(strings.TrimSpace(y.DangNhap))
			if err := t.suaHoSo(y); err != nil {
				return err
			}
			if dn != "" && dn != t.DangNhap {
				if !tenDangNhap.MatchString(dn) {
					return loi(400, "Tên đăng nhập là email, số điện thoại, hoặc chữ không dấu và số, từ 3 ký tự, không có dấu cách.")
				}
				if slices.ContainsFunc(ch.TaiKhoan, func(x TaiKhoan) bool { return x.DangNhap == dn }) {
					return loi(400, "Tên đăng nhập này đã có người dùng.")
				}
				t.DangNhap = dn
			}
			// Chuyển trường là việc của quản trị hệ thống. Sang trường mới thì quyền quản trị trường cũ không đi theo.
			if n.QuanTri() && y.Truong != "" && y.Truong != t.Truong {
				if timTruong(ch.Truong, y.Truong) == nil {
					return loi(400, "Không có trường này.")
				}
				t.Truong = y.Truong
				if t.Vai == QuanTriTruong {
					t.Vai = GiaoVien
				}
			}
			ct = t.Ten + " (" + t.DangNhap + ")"
			if cu.DangNhap != t.DangNhap {
				ct += ", tên đăng nhập cũ (" + cu.DangNhap + ")"
			}
			if tr := timTruong(ch.Truong, t.Truong); cu.Truong != t.Truong && tr != nil {
				ct += ", chuyển sang " + tr.Ten
			}
		case "dat_lai":
			t.MatKhau, t.Doi, t.PhaiDoi = bam, t.Doi+1, true
		case "tu_choi":
			if t.TrangThai != ChoDuyet {
				return loi(400, "Tài khoản đã duyệt thì khóa hoặc xóa, không từ chối được nữa.")
			}
			ch.boTaiKhoan(y.ID)
		case "xoa":
			for ky, x := range ch.Ca {
				if x.Chu == y.ID {
					return loi(400, "Người này còn kỳ thi trên máy chủ. Khóa tài khoản thì vẫn giữ được bài làm và điểm.")
				}
				if x.PhuTrach == y.ID {
					if c := m.ca[ky]; c != nil {
						ky = c.ThongTin().Ten
					}
					return loi(400, "Người này đang được giao phụ trách kỳ thi “"+ky+"”. Giao cho người khác trước.")
				}
			}
			ch.boTaiKhoan(y.ID)
		}
		if ch.quanTriDau() == "" && !ch.MotQuanTri { // người ra lệnh từ trang trung tâm không có tài khoản ở máy này
			return loi(400, "Đây là quản trị hệ thống cuối cùng của máy chủ này nên phải giữ lại.")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if t := m.trungTam(); y.Lenh == "xoa" && t != nil {
		if err := t.BoNguoi(y.ID); err != nil {
			return nil, err
		}
	}
	m.ghiQT(n, truong, "tk_"+y.Lenh, ct)
	return map[string]string{"mat_khau": mk}, nil
}

func (ch *CauHinh) boTaiKhoan(id string) {
	ch.TaiKhoan = slices.DeleteFunc(ch.TaiKhoan, func(x TaiKhoan) bool { return x.ID == id })
}
