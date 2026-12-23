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
	y := map[string]string{"sbd": "000001"}
	if m, k, _ := em.goi("POST", tra, y, ""); m != 404 || k["ho_ten"] != nil {
		t.Fatal("chưa mở ca", m, k)
	}
	id, ma := x.moCaMau()
	_, c, _, _ := x.m.caTheoMa(ma)
	if m, k, _ := em.goi("POST", tra, map[string]string{"sbd": "1"}, ""); m != 404 || k["ho_ten"] != nil {
		t.Fatal("khớp khi chưa gõ đủ số", m, k)
	}
	k, _ := em.ok("POST", tra, y, "")
	ten := ""
	for _, s := range c.Phieu() {
		if s.SBD == y["sbd"] {
			ten = s.HoTen
		}
	}
	if ten == "" || k["ho_ten"] != ten || k["ca"] != id || k["mon"] == nil || c.SoPhien() != 0 {
		t.Fatal("tra họ tên phải khớp và chưa ghi nhận vào phòng", k)
	}
	for _, p := range []string{"phien", "ma", "ma_de", "ma_rieng", "ngay_sinh", "anh", "lop", "thi_sinh"} {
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
	em.ok("POST", tra, map[string]string{"sbd": "000002"}, "")
	x.ok("POST", lenh, map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	if m, k, _ := em.goi("POST", tra, y, ""); m != 404 || k["ho_ten"] != nil {
		t.Fatal("vẫn hiện tên sau khi kết thúc ca", m, k)
	}
}

func TestCongHocSinhBaoVeVaTrungCa(t *testing.T) {
	x := dungTruong(t)
	id, _ := x.moCaMau()
	em := x.trinhDuyetMoi()
	const tra = "/api/ts/tra-cuu"
	duong := "/api/ca/" + id
	y := map[string]string{"sbd": "000001"}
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
	id2, _ := x.moCaMau()
	for _, d := range []string{tra, "/api/ts/dang-nhap"} {
		if m, k, _ := em.goi("POST", d, y, ""); m != 409 || k["ly_do"] != "trung_ca" || k["ho_ten"] != nil {
			t.Fatal("chọn nhầm ca khi trùng số báo danh", d, m, k)
		}
	}
	x.ok("POST", "/api/ca/"+id2+"/lenh", map[string]string{"lenh": "dong"}, "")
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
	for i := 1; i <= 25; i++ {
		m, _, _ := x.goi("POST", d, map[string]string{"sbd": "111111"}, "")
		if i < 25 && m != 404 || i == 25 && m != 429 {
			t.Fatal("giới hạn tra cứu", i, m)
		}
	}
}
