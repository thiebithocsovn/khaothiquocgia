package maychu

import (
	"encoding/pem"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

const loaiXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// PhienBan là số bản hiện ở góc trang giáo viên, để biết máy đang chạy bản nào. Đặt khi chương trình khởi động.
var PhienBan string

func (m *MayChu) duongQuanLy(x *http.ServeMux) {
	x.Handle("GET /api/toi", ham(func(w http.ResponseWriter, r *http.Request) (any, error) {
		n, ok := m.nguoi(r)
		ch := m.CauHinh()
		k := map[string]any{"dang_nhap": ok, "vai": ch.Vai, "tai_cho": taiCho(r), "ma_hoa": r.TLS != nil || taiCho(r), "nhieu_truong": ch.NhieuTruong, "ten_he_thong": ch.TrangChu.TenTruong, "tt": m.tinhTrangNoi(r, ok)}
		if ok {
			// Đường dẫn tuyệt đối chỉ hiện cho quản trị trên chính máy tổ chức.
			if n.QuanTri() && taiCho(r) {
				k["thu_muc"] = m.thuMuc
			}
			k["quan_tri"], k["ten"], k["id"], k["ten_dang_nhap"], k["vai_tro"] = n.QuanTri(), n.Ten, n.ID, n.TaiKhoan.DangNhap, n.Vai
			k["phien_ban"], k["coi_may"], k["tong"] = PhienBan, ch.duocCoiMay(n, r), n.Tong != ""
			k["truong"], k["ten_truong"], k["ma_truong"], k["phai_xin"], k["cho"] = n.TaiKhoan.Truong, n.TH.Ten, n.TH.maHien(), n.phaiXin(), ch.viecCho(n)
			k["phai_doi"], k["don_vi"], k["cap_hoc"], k["chia_duoc"], k["de_moi"] = n.PhaiDoi, n.DonVi, n.CapHoc, n.chiaDuoc(), m.soDeMoi(n)
		}
		return k, nil
	}))
	x.Handle("GET /api/trang-chu", ham(func(w http.ResponseWriter, r *http.Request) (any, error) {
		w.Header().Set("Access-Control-Allow-Origin", "*") // trang học sinh trên GitHub cũng đọc tên trường và thông báo
		ch := m.CauHinh()
		return struct {
			TrangChu
			NhieuTruong bool `json:"nhieu_truong"`
		}{ch.TrangChu, ch.NhieuTruong}, nil
	}))
	x.Handle("POST /api/thiet-lap", ham(m.thietLap))
	x.Handle("POST /api/thiet-lap/chung", ham(m.thietLapChung))
	x.Handle("POST /api/xin-lai", ham(m.xinLai))
	x.Handle("GET /api/may-chu-nay", ham(m.mayNay))
	x.Handle("POST /api/may-chu-nay", ham(m.moTuongLua))
	x.Handle("GET /api/qt/may-chu", m.coiMay(m.xemMayChu))
	x.Handle("POST /api/qt/lenh", m.coiMay(m.lenhMayChu))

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
		loiTat("Vao phong thi", chinh+"/hoc-sinh")
	}
	if d := ch.MayDuPhong; d != nil && d.URL != "" {
		u := d.URL
		if ch.ChoHTTP || !ch.ChiHTTPS {
			u = d.URLHTTP
		}
		loiTat("Vao phong thi - may du phong", u+"/hoc-sinh")
	}
	p("echo.")
	p("echo Da cai xong. Bieu tuong \"Vao phong thi\" nam tren man hinh.")
	p("pause")
	return b.String()
}

// thietLap chọn vai trò và tạo tài khoản quản trị đầu tiên. Chỉ làm được ngay trên máy đang chạy chương trình.
func (m *MayChu) thietLap(w http.ResponseWriter, r *http.Request) (any, error) {
	if !taiCho(r) {
		return nil, loi(403, "Hãy thiết lập ngay trên máy đang chạy chương trình.")
	}
	var y struct {
		Vai      string `json:"vai"`
		Nhieu    bool   `json:"nhieu_truong"` // nhiều trường dùng chung máy chủ này
		HoTen    string `json:"ho_ten"`
		DangNhap string `json:"dang_nhap"`
		MatKhau  string `json:"mat_khau"`
		DiaChi   string `json:"dia_chi"`
		MaGhep   string `json:"ma_ghep"`
		TrangChu
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if m.CauHinh().Vai != "" {
		return nil, loi(400, "Máy này đã được thiết lập rồi.")
	}
	if y.Vai == VaiDuPhong {
		return map[string]string{"trang": "/giao-vien"}, m.ghepVaoMayChinh(y.DiaChi, y.MaGhep)
	}
	if !slices.Contains([]string{VaiTrungTam, VaiChinh, VaiTatCa}, y.Vai) {
		return nil, loi(400, "Chưa chọn vai trò của máy.")
	}
	tc, err := gonTrangChu(y.TrangChu)
	if err != nil {
		return nil, err
	}
	t, err := taoTaiKhoan(y.HoTen, "", y.DangNhap)
	if err != nil {
		return nil, err
	}
	if err := kiemMatKhau(y.MatKhau); err != nil {
		return nil, err
	}
	t.Vai, t.TrangThai, t.MatKhau = QuanTri, HoatDong, m.bamMatKhau(y.MatKhau)
	if err := func() error {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.ch.Vai != "" {
			return loi(400, "Máy này đã được thiết lập rồi.")
		}
		if m.nhap.dangChay() {
			return loi(409, "Đang chuyển dữ liệu cũ sang. Xong thì đăng nhập bằng tài khoản cũ, không phải tạo tài khoản mới.")
		}
		m.ch.Vai, m.ch.TaiKhoan, m.ch.TrangChu = y.Vai, []TaiKhoan{t}, tc
		m.ch.Ban, m.ch.NhieuTruong, m.ch.Truong = banCauHinh, y.Nhieu && y.Vai == VaiTatCa, nil
		if !m.ch.NhieuTruong {
			m.motTruong()
			t = m.ch.TaiKhoan[0]
		}
		err := m.khoiDongVai()
		if err == nil {
			err = m.luuCH()
		}
		if err != nil {
			m.ch.Vai, m.ch.TaiKhoan, m.ch.Truong = "", nil, nil
		}
		return err
	}(); err != nil {
		return nil, err
	}
	m.ghiQT(nguoiDung{TaiKhoan: t}, "", "thiet_lap", y.Vai)
	m.datCookie(w, r, nguoiDung{TaiKhoan: t})
	return map[string]string{"trang": "/giao-vien"}, nil
}

func gonTrangChu(t TrangChu) (TrangChu, error) {
	t.TenTruong = strings.Join(strings.Fields(t.TenTruong), " ")
	t.HoTro = strings.Join(strings.Fields(t.HoTro), " ")
	t.ThongBao = strings.TrimSpace(strings.ReplaceAll(t.ThongBao, "\r\n", "\n"))
	for _, x := range []struct {
		ten, s string
		dai    int
	}{{"Tên trường", t.TenTruong, 80}, {"Dòng hỗ trợ", t.HoTro, 100}, {"Thông báo", t.ThongBao, 1000}} {
		if len([]rune(x.s)) > x.dai {
			return t, loi(400, fmt.Sprintf("%s dài quá %d ký tự.", x.ten, x.dai))
		}
	}
	return t, nil
}

func (m *MayChu) xemMayChu(_ nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	k := map[string]any{"dia_chi": m.DiaChiThi(), "internet": m.duongVao()}
	m.mu.RLock()
	defer m.mu.RUnlock()
	ch := m.ch
	k["vai"], k["cho_http"], k["nhiem_ky"], k["bi_thay_the"], k["nhip_ms"], k["trang_chu"] = ch.Vai, ch.ChoHTTP, ch.NhiemKy, ch.BiThayThe, m.nhip.Load(), ch.TrangChu
	k["chi_https"], k["nhieu_truong"] = ch.ChiHTTPS, ch.NhieuTruong
	if len(m.ip) > 0 {
		k["dia_chi_gv"] = "https://" + m.ip[0].String() + congChu(m.congHTTPS, 443)
		k["dia_chi_cai"] = "http://" + m.ip[0].String() + congChu(m.congHTTP, 80)
	}
	em := 0
	for _, c := range m.ca {
		em += c.SoPhien()
	}
	k["so_phien"], k["so_ca"], k["ca_hong"] = em, len(m.ch.Ca), m.caHong
	if ch.Vai == VaiDuPhong {
		k["dong_bo"] = m.dongBo
	} else if ch.MayDuPhong != nil {
		tre := int64(0)
		for ky, c := range m.ca {
			if v, co := m.duPhongRev[ky]; co {
				tre += c.Rev() - v
			} else {
				tre++
			}
		}
		k["du_phong"] = map[string]any{"url": ch.MayDuPhong.URL, "thay_truoc": int64(time.Since(m.duPhongThay).Seconds()), "da_thay": !m.duPhongThay.IsZero(), "con_thieu": tre}
	}
	return k, nil
}

func (m *MayChu) lenhMayChu(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		Lenh   string `json:"lenh"`
		Bat    bool   `json:"bat"`
		DiaChi string `json:"dia_chi"`
		TrangChu
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if y.Lenh == "nhieu_truong" && !n.QuanTri() {
		return nil, loi(403, "Việc này chỉ quản trị hệ thống làm được.")
	}
	v, err := m.lamLenhMayChu(y.Lenh, y.Bat, y.DiaChi, y.TrangChu)
	if err == nil {
		ct := y.DiaChi
		if slices.Contains([]string{"cho_http", "chi_https", "nhieu_truong", "internet_tam"}, y.Lenh) {
			ct = map[bool]string{true: "bật", false: "tắt"}[y.Bat]
		}
		m.ghiQT(n, "", "mc_"+y.Lenh, ct)
	}
	return v, err
}

func (m *MayChu) lamLenhMayChu(lenh string, bat bool, diaChi string, tc TrangChu) (any, error) {
	dat := func(f func(ch *CauHinh) error) error { return m.suaChung(f) }
	switch lenh {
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
	case "trang_chu":
		tc, err := gonTrangChu(tc)
		if err != nil {
			return nil, err
		}
		return nil, dat(func(ch *CauHinh) error {
			ch.TrangChu = tc
			if !ch.NhieuTruong && len(ch.Truong) == 1 && len([]rune(tc.TenTruong)) >= 3 {
				ch.Truong[0].Ten = tc.TenTruong
			}
			return nil
		})
	case "cho_http":
		return nil, dat(func(ch *CauHinh) error { ch.ChoHTTP = bat; return nil })
	case "chi_https":
		return nil, dat(func(ch *CauHinh) error { ch.ChiHTTPS = bat; return nil })
	case "nhieu_truong":
		return nil, dat(func(ch *CauHinh) error {
			if ch.Vai != VaiTatCa && bat {
				return loi(400, "Chỉ máy chủ vừa soạn đề vừa tổ chức thi mới dùng chung cho nhiều trường được.")
			}
			if !bat && len(ch.Truong) > 1 {
				return loi(400, "Đã có nhiều trường dùng máy chủ này nên không tắt được. Trường nào không dùng nữa thì khóa.")
			}
			ch.NhieuTruong = bat
			return nil
		})
	case "dia_chi_ngoai":
		ten := gonTenMien(diaChi)
		if ten != "" && !tenMien.MatchString(ten) {
			return nil, loi(400, "Địa chỉ Internet phải là một tên miền, ví dụ thi.truongcuatoi.edu.vn.")
		}
		return nil, dat(func(ch *CauHinh) error { ch.DiaChiNgoai = ten; return nil })
	case "internet_tam":
		if !bat {
			m.ham.tat()
			return nil, nil
		}
		m.mu.RLock()
		cong := m.congHTTP
		m.mu.RUnlock()
		if err := m.ham.bat(cong); err != nil {
			return nil, loi(400, cauDay(err))
		}
		return nil, nil
	}
	return nil, loi(400, "Không có lệnh này.")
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
