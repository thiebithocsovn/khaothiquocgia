package maychu

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"regexp"
	"strings"
)

/*
Các trường ở xa vào máy chủ qua Internet bằng một đường hầm (Cloudflare Tunnel, Tailscale Funnel…) chạy ngay trên máy
chủ. Đường hầm lo phần mã hóa và chứng chỉ, nên máy học sinh và máy giáo viên chỉ cần trình duyệt. Yêu cầu đi qua đường
hầm đến từ chính máy này (127.0.0.1) và mang tên miền công khai; ở đây trả lại cho nó địa chỉ thật của người gọi, để
việc chặn dò mật khẩu và nhật ký tính đúng từng người.
*/

type khoaInternet struct{}

func quaInternet(r *http.Request) bool { return r.Context().Value(khoaInternet{}) != nil }

var tenMien = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,24}$`)

// gonTenMien lấy tên miền từ thứ người dùng dán vào: có hay không có https:// và dấu gạch chéo đều được.
func gonTenMien(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://")
	s, _, _ = strings.Cut(s, "/")
	return s
}

func tenMay(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.ToLower(host)
}

// diaChiInternet trả về địa chỉ https cho người ở xa, hoặc chuỗi trống.
func (m *MayChu) diaChiInternet() string {
	if d := m.CauHinh().DiaChiNgoai; d != "" {
		return "https://" + d
	}
	if d := m.ham.ten(); d != "" {
		return "https://" + d
	}
	return ""
}

func (m *MayChu) quaDuongHam(r *http.Request) *http.Request {
	if r.TLS != nil {
		return r
	}
	ip := net.ParseIP(ipKhach(r))
	if ip == nil || !ip.IsLoopback() {
		return r
	}
	ten := tenMay(r.Host)
	xff := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	khach := net.ParseIP(strings.TrimSpace(xff[len(xff)-1])) // địa chỉ do đường hầm ghi nằm cuối; phần trước người gọi tự khai được
	if ten == "" || ten != m.CauHinh().DiaChiNgoai && ten != m.ham.ten() {
		if khach != nil && tenMien.MatchString(ten) {
			m.ngoaiThay.Store(ten) // có đường hầm mà chưa khai báo: gợi ý cho quản trị ở mục Máy chủ
		}
		return r
	}
	r = r.WithContext(context.WithValue(r.Context(), khoaInternet{}, true))
	if khach != nil {
		r.RemoteAddr = net.JoinHostPort(khach.String(), "0")
	}
	r.TLS = &tls.ConnectionState{} // chặng từ người dùng đến đường hầm đã mã hóa
	return r
}

func (m *MayChu) duongVao() map[string]any {
	k := map[string]any{"dia_chi": m.diaChiInternet(), "ten": m.CauHinh().DiaChiNgoai, "tam": m.ham.trangThai()}
	if s, _ := m.ngoaiThay.Load().(string); s != "" && s != m.CauHinh().DiaChiNgoai && s != m.ham.ten() {
		k["thay"] = s
	}
	if k["ten"] != "" {
		go m.gitHub.xem()
	}
	d := m.gitHub.dangGhi()
	k["git_hub"] = map[string]any{"link": trangGitHub, "sua": suaGitHub, "dang_ghi": d, "khop": d != "" && d == k["ten"]}
	return k
}
