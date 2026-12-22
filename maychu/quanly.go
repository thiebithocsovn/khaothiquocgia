package maychu

import (
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

const loaiXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

func (m *MayChu) duongQuanLy(x *http.ServeMux) {
	x.Handle("GET /api/toi", ham(func(w http.ResponseWriter, r *http.Request) (any, error) {
		n, ok := m.nguoi(r)
		ch := m.CauHinh()
		return map[string]any{"dang_nhap": ok, "quan_tri": n.QuanTri, "phong": n.Phong, "nguoi": n.Nguoi(), "vai": ch.Vai, "tai_cho": taiCho(r)}, nil
	}))
	x.Handle("POST /api/thiet-lap", ham(m.thietLap))
	x.Handle("POST /api/qt/dang-nhap", ham(m.dangNhapQuanTri))
	x.Handle("POST /api/dang-xuat", ham(func(w http.ResponseWriter, r *http.Request) (any, error) { xoaCookie(w); return nil, nil }))
	x.Handle("GET /api/qt/tong-quan", m.quanTri(m.tongQuan))
	x.Handle("POST /api/qt/nap-goi", m.quanTri(m.napGoi))
	x.Handle("POST /api/qt/lenh", m.quanTri(m.lenhQuanTri))
	x.Handle("GET /api/qt/ket-qua", m.quanTri(m.ketQua))
	x.Handle("GET /api/qt/file-ket-qua", m.quanTri(m.fileKetQua))
	x.Handle("GET /api/qt/bang-diem.xlsx", m.quanTri(m.bangDiem))
	x.Handle("GET /api/qt/nhat-ky", m.quanTri(func(w http.ResponseWriter, r *http.Request) (any, error) {
		c, err := m.caTheo(r)
		if err != nil {
			return nil, err
		}
		return c.NhatKy(500), nil
	}))
	x.Handle("GET /api/qt/phieu", m.quanTri(func(w http.ResponseWriter, r *http.Request) (any, error) {
		c, err := m.caTheo(r)
		if err != nil {
			return nil, err
		}
		return m.phieu(c.ThongTin(), c.Phieu()), nil
	}))

	x.Handle("GET /api/gt/ca", ham(func(w http.ResponseWriter, r *http.Request) (any, error) {
		c, err := m.caChoThi()
		if err != nil {
			return nil, err
		}
		return map[string]any{"ten": c.ThongTin().Ten, "phong": c.CacPhong()}, nil
	}))
	x.Handle("POST /api/gt/dang-nhap", ham(m.dangNhapGiamThi))
	x.Handle("GET /api/gt/phong", ham(m.xemPhong))
	x.Handle("POST /api/gt/lenh", ham(m.lenhGiamThi))
	x.Handle("GET /api/gt/anh", ham(m.anh))

	x.HandleFunc("GET /cai-dat/chung-chi.crt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", `attachment; filename="chung-chi-khao-thi.crt"`)
		w.Write(m.certPEM())
	})
	x.HandleFunc("GET /cai-dat/cai-may-thi.bat", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="cai-may-thi.bat"`)
		w.Write([]byte(m.fileCaiMay(r)))
	})
}

func (m *MayChu) certPEM() []byte {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: m.caGoc.Cert.Raw})
}

// fileCaiMay tạo file chạy một lần trên mỗi máy học sinh: tin cậy chứng chỉ của trường và đặt biểu tượng vào thi.
func (m *MayChu) fileCaiMay(r *http.Request) string {
	ch := m.CauHinh()
	diaChi := m.DiaChiThi()
	chinh := ""
	if h := strings.Split(r.Host, ":")[0]; h != "localhost" && h != "127.0.0.1" {
		for _, d := range diaChi {
			if strings.Contains(d, "//"+h) {
				chinh = d
			}
		}
	}
	if chinh == "" && len(diaChi) > 0 {
		chinh = diaChi[0]
	}
	var b strings.Builder
	p := func(s string, a ...any) { fmt.Fprintf(&b, s+"\r\n", a...) }
	p("@echo off")
	p("chcp 65001 >nul")
	p("title Cai dat may thi")
	p("net session >nul 2>&1")
	p("if errorlevel 1 (")
	p("  powershell -NoProfile -Command \"Start-Process -FilePath '%%~f0' -Verb RunAs\"")
	p("  exit /b")
	p(")")
	p("set \"T=%%TEMP%%\\chung-chi-khao-thi.crt\"")
	p("> \"%%T%%\" (")
	for _, d := range strings.Split(strings.TrimSpace(string(m.certPEM())), "\n") {
		p("  echo %s", d)
	}
	p(")")
	p("certutil -addstore -f Root \"%%T%%\" >nul")
	p("if errorlevel 1 (")
	p("  echo KHONG CAI DUOC chung chi. Hay chay lai bang quyen quan tri.")
	p("  pause")
	p("  exit /b 1")
	p(")")
	p("del \"%%T%%\"")
	loiTat := func(ten, url string) {
		p("> \"%%PUBLIC%%\\Desktop\\%s.url\" (", ten)
		p("  echo [InternetShortcut]")
		p("  echo URL=%s", url)
		p(")")
	}
	if chinh != "" {
		loiTat("Vao phong thi", chinh)
	}
	if d := ch.MayDuPhong; d != nil && d.URL != "" {
		u := d.URL
		if ch.ChoHTTP {
			u = d.URLHTTP
		}
		loiTat("Vao phong thi - may du phong", u)
	}
	p("echo.")
	p("echo Da cai xong. Bieu tuong \"Vao phong thi\" nam tren man hinh.")
	p("pause")
	return b.String()
}

func kiemMatKhau(s string) error {
	if len([]rune(s)) < 8 {
		return loi(400, "Mật khẩu cần ít nhất 8 ký tự.")
	}
	return nil
}

// thietLap chọn vai trò lần đầu. Chỉ làm được ngay trên máy đang chạy chương trình.
func (m *MayChu) thietLap(w http.ResponseWriter, r *http.Request) (any, error) {
	if !taiCho(r) {
		return nil, loi(403, "Hãy thiết lập ngay trên máy đang chạy chương trình.")
	}
	var y struct {
		Vai     string `json:"vai"`
		MatKhau string `json:"mat_khau"`
		DiaChi  string `json:"dia_chi"`
		MaGhep  string `json:"ma_ghep"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if m.CauHinh().Vai != "" {
		return nil, loi(400, "Máy này đã được thiết lập rồi.")
	}
	if y.Vai == VaiDuPhong {
		if err := m.ghepVaoMayChinh(y.DiaChi, y.MaGhep); err != nil {
			return nil, err
		}
		m.datCookie(w, r, nguoiDung{QuanTri: true})
		return map[string]string{"trang": "/quan-tri"}, nil
	}
	if !slices.Contains([]string{VaiTrungTam, VaiChinh, VaiTatCa}, y.Vai) {
		return nil, loi(400, "Chưa chọn vai trò của máy.")
	}
	if err := kiemMatKhau(y.MatKhau); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer func() { m.mu.Unlock() }()
	m.ch.Vai, m.ch.MatKhau = y.Vai, matma.BamMatKhau(y.MatKhau)
	if err := m.khoiDongVai(); err != nil {
		m.ch.Vai = ""
		return nil, err
	}
	if err := m.luuCH(); err != nil {
		m.ch.Vai = ""
		return nil, err
	}
	m.mu.Unlock()
	m.datCookie(w, r, nguoiDung{QuanTri: true})
	m.mu.Lock()
	t := "/quan-tri"
	if y.Vai != VaiChinh {
		t = "/trung-tam"
	}
	return map[string]string{"trang": t}, nil
}

type tomTatCa struct {
	goi.ThongTin
	TrangThai string `json:"trang_thai"`
	BatDau    int64  `json:"bat_dau"`
	SoEm      int    `json:"so_em"`
	DangMo    bool   `json:"dang_mo"`
}

func (m *MayChu) tongQuan(w http.ResponseWriter, r *http.Request) (any, error) {
	ch := m.CauHinh()
	k := map[string]any{"vai": ch.Vai, "gio": m.gio(), "dia_chi": m.DiaChiThi(), "cho_http": ch.ChoHTTP, "nhiem_ky": ch.NhiemKy, "bi_thay_the": ch.BiThayThe, "ca_dang_mo": ch.CaDangMo}
	m.mu.RLock()
	if len(m.ip) > 0 {
		k["dia_chi_cai"] = "http://" + m.ip[0].String() + congChu(m.congHTTP, 80)
	}
	ds := []tomTatCa{}
	for ky, c := range m.ca {
		tt, bd := c.TrangThai()
		ds = append(ds, tomTatCa{c.ThongTin(), tt, bd, len(c.Phieu()), ky == ch.CaDangMo})
	}
	c := m.ca[ch.CaDangMo]
	if ch.Vai == VaiDuPhong {
		k["dong_bo"] = m.dongBo
	} else if ch.MayDuPhong != nil {
		tre := int64(-1)
		if c != nil {
			if v, co := m.duPhongRev[ch.CaDangMo]; co {
				tre = c.Rev() - v
			}
		}
		k["du_phong"] = map[string]any{"url": ch.MayDuPhong.URL, "thay_truoc": int64(time.Since(m.duPhongThay).Seconds()), "da_thay": !m.duPhongThay.IsZero(), "con_thieu": tre}
	}
	m.mu.RUnlock()
	sort.Slice(ds, func(i, j int) bool { return ds[i].GioDuKien.After(ds[j].GioDuKien) })
	k["ca"] = ds
	if c != nil {
		type phong struct {
			Ten  string         `json:"ten"`
			Ma   string         `json:"ma"`
			SoEm int            `json:"so_em"`
			Dem  map[string]int `json:"dem"`
		}
		var ps []*phong
		theo := map[string]*phong{}
		muon, xin := 0, 0
		for _, d := range c.DanhSach("") {
			p := theo[d.Phong]
			if p == nil {
				p = &phong{Ten: d.Phong, Ma: m.maPhong(ch.CaDangMo, d.Phong), Dem: map[string]int{}}
				theo[d.Phong] = p
				ps = append(ps, p)
			}
			p.SoEm++
			p.Dem[d.TrangThai]++
			if d.CauMuon > 0 {
				muon++
			}
			if d.XinDoiMay != "" {
				xin++
			}
		}
		k["phong"], k["bai_muon"], k["xin_doi_may"], k["con_dang_lam"] = ps, muon, xin, c.ConDangLam()
	}
	return k, nil
}

func (m *MayChu) napGoi(w http.ResponseWriter, r *http.Request) (any, error) {
	if !m.laTruongKhoa() {
		return nil, loi(400, "Chỉ nạp gói đề trên máy chính. Máy dự phòng tự nhận bản sao.")
	}
	fs, err := docTep(w, r, "file", 1<<30)
	if err != nil {
		return nil, err
	}
	g, err := goi.Mo(fs[0], r.FormValue("ma"))
	if err != nil {
		return nil, loi(400, cauDay(err))
	}
	if !tenKy.MatchString(g.KyThi) {
		return nil, loi(400, "Gói đề không hợp lệ.")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if cu := m.ca[g.KyThi]; cu != nil {
		if tt, _ := cu.TrangThai(); tt != truong.Cho {
			return nil, loi(400, "Ca thi này đã nạp và đã bắt đầu, không nạp đè được.")
		}
		cu.Dong()
		delete(m.ca, g.KyThi)
		truong.XoaFileCa(m.tepCa(g.KyThi))
	}
	if err := truong.TaoCa(m.tepCa(g.KyThi), g); err != nil {
		return nil, err
	}
	c, err := truong.MoCa(m.tepCa(g.KyThi), m.gio)
	if err != nil {
		return nil, err
	}
	m.ca[g.KyThi] = c
	m.ch.DaXoa = slices.DeleteFunc(m.ch.DaXoa, func(s string) bool { return s == g.KyThi })
	// Chưa mở ca nào, hoặc ca đang mở đã xong thì chuyển sang ca mới.
	dangMo := m.ca[m.ch.CaDangMo]
	if dangMo == nil {
		m.ch.CaDangMo = g.KyThi
	} else if tt, _ := dangMo.TrangThai(); tt == truong.DaCham {
		m.ch.CaDangMo = g.KyThi
	}
	return map[string]any{"ky_thi": g.KyThi, "ten": g.Ten, "so_em": len(g.ThiSinh)}, m.luuCH()
}

func (m *MayChu) laTruongKhoa() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.laTruong()
}

// cauDay viết hoa chữ đầu và thêm dấu chấm cho lỗi hiện ra màn hình.
func cauDay(err error) string {
	s := err.Error()
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	s = strings.ToUpper(string(r[0])) + string(r[1:])
	if !strings.HasSuffix(s, ".") {
		s += "."
	}
	return s
}

// caTheo lấy ca theo tham số ca trên địa chỉ, mặc định là ca đang mở.
func (m *MayChu) caTheo(r *http.Request) (*truong.Ca, error) {
	return m.caTen(r.URL.Query().Get("ca"))
}

func (m *MayChu) caTen(ky string) (*truong.Ca, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if ky == "" {
		ky = m.ch.CaDangMo
	}
	if c := m.ca[ky]; c != nil {
		return c, nil
	}
	return nil, loi(404, "Chưa có ca thi nào.")
}

func (m *MayChu) lenhQuanTri(w http.ResponseWriter, r *http.Request) (any, error) {
	n, _ := m.nguoi(r)
	var y struct {
		Lenh    string `json:"lenh"`
		Ca      string `json:"ca"`
		Ma      string `json:"ma"`
		Ep      bool   `json:"ep"`
		Bat     bool   `json:"bat"`
		MatKhau string `json:"mat_khau"`
		Cu      string `json:"mat_khau_cu"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	switch y.Lenh {
	case "tao_ma_ghep":
		return m.taoMaGhep()
	case "bo_du_phong":
		m.mu.Lock()
		defer m.mu.Unlock()
		m.ch.MayDuPhong = nil
		m.duPhongRev = map[string]int64{}
		return nil, m.luuCH()
	case "tiep_quan":
		return nil, m.tiepQuan()
	case "cho_http":
		m.mu.Lock()
		defer m.mu.Unlock()
		m.ch.ChoHTTP = y.Bat
		return nil, m.luuCH()
	case "doi_mat_khau":
		if err := kiemMatKhau(y.MatKhau); err != nil {
			return nil, err
		}
		if !matma.DungMatKhau(m.CauHinh().MatKhau, y.Cu) {
			return nil, loi(400, "Mật khẩu hiện tại chưa đúng.")
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		m.ch.MatKhau = matma.BamMatKhau(y.MatKhau)
		return nil, m.luuCH()
	case "chon_ca":
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.ca[y.Ca] == nil {
			return nil, loi(404, "Không có ca thi này.")
		}
		if c := m.ca[m.ch.CaDangMo]; c != nil && y.Ca != m.ch.CaDangMo {
			if tt, _ := c.TrangThai(); tt == truong.DangThi {
				return nil, loi(400, "Ca đang mở vẫn đang thi. Kết thúc ca đó trước.")
			}
		}
		m.ch.CaDangMo = y.Ca
		return nil, m.luuCH()
	case "xoa_ca":
		m.mu.Lock()
		defer m.mu.Unlock()
		c := m.ca[y.Ca]
		if c == nil {
			return nil, loi(404, "Không có ca thi này.")
		}
		if tt, _ := c.TrangThai(); tt == truong.DangThi {
			return nil, loi(400, "Ca thi đang diễn ra, không xóa được.")
		}
		c.Dong()
		delete(m.ca, y.Ca)
		truong.XoaFileCa(m.tepCa(y.Ca))
		m.ch.DaXoa = append(m.ch.DaXoa, y.Ca)
		if m.ch.CaDangMo == y.Ca {
			m.ch.CaDangMo = ""
		}
		return nil, m.luuCH()
	}
	if ch := m.CauHinh(); ch.BiThayThe {
		return nil, loi(400, "Máy dự phòng đã tiếp quản. Làm việc này trên máy đó.")
	}
	c, err := m.caTen(y.Ca)
	if err != nil {
		return nil, err
	}
	switch y.Lenh {
	case "mo_de":
		err = c.MoDe(y.Ma, n.Nguoi())
	case "ket_thuc":
		err = c.KetThuc(y.Ep, n.Nguoi())
	case "mo_dap_an":
		err = c.MoDapAn(y.Ma, n.Nguoi())
	default:
		err = errors.New("không có lệnh này")
	}
	if err != nil {
		return nil, loi(400, cauDay(err))
	}
	return nil, nil
}

func (m *MayChu) ketQua(w http.ResponseWriter, r *http.Request) (any, error) {
	c, err := m.caTheo(r)
	if err != nil {
		return nil, err
	}
	tt, _ := c.TrangThai()
	return map[string]any{"thong_tin": c.ThongTin(), "trang_thai": tt, "bai": c.DanhSach("")}, nil
}

func tenTep(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "x"
	}
	return b.String()
}

func (m *MayChu) fileKetQua(w http.ResponseWriter, r *http.Request) (any, error) {
	c, err := m.caTheo(r)
	if err != nil {
		return nil, err
	}
	b, err := c.XuatKetQua()
	if err != nil {
		return nil, loi(400, cauDay(err))
	}
	return tepTra{fmt.Sprintf("KetQua_%s_%s.ketqua", tenTep(c.ThongTin().MaTruong), c.ThongTin().KyThi), "application/octet-stream", b}, nil
}

var tenNop = map[string]string{"tu_nop": "Tự nộp", "het_gio": "Hết giờ", "giam_thi": "Giám thị thu", "tu_khoa": "Khóa khi kết thúc"}

func (m *MayChu) bangDiem(w http.ResponseWriter, r *http.Request) (any, error) {
	c, err := m.caTheo(r)
	if err != nil {
		return nil, err
	}
	if tt, _ := c.TrangThai(); tt != truong.DaCham {
		return nil, loi(400, "Chưa chấm bài.")
	}
	t := c.ThongTin()
	tr := excel.Trang{Ten: "Bảng điểm", Dau: []string{t.Ten, t.Mon + ". " + t.TenTruong}, TieuDe: []string{"SBD", "Họ và tên", "Ngày sinh", "Lớp", "Phòng", "Mã đề", "Điểm", "Cách nộp", "Số câu đã lưu", "Lần rời màn hình", "Cộng giờ (phút)"}, Rong: []float64{12, 28, 13, 8, 10, 9, 9, 18, 14, 16, 15}}
	for _, d := range c.DanhSach("") {
		var diem any = d.Diem
		nop := tenNop[d.NopKieu]
		if d.TrangThai == "vang" {
			diem, nop = "Vắng", "Vắng"
		}
		tr.Hang = append(tr.Hang, []any{d.SBD, d.HoTen, d.NgaySinh, d.Lop, d.Phong, d.MaDe, diem, nop, d.SoLuu, d.RoiManHinh, d.CongGio / 60000})
	}
	return tepTra{"BangDiem_" + tenTep(t.MaTruong) + ".xlsx", loaiXLSX, excel.Viet(tr)}, nil
}

func (m *MayChu) phieu(t goi.ThongTin, ts []ThiSinh) any {
	return map[string]any{"ten": t.Ten, "mon": t.Mon, "truong": t.TenTruong, "gio_du_kien": t.GioDuKien, "thoi_luong": t.ThoiLuong, "thi_sinh": ts}
}

// ---- Giám thị ----

func (m *MayChu) dangNhapGiamThi(w http.ResponseWriter, r *http.Request) (any, error) {
	c, err := m.caChoThi()
	if err != nil {
		return nil, err
	}
	var y struct{ Phong, Ma, Ten string }
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	k := "gt" + ipKhach(r)
	if !m.chanDo.duoc(k) {
		return nil, errThuNhieu
	}
	ky := c.ThongTin().KyThi
	if !slices.Contains(c.CacPhong(), y.Phong) || strings.TrimSpace(y.Ma) != m.maPhong(ky, y.Phong) {
		m.chanDo.sai(k)
		return nil, loi(400, "Mã phòng chưa đúng.")
	}
	if t := []rune(y.Ten); len(t) > 60 {
		y.Ten = string(t[:60])
	}
	m.datCookie(w, r, nguoiDung{Ky: ky, Phong: y.Phong, Ten: y.Ten})
	return nil, nil
}

// quyenPhong trả về ca và phòng mà người này được xem. Quản trị xem được mọi phòng.
func (m *MayChu) quyenPhong(r *http.Request) (*truong.Ca, nguoiDung, error) {
	n, ok := m.nguoi(r)
	if !ok {
		return nil, n, errDangNhap
	}
	c, err := m.caChoThi()
	if err != nil {
		return nil, n, err
	}
	if !n.QuanTri && n.Ky != c.ThongTin().KyThi {
		return nil, n, errDangNhap
	}
	return c, n, nil
}

func (m *MayChu) xemPhong(w http.ResponseWriter, r *http.Request) (any, error) {
	c, n, err := m.quyenPhong(r)
	if err != nil {
		return nil, err
	}
	p := n.Phong
	if n.QuanTri {
		p = r.URL.Query().Get("phong")
	}
	tt, bd := c.TrangThai()
	t := c.ThongTin()
	return map[string]any{"ten": t.Ten, "mon": t.Mon, "thoi_luong": t.ThoiLuong, "trang_thai": tt, "bat_dau": bd, "gio": m.gio(), "phong": p, "cac_phong": c.CacPhong(), "quan_tri": n.QuanTri, "em": c.DanhSach(p)}, nil
}

func (m *MayChu) lenhGiamThi(w http.ResponseWriter, r *http.Request) (any, error) {
	c, n, err := m.quyenPhong(r)
	if err != nil {
		return nil, err
	}
	var y struct {
		Lenh    string   `json:"lenh"`
		SBD     []string `json:"sbd"`
		CaPhong bool     `json:"ca_phong"`
		Phong   string   `json:"phong"`
		Phut    int      `json:"phut"`
		LyDo    string   `json:"ly_do"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if !n.QuanTri {
		y.Phong = n.Phong
	}
	if y.CaPhong {
		y.SBD = c.SBDTheoPhong(y.Phong)
	}
	for _, s := range y.SBD {
		if !n.QuanTri && c.PhongCua(s) != n.Phong {
			return nil, loi(403, "Em này không thuộc phòng của bạn.")
		}
	}
	if len(y.SBD) == 0 {
		return nil, loi(400, "Chưa chọn thí sinh nào.")
	}
	if len([]rune(y.LyDo)) > 200 {
		return nil, loi(400, "Lý do quá dài.")
	}
	ng := n.Nguoi()
	switch y.Lenh {
	case "cong_gio":
		if !n.QuanTri && (y.Phut < 1 || y.Phut > 60) {
			return nil, loi(400, "Giám thị cộng được từ 1 đến 60 phút mỗi lần.")
		}
		err = c.CongGio(y.SBD, y.Phut, ng, y.LyDo)
	case "cho_doi_may":
		err = c.ChoDoiMay(y.SBD, ng)
	case "mo_lai_bai":
		err = c.MoLaiBai(y.SBD[0], ng)
	case "thu_bai":
		err = c.ThuBai(y.SBD[0], ng)
	case "nhan_bai_muon":
		err = c.XuLyMuon(y.SBD[0], true, ng)
	case "bo_bai_muon":
		err = c.XuLyMuon(y.SBD[0], false, ng)
	default:
		err = errors.New("không có lệnh này")
	}
	if err != nil {
		return nil, loi(400, cauDay(err))
	}
	return nil, nil
}

func (m *MayChu) anh(w http.ResponseWriter, r *http.Request) (any, error) {
	c, n, err := m.quyenPhong(r)
	if err != nil {
		return nil, err
	}
	s := r.URL.Query().Get("sbd")
	if !n.QuanTri && c.PhongCua(s) != n.Phong {
		return nil, loi(403, "Em này không thuộc phòng của bạn.")
	}
	a := c.Anh(s)
	if len(a) == 0 {
		return nil, loi(404, "Không có ảnh.")
	}
	w.Header().Set("Content-Type", http.DetectContentType(a))
	w.Header().Set("Cache-Control", "private, max-age=600")
	w.Write(a)
	return daTra{}, nil
}
