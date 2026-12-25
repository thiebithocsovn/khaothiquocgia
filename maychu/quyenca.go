package maychu

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// ---- Cấp quyền mở ca thi ----

// PhieuDuyet theo dõi việc xin mở một ca thi. Sửa đề, danh sách hay trộn lại thì phiếu hết hiệu lực.
type PhieuDuyet struct {
	TrangThai string `json:"trang_thai"` // cho, duoc, tra_lai
	Truong    string `json:"truong"`
	Xin       int64  `json:"xin"`
	Luc       int64  `json:"luc,omitempty"`
	Nguoi     string `json:"nguoi,omitempty"`
	LyDo      string `json:"ly_do,omitempty"`
}

const (
	dangChoDuyet = "cho"
	duocMo       = "duoc"
	traLai       = "tra_lai"
)

// phaiXin: giáo viên này phải được quản trị trường cho phép từng ca.
func (n nguoiDung) phaiXin() bool { return n.Vai == GiaoVien && n.TH.DuyetCa && !n.TuMoCa }

func (m *MayChu) duongDuyet(co func(string, hamTT)) {
	co("POST /api/tt/ky/{id}/xin-duyet", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		k, err := t.Ky(r.PathValue("id"))
		if err != nil {
			return nil, err
		}
		if !k.DaTron {
			return nil, loi(400, "Trộn đề xong rồi mới gửi duyệt được.")
		}
		tr := ""
		err = m.suaChung(func(ch *CauHinh) error {
			tr = ch.truongCuaNguoi(k.Chu)
			if tr == "" {
				return loi(400, "Kỳ thi này không cần duyệt.")
			}
			if ch.Duyet == nil {
				ch.Duyet = map[string]PhieuDuyet{}
			}
			ch.Duyet[k.ID] = PhieuDuyet{TrangThai: dangChoDuyet, Truong: tr, Xin: time.Now().UnixMilli()}
			return nil
		})
		if err == nil {
			m.ghiQT(n, tr, "ca_xin_duyet", k.Ten)
		}
		return nil, err
	})
	co("POST /api/tt/ky/{id}/duyet", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Duoc bool   `json:"duoc"`
			LyDo string `json:"ly_do"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		y.LyDo = gonChu(y.LyDo)
		if len([]rune(y.LyDo)) > 300 {
			return nil, loi(400, "Lý do dài quá 300 ký tự.")
		}
		k, err := t.Ky(r.PathValue("id"))
		if err != nil {
			return nil, err
		}
		tr := ""
		err = m.suaChung(func(ch *CauHinh) error {
			tr = ch.truongCuaNguoi(k.Chu)
			if !n.quanLyTruong(tr) {
				return loi(403, "Chỉ quản trị trường cho phép mở kỳ thi được.")
			}
			p, co := ch.Duyet[k.ID]
			if !co {
				return loi(400, "Kỳ thi này chưa gửi duyệt, hoặc vừa được sửa lại.")
			}
			p.TrangThai, p.Luc, p.Nguoi, p.LyDo = traLai, time.Now().UnixMilli(), n.Ten, y.LyDo
			if y.Duoc {
				p.TrangThai = duocMo
			}
			ch.Duyet[k.ID] = p
			return nil
		})
		if err == nil {
			m.ghiQT(n, tr, map[bool]string{true: "ca_duyet", false: "ca_tra_lai"}[y.Duoc], strings.TrimSuffix(k.Ten+": "+y.LyDo, ": "))
		}
		return nil, err
	})
}

// boDuyet hủy phiếu duyệt khi nội dung ca thi vừa đổi.
func (m *MayChu) boDuyet(id string) {
	if _, co := m.CauHinh().Duyet[id]; !co {
		return
	}
	if err := m.suaChung(func(ch *CauHinh) error { delete(ch.Duyet, id); return nil }); err != nil {
		log.Print(err)
	}
}

// ---- Một đề, nhiều trường ----

// phanCa là phần của một trường trong một kỳ thi: ca nào, trường nào.
type phanCa struct {
	Ky        string `json:"ky"`
	Ma        string `json:"ma"`     // mã trường ghi trong danh sách học sinh
	TenDS     string `json:"ten_ds"` // tên trường ghi trong danh sách học sinh
	SoEm      int    `json:"so_em"`
	Truong    string `json:"truong"`
	TenTruong string `json:"ten_truong"`

	Lop []string `json:"-"` // một đề nhiều lớp: chỉ lấy học sinh các lớp này
}

func (ch *CauHinh) khopTruong(x trungtam.Truong) *Truong {
	var ra *Truong
	for i := range ch.Truong {
		t := &ch.Truong[i]
		if t.TrangThai != HoatDong {
			continue
		}
		// Mẫu danh sách chỉ có cột Tên trường, nên mã trường ghi ở cột đó cũng nhận.
		for _, ma := range []string{soTen(x.Ma), soTen(x.Ten)} {
			if ma != "" && (ma == soTen(t.Ma) || ma == soTen(t.MaChung)) {
				return t
			}
		}
		if soTen(x.Ten) == soTen(t.Ten) || soTen(x.Ma) == soTen(t.Ten) {
			if ra != nil {
				return nil // hai trường trùng tên: phải ghi mã trường mới biết là trường nào
			}
			ra = t
		}
	}
	return ra
}

// phanTheoTruong xếp danh sách học sinh của một kỳ thi vào các trường trong hệ thống.
// chung: đề do nơi khác soạn cho trường, nên trường điều hành ca mà không xem được đề.
func (ch *CauHinh) phanTheoTruong(k *trungtam.KyThi) (ds []phanCa, chung bool, chuaCo []string) {
	cua := ch.truongCuaNguoi(k.Chu)
	if len(k.Truong) == 1 && (cua != "" || k.Truong[0].Ma == "TRUONG") {
		x := k.Truong[0]
		p := phanCa{Ky: k.ID, Ma: x.Ma, TenDS: x.Ten, SoEm: x.SoEm, Truong: cua}
		if t := timTruong(ch.Truong, cua); t != nil {
			p.TenTruong = t.Ten
		}
		return []phanCa{p}, false, nil
	}
	for _, x := range k.Truong {
		p := phanCa{Ky: k.ID, Ma: x.Ma, TenDS: x.Ten, SoEm: x.SoEm}
		t := ch.khopTruong(x)
		if t == nil || slices.ContainsFunc(ds, func(q phanCa) bool { return q.Truong == t.ID }) {
			chuaCo = append(chuaCo, x.Ten)
		} else {
			p.Truong, p.TenTruong = t.ID, t.Ten
			if len(k.Truong) > 1 {
				p.Ky = k.ID + "t" + t.ID
			}
		}
		ds = append(ds, p)
	}
	return ds, len(k.Truong) > 0, chuaCo
}

// moCaThi mở ca từ đề soạn trên máy này. Đề chung thì mỗi trường một ca, cùng đề, khác mã vào thi.
// Đề gán cho nhiều lớp thì mỗi lớp một ca; chonLop trống là mở cho mọi lớp chưa mở.
func (m *MayChu) moCaThi(t *trungtam.TrungTam, n nguoiDung, id string, xacNhan bool, chonLop []string, gio time.Time) (any, error) {
	k, err := t.Ky(id)
	if err != nil {
		return nil, err
	}
	ma, err := t.Ma(id)
	if err != nil {
		return nil, err
	}
	ch := m.CauHinh()
	if n.phaiXin() && ch.Duyet[id].TrangThai != duocMo {
		return nil, loi(403, "Trường yêu cầu quản trị duyệt trước khi mở kỳ thi. Bấm “Gửi duyệt” và chờ quản trị trường cho phép.")
	}
	ds, chung, chuaCo := ch.phanTheoTruong(k)
	switch {
	case len(ds) == 0:
		return nil, loi(400, "Chưa có danh sách học sinh.")
	case len(ds) > 1 && !ch.NhieuTruong:
		return nil, loi(400, fmt.Sprintf("Danh sách đang có %d trường, còn máy chủ này dành cho một trường. Bỏ cột Trường trong file Excel, hoặc nhờ quản trị bật “Nhiều trường dùng chung”.", len(ds)))
	case chung && !n.QuanTri():
		return nil, loi(403, "Chỉ quản trị hệ thống mở được kỳ thi chung cho nhiều trường. Bỏ cột Trường trong file Excel nếu đây là kỳ thi của riêng trường bạn.")
	case len(chuaCo) > 0:
		return nil, loi(400, "Chưa khớp được với trường nào trong hệ thống: "+strings.Join(chuaCo, ", ")+". Ghi đúng tên trường hoặc mã trường (xem ở mục Các trường) vào file Excel.")
	}
	theoLop := !chung && m.caTheoLop(k)
	if theoLop {
		if ds = m.lopChuaMo(k, ds[0], chonLop); len(ds) == 0 {
			return nil, loi(400, "Các lớp này đã mở kỳ thi rồi.")
		}
	}
	// Mở tiếp lớp sau thì cảnh báo của đề đã được xác nhận từ lớp đầu.
	if err := m.moCaCanXacNhan(k, xacNhan || theoLop && len(m.caCuaKy(id)) > 0); err != nil {
		return nil, err
	}
	ra := []map[string]any{}
	for _, p := range ds {
		b, err := t.Goi(id, p.Ma, p.Lop...)
		if err != nil {
			return nil, err
		}
		g, err := goi.Mo(b, ma.Nap[p.Ma])
		if err != nil {
			return nil, err
		}
		if !gio.IsZero() {
			g.GioDuKien = gio.UTC()
		}
		if _, _, err := m.caTen(p.Ky); err == nil && len(ds) > 1 && !theoLop {
			continue // trường này đã mở từ lượt trước
		}
		the := TheCa{Chu: k.Chu, Truong: p.Truong, MoDe: ma.MoDe, DapAn: ma.DapAn}
		if chung || theoLop {
			the.Goc, the.CacLop = id, p.Lop
		}
		if the, err = m.napCa(p.Ky, g, the); err != nil {
			if len(ds) > 1 && theoLop {
				return nil, loi(400, "Lớp "+strings.Join(p.Lop, ", ")+": "+err.Error())
			}
			if p.TenTruong != "" && len(ds) > 1 {
				return nil, loi(400, p.TenTruong+": "+err.Error())
			}
			return nil, err
		}
		m.ghiQT(n, p.Truong, "ca_mo", fmt.Sprintf("%s, %d em, mã %s", strings.TrimSuffix(k.Ten+", "+the.tenLop(), ", "), p.SoEm, the.Ma))
		ra = append(ra, map[string]any{"ky": p.Ky, "lop": p.Lop, "ten_truong": p.TenTruong, "ma": the.Ma, "so_em": p.SoEm})
	}
	k1 := map[string]any{"ca": ra}
	if len(ra) > 0 {
		k1["ma"] = ra[0]["ma"]
	}
	return k1, nil
}

// caCuaKy trả về các ca đang có của một kỳ thi, theo thứ tự tên trường.
func (m *MayChu) caCuaKy(id string) []mucCa {
	ds := m.cacCa(func(ky string, t TheCa) bool { return ky == id || t.Goc == id })
	slices.SortFunc(ds, func(a, b mucCa) int {
		return cmp.Or(strings.Compare(a.TenTruong, b.TenTruong), trungtam.SoSanhLop(strings.Join(a.CacLop, ","), strings.Join(b.CacLop, ",")), strings.Compare(a.Ky, b.Ky))
	})
	return ds
}

// kiemHanMuc: trường không mở quá số em được cấp trong cùng một lúc. Cần giữ m.mu.
func (m *MayChu) kiemHanMuc(id, boQua string, them int) error {
	t := timTruong(m.ch.Truong, id)
	if t == nil || t.ToiDaEm == 0 {
		return nil
	}
	co := 0
	for ky, c := range m.ca {
		if ky == boQua || m.ch.truongCuaCa(m.ch.Ca[ky]) != id {
			continue
		}
		if tt, _ := c.TrangThai(); tt == truong.Cho || tt == truong.DangThi {
			co += c.SoEm()
		}
	}
	if co+them > t.ToiDaEm {
		return loi(400, fmt.Sprintf("Vượt hạn mức của trường: đang mở %d em, thêm %d em, được phép %d em cùng lúc. Kết thúc bớt kỳ thi, hoặc xin quản trị hệ thống nâng hạn mức.", co, them, t.ToiDaEm))
	}
	return nil
}

// ---- Số liệu gọn của các ca, và cất ca đã xong ----

// CaCat là số liệu gọn của một ca. Ca đã chấm lâu rồi thì chỉ giữ chừng này trong bộ nhớ, bài làm nằm trên đĩa;
// nhờ vậy máy chủ dùng nhiều năm vẫn khởi động nhanh và không đầy bộ nhớ.
type CaCat struct {
	Ten       string    `json:"ten"`
	Mon       string    `json:"mon"`
	GioDuKien time.Time `json:"gio_du_kien"`
	ThoiLuong int64     `json:"thoi_luong"`
	TrangThai string    `json:"trang_thai"`
	BatDau    int64     `json:"bat_dau"`
	SoEm      int       `json:"so_em"`
	DaVao     int       `json:"da_vao"`
	DaNop     int       `json:"da_nop"`
	Rev       int64     `json:"rev"`
	GioRieng  bool      `json:"gio_rieng,omitempty"`
	CoDiem    int       `json:"co_diem,omitempty"` // số em có điểm
	DiemTB    float64   `json:"diem_tb,omitempty"`
	TinhDiem  bool      `json:"tinh_diem,omitempty"` // hai số trên đã tính; ca cất từ bản trước 3.16.0 thì chưa, xem tinhBuDiemCat
}

type mucCa struct {
	Ky string
	TheCa
	CaCat
	TenTruong string
	c         *truong.Ca
	phong     []*truong.PhongThi
	xinDoiMay int
}

func gonCa(c *truong.Ca) (CaCat, truong.TongHop) {
	t, h := c.ThongTin(), c.TongHop()
	tt, bd := c.TrangThai()
	x := CaCat{Ten: t.Ten, Mon: t.Mon, GioDuKien: t.GioDuKien, ThoiLuong: t.ThoiLuong, TrangThai: tt, BatDau: bd, SoEm: h.SoEm, DaVao: h.DaVao, DaNop: h.DaNop, Rev: c.Rev(), GioRieng: t.GioRieng}
	if tt == truong.DaCham {
		x.CoDiem, x.DiemTB = tinhDiemTB(c)
		x.TinhDiem = true
	}
	return x, h
}

// cacCa liệt kê các ca thỏa điều kiện, kể cả ca đã cất.
func (m *MayChu) cacCa(loc func(ky string, t TheCa) bool) []mucCa {
	m.mu.RLock()
	ch, cas := m.ch, maps.Clone(m.ca)
	m.mu.RUnlock()
	ds := []mucCa{}
	for ky, t := range ch.Ca {
		c := cas[ky]
		if c == nil && t.Cat == nil || !loc(ky, t) {
			continue
		}
		t.Truong = ch.truongCuaCa(t)
		x := mucCa{Ky: ky, TheCa: t, c: c}
		if tr := timTruong(ch.Truong, t.Truong); tr != nil {
			x.TenTruong = tr.Ten
		}
		if c != nil {
			var h truong.TongHop
			x.CaCat, h = gonCa(c)
			x.phong, x.xinDoiMay = h.Phong, h.XinDoiMay
		} else {
			x.CaCat = *t.Cat
		}
		ds = append(ds, x)
	}
	return ds
}

// tinhBuDiemCat mở lần lượt các ca đã cất từ bản cũ để tính số em có điểm và điểm trung bình, rồi đóng lại ngay. Làm từng ít
// một, và nghỉ khi có ca đang thi.
func (m *MayChu) tinhBuDiemCat(han time.Duration) {
	het := time.Now().Add(han)
	m.mu.RLock()
	lam := []string{}
	for ky, t := range m.ch.Ca {
		if t.Cat != nil && t.Cat.TrangThai == truong.DaCham && !t.Cat.TinhDiem && m.ca[ky] == nil && !m.khongTinhBu[ky] {
			lam = append(lam, ky)
		}
	}
	for _, c := range m.ca {
		if tt, _ := c.TrangThai(); tt == truong.DangThi {
			lam = nil
		}
	}
	duoc := m.laTruong() && !m.ch.BiThayThe
	m.mu.RUnlock()
	xong := map[string]CaCat{}
	for _, ky := range lam {
		if !duoc || time.Now().After(het) || m.nc.Err() != nil {
			break
		}
		c, err := truong.MoCa(m.tepCa(ky), m.gio)
		if err != nil {
			log.Printf("Chưa tính được điểm trung bình của kỳ thi %s: %v", ky, err)
			m.mu.Lock()
			if m.khongTinhBu == nil {
				m.khongTinhBu = map[string]bool{}
			}
			m.khongTinhBu[ky] = true
			m.mu.Unlock()
			continue
		}
		xong[ky], _ = gonCa(c)
		c.Dong()
	}
	if len(xong) == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for ky, x := range xong {
		if t, co := m.ch.Ca[ky]; co && t.Cat != nil && m.ca[ky] == nil { // vừa có người mở ra thì lần cất sau tự tính
			t.Cat = &x
			m.datTheCa(ky, t)
		}
	}
	if err := m.luuCH(); err != nil {
		log.Print(err)
	}
}

// catCaCu đóng các ca đã chấm xong từ lâu và không ai đang xem.
func (m *MayChu) catCaCu(tuoi, ranh time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.laTruong() || m.ch.BiThayThe {
		return
	}
	doi := false
	for ky, c := range m.ca {
		tt, bd := c.TrangThai()
		if tt != truong.DaCham || m.gio() < bd+c.ThongTin().ThoiLuong*1000+tuoi.Milliseconds() {
			continue
		}
		if l, co := m.dungLuc.Load(ky); co && time.Since(l.(time.Time)) < ranh {
			continue
		}
		t := m.ch.Ca[ky]
		x, _ := gonCa(c)
		t.Cat = &x
		m.datTheCa(ky, t)
		c.Dong()
		delete(m.ca, ky)
		m.dungLuc.Delete(ky)
		doi = true
	}
	if doi {
		if err := m.luuCH(); err != nil {
			log.Print(err)
		}
	}
}

// moLaiCa mở lại một ca đã cất để xem.
func (m *MayChu) moLaiCa(ky string) (*truong.Ca, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c := m.ca[ky]; c != nil {
		return c, nil
	}
	c, err := truong.MoCa(m.tepCa(ky), m.gio)
	if err != nil {
		return nil, err
	}
	c.DatNhip(m.nhip.Load())
	m.ca[ky] = c
	return c, nil
}
