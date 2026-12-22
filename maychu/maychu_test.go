package maychu

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
)

type mayThu struct {
	t    *testing.T
	m    *MayChu
	dung context.CancelFunc
	xong chan struct{}
	dir  string
	c    *http.Client
	http int
	tls  int
}

func bat(t *testing.T, dir string, cong ...int) *mayThu {
	t.Helper()
	m, err := Mo(dir)
	if err != nil {
		t.Fatal(err)
	}
	nc, dung := context.WithCancel(context.Background())
	jar, _ := cookiejar.New(nil)
	x := &mayThu{t: t, m: m, dung: dung, xong: make(chan struct{}), dir: dir, c: &http.Client{Jar: jar, Timeout: 20 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}}
	san := make(chan struct{})
	c1, c2 := 0, 0
	if len(cong) == 2 {
		c1, c2 = cong[0], cong[1]
	}
	go func() {
		m.PhucVu(nc, []int{c1}, []int{c2}, func(string) { close(san) })
		close(x.xong)
	}()
	<-san
	x.http, x.tls = m.congHTTP, m.congHTTPS
	t.Cleanup(x.tat)
	return x
}

func (x *mayThu) tat() {
	select {
	case <-x.xong:
		return
	default:
	}
	x.dung()
	x.c.CloseIdleConnections()
	<-x.xong
	x.m.Dong()
}

func (x *mayThu) goi(pt, duong string, than any, tok string) (int, map[string]any, []byte) {
	x.t.Helper()
	var b io.Reader
	loai := "application/json"
	switch v := than.(type) {
	case nil:
	case *bytes.Buffer:
		b = v
		loai = tok
		tok = ""
	default:
		j, _ := json.Marshal(v)
		b = bytes.NewReader(j)
	}
	r, _ := http.NewRequest(pt, fmt.Sprintf("http://localhost:%d%s", x.http, duong), b)
	r.Header.Set("Content-Type", loai)
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	p, err := x.c.Do(r)
	if err != nil {
		x.t.Fatal(err)
	}
	defer p.Body.Close()
	raw, _ := io.ReadAll(p.Body)
	var k map[string]any
	json.Unmarshal(raw, &k)
	return p.StatusCode, k, raw
}

func (x *mayThu) ok(pt, duong string, than any, tok string) (map[string]any, []byte) {
	x.t.Helper()
	ma, k, raw := x.goi(pt, duong, than, tok)
	if ma != 200 {
		x.t.Fatalf("%s %s: %d %s", pt, duong, ma, raw)
	}
	return k, raw
}

func tepGui(ten string, b []byte, them map[string]string) (*bytes.Buffer, string) {
	var f bytes.Buffer
	w := multipart.NewWriter(&f)
	for k, v := range them {
		w.WriteField(k, v)
	}
	p, _ := w.CreateFormFile("file", ten)
	p.Write(b)
	w.Close()
	return &f, w.FormDataContentType()
}

const mk = "matkhau123"

// dungTruong bật một máy vai "tất cả", tạo kỳ thi mẫu và nạp gói đề vào.
func dungTruong(t *testing.T) (*mayThu, string, *trungtam.CacMa) {
	x := bat(t, t.TempDir())
	x.ok("POST", "/api/thiet-lap", map[string]string{"vai": VaiTatCa, "mat_khau": mk}, "")
	k, _ := x.ok("POST", "/api/tt/mau", map[string]string{}, "")
	id := k["id"].(string)
	_, raw := x.ok("GET", "/api/tt/ky/"+id+"/ma", nil, "")
	var ma trungtam.CacMa
	json.Unmarshal(raw, &ma)
	_, g := x.ok("GET", "/api/tt/ky/"+id+"/goi/MAU01", nil, "")
	b, loai := tepGui("g.goide", g, map[string]string{"ma": ma.Nap["MAU01"]})
	x.ok("POST", "/api/qt/nap-goi", b, loai)
	return x, id, &ma
}

func (x *mayThu) maRieng(sbd string) string {
	_, raw := x.ok("GET", "/api/qt/phieu", nil, "")
	var p struct {
		ThiSinh []struct {
			SBD     string `json:"sbd"`
			MaRieng string `json:"ma_rieng"`
		} `json:"thi_sinh"`
	}
	json.Unmarshal(raw, &p)
	for _, s := range p.ThiSinh {
		if s.SBD == sbd {
			return s.MaRieng
		}
	}
	x.t.Fatal("không có", sbd)
	return ""
}

func (x *mayThu) vaoThi(sbd string) string {
	k, _ := x.ok("POST", "/api/ts/dang-nhap", map[string]string{"sbd": sbd, "ma_rieng": x.maRieng(sbd), "may": "m" + sbd}, "")
	return k["phien"].(string)
}

func TestVongTronVenQuaWeb(t *testing.T) {
	x, id, ma := dungTruong(t)
	p := x.vaoThi("000001")
	if ma, _, de := x.goi("GET", "/api/ts/de", nil, p); ma != 200 || len(de) < 500 {
		t.Fatal("không tải được đề", ma)
	}
	if ma, _, _ := x.goi("GET", "/api/ts/de", nil, "bậy"); ma != 401 {
		t.Fatal("tải đề không cần phiên", ma)
	}
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "mo_de", "ma": ma.MoDe}, "")
	x.ok("POST", "/api/ts/nhip", map[string]any{"tl": []any{map[string]any{"c": 1, "l": 1, "g": "A"}}}, p)
	x.ok("POST", "/api/ts/nhip", map[string]any{"nop": "tu_nop"}, p)
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "mo_dap_an", "ma": ma.DapAn}, "")
	_, f := x.ok("GET", "/api/qt/file-ket-qua", nil, "")
	b, loai := tepGui("k.ketqua", f, nil)
	_, raw := x.ok("POST", "/api/tt/ky/"+id+"/ket-qua", b, loai)
	if !bytes.Contains(raw, []byte(`"so_bai":30`)) || !bytes.Contains(raw, []byte(`"lech_diem":0`)) {
		t.Fatalf("%s", raw)
	}
	x.ok("GET", "/api/tt/ky/"+id+"/file-bang-diem.xlsx", nil, "")
	x.ok("GET", "/api/qt/bang-diem.xlsx", nil, "")
}

func TestQuyenTruyCap(t *testing.T) {
	x, id, _ := dungTruong(t)
	khach := *x
	jar, _ := cookiejar.New(nil)
	khach.c = &http.Client{Jar: jar, Transport: x.c.Transport}
	for _, d := range []string{"/api/qt/tong-quan", "/api/qt/phieu", "/api/tt/ky", "/api/tt/ky/" + id + "/ma", "/api/gt/phong", "/api/qt/ket-qua", "/api/db/trang-thai", "/api/db/file"} {
		if ma, _, _ := khach.goi("GET", d, nil, ""); ma != 401 {
			t.Errorf("%s mở được khi chưa đăng nhập: %d", d, ma)
		}
	}
	if ma, _, _ := khach.goi("POST", "/api/thiet-lap", map[string]string{"vai": VaiChinh, "mat_khau": "12345678"}, ""); ma == 200 {
		t.Error("thiết lập lại được máy đã dùng")
	}
	// Giám thị phòng P01 không xem và không ra lệnh được cho phòng P02.
	khach.ok("POST", "/api/gt/dang-nhap", map[string]string{"phong": "P01", "ma": x.m.maPhong(id, "P01"), "ten": "Lan"}, "")
	_, raw := khach.ok("GET", "/api/gt/phong?phong=P02", nil, "")
	if bytes.Contains(raw, []byte(`"phong":"P02"`)) {
		t.Error("giám thị P01 xem được phòng P02")
	}
	if ma, _, _ := khach.goi("POST", "/api/gt/lenh", map[string]any{"lenh": "cong_gio", "sbd": []string{"000025"}, "phut": 5}, ""); ma != 403 {
		t.Error("giám thị P01 cộng giờ được cho phòng P02", ma)
	}
	khach.ok("POST", "/api/gt/lenh", map[string]any{"lenh": "cong_gio", "sbd": []string{"000001"}, "phut": 5}, "")
	if ma, _, _ := khach.goi("GET", "/api/qt/tong-quan", nil, ""); ma != 401 {
		t.Error("giám thị vào được trang quản trị")
	}
	// Trang trung tâm không mở được từ máy khác, dù đã có mật khẩu.
	r, _ := http.NewRequest("GET", fmt.Sprintf("http://localhost:%d/api/tt/ky", x.http), nil)
	r.Host = "192.168.1.10"
	p, _ := x.c.Do(r)
	if p.StatusCode == 200 {
		t.Error("trang trung tâm mở được bằng địa chỉ mạng")
	}
	p.Body.Close()
	// Địa chỉ http chỉ hiện trang cài chứng chỉ khi chưa cho phép thi thử bằng http.
	r, _ = http.NewRequest("GET", fmt.Sprintf("http://localhost:%d/api/ts/ca", x.http), nil)
	r.Host = "192.168.1.10"
	p, _ = x.c.Do(r)
	if p.StatusCode != 403 {
		t.Error("http từ máy khác phải bị chặn", p.StatusCode)
	}
	p.Body.Close()
}

func TestSaiMatKhauNhieuLan(t *testing.T) {
	x, _, _ := dungTruong(t)
	for i := 0; i < 8; i++ {
		x.goi("POST", "/api/qt/dang-nhap", map[string]string{"mat_khau": "sai"}, "")
	}
	if ma, _, _ := x.goi("POST", "/api/qt/dang-nhap", map[string]string{"mat_khau": mk}, ""); ma != 429 {
		t.Fatal("dò mật khẩu không bị chặn", ma)
	}
}

func cho(t *testing.T, gi string, f func() bool) {
	t.Helper()
	for i := 0; i < 150; i++ {
		if f() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("chờ mãi không thấy:", gi)
}

func TestMayDuPhongGhepChepVaTiepQuan(t *testing.T) {
	x, id, ma := dungTruong(t)
	k, _ := x.ok("POST", "/api/qt/lenh", map[string]string{"lenh": "tao_ma_ghep"}, "")
	maGhep := k["ma"].(string)

	d := bat(t, t.TempDir())
	diaChi := fmt.Sprintf("127.0.0.1:%d", x.tls)
	if ma, _, _ := d.goi("POST", "/api/thiet-lap", map[string]string{"vai": VaiDuPhong, "dia_chi": diaChi, "ma_ghep": "000000000000"}, ""); ma == 200 {
		t.Fatal("mã ghép sai mà vẫn ghép được")
	}
	d.ok("POST", "/api/thiet-lap", map[string]string{"vai": VaiDuPhong, "dia_chi": diaChi, "ma_ghep": maGhep}, "")

	p := x.vaoThi("000001")
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "mo_de", "ma": ma.MoDe}, "")
	x.ok("POST", "/api/ts/nhip", map[string]any{"tl": []any{map[string]any{"c": 1, "l": 1, "g": "A"}}}, p)
	x.ok("POST", "/api/gt/lenh", map[string]any{"lenh": "cong_gio", "sbd": []string{"000001"}, "phut": 7}, "")
	khop := func() bool {
		d.m.mu.RLock()
		defer d.m.mu.RUnlock()
		b := d.m.banSao[id]
		return b != nil && b.Rev() == x.m.ca[id].Rev()
	}
	cho(t, "bản sao khớp", khop)
	// Có thay đổi sau lần chép đầu: phải đi bằng đường chép phần thay đổi.
	x.ok("POST", "/api/ts/nhip", map[string]any{"tl": []any{map[string]any{"c": 2, "l": 2, "g": "B"}, map[string]any{"c": 1, "l": 3, "g": "C"}}}, p)
	cho(t, "bản sao khớp lần hai", khop)

	if ma, k, _ := d.goi("POST", "/api/ts/nhip", map[string]any{}, p); ma != 503 || k["ly_do"] != "du_phong" {
		t.Fatal("máy dự phòng nhận bài khi chưa tiếp quản", ma, k)
	}
	if ma, _, _ := d.goi("POST", "/api/qt/lenh", map[string]string{"lenh": "tiep_quan"}, ""); ma != 409 {
		t.Fatal("máy chính còn chạy mà tiếp quản được", ma)
	}
	dsMay := func() int {
		k, _ := x.ok("POST", "/api/ts/dang-nhap", map[string]string{"sbd": "000002", "ma_rieng": x.maRieng("000002"), "may": "m2"}, "")
		return len(k["may_chu"].([]any))
	}
	if dsMay() != 1 {
		t.Fatal("máy học sinh không được báo địa chỉ máy dự phòng")
	}
	congTLS, congHTTP := x.tls, x.http
	x.tat()

	d.ok("POST", "/api/qt/lenh", map[string]string{"lenh": "tiep_quan"}, "")
	k, _ = d.ok("POST", "/api/ts/nhip", map[string]any{"tl": []any{map[string]any{"c": 3, "l": 4, "g": "D"}}}, p)
	if k["so_luu"].(float64) != 3 || k["cong_gio"].(float64) != 420000 || k["nhiem_ky"].(float64) != 2 {
		t.Fatalf("sau tiếp quản: %v", k)
	}
	// Mật khẩu và mã phòng giám thị dùng lại được trên máy dự phòng.
	d.ok("POST", "/api/qt/dang-nhap", map[string]string{"mat_khau": mk}, "")
	d.ok("POST", "/api/gt/dang-nhap", map[string]string{"phong": "P01", "ma": x.m.maPhong(id, "P01")}, "")

	// Ai đó bật lại máy chính cũ: nó phải tự nhận ra mình đã bị thay thế.
	y := bat(t, x.dir, congTLS, congHTTP)
	if ma, k, _ := y.goi("POST", "/api/ts/nhip", map[string]any{}, p); ma != 503 || k["ly_do"] != "bi_thay_the" {
		t.Fatal("máy chính cũ vẫn nhận bài sau khi bị thay thế", ma, k)
	}
}

func TestFileCaiMay(t *testing.T) {
	x, _, _ := dungTruong(t)
	_, raw := x.ok("GET", "/cai-dat/cai-may-thi.bat", nil, "")
	s := string(raw)
	if !strings.Contains(s, "certutil -addstore -f Root") || !strings.Contains(s, "echo -----BEGIN CERTIFICATE-----") || strings.Contains(s, "PRIVATE") || strings.Contains(s, "%!") {
		t.Fatal(s)
	}
	if strings.Count(s, "\n") != strings.Count(s, "\r\n") {
		t.Fatal("file .bat phải xuống dòng kiểu Windows")
	}
}
