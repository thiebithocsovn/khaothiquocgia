package maychu

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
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
	QuanTri       = "quan_tri"  // quản trị hệ thống
	QuanTriTruong = "qt_truong" // quản trị một trường
	GiaoVien      = "giao_vien"

	ChoDuyet = "cho_duyet"
	HoatDong = "hoat_dong"
	DaKhoa   = "khoa"
)

// TaiKhoan của một giáo viên. Quản trị cũng là giáo viên, thêm quyền trong trường mình hoặc trên cả hệ thống.
type TaiKhoan struct {
	ID        string `json:"id"`
	Ten       string `json:"ten"`
	Truong    string `json:"truong,omitempty"` // trống: quản trị hệ thống không thuộc trường nào
	DonVi     string `json:"don_vi,omitempty"`
	DangNhap  string `json:"dang_nhap"`
	MatKhau   string `json:"mat_khau"`
	Vai       string `json:"vai"`
	TrangThai string `json:"trang_thai"`
	TaoLuc    int64  `json:"tao_luc"`
	TuMoCa    bool   `json:"tu_mo_ca,omitempty"` // được mở ca thi mà không phải chờ quản trị trường duyệt từng ca
	Doi       int64  `json:"doi,omitempty"`      // tăng khi đổi mật khẩu hoặc khóa: mọi phiên đăng nhập cũ hết hiệu lực

	CapHoc    string `json:"cap_hoc,omitempty"`    // tieu_hoc, thcs, thpt; trống là chưa khai
	KhongChia bool   `json:"khong_chia,omitempty"` // không được chia sẻ đề cho giáo viên khác
	PhaiDoi   bool   `json:"phai_doi,omitempty"`   // đang dùng mật khẩu tạm do quản trị đặt: phải đổi rồi mới làm việc khác
	KhoaLyDo  string `json:"khoa_ly_do,omitempty"`
	KhoaLuc   int64  `json:"khoa_luc,omitempty"`
}

func readFull(r io.Reader, b []byte) (int, error) { return io.ReadFull(r, b) }

func urlMa(s string) string { return url.QueryEscape(s) }

// nguoiDung là giáo viên đang đăng nhập. Ky và Phong có giá trị khi người này đang coi thi hộ một phòng của ca khác.
type nguoiDung struct {
	TaiKhoan
	Ky, Phong string
	TH        Truong // trường của người này
	Tong      string // quản trị tổng vào từ trang trung tâm: mã người đó ở đấy
}

func (n nguoiDung) QuanTri() bool { return n.Vai == QuanTri }

type theVao struct {
	ID    string `json:"i"`
	Doi   int64  `json:"d,omitempty"`
	Ky    string `json:"k,omitempty"`
	Phong string `json:"p,omitempty"`
	Het   int64  `json:"h"`

	// Phiên của quản trị tổng: mã và tên người đó, và kết nối đã xác nhận. Đổi kết nối thì phiên hết hiệu lực.
	Tong string `json:"q,omitempty"`
	Ten  string `json:"t,omitempty"`
	Noi  string `json:"n,omitempty"`
}

func (m *MayChu) mac(loai, s string) []byte {
	h := hmac.New(sha256.New, m.CauHinh().BiMat)
	h.Write([]byte(loai + "\x00" + s))
	return h.Sum(nil)
}

func (m *MayChu) datCookie(w http.ResponseWriter, r *http.Request, n nguoiDung) {
	t := theVao{ID: n.ID, Doi: n.Doi, Ky: n.Ky, Phong: n.Phong, Het: time.Now().Add(16 * time.Hour).Unix()}
	if ch := m.CauHinh(); n.Tong != "" && ch.TrucTuyen != nil {
		t.Tong, t.Ten, t.Noi = n.Tong, n.Ten, ch.TrucTuyen.ID
	}
	j, _ := json.Marshal(t)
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
	ch := m.CauHinh()
	if t.ID == idTrungTam {
		n = ch.nguoiTong(t.Tong, t.Ten)
		n.Ky, n.Phong = t.Ky, t.Phong
		return n, ch.noiXong() && t.Noi == ch.TrucTuyen.ID && m.trucTuyen.conQuyenTong(t.Tong)
	}
	for i := range ch.TaiKhoan {
		if x := &ch.TaiKhoan[i]; x.ID == t.ID {
			n = nguoiDung{TaiKhoan: *x, Ky: t.Ky, Phong: t.Phong}
			if tr := timTruong(ch.Truong, x.Truong); tr != nil {
				n.TH = *tr
			}
			// Khóa một trường thì mọi tài khoản của trường đó ra khỏi hệ thống ngay.
			return n, x.TrangThai == HoatDong && x.Doi == t.Doi && (n.QuanTri() || n.TH.TrangThai == HoatDong)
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
		if n.PhaiDoi && r.URL.Path != "/api/gv/doi-mat-khau" {
			return nil, loiHTTP{ma: 403, loi: "Bạn đang dùng mật khẩu tạm. Về trang giáo viên đặt mật khẩu mới trước đã.", them: map[string]any{"ly_do": "doi_mat_khau"}}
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
	return c.conLuot(k, toiDa)
}

// Tra họ tên phải giới hạn cả lượt đúng. Kiểm tra và ghi trong cùng khóa.
func (c *chanDo) nhanLuot(k string, toiDa int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.conLuot(k, toiDa) {
		return false
	}
	c.m[k] = append(c.m[k], time.Now())
	return true
}

func (c *chanDo) conLuot(k string, toiDa int) bool {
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

// themTaiKhoan kiểm trùng tên và số lượng rồi thêm. Gọi trong suaChung hoặc khi giữ m.mu.
func (ch *CauHinh) themTaiKhoan(t TaiKhoan) error {
	cho := 0
	for i := range ch.TaiKhoan {
		x := &ch.TaiKhoan[i]
		if x.DangNhap == t.DangNhap {
			return loi(400, "Tên đăng nhập này đã có người dùng.")
		}
		if x.TrangThai == ChoDuyet && x.Truong == t.Truong {
			cho++
		}
	}
	if t.TrangThai == ChoDuyet && cho >= 300 || len(ch.TaiKhoan) >= 20_000 {
		return loi(400, "Đang có quá nhiều tài khoản chờ duyệt. Báo quản trị duyệt bớt rồi đăng ký lại.")
	}
	ch.TaiKhoan = append(ch.TaiKhoan, t)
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
	x.Handle("POST /api/gv/qua-trung-tam", ham(m.quaTrungTam))
	x.HandleFunc("GET /api/gv/tu-trung-tam", m.tuTrungTam)
	x.Handle("POST /api/dang-xuat", ham(func(w http.ResponseWriter, r *http.Request) (any, error) { xoaCookie(w); return nil, nil }))
	x.Handle("POST /api/gv/doi-mat-khau", m.gv(m.doiMatKhau))
	x.Handle("POST /api/gv/ho-so", m.gv(m.suaHoSo))
	x.Handle("GET /api/gv/tai-khoan", m.gv(m.danhSachTaiKhoan))
	x.Handle("POST /api/gv/tai-khoan", m.gv(m.lenhTaiKhoan))
}

func (m *MayChu) dangKy(w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		HoTen    string `json:"ho_ten"`
		DonVi    string `json:"don_vi"`
		Truong   string `json:"truong"`
		DangNhap string `json:"dang_nhap"`
		MatKhau  string `json:"mat_khau"`
		Ma       string `json:"ma"`
		CapHoc   string `json:"cap_hoc"`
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
	if t.CapHoc, err = kiemCapHoc(y.CapHoc); err != nil {
		return nil, err
	}
	if err := kiemMatKhau(y.MatKhau); err != nil {
		return nil, err
	}
	ch := m.CauHinh()
	if !ch.NhieuTruong && len(ch.Truong) > 0 { // máy chủ của một trường thì không phải chọn
		y.Truong = ch.Truong[0].ID
	}
	tr := timTruong(ch.Truong, y.Truong)
	if tr == nil || tr.TrangThai != HoatDong {
		return nil, loi(400, "Chọn trường của bạn trong danh sách. Trường chưa có thì đăng ký trường trước.")
	}
	t.Truong = tr.ID
	if strings.TrimSpace(y.Ma) != "" {
		if !maDangKyDung(tr, y.Ma) {
			return nil, loi(400, "Mã đăng ký chưa đúng với trường này. Hỏi lại quản trị trường, hoặc để trống ô này và chờ duyệt.")
		}
		t.TrangThai = HoatDong
	}
	t.MatKhau = m.bamMatKhau(y.MatKhau)
	if err := m.suaChung(func(ch *CauHinh) error {
		if x := timTruong(ch.Truong, t.Truong); x == nil || x.TrangThai != HoatDong {
			return loi(400, "Trường này vừa ngừng nhận đăng ký.")
		}
		return ch.themTaiKhoan(t)
	}); err != nil {
		return nil, err
	}
	m.ghiQT(nguoiDung{TaiKhoan: t}, t.Truong, "dang_ky", map[string]string{HoatDong: "có mã đăng ký", ChoDuyet: "chờ duyệt"}[t.TrangThai])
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
	ch := m.CauHinh()
	for i := range ch.TaiKhoan {
		if ch.TaiKhoan[i].DangNhap == ten {
			t = ch.TaiKhoan[i]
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
		if t.KhoaLyDo != "" {
			return nil, loi(403, "Tài khoản này đã bị khóa. Lý do: "+strings.TrimRight(t.KhoaLyDo, ".")+". Liên hệ quản trị của trường.")
		}
		return nil, loi(403, "Tài khoản này đã bị khóa. Liên hệ quản trị của trường.")
	}
	if tr := timTruong(ch.Truong, t.Truong); t.Vai != QuanTri && (tr == nil || tr.TrangThai != HoatDong) {
		if tr != nil && tr.TrangThai == ChoDuyet && ch.TrucTuyen != nil && ch.TrucTuyen.Cho {
			return nil, loi(403, "Yêu cầu kết nối của máy này đang chờ quản trị hệ thống duyệt, mã đối chiếu "+ch.TrucTuyen.DoiChieu+". Duyệt xong là bạn đăng nhập được.")
		}
		if tr != nil && tr.TrangThai == ChoDuyet {
			return nil, loi(403, "Đơn đăng ký trường đã lưu, đang chờ duyệt. Quản trị hệ thống của máy chủ này đăng nhập, vào mục Chờ duyệt rồi bấm Duyệt là bạn vào được.")
		}
		return nil, loi(403, "Trường của bạn đang bị khóa trên hệ thống này. Liên hệ quản trị hệ thống.")
	}
	m.ghiQT(nguoiDung{TaiKhoan: t}, t.Truong, "dang_nhap", ipKhach(r))
	m.datCookie(w, r, nguoiDung{TaiKhoan: t})
	return nil, nil
}

var bamGia = matma.BamMatKhau(matma.ChuoiNgauNhien(12))

func (m *MayChu) doiMatKhau(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct{ Cu, Moi string }
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if n.ID == idTrungTam {
		return nil, loi(400, "Tài khoản quản trị tổng đổi mật khẩu ở trang quản trị trung tâm.")
	}
	if err := kiemMatKhau(y.Moi); err != nil {
		return nil, err
	}
	k := "tk" + n.DangNhap
	if !m.chanDo.duoc(k, 8) {
		return nil, errThuNhieu
	}
	// Vừa đăng nhập bằng mật khẩu tạm thì không bắt gõ lại, chỉ không cho dùng tiếp chính mật khẩu đó.
	if n.PhaiDoi && y.Cu == "" {
		if m.dungMatKhau(n.MatKhau, y.Moi) {
			return nil, loi(400, "Đặt mật khẩu khác mật khẩu tạm.")
		}
	} else if !m.dungMatKhau(n.MatKhau, y.Cu) {
		m.chanDo.sai(k)
		return nil, loi(400, "Mật khẩu hiện tại chưa đúng.")
	}
	b := m.bamMatKhau(y.Moi)
	if err := m.suaChung(func(ch *CauHinh) error {
		i := slices.IndexFunc(ch.TaiKhoan, func(x TaiKhoan) bool { return x.ID == n.ID })
		if i < 0 {
			return errDangNhap
		}
		t := &ch.TaiKhoan[i]
		t.MatKhau, t.Doi, t.PhaiDoi = b, t.Doi+1, false
		n.Doi = t.Doi
		return nil
	}); err != nil {
		return nil, err
	}
	m.ghiQT(n, n.TaiKhoan.Truong, "doi_mat_khau", "")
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
