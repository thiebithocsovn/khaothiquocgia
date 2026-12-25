package noidung

import (
	"regexp"
	"strings"
)

var dauKyThi = regexp.MustCompile(`(?i)^\s*(kỳ|kì|ca)\s+thi\s+`)

// TenKyThi đổi tên mặc định của các bản trước 3.21.0 (“Ca thi mới”, “Ca thi thử”) sang cách gọi “Kỳ thi”. Tên người dùng tự đặt giữ nguyên.
func TenKyThi(ten string) string {
	for _, cu := range []string{"Ca thi mới", "Ca thi thử"} {
		if duoi, co := strings.CutPrefix(ten, cu); co && (duoi == "" || duoi[0] == ' ') {
			return "Kỳ thi " + strings.TrimPrefix(cu, "Ca thi ") + duoi
		}
	}
	return ten
}

// TieuDeBienBan là tên của biên bản và bảng điểm in ra. Tên đã bắt đầu bằng “Kỳ thi” thì không lặp lại hai chữ đó.
func TieuDeBienBan(ten string) string {
	return strings.TrimSpace("BIÊN BẢN TỔNG HỢP KẾT QUẢ KỲ THI " + strings.ToUpper(strings.Join(strings.Fields(dauKyThi.ReplaceAllString(ten, "")), " ")))
}
