package maychu

import (
	"errors"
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

	GiaoDien int `json:"giao_dien"` // trang học sinh từ bản 3.6 tự khai số bản
}

// duGiaoDien chặn trang học sinh cũ (thường là trang GitHub chưa cập nhật) khi kỳ thi có phần mà trang đó không làm được.
func (y yeuCauVao) duGiaoDien(c *truong.Ca) error {
	if can := c.ThongTin().GiaoDien; y.GiaoDien < can {
		return loiHTTP{ma: 409, loi: "Trang này là bản cũ nên chưa thi được kỳ thi này. Em bấm Ctrl + F5 để tải lại trang. Nếu vẫn báo như vậy, em xin thầy cô link trong mạng của trường.", them: map[string]any{"ly_do": "giao_dien_cu"}}
	}
	return nil
}

func (y yeuCauVao) thongTin(t TheCa, ip string) truong.VaoThi {
	return truong.VaoThi{SBD: y.SBD, Lop: y.Lop, MaRieng: y.MaRieng, May: y.May, IP: ip, CanMaRieng: t.CanMaRieng, VaoBangSBD: t.VaoBangSBD}
}

// Khác với API nhận bài, chỉ cổng cùng nguồn và trang chính thức được đọc tên.
func (m *MayChu) congHocSinh(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Origin")
	goc := r.Header.Get("Origin")
	if trangChinhThuc(goc) {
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

// Số lượt tra mỗi phút của một địa chỉ mạng. Cả phòng máy, hoặc cả trường khi ra Internet, có thể chung một địa chỉ.
const (
	luotTraTrongTruong = 300
	luotTraQuaInternet = 1200
)

// caCuaPhieu tìm ca theo mã kỳ thi rồi mới tìm số báo danh trong ca đó. Hai trường thi cùng lúc thường có chung
// số báo danh 000001, nên không được tìm số báo danh trên mọi ca. Thiếu mã thì không cho biết gì về học sinh.
func (m *MayChu) caCuaPhieu(r *http.Request, y *yeuCauVao) (string, *truong.Ca, TheCa, error) {
	y.SBD = strings.ToUpper(strings.TrimSpace(y.SBD))
	if y.SBD == "" || len(y.SBD) > 100 {
		return "", nil, TheCa{}, loi(400, "Em nhập đầy đủ số báo danh trên phiếu.")
	}
	if len(chiSo(y.MaCa)) != 6 {
		return "", nil, TheCa{}, loi(400, "Mã kỳ thi gồm 6 chữ số.")
	}
	id, c, t, err := m.caCuaEm(r, y.MaCa)
	if err != nil {
		return "", nil, TheCa{}, err
	}
	if tt, _ := c.TrangThai(); tt != truong.Cho && tt != truong.DangThi {
		return "", nil, TheCa{}, loiHTTP{ma: 409, loi: "Kỳ thi này đã kết thúc.", them: map[string]any{"ly_do": "het_ca"}}
	}
	if !c.CoSoBaoDanh(y.SBD) {
		return "", nil, TheCa{}, loiHTTP{ma: 404, loi: "Số báo danh này không có trong kỳ thi. Em kiểm tra đủ các số 0 ở đầu hoặc báo giám thị.", them: map[string]any{"ly_do": "chua_co"}}
	}
	return id, c, t, y.duGiaoDien(c)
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
	gioiHan := luotTraTrongTruong
	if quaInternet(r) {
		gioiHan = luotTraQuaInternet
	}
	if !m.chanDo.nhanLuot("ten:"+ip, gioiHan) {
		return nil, loi(429, "Tra cứu nhiều lần. Em chờ một phút rồi thử lại.")
	}
	id, c, t, err := m.caCuaPhieu(r, &y)
	if err != nil {
		return nil, err
	}
	lop := !t.VaoBangSBD && !t.CanMaRieng
	k := map[string]any{"can_ma_rieng": t.CanMaRieng, "can_lop": lop}
	if t.CanMaRieng && y.MaRieng == "" || lop && y.Lop == "" {
		return k, nil
	}
	ten, lopHoc, err := c.TenTruocKhiVao(y.thongTin(t, ip))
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
	k["ho_ten"], k["lop"], k["ca"], k["ten"], k["mon"], k["thoi_luong"] = ten, lopHoc, id, tt.Ten, tt.Mon, tt.ThoiLuong
	return k, nil
}
