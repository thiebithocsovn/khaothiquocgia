package maychu

import (
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

type yeuCauVao struct {
	SBD     string `json:"sbd"`
	Lop     string `json:"lop"`
	MaCa    string `json:"ma_ca"`
	MaRieng string `json:"ma_rieng"`
	May     string `json:"may"`
	Ca      string `json:"ca"`
	HoTen   string `json:"ho_ten"`
}

func (y yeuCauVao) thongTin(t TheCa, ip string) truong.VaoThi {
	return truong.VaoThi{SBD: y.SBD, Lop: y.Lop, MaRieng: y.MaRieng, May: y.May, IP: ip, CanMaRieng: t.CanMaRieng, VaoBangSBD: t.VaoBangSBD}
}

// Khác với API nhận bài, chỉ cổng cùng nguồn và trang chính thức được đọc tên.
func (m *MayChu) congHocSinh(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Origin")
	goc := r.Header.Get("Origin")
	if goc == "https://thiebithocsovn.github.io" {
		w.Header().Set("Access-Control-Allow-Origin", goc)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
	} else if goc != "" && goc != "https://"+r.Host && (r.TLS != nil || goc != "http://"+r.Host) {
		traLoi(w, loi(403, "Hãy mở Cổng học sinh của trường."))
		return
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		traLoi(w, loi(405, "Chỉ nhận yêu cầu tra cứu qua POST."))
		return
	}
	ham(m.traCuuThiSinh).ServeHTTP(w, r)
}

// caTheoSBD chỉ tìm trên các ca còn hoạt động. Không chọn tùy tiện theo thứ tự map.
func (m *MayChu) caTheoSBD(r *http.Request, y *yeuCauVao) (string, *truong.Ca, TheCa, error) {
	y.SBD = strings.ToUpper(strings.TrimSpace(y.SBD))
	ip := net.ParseIP(ipKhach(r))
	ngoai := quaInternet(r) || !(ip.IsPrivate() || ip.IsLoopback())
	if y.SBD == "" || len(y.SBD) > 100 {
		return "", nil, TheCa{}, loi(400, "Em nhập đầy đủ số báo danh trên phiếu.")
	}
	var id string
	var ca *truong.Ca
	var the TheCa
	m.mu.RLock()
	defer m.mu.RUnlock()
	for ky, c := range m.ca {
		t := m.ch.Ca[ky]
		if c == nil || t.Cat != nil || t.Ma == "" || y.MaCa != "" && y.MaCa != t.Ma {
			continue
		}
		if tt, _ := c.TrangThai(); tt != truong.Cho && tt != truong.DangThi {
			continue
		}
		if !c.CoSoBaoDanh(y.SBD) {
			continue
		}
		// Không tự công khai họ tên khi ai đó bật đường hầm Internet tạm.
		if ngoai && !t.CanMaRieng && m.ch.DiaChiNgoai == "" && y.MaCa == "" {
			continue
		}
		if ca != nil {
			return "", nil, TheCa{}, loiHTTP{ma: 409, loi: "Số báo danh trùng ở nhiều ca đang mở. Em báo giám thị để kiểm tra.", them: map[string]any{"ly_do": "trung_ca"}}
		}
		id, ca, the = ky, c, t
	}
	if ca == nil {
		return "", nil, TheCa{}, loiHTTP{ma: 404, loi: "Chưa tìm thấy số báo danh trong ca đang mở. Em kiểm tra đủ các số 0 ở đầu hoặc báo giám thị.", them: map[string]any{"ly_do": "chua_co"}}
	}
	return id, ca, the, nil
}

func (m *MayChu) traCuuThiSinh(w http.ResponseWriter, r *http.Request) (any, error) {
	if err := m.nhanBai(); err != nil {
		return nil, err
	}
	var y yeuCauVao
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	ip := ipKhach(r)
	gioiHan := 24
	if quaInternet(r) {
		gioiHan = 300 // cả trường có thể đi qua cùng một địa chỉ
	}
	if !m.chanDo.nhanLuot("ten:"+ip, gioiHan) {
		return nil, loi(429, "Tra cứu nhiều lần. Em chờ một phút rồi thử lại.")
	}
	id, c, t, err := m.caTheoSBD(r, &y)
	if err != nil {
		return nil, err
	}
	lop := !t.VaoBangSBD && !t.CanMaRieng
	k := map[string]any{"can_ma_rieng": t.CanMaRieng, "can_lop": lop}
	if t.CanMaRieng && y.MaRieng == "" || lop && y.Lop == "" {
		return k, nil
	}
	ten, err := c.TenTruocKhiVao(y.thongTin(t, ip))
	if errors.Is(err, truong.ErrThuNhieu) {
		return nil, errThuNhieu
	}
	if err != nil {
		return nil, loi(400, err.Error())
	}
	if strings.TrimSpace(ten) == "" {
		return nil, loi(409, "Danh sách thiếu họ tên. Em báo giám thị để kiểm tra.")
	}
	tt := c.ThongTin()
	k["ho_ten"], k["ca"], k["ten"], k["mon"] = ten, id, tt.Ten, tt.Mon
	return k, nil
}
