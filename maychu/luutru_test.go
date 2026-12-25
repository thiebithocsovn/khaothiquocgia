package maychu

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/thiebithocsovn/khaothiquocgia/truong"
	"github.com/thiebithocsovn/khaothiquocgia/word"
)

func TestTenThuMucLuuTru(t *testing.T) {
	luc := time.Date(2026, 3, 5, 7, 4, 0, 0, time.Local)
	for _, y := range []struct {
		truong string
		lop    []string
		ten    string
		muon   string
	}{
		{"", []string{"6A"}, "Kiểm tra giữa kì I", "Năm 2026/Tháng 03/Ngày 05/07h04 - Lớp 6A - Kiểm tra giữa kì I"},
		{"", nil, "Thi thử", "Năm 2026/Tháng 03/Ngày 05/07h04 - Thi thử"},
		{"THCS Hoa Sen", []string{"9A", "9B"}, "Toán", "THCS Hoa Sen/Năm 2026/Tháng 03/Ngày 05/07h04 - Lớp 9A, 9B - Toán"},
		{"", []string{"6A", "6B", "6C", "6D", "6E", "6G"}, "Tin", "Năm 2026/Tháng 03/Ngày 05/07h04 - Lớp 6A, 6B, 6C, 6D và 2 lớp nữa - Tin"},
		{"..", []string{"10/1"}, `Đề 1: "Hè"? <a|b>*\..`, "Trường/Năm 2026/Tháng 03/Ngày 05/07h04 - Lớp 10-1 - Đề 1 Hè a b"},
		{"", nil, strings.Repeat("dài ", 60), "Năm 2026/Tháng 03/Ngày 05/07h04 - " + strings.Repeat("dài ", 12) + "dà"},
	} {
		if co := filepath.ToSlash(duongLuuTru(luc, y.truong, y.lop, y.ten)); co != y.muon {
			t.Errorf("\ncó   %s\nmuốn %s", co, y.muon)
		}
	}
}

// luuXong chờ máy chủ lưu xong bản mới nhất của ca rồi trả về đường dẫn thư mục.
func (x *mayThu) luuXong(ky string) string {
	x.t.Helper()
	x.cho(25*time.Second, func() bool {
		x.m.mu.RLock()
		defer x.m.mu.RUnlock()
		c := x.m.ca[ky]
		return c != nil && x.m.ch.Ca[ky].LuuRev == c.Rev()
	})
	k, _ := x.ok("GET", "/api/ca/"+ky, nil, "")
	l, _ := k["luu_tru"].(map[string]any)
	if l == nil || l["duong"] == nil || l["loi"] != nil {
		x.t.Fatal("trang kết quả không báo chỗ lưu:", k["luu_tru"])
	}
	return filepath.Join(x.dir, l["duong"].(string))
}

func docBang(t *testing.T, f, trang string) string {
	t.Helper()
	b, err := excelize.OpenFile(f)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	h, err := b.GetRows(trang)
	if err != nil {
		t.Fatal(err)
	}
	var s strings.Builder
	for _, r := range h {
		s.WriteString(strings.Join(r, "|") + "\n")
	}
	return s.String()
}

func TestKetThucCaThiTuLuuThanhThuMuc(t *testing.T) {
	x := dungTruong(t)
	id := x.kyMoi()
	T := "/api/tt/ky/" + id
	x.ok("PATCH", T, map[string]any{"ten": "Giữa kì I"}, "")
	x.guiTep(T+"/them-lop", dsLop("6A", 2), nil)
	f, loai := tepGui("de.docx", word.Mau(), nil) // câu 7 là thực hành
	x.ok("POST", T+"/cau-hoi", f, loai)
	x.ok("POST", T+"/tron", nil, "")
	k, _ := x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	ca := k["ca"].([]any)[0].(map[string]any)
	ky, ma := ca["ky"].(string), ca["ma"].(string)
	lenh := func(l string) {
		t.Helper()
		x.ok("POST", "/api/ca/"+ky+"/lenh", map[string]any{"lenh": l, "ep": true}, "")
	}
	lenh("mo_de")
	p := x.vaoMoi(ma, "01")
	x.ok("POST", "/api/ts/nhip", map[string]any{"khoa": true, "lam": true}, p)
	x.ok("POST", "/api/ts/nhip", lam(1, 1, "A"), p)
	x.ok("POST", "/api/ts/nhip", map[string]any{"nop_phan1": true}, p)
	if st, _, raw := x.tho("POST", "/api/ts/tep?c=7&ten=b%E1%BA%A3ng%20t%C3%ADnh.xlsx", []byte("bài thực hành của em"), p); st != 200 {
		t.Fatal(st, string(raw))
	}
	x.ok("POST", "/api/ts/nhip", map[string]any{"nop": "tu_nop"}, p)
	if _, err := os.Stat(x.m.tep("luu-tru")); err == nil {
		t.Fatal("kỳ thi đang diễn ra mà đã lưu")
	}
	lenh("ket_thuc")
	d := x.luuXong(ky)
	_, bd := x.m.ca[ky].TrangThai()
	muon := filepath.Join(x.dir, "luu-tru", filepath.FromSlash(time.UnixMilli(bd).Local().Format("Năm 2006/Tháng 01/Ngày 02/15h04")+" - Lớp 6A - Giữa kì I"))
	if d != muon {
		t.Fatalf("\ncó   %s\nmuốn %s", d, muon)
	}
	kq := filepath.Join(d, "Kết quả.xlsx")
	if s := docBang(t, kq, "Bảng điểm"); !strings.Contains(s, "Em 6A 1") || !strings.Contains(s, "Chưa chấm") || !strings.Contains(s, "Vắng") {
		t.Fatal(s)
	}
	if coTep(filepath.Join(d, "Đáp án.xlsx")) {
		t.Fatal("chưa mở đáp án mà đã ghi ra thư mục")
	}
	th := filepath.Join(d, "Bài thực hành", "01 Em 6A 1", "Câu 7 - bảng tính.xlsx")
	if b, err := os.ReadFile(th); err != nil || string(b) != "bài thực hành của em" {
		t.Fatal(err, string(b))
	}

	lenh("mo_dap_an")
	if y := x.luuXong(ky); y != d {
		t.Fatal("chấm xong lại lưu sang thư mục khác:", y)
	}
	if s := docBang(t, kq, "Bảng điểm"); strings.Contains(s, "Chưa chấm") || !strings.Contains(s, "Em 6A 1") {
		t.Fatal(s)
	}
	if s := docBang(t, kq, "Bài làm"); !strings.Contains(s, "|Câu 1|") || !strings.Contains(s, "|Câu 7") || !strings.Contains(s, "01|Em 6A 1|6A|") || !strings.Contains(s, "bảng tính.xlsx") {
		t.Fatal(s)
	}
	if !coTep(filepath.Join(d, "Đáp án.xlsx")) {
		t.Fatal("chấm xong mà thiếu đáp án")
	}
	if b, _ := os.ReadFile(filepath.Join(d, "Thông tin kỳ thi.txt")); !strings.Contains(string(b), "Giữa kì I") || !strings.Contains(string(b), "Lớp: 6A\r\n") || !strings.Contains(string(b), "Vắng: 1\r\n") {
		t.Fatal(string(b))
	}
	if ds, _ := filepath.Glob(filepath.Join(d, "*.tam")); len(ds) > 0 {
		t.Fatal("để lại tệp tạm", ds)
	}

	// Sửa tệp trong thư mục lưu không được làm hỏng bài gốc trong chương trình.
	os.WriteFile(th, []byte("thầy sửa"), 0o600)
	tep, err := x.m.ca[ky].CacTepNop()
	if err != nil || len(tep) != 1 {
		t.Fatal(err, tep)
	}
	if _, _, b, err := x.m.ca[ky].DocTep(tep[0].ID); err != nil || string(b) != "bài thực hành của em" {
		t.Fatal("bài gốc bị sửa theo", err, string(b))
	}

	// Xóa ca trong chương trình thì thư mục đã lưu vẫn còn, và nhập lại được trên máy khác.
	lenh("xoa")
	y := dungHeThong(t)
	if k := y.nhapTu(d); k.Ca != 1 || len(k.Hong) != 0 || k.ThieuTep != 0 {
		t.Fatalf("%+v", k)
	}
	y.coDiem(ky, "01", 2)
}

func TestHetGioCungTuLuuCaThi(t *testing.T) {
	x := dungTruong(t)
	gio := x.chinhGio()
	id, ma := x.moCaMau()
	p := x.vaoThi(ma, "000001")
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	gio.Add(11_000)
	x.ok("POST", "/api/ts/nhip", lam(1, 1, "A"), p)
	gio.Add(47 * 60_000)
	cho(t, "kỳ thi tự kết thúc và chấm", func() bool { return x.trangThai(id) == truong.DaCham })
	d := x.luuXong(id)
	if s := docBang(t, filepath.Join(d, "Kết quả.xlsx"), "Bảng điểm"); !strings.Contains(s, "000001") || strings.Contains(s, "Chưa chấm") {
		t.Fatal(s)
	}
}

// Một đề thi ở nhiều lớp: mỗi ca của một lớp có thư mục riêng; ca gộp nhiều lớp thì có thêm bảng điểm từng lớp.
func TestLuuTruTheoLop(t *testing.T) {
	x := dungTruong(t)
	id := x.kyMoi()
	T := "/api/tt/ky/" + id
	x.guiTep(T+"/them-lop", dsLop("9A", 3), nil)
	x.guiTep(T+"/them-lop?doi_sbd=1", dsLop("9B", 2), nil)
	x.ok("POST", T+"/tron", nil, "")
	k, _ := x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	thay := map[string]bool{}
	for _, v := range k["ca"].([]any) {
		v := v.(map[string]any)
		ky, lop := v["ky"].(string), x.m.CauHinh().Ca[v["ky"].(string)].CacLop[0]
		x.thiXong(ky, v["ma"].(string), x.m.ca[ky].Phieu()[0].SBD)
		d := x.luuXong(ky)
		if !strings.Contains(filepath.Base(d), "Lớp "+lop+" - ") || thay[d] {
			t.Fatal(d)
		}
		thay[d] = true
	}
	mau, ma := x.moCaMau() // kỳ thi mẫu có nhiều lớp trong một ca
	x.thiXong(mau, ma, "000001")
	d := x.luuXong(mau)
	b, err := excelize.OpenFile(filepath.Join(d, "Kết quả.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	lop := map[string]bool{}
	for _, ts := range x.m.ca[mau].Phieu() {
		lop[ts.Lop] = true
	}
	if len(lop) < 2 {
		t.Fatal("kỳ thi mẫu chỉ có một lớp, không thử được")
	}
	for l := range lop {
		if s := docBang(t, filepath.Join(d, "Kết quả.xlsx"), "Lớp "+l); !strings.Contains(s, "|"+l+"|") {
			t.Fatal(l, s)
		}
	}
}

// Hai ca cùng giờ, cùng lớp, cùng tên không được ghi đè lên nhau.
func TestHaiCaTrungTenKhongDeLenNhau(t *testing.T) {
	x := dungTruong(t)
	gio := x.chinhGio()
	a, maA := x.moCaMau()
	b, maB := x.moCaMau()
	if p := time.Now().Add(time.Duration(gio.Load())).Second(); p > 40 { // cho hai ca bắt đầu trong cùng một phút
		gio.Add(int64(65-p) * 1000)
	}
	x.thiXong(a, maA, "000001")
	x.thiXong(b, maB, "000001")
	dA, dB := x.luuXong(a), x.luuXong(b)
	if dA == dB || !strings.HasPrefix(dB, dA) && !strings.HasPrefix(dA, dB) {
		t.Fatal(dA, dB)
	}
	for ky, d := range map[string]string{a: dA, b: dB} {
		if !coTep(filepath.Join(d, "ca", ky+".db")) {
			t.Fatal("sai ca trong", d)
		}
	}
}

// Ổ đĩa hỏng hay tệp bị khóa thì ca vẫn kết thúc bình thường, trang kết quả báo lỗi, và máy chủ tự thử lại.
func TestLuuTruHongKhongChanKetThuc(t *testing.T) {
	x := dungTruong(t)
	os.WriteFile(x.m.tep("luu-tru"), []byte("x"), 0o600) // chiếm chỗ, không tạo được thư mục
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	if s := x.trangThai(id); s != truong.DaCham {
		t.Fatal(s)
	}
	x.cho(15*time.Second, func() bool {
		k, _ := x.ok("GET", "/api/ca/"+id, nil, "")
		l, _ := k["luu_tru"].(map[string]any)
		return l != nil && l["loi"] != nil
	})
	os.Remove(x.m.tep("luu-tru"))
	x.m.khoLuu.Lock()
	for _, v := range x.m.dangLuu {
		v.sau = time.Time{} // không chờ tới lượt thử lại
	}
	x.m.khoLuu.Unlock()
	x.luuXong(id)
}

// Tắt chương trình ngay sau khi kết thúc: lần bật sau phải lưu nốt.
func TestTatNgaySauKhiKetThucThiLanSauLuuNot(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	x.tat()
	y := bat(t, x.dir)
	y.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, "")
	if d := y.luuXong(id); !coTep(filepath.Join(d, "ca", id+".db")) {
		t.Fatal(d)
	}
}

// Nút “Mở thư mục” chỉ chạy khi bấm trên chính máy chủ.
func TestMoThuMucLuuTru(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	d, mo := x.luuXong(id), ""
	cu := moThuMuc
	moThuMuc = func(s string) error { mo = s; return nil }
	defer func() { moThuMuc = cu }()
	x.ok("POST", "/api/ca/"+id+"/mo-thu-muc", nil, "")
	if mo != d {
		t.Fatalf("mở %q, muốn %q", mo, d)
	}
	mo = ""
	r := httptest.NewRequest("POST", "https://192.168.1.2/api/ca/"+id+"/mo-thu-muc", strings.NewReader("{}"))
	r.RemoteAddr = "192.168.1.9:5000"
	r.Header.Set("Content-Type", "application/json")
	goc, _ := url.Parse(fmt.Sprintf("http://localhost:%d/", x.http))
	for _, c := range x.c.Jar.Cookies(goc) {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	x.m.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden || mo != "" || !strings.Contains(w.Body.String(), "máy chủ") {
		t.Fatal("máy khác mở được cửa sổ trên máy chủ", w.Code, w.Body)
	}
	os.RemoveAll(d) // người dùng tự dọn thư mục
	k, _ := x.ok("GET", "/api/ca/"+id, nil, "")
	if k["luu_tru"] != nil {
		t.Fatal("thư mục không còn mà vẫn báo:", k["luu_tru"])
	}
}

// Thi xong là xóa ngay cả đề lẫn ca, chưa tới lượt lưu: thư mục vẫn phải có đủ. Ca cũ từ bản trước thì xóa là xóa.
func TestXoaNgaySauKhiThiVanConThuMuc(t *testing.T) {
	x := dungTruong(t)
	gio := x.chinhGio()
	tim := func(ky string) bool {
		ds, _ := filepath.Glob(filepath.Join(x.dir, "luu-tru", "*", "*", "*", "*", "ca", ky+".db"))
		return len(ds) == 1 && coTep(filepath.Join(filepath.Dir(filepath.Dir(ds[0])), tepDapAn))
	}
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	x.ok("DELETE", "/api/tt/ky/"+id, nil, "")
	if !tim(id) {
		t.Fatal("xóa ngay sau khi thi thì mất luôn kỳ thi")
	}
	cu, ma := x.moCaMau()
	x.thiXong(cu, ma, "000001")
	gio.Add(24 * 3600_000)
	x.ok("DELETE", "/api/tt/ky/"+cu, nil, "")
	if tim(cu) {
		t.Fatal("kỳ thi cũ bị xóa mà lại sinh thêm thư mục")
	}
}
