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
	x.Handle("/api/ts/dang-nhap", mo(m.tsDangNhap))
	x.Handle("/api/ts/de", mo(m.tsDe))
	x.Handle("/api/ts/nhip", mo(m.tsNhip))
}

// caChoThi trả về ca đang mở, hoặc lỗi 503 nói rõ vì sao máy này không nhận bài.
func (m *MayChu) caChoThi() (*truong.Ca, error) {
	ch := m.CauHinh()
	l := loiHTTP{ma: 503, them: map[string]any{"nhiem_ky": ch.NhiemKy}}
	switch {
	case ch.Vai == VaiDuPhong:
		l.loi, l.them["ly_do"] = "Đây là máy dự phòng, chưa nhận bài.", "du_phong"
	case ch.BiThayThe:
		l.loi, l.them["ly_do"] = "Máy dự phòng đã tiếp quản máy này.", "bi_thay_the"
	default:
		if c := m.caMo(); c != nil {
			return c, nil
		}
		l.loi, l.them["ly_do"] = "Chưa có ca thi nào đang mở.", "chua_co_ca"
	}
	return nil, l
}

func (m *MayChu) tsCa(w http.ResponseWriter, r *http.Request) (any, error) {
	c, err := m.caChoThi()
	if err != nil {
		return nil, err
	}
	t := c.ThongTin()
	tt, bd := c.TrangThai()
	return map[string]any{"ky_thi": t.KyThi, "ten": t.Ten, "mon": t.Mon, "truong": t.TenTruong, "gio_du_kien": t.GioDuKien, "thoi_luong": t.ThoiLuong, "trang_thai": tt, "bat_dau": bd, "gio": m.gio(), "nhiem_ky": m.CauHinh().NhiemKy}, nil
}

func (m *MayChu) tsDangNhap(w http.ResponseWriter, r *http.Request) (any, error) {
	c, err := m.caChoThi()
	if err != nil {
		return nil, err
	}
	var y struct {
		SBD     string `json:"sbd"`
		MaRieng string `json:"ma_rieng"`
		May     string `json:"may"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	k, err := c.DangNhap(y.SBD, y.MaRieng, y.May, ipKhach(r))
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
	k.TraNhip.NhiemKy = ch.NhiemKy
	k.MayChu = []string{}
	if d := ch.MayDuPhong; d != nil {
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

func (m *MayChu) tsDe(w http.ResponseWriter, r *http.Request) (any, error) {
	c, err := m.caChoThi()
	if err != nil {
		return nil, err
	}
	_, b, err := c.DeMaHoa(phien(r))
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
	c, err := m.caChoThi()
	if err != nil {
		return nil, err
	}
	var y truong.YeuCauNhip
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	t, err := c.Nhip(phien(r), y)
	if errors.Is(err, truong.ErrPhienCu) {
		return nil, errPhienCu
	}
	if err != nil {
		return nil, loi(500, err.Error())
	}
	t.NhiemKy = m.CauHinh().NhiemKy
	return t, nil
}
