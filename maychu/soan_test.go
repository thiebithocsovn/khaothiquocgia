package maychu

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
	"github.com/thiebithocsovn/khaothiquocgia/word"
)

func (x *mayThu) tho(pt, duong string, b []byte, tok string) (int, http.Header, []byte) {
	x.t.Helper()
	r, _ := http.NewRequest(pt, fmt.Sprintf("http://localhost:%d%s", x.http, duong), bytes.NewReader(b))
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	p, err := x.c.Do(r)
	if err != nil {
		x.t.Fatal(err)
	}
	defer p.Body.Close()
	raw, _ := io.ReadAll(p.Body)
	return p.StatusCode, p.Header, raw
}

// Trọn một ca thi soạn trên trang: nháp, đề Word, phiếu, mở ca có xác nhận, nộp tệp, trạm in, chấm tay.
func TestTronCaThiSoanTrenTrang(t *testing.T) {
	x := dungTruong(t)
	k, _ := x.ok("POST", "/api/tt/nhap", map[string]any{"gio_du_kien": time.Now()}, "")
	id := k["id"].(string)
	T := "/api/tt/ky/" + id
	k, _ = x.ok("GET", T, nil, "")
	if s := k["san_sang"].([]any); k["ten"] != "Kỳ thi mới" || s[0].(map[string]any)["chu"] != "Kỳ thi chưa có câu hỏi." {
		t.Fatalf("%v", k)
	}
	dau := k["dau"]
	x.ok("PATCH", T, map[string]any{"mon": "Tin học 8"}, "")
	k, _ = x.ok("PATCH", T, map[string]any{"cai_dat": map[string]any{"phieu": map[string]any{"giam_thi": "  Trần Thị   Mẫu "}}}, "")
	cd := k["cai_dat"].(map[string]any)
	if ph := cd["phieu"].(map[string]any); k["mon"] != "Tin học 8" || ph["giam_thi"] != "Trần Thị Mẫu" || ph["tu_in"] != true || cd["loai_hinh"] != "tai_truong" || cd["thang_10"] != true {
		t.Fatalf("sửa một trường làm mất trường khác: %v", k)
	}
	if k2, _ := x.ok("GET", T+"/dau", nil, ""); k2["dau"] == dau || k2["dau"] != k["dau"] {
		t.Error("dấu không đổi sau khi sửa")
	}
	if ma, _, _ := x.goi("PATCH", T, map[string]any{"phut": 0}, ""); ma != 400 {
		t.Error("nhận 0 phút")
	}
	f, loai := tepGui("de.docx", word.Mau(), nil)
	if k, _ = x.ok("POST", T+"/cau-hoi", f, loai); k["so"] != 7.0 {
		t.Fatal(k)
	}
	// Thêm rồi xóa một câu có mã độc.
	k, _ = x.ok("POST", T+"/cau", map[string]any{"viec": "luu", "cau": map[string]any{"loai": "TL", "nd": `<img src=x onerror=alert(1)>Viết`, "dap_an": "", "diem": 1}}, "")
	if k["so_cau"] != 8.0 {
		t.Fatal(k)
	}
	_, raw := x.ok("GET", T+"/cau-hoi", nil, "")
	if bytes.Contains(raw, []byte("onerror")) {
		t.Error("nội dung câu chưa được làm sạch")
	}
	ma := maCauCuoi(string(raw))
	x.ok("POST", T+"/cau", map[string]any{"viec": "xoa", "id": ma}, "")
	if st, k, _ := x.goi("POST", T+"/cau", map[string]any{"viec": "luu", "cau": map[string]any{"id": ma, "lan": 1, "loai": "TL", "nd": "x", "diem": 1}}, ""); st != 409 || k["ly_do"] != "da_xoa" {
		t.Error(st, k)
	}
	f, loai = tepGui("ds.xlsx", excel.MauThiSinh(6), nil)
	x.ok("POST", T+"/thi-sinh", f, loai)
	if st, k, _ := x.goi("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, ""); st != 400 {
		t.Error("mở được ca khi chưa trộn đề", k)
	}
	x.ok("POST", T+"/tron", map[string]any{}, "")
	st, k, _ := x.goi("POST", T+"/mo-ca", map[string]any{}, "")
	if st != 409 || len(k["canh_bao"].([]any)) != 2 { // thực hành, in đáp án
		t.Fatal(st, k)
	}
	k, _ = x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	maCa := k["ma"].(string)

	// Ca đang mở: đề khóa lại, riêng phiếu vẫn sửa được.
	if st, _, _ := x.goi("PATCH", T, map[string]any{"ten": "Đổi"}, ""); st != 400 {
		t.Error("đổi tên được khi ca đang mở")
	}
	if st, _, _ := x.goi("PATCH", T, map[string]any{"cai_dat": map[string]any{"lam_tron": true}}, ""); st != 400 {
		t.Error("đổi cách chấm được khi ca đang mở")
	}
	x.ok("PATCH", T, map[string]any{"cai_dat": map[string]any{"phieu": map[string]any{"giam_thi": "Lý Văn B", "truong": "TH & THCS Thử"}}}, "")

	if st, k, _ := x.goi("POST", "/api/ts/dang-nhap", map[string]string{"sbd": "000001", "ma_ca": maCa, "may": "cu", "lop": "9A"}, ""); st != 409 || k["ly_do"] != "giao_dien_cu" {
		t.Error("trang học sinh cũ vào được ca có câu nó không hiện", st, k)
	}
	vao := func(sbd string) string {
		k, raw := x.ok("POST", "/api/ts/dang-nhap", map[string]any{"sbd": sbd, "ma_ca": maCa, "may": "m" + sbd, "lop": "9A", "giao_dien": 360}, "")
		if bytes.Contains(raw, []byte("huong_dan")) || k["ca"].(map[string]any)["loai_hinh"] != "tai_truong" {
			t.Errorf("%s", raw)
		}
		return k["phien"].(string)
	}
	p1, p2 := vao("000001"), vao("000002")
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]string{"lenh": "mo_de"}, "")
	time.Sleep(10200 * time.Millisecond)

	tep := []byte("PK\x03\x04 bảng tính")
	if st, _, raw := x.tho("POST", "/api/ts/tep?c=7&ten=b%E1%BA%A3ng%20%C4%91i%E1%BB%83m.xlsx", tep, p1); st != 200 {
		t.Fatalf("%d %s", st, raw)
	}
	for _, y := range []struct {
		d  string
		b  []byte
		p  string
		ma int
	}{{"c=1&ten=a.txt", tep, p1, 400}, {"c=7&ten=a.exe", tep, p1, 400}, {"c=7&ten=a.txt", make([]byte, truong.TepLonNhat+10), p1, 400}, {"c=7&ten=a.txt", tep, "sai", 401}} {
		if st, _, raw := x.tho("POST", "/api/ts/tep?"+y.d, y.b, y.p); st != y.ma {
			t.Errorf("%s: %d %s", y.d, st, raw)
		}
	}
	x.ok("POST", "/api/ts/nhip", map[string]any{"tl": []map[string]any{{"c": 6, "l": 1, "g": strings.Repeat("Gọi x là vận tốc. ", 500)}, {"c": 7, "l": 2, "g": "bảng điểm.xlsx"}}, "nop": "tu_nop"}, p1)

	// Trạm in: chỉ có em 1, có tên giám thị vừa đổi, có điểm phần máy chấm.
	k, _ = x.ok("POST", "/api/ca/"+id+"/phieu-nop", map[string]string{"viec": "nhan"}, "")
	b := k["bai"].([]any)
	if len(b) != 1 || k["giam_thi"] != "Lý Văn B" || k["truong"] != "TH & THCS Thử" {
		t.Fatalf("%v", k)
	}
	if e := b[0].(map[string]any); e["sbd"] != "000001" || e["cho_cham"] != 2.0 || e["co_diem"] != true || len(e["cau"].([]any)) != 7 {
		t.Errorf("%v", e)
	}
	if k, _ = x.ok("POST", "/api/ca/"+id+"/phieu-nop", map[string]string{"viec": "nhan"}, ""); len(k["bai"].([]any)) != 0 {
		t.Error("in trùng phiếu")
	}
	if st, _, _ := x.goi("GET", "/api/ca/"+id+"/phieu-nop?sbd=000002", nil, ""); st != 400 {
		t.Error("in được phiếu của em chưa nộp")
	}
	// Đáp án đã mở để chấm, nhưng máy học sinh vẫn không nhận được gì về đáp án.
	if _, raw := x.ok("POST", "/api/ts/nhip", map[string]any{"khoa": true}, p2); bytes.Contains(raw, []byte("dap_an")) || bytes.Contains(raw, []byte("diem")) {
		t.Errorf("%s", raw)
	}

	_, raw = x.ok("GET", "/api/ca/"+id+"/cham-tay", nil, "")
	if !bytes.Contains(raw, []byte("bảng điểm.xlsx")) || !bytes.Contains(raw, []byte("Công thức AVERAGE")) {
		t.Fatalf("%s", raw)
	}
	i := strings.Index(string(raw), `"tep":[{"id":"`) + len(`"tep":[{"id":"`)
	st2, h, got := x.tho("GET", "/api/ca/"+id+"/tep/"+string(raw)[i:i+24], nil, "")
	if st2 != 200 || !bytes.Equal(got, tep) || h.Get("Content-Type") != "application/octet-stream" || !strings.HasPrefix(h.Get("Content-Disposition"), "attachment") {
		t.Errorf("%d %v %s", st2, h, got)
	}
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
	x.ok("POST", "/api/ca/"+id+"/cham-tay", map[string]any{"sbd": "000001", "c": 6, "diem": 2.5, "nhan_xet": "Thiếu thử lại"}, "")
	x.ok("POST", "/api/ca/"+id+"/cham-tay", map[string]any{"sbd": "000001", "c": 7, "diem": 3}, "")
	if st, _, _ := x.goi("POST", "/api/ca/"+id+"/cham-tay", map[string]any{"sbd": "000001", "c": 7, "diem": 3.5}, ""); st != 400 {
		t.Error("cho điểm vượt mức")
	}
	k, _ = x.ok("GET", "/api/ca/"+id+"/ket-qua", nil, "")
	if e := k["bai"].([]any)[0].(map[string]any); e["diem"] != 5.5 || e["cho_cham"] != nil || k["co_cham_tay"] != true {
		t.Errorf("%v", e)
	}
	// Điểm chấm tay sang tới bảng tổng hợp của phần soạn đề.
	x.cho(8*time.Second, func() bool {
		_, raw := x.ok("GET", T+"/bang-diem", nil, "")
		return bytes.Contains(raw, []byte(`"diem":5.5`))
	})
	if _, h, raw := x.tho("GET", "/api/ca/"+id+"/tram-in.cmd", nil, ""); !bytes.Contains(raw, []byte("--kiosk-printing")) || !strings.Contains(h.Get("Content-Disposition"), "Tram-in.cmd") {
		t.Errorf("%s", raw)
	}
	for _, d := range []string{"/bang-diem.xlsx", "/file-ket-qua"} {
		x.ok("GET", "/api/ca/"+id+d, nil, "")
	}
	x.ok("GET", T+"/file-bang-diem.xlsx", nil, "")
}

func maCauCuoi(s string) string {
	i := strings.LastIndex(s, `"id":"`) + 6
	return s[i : i+strings.Index(s[i:], `"`)]
}

func (x *mayThu) cho(han time.Duration, f func() bool) {
	x.t.Helper()
	for het := time.Now().Add(han); !f(); time.Sleep(200 * time.Millisecond) {
		if time.Now().After(het) {
			x.t.Fatal("chờ quá lâu")
		}
	}
}

func TestLinkGitHubDanVaoDungCa(t *testing.T) {
	x := dungTruong(t)
	k, _ := x.ok("POST", "/api/tt/nhap", map[string]any{}, "")
	id := k["id"].(string)
	link := func() map[string]any {
		k, _ := x.ok("GET", "/api/tt/ky/"+id+"/dau", nil, "")
		return k["git_hub"].(map[string]any)
	}
	if g := link(); g["link"] != trangGitHub+"giao-vien/#/thi/"+id || g["dia_chi"] != "" {
		t.Error(g)
	}
	x.m.suaChung(func(ch *CauHinh) error { ch.DiaChiNgoai = "thi.truong.edu.vn"; return nil })
	if g := link(); g["link"] != trangGitHub+"giao-vien/?may=thi.truong.edu.vn#/thi/"+id || g["khop"] != false {
		t.Error(g)
	}
	x.m.gitHub.mu.Lock()
	x.m.gitHub.dia = "thi.truong.edu.vn"
	x.m.gitHub.mu.Unlock()
	if g := link(); g["link"] != trangGitHub+"giao-vien/#/thi/"+id || g["khop"] != true {
		t.Error(g)
	}
	// Cửa sổ thứ hai vào qua địa chỉ Internet sửa, cửa sổ localhost thấy ngay.
	truoc, _ := x.ok("GET", "/api/tt/ky/"+id+"/dau", nil, "")
	r, _ := http.NewRequest("PATCH", fmt.Sprintf("http://127.0.0.1:%d/api/tt/ky/%s", x.http, id), strings.NewReader(`{"ten":"Sửa từ GitHub"}`))
	r.Host = "thi.truong.edu.vn"
	r.Header.Set("X-Forwarded-For", "113.160.0.9")
	r.Header.Set("Content-Type", "application/json")
	u, _ := http.NewRequest("GET", fmt.Sprintf("http://localhost:%d/", x.http), nil)
	for _, c := range x.c.Jar.Cookies(u.URL) {
		r.AddCookie(c)
	}
	p, err := http.DefaultClient.Do(r)
	if err != nil || p.StatusCode != 200 {
		t.Fatal(p, err)
	}
	p.Body.Close()
	sau, _ := x.ok("GET", "/api/tt/ky/"+id, nil, "")
	if sau["dau"] == truoc["dau"] || sau["ten"] != "Sửa từ GitHub" {
		t.Errorf("%v", sau["ten"])
	}
}
