package maychu

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"slices"
	"strconv"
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
cùng lúc trên một máy chủ mà không đụng nhau. Giáo viên chỉ thấy và chỉ điều khiển ca của mình; quản trị
trường thấy ca của trường mình; quản trị hệ thống thấy mọi ca. Người khác coi thi hộ một phòng bằng mã ca và mã phòng.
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
	c, t := m.ca[ky], m.ch.Ca[ky]
	m.mu.RUnlock()
	if c == nil && t.Cat != nil {
		var err error
		if c, err = m.moLaiCa(ky); err != nil {
			return nil, t, fmt.Errorf("không mở lại được kỳ thi đã cất: %w", err)
		}
	}
	if c == nil {
		return nil, TheCa{}, loi(404, "Không có kỳ thi này.")
	}
	m.dungLuc.Store(ky, time.Now())
	return c, t, nil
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

// caCuaToi trả về ca mà người này được trông coi: chủ ca, người được giao, hoặc quản trị.
func (m *MayChu) caCuaToi(n nguoiDung, ky string) (*truong.Ca, TheCa, error) {
	ch := m.CauHinh()
	if t, co := ch.Ca[ky]; co && !ch.dieuHanh(n, t) { // kiểm quyền trước khi mở file của ca đã cất
		return nil, t, loi(403, "Kỳ thi này của giáo viên khác.")
	}
	return m.caTen(ky)
}

func (m *MayChu) duongCaThi(x *http.ServeMux) {
	ca := func(duong string, f hamCa) {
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
	m.duongCham(ca)
	x.Handle("GET /api/gv/viec", m.gv(m.danhSachViec))
	x.Handle("POST /api/ca/nap-goi", m.gv(m.napGoi))
	ca("GET /api/ca/{ky}", m.xemCa)
	ca("POST /api/ca/{ky}/lenh", m.lenhCa)
	ca("GET /api/ca/{ky}/ket-qua", func(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		tt, _ := c.TrangThai()
		return map[string]any{"thong_tin": c.ThongTin(), "trang_thai": tt, "bai": c.DanhSach(""), "co_cham_tay": c.CoCauChamTay()}, nil
	})
	ca("GET /api/ca/{ky}/file-ket-qua", func(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		b, err := c.XuatKetQua()
		return tepTra{fmt.Sprintf("KetQua_%s_%s.ketqua", tenTep(c.ThongTin().MaTruong), c.ThongTin().KyThi), "application/octet-stream", b}, err
	})
	ca("GET /api/ca/{ky}/bang-diem.xlsx", m.bangDiem)
	ca("POST /api/ca/{ky}/mo-thu-muc", m.moThuMucCa)
	ca("GET /api/ca/{ky}/nhat-ky", func(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		return c.NhatKy(500), nil
	})
	ca("GET /api/ca/{ky}/phieu", func(_ nguoiDung, _ string, c *truong.Ca, t TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		ch := m.CauHinh()
		return m.phieu(c.ThongTin(), c.Phieu(), t, ch.tenTruongCua(t, c.ThongTin().TenTruong)), nil
	})

	x.Handle("POST /api/gt/vao", m.gv(m.vaoCoiThi))
	x.Handle("GET /api/gt/{ky}/phong", m.gv(m.xemPhong))
	x.Handle("POST /api/gt/{ky}/lenh", m.gv(m.lenhGiamThi))
	x.Handle("GET /api/gt/{ky}/anh", m.gv(m.anh))
}

type tomTatCa struct {
	Ma        string   `json:"ma"`
	TrangThai string   `json:"trang_thai"`
	BatDau    int64    `json:"bat_dau"`
	SoEm      int      `json:"so_em"`
	DaVao     int      `json:"da_vao"`
	DaNop     int      `json:"da_nop"`
	Ky        []string `json:"ky"`            // các ca của việc này; đề chung thì mỗi trường một ca
	Lop       []string `json:"lop,omitempty"` // một đề nhiều lớp: các lớp đã mở ca
}

type viecCuaToi struct {
	ID        string      `json:"id"`
	Ten       string      `json:"ten"`
	Mon       string      `json:"mon"`
	GioDuKien time.Time   `json:"gio_du_kien"`
	ThoiLuong int64       `json:"thoi_luong"`
	SoEm      int         `json:"so_em"`
	Chu       string      `json:"chu"`
	ChuTen    string      `json:"chu_ten,omitempty"` // chỉ có khi xem ca của người khác
	Truong    string      `json:"truong,omitempty"`
	TenTruong string      `json:"ten_truong,omitempty"`
	Soan      any         `json:"soan,omitempty"`
	Duyet     *PhieuDuyet `json:"duyet,omitempty"`
	Ca        *tomTatCa   `json:"ca,omitempty"`
}

// uuTien xếp trạng thái cần để ý nhất lên đầu, khi một đề có nhiều ca.
var uuTien = map[string]int{truong.DangThi: 0, truong.Cho: 1, truong.KetThuc: 2, truong.DaCham: 3}

// danhSachViec gộp kỳ thi đang soạn và ca thi trên máy này thành một danh sách, mới nhất trước.
func (m *MayChu) danhSachViec(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	toiDa := 400
	if r.URL.Query().Has("het") {
		toiDa = 20_000
	}
	ch := m.CauHinh()
	loc := r.URL.Query().Get("truong")
	ten, cua, trong := map[string]string{}, map[string]string{}, []string{}
	for i := range ch.TaiKhoan {
		t := &ch.TaiKhoan[i]
		if t.ID != n.ID {
			ten[t.ID] = t.Ten
		}
		cua[t.ID] = t.Truong
		if t.ID == n.ID || n.quanLyTruong(t.Truong) && (loc == "" || loc == t.Truong) {
			trong = append(trong, t.ID)
		}
	}
	tenTruong := map[string]string{}
	for _, t := range ch.Truong {
		tenTruong[t.ID] = t.Ten
	}
	m.mu.RLock()
	tt := m.tt
	m.mu.RUnlock()
	ds, theo := []*viecCuaToi{}, map[string]*viecCuaToi{}
	if tt != nil {
		if n.QuanTri() && loc == "" {
			trong = nil // mọi kỳ thi, kể cả kỳ thi cũ không có chủ
		}
		ks, err := tt.CacKy(trong)
		if err != nil {
			return nil, err
		}
		for _, k := range ks {
			v := &viecCuaToi{ID: k.ID, Ten: k.Ten, Mon: k.Mon, GioDuKien: k.GioDuKien, ThoiLuong: k.ThoiLuong, SoEm: k.SoEm, Chu: k.Chu, ChuTen: ten[k.Chu], Truong: cua[k.Chu], TenTruong: tenTruong[cua[k.Chu]],
				Soan: map[string]any{"da_tron": k.DaTron, "so_cau": k.SoCau, "so_truong": k.SoTruong, "da_nhap": k.DaNhap, "so_lop": k.SoLop}}
			if p, co := ch.Duyet[k.ID]; co {
				v.Duyet = &p
			}
			ds = append(ds, v)
			theo[k.ID] = v
		}
	}
	// Đếm từng ca đang mở, kể cả khi nhiều trường dùng chung một đề và
	// danh sách bên dưới bị giới hạn số dòng.
	dangMo := map[string]int{"so_ca": 0, "so_em": 0, "da_vao": 0, "da_nop": 0}
	for _, x := range m.cacCa(func(_ string, t TheCa) bool { return ch.dieuHanh(n, t) && (loc == "" || ch.truongCuaCa(t) == loc) }) {
		if x.TrangThai == truong.Cho || x.TrangThai == truong.DangThi {
			dangMo["so_ca"]++
			dangMo["so_em"] += x.SoEm
			dangMo["da_vao"] += x.DaVao
			dangMo["da_nop"] += x.DaNop
		}
		goc := x.Ky
		if x.Goc != "" {
			goc = x.Goc
		}
		v := theo[goc]
		if v == nil {
			v = &viecCuaToi{ID: x.Ky, Ten: x.Ten, Mon: x.Mon, GioDuKien: x.GioDuKien, ThoiLuong: x.ThoiLuong, SoEm: x.SoEm, Chu: x.Chu, ChuTen: ten[x.Chu], Truong: x.Truong, TenTruong: x.TenTruong}
			ds = append(ds, v)
		}
		if x.GioDuKien.After(v.GioDuKien) { // đề cũ vừa mở cho lớp khác: xếp theo giờ của ca mới nhất
			v.GioDuKien = x.GioDuKien
		}
		if v.Ca == nil {
			v.Ca = &tomTatCa{Ma: x.Ma, TrangThai: x.TrangThai, BatDau: x.BatDau}
		} else {
			v.Ca.Ma = ""
			if uuTien[x.TrangThai] < uuTien[v.Ca.TrangThai] {
				v.Ca.TrangThai, v.Ca.BatDau = x.TrangThai, x.BatDau
			}
		}
		v.Ca.Ky = append(v.Ca.Ky, x.Ky)
		v.Ca.Lop = append(v.Ca.Lop, x.CacLop...)
		v.Ca.SoEm += x.SoEm
		v.Ca.DaVao += x.DaVao
		v.Ca.DaNop += x.DaNop
	}
	slices.SortStableFunc(ds, func(a, b *viecCuaToi) int {
		return cmp.Or(b.GioDuKien.Compare(a.GioDuKien), strings.Compare(a.ID, b.ID))
	})
	for _, v := range ds {
		if v.Ca != nil {
			slices.Sort(v.Ca.Ky)
			slices.Sort(v.Ca.Lop)
		}
	}
	con := max(0, len(ds)-toiDa)
	return map[string]any{"dang_mo": dangMo, "ds": ds[:len(ds)-con], "con": con, "gio": m.gio()}, nil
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
	chu := ch.laChuDe(n, t.Chu)
	tr := ch.truongCuaCa(t)
	quyen := map[string]bool{"bat_dau": chu || t.TuBatDau, "chu": chu, "giao": t.deChung() && n.quanLyTruong(tr)}
	var gv []map[string]string
	phuTrach := ""
	for i := range ch.TaiKhoan {
		x := &ch.TaiKhoan[i]
		if x.ID == t.PhuTrach {
			phuTrach = x.Ten
		}
		if quyen["giao"] && x.Truong == tr && x.TrangThai == HoatDong {
			gv = append(gv, map[string]string{"id": x.ID, "ten": x.Ten})
		}
	}
	ngoai := m.diaChiInternet()
	dc := m.DiaChiThi()
	if ngoai != "" && quaInternet(r) { // người ở xa không vào được địa chỉ trong mạng của máy chủ
		dc = []string{}
	}
	return map[string]any{
		"quyen": quyen, "giao_vien": gv, "phu_trach": t.PhuTrach, "phu_trach_ten": phuTrach, "tu_bat_dau": t.TuBatDau, "de_chung": t.deChung(), "goc": t.Goc, "cac_lop": t.CacLop, "han_vao": c.HanVao(), "dia_chi_ngoai": ngoai, "link": m.linkHocSinh(t.Ma),
		"id": ky, "ten_truong": ch.tenTruongCua(t, c.ThongTin().TenTruong), "thong_tin": c.ThongTin(), "trang_thai": s, "bat_dau": bd, "gio": m.gio(), "ma": t.Ma, "can_ma_rieng": t.CanMaRieng, "vao_bang_sbd": t.VaoBangSBD,
		"tu_mo": t.MoDe != "" || t.Goc != "", "so_em": h.SoEm, "da_tai_de": h.DaTaiDe, "da_vao": h.DaVao, "da_nop": h.DaNop, "thieu_lop": c.SoEmThieuLop(),
		"phong": ps, "bai_muon": h.BaiMuon, "xin_doi_may": h.XinDoiMay, "con_dang_lam": c.ConDangLam(), "vi_pham": h.ViPham, "tu_ket": !t.KhongTuKet, "tu_ket_luc": m.tuKetLuc(c, t),
		"dia_chi": dc, "bi_thay_the": ch.BiThayThe, "luu_tru": m.ttLuuTru(n, ky, c, t, r),
	}, nil
}

// napCa đưa một gói đề đã mở vỏ vào máy này thành ca thi mang tên ky. the giữ mã vào thi cũ nếu có.
func (m *MayChu) napCa(ky string, g *goi.Goi, the TheCa) (TheCa, error) {
	if !tenKy.MatchString(ky) {
		return the, loi(400, "Gói đề không hợp lệ.")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.laTruong() || m.ch.BiThayThe {
		return the, loi(400, "Chỉ mở kỳ thi trên máy chính. Máy dự phòng tự nhận bản sao.")
	}
	cu := m.ca[ky]
	if m.ch.Ca[ky].Cat != nil {
		return the, loi(400, "Kỳ thi này đã thi xong, không nạp đè được.")
	}
	if cu != nil {
		if tt, _ := cu.TrangThai(); tt != truong.Cho {
			return the, loi(400, "Kỳ thi này đã nạp và đã bắt đầu, không nạp đè được.")
		}
	}
	if err := m.kiemHanMuc(the.Truong, ky, len(g.ThiSinh)); err != nil {
		return the, err
	}
	if cu != nil {
		cu.Dong()
		delete(m.ca, ky)
		truong.XoaFileCa(m.tepCa(ky))
	}
	if err := truong.TaoCa(m.tepCa(ky), g); err != nil {
		return the, err
	}
	c, err := truong.MoCa(m.tepCa(ky), m.gio)
	if err != nil {
		return the, err
	}
	c.DatNhip(m.nhip.Load())
	m.ca[ky] = c
	truoc := m.ch.Ca[ky]
	the.CanMaRieng = the.CanMaRieng || truoc.CanMaRieng
	the.VaoBangSBD = truoc.Ma == "" || truoc.VaoBangSBD
	if the.PhuTrach == "" {
		the.PhuTrach = truoc.PhuTrach
	}
	the.TuBatDau = the.TuBatDau || truoc.TuBatDau
	the = m.datTheCa(ky, the)
	m.ch.DaXoa = slices.DeleteFunc(slices.Clone(m.ch.DaXoa), func(s string) bool { return s == ky })
	return the, m.luuCH()
}

// napGoi nhận gói đề từ trung tâm khác gửi tới. Người nạp là chủ ca.
func (m *MayChu) napGoi(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	if n.phaiXin() {
		return nil, loi(403, "Trường yêu cầu duyệt trước khi mở kỳ thi. Nhờ quản trị trường nạp gói đề này, hoặc cấp cho bạn quyền tự mở kỳ thi.")
	}
	fs, err := docTep(w, r, "file", 1<<30)
	if err != nil {
		return nil, err
	}
	g, err := goi.Mo(fs[0], r.FormValue("ma"))
	if err != nil {
		return nil, loi(400, cauDay(err))
	}
	ch := m.CauHinh()
	if t, co := ch.Ca[g.KyThi]; co && !ch.laChuDe(n, t.Chu) {
		return nil, loi(403, "Kỳ thi này đã được giáo viên khác nạp.")
	}
	the, err := m.napCa(g.KyThi, g, TheCa{Chu: n.ID, Truong: n.TaiKhoan.Truong})
	if err != nil {
		return nil, err
	}
	m.ghiQT(n, the.Truong, "ca_nap_goi", fmt.Sprintf("%s, %d em, mã %s", g.Ten, len(g.ThiSinh), the.Ma))
	return map[string]any{"ky_thi": g.KyThi, "ten": g.Ten, "so_em": len(g.ThiSinh), "ma": the.Ma}, nil
}

// xoaCa bỏ ca khỏi máy này và máy dự phòng. giuMa: để dành mã vào thi cho lần mở lại.
func (m *MayChu) xoaCa(ky string, giuMa bool) error {
	m.luuTruTruocKhiXoa(ky)
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.ca[ky]
	if c == nil {
		return loi(404, "Không có kỳ thi này.")
	}
	tt, _ := c.TrangThai()
	if tt == truong.DangThi {
		return loi(400, "Kỳ thi đang diễn ra. Kết thúc kỳ thi trước.")
	}
	if giuMa && tt != truong.Cho {
		return loi(400, "Kỳ thi đã diễn ra, không đóng để sửa đề được nữa.")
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
		Lenh  string `json:"lenh"`
		Ma    string `json:"ma"`
		Ep    bool   `json:"ep"`
		Bat   bool   `json:"bat"`
		Nguoi string `json:"nguoi"`
		Den   int64  `json:"den"` // giờ ngừng nhận học sinh vào làm
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if err := m.nhanBai(); err != nil {
		return nil, loi(409, err.Error()+" Làm việc này trên máy đang nhận bài.")
	}
	return m.lamLenhCa(n, ky, c, t, y.Lenh, y.Ma, y.Ep, y.Bat, y.Nguoi, y.Den)
}

func (m *MayChu) lamLenhCa(n nguoiDung, ky string, c *truong.Ca, t TheCa, lenh, ma string, ep, bat bool, nguoi string, den int64) (any, error) {
	ch := m.CauHinh()
	chu, tr := ch.laChuDe(n, t.Chu), ch.truongCuaCa(t)
	switch lenh { // đề chung: trường trông coi ca của mình, còn mở đề và bỏ ca là việc của nơi ra đề
	case "mo_de":
		if !chu && !t.TuBatDau {
			return nil, loi(403, "Đề này thi chung nhiều trường. Nơi ra đề bắt đầu cho cả kỳ thi, hoặc cấp quyền cho trường tự bắt đầu.")
		}
	case "dong", "xoa", "cho_bat_dau":
		if !chu {
			return nil, loi(403, "Việc này chỉ người ra đề làm được.")
		}
	case "giao":
		if !n.quanLyTruong(tr) {
			return nil, loi(403, "Chỉ quản trị trường giao kỳ thi cho giáo viên được.")
		}
	}
	v, err := m.lenhCaDaDuyet(n, ky, c, t, lenh, ma, ep, bat, nguoi, den)
	if err == nil {
		m.ghiQT(n, tr, "ca_"+lenh, strings.TrimSuffix(c.ThongTin().Ten+", "+t.tenLop(), ", "))
	}
	return v, err
}

func (m *MayChu) lenhCaDaDuyet(n nguoiDung, ky string, c *truong.Ca, t TheCa, lenh, ma string, ep, bat bool, nguoi string, den int64) (any, error) {
	suaThe := func(f func(t *TheCa) error) error {
		m.mu.Lock()
		defer m.mu.Unlock()
		t := m.ch.Ca[ky]
		if err := f(&t); err != nil {
			return err
		}
		m.datTheCa(ky, t)
		return m.luuCH()
	}
	if ma == "" { // đề soạn ngay trên máy này thì giáo viên không phải gõ mã mở
		switch lenh {
		case "mo_de":
			ma = t.MoDe
		case "mo_dap_an":
			ma = t.DapAn
		}
	}
	switch lenh {
	case "mo_de":
		return nil, c.MoDeDen(ma, n.Ten, den)
	case "han_vao":
		return nil, c.DatHanVao(den, n.Ten)
	case "ket_thuc":
		return nil, c.KetThuc(ep, n.Ten)
	case "mo_dap_an":
		if err := c.MoDapAn(ma, n.Ten); err != nil {
			return nil, err
		}
		m.gopKetQua(ky, c)
		return nil, nil
	case "dong":
		return nil, m.xoaCa(ky, true)
	case "xoa":
		return nil, m.xoaCa(ky, false)
	case "can_ma_rieng":
		return nil, suaThe(func(t *TheCa) error { t.CanMaRieng = bat; return nil })
	case "tu_ket":
		return nil, suaThe(func(t *TheCa) error { t.KhongTuKet = !bat; return nil })
	case "cho_bat_dau":
		return nil, suaThe(func(t *TheCa) error { t.TuBatDau = bat; return nil })
	case "giao":
		return nil, suaThe(func(t *TheCa) error {
			if nguoi != "" && m.ch.truongCuaNguoi(nguoi) != m.ch.truongCuaCa(*t) {
				return loi(400, "Chỉ giao được cho giáo viên của trường tổ chức kỳ thi này.")
			}
			t.PhuTrach = nguoi
			return nil
		})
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
	id := c.ThongTin().KyThi // đề chung nhiều trường thì tên ca khác mã kỳ thi
	if _, err := tt.Chu(id); err != nil {
		return // gói từ nơi khác gửi tới
	}
	b, err := c.XuatKetQua()
	if err == nil {
		_, err = tt.NhapKetQua(id, b)
	}
	if err != nil {
		log.Printf("Chưa gộp được kết quả kỳ thi %s: %v", ky, err)
	}
}

var tenNop = map[string]string{"tu_nop": "Tự nộp", "het_gio": "Hết giờ", "giam_thi": "Giám thị thu", "tu_khoa": "Khóa khi kết thúc"}

func (m *MayChu) bangDiem(_ nguoiDung, _ string, c *truong.Ca, the TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
	if tt, _ := c.TrangThai(); tt != truong.DaCham {
		return nil, loi(400, "Chưa chấm bài.")
	}
	return tepTra{"BangDiem_" + c.ThongTin().KyThi + ".xlsx", loaiXLSX, excel.Viet(m.trangBangDiem(c, the))}, nil
}

// trangBangDiem là bảng điểm của một ca. Ca chưa chấm thì cột điểm ghi rõ là chưa chấm.
func (m *MayChu) trangBangDiem(c *truong.Ca, the TheCa) excel.Trang {
	t, ch := c.ThongTin(), m.CauHinh()
	tt, _ := c.TrangThai()
	tr := excel.Trang{Ten: "Bảng điểm", Dau: []string{TieuDeBienBan(t.Ten), strings.TrimPrefix(t.Mon+". ", ". ") + ch.tenTruongCua(the, t.TenTruong)}, TieuDe: []string{"SBD", "Họ và tên", "Ngày sinh", "Lớp", "Phòng", "Mã đề", "Điểm", "Câu chờ chấm", "Cách nộp", "Số câu đã lưu", "Lần rời màn hình", "Cảnh báo gian lận", "Cộng giờ (phút)"}, Rong: []float64{12, 28, 13, 8, 10, 9, 9, 13, 18, 14, 16, 17, 15}}
	for _, d := range c.DanhSach("") {
		var diem, cho any = d.Diem, ""
		nop := tenNop[d.NopKieu]
		if d.TrangThai == "vang" {
			diem, nop = "Vắng", "Vắng"
		} else if tt != truong.DaCham {
			diem = "Chưa chấm"
		} else if d.ChoCham > 0 {
			cho = d.ChoCham
		}
		tr.Hang = append(tr.Hang, []any{d.SBD, d.HoTen, d.NgaySinh, d.Lop, d.Phong, d.MaDe, diem, cho, nop, d.SoLuu, d.RoiManHinh, d.ViPham, d.CongGio / 60000})
	}
	return tr
}

func (m *MayChu) phieu(t goi.ThongTin, ts []ThiSinh, the TheCa, tenTruong string) any {
	if !the.CanMaRieng {
		for i := range ts {
			ts[i].MaRieng = ""
		}
	}
	return map[string]any{"ten": t.Ten, "mon": t.Mon, "truong": tenTruong, "gio_du_kien": t.GioDuKien, "thoi_luong": t.ThoiLuong, "thi_sinh": ts, "ma_ca": the.Ma}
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
	return nil, loi(400, "Mã kỳ thi hoặc mã phòng chưa đúng.")
}

// quyenPhong trả về ca và phòng người này được coi. Phòng trống nghĩa là mọi phòng.
func (m *MayChu) quyenPhong(n nguoiDung, ky string) (*truong.Ca, string, error) {
	c, t, err := m.caTen(ky)
	if err != nil {
		return nil, "", err
	}
	if ch := m.CauHinh(); ch.dieuHanh(n, t) {
		return c, "", nil
	}
	if n.Ky == ky && n.Phong != "" {
		return c, n.Phong, nil
	}
	return nil, "", loi(403, "Kỳ thi này của giáo viên khác. Muốn coi hộ thì nhập mã kỳ thi và mã phòng.")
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
	k := map[string]any{"ten": t.Ten, "mon": t.Mon, "thoi_luong": t.ThoiLuong, "trang_thai": tt, "bat_dau": bd, "gio": m.gio(), "phong": p, "moi_phong": moi, "gio_rieng": t.GioRieng, "han_vao": c.HanVao(), "cac_lop": m.CauHinh().Ca[r.PathValue("ky")].CacLop}
	if moi {
		k["cac_phong"] = c.CacPhong()
	} else {
		k["cac_phong"] = []string{p}
	}
	q := r.URL.Query()
	if !q.Has("trang") { // Giữ giao thức cho các máy giám thị phiên bản cũ.
		k["em"] = c.DanhSach(p)
		return k, nil
	}
	so, err := strconv.Atoi(q.Get("trang"))
	if err != nil || so < 1 || len(q.Get("tim")) > 320 {
		return nil, loi(400, "Trang hoặc từ khóa không hợp lệ.")
	}
	ds := c.TrangGiamThi(p, q.Get("tim"), q.Get("loc"), so)
	k["em"], k["dem"], k["trang"], k["tong_trang"], k["khop"] = ds.Em, ds.Dem, ds.Trang, ds.TongTrang, ds.Khop
	return k, nil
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
	case "mo_lai_phan1":
		err = c.MoLaiPhan1(y.SBD[0], ng)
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
	if tt, _ := c.TrangThai(); tt == truong.DaCham { // nhận bài muộn sau khi chấm thì bảng điểm bên phần soạn đề cũng đổi theo
		m.henGopKetQua(r.PathValue("ky"), c)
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
