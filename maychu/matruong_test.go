package maychu

import (
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
)

// Mã trường do trang trung tâm cấp hiện cùng một kiểu ở mọi nơi, và mã cũ trong file Excel vẫn dùng được.
func TestMaTruongTuTrungTam(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	x.noiTrungTam(g)
	x.truongMoi("THCS Hoa Sen", "sen")
	x.truongMoi("THCS Hoa Ban", "ban")
	a, b := x.idTruong("THCS Hoa Sen"), x.idTruong("THCS Hoa Ban")
	maCu := timTruong(x.m.CauHinh().Truong, a).Ma

	x.dongBoNgay() // trung tâm bản cũ không gửi mã: giữ nguyên
	if ma := timTruong(x.m.CauHinh().Truong, a).MaChung; ma != "" {
		t.Fatal(ma)
	}
	g.mu.Lock()
	g.maTr = map[string]string{a: "KT0007", b: "KT0008", "la": "KT0009"}
	g.mu.Unlock()
	x.dongBoNgay()
	ch := x.m.CauHinh()
	if timTruong(ch.Truong, a).MaChung != "KT0007" || timTruong(ch.Truong, b).MaChung != "KT0008" {
		t.Fatal(ch.Truong)
	}
	for _, ma := range []string{maCu, "KT0007", "kt0007"} {
		if tr := ch.khopTruong(trungtam.Truong{Ma: ma, Ten: "không khớp tên"}); tr == nil || tr.ID != a {
			t.Fatal("không nhận mã", ma)
		}
	}
	k, _ := x.dangNhap("sen").ok("GET", "/api/toi", nil, "")
	if k["ma_truong"] != "KT0007" {
		t.Fatal(k["ma_truong"])
	}
	// Mã đã có mà trung tâm gửi lại y nguyên thì không ghi cấu hình, không gọi thêm.
	g.mu.Lock()
	luot := g.luot
	g.mu.Unlock()
	x.dongBoNgay()
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.luot != luot+1 {
		t.Fatal("gọi thừa", g.luot-luot)
	}
}
