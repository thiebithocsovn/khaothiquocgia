// Package maychu ghép các phần thành một máy chủ web: trường, trung tâm, máy dự phòng.
package maychu

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/bonao"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	"github.com/thiebithocsovn/khaothiquocgia/may"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
	"github.com/thiebithocsovn/khaothiquocgia/web"
)

// Vai trò của máy này.
const (
	VaiTrungTam = "trung_tam"
	VaiChinh    = "chinh"
	VaiDuPhong  = "du_phong"
	VaiTatCa    = "tat_ca" // vừa trung tâm vừa máy chính, để dùng thử hoặc chỉ có một trường
)

type MayKhac struct {
	URL     string `json:"url"`
	URLHTTP string `json:"url_http"`
	Token   string `json:"token"`
}

type CauHinh struct {
	Vai        string   `json:"vai"`
	MatKhau    string   `json:"mat_khau,omitempty"` // bản cũ chỉ có một mật khẩu quản trị; chuyển thành tài khoản khi mở
	BiMat      []byte   `json:"bi_mat"`             // ký cookie và sinh mã phòng
	NhiemKy    int64    `json:"nhiem_ky"`
	ChoHTTP    bool     `json:"cho_http"`
	MayChinh   *MayKhac `json:"may_chinh,omitempty"`    // trên máy dự phòng
	MayDuPhong *MayKhac `json:"may_du_phong,omitempty"` // trên máy chính
	BiThayThe  bool     `json:"bi_thay_the,omitempty"`
	DaXoa      []string `json:"da_xoa,omitempty"`

	// Hai phần dưới luôn được thay cả cụm, không sửa tại chỗ, vì nơi khác có thể đang đọc bản cũ.
	TaiKhoan []TaiKhoan       `json:"tai_khoan,omitempty"`
	Ca       map[string]TheCa `json:"ca,omitempty"`
	TrangChu TrangChu         `json:"trang_chu,omitzero"`
	MaDangKy string           `json:"ma_dang_ky,omitempty"` // bản cũ: mã đăng ký chung; nay mỗi trường một mã

	Ban         int                   `json:"ban,omitempty"`
	NhieuTruong bool                  `json:"nhieu_truong,omitempty"` // mở đăng ký cho nhiều trường dùng chung máy chủ
	Truong      []Truong              `json:"truong,omitempty"`
	Duyet       map[string]PhieuDuyet `json:"duyet,omitempty"`
	ChiHTTPS    bool                  `json:"chi_https,omitempty"`     // bắt máy học sinh cài chứng chỉ; mặc định học sinh vào thẳng, không cài gì
	DiaChiNgoai string                `json:"dia_chi_ngoai,omitempty"` // tên miền Internet trỏ về máy này qua đường hầm
	TrucTuyen   *TrucTuyen            `json:"truc_tuyen,omitempty"`    // kết nối tới trang quản trị trung tâm
	MotQuanTri  bool                  `json:"mot_quan_tri,omitempty"`  // không có quản trị hệ thống riêng: chỉ quản trị tổng ở trang trung tâm
}

// TrangChu là tên, thông báo và dòng hỗ trợ do quản trị đặt, hiện ở web học sinh và trang đăng nhập của giáo viên.
type TrangChu struct {
	TenTruong string `json:"ten_truong"`
	ThongBao  string `json:"thong_bao"`
	HoTro     string `json:"ho_tro"`
}

// TheCa là phần quản lý của một ca thi: mã để học sinh vào, ai làm chủ, và các mã mở nếu đề soạn ngay trên máy này.
type TheCa struct {
	Ma         string   `json:"ma"`
	Chu        string   `json:"chu,omitempty"`        // người soạn đề
	Truong     string   `json:"truong,omitempty"`     // trường tổ chức ca này
	Goc        string   `json:"goc,omitempty"`        // đề chung nhiều trường: mã của kỳ thi gốc
	CacLop     []string `json:"cac_lop,omitempty"`    // một đề nhiều lớp: ca này của những lớp nào
	PhuTrach   string   `json:"phu_trach,omitempty"`  // giáo viên được trường giao trông coi ca của đề chung
	TuBatDau   bool     `json:"tu_bat_dau,omitempty"` // trung tâm cho trường tự bắt đầu
	CanMaRieng bool     `json:"can_ma_rieng,omitempty"`
	VaoBangSBD bool     `json:"vao_bang_sbd,omitempty"` // ca mới không cần nhập lớp, ca cũ giữ cách xác nhận ban đầu
	MoDe       string   `json:"mo_de,omitempty"`
	DapAn      string   `json:"dap_an,omitempty"`
	KhongTuKet bool     `json:"khong_tu_ket,omitempty"` // giáo viên tự bấm kết thúc và chấm, máy chủ không làm thay khi hết giờ
	Cat        *CaCat   `json:"cat,omitempty"`          // ca đã xong và đã cất: chỉ nằm trên đĩa, có người xem thì mở lại
	LuuTru     string   `json:"luu_tru,omitempty"`      // thư mục đã tự lưu, tính từ thư mục dữ liệu
	LuuRev     int64    `json:"luu_rev,omitempty"`      // số lần ghi của ca ở lần lưu gần nhất
	LuuLuc     int64    `json:"luu_luc,omitempty"`
}

// deChung: ca của một trường trong đề thi chung nhiều trường, do nơi khác ra đề.
func (t TheCa) deChung() bool { return t.Goc != "" && len(t.CacLop) == 0 }

// tenLop là chữ ghi kèm tên ca khi một đề gán cho nhiều lớp.
func (t TheCa) tenLop() string {
	if strings.Join(t.CacLop, "") == "" { // danh sách cũ có khi không ghi lớp
		return ""
	}
	return "lớp " + strings.Join(t.CacLop, ", ")
}

type MayChu struct {
	thuMuc string
	gio    func() int64
	batLuc int64 // lúc chương trình khởi động, theo giờ của gio

	mu     sync.RWMutex
	ch     CauHinh
	ca     map[string]*truong.Ca
	banSao map[string]*truong.BanSao
	caHong []string // tệp ca thi không mở được
	caGoc  *may.CA
	cert   *tls.Certificate
	ip     []net.IP

	congHTTPS, congHTTP int
	tt                  *trungtam.TrungTam
	bn                  *bonao.BoNao
	vao                 lanVaoNho
	taiDe               chan struct{} // giới hạn số máy tải đề cùng lúc

	ghepMa      string
	ghepHan     time.Time
	ghepSai     int
	chanDo      *chanDo
	dongBo      trangThaiDongBo
	duPhongThay time.Time // lần cuối máy dự phòng liên lạc
	duPhongRev  map[string]int64
	motLuu      sync.Mutex // mỗi lúc chỉ lưu một ca ra thư mục
	khoLuu      sync.Mutex
	dangLuu     map[string]*dangLuu
	trucTuyen   trucTuyenNho
	gocTrungTam string        // địa chỉ trang trung tâm khi người dùng không ghi nơi khác
	bamCho      chan struct{} // giới hạn số lần băm mật khẩu cùng lúc
	tinh        khoTinh
	nhip        atomic.Int64
	nc          context.Context // hết khi chương trình tắt
	dung        context.CancelFunc
	nhap        viecNhap
	tepLa       map[string]string // tệp ca thi lạ thấy ở lần soát trước, chỉ vòng nền dùng
	khongTinhBu map[string]bool   // ca đã cất mà tệp không mở được, khỏi thử lại mỗi phút
	lanChay     string            // đổi mỗi lần mở chương trình, để trình duyệt nhận ra thư mục đang dùng khi chọn dữ liệu cũ
	nhatKyMu    sync.Mutex
	dungLuc     sync.Map     // ca -> lần cuối có người mở, để biết ca nào cất được
	mayKhac     atomic.Int64 // lần gần nhất một máy khác trong mạng nội bộ gọi tới
	ngoaiThay   atomic.Value // tên miền vừa thấy đi qua đường hầm mà chưa khai báo
	ham         duongHam
	gitHub      noiGitHub
	nen         sync.WaitGroup
}

// dongHoDeu chạy theo bộ đếm của hệ điều hành, nên chỉnh giờ Windows giữa ca không làm lệch giờ thi.
func dongHoDeu() func() int64 {
	goc := time.Now()
	ms := goc.UnixMilli()
	return func() int64 { return ms + time.Since(goc).Milliseconds() }
}

func Mo(thuMuc string) (*MayChu, error) {
	if err := os.MkdirAll(filepath.Join(thuMuc, "ca"), 0o700); err != nil {
		return nil, err
	}
	m := &MayChu{thuMuc: thuMuc, gio: dongHoDeu(), ca: map[string]*truong.Ca{}, banSao: map[string]*truong.BanSao{}, taiDe: make(chan struct{}, 60), chanDo: taoChanDo(), duPhongRev: map[string]int64{}, dangLuu: map[string]*dangLuu{}, bamCho: make(chan struct{}, 2)}
	m.gocTrungTam = trungTamMacDinh
	m.trucTuyen.goiNgay = make(chan struct{}, 1)
	m.nhip.Store(nhipItNhat)
	m.batLuc = m.gio()
	m.nc, m.dung = context.WithCancel(context.Background())
	if b, err := os.ReadFile(m.tep("cau-hinh.json")); err == nil {
		if err := json.Unmarshal(b, &m.ch); err != nil {
			return nil, fmt.Errorf("file cấu hình hỏng: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if len(m.ch.BiMat) == 0 {
		m.ch.BiMat = matma.NgauNhien(32)
		m.ch.NhiemKy = 1
	}
	m.ch.doiMatKhauCu()
	m.ch.doiTenCu()
	m.lanChay = fmt.Sprintf("%x", matma.NgauNhien(8))
	if err := os.WriteFile(m.tep("lan-chay.txt"), []byte(m.lanChay), 0o600); err != nil {
		log.Print(err)
	}
	if ds, err := os.ReadDir(thuMuc); err == nil {
		for _, d := range ds {
			if strings.HasPrefix(d.Name(), dauTamNhap) { // lượt nhập dữ liệu cũ bị tắt ngang
				os.RemoveAll(m.tep(d.Name()))
			}
		}
	}
	if err := m.moCA(); err != nil {
		return nil, err
	}
	nang := m.nangCap()
	if err := m.khoiDongVai(); err != nil {
		return nil, err
	}
	if nang {
		if err := m.luuCH(); err != nil {
			return nil, err
		}
	}
	nc := m.nc
	if m.laTruong() && m.ch.MayDuPhong != nil && m.ch.MayDuPhong.URL != "" && !m.ch.BiThayThe {
		m.kiemTraBiThayThe(nc) // máy chính cũ bật lại: hỏi trước khi nhận bài
	}
	m.nen.Add(3)
	go func() { defer m.nen.Done(); m.vongTrucTuyen() }()
	go func() { defer m.nen.Done(); m.vongNen(nc) }()
	go func() { defer m.nen.Done(); m.vongLuuTru() }()
	return m, nil
}

// doiMatKhauCu: bản đầu chỉ có một mật khẩu quản trị, chuyển thành tài khoản quantri.
func (ch *CauHinh) doiMatKhauCu() {
	if ch.MatKhau != "" && len(ch.TaiKhoan) == 0 {
		ch.TaiKhoan, ch.MatKhau = []TaiKhoan{{ID: "qt", Ten: "Quản trị", DangNhap: "quantri", MatKhau: ch.MatKhau, Vai: QuanTri, TrangThai: HoatDong, TaoLuc: time.Now().UnixMilli()}}, ""
	}
}

func (m *MayChu) Dong() {
	m.ham.tat()
	m.dung()
	m.nen.Wait()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.ca {
		c.Dong()
	}
	for _, b := range m.banSao {
		b.Dong()
	}
	if m.bn != nil {
		m.bn.Dong()
	}
	if m.tt != nil {
		m.tt.Dong()
	}
}

func (m *MayChu) tep(t string) string { return filepath.Join(m.thuMuc, t) }

// luuFile ghi file tạm rồi đổi tên, để mất điện giữa chừng không làm hỏng file cũ.
func luuFile(ten string, b []byte) error {
	tam := ten + ".tam"
	f, err := os.OpenFile(tam, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	err = errors.Join(err, f.Sync(), f.Close())
	if err != nil {
		return err
	}
	return os.Rename(tam, ten)
}

// luuCH cần giữ m.mu.
func (m *MayChu) luuCH() error {
	b, _ := json.MarshalIndent(m.ch, "", "  ")
	return luuFile(m.tep("cau-hinh.json"), b)
}

func (m *MayChu) moCA() (err error) {
	if b, e := os.ReadFile(m.tep("chung-chi.pem")); e == nil {
		m.caGoc, err = may.DocCA(b)
	} else {
		if m.caGoc, err = may.TaoCA(); err == nil {
			err = luuFile(m.tep("chung-chi.pem"), m.caGoc.PEM())
		}
	}
	if err != nil {
		return err
	}
	return m.capLaiChungChi()
}

func (m *MayChu) capLaiChungChi() error {
	ip := may.DiaChi()
	c, err := m.caGoc.CapChungChi(append([]net.IP{net.IPv4(127, 0, 0, 1)}, ip...))
	if err == nil {
		m.cert, m.ip = c, ip
	}
	return err
}

func (m *MayChu) laTruong() bool   { return m.ch.Vai == VaiChinh || m.ch.Vai == VaiTatCa }
func (m *MayChu) laTrungTam() bool { return m.ch.Vai == VaiTrungTam || m.ch.Vai == VaiTatCa }

var tenKy = regexp.MustCompile(`^[a-z0-9]{6,40}$`)

func (m *MayChu) tepCa(ky string) string { return filepath.Join(m.thuMuc, "ca", ky+".db") }

// khoiDongVai mở dữ liệu theo vai trò. Cần giữ m.mu hoặc gọi lúc khởi tạo.
func (m *MayChu) khoiDongVai() error {
	maMoi := false
	if m.laTrungTam() && m.tt == nil {
		t, err := trungtam.Mo(m.tep("trung-tam.db"))
		if err != nil {
			return err
		}
		m.tt = t
		if m.bn, err = bonao.Mo(m.tep("bo-nao.db")); err != nil {
			return err
		}
		m.bn.ChayTiep()
	}
	if m.ch.Vai == "" || m.ch.Vai == VaiTrungTam {
		return nil
	}
	for _, ky := range cacTepCa(m.thuMuc) {
		f := m.tepCa(ky)
		if m.ch.Vai != VaiDuPhong && m.ch.Ca[ky].Cat != nil {
			continue
		}
		if m.ch.Vai == VaiDuPhong {
			if b, err := truong.MoBanSao(f); err == nil {
				m.banSao[ky] = b
			} else {
				log.Printf("Bản sao %s hỏng, sẽ chép lại: %v", ky, err)
				truong.XoaCSDL(f)
			}
			continue
		}
		maMoi = m.moTepCa(ky) || maMoi
	}
	if maMoi { // mã vừa sinh phải nằm trên đĩa trước khi ai đó đọc cho học sinh
		return m.luuCH()
	}
	return nil
}

// moTepCa mở một ca có tệp trong thư mục dữ liệu, trả về true nếu cấu hình vừa có thêm ca này. Cần giữ m.mu.
func (m *MayChu) moTepCa(ky string) (moi bool) {
	c, err := truong.MoCa(m.tepCa(ky), m.gio)
	if err != nil {
		log.Printf("KHÔNG MỞ ĐƯỢC kỳ thi %s: %v", ky, err)
		m.caHong = append(slices.Clone(m.caHong), ky)
		return false
	}
	m.ca[ky] = c
	c.DatNhip(m.nhip.Load())
	if t := m.ch.Ca[ky]; t.Ma == "" { // ca của bản cũ, hoặc tệp ca thi vừa được chép tay vào đây
		m.datTheCa(ky, m.lapTheCa(ky, c, t))
		return true
	}
	return false
}

func (m *MayChu) CauHinh() CauHinh {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.ch
}

// ---- Khung xử lý chung ----

type loiHTTP struct {
	ma   int
	loi  string
	them map[string]any
}

func (l loiHTTP) Error() string { return l.loi }

func loi(ma int, s string) error { return loiHTTP{ma: ma, loi: s} }

var errDangNhap = loi(401, "Cần đăng nhập lại.")

func traJSON(w http.ResponseWriter, ma int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(ma)
	json.NewEncoder(w).Encode(v)
}

func traLoi(w http.ResponseWriter, err error) {
	ma, v := 400, map[string]any{"loi": err.Error()}
	var l loiHTTP
	if errors.As(err, &l) {
		ma = l.ma
		for k, x := range l.them {
			v[k] = x
		}
	}
	traJSON(w, ma, v)
}

type tepTra struct {
	Ten, Loai string
	B         []byte
}

// daTra báo rằng hàm đã tự ghi phản hồi.
type daTra struct{}

type ham func(w http.ResponseWriter, r *http.Request) (any, error)

func (f ham) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	v, err := f(w, r)
	if err != nil {
		traLoi(w, err)
		return
	}
	if _, ok := v.(daTra); ok {
		return
	}
	if t, ok := v.(tepTra); ok {
		w.Header().Set("Content-Type", t.Loai)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Disposition", `attachment; filename="`+t.Ten+`"`)
		w.Write(t.B)
		return
	}
	if v == nil {
		v = map[string]bool{"ok": true}
	}
	traJSON(w, 200, v)
}

func docJSON(r *http.Request, v any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return loi(415, "Yêu cầu không đúng dạng.")
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v); err != nil {
		return loi(400, "Yêu cầu không đọc được.")
	}
	return nil
}

func docTep(w http.ResponseWriter, r *http.Request, ten string, toiDa int64) ([][]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, toiDa)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return nil, loi(400, "File quá lớn hoặc gửi chưa trọn. Thử lại.")
	}
	defer r.MultipartForm.RemoveAll()
	var ds [][]byte
	for _, h := range r.MultipartForm.File[ten] {
		f, err := h.Open()
		if err != nil {
			return nil, err
		}
		b := make([]byte, h.Size)
		_, err = readFull(f, b)
		f.Close()
		if err != nil {
			return nil, err
		}
		ds = append(ds, b)
	}
	if len(ds) == 0 {
		return nil, loi(400, "Chưa chọn file nào.")
	}
	return ds, nil
}

func ipKhach(r *http.Request) string {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	return h
}

// taiCho đúng khi yêu cầu đến từ chính máy này; kiểm cả Host để trang web lạ không mượn trình duyệt gọi vào.
func taiCho(r *http.Request) bool {
	ip := net.ParseIP(ipKhach(r))
	h := r.Host
	if x, _, err := net.SplitHostPort(h); err == nil {
		h = x
	}
	return ip != nil && ip.IsLoopback() && (h == "localhost" || h == "127.0.0.1")
}

func (m *MayChu) Handler() http.Handler {
	x := http.NewServeMux()
	m.duongHocSinh(x)
	m.duongTaiKhoan(x)
	m.duongTruong(x)
	m.duongTrucTuyen(x)
	m.duongQuanLy(x)
	m.duongNhapCu(x)
	m.duongTongHop(x)
	m.duongCaThi(x)
	m.duongDuPhong(x)
	m.duongTrungTam(x)
	m.duongBoNao(x)

	x.HandleFunc("GET /tinh/", m.tinh.phucVu)
	trang := func(ten string) http.HandlerFunc {
		b, err := web.Tep.ReadFile("trang/" + ten + ".html")
		if err != nil {
			panic(err)
		}
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.Write(b)
		}
	}
	// Hai web riêng: /hoc-sinh và /giao-vien, không có trang chung. Địa chỉ gốc là chỗ học sinh gõ, nên dẫn vào web học sinh;
	// chỉ khi mở ngay trên máy chủ thì vào web giáo viên.
	x.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		den := "/hoc-sinh"
		switch v := m.CauHinh().Vai; {
		case v == "" && taiCho(r):
			den = "/thiet-lap"
		case r.URL.Query().Get("ca") != "": // đường dẫn kèm mã ca đã phát từ bản trước
			den += "?ca=" + urlMa(r.URL.Query().Get("ca"))
		case v == VaiTrungTam || taiCho(r):
			den = "/giao-vien"
		}
		http.Redirect(w, r, den, http.StatusSeeOther)
	})
	caiMay := trang("cai-may")
	for d, t := range map[string]string{"/hoc-sinh": "thi", "/giao-vien": "giao-vien", "/giam-thi": "giam-thi", "/thiet-lap": "thiet-lap", "/may-chu": "thiet-lap", "/phieu": "phieu", "/phieu-nop": "phieu-nop", "/bien-ban": "bien-ban"} {
		x.HandleFunc("GET "+d, trang(t))
	}
	x.HandleFunc("GET /cai-may", caiMay)
	xemTep := trang("xem-tep")
	x.HandleFunc("GET /xem-tep", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", cspXemTep)
		xemTep(w, r)
	})
	for _, d := range []string{"/quan-tri", "/trung-tam"} { // địa chỉ của bản trước
		x.HandleFunc("GET "+d, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/giao-vien", http.StatusSeeOther) })
	}
	x.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/tinh/bieu-tuong.svg", http.StatusMovedPermanently)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = m.quaDuongHam(r)
		m.ghiMayKhac(r)
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; connect-src 'self' https: http:; font-src 'self'; frame-src 'self' blob:; frame-ancestors 'none'; form-action 'self'; base-uri 'none'")
		if ch := m.CauHinh(); r.TLS == nil && !taiCho(r) && !ch.ChoHTTP && !congKhaiHTTP(r.URL.Path) && (ch.ChiHTTPS || !choHocSinh(r.URL.Path)) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				traLoi(w, loi(403, "Hãy mở trang bằng địa chỉ https."))
				return
			}
			caiMay(w, r)
			return
		}
		x.ServeHTTP(w, r)
	})
}

// cspXemTep dành cho khung vẽ tệp của học sinh. Trang chấm mở khung này ở chế độ cách ly (sandbox), nên mã trong tệp
// không đụng được tới phiên của giáo viên, và ở đây cũng không gọi ra mạng được.
const cspXemTep = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src data: blob:; font-src 'self' data: blob:; frame-ancestors 'self'; form-action 'none'; base-uri 'none'"

// congKhaiHTTP là những thứ máy học sinh cần trước khi tin cậy được HTTPS: chứng chỉ và trang hướng dẫn.
func congKhaiHTTP(p string) bool {
	return strings.HasPrefix(p, "/tinh/") || strings.HasPrefix(p, "/cai-dat/") || p == "/cai-may" || p == "/favicon.ico"
}

// choHocSinh là phần học sinh dùng. Mặc định mở cả ở địa chỉ http, nhờ vậy máy học sinh chỉ cần trình duyệt,
// không phải cài chứng chỉ. Trang giáo viên thì vẫn đòi https, vì ở đó có mật khẩu và đề thi.
func choHocSinh(p string) bool {
	return p == "/" || p == "/hoc-sinh" || p == "/api/trang-chu" || strings.HasPrefix(p, "/api/ts/")
}

func (m *MayChu) nghe(cong []int, chiTaiCho bool) (net.Listener, int, error) {
	h := ""
	if chiTaiCho {
		h = "127.0.0.1"
	}
	var err error
	for _, c := range cong {
		var l net.Listener
		if l, err = net.Listen("tcp4", fmt.Sprintf("%s:%d", h, c)); err == nil {
			return l, l.Addr().(*net.TCPAddr).Port, nil
		}
	}
	return nil, 0, err
}

// PhucVu mở cổng và chạy cho đến khi ngữ cảnh kết thúc. sanSang nhận địa chỉ trang quản lý.
func (m *MayChu) PhucVu(nc context.Context, congHTTPS, congHTTP []int, sanSang func(url string)) error {
	chiTaiCho := m.CauHinh().Vai == VaiTrungTam
	lt, pt, err := m.nghe(congHTTP, chiTaiCho)
	if err != nil {
		return fmt.Errorf("không mở được cổng %v, có thể chương trình đã chạy sẵn: %w", congHTTP, err)
	}
	ls, ps, err := m.nghe(congHTTPS, chiTaiCho)
	if err != nil {
		lt.Close()
		return fmt.Errorf("không mở được cổng %v: %w", congHTTPS, err)
	}
	m.mu.Lock()
	m.congHTTP, m.congHTTPS = pt, ps
	m.mu.Unlock()
	h := m.Handler()
	im := log.New(boQua{}, "", 0)
	s1 := &http.Server{Handler: h, ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 120 * time.Second, ErrorLog: im}
	s2 := &http.Server{Handler: h, ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 120 * time.Second, ErrorLog: im, TLSConfig: &tls.Config{
		MinVersion: tls.VersionTLS12,
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			m.mu.RLock()
			defer m.mu.RUnlock()
			return m.cert, nil
		},
	}}
	kq := make(chan error, 2)
	go func() { kq <- s1.Serve(lt) }()
	go func() { kq <- s2.ServeTLS(ls, "", "") }()
	if sanSang != nil {
		sanSang(fmt.Sprintf("http://localhost%s", congChu(pt, 80)))
	}
	select {
	case <-nc.Done():
		d, huy := context.WithTimeout(context.Background(), 5*time.Second)
		defer huy()
		s1.Shutdown(d)
		s2.Shutdown(d)
		return nil
	case err := <-kq:
		return err
	}
}

type boQua struct{}

func (boQua) Write(b []byte) (int, error) { return len(b), nil }

func congChu(c, macDinh int) string {
	if c == macDinh {
		return ""
	}
	return fmt.Sprintf(":%d", c)
}

// DiaChiThi trả về các địa chỉ học sinh gõ vào trình duyệt khi ở trong mạng của trường.
func (m *MayChu) DiaChiThi() []string {
	r := []string{}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, ip := range m.ip {
		if m.ch.ChoHTTP || !m.ch.ChiHTTPS {
			r = append(r, "http://"+ip.String()+congChu(m.congHTTP, 80))
		} else {
			r = append(r, "https://"+ip.String()+congChu(m.congHTTPS, 443))
		}
	}
	return r
}

// vongNen chạy các việc định kỳ: theo dõi địa chỉ mạng, chép sang máy dự phòng, kiểm tra bị thay thế.
func (m *MayChu) vongNen(nc context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for i := 0; ; i++ {
		ch := m.CauHinh()
		m.chinhNhip()
		m.hetGioCacCa()
		if ch.Vai == VaiDuPhong && ch.MayChinh != nil {
			m.chepTuMayChinh(nc)
		}
		if (ch.Vai == VaiChinh || ch.Vai == VaiTatCa) && ch.MayDuPhong != nil && ch.MayDuPhong.URL != "" && !ch.BiThayThe {
			m.kiemTraBiThayThe(nc)
		}
		if i%300 == 1 && ch.DiaChiNgoai != "" {
			go m.gitHub.xem()
		}
		if i%30 == 29 {
			m.catCaCu(6*time.Hour, 30*time.Minute)
			m.tinhBuDiemCat(3 * time.Second)
			m.gonDia()
			m.nhanTepMoi()
		}
		if i%15 == 14 || len(m.ipHienTai()) == 0 { // chưa nối mạng thì dò liên tục để địa chỉ hiện ra ngay
			if ip := may.DiaChi(); !slices.EqualFunc(ip, m.ipHienTai(), func(a, b net.IP) bool { return a.Equal(b) }) {
				m.mu.Lock()
				if err := m.capLaiChungChi(); err != nil {
					log.Print(err)
				}
				m.mu.Unlock()
			}
		}
		select {
		case <-nc.Done():
			return
		case <-t.C:
		}
	}
}

const (
	nhipItNhat   = 5_000
	nhipNhieuLam = 15_000
)

// chinhNhip giãn nhịp báo có mặt khi đông em, để tổng số lượt gọi mỗi giây không tăng mãi theo số em.
// Câu vừa sửa vẫn được máy học sinh gửi ngay sau vài giây, không chờ nhịp này.
func (m *MayChu) chinhNhip() {
	n := 0
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, c := range m.ca {
		if tt, _ := c.TrangThai(); tt == truong.Cho || tt == truong.DangThi {
			n += c.SoPhien()
		}
	}
	ms := min(nhipNhieuLam, max(nhipItNhat, int64(n)*5)) // khoảng 200 lượt mỗi giây
	m.nhip.Store(ms)
	for _, c := range m.ca {
		c.DatNhip(ms)
	}
}

func (m *MayChu) ipHienTai() []net.IP {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.ip
}
