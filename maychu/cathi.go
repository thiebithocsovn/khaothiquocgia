package maychu

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

/*
Mỗi ca thi có một mã 6 chữ số. Học sinh gõ mã đó để vào đúng ca, nên nhiều giáo viên tổ chức thi
cùng lúc trên một máy chủ mà không đụng nhau. Giáo viên chỉ thấy và chỉ điều khiển ca của mình;
quản trị thấy mọi ca. Người khác coi thi hộ một phòng bằng mã ca và mã phòng.
*/

// datTheCa ghi phần quản lý của một ca, sinh mã vào thi nếu chưa có. Cần giữ m.mu; chưa ghi xuống đĩa.
func (m *MayChu) datTheCa(ky string, t TheCa) TheCa {
	ds := maps.Clone(m.ch.Ca)
	if ds == nil {
		ds = map[string]TheCa{}
	}
	if t.Ma == "" {
		t.Ma = ds[ky].Ma
	}
	for t.Ma == "" {
		s := matma.ChuSo(6)
		trung := s[0] == '0'
		for k, x := range ds {
			trung = trung || k != ky && x.Ma == s
		}
		if !trung {
			t.Ma = s
		}
	}
	ds[ky] = t
	m.ch.Ca = ds
	return t
}

func (m *MayChu) boTheCa(ky string) {
	ds := maps.Clone(m.ch.Ca)
	delete(ds, ky)
	m.ch.Ca = ds
}

// nhanBai trả lỗi 503 kèm lý do khi máy này không được nhận bài.
func (m *MayChu) nhanBai() error {
	ch := m.CauHinh()
	l := loiHTTP{ma: 503, them: map[string]any{"nhiem_ky": ch.NhiemKy}}
	switch {
	case ch.Vai == VaiDuPhong:
		l.loi, l.them["ly_do"] = "Đây là máy dự phòng, chưa nhận bài.", "du_phong"
	case ch.BiThayThe:
		l.loi, l.them["ly_do"] = "Máy dự phòng đã tiếp quản máy này.", "bi_thay_the"
	case ch.Vai != VaiChinh && ch.Vai != VaiTatCa:
		l.loi, l.them["ly_do"] = "Máy này không tổ chức thi.", "khong_thi"
	default:
		return nil
	}
	return l
}

func (m *MayChu) caTen(ky string) (*truong.Ca, TheCa, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if c := m.ca[ky]; c != nil {
		return c, m.ch.Ca[ky], nil
	}
	return nil, TheCa{}, loi(404, "Không có ca thi này.")
}

// caTheoMa tìm ca theo mã 6 chữ số mà học sinh gõ.
func (m *MayChu) caTheoMa(ma string) (ky string, c *truong.Ca, t TheCa, co bool) {
	ma = chiSo(ma)
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(ma) != 6 {
		return
	}
	for ky, t := range m.ch.Ca {
		if t.Ma == ma && m.ca[ky] != nil {
			return ky, m.ca[ky], t, true
		}
	}
	return
}

// caCuaToi trả về ca mà người này được điều khiển: chủ ca hoặc quản trị.
func (m *MayChu) caCuaToi(n nguoiDung, ky string) (*truong.Ca, TheCa, error) {
	c, t, err := m.caTen(ky)
	if err == nil && !n.QuanTri() && t.Chu != n.ID {
		return nil, t, loi(403, "Ca thi này của giáo viên khác.")
	}
	return c, t, err
}

func (m *MayChu) duongCaThi(x *http.ServeMux) {
	ca := func(duong string, f func(n nguoiDung, ky string, c *truong.Ca, t TheCa, w http.ResponseWriter, r *http.Request) (any, error)) {
		x.Handle(duong, m.gv(func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
			ky := r.PathValue("ky")
			c, t, err := m.caCuaToi(n, ky)
			if err != nil {
				return nil, err
			}
			v, err := f(n, ky, c, t, w, r)
			if err != nil {
				var l loiHTTP
				if !errors.As(err, &l) {
					err = loi(400, cauDay(err))
				}
			}
			return v, err
		}))
	}
	x.Handle("GET /api/gv/viec", m.gv(m.danhSachViec))
	x.Handle("POST /api/ca/nap-goi", m.gv(m.napGoi))
	ca("GET /api/ca/{ky}", m.xemCa)
	ca("POST /api/ca/{ky}/lenh", m.lenhCa)
	ca("GET /api/ca/{ky}/ket-qua", func(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		tt, _ := c.TrangThai()
		return map[string]any{"thong_tin": c.ThongTin(), "trang_thai": tt, "bai": c.DanhSach("")}, nil
	})
	ca("GET /api/ca/{ky}/file-ket-qua", func(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		b, err := c.XuatKetQua()
		return tepTra{fmt.Sprintf("KetQua_%s_%s.ketqua", tenTep(c.ThongTin().MaTruong), c.ThongTin().KyThi), "application/octet-stream", b}, err
	})
	ca("GET /api/ca/{ky}/bang-diem.xlsx", m.bangDiem)
	ca("GET /api/ca/{ky}/nhat-ky", func(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		return c.NhatKy(500), nil
	})
	ca("GET /api/ca/{ky}/phieu", func(_ nguoiDung, _ string, c *truong.Ca, t TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		return m.phieu(c.ThongTin(), c.Phieu(), t), nil
	})

	x.Handle("POST /api/gt/vao", m.gv(m.vaoCoiThi))
	x.Handle("GET /api/gt/{ky}/phong", m.gv(m.xemPhong))
	x.Handle("POST /api/gt/{ky}/lenh", m.gv(m.lenhGiamThi))
	x.Handle("GET /api/gt/{ky}/anh", m.gv(m.anh))
}

type tomTatCa struct {
	Ma        string `json:"ma"`
	TrangThai string `json:"trang_thai"`
	BatDau    int64  `json:"bat_dau"`
	SoEm      int    `json:"so_em"`
	DaVao     int    `json:"da_vao"`
	DaNop     int    `json:"da_nop"`
}

type viecCuaToi struct {
	ID        string    `json:"id"`
	Ten       string    `json:"ten"`
	Mon       string    `json:"mon"`
	GioDuKien time.Time `json:"gio_du_kien"`
	ThoiLuong int64     `json:"thoi_luong"`
	SoEm      int       `json:"so_em"`
	ChuTen    string    `json:"chu_ten,omitempty"` // chỉ có khi quản trị xem ca của người khác
	Soan      any       `json:"soan,omitempty"`
	Ca        *tomTatCa `json:"ca,omitempty"`
}

// danhSachViec gộp kỳ thi đang soạn và ca thi trên máy này thành một danh sách.
func (m *MayChu) danhSachViec(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	ch := m.CauHinh()
	ten := map[string]string{}
	for _, t := range ch.TaiKhoan {
		if t.ID != n.ID {
			ten[t.ID] = t.Ten
		}
	}
	m.mu.RLock()
	tt, cas := m.tt, maps.Clone(m.ca)
	m.mu.RUnlock()
	ds, theo := []*viecCuaToi{}, map[string]*viecCuaToi{}
	if tt != nil {
		chu := n.ID
		if n.QuanTri() {
			chu = ""
		}
		ks, err := tt.CacKy(chu)
		if err != nil {
			return nil, err
		}
		for _, k := range ks {
			v := &viecCuaToi{ID: k.ID, Ten: k.Ten, Mon: k.Mon, GioDuKien: k.GioDuKien, ThoiLuong: k.ThoiLuong, SoEm: k.SoEm, ChuTen: ten[k.Chu], Soan: map[string]any{"da_tron": k.DaTron, "so_cau": k.SoCau, "so_truong": k.SoTruong, "da_nhap": k.DaNhap}}
			ds = append(ds, v)
			theo[k.ID] = v
		}
	}
	rieng := []*viecCuaToi{}
	for ky, c := range cas {
		the := ch.Ca[ky]
		if !n.QuanTri() && the.Chu != n.ID {
			continue
		}
		s, bd := c.TrangThai()
		h := c.TongHop()
		v := theo[ky]
		if v == nil {
			t := c.ThongTin()
			v = &viecCuaToi{ID: ky, Ten: t.Ten, Mon: t.Mon, GioDuKien: t.GioDuKien, ThoiLuong: t.ThoiLuong, ChuTen: ten[the.Chu]}
			rieng = append(rieng, v)
		}
		v.SoEm = h.SoEm
		v.Ca = &tomTatCa{the.Ma, s, bd, h.SoEm, h.DaVao, h.DaNop}
	}
	slices.SortFunc(rieng, func(a, b *viecCuaToi) int {
		return cmp.Or(b.GioDuKien.Compare(a.GioDuKien), strings.Compare(a.ID, b.ID))
	})
	return map[string]any{"ds": append(rieng, ds...), "gio": m.gio()}, nil
}

func (m *MayChu) xemCa(n nguoiDung, ky string, c *truong.Ca, t TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
	ch := m.CauHinh()
	s, bd := c.TrangThai()
	h := c.TongHop()
	type phong struct {
		*truong.PhongThi
		Ma string `json:"ma"`
	}
	ps := []phong{}
	for _, p := range h.Phong {
		ps = append(ps, phong{p, m.maPhong(ky, p.Ten)})
	}
	return map[string]any{
		"id": ky, "thong_tin": c.ThongTin(), "trang_thai": s, "bat_dau": bd, "gio": m.gio(), "ma": t.Ma, "can_ma_rieng": t.CanMaRieng,
		"tu_mo": t.MoDe != "", "so_em": h.SoEm, "da_vao": h.DaVao, "da_nop": h.DaNop, "thieu_lop": c.SoEmThieuLop(),
		"phong": ps, "bai_muon": h.BaiMuon, "xin_doi_may": h.XinDoiMay, "con_dang_lam": c.ConDangLam(),
		"dia_chi": m.DiaChiThi(), "bi_thay_the": ch.BiThayThe,
	}, nil
}

// napCa đưa một gói đề đã mở vỏ vào máy này thành ca thi. the giữ mã vào thi cũ nếu có.
func (m *MayChu) napCa(g *goi.Goi, the TheCa) (TheCa, error) {
	if !tenKy.MatchString(g.KyThi) {
		return the, loi(400, "Gói đề không hợp lệ.")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.laTruong() || m.ch.BiThayThe {
		return the, loi(400, "Chỉ mở ca thi trên máy chính. Máy dự phòng tự nhận bản sao.")
	}
	if cu := m.ca[g.KyThi]; cu != nil {
		if tt, _ := cu.TrangThai(); tt != truong.Cho {
			return the, loi(400, "Ca thi này đã nạp và đã bắt đầu, không nạp đè được.")
		}
		cu.Dong()
		delete(m.ca, g.KyThi)
		truong.XoaFileCa(m.tepCa(g.KyThi))
	}
	if err := truong.TaoCa(m.tepCa(g.KyThi), g); err != nil {
		return the, err
	}
	c, err := truong.MoCa(m.tepCa(g.KyThi), m.gio)
	if err != nil {
		return the, err
	}
	c.DatNhip(m.nhip.Load())
	m.ca[g.KyThi] = c
	the.CanMaRieng = the.CanMaRieng || m.ch.Ca[g.KyThi].CanMaRieng
	the = m.datTheCa(g.KyThi, the)
	m.ch.DaXoa = slices.DeleteFunc(slices.Clone(m.ch.DaXoa), func(s string) bool { return s == g.KyThi })
	return the, m.luuCH()
}

// napGoi nhận gói đề từ trung tâm khác gửi tới. Người nạp là chủ ca.
func (m *MayChu) napGoi(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	fs, err := docTep(w, r, "file", 1<<30)
	if err != nil {
		return nil, err
	}
	g, err := goi.Mo(fs[0], r.FormValue("ma"))
	if err != nil {
		return nil, loi(400, cauDay(err))
	}
	if _, t, err := m.caTen(g.KyThi); err == nil && !n.QuanTri() && t.Chu != n.ID {
		return nil, loi(403, "Ca thi này đã được giáo viên khác nạp.")
	}
	the, err := m.napCa(g, TheCa{Chu: n.ID})
	if err != nil {
		return nil, err
	}
	return map[string]any{"ky_thi": g.KyThi, "ten": g.Ten, "so_em": len(g.ThiSinh), "ma": the.Ma}, nil
}

// xoaCa bỏ ca khỏi máy này và máy dự phòng. giuMa: để dành mã vào thi cho lần mở lại.
func (m *MayChu) xoaCa(ky string, giuMa bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.ca[ky]
	if c == nil {
		return loi(404, "Không có ca thi này.")
	}
	tt, _ := c.TrangThai()
	if tt == truong.DangThi {
		return loi(400, "Ca thi đang diễn ra. Kết thúc ca thi trước.")
	}
	if giuMa && tt != truong.Cho {
		return loi(400, "Ca thi đã diễn ra, không đóng để sửa đề được nữa.")
	}
	c.Dong()
	delete(m.ca, ky)
	truong.XoaFileCa(m.tepCa(ky))
	m.ch.DaXoa = append(slices.Clone(m.ch.DaXoa), ky)
	if !giuMa {
		m.boTheCa(ky)
	}
	return m.luuCH()
}

func (m *MayChu) lenhCa(n nguoiDung, ky string, c *truong.Ca, t TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		Lenh string `json:"lenh"`
		Ma   string `json:"ma"`
		Ep   bool   `json:"ep"`
		Bat  bool   `json:"bat"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if err := m.nhanBai(); err != nil {
		return nil, loi(409, err.Error()+" Làm việc này trên máy đang nhận bài.")
	}
	if y.Ma == "" { // đề soạn ngay trên máy này thì giáo viên không phải gõ mã mở
		switch y.Lenh {
		case "mo_de":
			y.Ma = t.MoDe
		case "mo_dap_an":
			y.Ma = t.DapAn
		}
	}
	switch y.Lenh {
	case "mo_de":
		return nil, c.MoDe(y.Ma, n.Ten)
	case "ket_thuc":
		return nil, c.KetThuc(y.Ep, n.Ten)
	case "mo_dap_an":
		if err := c.MoDapAn(y.Ma, n.Ten); err != nil {
			return nil, err
		}
		m.gopKetQua(ky, c)
		return nil, nil
	case "dong":
		return nil, m.xoaCa(ky, true)
	case "xoa":
		return nil, m.xoaCa(ky, false)
	case "can_ma_rieng":
		m.mu.Lock()
		defer m.mu.Unlock()
		t = m.ch.Ca[ky]
		t.CanMaRieng = y.Bat
		m.datTheCa(ky, t)
		return nil, m.luuCH()
	case "doi_ma":
		m.mu.Lock()
		defer m.mu.Unlock()
		t = m.ch.Ca[ky]
		m.boTheCa(ky)
		t.Ma = ""
		return map[string]string{"ma": m.datTheCa(ky, t).Ma}, m.luuCH()
	}
	return nil, errors.New("không có lệnh này")
}

// gopKetQua chép kết quả sang phần soạn đề khi cả hai ở cùng máy, để có thống kê theo câu.
func (m *MayChu) gopKetQua(ky string, c *truong.Ca) {
	m.mu.RLock()
	tt := m.tt
	m.mu.RUnlock()
	if tt == nil {
		return
	}
	if _, err := tt.Chu(ky); err != nil {
		return // gói từ nơi khác gửi tới
	}
	b, err := c.XuatKetQua()
	if err == nil {
		_, err = tt.NhapKetQua(ky, b)
	}
	if err != nil {
		log.Printf("Chưa gộp được kết quả ca %s: %v", ky, err)
	}
}

var tenNop = map[string]string{"tu_nop": "Tự nộp", "het_gio": "Hết giờ", "giam_thi": "Giám thị thu", "tu_khoa": "Khóa khi kết thúc"}

func (m *MayChu) bangDiem(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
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
	return tepTra{"BangDiem_" + t.KyThi + ".xlsx", loaiXLSX, excel.Viet(tr)}, nil
}

func (m *MayChu) phieu(t goi.ThongTin, ts []ThiSinh, the TheCa) any {
	if !the.CanMaRieng {
		for i := range ts {
			ts[i].MaRieng = ""
		}
	}
	return map[string]any{"ten": t.Ten, "mon": t.Mon, "truong": t.TenTruong, "gio_du_kien": t.GioDuKien, "thoi_luong": t.ThoiLuong, "thi_sinh": ts, "ma_ca": the.Ma}
}

// ---- Coi thi ----

// vaoCoiThi cho một giáo viên khác coi hộ một phòng, bằng mã ca và mã phòng do chủ ca đưa.
func (m *MayChu) vaoCoiThi(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		MaCa    string `json:"ma_ca"`
		MaPhong string `json:"ma_phong"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	k := "gt" + n.ID
	if !m.chanDo.duoc(k, 8) {
		return nil, errThuNhieu
	}
	if ky, c, _, co := m.caTheoMa(y.MaCa); co {
		for _, p := range c.CacPhong() {
			if m.maPhong(ky, p) == chiSo(y.MaPhong) {
				n.Ky, n.Phong = ky, p
				m.datCookie(w, r, n)
				return map[string]string{"ky": ky, "phong": p}, nil
			}
		}
	}
	m.chanDo.sai(k)
	return nil, loi(400, "Mã ca thi hoặc mã phòng chưa đúng.")
}

// quyenPhong trả về ca và phòng người này được coi. Phòng trống nghĩa là mọi phòng.
func (m *MayChu) quyenPhong(n nguoiDung, ky string) (*truong.Ca, string, error) {
	c, t, err := m.caTen(ky)
	if err != nil {
		return nil, "", err
	}
	if n.QuanTri() || t.Chu == n.ID {
		return c, "", nil
	}
	if n.Ky == ky && n.Phong != "" {
		return c, n.Phong, nil
	}
	return nil, "", loi(403, "Ca thi này của giáo viên khác. Muốn coi hộ thì nhập mã ca và mã phòng.")
}

func (m *MayChu) xemPhong(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	c, p, err := m.quyenPhong(n, r.PathValue("ky"))
	if err != nil {
		return nil, err
	}
	moi := p == ""
	if moi {
		p = r.URL.Query().Get("phong")
	}
	tt, bd := c.TrangThai()
	t := c.ThongTin()
	return map[string]any{"ten": t.Ten, "mon": t.Mon, "thoi_luong": t.ThoiLuong, "trang_thai": tt, "bat_dau": bd, "gio": m.gio(), "phong": p, "cac_phong": c.CacPhong(), "moi_phong": moi, "em": c.DanhSach(p)}, nil
}

func (m *MayChu) lenhGiamThi(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	c, phong, err := m.quyenPhong(n, r.PathValue("ky"))
	if err != nil {
		return nil, err
	}
	if err := m.nhanBai(); err != nil {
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
	if phong != "" {
		y.Phong = phong
	}
	if y.CaPhong {
		y.SBD = c.SBDTheoPhong(y.Phong)
	}
	for _, s := range y.SBD {
		if phong != "" && c.PhongCua(s) != phong {
			return nil, loi(403, "Em này không thuộc phòng bạn đang coi.")
		}
	}
	if len(y.SBD) == 0 {
		return nil, loi(400, "Chưa chọn thí sinh nào.")
	}
	if len([]rune(y.LyDo)) > 200 {
		return nil, loi(400, "Lý do quá dài.")
	}
	ng := n.Ten
	switch y.Lenh {
	case "cong_gio":
		if phong != "" && (y.Phut < 1 || y.Phut > 60) {
			return nil, loi(400, "Người coi thi hộ cộng được từ 1 đến 60 phút mỗi lần.")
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

func (m *MayChu) anh(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	c, phong, err := m.quyenPhong(n, r.PathValue("ky"))
	if err != nil {
		return nil, err
	}
	s := r.URL.Query().Get("sbd")
	if phong != "" && c.PhongCua(s) != phong {
		return nil, loi(403, "Em này không thuộc phòng bạn đang coi.")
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
