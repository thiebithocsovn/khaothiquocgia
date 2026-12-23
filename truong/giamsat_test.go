package truong

import "testing"

func TestKhoaTim(t *testing.T) {
	if khoaTim(" ĐỖ   Thị Huyền   6A ") != "do thi huyen 6a" {
		t.Fatal("không tìm được tên không dấu")
	}
}
