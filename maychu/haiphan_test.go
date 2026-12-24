package maychu

import (
	"bytes"
	"strings"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/word"
)

// Đi trọn đường mạng: nộp trắc nghiệm, nhận khóa phần thực hành, nộp tệp, giám thị mở lại phần đầu.
func TestNopTracNghiemRoiMoiLamThucHanh(t *testing.T) {
	x := dungTruong(t)
	gio := x.chinhGio()
	id := x.kyMoi()
	T := "/api/tt/ky/" + id
	x.guiTep(T+"/them-lop", dsLop("6A", 2), nil)
	f, loai := tepGui("de.docx", word.Mau(), nil) // câu 7 là thực hành
	x.ok("POST", T+"/cau-hoi", f, loai)
	x.ok("POST", T+"/tron", nil, "")
	k, _ := x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	ca := k["ca"].([]any)[0].(map[string]any)
	ky, ma := ca["ky"].(string), ca["ma"].(string)
	x.ok("POST", "/api/ca/"+ky+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	if n, _, raw := x.goi("POST", "/api/ts/tra-cuu", map[string]any{"ma_ca": ma, "sbd": "01", "giao_dien": 3110}, ""); n != 409 || !strings.Contains(string(raw), "giao_dien_cu") {
		t.Fatal("trang học sinh cũ không biết nộp từng phần mà vẫn vào được", n, string(raw))
	}
	p := x.vaoMoi(ma, "01")
	k, _ = x.ok("POST", "/api/ts/nhip", map[string]any{"khoa": true, "lam": true}, p)
	if k["hai_phan"] != true || k["khoa"] == nil || k["khoa_th"] != nil || k["phan1_luc"] != nil {
		t.Fatal(k)
	}
	if st, _, raw := x.tho("POST", "/api/ts/tep?c=7&ten=a.xlsx", []byte("x"), p); st != 400 || !bytes.Contains(raw, []byte("nộp phần trắc nghiệm trước")) {
		t.Fatal(st, string(raw))
	}
	gio.Add(60_000)
	k, _ = x.ok("POST", "/api/ts/nhip", map[string]any{"nop_phan1": true, "tl": []map[string]any{{"c": 6, "l": 1, "g": "bài tự luận"}}}, p)
	if k["khoa_th"] == nil || k["phan1_luc"] != k["gio"] || k["nop_luc"].(float64) != 0 {
		t.Fatal(k)
	}
	if st, _, raw := x.tho("POST", "/api/ts/tep?c=7&ten=a.xlsx", []byte("x"), p); st != 200 {
		t.Fatal(st, string(raw))
	}
	k, _ = x.ok("GET", "/api/gt/"+ky+"/phong?trang=1&loc=thuc_hanh", nil, "")
	if em := k["em"].([]any); len(em) != 1 || em[0].(map[string]any)["phan1_luc"].(float64) == 0 || k["dem"].(map[string]any)["thuc_hanh"] != 1.0 {
		t.Fatal(k)
	}
	x.ok("POST", "/api/gt/"+ky+"/lenh", map[string]any{"lenh": "mo_lai_phan1", "sbd": []string{"01"}}, "")
	k, _ = x.ok("POST", "/api/ts/nhip", map[string]any{}, p)
	if k["phan1_luc"] != nil || k["hai_phan"] != true {
		t.Fatal(k)
	}
}
