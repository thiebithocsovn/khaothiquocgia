package maychu

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
)

const (
	QuanTri  = "quan_tri"
	GiaoVien = "giao_vien"

	ChoDuyet = "cho_duyet"
	HoatDong = "hoat_dong"
	DaKhoa   = "khoa"
)

// TaiKhoan của một giáo viên. Quản trị cũng là giáo viên, thêm quyền duyệt tài khoản và chỉnh máy chủ.
type TaiKhoan struct {
	ID        string `json:"id"`
	Ten       string `json:"ten"`
	DonVi     string `json:"don_vi,omitempty"`
	DangNhap  string `json:"dang_nhap"`
	MatKhau   string `json:"mat_khau"`
	Vai       string `json:"vai"`
	TrangThai string `json:"trang_thai"`
	TaoLuc    int64  `json:"tao_luc"`
	Doi       int64  `json:"doi,omitempty"` // tăng khi đổi mật khẩu hoặc khóa: mọi phiên đăng nhập cũ hết hiệu lực
}

func readFull(r io.Reader, b []byte) (int, error) { return io.ReadFull(r, b) }

func urlMa(s string) string { return url.QueryEscape(s) }

// nguoiDung là giáo viên đang đăng nhập. Ky và Phong có giá trị khi người này đang coi thi hộ một phòng của ca khác.
type nguoiDung struct {
	TaiKhoan
	Ky, Phong string
}

func (n nguoiDung) QuanTri() bool { return n.Vai == QuanTri }

type theVao struct {
	ID    string `json:"i"`
	Doi   int64  `json:"d,omitempty"`
	Ky    string `json:"k,omitempty"`
	Phong string `json:"p,omitempty"`
	Het   int64  `json:"h"`
}

func (m *MayChu) mac(loai, s string) []byte {
	h := hmac.New(sha256.New, m.CauHinh().BiMat)
	h.Write([]byte(loai + "\x00" + s))
	return h.Sum(nil)
}

func (m *MayChu) datCookie(w http.ResponseWriter, r *http.Request, n nguoiDung) {
	j, _ := json.Marshal(theVao{n.ID, n.Doi, n.Ky, n.Phong, time.Now().Add(16 * time.Hour).Unix()})
	s := base64.RawURLEncoding.EncodeToString(j)
	http.SetCookie(w, &http.Cookie{Name: "khaothi", Value: s + "." + base64.RawURLEncoding.EncodeToString(m.mac("cookie", s)), Path: "/", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: 16 * 3600})
}

func xoaCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "khaothi", Path: "/", HttpOnly: true, MaxAge: -1})
}

func (m *MayChu) nguoi(r *http.Request) (n nguoiDung, ok bool) {
	c, err := r.Cookie("khaothi")
	if err != nil {
		return
	}
	s, k, co := strings.Cut(c.Value, ".")
	kb, err := base64.RawURLEncoding.DecodeString(k)
	if !co || err != nil || !hmac.Equal(kb, m.mac("cookie", s)) {
		return
	}
	var t theVao
	j, _ := base64.RawURLEncoding.DecodeString(s)
	if json.Unmarshal(j, &t) != nil || t.Het <= time.Now().Unix() {
		return
	}
	for _, x := range m.CauHinh().TaiKhoan {
		if x.ID == t.ID {
			return nguoiDung{x, t.Ky, t.Phong}, x.TrangThai == HoatDong && x.Doi == t.Doi
		}
	}
	return
}

// gv chỉ cho giáo viên đã đăng nhập đi tiếp.
func (m *MayChu) gv(f func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error)) ham {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		n, ok := m.nguoi(r)
		if !ok {
			return nil, errDangNhap
		}
		return f(n, w, r)
	}
}

func (m *MayChu) quanTri(f func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error)) ham {
	return m.gv(func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		if !n.QuanTri() {
			return nil, loi(403, "Việc này chỉ quản trị làm được.")
		}
		return f(n, w, r)
	})
}

// maPhong là mã coi thi của một phòng trong một ca. Tính ra từ bí mật của trường,
// nên máy dự phòng có cùng mã mà không cần chép.
func (m *MayChu) maPhong(ky, phong string) string {
	return fmt.Sprintf("%06d", binary.BigEndian.Uint64(m.mac("phong", ky+"\x00"+phong))%1_000_000)
}

// chanDo chặn dò mật khẩu và dò mã.
type chanDo struct {
	mu sync.Mutex
	m  map[string][]time.Time
}

func taoChanDo() *chanDo { return &chanDo{m: map[string][]time.Time{}} }

func (c *chanDo) duoc(k string, toiDa int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	var con []time.Time
	for _, t := range c.m[k] {
		if time.Since(t) < time.Minute {
			con = append(con, t)
		}
	}
	if len(con) == 0 {
		delete(c.m, k)
	} else {
		c.m[k] = con
	}
	return len(con) < toiDa
}

func (c *chanDo) sai(k string) {
	c.mu.Lock()
	c.m[k] = append(c.m[k], time.Now())
	c.mu.Unlock()
}

var errThuNhieu = loi(429, "Gõ sai nhiều lần. Chờ một phút rồi thử lại.")

func kiemMatKhau(s string) error {
	if len([]rune(s)) < 8 {
		return loi(400, "Mật khẩu cần ít nhất 8 ký tự.")
	}
	if len(s) > 200 {
		return loi(400, "Mật khẩu quá dài.")
	}
	return nil
}

func (m *MayChu) dungMatKhau(bam, mk string) bool {
	m.bamCho <- struct{}{}
	defer func() { <-m.bamCho }()
	return matma.DungMatKhau(bam, mk)
}

func (m *MayChu) bamMatKhau(mk string) string {
	m.bamCho <- struct{}{}
	defer func() { <-m.bamCho }()
	return matma.BamMatKhau(mk)
}

// suaTaiKhoan đổi danh sách tài khoản và ghi xuống đĩa; ghi hỏng thì giữ nguyên như cũ.
func (m *MayChu) suaTaiKhoan(f func(ds []TaiKhoan) ([]TaiKhoan, error)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ch.Vai == VaiDuPhong || m.ch.BiThayThe {
		return loi(409, "Tài khoản được quản lý trên máy chính. Làm việc này ở máy đó.")
	}
	cu := m.ch.TaiKhoan
	ds, err := f(slices.Clone(cu))
	if err != nil {
		return err
	}
	m.ch.TaiKhoan = ds
	if err := m.luuCH(); err != nil {
		m.ch.TaiKhoan = cu
		return err
	}
	return nil
}

var tenDangNhap = regexp.MustCompile(`^[a-z0-9][a-z0-9._@+-]{2,59}$`)

func taoTaiKhoan(ten, donVi, dangNhap string) (TaiKhoan, error) {
	t := TaiKhoan{ID: matma.ChuoiNgauNhien(9), Ten: strings.Join(strings.Fields(ten), " "), DonVi: strings.Join(strings.Fields(donVi), " "), DangNhap: strings.ToLower(strings.TrimSpace(dangNhap)), Vai: GiaoVien, TrangThai: ChoDuyet, TaoLuc: time.Now().UnixMilli()}
	if n := len([]rune(t.Ten)); n < 2 || n > 60 {
		return t, loi(400, "Họ và tên cần từ 2 đến 60 ký tự.")
	}
	if len([]rune(t.DonVi)) > 80 {
		return t, loi(400, "Tên tổ hoặc trường quá dài.")
	}
	if !tenDangNhap.MatchString(t.DangNhap) {
		return t, loi(400, "Tên đăng nhập là email, số điện thoại, hoặc chữ không dấu và số, từ 3 ký tự, không có dấu cách.")
	}
	return t, nil
}

func (m *MayChu) duongTaiKhoan(x *http.ServeMux) {
	x.Handle("POST /api/gv/dang-ky", ham(m.dangKy))
	x.Handle("POST /api/gv/dang-nhap", ham(m.dangNhap))
	x.Handle("POST /api/dang-xuat", ham(func(w http.ResponseWriter, r *http.Request) (any, error) { xoaCookie(w); return nil, nil }))
	x.Handle("POST /api/gv/doi-mat-khau", m.gv(m.doiMatKhau))
	x.Handle("GET /api/gv/tai-khoan", m.quanTri(func(_ nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		ch := m.CauHinh()
		ds := []map[string]any{}
		for _, t := range ch.TaiKhoan {
			ds = append(ds, map[string]any{"id": t.ID, "ten": t.Ten, "don_vi": t.DonVi, "dang_nhap": t.DangNhap, "vai": t.Vai, "trang_thai": t.TrangThai, "tao_luc": t.TaoLuc})
		}
		return map[string]any{"ds": ds, "ma_dang_ky": ch.MaDangKy}, nil
	}))
	x.Handle("POST /api/gv/tai-khoan", m.quanTri(m.lenhTaiKhoan))
}

func (m *MayChu) dangKy(w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		HoTen    string `json:"ho_ten"`
		DonVi    string `json:"don_vi"`
		DangNhap string `json:"dang_nhap"`
		MatKhau  string `json:"mat_khau"`
		Ma       string `json:"ma"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if m.CauHinh().Vai == "" {
		return nil, loi(400, "Máy chủ chưa được thiết lập.")
	}
	k := "dk" + ipKhach(r)
	if !m.chanDo.duoc(k, 20) {
		return nil, loi(429, "Có quá nhiều lượt đăng ký từ máy này. Chờ một phút rồi thử lại.")
	}
	m.chanDo.sai(k)
	t, err := taoTaiKhoan(y.HoTen, y.DonVi, y.DangNhap)
	if err != nil {
		return nil, err
	}
	if err := kiemMatKhau(y.MatKhau); err != nil {
		return nil, err
	}
	if s := chiSo(y.Ma); strings.TrimSpace(y.Ma) != "" {
		if ma := m.CauHinh().MaDangKy; ma == "" || !hmac.Equal([]byte(ma), []byte(s)) {
			return nil, loi(400, "Mã đăng ký chưa đúng. Hỏi lại quản trị, hoặc để trống ô này và chờ duyệt.")
		}
		t.TrangThai = HoatDong
	}
	t.MatKhau = m.bamMatKhau(y.MatKhau)
	if err := m.suaTaiKhoan(func(ds []TaiKhoan) ([]TaiKhoan, error) {
		cho := 0
		for _, x := range ds {
			if x.DangNhap == t.DangNhap {
				return nil, loi(400, "Tên đăng nhập này đã có người dùng.")
			}
			if x.TrangThai == ChoDuyet {
				cho++
			}
		}
		if cho >= 300 || len(ds) >= 3000 {
			return nil, loi(400, "Đang có quá nhiều tài khoản chờ duyệt. Báo quản trị duyệt bớt rồi đăng ký lại.")
		}
		return append(ds, t), nil
	}); err != nil {
		return nil, err
	}
	if t.TrangThai == HoatDong {
		m.datCookie(w, r, nguoiDung{TaiKhoan: t})
	}
	return map[string]string{"trang_thai": t.TrangThai}, nil
}

func (m *MayChu) dangNhap(w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		DangNhap string `json:"dang_nhap"`
		MatKhau  string `json:"mat_khau"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	ten := strings.ToLower(strings.TrimSpace(y.DangNhap))
	k1, k2 := "ip"+ipKhach(r), "tk"+ten
	if !m.chanDo.duoc(k1, 40) || !m.chanDo.duoc(k2, 8) {
		return nil, errThuNhieu
	}
	var t TaiKhoan
	for _, x := range m.CauHinh().TaiKhoan {
		if x.DangNhap == ten {
			t = x
		}
	}
	bam := t.MatKhau
	if bam == "" {
		bam = bamGia // tên không có cũng tốn từng ấy thời gian, để không dò được ai đã đăng ký
	}
	if !m.dungMatKhau(bam, y.MatKhau) || t.ID == "" {
		m.chanDo.sai(k1)
		m.chanDo.sai(k2)
		return nil, loi(400, "Tên đăng nhập hoặc mật khẩu chưa đúng.")
	}
	switch t.TrangThai {
	case ChoDuyet:
		return nil, loi(403, "Tài khoản đang chờ quản trị duyệt. Bạn báo quản trị của trường để được duyệt.")
	case DaKhoa:
		return nil, loi(403, "Tài khoản này đã bị khóa. Liên hệ quản trị của trường.")
	}
	m.datCookie(w, r, nguoiDung{TaiKhoan: t})
	return nil, nil
}

var bamGia = matma.BamMatKhau(matma.ChuoiNgauNhien(12))

func (m *MayChu) doiMatKhau(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct{ Cu, Moi string }
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if err := kiemMatKhau(y.Moi); err != nil {
		return nil, err
	}
	k := "tk" + n.DangNhap
	if !m.chanDo.duoc(k, 8) {
		return nil, errThuNhieu
	}
	if !m.dungMatKhau(n.MatKhau, y.Cu) {
		m.chanDo.sai(k)
		return nil, loi(400, "Mật khẩu hiện tại chưa đúng.")
	}
	b := m.bamMatKhau(y.Moi)
	if err := m.suaTaiKhoan(func(ds []TaiKhoan) ([]TaiKhoan, error) {
		i := slices.IndexFunc(ds, func(x TaiKhoan) bool { return x.ID == n.ID })
		if i < 0 {
			return nil, errDangNhap
		}
		ds[i].MatKhau, ds[i].Doi = b, ds[i].Doi+1
		n.Doi = ds[i].Doi
		return ds, nil
	}); err != nil {
		return nil, err
	}
	m.datCookie(w, r, n)
	return nil, nil
}

func chiSo(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	return b.String()
}

func (m *MayChu) lenhTaiKhoan(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		ID   string `json:"id"`
		Lenh string `json:"lenh"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	switch y.Lenh {
	case "ma_dang_ky", "bo_ma_dang_ky":
		m.mu.Lock()
		defer m.mu.Unlock()
		m.ch.MaDangKy = ""
		if y.Lenh == "ma_dang_ky" {
			m.ch.MaDangKy = matma.ChuSo(8)
		}
		return map[string]string{"ma": m.ch.MaDangKy}, m.luuCH()
	}
	mk, bam := "", ""
	if y.Lenh == "dat_lai" {
		mk = matma.ChuSo(8)
		bam = m.bamMatKhau(mk)
	}
	err := m.suaTaiKhoan(func(ds []TaiKhoan) ([]TaiKhoan, error) {
		i := slices.IndexFunc(ds, func(x TaiKhoan) bool { return x.ID == y.ID })
		if i < 0 {
			return nil, loi(404, "Không có tài khoản này.")
		}
		t := &ds[i]
		if t.ID == n.ID { // nhờ vậy lúc nào cũng còn ít nhất một quản trị
			return nil, loi(400, "Không tự đổi quyền hay khóa tài khoản của chính mình được.")
		}
		switch y.Lenh {
		case "duyet", "mo":
			t.TrangThai = HoatDong
		case "khoa":
			t.TrangThai, t.Doi = DaKhoa, t.Doi+1
		case "len_quan_tri":
			if t.TrangThai != HoatDong {
				return nil, loi(400, "Duyệt tài khoản trước đã.")
			}
			t.Vai = QuanTri
		case "thoi_quan_tri":
			t.Vai = GiaoVien
		case "dat_lai":
			t.MatKhau, t.Doi = bam, t.Doi+1
		case "tu_choi":
			if t.TrangThai != ChoDuyet {
				return nil, loi(400, "Tài khoản đã dùng thì chỉ khóa, không xóa, để còn biết ai đã làm gì.")
			}
			return slices.Delete(ds, i, i+1), nil
		default:
			return nil, errors.New("không có lệnh này")
		}
		return ds, nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]string{"mat_khau": mk}, nil
}
