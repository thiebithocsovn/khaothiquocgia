package truong

import (
	"database/sql"
	"testing"
	"time"
)

// Dựng đúng thời điểm nguy hiểm: một máy học sinh đang giữ khóa bài của em đó và cần xem
// trạng thái ca, trong khi lượt ghi trước đó cũng cần khóa bài ấy và trưởng điểm vừa ra lệnh.
func khongTreo(t *testing.T, b *bo, lenh func() error) {
	t.Helper()
	bt := b.ca.bai["001"]
	bt.mu.Lock()
	b.ca.kho.xep(func(*sql.Tx, int64) error { return nil }, func() { bt.mu.Lock(); bt.mu.Unlock() })
	xong := make(chan error, 1)
	go func() { xong <- lenh() }()
	time.Sleep(700 * time.Millisecond)
	xem := make(chan struct{})
	go func() { b.ca.TrangThai(); bt.mu.Unlock(); close(xem) }()
	select {
	case err := <-xong:
		if err != nil {
			t.Fatal(err)
		}
		<-xem
	case <-time.After(5 * time.Second):
		t.Fatal("treo: lệnh của trưởng điểm và máy học sinh chờ lẫn nhau")
	}
}

func TestLenhCaKhongTreoKhiMayHocSinhDangGui(t *testing.T) {
	b := dungCa(t, 2)
	b.vao("001", "m1")
	khongTreo(t, b, func() error { return b.ca.MoDe(b.ma.MoDe, "tr") })
	khongTreo(t, b, func() error { return b.ca.CongGio([]string{"002"}, 5, "tr", "") })
}
