package maychu

import "slices"

// cacTinh là 34 tỉnh, thành phố từ ngày 1/7/2025, xếp theo bảng chữ cái.
var cacTinh = []string{
	"An Giang", "Bắc Ninh", "Cà Mau", "Cần Thơ", "Cao Bằng", "Đà Nẵng", "Đắk Lắk", "Điện Biên", "Đồng Nai", "Đồng Tháp", "Gia Lai", "Hà Nội",
	"Hà Tĩnh", "Hải Phòng", "Huế", "Hưng Yên", "Khánh Hòa", "Lai Châu", "Lâm Đồng", "Lạng Sơn", "Lào Cai", "Nghệ An", "Ninh Bình", "Phú Thọ",
	"Quảng Ngãi", "Quảng Ninh", "Quảng Trị", "Sơn La", "Tây Ninh", "Thái Nguyên", "Thanh Hóa", "Thành phố Hồ Chí Minh", "Tuyên Quang", "Vĩnh Long",
}

var errTinh = loi(400, "Chọn tỉnh, thành phố trong danh sách.")

func tinhHopLe(s string) bool { return s == "" || slices.Contains(cacTinh, s) }

// kiemCapHoc nhận cấp học giáo viên khai; trống là chưa khai.
func kiemCapHoc(s string) (string, error) {
	switch s {
	case "", "tieu_hoc", "thcs", "thpt":
		return s, nil
	}
	return "", loi(400, "Cấp học không có trong danh sách.")
}
