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
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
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
	m.gitHub.goc = "http://127.0.0.1:1/" // kiểm thử không gọi ra Internet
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

// dungTruong bật một máy vai "tất cả" với tài khoản quản trị đang đăng nhập.
func dungTruong(t *testing.T) *mayThu {
	x := bat(t, t.TempDir())
	x.ok("POST", "/api/thiet-lap", map[string]string{"vai": VaiTatCa, "ho_ten": "Cô Quản Trị", "dang_nhap": "quantri", "mat_khau": mk}, "")
	return x
}

// gioChung chọn cách cả ca bắt đầu và hết giờ cùng lúc, thay cho giờ riêng từng em.
func (x *mayThu) gioChung(id string) {
	x.t.Helper()
	x.ok("PATCH", "/api/tt/ky/"+id, map[string]any{"cai_dat": map[string]bool{"gio_chung": true}}, "")
}

// moCaMau tạo kỳ thi mẫu tính giờ chung cả ca và mở ca, trả về kỳ thi và mã vào thi.
func (x *mayThu) moCaMau() (id, ma string) {
	x.t.Helper()
	k, _ := x.ok("POST", "/api/tt/mau", map[string]string{}, "")
	id = k["id"].(string)
	x.gioChung(id)
	k, _ = x.ok("POST", "/api/tt/ky/"+id+"/mo-ca", map[string]string{}, "")
	return id, k["ma"].(string)
}

// trinhDuyetMoi là một máy khác, chưa đăng nhập gì.
func (x *mayThu) trinhDuyetMoi() *mayThu {
	y := *x
	jar, _ := cookiejar.New(nil)
	y.c = &http.Client{Jar: jar, Timeout: 20 * time.Second, Transport: x.c.Transport}
	return &y
}

// giaoVien đăng ký một giáo viên, quản trị x duyệt, rồi đăng nhập ở trình duyệt mới.
func (x *mayThu) giaoVien(ten string) *mayThu {
	x.t.Helper()
	y := x.trinhDuyetMoi()
	y.ok("POST", "/api/gv/dang-ky", map[string]string{"ho_ten": "Thầy " + ten, "dang_nhap": ten + "@truong.vn", "mat_khau": mk}, "")
	k, _ := x.ok("GET", "/api/gv/tai-khoan", nil, "")
	for _, t := range k["ds"].([]any) {
		if t := t.(map[string]any); t["dang_nhap"] == ten+"@truong.vn" {
			x.ok("POST", "/api/gv/tai-khoan", map[string]any{"id": t["id"], "lenh": "duyet"}, "")
		}
	}
	y.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": ten + "@truong.vn", "mat_khau": mk}, "")
	return y
}

func (x *mayThu) vaoThi(maCa, sbd string) string {
	x.t.Helper()
	k, _ := x.ok("POST", "/api/ts/dang-nhap", map[string]string{"ma_ca": maCa, "sbd": sbd, "lop": x.lop(maCa, sbd), "may": "m" + sbd}, "")
	return k["phien"].(string)
}

func (x *mayThu) lop(maCa, sbd string) string {
	_, c, _, _ := x.m.caTheoMa(maCa)
	for _, s := range c.Phieu() {
		if s.SBD == sbd {
			return s.Lop
		}
	}
	x.t.Fatal("không có", sbd)
	return ""
}

func lam(c int, l int64, g string) map[string]any {
	return map[string]any{"tl": []any{map[string]any{"c": c, "l": l, "g": g}}}
}

func TestVongTronVenQuaWeb(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	k, _ := x.ok("GET", "/api/ts/ca?ma="+ma, nil, "")
	if k["ten"] != "Kỳ thi thử" || k["trang_thai"] != "cho" {
		t.Fatal(k)
	}
	p := x.vaoThi(ma, "000001")
	if ma, _, de := x.goi("GET", "/api/ts/de", nil, p); ma != 200 || len(de) < 500 {
		t.Fatal("không tải được đề", ma)
	}
	for _, sai := range []string{"bậy", id + ".bậy", strings.SplitN(p, ".", 2)[1]} {
		if ma, _, _ := x.goi("GET", "/api/ts/de", nil, sai); ma != 401 {
			t.Fatal("tải đề được bằng phiên sai", ma)
		}
	}
	lenh := "/api/ca/" + id + "/lenh"
	x.ok("POST", lenh, map[string]any{"lenh": "mo_de"}, "")
	x.ok("POST", "/api/ts/nhip", lam(1, 1, "A"), p)
	x.ok("POST", "/api/ts/nhip", map[string]any{"nop": "tu_nop"}, p)
	if ma, _, _ := x.goi("PUT", "/api/tt/ky/"+id, map[string]any{"ten": "Đổi", "phut": 45, "so_ma_de": 4, "ma_de_dau": 101}, ""); ma != 400 {
		t.Fatal("sửa được đề khi kỳ thi đang mở", ma)
	}
	x.ok("POST", lenh, map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	x.ok("POST", lenh, map[string]any{"lenh": "mo_dap_an"}, "")
	_, raw := x.ok("GET", "/api/tt/ky/"+id, nil, "")
	if !bytes.Contains(raw, []byte(`"so_bai":30`)) {
		t.Fatalf("chấm xong mà phần soạn đề chưa có kết quả: %s", raw)
	}
	x.ok("GET", "/api/tt/ky/"+id+"/file-bang-diem.xlsx", nil, "")
	x.ok("GET", "/api/ca/"+id+"/bang-diem.xlsx", nil, "")
	x.ok("GET", "/api/ca/"+id+"/file-ket-qua", nil, "")
}

// Hai giáo viên thi cùng lúc trên một máy chủ, hai lớp có số báo danh trùng nhau.
func TestNhieuCaCungLuc(t *testing.T) {
	x := dungTruong(t)
	a, b := x.giaoVien("an"), x.giaoVien("binh")
	idA, maA := a.moCaMau()
	idB, maB := b.moCaMau()
	if maA == maB {
		t.Fatal("hai kỳ thi trùng mã")
	}
	pA, pB := x.vaoThi(maA, "000001"), x.vaoThi(maB, "000001")
	a.ok("POST", "/api/ca/"+idA+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	k, _ := x.ok("POST", "/api/ts/nhip", lam(1, 1, "A"), pA)
	if k["trang_thai"] != "dang_thi" || k["so_luu"].(float64) != 1 {
		t.Fatal(k)
	}
	k, _ = x.ok("POST", "/api/ts/nhip", map[string]any{}, pB)
	if k["trang_thai"] != "cho" || k["so_luu"].(float64) != 0 {
		t.Fatal("kỳ thi của giáo viên kia bị ảnh hưởng:", k)
	}
	// Phiên của ca A mang sang ca B thì không dùng được.
	if ma, _, _ := x.goi("POST", "/api/ts/nhip", map[string]any{}, idB+"."+strings.SplitN(pA, ".", 2)[1]); ma != 401 {
		t.Fatal(ma)
	}
	// Giáo viên chỉ thấy việc của mình, quản trị thấy cả hai.
	for _, c := range []struct {
		y *mayThu
		n int
	}{{a, 1}, {b, 1}, {x, 2}} {
		k, _ := c.y.ok("GET", "/api/gv/viec", nil, "")
		if n := len(k["ds"].([]any)); n != c.n {
			t.Errorf("thấy %d kỳ thi, phải là %d", n, c.n)
		}
	}
	for _, d := range []string{"/api/ca/" + idA, "/api/ca/" + idA + "/phieu", "/api/ca/" + idA + "/ket-qua", "/api/ca/" + idA + "/bang-diem.xlsx", "/api/tt/ky/" + idA, "/api/tt/ky/" + idA + "/ma", "/api/tt/ky/" + idA + "/cau-hoi", "/api/tt/ky/" + idA + "/de/101", "/api/gt/" + idA + "/phong"} {
		if ma, _, _ := b.goi("GET", d, nil, ""); ma != 403 {
			t.Errorf("giáo viên khác mở được %s: %d", d, ma)
		}
	}
	for _, l := range []string{"mo_de", "ket_thuc", "dong", "xoa", "doi_ma"} {
		if ma, _, _ := b.goi("POST", "/api/ca/"+idA+"/lenh", map[string]any{"lenh": l}, ""); ma != 403 {
			t.Errorf("giáo viên khác ra được lệnh %s: %d", l, ma)
		}
	}
	if ma, _, _ := b.goi("DELETE", "/api/tt/ky/"+idA, nil, ""); ma != 403 {
		t.Error("giáo viên khác xóa được kỳ thi", ma)
	}
}

func TestHaiWebTachRieng(t *testing.T) {
	x := dungTruong(t)
	khach := x.trinhDuyetMoi()
	khach.c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	xem := func(duong string) (int, string, string) {
		r, err := khach.c.Get(fmt.Sprintf("http://localhost:%d%s", x.http, duong))
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, r.Header.Get("Location"), string(b)
	}
	// Hai web tách hẳn: mỗi trang chỉ nạp mã và kiểu của bên mình.
	for duong, c := range map[string][2]string{"/hoc-sinh": {"/tinh/thi.js", "giao-vien"}, "/giao-vien": {"/tinh/giao-vien.js", "/tinh/thi."}} {
		if ma, _, b := xem(duong); ma != 200 || !strings.Contains(b, c[0]) || strings.Contains(b, c[1]) {
			t.Errorf("%s: %d, phải có %s và không có %s", duong, ma, c[0], c[1])
		}
	}
	if ma, den, _ := xem("/?ca=123456"); ma != 303 || den != "/hoc-sinh?ca=123456" {
		t.Errorf("đường dẫn cũ có mã kỳ thi phải sang web học sinh: %d %q", ma, den)
	}
	if ma, den, _ := xem("/"); ma != 303 || den != "/giao-vien" {
		t.Errorf("mở ngay trên máy chủ: %d %q", ma, den)
	}
	if w := x.goiTu("192.168.1.50", "192.168.1.10", "GET", "/", nil, nil); w.Code != 303 || w.Header().Get("Location") != "/hoc-sinh" {
		t.Errorf("máy khác gõ địa chỉ máy chủ: %d %q", w.Code, w.Header().Get("Location"))
	}

	k, _ := khach.ok("GET", "/api/trang-chu", nil, "")
	if k["ten_truong"] != "" {
		t.Fatal(k)
	}
	dat := map[string]any{"lenh": "trang_chu", "ten_truong": "  Trường THCS   Mẫu ", "thong_bao": "Thứ Hai thi Toán.\nMang thẻ học sinh.", "ho_tro": "Phòng máy 1, 0900 000 000"}
	gv := x.giaoVien("an")
	if ma, _, _ := gv.goi("POST", "/api/qt/lenh", dat, ""); ma != 403 {
		t.Error("giáo viên thường sửa được trang chủ", ma)
	}
	x.ok("POST", "/api/qt/lenh", dat, "")
	k, _ = khach.ok("GET", "/api/trang-chu", nil, "")
	if k["ten_truong"] != "Trường THCS Mẫu" || k["thong_bao"] != dat["thong_bao"] || k["ho_tro"] != dat["ho_tro"] {
		t.Error(k)
	}
	if ma, _, _ := x.goi("POST", "/api/qt/lenh", map[string]any{"lenh": "trang_chu", "ten_truong": strings.Repeat("a", 81)}, ""); ma != 400 {
		t.Error("tên trường quá dài vẫn nhận", ma)
	}
}

func TestDatTenTruongKhiThietLap(t *testing.T) {
	x := bat(t, t.TempDir())
	x.ok("POST", "/api/thiet-lap", map[string]string{"vai": VaiTatCa, "ten_truong": "THCS Mẫu", "ho_ten": "Cô Quản Trị", "dang_nhap": "quantri", "mat_khau": mk}, "")
	if k, _ := x.ok("GET", "/api/trang-chu", nil, ""); k["ten_truong"] != "THCS Mẫu" {
		t.Fatal(k)
	}
}

func TestDanhSachRongLaMang(t *testing.T) {
	x := dungTruong(t)
	if _, raw := x.ok("GET", "/api/gv/viec", nil, ""); !bytes.Contains(raw, []byte(`"ds":[]`)) {
		t.Fatalf("trang giáo viên cần một mảng rỗng: %s", raw)
	}
}

func TestMaCaVaSoBaoDanh(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	em := x.trinhDuyetMoi()
	lop := x.lop(ma, "000001")
	if k, _ := em.ok("GET", "/api/ts/ca?ma="+ma, nil, ""); k["vao_bang_sbd"] != true {
		t.Fatal("Kỳ thi mới phải cho vào bằng số báo danh và mã kỳ thi")
	}
	for _, c := range []struct {
		than map[string]string
		ma   int
	}{
		{map[string]string{"ma_ca": "000000", "sbd": "000001", "lop": lop}, 404},
		{map[string]string{"ma_ca": ma, "sbd": "000001", "lop": "12Z"}, 400},
		{map[string]string{"ma_ca": ma, "sbd": "000003", "may": "m3"}, 200},
		{map[string]string{"ma_ca": ma, "sbd": "999999"}, 400},
		{map[string]string{"ma_ca": ma, "sbd": "999999", "lop": lop}, 400},
		{map[string]string{"ma_ca": ma[:3] + " " + ma[3:], "sbd": "1", "lop": strings.ToLower(lop)}, 200},
	} {
		if m, _, raw := em.goi("POST", "/api/ts/dang-nhap", c.than, ""); m != c.ma {
			t.Errorf("%v: %d %s", c.than, m, raw)
		}
	}
	// Bật mã riêng thì chỉ có lớp là không vào được nữa.
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "can_ma_rieng", "bat": true}, "")
	y := map[string]string{"ma_ca": ma, "sbd": "000002", "may": "m2"}
	if m, _, _ := em.goi("POST", "/api/ts/dang-nhap", y, ""); m != 400 {
		t.Error("không được bỏ qua mã riêng")
	}
	y["lop"] = x.lop(ma, "000002")
	if m, _, _ := em.goi("POST", "/api/ts/dang-nhap", y, ""); m != 400 {
		t.Error("kỳ thi đòi mã riêng mà vào được chỉ bằng lớp", m)
	}
	k, _ := x.ok("GET", "/api/ca/"+id+"/phieu", nil, "")
	y["ma_rieng"] = k["thi_sinh"].([]any)[1].(map[string]any)["ma_rieng"].(string)
	em.ok("POST", "/api/ts/dang-nhap", y, "")
	// Đổi mã ca: mã cũ hết dùng.
	k, _ = x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "doi_ma"}, "")
	if m, _, _ := em.goi("GET", "/api/ts/ca?ma="+ma, nil, ""); m != 404 {
		t.Error("mã cũ vẫn dùng được", m)
	}
	em.ok("GET", "/api/ts/ca?ma="+k["ma"].(string), nil, "")
	// Đóng ca để sửa đề rồi mở lại: mã giữ nguyên vì có thể đã phát cho lớp.
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "dong"}, "")
	x.ok("POST", "/api/tt/ky/"+id+"/tron", map[string]any{}, "")
	k2, _ := x.ok("POST", "/api/tt/ky/"+id+"/mo-ca", map[string]any{}, "")
	if k2["ma"] != k["ma"] {
		t.Error("mở lại kỳ thi mà mã đổi", k["ma"], k2["ma"])
	}
}

func TestDoMaCaBiChan(t *testing.T) {
	x := dungTruong(t)
	_, ma := x.moCaMau()
	for i := 0; i < 60; i++ {
		x.goi("GET", "/api/ts/ca?ma=000000", nil, "")
	}
	if m, _, _ := x.goi("GET", "/api/ts/ca?ma="+ma, nil, ""); m != 429 {
		t.Fatal("dò mã kỳ thi không bị chặn", m)
	}
}

func TestDangKyVaDuyetGiaoVien(t *testing.T) {
	x := dungTruong(t)
	y := x.trinhDuyetMoi()
	dk := func(dn, ma string) map[string]string {
		return map[string]string{"ho_ten": "Nguyễn Thị Lan", "dang_nhap": dn, "mat_khau": mk, "ma": ma}
	}
	vao := func(dn, mk string) int {
		m, _, _ := y.goi("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": dn, "mat_khau": mk}, "")
		return m
	}
	for _, sai := range []map[string]string{
		{"ho_ten": "", "dang_nhap": "lan01", "mat_khau": mk}, {"ho_ten": "Lan Anh", "dang_nhap": "có dấu", "mat_khau": mk},
		{"ho_ten": "Lan Anh", "dang_nhap": "lan01", "mat_khau": "ngan"}, dk("quantri", ""), dk("lan01", "11112222"),
	} {
		if m, _, _ := y.goi("POST", "/api/gv/dang-ky", sai, ""); m != 400 {
			t.Errorf("đăng ký %v: %d", sai, m)
		}
	}
	k, _ := y.ok("POST", "/api/gv/dang-ky", dk("Lan01 ", ""), "")
	if k["trang_thai"] != ChoDuyet {
		t.Fatal(k)
	}
	if m := vao("lan01", mk); m != 403 {
		t.Fatal("chưa duyệt mà đăng nhập được", m)
	}
	lenh := func(l string) map[string]any {
		id := ""
		k, _ := x.ok("GET", "/api/gv/tai-khoan", nil, "")
		for _, t := range k["ds"].([]any) {
			if t := t.(map[string]any); t["dang_nhap"] == "lan01" {
				id = t["id"].(string)
			}
		}
		k, _ = x.ok("POST", "/api/gv/tai-khoan", map[string]any{"id": id, "lenh": l}, "")
		return k
	}
	lenh("duyet")
	if m := vao("LAN01", mk); m != 200 {
		t.Fatal("duyệt rồi mà không đăng nhập được", m)
	}
	for _, d := range []string{"/api/gv/tai-khoan", "/api/qt/may-chu"} {
		if m, _, _ := y.goi("GET", d, nil, ""); m != 403 {
			t.Errorf("giáo viên thường mở được %s: %d", d, m)
		}
	}
	// Khóa tài khoản thì phiên đang mở cũng hết hiệu lực ngay.
	lenh("khoa")
	if m, _, _ := y.goi("GET", "/api/gv/viec", nil, ""); m != 401 {
		t.Error("bị khóa mà vẫn dùng tiếp được", m)
	}
	lenh("mo")
	moi := lenh("dat_lai")["mat_khau"].(string)
	if vao("lan01", mk) != 400 || vao("lan01", moi) != 200 {
		t.Error("đặt lại mật khẩu không có tác dụng")
	}
	y.ok("POST", "/api/gv/doi-mat-khau", map[string]string{"cu": moi, "moi": "matkhaumoi"}, "")
	y.ok("GET", "/api/gv/viec", nil, "")
	// Có mã đăng ký thì vào được ngay.
	k, _ = x.ok("POST", "/api/gv/tai-khoan", map[string]any{"lenh": "ma_dang_ky"}, "")
	z := x.trinhDuyetMoi()
	z.ok("POST", "/api/gv/dang-ky", dk("lan02", k["ma"].(string)), "")
	z.ok("GET", "/api/gv/viec", nil, "")
	// Quản trị không tự khóa mình.
	k, _ = x.ok("GET", "/api/toi", nil, "")
	if m, _, _ := x.goi("POST", "/api/gv/tai-khoan", map[string]any{"id": k["id"], "lenh": "khoa"}, ""); m != 400 {
		t.Error("quản trị tự khóa được chính mình", m)
	}
}

func TestQuyenTruyCap(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	khach := x.trinhDuyetMoi()
	for _, d := range []string{"/api/gv/viec", "/api/gv/tai-khoan", "/api/qt/may-chu", "/api/ca/" + id, "/api/ca/" + id + "/phieu", "/api/tt/ky/" + id, "/api/tt/ky/" + id + "/ma", "/api/gt/" + id + "/phong", "/api/gt/" + id + "/anh?sbd=000001", "/api/ca/" + id + "/ket-qua", "/api/db/trang-thai", "/api/db/file?ca=" + id} {
		if ma, _, _ := khach.goi("GET", d, nil, ""); ma != 401 {
			t.Errorf("%s mở được khi chưa đăng nhập: %d", d, ma)
		}
	}
	if ma, _, _ := khach.goi("POST", "/api/thiet-lap", map[string]string{"vai": VaiChinh, "ho_ten": "Kẻ lạ", "dang_nhap": "kela", "mat_khau": "12345678"}, ""); ma == 200 {
		t.Error("thiết lập lại được máy đã dùng")
	}
	// Coi thi hộ phòng P01: không xem và không ra lệnh được cho phòng P02.
	ho := x.giaoVien("ho")
	if m, _, _ := ho.goi("POST", "/api/gt/vao", map[string]string{"ma_ca": ma, "ma_phong": "000000"}, ""); m != 400 {
		t.Error("mã phòng sai mà vào coi thi được", m)
	}
	ho.ok("POST", "/api/gt/vao", map[string]string{"ma_ca": ma, "ma_phong": x.m.maPhong(id, "P01")}, "")
	_, raw := ho.ok("GET", "/api/gt/"+id+"/phong?phong=P02", nil, "")
	if bytes.Contains(raw, []byte(`"phong":"P02"`)) {
		t.Error("người coi P01 xem được phòng P02")
	}
	trang, raw := ho.ok("GET", "/api/gt/"+id+"/phong?phong=P02&trang=1&tim=000025", nil, "")
	if trang["phong"] != "P01" || trang["khop"] != float64(0) || bytes.Contains(raw, []byte("P02")) {
		t.Fatal("lọc sai phạm vi giám thị", trang)
	}
	lenh := "/api/gt/" + id + "/lenh"
	if ma, _, _ := ho.goi("POST", lenh, map[string]any{"lenh": "cong_gio", "sbd": []string{"000025"}, "phut": 5}, ""); ma != 403 {
		t.Error("người coi P01 cộng giờ được cho phòng P02", ma)
	}
	ho.ok("POST", lenh, map[string]any{"lenh": "cong_gio", "sbd": []string{"000001"}, "phut": 5}, "")
	if ma, _, _ := ho.goi("GET", "/api/ca/"+id, nil, ""); ma != 403 {
		t.Error("người coi hộ vào được trang điều khiển kỳ thi", ma)
	}
}

func TestMayTrungTamKhongMoQuaMang(t *testing.T) {
	x := bat(t, t.TempDir())
	x.ok("POST", "/api/thiet-lap", map[string]string{"vai": VaiTrungTam, "ho_ten": "Trung tâm", "dang_nhap": "trungtam", "mat_khau": mk}, "")
	k, _ := x.ok("POST", "/api/tt/mau", map[string]string{}, "")
	m := x.m.Handler()
	r, _ := http.NewRequest("GET", "https://192.168.1.10/api/tt/ky/"+k["id"].(string), nil)
	r.RemoteAddr, r.TLS = "192.168.1.20:5000", &tls.ConnectionState{}
	u, _ := http.NewRequest("GET", fmt.Sprintf("http://localhost:%d/", x.http), nil)
	for _, c := range x.c.Jar.Cookies(u.URL) {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	m.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("trang trung tâm mở được từ máy khác", w.Code)
	}
}

func TestSaiMatKhauNhieuLan(t *testing.T) {
	x := dungTruong(t)
	for i := 0; i < 8; i++ {
		x.goi("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": "sai"}, "")
	}
	if ma, _, _ := x.goi("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, ""); ma != 429 {
		t.Fatal("dò mật khẩu không bị chặn", ma)
	}
}

func TestMatKhauBanCuThanhTaiKhoan(t *testing.T) {
	d := t.TempDir()
	b, _ := json.Marshal(map[string]any{"vai": VaiChinh, "mat_khau": matma.BamMatKhau(mk), "bi_mat": matma.NgauNhien(32), "nhiem_ky": 1})
	if err := os.WriteFile(filepath.Join(d, "cau-hinh.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	x := bat(t, d)
	x.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, "")
	x.ok("GET", "/api/qt/may-chu", nil, "")
}

// Ca thi mở từ bản chưa có mã ca và tài khoản: nâng cấp xong vẫn thi tiếp và chấm được.
func TestCaCuaBanCuVanDungDuoc(t *testing.T) {
	x := dungTruong(t)
	id, _ := x.moCaMau()
	x.tat()
	f := filepath.Join(x.dir, "cau-hinh.json")
	b, _ := os.ReadFile(f)
	var c map[string]any
	json.Unmarshal(b, &c)
	delete(c, "ca")
	delete(c, "tai_khoan")
	c["mat_khau"] = matma.BamMatKhau(mk)
	b, _ = json.Marshal(c)
	if err := os.WriteFile(f, b, 0o600); err != nil {
		t.Fatal(err)
	}
	y := bat(t, x.dir)
	y.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, "")
	k, _ := y.ok("GET", "/api/ca/"+id, nil, "")
	y.tat()
	y = bat(t, x.dir) // mã đã đọc cho học sinh thì tắt mở máy chủ không được đổi
	y.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, "")
	if k2, _ := y.ok("GET", "/api/ca/"+id, nil, ""); k2["ma"] != k["ma"] {
		t.Fatalf("mã kỳ thi đổi sau khi mở lại máy chủ: %v thành %v", k["ma"], k2["ma"])
	}
	p := y.vaoThi(k["ma"].(string), "000001")
	for _, l := range []map[string]any{{"lenh": "mo_de"}, {"lenh": "ket_thuc", "ep": true}, {"lenh": "mo_dap_an"}} {
		y.ok("POST", "/api/ca/"+id+"/lenh", l, "")
	}
	if k, _ := y.ok("POST", "/api/ts/nhip", map[string]any{}, p); k["trang_thai"] != "da_cham" {
		t.Fatal(k)
	}
}

func TestTepGiaoDienNenVaGiuLai(t *testing.T) {
	x := dungTruong(t)
	goi := func(nhan string) *http.Response {
		r, _ := http.NewRequest("GET", fmt.Sprintf("http://localhost:%d/tinh/thu-vien/katex.min.js", x.http), nil)
		r.Header.Set("Accept-Encoding", "gzip")
		if nhan != "" {
			r.Header.Set("If-None-Match", nhan)
		}
		p, err := x.c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := goi("")
	b, _ := io.ReadAll(p.Body)
	p.Body.Close()
	if p.Header.Get("Content-Encoding") != "gzip" || len(b) > 120_000 {
		t.Fatal("chưa nén", len(b))
	}
	q := goi(p.Header.Get("ETag"))
	q.Body.Close()
	if q.StatusCode != 304 {
		t.Fatal("tải lại lần hai vẫn gửi cả file", q.StatusCode)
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
	x := dungTruong(t)
	id, ma := x.moCaMau()
	an := x.giaoVien("an")
	idAn, maAn := an.moCaMau()
	k, _ := x.ok("POST", "/api/qt/lenh", map[string]string{"lenh": "tao_ma_ghep"}, "")
	maGhep := k["ma"].(string)
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "trang_chu", "ten_truong": "THCS Mẫu"}, "")

	d := bat(t, t.TempDir())
	diaChi := fmt.Sprintf("127.0.0.1:%d", x.tls)
	if ma, _, _ := d.goi("POST", "/api/thiet-lap", map[string]string{"vai": VaiDuPhong, "dia_chi": diaChi, "ma_ghep": "000000000000"}, ""); ma == 200 {
		t.Fatal("mã ghép sai mà vẫn ghép được")
	}
	d.ok("POST", "/api/thiet-lap", map[string]string{"vai": VaiDuPhong, "dia_chi": diaChi, "ma_ghep": maGhep}, "")

	p := x.vaoThi(ma, "000001")
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	x.ok("POST", "/api/ts/nhip", map[string]any{"tl": []any{map[string]any{"c": 1, "l": 1, "g": "A"}}}, p)
	x.ok("POST", "/api/gt/"+id+"/lenh", map[string]any{"lenh": "cong_gio", "sbd": []string{"000001"}, "phut": 7}, "")
	khop := func() bool {
		d.m.mu.RLock()
		defer d.m.mu.RUnlock()
		for _, ky := range []string{id, idAn} {
			if b := d.m.banSao[ky]; b == nil || b.Rev() != x.m.ca[ky].Rev() {
				return false
			}
		}
		return len(d.m.ch.Ca) == 2 && len(d.m.ch.TaiKhoan) == 2 && d.m.ch.TrangChu.TenTruong == "THCS Mẫu"
	}
	cho(t, "bản sao khớp", khop)
	// Có thay đổi sau lần chép đầu: phải đi bằng đường chép phần thay đổi.
	x.ok("POST", "/api/ts/nhip", map[string]any{"tl": []any{map[string]any{"c": 2, "l": 2, "g": "B"}, map[string]any{"c": 1, "l": 3, "g": "C"}}}, p)
	cho(t, "bản sao khớp lần hai", khop)

	if ma, k, _ := d.goi("POST", "/api/ts/nhip", map[string]any{}, p); ma != 503 || k["ly_do"] != "du_phong" {
		t.Fatal("máy dự phòng nhận bài khi chưa tiếp quản", ma, k)
	}
	d.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, "")
	if ma, _, _ := d.goi("POST", "/api/qt/lenh", map[string]string{"lenh": "tiep_quan"}, ""); ma != 409 {
		t.Fatal("máy chính còn chạy mà tiếp quản được", ma)
	}
	dsMay := func() int {
		k, _ := x.ok("POST", "/api/ts/dang-nhap", map[string]string{"ma_ca": ma, "sbd": "000002", "lop": x.lop(ma, "000002"), "may": "m2"}, "")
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
	// Giáo viên đăng nhập bằng tài khoản cũ, thấy ca của mình, mở đề và kết thúc được dù phần soạn đề đã mất theo máy chính.
	gv := d.trinhDuyetMoi()
	gv.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "an@truong.vn", "mat_khau": mk}, "")
	k, _ = gv.ok("GET", "/api/gv/viec", nil, "")
	if ds := k["ds"].([]any); len(ds) != 1 || ds[0].(map[string]any)["id"] != idAn {
		t.Fatal(k)
	}
	q := d.vaoThi(maAn, "000003")
	gv.ok("POST", "/api/ca/"+idAn+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	d.ok("POST", "/api/ts/nhip", lam(1, 1, "A"), q)
	gv.ok("POST", "/api/ca/"+idAn+"/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	gv.ok("POST", "/api/ca/"+idAn+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
	if d.m.maPhong(id, "P01") != x.m.maPhong(id, "P01") {
		t.Fatal("mã phòng đổi sau khi tiếp quản")
	}

	// Ai đó bật lại máy chính cũ: nó phải tự nhận ra mình đã bị thay thế.
	y := bat(t, x.dir, congTLS, congHTTP)
	if ma, k, _ := y.goi("POST", "/api/ts/nhip", map[string]any{}, p); ma != 503 || k["ly_do"] != "bi_thay_the" {
		t.Fatal("máy chính cũ vẫn nhận bài sau khi bị thay thế", ma, k)
	}
}

func TestFileCaiMay(t *testing.T) {
	x := dungTruong(t)
	_, raw := x.ok("GET", "/cai-dat/cai-may-thi.bat", nil, "")
	s := string(raw)
	if !strings.Contains(s, "certutil -addstore -f Root") || !strings.Contains(s, "echo -----BEGIN CERTIFICATE-----") || strings.Contains(s, "PRIVATE") || strings.Contains(s, "%!") {
		t.Fatal(s)
	}
	if strings.Count(s, "\n") != strings.Count(s, "\r\n") {
		t.Fatal("file .bat phải xuống dòng kiểu Windows")
	}
}
