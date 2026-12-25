package noidung

import "testing"

func TestTieuDeBienBan(t *testing.T) {
	for ten, muon := range map[string]string{
		"Giữa kì I":           "BIÊN BẢN TỔNG HỢP KẾT QUẢ KỲ THI GIỮA KÌ I",
		"Kỳ thi học kỳ I":     "BIÊN BẢN TỔNG HỢP KẾT QUẢ KỲ THI HỌC KỲ I",
		"KỲ THI  thử lớp 9  ": "BIÊN BẢN TỔNG HỢP KẾT QUẢ KỲ THI THỬ LỚP 9",
		"":                    "BIÊN BẢN TỔNG HỢP KẾT QUẢ KỲ THI",
	} {
		if g := TieuDeBienBan(ten); g != muon {
			t.Errorf("%q: %q", ten, g)
		}
	}
}

func TestTenKyThiCu(t *testing.T) {
	for ten, muon := range map[string]string{
		"Ca thi mới": "Kỳ thi mới", "Ca thi thử": "Kỳ thi thử", "Ca thi thử (2)": "Kỳ thi thử (2)",
		"Ca thi số 1 của cô Hoa": "Ca thi số 1 của cô Hoa", "Giữa kì I": "Giữa kì I", // tên người dùng tự gõ thì giữ nguyên
	} {
		if g := TenKyThi(ten); g != muon {
			t.Errorf("%q: %q", ten, g)
		}
	}
	if g := TieuDeBienBan("Ca thi số 1"); g != "BIÊN BẢN TỔNG HỢP KẾT QUẢ KỲ THI SỐ 1" {
		t.Error(g)
	}
}
