package maychu

import (
	"crypto/tls"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func (g *trungTamGia) duyet(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.cho, id)
}

func (g *trungTamGia) dangCho() (ids []string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for id := range g.cho {
		ids = append(ids, id)
	}
	return
}

func donThietLap(g *trungTamGia) map[string]string {
	return map[string]string{"ten_truong": "THCS Hoa Sen", "tinh": "Hà Nội", "noi": "Xã A", "lien_he": "0912 345 678", "ho_ten": "Cô Sen", "dang_nhap": "sen", "mat_khau": mk, "dia_chi": g.url}
}

// vaoTong đi trọn đường đăng nhập của quản trị tổng trên trình duyệt x, trả về địa chỉ cuối cùng.
func (x *mayThu) vaoTong(ma string) string {
	x.t.Helper()
	k, _ := x.ok("POST", "/api/gv/qua-trung-tam", map[string]string{}, "")
	u, _ := url.Parse(k["den"].(string))
	id := strings.TrimPrefix(u.Fragment, "vao=")
	return x.mo("/api/gv/tu-trung-tam?id=" + id + "&ma=" + ma)
}

func (x *mayThu) mo(duong string) string {
	x.t.Helper()
	c := &http.Client{Jar: x.c.Jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	p, err := c.Get("http://localhost" + congChu(x.http, 80) + duong)
	if err != nil {
		x.t.Fatal(err)
	}
	p.Body.Close()
	den, _ := url.QueryUnescape(p.Header.Get("Location"))
	return den
}

func TestMayMoiXinKetNoiKhongTaoQuanTriRieng(t *testing.T) {
	x, g := bat(t, t.TempDir()), dungTrungTam(t)
	y := donThietLap(g)
	for sua, muon := range map[string]string{"lien_he": "Cần số điện thoại", "mat_khau": "ít nhất 8 ký tự", "ten_truong": "Tên trường"} {
		z := donThietLap(g)
		z[sua] = ""
		if ma, k, _ := x.goi("POST", "/api/thiet-lap/chung", z, ""); ma != 400 || !strings.Contains(k["loi"].(string), muon) {
			t.Fatal(sua, ma, k)
		}
	}
	if len(g.dangCho()) != 0 {
		t.Fatal("chưa kiểm xong đã gửi yêu cầu")
	}
	x.ok("POST", "/api/thiet-lap/chung", y, "")
	cho := g.dangCho()
	if len(cho) != 1 || g.cho[cho[0]]["ten"] != "THCS Hoa Sen" || g.cho[cho[0]]["nguoi"] != "Cô Sen" || g.cho[cho[0]]["lien_he"] != "0912 345 678" {
		t.Fatal(g.cho)
	}
	for _, v := range g.cho[cho[0]] {
		if v == mk || v == "sen" {
			t.Fatal("gửi cả tài khoản lên mạng")
		}
	}
	if ma, _, _ := x.goi("POST", "/api/thiet-lap/chung", y, ""); ma != 400 {
		t.Fatal("thiết lập được hai lần")
	}
	// Chưa duyệt: không ai vào được, trang đăng nhập nói rõ đang chờ và hiện mã đối chiếu.
	k, _ := x.ok("GET", "/api/toi", nil, "")
	if tt := k["tt"].(map[string]any); k["vai"] != VaiTatCa || tt["cho"] != true || tt["doi_chieu"] != "4821" || tt["noi"] != false {
		t.Fatal(k)
	}
	vao := map[string]string{"dang_nhap": "sen", "mat_khau": mk}
	if ma, k, _ := x.goi("POST", "/api/gv/dang-nhap", vao, ""); ma != 403 || !strings.Contains(k["loi"].(string), "4821") {
		t.Fatal(ma, k)
	}
	x.m.luotTrucTuyen()
	if g.doc(cho[0], "tai_khoan") != "" {
		t.Fatal("chưa duyệt đã gửi số liệu")
	}
	// Duyệt xong là dùng được ngay, không phải làm gì thêm ở máy.
	g.duyet(cho[0])
	g.mu.Lock()
	g.co = true
	g.mu.Unlock()
	x.m.luotTrucTuyen()
	x.ok("POST", "/api/gv/dang-nhap", vao, "")
	if s := g.doc(cho[0], "tai_khoan"); !strings.Contains(s, "Cô Sen") || strings.Contains(s, `"quan_tri"`) {
		t.Fatal(s)
	}
	k, _ = x.ok("GET", "/api/toi", nil, "")
	if k["vai_tro"] != QuanTriTruong || k["quan_tri"] != false || k["coi_may"] != true || k["tt"].(map[string]any)["noi"] != true {
		t.Fatal(k)
	}
	// Quản trị trường ngồi tại máy lo được phần máy chủ, và tổ chức thi bình thường.
	x.ok("GET", "/api/qt/may-chu", nil, "")
	x.cam(403, "POST", "/api/qt/lenh", map[string]any{"lenh": "nhieu_truong", "bat": true})
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	// Khởi động lại vẫn vậy.
	dir := x.dir
	x.tat()
	z := bat(t, dir)
	z.ok("POST", "/api/gv/dang-nhap", vao, "")
}

func TestTuChoiYeuCauRoiXinLai(t *testing.T) {
	x, g := bat(t, t.TempDir()), dungTrungTam(t)
	x.m.gocTrungTam = g.url
	x.ok("POST", "/api/thiet-lap/chung", donThietLap(g), "")
	x.cam(403, "POST", "/api/xin-lai", map[string]string{}) // đang chờ thì thôi
	g.mu.Lock()
	g.daGo = true
	g.mu.Unlock()
	x.m.hoiDuyet()
	k, _ := x.ok("GET", "/api/toi", nil, "")
	if tt := k["tt"].(map[string]any); tt["cho"] != false || tt["mat"] != true || !strings.Contains(tt["loi"].(string), "không nhận yêu cầu") {
		t.Fatal(k["tt"])
	}
	g.mu.Lock()
	g.daGo = false
	clear(g.cho)
	g.mu.Unlock()
	x.ok("POST", "/api/xin-lai", map[string]string{}, "")
	cho := g.dangCho()
	if len(cho) != 1 || g.cho[cho[0]]["ten"] != "THCS Hoa Sen" || g.cho[cho[0]]["nguoi"] != "Cô Sen" {
		t.Fatal(g.cho)
	}
	g.duyet(cho[0])
	x.m.hoiDuyet()
	x.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "sen", "mat_khau": mk}, "")
}

func TestQuanTriTongVaoMay(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	x.truongMoi("THCS Hoa Sen", "sen")
	y := x.trinhDuyetMoi()
	y.cam(400, "POST", "/api/gv/qua-trung-tam", map[string]string{}) // chưa nối
	x.noiTrungTam(g)
	if d := y.vaoTong("ma-sai"); !strings.Contains(d, "#loi-vao=") {
		t.Fatal(d)
	}
	if k, _ := y.ok("GET", "/api/toi", nil, ""); k["dang_nhap"] != false {
		t.Fatal("mã sai mà vẫn vào được")
	}
	if d := y.vaoTong("ma-dung"); d != "/giao-vien" {
		t.Fatal(d)
	}
	k, _ := y.ok("GET", "/api/toi", nil, "")
	if k["quan_tri"] != true || k["ten"] != "Trần Tổng" || k["tong"] != true {
		t.Fatal(k)
	}
	y.ok("GET", "/api/qt/may-chu", nil, "")
	y.ok("GET", "/api/gv/viec", nil, "")
	y.ok("GET", "/api/gv/theo-doi", nil, "")
	y.ok("GET", "/api/qt/nhat-ky", nil, "")
	y.cam(400, "POST", "/api/gv/doi-mat-khau", map[string]string{"cu": mk, "moi": "matkhau-moi-1"})
	y.cam(400, "POST", "/api/gv/ho-so", map[string]string{"ho_ten": "Người Khác"})
	id, ma := y.moCaMau()
	y.thiXong(id, ma, "000001")

	// Kẻ xấu tự tạo lượt rồi gửi link cho quản trị: trình duyệt của quản trị không có dấu của lượt đó nên không mở được gì.
	xau, nan := x.trinhDuyetMoi(), x.trinhDuyetMoi()
	l, _ := xau.ok("POST", "/api/gv/qua-trung-tam", map[string]string{}, "")
	_, luot, _ := strings.Cut(l["den"].(string), "vao=")
	if d := nan.mo("/api/gv/tu-trung-tam?id=" + luot + "&ma=ma-dung"); !strings.Contains(d, "#loi-vao=") {
		t.Fatal(d)
	}
	// Yêu cầu mang tên miền lạ thì không cho làm nơi quay lại.
	r, _ := http.NewRequest("POST", "http://localhost"+congChu(x.http, 80)+"/api/gv/qua-trung-tam", strings.NewReader("{}"))
	r.Host = "trang-la.example"
	r.Header.Set("Content-Type", "application/json")
	if p, err := xau.c.Do(r); err != nil || p.StatusCode == 200 {
		t.Fatal("nhận tên miền lạ", err)
	}
	// Trung tâm khóa người đó thì phiên ở đây hết ngay sau lần đồng bộ kế tiếp; ngắt kết nối cũng vậy.
	g.mu.Lock()
	g.quanTri = []string{"qt2"}
	g.mu.Unlock()
	x.dongBoNgay()
	if k, _ := y.ok("GET", "/api/toi", nil, ""); k["dang_nhap"] != false {
		t.Fatal("người đã bị khóa vẫn vào được")
	}
	y.vaoTong("ma-dung")
	x.ok("POST", "/api/qt/truc-tuyen", map[string]string{"viec": "ngat"}, "")
	if k, _ := y.ok("GET", "/api/toi", nil, ""); k["dang_nhap"] != false {
		t.Fatal("ngắt rồi mà quản trị tổng còn vào được")
	}
}

func TestChuyenMayCuSangMotQuanTri(t *testing.T) {
	x, g := dungTruong(t), dungTrungTam(t)
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	k, _ := x.ok("POST", "/api/qt/truc-tuyen", map[string]string{"viec": "xin", "dia_chi": g.url}, "")
	if k["cho"] != true || k["doi_chieu"] != "4821" || k["noi"] != false {
		t.Fatal(k)
	}
	x.cam(400, "POST", "/api/qt/truc-tuyen", map[string]string{"viec": "xin", "dia_chi": g.url})
	x.ok("GET", "/api/gv/viec", nil, "") // đang chờ thì máy cũ vẫn dùng bình thường
	g.duyet(g.dangCho()[0])
	x.ok("POST", "/api/qt/truc-tuyen", map[string]string{"viec": "dong_bo"}, "")
	x.cam(403, "POST", "/api/qt/truc-tuyen", map[string]string{"viec": "mot_quan_tri"}) // chưa chắc quản trị tổng vào được
	y := x.trinhDuyetMoi()
	y.vaoTong("ma-dung")
	y.ok("POST", "/api/qt/truc-tuyen", map[string]string{"viec": "mot_quan_tri"}, "")
	// Người cũ thành quản trị trường, vẫn giữ đề và ca thi của mình.
	k, _ = x.ok("GET", "/api/toi", nil, "")
	if k["vai_tro"] != QuanTriTruong || k["coi_may"] != true {
		t.Fatal(k)
	}
	x.ok("GET", "/api/ca/"+id+"/ket-qua", nil, "")
	if k, _ := x.ok("GET", "/api/gv/viec", nil, ""); len(k["ds"].([]any)) != 1 {
		t.Fatal(k)
	}
	// Không tạo thêm quản trị hệ thống được, từ máy này hay từ trung tâm.
	tk := map[string]any{"lenh": "vai", "id": x.idTK("quantri"), "vai_moi": QuanTri}
	if ma, k, _ := y.goi("POST", "/api/gv/tai-khoan", tk, ""); ma != 400 || !strings.Contains(k["loi"].(string), "một tài khoản quản trị tổng") {
		t.Fatal(ma, k)
	}
	y.cam(400, "POST", "/api/gv/tai-khoan", map[string]any{"lenh": "them", "ho_ten": "Thầy B", "dang_nhap": "thayb", "vai_moi": QuanTri})
	y.ok("POST", "/api/gv/tai-khoan", map[string]any{"lenh": "khoa", "id": x.idTK("quantri")}, "") // khóa được vì còn quản trị tổng
	y.ok("POST", "/api/gv/tai-khoan", map[string]any{"lenh": "mo", "id": x.idTK("quantri")}, "")
	x.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, "")
	// Trường vẫn tự rời trung tâm được và nhận lại quyền trên máy của mình.
	x.cam(400, "POST", "/api/qt/truc-tuyen", map[string]string{"viec": "dung_rieng"})
	x.ok("POST", "/api/qt/truc-tuyen", map[string]string{"viec": "ngat"}, "")
	x.ok("POST", "/api/qt/truc-tuyen", map[string]string{"viec": "dung_rieng"}, "")
	if k, _ := x.ok("GET", "/api/toi", nil, ""); k["quan_tri"] != true {
		t.Fatal(k)
	}
}

// Máy chung nhiều trường: quản trị hệ thống cũ chưa thuộc trường nào thì phải chọn trường, không tự xếp bừa.
func TestMotQuanTriMayNhieuTruong(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	gv := x.truongMoi("THCS Hoa Sen", "sen")
	x.noiTrungTam(g)
	y := x.trinhDuyetMoi()
	y.vaoTong("ma-dung")
	if ma, k, _ := y.goi("POST", "/api/qt/truc-tuyen", map[string]string{"viec": "mot_quan_tri"}, ""); ma != 400 || k["ly_do"] != "chon_truong" {
		t.Fatal(ma, k)
	}
	y.ok("POST", "/api/qt/truc-tuyen", map[string]string{"viec": "mot_quan_tri", "truong": x.idTruong("THCS Hoa Sen")}, "")
	x.cam(403, "GET", "/api/qt/may-chu", nil) // một trường trong nhiều trường không được coi máy chung
	gv.cam(403, "GET", "/api/qt/truc-tuyen", nil)
	y.ok("GET", "/api/qt/may-chu", nil, "")
	// Trường mới đăng ký thì quản trị tổng duyệt ngay tại máy được.
	x.trinhDuyetMoi().ok("POST", "/api/truong/dang-ky", map[string]string{"ten_truong": "THCS Mới", "lien_he": "0900 000 000", "ho_ten": "Cô Mới", "dang_nhap": "moi", "mat_khau": mk}, "")
	var tr string
	for _, t := range x.m.CauHinh().Truong {
		if t.Ten == "THCS Mới" {
			tr = t.ID
		}
	}
	y.ok("POST", "/api/qt/truong", map[string]string{"id": tr, "lenh": "duyet"}, "")
	x.trinhDuyetMoi().ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "moi", "mat_khau": mk}, "")
	time.Sleep(10 * time.Millisecond)
}

// Người khai xong thường ngồi chờ trước máy: duyệt rồi thì trong khoảng nửa phút phải biết, dù chương trình đã mở từ lâu.
func TestMayMoiBietDuyetSom(t *testing.T) {
	x, g := bat(t, t.TempDir()), dungTrungTam(t)
	time.Sleep(6 * time.Second) // qua lượt hẹn đầu tiên sau khi mở chương trình, lượt sau còn cách một phút
	x.ok("POST", "/api/thiet-lap/chung", donThietLap(g), "")
	g.duyet(g.dangCho()[0])
	noi := func() bool { k, _ := x.ok("GET", "/api/toi", nil, ""); return k["tt"].(map[string]any)["noi"] == true }
	x.cho(8*time.Second, noi)
	if !noi() {
		t.Fatal("đã duyệt mà máy vẫn báo đang chờ")
	}
}
