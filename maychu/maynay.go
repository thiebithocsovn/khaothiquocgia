package maychu

import (
	"net"
	"net/http"

	"github.com/thiebithocsovn/khaothiquocgia/may"
)

// mayNay là phần cho trang máy chủ (/may-chu), trang đầu tiên hiện ra khi mở chương trình. Người ngồi tại máy chưa cần
// đăng nhập vẫn thấy địa chỉ để đưa cho học sinh. Máy khác không xem được.
func (m *MayChu) mayNay(w http.ResponseWriter, r *http.Request) (any, error) {
	if !taiCho(r) {
		return nil, loi(403, "Trang này chỉ xem được ngay trên máy đang chạy KhaoThi.exe.")
	}
	k := map[string]any{"dia_chi": m.DiaChiThi(), "ngoai": m.diaChiInternet(), "may_khac": m.mayKhac.Load(), "tuong_lua": may.CoTuongLua, "trung_tam": m.gocTrungTam}
	m.mu.RLock()
	defer m.mu.RUnlock()
	k["vai"], k["ten"], k["chi_https"] = m.ch.Vai, m.ch.TrangChu.TenTruong, m.ch.ChiHTTPS
	if len(m.ip) > 0 {
		k["dia_chi_gv"] = "https://" + m.ip[0].String() + congChu(m.congHTTPS, 443) + "/giao-vien"
	}
	return k, nil
}

// moTuongLua xin Windows cho máy khác trong mạng nội bộ gọi tới chương trình. Windows tự hỏi lại người dùng.
func (m *MayChu) moTuongLua(w http.ResponseWriter, r *http.Request) (any, error) {
	if !taiCho(r) {
		return nil, loi(403, "Việc này chỉ làm được ngay trên máy đang chạy KhaoThi.exe.")
	}
	if err := docJSON(r, &struct{}{}); err != nil {
		return nil, err
	}
	if err := may.XinMoTuongLua(); err != nil {
		return nil, loi(400, "Windows chưa cho phép. Bấm lại rồi chọn “Yes” hoặc “Có” khi Windows hỏi. Máy cần quyền quản trị thì nhờ người quản lý máy.")
	}
	return nil, nil
}

// ghiMayKhac nhớ lần gần nhất có máy khác trong mạng nội bộ gọi được tới đây: bằng chứng là mạng và tường lửa đã thông.
func (m *MayChu) ghiMayKhac(r *http.Request) {
	luc := m.gio()
	if luc-m.mayKhac.Load() < 5000 || quaInternet(r) {
		return
	}
	ip := net.ParseIP(ipKhach(r))
	if ip == nil || !ip.IsPrivate() {
		return
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, x := range m.ip {
		if x.Equal(ip) {
			return
		}
	}
	m.mayKhac.Store(luc)
}
