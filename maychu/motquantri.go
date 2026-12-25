package maychu

import (
	"cmp"
	"encoding/base64"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/goi"
)

/*
Một tài khoản quản trị hệ thống cho mọi máy.

Tài khoản đó nằm ở trang quản trị trung tâm. Máy của trường hay của giáo viên không cần tài khoản quản trị hệ thống riêng:
  - Máy gửi yêu cầu kết nối, kèm một mã đối chiếu hiện trên màn hình. Quản trị tổng so mã rồi duyệt.
  - Muốn vào thẳng máy đó, quản trị tổng bấm đăng nhập ở máy, đồng ý trên trang trung tâm, rồi được đưa trở lại. Mật khẩu của
    người đó không bao giờ gõ hay đi qua máy trường.
  - Người đứng đầu ở máy là quản trị trường. Ngồi ngay tại máy thì người này xem được mục Máy chủ, và luôn tự ngắt kết nối được.
*/

const cookieVao = "khaothi_vao"

// noiXong: đã được quản trị trung tâm duyệt, không phải đang chờ.
func (ch *CauHinh) noiXong() bool { return ch.TrucTuyen != nil && !ch.TrucTuyen.Cho }

// truongDuyNhat là trường của máy chủ một trường.
func (ch *CauHinh) truongDuyNhat() string {
	if !ch.NhieuTruong && len(ch.Truong) == 1 {
		return ch.Truong[0].ID
	}
	return ""
}

// chuMacDinh nhận những ca thi, đề không rõ của ai.
func (ch *CauHinh) chuMacDinh() string {
	if id := ch.quanTriDau(); id != "" {
		return id
	}
	for _, t := range ch.TaiKhoan {
		if t.Vai == QuanTriTruong && t.TrangThai == HoatDong {
			return t.ID
		}
	}
	return idTrungTam
}

// nguoiTong là quản trị tổng đang làm việc trên máy này. id là mã người đó ở trang trung tâm.
func (ch *CauHinh) nguoiTong(id, ten string) nguoiDung {
	n := nguoiDung{TaiKhoan: TaiKhoan{ID: idTrungTam, Ten: gonChu(ten), Vai: QuanTri, TrangThai: HoatDong, Truong: ch.truongDuyNhat()}, Tong: id}
	if tr := timTruong(ch.Truong, n.TaiKhoan.Truong); tr != nil {
		n.TH = *tr
	}
	return n
}

// conQuyenTong: trung tâm khóa hay xóa người này rồi thì phiên ở máy trường cũng hết. Chưa hỏi được thì tin lần trước.
func (v *trucTuyenNho) conQuyenTong(id string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return id != "" && (v.quanTri == nil || slices.Contains(v.quanTri, id))
}

// duocCoiMay: máy chỉ có quản trị trường thì người đó, khi ngồi ngay tại máy, lo được phần máy chủ như địa chỉ mạng, máy dự phòng.
func (ch *CauHinh) duocCoiMay(n nguoiDung, r *http.Request) bool {
	return n.QuanTri() || ch.MotQuanTri && !ch.NhieuTruong && n.Vai == QuanTriTruong && taiCho(r)
}

func (m *MayChu) coiMay(f func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error)) ham {
	return m.gv(func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		if ch := m.CauHinh(); !ch.duocCoiMay(n, r) {
			if ch.MotQuanTri && !ch.NhieuTruong && n.Vai == QuanTriTruong {
				return nil, loi(403, "Việc này làm ngay trên máy đang chạy chương trình.")
			}
			return nil, loi(403, "Việc này chỉ quản trị làm được.")
		}
		return f(n, w, r)
	})
}

// ---- Xin kết nối ----

type donXin struct{ Ten, Nguoi, LienHe, Tinh, Noi string }

// xinNoi gửi yêu cầu kết nối. Chưa ghi gì vào cấu hình.
func (m *MayChu) xinNoi(diaChi string, d donXin) (*TrucTuyen, error) {
	dc, err := gonDiaChiXa(cmp.Or(strings.TrimSpace(diaChi), m.gocTrungTam))
	if err != nil {
		return nil, err
	}
	cong, rieng := goi.TaoKhoaTrungTam()
	t := &TrucTuyen{DiaChi: dc, KhoaRieng: rieng, NoiLuc: time.Now().UnixMilli(), Cho: true, Ten: d.Ten}
	var k struct {
		ID, Khoa string
		DoiChieu string `json:"doi_chieu"`
	}
	if err := m.goiTrungTam(t, "POST", "/api/may/xin-noi/", map[string]string{"ten": d.Ten, "nguoi": d.Nguoi, "lien_he": d.LienHe, "tinh": d.Tinh, "noi": d.Noi, "khoa_cong": base64.StdEncoding.EncodeToString(cong), "phien_ban": PhienBan}, &k); err != nil {
		return nil, loi(400, cauDay(err))
	}
	if k.ID == "" || k.Khoa == "" {
		return nil, loi(400, "Địa chỉ này không phải trang quản trị trung tâm của Khảo Thí Số EDU.")
	}
	t.ID, t.Khoa, t.DoiChieu = k.ID, k.Khoa, k.DoiChieu
	return t, nil
}

// rutXin báo trung tâm bỏ yêu cầu vừa gửi, khi phần sau ở máy này không làm được.
func (m *MayChu) rutXin(t *TrucTuyen) {
	if err := m.goiTrungTam(t, "POST", "/api/may/ngat/", map[string]any{}, &struct{}{}); err != nil {
		log.Print(err)
	}
}

// datTrucTuyen ghi kết nối mới vào cấu hình rồi bắt đầu đếm lại từ đầu.
func (m *MayChu) datTrucTuyen(t *TrucTuyen) error {
	os.Remove(m.tep(tepLenhXa))
	if err := m.suaChung(func(ch *CauHinh) error { ch.TrucTuyen = t; return nil }); err != nil {
		return err
	}
	m.trucTuyen.datLai()
	return nil
}

func (v *trucTuyenNho) datLai() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.nhan, v.quanTri, v.suKien, v.loi, v.lanCuoi, v.choToi, v.sai = nil, nil, "", "", time.Time{}, time.Time{}, 0
}

// donCuaMay lấy thông tin để xin kết nối từ những gì máy đang có.
func (ch *CauHinh) donCuaMay(nguoi string) donXin {
	d := donXin{Ten: cmp.Or(ch.tenMay(), "Máy chủ chưa đặt tên"), Nguoi: nguoi}
	if tr := timTruong(ch.Truong, ch.truongDuyNhat()); tr != nil {
		d.LienHe, d.Tinh, d.Noi = tr.LienHe, tr.Tinh, tr.Noi
	}
	return d
}

// hoiDuyet hỏi yêu cầu đã được duyệt chưa. Duyệt rồi thì trường khai lúc thiết lập cũng được dùng ngay, và bắt đầu gửi số liệu.
func (m *MayChu) hoiDuyet() error {
	t := m.CauHinh().TrucTuyen
	if t == nil || !t.Cho {
		return nil
	}
	var k struct {
		Duyet bool
		Ten   string
	}
	if err := m.goiTrungTam(t, "GET", "/api/may/xin-noi/", nil, &k); err != nil {
		if e, co := err.(loiTrungTam); co && e.lyDo == "da_go" {
			m.boTrucTuyen(t.ID)
			err = loiTrungTam{e.ma, e.lyDo, "Quản trị hệ thống không nhận yêu cầu kết nối của máy này. Gọi hỏi lại, rồi gửi yêu cầu mới."}
		}
		m.datLoiXa(err)
		m.henGoiLai(err)
		return err
	}
	m.datLoiXa(nil)
	m.henGoiLai(nil)
	v := &m.trucTuyen
	v.mu.Lock()
	v.lanCuoi = time.Now()
	v.mu.Unlock()
	if !k.Duyet {
		return nil
	}
	if err := m.suaChung(func(ch *CauHinh) error {
		if ch.TrucTuyen == nil || ch.TrucTuyen.ID != t.ID {
			return nil
		}
		x := *ch.TrucTuyen
		if tr := timTruong(ch.Truong, x.Truong); tr != nil && tr.TrangThai == ChoDuyet {
			tr.TrangThai = HoatDong
		}
		x.Cho, x.DoiChieu, x.Truong, x.Ten = false, "", "", cmp.Or(k.Ten, x.Ten)
		ch.TrucTuyen = &x
		return nil
	}); err != nil {
		return err
	}
	v.datLai()
	m.ghiQT(m.nguoiTuXa(""), "", "tt_noi", k.Ten)
	return m.dongBoXa()
}

// thietLapChung: lần đầu mở máy, thầy cô khai trường và tài khoản của mình rồi gửi yêu cầu. Máy không có quản trị hệ thống riêng.
func (m *MayChu) thietLapChung(w http.ResponseWriter, r *http.Request) (any, error) {
	if !taiCho(r) {
		return nil, loi(403, "Hãy thiết lập ngay trên máy đang chạy chương trình.")
	}
	var y struct {
		TenTruong string `json:"ten_truong"`
		Tinh      string `json:"tinh"`
		Noi       string `json:"noi"`
		LienHe    string `json:"lien_he"`
		HoTen     string `json:"ho_ten"`
		DangNhap  string `json:"dang_nhap"`
		MatKhau   string `json:"mat_khau"`
		DiaChi    string `json:"dia_chi"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	daXong := loi(400, "Máy này đã được thiết lập rồi.")
	if m.CauHinh().Vai != "" {
		return nil, daXong
	}
	if m.nhap.dangChay() {
		return nil, loi(409, "Đang chuyển dữ liệu cũ sang. Xong thì đăng nhập bằng tài khoản cũ, không phải tạo tài khoản mới.")
	}
	if !soDienThoai.MatchString(strings.TrimSpace(y.LienHe)) {
		return nil, loi(400, "Cần số điện thoại hoặc email, để quản trị hệ thống gọi xác minh.")
	}
	t, err := taoTaiKhoan(y.HoTen, "", y.DangNhap)
	if err != nil {
		return nil, err
	}
	if err := kiemMatKhau(y.MatKhau); err != nil {
		return nil, err
	}
	var thu CauHinh // kiểm xong hết rồi mới gửi yêu cầu lên mạng
	tr, err := thu.themTruong(Truong{Ten: y.TenTruong, Noi: y.Noi, Tinh: y.Tinh, LienHe: y.LienHe, TrangThai: ChoDuyet})
	if err != nil {
		return nil, err
	}
	t.Vai, t.TrangThai, t.Truong, t.MatKhau = QuanTriTruong, HoatDong, tr.ID, m.bamMatKhau(y.MatKhau)
	tt, err := m.xinNoi(y.DiaChi, donXin{Ten: tr.Ten, Nguoi: t.Ten, LienHe: tr.LienHe, Tinh: tr.Tinh, Noi: tr.Noi})
	if err != nil {
		return nil, err
	}
	tt.Truong = tr.ID
	if err := func() error {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.ch.Vai != "" {
			return daXong
		}
		m.ch.Vai, m.ch.Ban, m.ch.NhieuTruong, m.ch.MotQuanTri = VaiTatCa, banCauHinh, false, true
		m.ch.TaiKhoan, m.ch.Truong, m.ch.TrucTuyen, m.ch.TrangChu.TenTruong = []TaiKhoan{t}, []Truong{tr}, tt, tr.Ten
		err := m.khoiDongVai()
		if err == nil {
			err = m.luuCH()
		}
		if err != nil {
			m.ch.Vai, m.ch.TaiKhoan, m.ch.Truong, m.ch.TrucTuyen, m.ch.MotQuanTri, m.ch.TrangChu.TenTruong = "", nil, nil, nil, false, ""
		}
		return err
	}(); err != nil {
		m.rutXin(tt)
		return nil, err
	}
	m.trucTuyen.datLai()
	m.baoThayDoi() // hỏi ngay và hỏi dày, người khai đang ngồi chờ
	m.ghiQT(nguoiDung{TaiKhoan: t}, tr.ID, "tt_xin", tr.Ten)
	return map[string]string{"trang": "/giao-vien"}, nil
}

// xinLai: máy không còn ai là quản trị hệ thống vì trung tâm đã gỡ hoặc từ chối. Người ngồi tại máy gửi lại yêu cầu mà chưa cần
// đăng nhập; chỉ gửi tới trang chung, và vẫn phải được duyệt.
func (m *MayChu) xinLai(w http.ResponseWriter, r *http.Request) (any, error) {
	if err := docJSON(r, &struct{}{}); err != nil {
		return nil, err
	}
	ch := m.CauHinh()
	if !taiCho(r) || !ch.MotQuanTri || ch.TrucTuyen != nil {
		return nil, loi(403, "Việc này chỉ làm được ngay trên máy đang chạy chương trình, khi máy chưa nối với quản trị hệ thống.")
	}
	nguoi := ""
	for _, t := range ch.TaiKhoan {
		if t.ID == ch.chuMacDinh() {
			nguoi = t.Ten
		}
	}
	d := ch.donCuaMay(nguoi)
	t, err := m.xinNoi("", d)
	if err != nil {
		return nil, err
	}
	if len(ch.Truong) == 1 && ch.Truong[0].TrangThai == ChoDuyet {
		t.Truong = ch.Truong[0].ID
	}
	if err := m.datTrucTuyen(t); err != nil {
		m.rutXin(t)
		return nil, err
	}
	m.ghiQT(nguoiDung{TaiKhoan: TaiKhoan{Ten: "Người ngồi tại máy"}}, "", "tt_xin", d.Ten)
	return m.tinhTrangNoi(r, false), nil
}

// tinhTrangNoi là phần mà trang đăng nhập cần: máy đã nối chưa, đang chờ duyệt thì mã đối chiếu là gì.
func (m *MayChu) tinhTrangNoi(r *http.Request, daVao bool) map[string]any {
	ch, v := m.CauHinh(), &m.trucTuyen
	k := map[string]any{"noi": ch.noiXong() && ch.trucTuyenDuoc(), "cho": false, "mot": ch.MotQuanTri}
	if ch.TrucTuyen != nil {
		u, _ := url.Parse(ch.TrucTuyen.DiaChi)
		k["trang"] = u.Host
		if ch.TrucTuyen.Cho {
			k["cho"] = true
			if taiCho(r) || daVao {
				k["doi_chieu"] = ch.TrucTuyen.DoiChieu
			}
		}
	} else if ch.MotQuanTri && taiCho(r) {
		v.mu.Lock()
		k["mat"], k["loi"] = true, v.loi
		v.mu.Unlock()
	}
	return k
}

// ---- Quản trị tổng vào máy này ----

// gocTruyCap là địa chỉ người dùng đang mở, và chỉ nhận những địa chỉ thật của máy này. Tên lạ trong yêu cầu mà được tin thì mã
// đăng nhập có thể bị đưa sang nơi khác.
func (m *MayChu) gocTruyCap(r *http.Request) (string, error) {
	h := strings.ToLower(r.Host)
	ten := h
	if x, _, err := net.SplitHostPort(h); err == nil {
		ten = x
	}
	if d := m.diaChiInternet(); d != "" && d == "https://"+ten {
		return d, nil
	}
	dung := ten == "localhost" || ten == "127.0.0.1"
	if ip := net.ParseIP(ten); ip != nil && !dung {
		m.mu.RLock()
		dung = slices.ContainsFunc(m.ip, func(x net.IP) bool { return x.Equal(ip) })
		m.mu.RUnlock()
	}
	if !dung {
		return "", loi(400, "Mở trang này bằng địa chỉ của máy chủ rồi bấm lại.")
	}
	if r.TLS != nil {
		return "https://" + h, nil
	}
	return "http://" + h, nil
}

func (m *MayChu) quaTrungTam(w http.ResponseWriter, r *http.Request) (any, error) {
	if err := docJSON(r, &struct{}{}); err != nil {
		return nil, err
	}
	ch := m.CauHinh()
	if !ch.noiXong() || !ch.trucTuyenDuoc() {
		return nil, loi(400, "Máy này chưa nối với quản trị hệ thống.")
	}
	k := "qtt" + ipKhach(r)
	if !m.chanDo.nhanLuot(k, 10) {
		return nil, loi(429, "Bấm quá nhiều lần. Chờ một phút rồi thử lại.")
	}
	ve, err := m.gocTruyCap(r)
	if err != nil {
		return nil, err
	}
	var x struct{ ID string }
	if err := m.goiTrungTam(ch.TrucTuyen, "POST", "/api/may/xin-vao/", map[string]string{"ve": ve}, &x); err != nil {
		return nil, loi(400, cauDay(err))
	}
	// Lượt đăng nhập gắn với đúng trình duyệt này: người khác gửi link của lượt họ tạo thì quản trị có đồng ý cũng không mở được gì.
	http.SetCookie(w, &http.Cookie{Name: cookieVao, Value: x.ID, Path: "/api/gv/", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	return map[string]string{"den": ch.TrucTuyen.DiaChi + "/quan-tri/#vao=" + url.QueryEscape(x.ID)}, nil
}

func (m *MayChu) tuTrungTam(w http.ResponseWriter, r *http.Request) {
	// Trên địa chỉ chỉ có mã lỗi: câu chữ mà lấy từ link thì người lạ viết gì trang cũng hiện.
	hong := func(ma string) { http.Redirect(w, r, "/giao-vien#loi-vao="+ma, http.StatusSeeOther) }
	q := r.URL.Query()
	c, err := r.Cookie(cookieVao)
	if err != nil || c.Value == "" || c.Value != q.Get("id") {
		hong("trinh-duyet")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieVao, Path: "/api/gv/", HttpOnly: true, MaxAge: -1})
	ch := m.CauHinh()
	if !ch.noiXong() || !ch.trucTuyenDuoc() {
		hong("chua-noi")
		return
	}
	var x struct{ ID, Ten string }
	if err := m.goiTrungTam(ch.TrucTuyen, "POST", "/api/may/vao/", map[string]string{"id": q.Get("id"), "ma": q.Get("ma")}, &x); err != nil {
		log.Print(err)
		if e, co := err.(loiTrungTam); co && e.ma == 400 {
			hong("het-han")
		} else {
			hong("mang")
		}
		return
	}
	if x.ID == "" {
		hong("mang")
		return
	}
	m.trucTuyen.themQuanTri(x.ID)
	n := ch.nguoiTong(x.ID, x.Ten)
	m.ghiQT(n, "", "dang_nhap", ipKhach(r)+", qua trang trung tâm")
	m.datCookie(w, r, n)
	http.Redirect(w, r, "/giao-vien", http.StatusSeeOther)
}

// themQuanTri: người vừa được trung tâm xác nhận thì chắc chắn còn quyền, dù danh sách của lần đồng bộ trước chưa có.
func (v *trucTuyenNho) themQuanTri(id string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.quanTri != nil && !slices.Contains(v.quanTri, id) {
		v.quanTri = append(slices.Clone(v.quanTri), id)
	}
}

// ---- Bỏ tài khoản quản trị hệ thống riêng ----

// chuyenMotQuanTri đưa mọi quản trị hệ thống của riêng máy này về quản trị trường. Đề, ca thi vẫn của họ.
func (m *MayChu) chuyenMotQuanTri(n nguoiDung, truong string) error {
	if n.ID != idTrungTam {
		return loi(403, "Đăng nhập máy này bằng tài khoản quản trị tổng rồi làm, để chắc chắn tài khoản đó vào được.")
	}
	ten := []string{}
	if err := m.suaChung(func(ch *CauHinh) error {
		for i := range ch.TaiKhoan {
			t := &ch.TaiKhoan[i]
			if t.Vai != QuanTri {
				continue
			}
			id := cmp.Or(t.Truong, truong, ch.truongDuyNhat())
			if timTruong(ch.Truong, id) == nil {
				return loiHTTP{ma: 400, loi: "Chọn trường cho " + t.Ten + ".", them: map[string]any{"ly_do": "chon_truong"}}
			}
			t.Vai, t.Truong = QuanTriTruong, id
			ten = append(ten, t.Ten)
		}
		ch.MotQuanTri = true
		return nil
	}); err != nil {
		return err
	}
	m.ghiQT(n, "", "mot_quan_tri", strings.Join(ten, ", "))
	return nil
}

// dungRieng: máy đã rời trung tâm thì quản trị trường, ngồi tại máy, nhận lại phần quản trị hệ thống của máy mình.
func (m *MayChu) dungRieng(n nguoiDung) error {
	if err := m.suaChung(func(ch *CauHinh) error {
		if ch.TrucTuyen != nil {
			return loi(400, "Ngắt kết nối với trung tâm trước.")
		}
		i := slices.IndexFunc(ch.TaiKhoan, func(t TaiKhoan) bool { return t.ID == n.ID })
		if i < 0 || !ch.MotQuanTri || ch.NhieuTruong {
			return loi(400, "Máy này không cần làm việc đó.")
		}
		ch.TaiKhoan[i].Vai, ch.MotQuanTri = QuanTri, false
		return nil
	}); err != nil {
		return err
	}
	m.ghiQT(n, "", "dung_rieng", "")
	return nil
}

var errMotQuanTri = loi(400, "Hệ thống chỉ có một tài khoản quản trị tổng. Hãy cấp quyền quản trị trường.")
