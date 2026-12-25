package maychu

import "testing"

func TestMotNghinThiSinhCungCa(t *testing.T) {
	if testing.Short() {
		t.Skip("bỏ qua kỳ thi lớn khi kiểm thử nhanh")
	}
	if err := ThuTai(1000, t.Logf); err != nil {
		t.Fatal(err)
	}
}
