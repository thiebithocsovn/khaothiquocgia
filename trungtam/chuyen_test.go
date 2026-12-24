package trungtam

import (
	"strings"
	"testing"
	"time"
)

// Đề gửi sang máy chủ của trường khác: câu hỏi, đáp án và cài đặt đi theo; danh sách học sinh thì không.
func TestChuyenDeSangMayKhac(t *testing.T) {
	a, b := moThu(t), moThu(t)
	id, err := a.TaoMau(30, "co-lan")
	if err != nil {
		t.Fatal(err)
	}
	de, err := a.XuatDe(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Nguyễn Văn An", "co-lan"} {
		if strings.Contains(string(de), s) {
			t.Fatal("đề gửi đi có", s)
		}
	}
	gio := time.Date(2027, 1, 5, 7, 30, 0, 0, time.Local)
	moi, err := b.NhapDe(de, "quan-tri", gio)
	if err != nil {
		t.Fatal(err)
	}
	k, _ := a.Ky(id)
	x, err := b.Ky(moi)
	if err != nil || x.Ten != k.Ten || x.Mon != k.Mon || x.SoCau != k.SoCau || x.TongDiem != k.TongDiem || x.Chu != "quan-tri" || !x.GioDuKien.Equal(gio) || len(x.Lop) != 0 || x.DaTron {
		t.Fatalf("%v %+v", err, x)
	}
	ca, _ := a.CauHoi(id)
	cb, _ := b.CauHoi(moi)
	for i := range ca {
		if ca[i].NoiDung != cb[i].NoiDung || ca[i].DapAn != cb[i].DapAn || ca[i].Diem != cb[i].Diem {
			t.Fatalf("câu %d khác nhau", i+1)
		}
	}
}

func TestNhapDeLaBiTuChoi(t *testing.T) {
	b := moThu(t)
	for _, s := range []string{"", "{}", `{"ban":9,"ten":"x","mon":"y","cau_hoi":[{}]}`, `{"ban":1,"ten":"Đề","mon":"Tin","thoi_luong":2700,"so_ma_de":1,"ma_de_dau":101,"cau_hoi":[{"loai":"LA","nd":"x"}]}`} {
		if _, err := b.NhapDe([]byte(s), "qt", time.Now()); err == nil {
			t.Error("nhận cả đề hỏng:", s)
		}
	}
	id, err := b.NhapDe([]byte(`{"ban":1,"ten":"Đề","mon":"Tin","thoi_luong":2700,"so_ma_de":1,"ma_de_dau":101,"cau_hoi":[{"loai":"TN","nd":"<img src=x onerror=alert(1)>Hỏi","pa":[{"nd":"a"},{"nd":"b"}],"dap_an":"A","diem":1}]}`), "qt", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ds, _ := b.CauHoi(id)
	if len(ds) != 1 || strings.Contains(ds[0].NoiDung, "<img") || !strings.Contains(ds[0].NoiDung, "Hỏi") {
		t.Fatal(ds)
	}
}
