package maychu

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCongHocSinhTraTenRoiVao(t *testing.T) {
	x := dungTruong(t)
	em := x.trinhDuyetMoi()
	const tra = "/api/ts/tra-cuu"
	const vao = "/api/ts/dang-nhap"
	y := map[string]string{"sbd": "000001", "ma_ca": "123456"}
	if m, k, _ := em.goi("POST", tra, y, ""); m != 404 || k["ho_ten"] != nil {
		t.Fatal("chưa mở kỳ thi", m, k)
	}
	id, ma := x.moCaMau()
	_, c, _, _ := x.m.caTheoMa(ma)
	y["ma_ca"] = ma
	for ten, y := range map[string]map[string]string{
		"thiếu mã kỳ thi":        {"sbd": "000001"},
		"mã kỳ thi chưa đủ số":   {"sbd": "000001", "ma_ca": ma[:5]},
		"thiếu số báo danh":      {"sbd": " ", "ma_ca": ma},
		"số báo danh chưa đủ số": {"sbd": "1", "ma_ca": ma},
	} {
		if m, k, _ := em.goi("POST", tra, y, ""); m != 400 && m != 404 || k["ho_ten"] != nil || k["loi"] == nil {
			t.Fatal(ten, m, k)
		}
	}
	k, _ := em.ok("POST", tra, y, "")
	ten, lop := "", ""
	for _, s := range c.Phieu() {
		if s.SBD == y["sbd"] {
			ten, lop = s.HoTen, s.Lop
		}
	}
	if ten == "" || lop == "" || k["ho_ten"] != ten || k["lop"] != lop || k["ca"] != id || k["mon"] == nil || k["thoi_luong"] == nil || c.SoPhien() != 0 {
		t.Fatal("phải hiện đúng họ tên, lớp và chưa ghi nhận vào phòng", k)
	}
	for _, p := range []string{"phien", "ma", "ma_de", "ma_rieng", "ngay_sinh", "anh", "thi_sinh"} {
		if _, co := k[p]; co {
			t.Fatal("thừa thông tin", p)
		}
	}
	y["ca"], y["may"], y["ho_ten"] = id, "m1", "Sai tên"
	if m, _, _ := em.goi("POST", vao, y, ""); m != 409 || c.SoPhien() != 0 {
		t.Fatal("vào phòng khi tên không khớp", m)
	}
	y["ho_ten"] = ten
	k, _ = em.ok("POST", vao, y, "")
	if k["phien"] == nil || k["nhip"].(map[string]any)["trang_thai"] != "cho" || c.SoPhien() != 1 {
		t.Fatal("không vào đúng phòng chờ")
	}
	em.ok("POST", tra, y, "")
	em.ok("GET", "/api/ts/de", nil, k["phien"].(string))
	em.ok("POST", "/api/ts/nhip", map[string]any{}, k["phien"].(string))
	lenh := "/api/ca/" + id + "/lenh"
	x.ok("POST", lenh, map[string]string{"lenh": "mo_de"}, "")
	em.ok("POST", tra, map[string]string{"sbd": "000002", "ma_ca": ma}, "")
	x.ok("POST", lenh, map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	if m, k, _ := em.goi("POST", tra, y, ""); m != 409 || k["ho_ten"] != nil {
		t.Fatal("vẫn hiện tên sau khi kết thúc kỳ thi", m, k)
	}
}

func TestCongHocSinhBaoVeVaTrungCa(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	em := x.trinhDuyetMoi()
	const tra = "/api/ts/tra-cuu"
	duong := "/api/ca/" + id
	y := map[string]string{"sbd": "000001", "ma_ca": ma}
	x.ok("POST", duong+"/lenh", map[string]any{"lenh": "can_ma_rieng", "bat": true}, "")
	k, _ := em.ok("POST", tra, y, "")
	if k["ho_ten"] != nil || k["can_ma_rieng"] != true {
		t.Fatal("lộ tên khi chưa nhập mã riêng", k)
	}
	y["ma_rieng"] = "sai"
	if m, k, _ := em.goi("POST", tra, y, ""); m != 400 || k["ho_ten"] != nil {
		t.Fatal("không chặn mã sai", m, k)
	}
	p, _ := x.ok("GET", duong+"/phieu", nil, "")
	for _, em := range p["thi_sinh"].([]any) {
		s := em.(map[string]any)
		if s["sbd"] == y["sbd"] {
			y["ma_rieng"] = s["ma_rieng"].(string)
		}
	}
	k, _ = em.ok("POST", tra, y, "")
	y["ca"], y["ho_ten"] = id, k["ho_ten"].(string)
	// Ca khác cùng lúc có trùng số báo danh: mã kỳ thi cho biết em thuộc ca nào, không em nào bị chặn.
	id2, ma2 := x.moCaMau()
	k, _ = em.ok("POST", tra, map[string]string{"sbd": "000001", "ma_ca": ma2}, "")
	if k["ca"] != id2 || k["ho_ten"] == nil {
		t.Fatal("không vào được kỳ thi thứ hai", k)
	}
	// Đã xem tên ở ca này thì không vào nhầm sang ca kia được.
	if m, _, _ := em.goi("POST", "/api/ts/dang-nhap", map[string]string{"sbd": "000001", "ma_ca": ma2, "ca": id, "ho_ten": y["ho_ten"]}, ""); m != 409 {
		t.Fatal("vào nhầm kỳ thi", m)
	}
	em.ok("POST", "/api/ts/dang-nhap", y, "")
}

func TestCongHocSinhGioiHan(t *testing.T) {
	x := dungTruong(t)
	const d = "/api/ts/tra-cuu"
	r := httptest.NewRequest("POST", d, strings.NewReader("{}"))
	r.Header.Set("Origin", "https://ngoai.example")
	w := httptest.NewRecorder()
	x.m.Handler().ServeHTTP(w, r)
	if w.Code != 403 || w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("cho phép trang khác đọc tên")
	}
	for goc, duoc := range map[string]bool{"https://thiebithocsovn.github.io": true, "https://khaothiso.vercel.app": true, "https://khaothiso-abc.vercel.app": false, "http://khaothiso.vercel.app": false, "https://khaothiso.vercel.app.ngoai.example": false} {
		r := httptest.NewRequest("OPTIONS", d, nil)
		r.Header.Set("Origin", goc)
		w := httptest.NewRecorder()
		x.m.Handler().ServeHTTP(w, r)
		if co := w.Header().Get("Access-Control-Allow-Origin") == goc; co != duoc || co != (w.Code == 204) {
			t.Error(goc, w.Code, w.Header())
		}
	}
	// Cả phòng máy có thể ra mạng chung một địa chỉ, nên một lớp tra cùng lúc phải lọt hết.
	_, ma := x.moCaMau()
	for i := 1; i <= luotTraTrongTruong+1; i++ {
		m, _, _ := x.goi("POST", d, map[string]string{"sbd": "000001", "ma_ca": ma}, "")
		if i <= luotTraTrongTruong && m != 200 || i > luotTraTrongTruong && m != 429 {
			t.Fatal("giới hạn tra cứu", i, m)
		}
	}
}

// Dò mã kỳ thi bằng đường tra cứu cũng bị chặn như khi vào thi.
func TestTraCuuChanDoMa(t *testing.T) {
	x := dungTruong(t)
	for i := 1; i <= 61; i++ {
		m, _, _ := x.goi("POST", "/api/ts/tra-cuu", map[string]string{"sbd": "000001", "ma_ca": "111111"}, "")
		if i <= 60 && m != 404 || i > 60 && m != 429 {
			t.Fatal("chặn dò mã", i, m)
		}
	}
}
