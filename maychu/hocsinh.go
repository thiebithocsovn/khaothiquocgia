package maychu

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// Các đường dẫn cho máy học sinh. Dùng phiên trong tiêu đề Authorization, không dùng cookie,
// nên cho phép gọi chéo từ trang của máy chính sang máy dự phòng.
func (m *MayChu) duongHocSinh(x *http.ServeMux) {
	mo := func(f ham) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", "*")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Max-Age", "86400")
			if r.Method == http.MethodOptions {
				w.WriteHeader(204)
				return
			}
			f.ServeHTTP(w, r)
		})
	}
	x.Handle("/api/ts/ca", mo(m.tsCa))
	x.Handle("/api/ts/tra-cuu", http.HandlerFunc(m.congHocSinh))
	x.Handle("/api/ts/dang-nhap", mo(m.tsDangNhap))
	x.Handle("/api/ts/de", mo(m.tsDe))
	x.Handle("/api/ts/nhip", mo(m.tsNhip))
	x.Handle("/api/ts/tep", mo(m.tsTep))
}

// tsCa trả về thông tin ca theo mã; không có mã thì chỉ báo máy chủ đang sẵn sàng.
func (m *MayChu) tsCa(w http.ResponseWriter, r *http.Request) (any, error) {
	if err := m.nhanBai(); err != nil {
		return nil, err
	}
	ch := m.CauHinh()
	k := map[string]any{"gio": m.gio(), "nhiem_ky": ch.NhiemKy}
	ma := r.URL.Query().Get("ma")
	if ma == "" {
		return k, nil
	}
	ky, c, the, err := m.caCuaEm(r, ma)
	if err != nil {
		return nil, err
	}
	t := c.ThongTin()
	tt, bd := c.TrangThai()
	k["ky_thi"], k["ca"], k["ten"], k["mon"], k["truong"], k["gio_du_kien"], k["thoi_luong"], k["trang_thai"], k["bat_dau"], k["can_ma_rieng"] = t.KyThi, ky, t.Ten, t.Mon, ch.tenTruongCua(the, t.TenTruong), t.GioDuKien, t.ThoiLuong, tt, bd, the.CanMaRieng
	k["vao_bang_sbd"] = the.VaoBangSBD
	return k, nil
}

// caCuaEm tìm ca theo mã em gõ, có chặn dò mã.
func (m *MayChu) caCuaEm(r *http.Request, ma string) (string, *truong.Ca, TheCa, error) {
	k, toiDa := "mc"+ipKhach(r), 60
	if quaInternet(r) { // cả trường ra Internet chung một địa chỉ
		toiDa = 300
	}
	if !m.chanDo.duoc(k, toiDa) {
		return "", nil, TheCa{}, loiHTTP{ma: 429, loi: "Gõ sai mã nhiều lần. Chờ một phút rồi thử lại."}
	}
	ky, c, the, co := m.caTheoMa(ma)
	if !co {
		m.chanDo.sai(k)
		return "", nil, the, loiHTTP{ma: 404, loi: "Không có kỳ thi nào đang mở mang mã này. Em xem lại mã thầy cô đưa.", them: map[string]any{"ly_do": "sai_ma_ca"}}
	}
	return ky, c, the, nil
}

func (m *MayChu) tsDangNhap(w http.ResponseWriter, r *http.Request) (any, error) {
	if err := m.nhanBai(); err != nil {
		return nil, err
	}
	var y yeuCauVao
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	var ky string
	var c *truong.Ca
	var the TheCa
	var err error
	if y.Ca != "" {
		toiDa := luotTraTrongTruong
		if quaInternet(r) {
			toiDa = luotTraQuaInternet
		}
		if !m.chanDo.nhanLuot("xacnhan:"+ipKhach(r), toiDa) {
			return nil, errThuNhieu
		}
		// Kiểm tra lại đúng ca và đúng học sinh đã hiện trước khi bấm nút.
		ky, c, the, err = m.caCuaPhieu(r, &y)
		if err == nil && ky != y.Ca {
			err = loi(409, "Kỳ thi đã thay đổi. Em kiểm tra lại số báo danh.")
		}
		if err == nil {
			var ten string
			ten, _, err = c.TenTruocKhiVao(y.thongTin(the, ipKhach(r)))
			if err != nil || ten == "" || ten != y.HoTen {
				err = loi(409, "Thông tin dự thi đã thay đổi. Em kiểm tra lại số báo danh.")
			}
		}
	} else {
		if ky, c, the, err = m.caCuaEm(r, y.MaCa); err == nil { // máy đang dùng giao diện cũ
			err = y.duGiaoDien(c)
		}
	}
	if err != nil {
		return nil, err
	}
	k, err := c.Vao(y.thongTin(the, ipKhach(r)))
	if err != nil {
		l := loiHTTP{ma: 400, loi: err.Error(), them: map[string]any{}}
		switch {
		case errors.Is(err, truong.ErrChoDoiMay):
			l.them["ly_do"] = "cho_doi_may"
		case errors.Is(err, truong.ErrDaNop):
			l.them["ly_do"] = "da_nop"
		case errors.Is(err, truong.ErrThuNhieu):
			l.ma = 429
		}
		return nil, l
	}
	ch := m.CauHinh()
	k.Phien = ky + "." + k.Phien // phiên mang theo ca, nên máy chủ tìm được ngay ca của em
	k.Ca["ma"], k.Ca["truong"] = the.Ma, ch.tenTruongCua(the, c.ThongTin().TenTruong)
	k.TraNhip.NhiemKy = ch.NhiemKy
	k.MayChu = []string{}
	if d := ch.MayDuPhong; d != nil && !quaInternet(r) { // máy dự phòng chỉ có địa chỉ trong mạng của trường
		u := d.URL
		if r.TLS == nil {
			u = d.URLHTTP
		}
		if u != "" {
			k.MayChu = append(k.MayChu, u)
		}
	}
	return k, nil
}

func phien(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}

var errPhienCu = loiHTTP{ma: 401, loi: "Bài thi này vừa được mở ở máy khác.", them: map[string]any{"ly_do": "phien_cu"}}

// caTheoPhien trả về ca và phần phiên bên trong ca.
func (m *MayChu) caTheoPhien(r *http.Request) (*truong.Ca, string, error) {
	if err := m.nhanBai(); err != nil {
		return nil, "", err
	}
	ky, p, _ := strings.Cut(phien(r), ".")
	m.mu.RLock()
	c := m.ca[ky]
	m.mu.RUnlock()
	if c == nil {
		return nil, "", errPhienCu
	}
	return c, p, nil
}

func (m *MayChu) tsDe(w http.ResponseWriter, r *http.Request) (any, error) {
	c, p, err := m.caTheoPhien(r)
	if err != nil {
		return nil, err
	}
	_, b, err := c.DeMaHoa(p)
	if err != nil {
		return nil, errPhienCu
	}
	select {
	case m.taiDe <- struct{}{}:
		defer func() { <-m.taiDe }()
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	http.NewResponseController(w).SetWriteDeadline(time.Now().Add(90 * time.Second))
	h := w.Header()
	h.Set("Content-Type", "application/octet-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Length", strconv.Itoa(len(b)))
	w.Write(b)
	return daTra{}, nil
}

func (m *MayChu) tsNhip(w http.ResponseWriter, r *http.Request) (any, error) {
	c, p, err := m.caTheoPhien(r)
	if err != nil {
		return nil, err
	}
	var y truong.YeuCauNhip
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	t, err := c.Nhip(p, y)
	if errors.Is(err, truong.ErrPhienCu) {
		return nil, errPhienCu
	}
	if err != nil {
		return nil, loi(500, err.Error())
	}
	t.NhiemKy = m.CauHinh().NhiemKy
	return t, nil
}
