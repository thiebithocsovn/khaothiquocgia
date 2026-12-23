package maychu

import (
	"net/http/httptest"
	"testing"
)

// Trang máy chủ hiện địa chỉ ngay khi mở chương trình, kể cả lúc chưa tạo tài khoản nào.
func TestMayNayHienDiaChi(t *testing.T) {
	x := bat(t, t.TempDir())
	k, _ := x.ok("GET", "/api/may-chu-nay", nil, "")
	if k["vai"] != "" || k["dia_chi"] == nil || k["may_khac"] != 0.0 {
		t.Fatal(k)
	}
	if ds, muon := k["dia_chi"].([]any), x.m.DiaChiThi(); len(ds) != len(muon) || len(ds) > 0 && ds[0] != muon[0] {
		t.Fatal("sai địa chỉ", ds, muon)
	}
	x.ok("POST", "/api/thiet-lap", map[string]string{"vai": VaiTatCa, "ho_ten": "Cô Quản Trị", "dang_nhap": "quantri", "mat_khau": mk}, "")
	if k, _ = x.trinhDuyetMoi().ok("GET", "/api/may-chu-nay", nil, ""); k["vai"] != VaiTatCa {
		t.Fatal("phải xem được khi chưa đăng nhập", k)
	}
}

// Chỉ người ngồi tại máy chủ mới xem được trang này và mở được tường lửa.
func TestMayNayChiTaiCho(t *testing.T) {
	x := dungTruong(t)
	h := x.m.Handler()
	goi := func(pt, khach, host string) int {
		r := httptest.NewRequest(pt, "https://"+host+"/api/may-chu-nay", nil)
		r.RemoteAddr = khach + ":5000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, pt := range []string{"GET", "POST"} {
		if ma := goi(pt, "192.168.5.9", "192.168.5.1"); ma != 403 {
			t.Fatal("máy khác xem được", pt, ma)
		}
		if ma := goi(pt, "127.0.0.1", "trang-la.example"); ma != 403 {
			t.Fatal("trang lạ mượn được trình duyệt", pt, ma)
		}
	}
	// Trang web lạ gửi thẳng tới localhost thì không qua được vì không phải dạng JSON.
	if ma := goi("POST", "127.0.0.1", "localhost"); ma != 415 {
		t.Fatal(ma)
	}
}

// Có máy khác trong mạng vào được thì trang báo ngay, để người dùng biết tường lửa đã thông.
func TestMayNayBietMayKhacVaoDuoc(t *testing.T) {
	x := dungTruong(t)
	xem := func() float64 { k, _ := x.ok("GET", "/api/may-chu-nay", nil, ""); return k["may_khac"].(float64) }
	if xem() != 0 {
		t.Fatal("chưa có máy nào")
	}
	r := httptest.NewRequest("GET", "http://192.168.5.1/hoc-sinh", nil)
	r.RemoteAddr = "192.168.5.9:5000"
	x.m.Handler().ServeHTTP(httptest.NewRecorder(), r)
	if xem() == 0 {
		t.Fatal("không nhận ra máy khác")
	}
}
