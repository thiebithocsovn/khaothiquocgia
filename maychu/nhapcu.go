package maychu

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/csdl"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	"github.com/thiebithocsovn/khaothiquocgia/may"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// Dữ liệu cũ: ca thi mang từ máy khác hoặc từ thư mục của bản trước sang phải hiện đủ, kèm đề, bài làm và điểm.

// quanTriDau là tài khoản quản trị hệ thống đầu tiên, nhận những ca thi không rõ của ai.
func (ch *CauHinh) quanTriDau() string {
	for _, t := range ch.TaiKhoan {
		if t.Vai == QuanTri && t.TrangThai == HoatDong {
			return t.ID
		}
	}
	return ""
}

func (ch *CauHinh) coTaiKhoan(id string) bool {
	return slices.ContainsFunc(ch.TaiKhoan, func(t TaiKhoan) bool { return t.ID == id })
}

// lapTheCa lập lại phần quản lý cho một tệp ca thi không có tên trong cấu hình: của đề nào, lớp nào, ai làm chủ.
func (m *MayChu) lapTheCa(ky string, c *truong.Ca, t TheCa) TheCa {
	goc := c.ThongTin().KyThi
	duoi, tach := strings.CutPrefix(ky, goc)
	if tach && duoi != "" {
		t.Goc = goc
	}
	if m.tt != nil {
		if ma, err := m.tt.Ma(goc); err == nil {
			t.MoDe, t.DapAn = ma.MoDe, ma.DapAn
		}
		if chu, err := m.tt.Chu(goc); err == nil && t.Chu == "" && m.ch.coTaiKhoan(chu) {
			t.Chu = chu
		}
	}
	if t.Chu == "" {
		t.Chu = m.ch.chuMacDinh()
	}
	switch {
	case strings.HasPrefix(duoi, "l"), duoi == "" && m.deNhieuLop(goc): // một đề nhiều lớp, xem lopChuaMo
		t.Goc = goc
		for _, s := range c.Phieu() {
			if s.Lop != "" && !coLop(t.CacLop, s.Lop) {
				t.CacLop = append(t.CacLop, s.Lop)
			}
		}
		slices.SortFunc(t.CacLop, trungtam.SoSanhLop)
	case strings.HasPrefix(duoi, "t") && timTruong(m.ch.Truong, duoi[1:]) != nil: // đề chung nhiều trường
		t.Truong = duoi[1:]
	}
	if t.Truong == "" {
		t.Truong = m.ch.truongCuaNguoi(t.Chu)
	}
	if t.Truong == "" && len(m.ch.Truong) > 0 {
		t.Truong = m.ch.Truong[0].ID
	}
	return t
}

// deNhieuLop: đề này mở ca riêng cho từng lớp.
func (m *MayChu) deNhieuLop(id string) bool {
	if m.tt == nil {
		return false
	}
	k, err := m.tt.Ky(id)
	return err == nil && k.CaiDat.TheoLop && len(k.Lop) > 1
}

// gonDia dồn phần mới ghi của các CSDL đang rảnh vào tệp chính. Ca đang thi thì để yên.
func (m *MayChu) gonDia() {
	conLai := func(f string) bool { s, err := os.Stat(f + "-wal"); return err == nil && s.Size() > 0 }
	m.mu.RLock()
	tt, bn, cas := m.tt, m.bn, maps.Clone(m.ca)
	m.mu.RUnlock()
	if tt != nil && conLai(m.tep("trung-tam.db")) {
		tt.GonDia()
	}
	if bn != nil && conLai(m.tep("bo-nao.db")) {
		bn.GonDia()
	}
	for ky, c := range cas {
		if tt, _ := c.TrangThai(); tt != truong.DangThi && conLai(m.tepCa(ky)) {
			c.GonDia()
		}
	}
}

// nhanTepMoi nhận các tệp ca thi được chép tay vào thư mục khi chương trình đang mở. Tệp phải giữ nguyên qua hai lần soát,
// vì lúc mới thấy có thể nó còn đang được chép.
func (m *MayChu) nhanTepMoi() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.laTruong() || m.ch.BiThayThe {
		return
	}
	for _, c := range m.ca {
		if tt, _ := c.TrangThai(); tt == truong.DangThi {
			return // mở nhiều tệp một lúc sẽ làm chậm bài của học sinh, để thi xong rồi nhận
		}
	}
	nay, moi := map[string]string{}, false
	for _, ky := range cacTepCa(m.thuMuc) {
		if _, co := m.ch.Ca[ky]; co || m.ca[ky] != nil || slices.Contains(m.ch.DaXoa, ky) || slices.Contains(m.caHong, ky) {
			continue
		}
		s, err := os.Stat(m.tepCa(ky))
		if err != nil || s.Size() == 0 {
			continue
		}
		dau := fmt.Sprint(s.Size(), s.ModTime())
		if nay[ky] = dau; m.tepLa[ky] == dau {
			moi = m.moTepCa(ky) || moi
		}
	}
	m.tepLa = nay
	if moi {
		if err := m.luuCH(); err != nil {
			log.Print(err)
		}
	}
}

func (ch *CauHinh) coDangNhap(ten string) bool {
	return slices.ContainsFunc(ch.TaiKhoan, func(t TaiKhoan) bool { return t.DangNhap == ten })
}

// cacTepCa liệt kê mã các ca thi có tệp trong một thư mục dữ liệu.
func cacTepCa(thuMuc string) (ds []string) {
	fs, _ := os.ReadDir(filepath.Join(thuMuc, "ca"))
	for _, f := range fs {
		if ky, co := strings.CutSuffix(f.Name(), ".db"); co && tenKy.MatchString(ky) && !f.IsDir() {
			ds = append(ds, ky)
		}
	}
	return
}

func coTep(f string) bool { _, err := os.Stat(f); return err == nil }

// ---- Tìm thư mục dữ liệu cũ quanh máy này ----

// nguonCu là một thư mục dữ liệu KhaoThi khác, tìm thấy trên máy này.
type nguonCu struct {
	Duong string `json:"duong"`
	Ten   string `json:"ten"` // tên trường hoặc hệ thống ghi trong dữ liệu đó
	SoCa  int    `json:"so_ca"`
	Moi   int    `json:"moi"`    // số ca chưa có ở máy này
	Luc   int64  `json:"luc"`    // lần cuối có thay đổi
	DayDu bool   `json:"day_du"` // có cả tài khoản, nên dùng tiếp được ngay trên máy chưa thiết lập
	ca    []string
}

// docNguon trả về nil nếu đây không phải thư mục dữ liệu KhaoThi. Chỉ xem tên tệp và cấu hình, không mở CSDL.
func docNguon(d string) *nguonCu {
	n := nguonCu{Duong: d, ca: cacTepCa(d)}
	tt := filepath.Join(d, "trung-tam.db")
	if len(n.ca) == 0 && !coTep(tt) {
		return nil
	}
	n.SoCa = len(n.ca)
	xem := []string{tt, tt + "-wal"}
	for _, ky := range n.ca {
		xem = append(xem, filepath.Join(d, "ca", ky+".db"), filepath.Join(d, "ca", ky+".db-wal"))
	}
	for _, f := range xem {
		if s, err := os.Stat(f); err == nil {
			n.Luc = max(n.Luc, s.ModTime().UnixMilli())
		}
	}
	if ch, err := docCauHinhCu(d); err == nil && ch != nil {
		n.Ten, n.DayDu = ch.TrangChu.TenTruong, ch.dungTiepDuoc()
		if n.Ten == "" && len(ch.Truong) == 1 && ch.Truong[0].Ten != tenTruongTam {
			n.Ten = ch.Truong[0].Ten
		}
	}
	return &n
}

// dungTiepDuoc: máy chưa thiết lập lấy nguyên cấu hình này được, vì có tài khoản quản trị để đăng nhập.
func (ch *CauHinh) dungTiepDuoc() bool {
	return slices.Contains([]string{VaiTatCa, VaiChinh, VaiTrungTam}, ch.Vai) && !ch.BiThayThe && (ch.quanTriDau() != "" || ch.MotQuanTri && len(ch.TaiKhoan) > 0)
}

// docCauHinhCu đọc cau-hinh.json của thư mục khác và nâng lên dạng mới trong bộ nhớ. Không có tệp thì trả về nil.
func docCauHinhCu(d string) (*CauHinh, error) {
	b, err := os.ReadFile(filepath.Join(d, "cau-hinh.json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	x := MayChu{}
	if err := json.Unmarshal(b, &x.ch); err != nil {
		return nil, errors.New("tệp cau-hinh.json bị hỏng")
	}
	x.ch.doiMatKhauCu()
	x.ch.doiTenCu()
	x.nangCap()
	return &x.ch, nil
}

type noiTim struct {
	duong string
	sau   int // tìm sâu bao nhiêu lớp thư mục
}

// noiTimCu là những chỗ người dùng hay để KhaoThi: cạnh chương trình, Tải xuống, Màn hình nền, Tài liệu, gốc ổ đĩa và USB.
// Đổi được khi kiểm thử.
var noiTimCu = func(thuMuc string) (ds []noiTim) {
	if tep, err := os.Executable(); err == nil {
		d := filepath.Dir(tep)
		ds = append(ds, noiTim{d, 2}, noiTim{filepath.Dir(d), 2})
	}
	if d, err := os.UserCacheDir(); err == nil {
		ds = append(ds, noiTim{filepath.Join(d, "KhaoThi"), 2})
	}
	if nha, err := os.UserHomeDir(); err == nil {
		for _, x := range []string{"Downloads", "Desktop", "Documents", "OneDrive/Desktop", "OneDrive/Documents"} {
			ds = append(ds, noiTim{filepath.Join(nha, filepath.FromSlash(x)), 3})
		}
	}
	for _, o := range may.ODia() {
		ds = append(ds, noiTim{o, 3})
	}
	return
}

const timToiDa = 8 * time.Second

// timDuLieuCu đi từ ngoài vào trong, thư mục nông trước, và dừng khi hết giờ. Thư mục đang dùng thì chỉ xem bên trong nó,
// vì có người chép cả thư mục cũ vào đó.
func timDuLieuCu(thuMuc string) (ds []nguonCu) {
	han := time.Now().Add(timToiDa)
	day, _ := os.Stat(thuMuc)
	daQua := map[string]int{} // thư mục đã xem, và đã tìm sâu tới đâu
	hang := append([]noiTim{{thuMuc, 2}}, noiTimCu(thuMuc)...)
	for i := 0; i < len(hang) && len(ds) < 30 && time.Now().Before(han); i++ {
		x := hang[i]
		khoa := strings.ToLower(filepath.Clean(x.duong))
		sau, daXem := daQua[khoa]
		if daXem && sau >= x.sau {
			continue
		}
		daQua[khoa] = x.sau
		if i > 0 { // mục đầu là thư mục đang dùng
			if n := docNguon(x.duong); n != nil {
				if s, err := os.Stat(x.duong); err == nil && !daXem && !os.SameFile(s, day) {
					ds = append(ds, *n)
				}
				continue
			}
		}
		if x.sau == 0 {
			continue
		}
		con, _ := os.ReadDir(x.duong)
		for _, c := range con {
			if c.IsDir() && !boTim(c.Name()) {
				hang = append(hang, noiTim{filepath.Join(x.duong, c.Name()), x.sau - 1})
			}
		}
	}
	slices.SortFunc(ds, func(a, b nguonCu) int { return cmp.Compare(b.Luc, a.Luc) })
	return ds
}

func boTim(ten string) bool {
	ten = strings.ToLower(ten)
	return ten == "ca" || ten == goLuuTru || strings.HasPrefix(ten, ".") || strings.HasPrefix(ten, "$") || strings.HasPrefix(ten, dauTamNhap) || strings.HasPrefix(ten, "program") ||
		slices.Contains([]string{"windows", "appdata", "node_modules", "system volume information", "recovery"}, ten)
}

// ---- Nhập ----

const dauTamNhap = "nhap-cu-" // thư mục tạm trong thư mục dữ liệu, dọn khi mở chương trình

type ketQuaNhap struct {
	Ca       int      `json:"ca"` // ca thi vừa thêm
	De       int      `json:"de"` // đề và danh sách vừa thêm
	DaCo     int      `json:"da_co"`
	TaiKhoan int      `json:"tai_khoan"`
	Truong   int      `json:"truong"`
	BanDo    int      `json:"ban_do"`
	ThieuTep int      `json:"thieu_tep"` // tệp học sinh nộp mà thư mục cũ không còn
	Hong     []string `json:"hong"`      // phần không đọc được, kèm lý do
	Khac     []string `json:"khac"`      // ca ở máy cũ có nhiều bài nộp hơn, mà ở đây đã có người thi nên giữ bản ở đây
	BoCa     int      `json:"bo_ca"`     // ca thi không nhập vì máy này chỉ soạn đề
}

// viecNhap là lượt nhập đang chạy hoặc vừa xong.
type viecNhap struct {
	mu     sync.Mutex
	Dang   bool        `json:"dang"`
	Xong   int         `json:"xong"`
	Tong   int         `json:"tong"`
	Loi    string      `json:"loi"`
	KQ     *ketQuaNhap `json:"kq"`
	lanDau bool        // chạy trên máy chưa thiết lập: trang thiết lập được xem tiếp dù chưa đăng nhập
	tim    []nguonCu
	daTim  bool
	lo     string // lô tệp đang gửi từ trình duyệt
}

func (m *MayChu) duongNhapCu(x *http.ServeMux) {
	// Máy chưa thiết lập thì người ngồi tại máy được dùng tiếp dữ liệu cũ; sau đó chỉ quản trị hệ thống.
	cho := func(f func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error)) ham {
		return func(w http.ResponseWriter, r *http.Request) (any, error) {
			if m.CauHinh().Vai == "" && taiCho(r) {
				return f(nguoiDung{}, w, r)
			}
			return m.coiMay(f)(w, r)
		}
	}
	x.Handle("GET /api/qt/du-lieu-cu", ham(func(w http.ResponseWriter, r *http.Request) (any, error) {
		m.nhap.mu.Lock()
		lanDau := m.nhap.lanDau
		m.nhap.mu.Unlock()
		if _, ok := m.nguoi(r); !ok && lanDau && taiCho(r) {
			return map[string]any{"viec": m.nhap.chup()}, nil
		}
		return cho(m.xemDuLieuCu)(w, r)
	}))
	x.Handle("POST /api/qt/du-lieu-cu", cho(m.lenhDuLieuCu))
	x.Handle("POST /api/qt/du-lieu-cu/tep", cho(m.nhanTepCu))
}

func (v *viecNhap) chup() map[string]any {
	v.mu.Lock()
	defer v.mu.Unlock()
	return map[string]any{"dang": v.Dang, "xong": v.Xong, "tong": v.Tong, "loi": v.Loi, "kq": v.KQ}
}

func (m *MayChu) xemDuLieuCu(_ nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	k := map[string]any{"viec": m.nhap.chup(), "tim": []nguonCu{}, "lan_chay": m.lanChay}
	if !taiCho(r) { // đường dẫn trên máy chủ chỉ hiện cho người ngồi tại máy
		return k, nil
	}
	m.nhap.mu.Lock()
	ds, daTim := m.nhap.tim, m.nhap.daTim
	m.nhap.mu.Unlock()
	if !daTim || r.URL.Query().Has("tim") {
		ds = timDuLieuCu(m.thuMuc)
		m.nhap.mu.Lock()
		m.nhap.tim, m.nhap.daTim = ds, true
		m.nhap.mu.Unlock()
	}
	ch := m.CauHinh()
	ra := []nguonCu{}
	for _, n := range ds {
		n.Moi = 0
		for _, ky := range n.ca {
			if _, co := ch.Ca[ky]; !co && !slices.Contains(ch.DaXoa, ky) {
				n.Moi++
			}
		}
		ra = append(ra, n)
	}
	k["tim"], k["thu_muc"] = ra, m.thuMuc
	return k, nil
}

func (m *MayChu) lenhDuLieuCu(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		Viec  string `json:"viec"`
		Duong string `json:"duong"`
		Lo    string `json:"lo"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	switch y.Viec {
	case "mo_lo":
		m.nhap.mu.Lock()
		defer m.nhap.mu.Unlock()
		if m.nhap.Dang {
			return nil, loi(409, "Đang nhập dữ liệu cũ. Chờ xong lượt này.")
		}
		if m.nhap.lo != "" {
			os.RemoveAll(m.tep(dauTamNhap + m.nhap.lo))
		}
		m.nhap.lo = fmt.Sprintf("%x", matma.NgauNhien(8))
		return map[string]string{"lo": m.nhap.lo}, os.MkdirAll(m.tep(dauTamNhap+m.nhap.lo), 0o700)
	case "nhap":
	default:
		return nil, loi(400, "Không có việc này.")
	}
	d, goi := y.Duong, "thư mục chọn từ trình duyệt"
	m.nhap.mu.Lock()
	lo := m.nhap.lo
	m.nhap.mu.Unlock()
	switch {
	case y.Lo != "" && y.Lo == lo:
		d = m.tep(dauTamNhap + lo)
	case y.Lo != "" || d == "":
		return nil, loi(400, "Chưa chọn thư mục dữ liệu cũ.")
	case !taiCho(r):
		return nil, loi(403, "Nhập theo đường dẫn chỉ làm được ngay trên máy đang chạy KhaoThi.exe.")
	default:
		goi = d
	}
	if a, err := os.Stat(d); err != nil || docNguon(d) == nil {
		return nil, loi(400, "Không thấy dữ liệu KhaoThi trong thư mục này. Chọn đúng thư mục KhaoThi-DuLieu của bản cũ.")
	} else if b, err := os.Stat(m.thuMuc); err == nil && os.SameFile(a, b) {
		return nil, loi(400, "Đây chính là thư mục đang dùng.")
	}
	if may.DangDung(d) {
		return nil, loi(409, "Chương trình cũ đang chạy trên thư mục này. Đóng cửa sổ của bản cũ rồi bấm lại.")
	}
	cu, loiCH := docCauHinhCu(d) // hỏng thì vẫn nhập được ca thi và đề
	ch := m.CauHinh()
	if ch.Vai == "" && (cu == nil || !cu.dungTiepDuoc()) {
		return nil, loi(400, "Dữ liệu này không kèm tài khoản quản trị. Hãy tạo tài khoản quản trị trước, rồi vào trang Máy chủ, mục Dữ liệu cũ để nhập.")
	}
	if ch.Vai == VaiDuPhong || ch.BiThayThe {
		return nil, loi(409, "Làm việc này trên máy chính.")
	}
	for _, x := range m.cacCa(func(string, TheCa) bool { return true }) {
		if x.TrangThai == truong.DangThi {
			return nil, loi(409, "Có kỳ thi đang diễn ra trên máy này. Nhập dữ liệu cũ sau khi thi xong, để không làm chậm bài của học sinh.")
		}
	}
	m.nhap.mu.Lock()
	defer m.nhap.mu.Unlock()
	if m.nhap.Dang {
		return nil, loi(409, "Đang nhập dữ liệu cũ. Chờ xong lượt này.")
	}
	m.nhap.Dang, m.nhap.Xong, m.nhap.Tong, m.nhap.Loi, m.nhap.KQ, m.nhap.lanDau = true, 0, 0, "", nil, ch.Vai == ""
	m.nen.Add(1)
	go func() {
		defer m.nen.Done()
		kq, err := m.nhapCu(n, d, cu)
		if y.Lo != "" {
			os.RemoveAll(d)
		}
		if err == nil {
			if loiCH != nil {
				kq.Hong = append(kq.Hong, "Tài khoản và trường: "+loiCH.Error()+". Kỳ thi và đề thuộc về người vừa nhập")
			}
			m.gonDia()
			ct := fmt.Sprintf("%d kỳ thi, %d đề từ %s", kq.Ca, kq.De, goi)
			if n.ID == "" {
				ch := m.CauHinh()
				if i := slices.IndexFunc(ch.TaiKhoan, func(t TaiKhoan) bool { return t.ID == ch.chuMacDinh() }); i >= 0 {
					n.TaiKhoan = ch.TaiKhoan[i]
				}
			}
			m.ghiQT(n, "", "nhap_cu", ct)
		}
		m.nhap.mu.Lock()
		defer m.nhap.mu.Unlock()
		m.nhap.Dang = false
		if err != nil {
			log.Printf("Nhập dữ liệu cũ từ %s không xong: %v", goi, err)
			m.nhap.Loi = cauDay(err)
			return
		}
		m.nhap.KQ = kq
	}()
	return nil, nil
}

// tepCu là những tệp trong thư mục dữ liệu mà trình duyệt được gửi lên khi nhập.
var tepCu = regexp.MustCompile(`^(cau-hinh\.json|chung-chi\.pem|nhat-ky-quan-tri\.jsonl|(trung-tam|bo-nao)\.db(-wal)?|ca/[a-z0-9]{6,40}\.db(-wal|\.tep/[0-9a-f]{24})?)$`)

func (m *MayChu) nhanTepCu(_ nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	if r.Header.Get("Content-Type") != "application/octet-stream" { // trang web lạ không tự gửi kiểu này được
		return nil, loi(415, "Yêu cầu không đúng dạng.")
	}
	q := r.URL.Query()
	ten := q.Get("ten")
	m.nhap.mu.Lock()
	lo := m.nhap.lo
	dang := m.nhap.Dang
	m.nhap.mu.Unlock()
	if lo == "" || q.Get("lo") != lo || dang || !tepCu.MatchString(ten) {
		return nil, loi(400, "Tệp này không thuộc dữ liệu KhaoThi.")
	}
	if con, err := conTrong(m.thuMuc); err == nil && con < 2*r.ContentLength+chuaDiaNhap {
		return nil, loi(400, "Ổ đĩa của máy chủ sắp đầy, không đủ chỗ nhận dữ liệu cũ.")
	}
	f := filepath.Join(m.tep(dauTamNhap+lo), filepath.FromSlash(ten))
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		return nil, err
	}
	o, err := os.OpenFile(f, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(o, r.Body)
	return nil, errors.Join(err, o.Close())
}

const chuaDiaNhap = 200 << 20 // luôn chừa lại chừng này trên ổ đĩa

func coThuMuc(d string) (n int64) {
	filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
		if err == nil && e.IsDir() && e.Name() == goLuuTru { // ca đã lưu ra thư mục không được nhập
			return filepath.SkipDir
		}
		if err == nil && !e.IsDir() {
			if i, err := e.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return
}

// caNhap là một ca của máy cũ đã chép về chỗ tạm và soát xong, chờ đưa vào danh sách.
type caNhap struct {
	ky, goc, tep string
	gon          CaCat
}

var bacCa = map[string]int{truong.Cho: 0, truong.DangThi: 1, truong.KetThuc: 2, truong.DaCham: 3}

// nhapCu chép thêm mọi thứ trong thư mục cũ vào máy này: tài khoản, trường, đề, ca thi kèm bài làm và điểm. Chỉ thêm,
// không xóa hay sửa gì ở thư mục cũ. Chạy lại lần nữa thì phần đã có được bỏ qua.
func (m *MayChu) nhapCu(n nguoiDung, d string, cu *CauHinh) (*ketQuaNhap, error) {
	kq := &ketQuaNhap{Hong: []string{}, Khac: []string{}}
	if con, err := conTrong(m.thuMuc); err == nil && con < coThuMuc(d)+chuaDiaNhap {
		return nil, fmt.Errorf("ổ đĩa không đủ chỗ: dữ liệu cũ cần %d MB", (coThuMuc(d)+chuaDiaNhap)>>20)
	}
	tam, err := os.MkdirTemp(m.thuMuc, dauTamNhap)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tam)
	vai := m.CauHinh().Vai
	lanDau := vai == ""
	if lanDau {
		vai = cu.Vai
	}

	// Chép và soát hết vào chỗ tạm trước. Hỏng giữa chừng thì dữ liệu đang có chưa bị đụng tới.
	co := map[string]bool{}
	if vai != VaiChinh {
		for _, x := range []struct{ tep, ten string }{{"trung-tam.db", "Đề, danh sách và bảng điểm"}, {"bo-nao.db", "Ngân hàng câu hỏi của Bộ não đề thi"}} {
			err := csdl.Chep(filepath.Join(d, x.tep), filepath.Join(tam, x.tep))
			if co[x.tep] = err == nil; err != nil && !os.IsNotExist(err) {
				kq.Hong = append(kq.Hong, x.ten+": "+err.Error())
			}
		}
	}
	var cas []caNhap
	tepCa := cacTepCa(d)
	if vai == VaiTrungTam {
		kq.BoCa, tepCa = len(tepCa), nil
	}
	m.nhap.dat(0, len(tepCa))
	for i, ky := range tepCa {
		if m.nc.Err() != nil {
			return nil, errors.New("chương trình đang tắt")
		}
		if c, err := m.chepCaCu(ky, d, tam, kq); err != nil {
			kq.Hong = append(kq.Hong, "Kỳ thi "+cmp.Or(tenCaCu(cu, ky), ky)+": "+err.Error())
		} else if c != nil {
			cas = append(cas, *c)
		}
		m.nhap.dat(i+1, len(tepCa))
	}

	if lanDau {
		if err := m.dungTiep(d, cu); err != nil {
			return nil, err
		}
		n = nguoiDung{TaiKhoan: TaiKhoan{ID: cu.chuMacDinh()}}
	}
	nguoi, tr := map[string]string{}, map[string]string{}
	if cu != nil {
		if err := m.suaChung(func(ch *CauHinh) error { nguoi, tr = ch.ghepNguoi(cu, n.ID, kq); return nil }); err != nil {
			return nil, err
		}
	}
	ai := func(id string) string { return cmp.Or(nguoi[id], n.ID) } // không rõ của ai thì về người đang nhập

	m.mu.RLock()
	tt, bn := m.tt, m.bn
	m.mu.RUnlock()
	deMoi := map[string]bool{}
	if co["trung-tam.db"] && tt != nil {
		tep := filepath.Join(tam, "trung-tam.db")
		thay, err := m.deCanThay(tt, tep, cas)
		if err != nil {
			return nil, err
		}
		ds, err := tt.NhapTu(tep, ai, func(id string) bool { return thay[id] }, func(id string) string { return cmp.Or(nguoi[id], tr[id]) })
		if err != nil {
			return nil, fmt.Errorf("chưa nhập được đề: %w", err)
		}
		for _, id := range ds {
			deMoi[id] = true
		}
		kq.De = len(ds)
		if cu != nil && len(cu.Duyet) > 0 {
			m.suaChung(func(ch *CauHinh) error {
				if ch.Duyet == nil {
					ch.Duyet = map[string]PhieuDuyet{}
				}
				for id, p := range cu.Duyet {
					if deMoi[id] {
						p.Truong, p.Nguoi = tr[p.Truong], nguoi[p.Nguoi]
						ch.Duyet[id] = p
					}
				}
				return nil
			})
		}
	}
	if co["bo-nao.db"] && bn != nil {
		if kq.BanDo, err = bn.NhapTu(filepath.Join(tam, "bo-nao.db"), ai, lanDau); err != nil {
			kq.Hong = append(kq.Hong, "Ngân hàng câu hỏi của Bộ não đề thi: "+err.Error())
		}
	}
	for i, x := range cas {
		var t TheCa
		if cu != nil {
			t = cu.Ca[x.ky]
		}
		coThe := t.Ma != ""
		if coThe {
			t.Chu, t.PhuTrach, t.Truong = ai(t.Chu), nguoi[t.PhuTrach], tr[t.Truong]
		}
		if err := m.nhanCaCu(x, t, coThe, !deMoi[x.goc], i%20 == 19); err != nil {
			kq.Hong = append(kq.Hong, "Kỳ thi "+x.gon.Ten+": "+err.Error())
			continue
		}
		kq.Ca++
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return kq, m.luuCH()
}

func (v *viecNhap) dangChay() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.Dang
}

func (v *viecNhap) dat(xong, tong int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.Xong, v.Tong = xong, tong
}

func tenCaCu(cu *CauHinh, ky string) string {
	if cu == nil || cu.Ca[ky].Cat == nil {
		return ""
	}
	return cu.Ca[ky].Cat.Ten
}

// chepCaCu chép một ca về chỗ tạm. Ca đã có ở đây thì bỏ qua, trừ khi ở đây chưa ai thi còn ở máy cũ đã thi.
func (m *MayChu) chepCaCu(ky, d, tam string, kq *ketQuaNhap) (*caNhap, error) {
	var nay *CaCat
	for _, x := range m.cacCa(func(k string, _ TheCa) bool { return k == ky }) {
		nay = &x.CaCat
	}
	if nay != nil && nay.TrangThai == truong.DaCham {
		kq.DaCo++
		return nil, nil
	}
	den := filepath.Join(tam, ky+".db")
	if err := truong.ChepCa(filepath.Join(d, "ca", ky+".db"), den); err != nil {
		return nil, err
	}
	c, err := truong.MoCa(den, m.gio)
	if err != nil {
		truong.XoaFileCa(den)
		return nil, err
	}
	gon, _ := gonCa(c)
	x, thieu := &caNhap{ky: ky, goc: c.ThongTin().KyThi, tep: den, gon: gon}, c.SoTepThieu()
	c.Dong()
	if nay != nil && !(bacCa[gon.TrangThai] > bacCa[nay.TrangThai] && gon.DaVao >= nay.DaVao && gon.DaNop >= nay.DaNop) {
		truong.XoaFileCa(den)
		kq.DaCo++
		if gon.DaNop > nay.DaNop {
			kq.Khac = append(kq.Khac, gon.Ten)
		}
		return nil, nil
	}
	kq.ThieuTep += thieu
	return x, nil
}

// nhanCaCu đưa ca đã soát xong vào danh sách ca thi của máy này.
func (m *MayChu) nhanCaCu(x caNhap, t TheCa, coThe, gop, luu bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c := m.ca[x.ky]; c != nil {
		c.Dong()
		delete(m.ca, x.ky)
	}
	if err := truong.DoiChoCa(x.tep, m.tepCa(x.ky)); err != nil {
		return err
	}
	c, err := truong.MoCa(m.tepCa(x.ky), m.gio)
	if err != nil {
		return err
	}
	if !coThe {
		t = m.lapTheCa(x.ky, c, t)
	}
	if t.Truong == "" {
		t.Truong = m.ch.truongCuaNguoi(t.Chu)
	}
	for ky, y := range m.ch.Ca {
		if ky != x.ky && y.Ma == t.Ma {
			t.Ma = "" // trùng mã vào thi với ca đang có thì cấp mã khác
		}
	}
	t.Cat = nil
	t.LuuTru, t.LuuRev, t.LuuLuc = "", 0, 0                     // thư mục đã lưu nằm ở máy cũ
	if gop && x.gon.TrangThai == truong.DaCham && m.tt != nil { // đề đã có sẵn ở đây nhưng chưa có điểm của ca này
		if _, err := m.tt.Chu(x.goc); err == nil {
			if b, err := c.XuatKetQua(); err == nil {
				if _, err := m.tt.NhapKetQua(x.goc, b); err != nil {
					log.Printf("Chưa gộp được điểm của kỳ thi %s vào bảng điểm: %v", x.ky, err)
				}
			}
		}
	}
	if x.gon.TrangThai == truong.DaCham { // ca đã xong thì cất ngay, ai xem mới mở
		t.Cat = &x.gon
		c.Dong()
	} else {
		c.DatNhip(m.nhip.Load())
		m.ca[x.ky] = c
	}
	m.datTheCa(x.ky, t)
	m.ch.DaXoa = slices.DeleteFunc(slices.Clone(m.ch.DaXoa), func(s string) bool { return s == x.ky })
	if luu {
		return m.luuCH()
	}
	return nil
}

// deCanThay tìm những đề đã có ở đây nhưng chưa thi, còn ở máy cũ đã thi: phải theo bản đã thi thì đề, danh sách và mã
// mới khớp với bài làm. Câu hỏi ở đây khác thì giữ lại thành một bản sao.
func (m *MayChu) deCanThay(tt *trungtam.TrungTam, tep string, cas []caNhap) (map[string]bool, error) {
	thay := map[string]bool{}
	for _, x := range cas {
		if _, err := tt.Chu(x.goc); err == nil && x.gon.DaVao > 0 {
			thay[x.goc] = true
		}
	}
	for id := range thay {
		if slices.ContainsFunc(m.caCuaKy(id), func(x mucCa) bool { return x.DaVao > 0 }) {
			delete(thay, id)
		}
	}
	if len(thay) == 0 {
		return thay, nil
	}
	cu, err := trungtam.Mo(tep)
	if err != nil {
		return nil, err
	}
	defer cu.Dong()
	for id := range thay {
		a, err := tt.Ky(id)
		if err != nil {
			return nil, err
		}
		if b, err := cu.Ky(id); err != nil {
			delete(thay, id)
		} else if a.SoCau > 0 && a.VanDe != b.VanDe {
			if _, err := tt.NhanBan(id, a.Chu); err != nil {
				return nil, err
			}
		}
	}
	return thay, nil
}

// dungTiep lấy cấu hình cũ làm cấu hình của máy chưa thiết lập. Ca thi và đề được thêm vào sau.
func (m *MayChu) dungTiep(d string, cu *CauHinh) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ch.Vai != "" {
		return errors.New("máy này vừa được thiết lập. Đăng nhập rồi nhập dữ liệu cũ ở trang Máy chủ")
	}
	truoc := m.ch
	m.ch = *cu
	m.ch.Ca, m.ch.Duyet, m.ch.DaXoa, m.ch.MayChinh, m.ch.MayDuPhong = nil, nil, nil, nil, nil
	if b, err := os.ReadFile(filepath.Join(d, "chung-chi.pem")); err == nil { // máy học sinh đã cài chứng chỉ thì khỏi cài lại
		if _, err := may.DocCA(b); err == nil {
			if err := luuFile(m.tep("chung-chi.pem"), b); err != nil {
				return err
			}
			if err := m.moCA(); err != nil {
				return err
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(d, filepath.Base(m.tepNhatKy()))); err == nil {
		if err := luuFile(m.tepNhatKy(), b); err != nil {
			return err
		}
	}
	err := m.khoiDongVai()
	if err == nil {
		err = m.luuCH()
	}
	if err != nil {
		m.ch = truoc
	}
	return err
}

// ghepNguoi ghép trường và tài khoản của máy cũ vào máy này: trùng tên đăng nhập là một người, trùng tên là một trường.
// Trả về mã ở đây của từng mã ở máy cũ. Quản trị hệ thống của máy cũ không tự thành quản trị ở đây: ca của họ về nguoi.
func (ch *CauHinh) ghepNguoi(cu *CauHinh, nguoi string, kq *ketQuaNhap) (tk, tr map[string]string) {
	tk, tr = map[string]string{}, map[string]string{}
	for _, t := range cu.Truong {
		i := slices.IndexFunc(ch.Truong, func(x Truong) bool { return x.ID == t.ID })
		if i < 0 {
			i = slices.IndexFunc(ch.Truong, func(x Truong) bool { return soTen(x.Ten) == soTen(t.Ten) })
		}
		if i < 0 && len(ch.Truong) == 1 && (!ch.NhieuTruong && len(cu.Truong) == 1 || t.Ten == tenTruongTam) {
			i = 0
		}
		if i >= 0 {
			tr[t.ID] = ch.Truong[i].ID
			continue
		}
		if slices.ContainsFunc(ch.Truong, func(x Truong) bool { return x.Ma == t.Ma }) {
			t.Ma = ch.maTruongMoi()
		}
		if slices.ContainsFunc(ch.Truong, func(x Truong) bool { return x.MaDangKy == t.MaDangKy }) {
			t.MaDangKy = ""
		}
		tr[t.ID] = t.ID
		ch.Truong = append(ch.Truong, t)
		ch.NhieuTruong = ch.NhieuTruong || len(ch.Truong) > 1
		kq.Truong++
	}
	for _, t := range cu.TaiKhoan {
		if i := slices.IndexFunc(ch.TaiKhoan, func(x TaiKhoan) bool { return x.DangNhap == t.DangNhap }); i >= 0 {
			tk[t.ID] = ch.TaiKhoan[i].ID
			continue
		}
		if t.Vai == QuanTri {
			tk[t.ID] = nguoi
			continue
		}
		id := t.ID
		if ch.coTaiKhoan(id) {
			t.ID = fmt.Sprintf("%x", matma.NgauNhien(8))
		}
		tk[id] = t.ID
		t.Truong = tr[t.Truong]
		ch.TaiKhoan = append(ch.TaiKhoan, t)
		kq.TaiKhoan++
	}
	return
}
