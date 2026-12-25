package maychu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// dungHeThong bật máy chủ cho nhiều trường, đang đăng nhập bằng quản trị hệ thống.
func dungHeThong(t *testing.T) *mayThu {
	x := bat(t, t.TempDir())
	x.ok("POST", "/api/thiet-lap", map[string]any{"vai": VaiTatCa, "nhieu_truong": true, "ten_truong": "Phòng Giáo dục Mẫu", "ho_ten": "Quản Trị Hệ Thống", "dang_nhap": "quantri", "mat_khau": mk}, "")
	return x
}

func (x *mayThu) cam(ma int, pt, duong string, than any) {
	x.t.Helper()
	if m, _, raw := x.goi(pt, duong, than, ""); m != ma {
		x.t.Errorf("%s %s %v: %d %s, phải là %d", pt, duong, than, m, raw, ma)
	}
}

func (x *mayThu) dangNhap(ten string) *mayThu {
	x.t.Helper()
	y := x.trinhDuyetMoi()
	y.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": ten, "mat_khau": mk}, "")
	return y
}

func (x *mayThu) idTruong(ten string) string {
	x.t.Helper()
	for _, t := range x.m.CauHinh().Truong {
		if t.Ten == ten {
			return t.ID
		}
	}
	x.t.Fatal("không có trường", ten)
	return ""
}

// truongMoi đăng ký một trường, quản trị hệ thống duyệt, rồi trả về trình duyệt của quản trị trường đó.
func (x *mayThu) truongMoi(ten, dn string) *mayThu {
	x.t.Helper()
	y := x.trinhDuyetMoi()
	y.ok("POST", "/api/truong/dang-ky", map[string]string{"ten_truong": ten, "lien_he": "0900 000 000", "ho_ten": "Cô " + dn, "dang_nhap": dn, "mat_khau": mk}, "")
	x.ok("POST", "/api/qt/truong", map[string]string{"id": x.idTruong(ten), "lenh": "duyet"}, "")
	return x.dangNhap(dn)
}

// gvCua đăng ký một giáo viên của trường do y quản trị, y duyệt.
func (y *mayThu) gvCua(ten, dn string) *mayThu {
	y.t.Helper()
	k := y.trinhDuyetMoi()
	k.ok("POST", "/api/gv/dang-ky", map[string]string{"ho_ten": "Thầy " + dn, "truong": y.idTruong(ten), "dang_nhap": dn, "mat_khau": mk}, "")
	k.cam(403, "POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": dn, "mat_khau": mk})
	y.ok("POST", "/api/gv/tai-khoan", map[string]any{"id": y.idTK(dn), "lenh": "duyet"}, "")
	return y.dangNhap(dn)
}

func (x *mayThu) idTK(dn string) string {
	for _, t := range x.m.CauHinh().TaiKhoan {
		if t.DangNhap == dn {
			return t.ID
		}
	}
	x.t.Fatal("không có tài khoản", dn)
	return ""
}

func (x *mayThu) soViec() int {
	k, _ := x.ok("GET", "/api/gv/viec", nil, "")
	return len(k["ds"].([]any))
}

func TestNhieuTruongDangKyVaCachLy(t *testing.T) {
	x := dungHeThong(t)
	khach := x.trinhDuyetMoi()
	k, _ := khach.ok("GET", "/api/truong-mo", nil, "")
	if k["nhieu_truong"] != true || len(k["ds"].([]any)) != 0 {
		t.Fatal(k)
	}
	dk := map[string]string{"ten_truong": "THCS Hoa Sen", "lien_he": "0900 000 001", "ho_ten": "Cô Sen", "dang_nhap": "sen", "mat_khau": mk}
	khach.ok("POST", "/api/truong/dang-ky", dk, "")
	khach.cam(400, "POST", "/api/truong/dang-ky", map[string]string{"ten_truong": "THCS HOA  SEN", "lien_he": "0900 000 001", "ho_ten": "Kẻ trùng", "dang_nhap": "sen2", "mat_khau": mk})
	khach.cam(400, "POST", "/api/truong/dang-ky", map[string]string{"ten_truong": "THCS Khác", "lien_he": "", "ho_ten": "Không số", "dang_nhap": "khongso", "mat_khau": mk})
	// Trường chưa duyệt: không vào được, không hiện trong danh sách cho giáo viên chọn.
	khach.cam(403, "POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "sen", "mat_khau": mk})
	if k, _ := khach.ok("GET", "/api/truong-mo", nil, ""); len(k["ds"].([]any)) != 0 {
		t.Error("trường chưa duyệt đã hiện ra", k)
	}
	khach.cam(400, "POST", "/api/gv/dang-ky", map[string]string{"ho_ten": "Thầy Vội", "truong": x.idTruong("THCS Hoa Sen"), "dang_nhap": "voi", "mat_khau": mk})
	if k, _ := x.ok("GET", "/api/toi", nil, ""); k["cho"].(map[string]any)["truong"].(float64) != 1 {
		t.Error("quản trị không được báo có trường chờ duyệt", k)
	}
	x.ok("POST", "/api/qt/truong", map[string]string{"id": x.idTruong("THCS Hoa Sen"), "lenh": "duyet"}, "")
	sen := x.dangNhap("sen")
	mai := x.truongMoi("THCS Hoa Mai", "mai")
	gvSen, gvMai := sen.gvCua("THCS Hoa Sen", "gvsen"), mai.gvCua("THCS Hoa Mai", "gvmai")

	// Mỗi quản trị trường chỉ thấy và chỉ động được vào trường mình.
	k, raw := sen.ok("GET", "/api/gv/tai-khoan", nil, "")
	if len(k["ds"].([]any)) != 2 || bytes.Contains(raw, []byte("gvmai")) {
		t.Errorf("quản trị trường thấy tài khoản trường khác: %s", raw)
	}
	if _, raw := sen.ok("GET", "/api/gv/tai-khoan?truong="+x.idTruong("THCS Hoa Mai"), nil, ""); bytes.Contains(raw, []byte("gvmai")) {
		t.Error("lọc theo trường khác vẫn xem được")
	}
	for _, l := range []string{"khoa", "dat_lai", "vai", "tu_mo_ca"} {
		sen.cam(403, "POST", "/api/gv/tai-khoan", map[string]any{"id": x.idTK("gvmai"), "lenh": l, "vai_moi": GiaoVien})
		sen.cam(403, "POST", "/api/gv/tai-khoan", map[string]any{"id": x.idTK("quantri"), "lenh": l, "vai_moi": GiaoVien})
		gvSen.cam(403, "POST", "/api/gv/tai-khoan", map[string]any{"id": x.idTK("sen"), "lenh": l, "vai_moi": GiaoVien})
	}
	sen.cam(403, "POST", "/api/gv/tai-khoan", map[string]any{"id": x.idTK("gvsen"), "lenh": "vai", "vai_moi": QuanTri})
	sen.cam(403, "POST", "/api/gv/tai-khoan", map[string]any{"lenh": "ma_dang_ky", "truong": x.idTruong("THCS Hoa Mai")})
	for _, l := range []string{"duyet", "khoa", "sua", "them", "tu_choi"} {
		sen.cam(403, "POST", "/api/qt/truong", map[string]any{"id": x.idTruong("THCS Hoa Mai"), "lenh": l})
		sen.cam(403, "POST", "/api/qt/truong", map[string]any{"id": x.idTruong("THCS Hoa Sen"), "lenh": l})
	}
	sen.cam(403, "POST", "/api/qt/truong", map[string]any{"id": x.idTruong("THCS Hoa Mai"), "lenh": "duyet_ca"})
	for _, d := range []string{"/api/qt/may-chu"} {
		sen.cam(403, "GET", d, nil)
	}
	gvSen.cam(403, "GET", "/api/qt/nhat-ky", nil)
	if k, _ := sen.ok("GET", "/api/qt/truong", nil, ""); len(k["ds"].([]any)) != 1 {
		t.Error("quản trị trường xem được danh sách trường khác", k)
	}

	// Ca thi: trường này không thấy của trường kia; quản trị trường thấy ca của giáo viên trường mình.
	sen.ok("POST", "/api/qt/truong", map[string]any{"id": x.idTruong("THCS Hoa Sen"), "lenh": "duyet_ca", "bat": false}, "")
	id, ma := gvSen.moCaMau()
	for _, c := range []struct {
		y *mayThu
		n int
	}{{gvSen, 1}, {sen, 1}, {x, 1}, {gvMai, 0}, {mai, 0}} {
		if n := c.y.soViec(); n != c.n {
			t.Errorf("thấy %d kỳ thi, phải là %d", n, c.n)
		}
	}
	for _, d := range []string{"/api/ca/" + id, "/api/ca/" + id + "/ket-qua", "/api/tt/ky/" + id, "/api/tt/ky/" + id + "/ma", "/api/gt/" + id + "/phong", "/api/gv/tong-hop?ca=" + id} {
		mai.cam(403, "GET", d, nil)
		gvMai.cam(403, "GET", d, nil)
		sen.ok("GET", strings.Replace(d, "/api/gv/tong-hop?ca="+id, "/api/ca/"+id, 1), nil, "")
	}
	if k, _ := khach.ok("GET", "/api/ts/ca?ma="+ma, nil, ""); k["truong"] != "THCS Hoa Sen" {
		t.Error("học sinh không thấy đúng tên trường", k["truong"])
	}
	if k, _ := mai.ok("GET", "/api/gv/theo-doi", nil, ""); len(k["ca"].([]any)) != 0 {
		t.Error("trang theo dõi lộ kỳ thi của trường khác", k)
	}

	// Khóa trường: mọi người của trường đó bị đưa ra ngay, trường khác không ảnh hưởng, học sinh đang thi vẫn làm tiếp.
	p := x.vaoThi(ma, "000001")
	x.ok("POST", "/api/qt/truong", map[string]string{"id": x.idTruong("THCS Hoa Sen"), "lenh": "khoa"}, "")
	gvSen.cam(401, "GET", "/api/gv/viec", nil)
	sen.cam(401, "GET", "/api/gv/viec", nil)
	khach.cam(403, "POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "sen", "mat_khau": mk})
	gvMai.ok("GET", "/api/gv/viec", nil, "")
	x.ok("POST", "/api/ts/nhip", map[string]any{}, p)
	x.ok("POST", "/api/qt/truong", map[string]string{"id": x.idTruong("THCS Hoa Sen"), "lenh": "mo"}, "")
	sen.ok("GET", "/api/gv/viec", nil, "")

	// Nhật ký: quản trị hệ thống thấy hết, quản trị trường chỉ thấy việc của trường mình.
	_, raw = x.ok("GET", "/api/qt/nhat-ky", nil, "")
	for _, v := range []string{"truong_dang_ky", "truong_duyet", "truong_khoa", "tk_duyet", "ca_mo", "gvmai", "dang_nhap"} {
		if !bytes.Contains(raw, []byte(v)) {
			t.Errorf("nhật ký thiếu %s", v)
		}
	}
	if _, raw := mai.ok("GET", "/api/qt/nhat-ky", nil, ""); bytes.Contains(raw, []byte("gvsen")) || !bytes.Contains(raw, []byte("gvmai")) {
		t.Errorf("nhật ký của quản trị trường sai phạm vi: %s", raw)
	}
}

func TestTuChoiTruongVaThemTruong(t *testing.T) {
	x := dungHeThong(t)
	khach := x.trinhDuyetMoi()
	khach.ok("POST", "/api/truong/dang-ky", map[string]string{"ten_truong": "Trường Ma", "lien_he": "a@b.vn", "ho_ten": "Kẻ Lạ", "dang_nhap": "kela", "mat_khau": mk}, "")
	x.ok("POST", "/api/qt/truong", map[string]string{"id": x.idTruong("Trường Ma"), "lenh": "tu_choi"}, "")
	if ch := x.m.CauHinh(); len(ch.Truong) != 0 || len(ch.TaiKhoan) != 1 {
		t.Fatal("từ chối rồi mà còn sót", ch.Truong, len(ch.TaiKhoan))
	}
	k, _ := x.ok("POST", "/api/qt/truong", map[string]string{"lenh": "them", "ten": "THPT Lập Sẵn", "ho_ten": "Thầy Hiệu", "dang_nhap": "hieu"}, "")
	y := x.trinhDuyetMoi()
	y.ok("POST", "/api/gv/dang-nhap", map[string]any{"dang_nhap": "hieu", "mat_khau": k["mat_khau"]}, "")
	if k, _ := y.ok("GET", "/api/toi", nil, ""); k["vai_tro"] != QuanTriTruong || k["ten_truong"] != "THPT Lập Sẵn" {
		t.Fatal(k)
	}
	y.cam(403, "POST", "/api/gv/tai-khoan", map[string]string{"lenh": "ma_dang_ky"}) // mật khẩu do hệ thống tạo: đổi rồi mới làm việc
	y.ok("POST", "/api/gv/doi-mat-khau", map[string]string{"moi": mk}, "")
	// Mã đăng ký của trường nào chỉ dùng cho trường đó.
	k, _ = y.ok("POST", "/api/gv/tai-khoan", map[string]string{"lenh": "ma_dang_ky"}, "")
	x.truongMoi("THPT Khác", "khac")
	z := map[string]any{"ho_ten": "Cô Mới", "dang_nhap": "moi", "mat_khau": mk, "ma": k["ma"], "truong": x.idTruong("THPT Khác")}
	khach.cam(400, "POST", "/api/gv/dang-ky", z)
	z["truong"] = x.idTruong("THPT Lập Sẵn")
	khach.ok("POST", "/api/gv/dang-ky", z, "")
	khach.ok("GET", "/api/gv/viec", nil, "")
}

func TestMayMotTruongKhongNhanTruongKhac(t *testing.T) {
	x := dungTruong(t)
	khach := x.trinhDuyetMoi()
	khach.cam(403, "POST", "/api/truong/dang-ky", map[string]string{"ten_truong": "THCS Khác", "lien_he": "0900 000 000", "ho_ten": "Cô Khác", "dang_nhap": "khac", "mat_khau": mk})
	if k, _ := khach.ok("GET", "/api/truong-mo", nil, ""); k["nhieu_truong"] != false {
		t.Fatal(k)
	}
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "nhieu_truong", "bat": true}, "")
	x.truongMoi("THCS Khác", "khac")
	x.cam(400, "POST", "/api/qt/lenh", map[string]any{"lenh": "nhieu_truong", "bat": false})
}

func TestCapQuyenMoCaThi(t *testing.T) {
	x := dungHeThong(t)
	sen := x.truongMoi("THCS Hoa Sen", "sen")
	gv := sen.gvCua("THCS Hoa Sen", "gvsen")
	mai := x.truongMoi("THCS Hoa Mai", "mai")
	k, _ := gv.ok("POST", "/api/tt/mau", map[string]string{}, "")
	id := k["id"].(string)
	mo, xin, duyet := "/api/tt/ky/"+id+"/mo-ca", "/api/tt/ky/"+id+"/xin-duyet", "/api/tt/ky/"+id+"/duyet"
	trong := map[string]string{}
	gv.cam(403, "POST", mo, trong)
	gv.cam(403, "POST", duyet, map[string]any{"duoc": true}) // không tự duyệt cho mình
	sen.cam(400, "POST", duyet, map[string]any{"duoc": true})
	gv.ok("POST", xin, trong, "")
	gv.cam(403, "POST", duyet, map[string]any{"duoc": true})
	mai.cam(403, "POST", duyet, map[string]any{"duoc": true})
	if k, _ := sen.ok("GET", "/api/toi", nil, ""); k["cho"].(map[string]any)["ca"].(float64) != 1 {
		t.Error("quản trị trường không được báo có kỳ thi chờ duyệt", k)
	}
	gv.cam(403, "POST", mo, trong)
	sen.ok("POST", duyet, map[string]any{"duoc": false, "ly_do": "Câu 3 thiếu hình"}, "")
	if k, _ := gv.ok("GET", "/api/tt/ky/"+id, nil, ""); k["duyet"].(map[string]any)["ly_do"] != "Câu 3 thiếu hình" {
		t.Error("giáo viên không thấy lý do trả lại", k["duyet"])
	}
	gv.cam(403, "POST", mo, trong)
	gv.ok("POST", xin, trong, "")
	sen.ok("POST", duyet, map[string]any{"duoc": true}, "")
	// Đã duyệt mà sửa đề thì phải duyệt lại.
	gv.ok("POST", "/api/tt/ky/"+id+"/tron", trong, "")
	gv.cam(403, "POST", mo, trong)
	gv.ok("POST", xin, trong, "")
	sen.ok("POST", duyet, map[string]any{"duoc": true}, "")
	// Sửa trên trang soạn cũng vậy, trừ phần phiếu nộp bài không đụng đến đề.
	T := "/api/tt/ky/" + id
	gv.ok("PATCH", T, map[string]any{"cai_dat": map[string]any{"phieu": map[string]any{"giam_thi": "Cô Hoa"}}}, "")
	if k, _ := gv.ok("GET", T, nil, ""); k["duyet"] == nil {
		t.Error("đổi phiếu mà mất duyệt")
	}
	gv.ok("PATCH", T, map[string]any{"phut": 50}, "")
	gv.cam(403, "POST", mo, trong)
	mai.cam(403, "PATCH", T, map[string]any{"phut": 5})
	mai.cam(403, "GET", T+"/dau", nil)
	mai.cam(403, "POST", T+"/cau", map[string]any{"viec": "xoa_het"})
	gv.ok("POST", xin, trong, "")
	sen.ok("POST", duyet, map[string]any{"duoc": true}, "")
	gv.ok("POST", mo, trong, "")
	mai.cam(403, "GET", "/api/ca/"+id+"/cham-tay", nil)
	mai.cam(403, "GET", "/api/ca/"+id+"/phieu-nop?tat_ca=1", nil)
	mai.cam(403, "GET", "/api/gv/bien-ban?ca="+id, nil)
	// Quản trị trường mở thẳng được; giáo viên được cấp quyền tự mở thì không phải xin nữa.
	sen.moCaMau()
	b, loai := tepGui("x.goide", []byte("x"), map[string]string{"ma": "1"})
	if ma, _, _ := gv.goi("POST", "/api/ca/nap-goi", b, loai); ma != 403 {
		t.Error("nạp gói đề để tránh bước duyệt được", ma)
	}
	sen.ok("POST", "/api/gv/tai-khoan", map[string]any{"id": x.idTK("gvsen"), "lenh": "tu_mo_ca", "bat": true}, "")
	gv.moCaMau()
}

func TestHanMucTruong(t *testing.T) {
	x := dungHeThong(t)
	sen := x.truongMoi("THCS Hoa Sen", "sen")
	x.ok("POST", "/api/qt/truong", map[string]any{"id": x.idTruong("THCS Hoa Sen"), "lenh": "sua", "ten": "THCS Hoa Sen", "toi_da_em": 50}, "")
	id, _ := sen.moCaMau() // 30 em
	k, _ := sen.ok("POST", "/api/tt/mau", map[string]string{}, "")
	mo := "/api/tt/ky/" + k["id"].(string) + "/mo-ca"
	sen.cam(400, "POST", mo, map[string]string{})
	for _, l := range []map[string]any{{"lenh": "mo_de"}, {"lenh": "ket_thuc", "ep": true}} {
		sen.ok("POST", "/api/ca/"+id+"/lenh", l, "")
	}
	sen.ok("POST", mo, map[string]string{}, "")
	// Trường khác không bị tính chung hạn mức.
	x.truongMoi("THCS Hoa Mai", "mai").moCaMau()
}

func TestDeChungNhieuTruong(t *testing.T) {
	x := dungHeThong(t)
	sen, mai := x.truongMoi("THCS Hoa Sen", "sen"), x.truongMoi("THCS Hoa Mai", "mai")
	gv := sen.gvCua("THCS Hoa Sen", "gvsen")
	k, _ := x.ok("POST", "/api/tt/mau", map[string]int{"so_em": 60}, "")
	id := k["id"].(string)
	x.gioChung(id)
	k, _ = x.ok("GET", "/api/tt/ky/"+id, nil, "")
	if k["de_chung"] != true || len(k["phan"].([]any)) != 2 || k["chua_co"] != nil {
		t.Fatal(k)
	}
	k, _ = x.ok("POST", "/api/tt/ky/"+id+"/mo-ca", map[string]string{}, "")
	cas := map[string][2]string{}
	for _, c := range k["ca"].([]any) {
		c := c.(map[string]any)
		cas[c["ten_truong"].(string)] = [2]string{c["ky"].(string), c["ma"].(string)}
	}
	s, a := cas["THCS Hoa Sen"], cas["THCS Hoa Mai"]
	if s[0] == "" || a[0] == "" || s[1] == a[1] {
		t.Fatal(cas)
	}
	// Mỗi trường thấy đúng một ca của mình, không xem được đề và đáp án.
	for _, c := range []struct {
		y       *mayThu
		co, khg string
	}{{sen, s[0], a[0]}, {mai, a[0], s[0]}} {
		if n := c.y.soViec(); n != 1 {
			t.Error("số kỳ thi thấy được:", n)
		}
		c.y.ok("GET", "/api/ca/"+c.co, nil, "")
		c.y.cam(403, "GET", "/api/ca/"+c.khg, nil)
		for _, d := range []string{"", "/cau-hoi", "/ma", "/de/101", "/file-dap-an.xlsx"} {
			c.y.cam(403, "GET", "/api/tt/ky/"+id+d, nil)
		}
		for _, l := range []string{"mo_de", "dong", "xoa", "cho_bat_dau"} { // chưa được cấp quyền bắt đầu
			c.y.cam(403, "POST", "/api/ca/"+c.co+"/lenh", map[string]any{"lenh": l, "bat": true})
		}
	}
	if n := x.soViec(); n != 1 {
		t.Error("quản trị hệ thống phải thấy đề chung là một việc, thấy", n)
	}
	// Học sinh trường này không vào được bằng mã của trường kia.
	sbd := func(ma string) string {
		_, c, _, _ := x.m.caTheoMa(ma)
		return c.Phieu()[0].SBD
	}
	x.cam(400, "POST", "/api/ts/dang-nhap", map[string]string{"ma_ca": a[1], "sbd": sbd(s[1]), "lop": "9A"})
	p, q := x.vaoThi(s[1], sbd(s[1])), x.vaoThi(a[1], sbd(a[1]))
	kk, _ := x.ok("GET", "/api/ts/ca?ma="+s[1], nil, "")
	if kk["ky_thi"] != id || kk["truong"] != "THCS Hoa Sen" {
		t.Error(kk)
	}

	// Trường giao ca cho giáo viên trông coi.
	gv.cam(403, "GET", "/api/ca/"+s[0], nil)
	sen.cam(400, "POST", "/api/ca/"+s[0]+"/lenh", map[string]any{"lenh": "giao", "nguoi": x.idTK("mai")})
	sen.ok("POST", "/api/ca/"+s[0]+"/lenh", map[string]any{"lenh": "giao", "nguoi": x.idTK("gvsen")}, "")
	gv.ok("GET", "/api/ca/"+s[0], nil, "")
	gv.ok("GET", "/api/gt/"+s[0]+"/phong", nil, "")
	gv.cam(403, "GET", "/api/tt/ky/"+id+"/ma", nil)

	// Trung tâm cho trường Hoa Sen tự bắt đầu; Hoa Mai thì trung tâm bắt đầu.
	x.ok("POST", "/api/ca/"+s[0]+"/lenh", map[string]any{"lenh": "cho_bat_dau", "bat": true}, "")
	gv.ok("POST", "/api/ca/"+s[0]+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	mai.cam(403, "POST", "/api/ca/"+a[0]+"/lenh", map[string]any{"lenh": "mo_de"})
	if k, _ := x.ok("POST", "/api/tt/ky/"+id+"/lenh", map[string]any{"lenh": "mo_de"}, ""); k["xong"].(float64) != 1 || len(k["chua"].([]any)) != 0 {
		t.Fatal(k)
	}
	x.ok("POST", "/api/ts/nhip", lam(1, 1, "A"), p)
	x.ok("POST", "/api/ts/nhip", lam(1, 1, "B"), q)
	if k, _ := x.ok("GET", "/api/gv/theo-doi", nil, ""); len(k["ca"].([]any)) != 2 || len(k["truong"].([]any)) != 2 {
		t.Error("trang theo dõi", k)
	}
	if k, _ := sen.ok("GET", "/api/gv/theo-doi", nil, ""); len(k["ca"].([]any)) != 1 {
		t.Error("trường thấy kỳ thi của trường khác ở trang theo dõi", k)
	}
	x.cam(400, "DELETE", "/api/tt/ky/"+id, nil)
	for _, l := range []string{"ket_thuc", "mo_dap_an"} {
		if k, _ := x.ok("POST", "/api/tt/ky/"+id+"/lenh", map[string]any{"lenh": l, "ep": true}, ""); k["xong"].(float64) != 2 {
			t.Fatal(l, k)
		}
	}
	// Kết quả hai trường gộp về một bảng điểm.
	_, raw := x.ok("GET", "/api/tt/ky/"+id+"/bang-diem", nil, "")
	var bd []struct {
		Truong string   `json:"truong"`
		Diem   *float64 `json:"diem"`
	}
	json.Unmarshal(raw, &bd)
	co := map[string]int{}
	for _, d := range bd {
		if d.Diem != nil {
			co[d.Truong]++
		}
	}
	if co["THCS Hoa Sen"] != 30 || co["THCS Hoa Mai"] != 30 {
		t.Fatalf("gộp điểm thiếu trường: %v", co)
	}
	x.ok("DELETE", "/api/tt/ky/"+id, nil, "")
	sen.cam(404, "GET", "/api/ca/"+s[0], nil)
}

func TestDeChungBaoTruongChuaKhop(t *testing.T) {
	x := dungHeThong(t)
	x.truongMoi("THCS Hoa Sen", "sen")
	mai := x.truongMoi("THCS Hoa Mai", "mai")
	k, _ := x.ok("POST", "/api/tt/mau", map[string]int{"so_em": 60}, "")
	id := k["id"].(string)
	x.ok("POST", "/api/qt/truong", map[string]string{"id": x.idTruong("THCS Hoa Mai"), "lenh": "khoa"}, "")
	if ma, k, _ := x.goi("POST", "/api/tt/ky/"+id+"/mo-ca", map[string]string{}, ""); ma != 400 || !strings.Contains(k["loi"].(string), "THCS Hoa Mai") {
		t.Error("trường bị khóa mà vẫn mở kỳ thi chung, hoặc không nói rõ trường nào:", ma, k)
	}
	mai.cam(401, "GET", "/api/gv/viec", nil)
}

func TestTongHopDiemNhieuCa(t *testing.T) {
	x := dungTruong(t)
	thi := func(em ...string) string {
		id, ma := x.moCaMau()
		ps := []string{}
		for _, e := range em {
			ps = append(ps, x.vaoThi(ma, e))
		}
		x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "mo_de"}, "")
		for _, p := range ps {
			x.ok("POST", "/api/ts/nhip", lam(1, 1, "A"), p)
		}
		x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
		return id
	}
	a, b := thi("000001", "000002"), thi("000001")
	x.ok("POST", "/api/ca/"+a+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
	x.cam(400, "GET", "/api/gv/tong-hop?ca="+a+","+b, nil) // ca thứ hai chưa chấm
	x.cam(400, "GET", "/api/gv/tong-hop?ca=", nil)
	x.ok("POST", "/api/ca/"+b+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
	_, raw := x.ok("GET", "/api/gv/tong-hop?ca="+a+","+b, nil, "")
	var k bangTongHop
	if err := json.Unmarshal(raw, &k); err != nil {
		t.Fatal(err)
	}
	if len(k.Ca) != 2 || len(k.Em) != 30 || len(k.Lop) == 0 {
		t.Fatal(len(k.Ca), len(k.Em), len(k.Lop))
	}
	for _, e := range k.Em {
		co := 0
		for i, d := range e.Diem {
			if (d == nil) != e.Vang[i] {
				t.Errorf("%s kỳ thi %d: điểm %v, vắng %v", e.SBD, i, d, e.Vang[i])
			}
			if d != nil {
				co++
			}
		}
		if can := map[string]int{"000001": 2, "000002": 1}[e.SBD]; co != can || e.SoBai != can {
			t.Errorf("%s có %d điểm, phải là %d", e.SBD, co, can)
		}
	}
	if _, raw := x.ok("GET", "/api/gv/tong-hop.xlsx?ca="+a+","+b, nil, ""); !bytes.HasPrefix(raw, []byte("PK")) {
		t.Error("file Excel hỏng")
	}
}

// goiTu gọi thẳng vào máy chủ như một máy khác trong mạng, hoặc như đường hầm.
func (x *mayThu) goiTu(ip, host, pt, duong string, dau map[string]string, than any) *httptest.ResponseRecorder {
	j, _ := json.Marshal(than)
	r := httptest.NewRequest(pt, "http://"+host+duong, bytes.NewReader(j))
	r.RemoteAddr, r.Host = ip+":5000", host
	r.Header.Set("Content-Type", "application/json")
	for k, v := range dau {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	x.m.Handler().ServeHTTP(w, r)
	return w
}

// Máy học sinh chỉ có trình duyệt, chưa cài gì, gõ địa chỉ http của máy chủ là vào thi được.
func TestHocSinhVaoThangKhongCaiGi(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	hs := func(pt, duong string, than any) *httptest.ResponseRecorder {
		return x.goiTu("192.168.1.50", "192.168.1.10", pt, duong, nil, than)
	}
	for _, d := range []string{"/hoc-sinh", "/tinh/thi.js", "/api/trang-chu", "/api/ts/ca?ma=" + ma} {
		if w := hs("GET", d, nil); w.Code != 200 {
			t.Errorf("học sinh không mở được %s: %d", d, w.Code)
		}
	}
	if w := hs("GET", "/hoc-sinh", nil); !strings.Contains(w.Body.String(), "/tinh/thi.js") {
		t.Error("trang học sinh bị thay bằng trang cài đặt")
	}
	if w := hs("POST", "/api/ts/dang-nhap", map[string]string{"ma_ca": ma, "sbd": "000001", "lop": x.lop(ma, "000001"), "may": "m"}); w.Code != 200 {
		t.Error("không vào thi được", w.Code, w.Body)
	}
	// Mật khẩu và đề của giáo viên thì không đi qua đường chưa mã hóa.
	for _, d := range []string{"/api/gv/viec", "/api/toi", "/api/ca/" + id, "/api/tt/ky/" + id} {
		if w := hs("GET", d, nil); w.Code != 403 {
			t.Errorf("%s mở được qua http: %d", d, w.Code)
		}
	}
	if w := hs("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}); w.Code != 403 {
		t.Error("đăng nhập giáo viên qua http được", w.Code)
	}
	if w := hs("GET", "/giao-vien", nil); strings.Contains(w.Body.String(), "/tinh/giao-vien.js") {
		t.Error("trang giáo viên mở ra qua http")
	}
	if d := x.m.DiaChiThi(); len(d) > 0 && !strings.HasPrefix(d[0], "http://") {
		t.Error("địa chỉ phát cho học sinh phải là http", d)
	}
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "chi_https", "bat": true}, "")
	if w := hs("GET", "/api/ts/ca?ma="+ma, nil); w.Code != 403 {
		t.Error("đã đòi https mà học sinh vẫn vào bằng http", w.Code)
	}
}

func TestVaoQuaInternet(t *testing.T) {
	x := dungTruong(t)
	_, ma := x.moCaMau()
	mien := "thi.phonggd.edu.vn"
	ham := func(xff, pt, duong string, than any) *httptest.ResponseRecorder {
		return x.goiTu("127.0.0.1", mien, pt, duong, map[string]string{"X-Forwarded-For": xff}, than)
	}
	vao := map[string]string{"dang_nhap": "quantri", "mat_khau": mk}
	if w := ham("203.0.113.9", "POST", "/api/gv/dang-nhap", vao); w.Code != 403 {
		t.Fatal("tên miền chưa khai báo mà giáo viên đăng nhập được", w.Code)
	}
	k, _ := x.ok("GET", "/api/qt/may-chu", nil, "")
	if k["internet"].(map[string]any)["thay"] != mien {
		t.Error("không gợi ý tên miền vừa thấy", k["internet"])
	}
	x.cam(400, "POST", "/api/qt/lenh", map[string]any{"lenh": "dia_chi_ngoai", "dia_chi": "không phải tên miền"})
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "dia_chi_ngoai", "dia_chi": "https://" + mien + "/"}, "")
	w := ham("203.0.113.9", "POST", "/api/gv/dang-nhap", vao)
	if w.Code != 200 || !strings.Contains(w.Header().Get("Set-Cookie"), "Secure") {
		t.Fatal("giáo viên không vào được qua Internet", w.Code, w.Body, w.Header())
	}
	if w := ham("203.0.113.9", "GET", "/api/ts/ca?ma="+ma, nil); w.Code != 200 {
		t.Error("học sinh không vào được qua Internet", w.Code)
	}
	// Người ở ngoài không được coi là ngồi tại máy chủ, dù yêu cầu đến từ 127.0.0.1.
	if w := ham("203.0.113.9", "GET", "/api/toi", nil); strings.Contains(w.Body.String(), `"tai_cho":true`) {
		t.Error("người ngoài Internet bị coi là ngồi tại máy chủ")
	}
	// Dò mật khẩu: chặn theo địa chỉ thật, không né được bằng cách tự khai địa chỉ ở đầu X-Forwarded-For.
	for i := range 40 {
		ham(fmt.Sprintf("10.0.0.%d, 198.51.100.7", i), "POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": fmt.Sprint("dò", i), "mat_khau": "sai"})
	}
	if w := ham("10.9.9.9, 198.51.100.7", "POST", "/api/gv/dang-nhap", vao); w.Code != 429 {
		t.Error("tự khai địa chỉ để né chặn được", w.Code)
	}
	if w := ham("203.0.113.9", "POST", "/api/gv/dang-nhap", vao); w.Code != 200 {
		t.Error("người khác bị chặn lây", w.Code)
	}
	// Máy trong mạng không giả làm đường hầm được.
	if w := x.goiTu("192.168.1.66", mien, "GET", "/api/toi", map[string]string{"X-Forwarded-For": "1.2.3.4"}, nil); w.Code != 403 {
		t.Error("máy trong mạng tự nhận là đường hầm", w.Code)
	}
}

// Ca đã chấm lâu rồi được cất khỏi bộ nhớ, nhưng vẫn nằm trong danh sách và mở ra xem được như cũ.
func TestCatVaMoLaiCaCu(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	p := x.vaoThi(ma, "000001")
	for _, l := range []map[string]any{{"lenh": "mo_de"}, {"lenh": "ket_thuc", "ep": true}} {
		x.ok("POST", "/api/ca/"+id+"/lenh", l, "")
	}
	x.m.catCaCu(-100*time.Hour, 0)
	if x.m.ca[id] == nil {
		t.Fatal("kỳ thi chưa chấm mà đã cất")
	}
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
	x.m.catCaCu(-100*time.Hour, time.Hour)
	if x.m.ca[id] == nil {
		t.Fatal("kỳ thi đang có người xem mà đã cất")
	}
	x.m.catCaCu(-100*time.Hour, 0)
	xem := func(x *mayThu) {
		t.Helper()
		if x.m.ca[id] != nil {
			t.Fatal("kỳ thi chưa được cất")
		}
		k, _ := x.ok("GET", "/api/gv/viec", nil, "")
		c := k["ds"].([]any)[0].(map[string]any)["ca"].(map[string]any)
		if c["trang_thai"] != "da_cham" || c["da_vao"].(float64) != 1 || c["so_em"].(float64) != 30 {
			t.Fatal(c)
		}
		x.cam(404, "GET", "/api/ts/ca?ma="+ma, nil)
		if ma, _, _ := x.goi("POST", "/api/ts/nhip", map[string]any{}, p); ma != 401 {
			t.Error("phiên của kỳ thi đã cất", ma)
		}
	}
	xem(x)
	if k, _ := x.ok("GET", "/api/ca/"+id+"/ket-qua", nil, ""); len(k["bai"].([]any)) != 30 {
		t.Fatal(k)
	}
	x.m.catCaCu(-100*time.Hour, 0)
	x.tat()
	y := bat(t, x.dir)
	y.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, "")
	xem(y)
	y.ok("GET", "/api/gv/tong-hop?ca="+id, nil, "")
	y.m.catCaCu(-100*time.Hour, 0)
	y.ok("DELETE", "/api/tt/ky/"+id, nil, "")
	if y.soViec() != 0 {
		t.Error("xóa kỳ thi đã cất không hết")
	}
}

// Dữ liệu của bản 2.1: nâng lên thành một trường, mọi tài khoản và ca thi nằm trong trường đó.
func TestNangCapTuBan21(t *testing.T) {
	x := dungTruong(t)
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "trang_chu", "ten_truong": "THCS Mẫu"}, "")
	an := x.giaoVien("an")
	id, ma := an.moCaMau()
	x.tat()
	f := filepath.Join(x.dir, "cau-hinh.json")
	b, _ := os.ReadFile(f)
	var c map[string]any
	json.Unmarshal(b, &c)
	delete(c, "ban")
	delete(c, "truong")
	c["ma_dang_ky"] = "12345678"
	for _, t := range c["tai_khoan"].([]any) {
		delete(t.(map[string]any), "truong")
	}
	for _, t := range c["ca"].(map[string]any) {
		delete(t.(map[string]any), "truong")
	}
	b, _ = json.Marshal(c)
	os.WriteFile(f, b, 0o600)
	y := bat(t, x.dir)
	ch := y.m.CauHinh()
	if len(ch.Truong) != 1 || ch.Truong[0].Ten != "THCS Mẫu" || ch.Truong[0].DuyetCa || ch.NhieuTruong || ch.Ca[id].Ma != ma || ch.Ca[id].Truong != ch.Truong[0].ID {
		t.Fatalf("%+v %+v", ch.Truong, ch.Ca)
	}
	gv := y.dangNhap("an@truong.vn")
	if gv.soViec() != 1 {
		t.Error("giáo viên mất kỳ thi sau khi nâng cấp")
	}
	gv.moCaMau()
	z := y.trinhDuyetMoi()
	z.ok("POST", "/api/gv/dang-ky", map[string]string{"ho_ten": "Cô Mới", "dang_nhap": "moi", "mat_khau": mk, "ma": "1234 5678"}, "")
	z.ok("GET", "/api/gv/viec", nil, "")
	y.tat()
	if w := bat(t, x.dir); len(w.m.CauHinh().Truong) != 1 {
		t.Error("mở lại lần nữa thì sinh thêm trường")
	}
}

func TestHeThongMoiMoLaiKhongTuThemTruong(t *testing.T) {
	x := dungHeThong(t)
	x.tat()
	if y := bat(t, x.dir); len(y.m.CauHinh().Truong) != 0 {
		t.Fatal(y.m.CauHinh().Truong)
	}
}

func TestDuPhongMangTheoTruongVaNhatKy(t *testing.T) {
	x := dungHeThong(t)
	sen := x.truongMoi("THCS Hoa Sen", "sen")
	k, _ := x.ok("POST", "/api/qt/lenh", map[string]string{"lenh": "tao_ma_ghep"}, "")
	d := bat(t, t.TempDir())
	d.ok("POST", "/api/thiet-lap", map[string]any{"vai": VaiDuPhong, "dia_chi": fmt.Sprintf("127.0.0.1:%d", x.tls), "ma_ghep": k["ma"]}, "")
	id, ma := sen.moCaMau()
	idCu, _ := sen.moCaMau()
	for _, l := range []map[string]any{{"lenh": "mo_de"}, {"lenh": "ket_thuc", "ep": true}, {"lenh": "mo_dap_an"}} {
		sen.ok("POST", "/api/ca/"+idCu+"/lenh", l, "")
	}
	x.m.catCaCu(-100*time.Hour, 0)
	p := x.vaoThi(ma, "000001")
	cho(t, "bản sao khớp", func() bool {
		d.m.mu.RLock()
		defer d.m.mu.RUnlock()
		b, c := d.m.banSao[id], d.m.banSao[idCu]
		return b != nil && c != nil && b.Rev() == x.m.ca[id].Rev() && c.Rev() == x.m.CauHinh().Ca[idCu].Cat.Rev && d.m.ch.phanChung().vanTay() == x.m.ch.phanChung().vanTay() &&
			daiTep(d.m.tepNhatKy()) == daiTep(x.m.tepNhatKy())
	})
	x.tat()
	d.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, "")
	d.ok("POST", "/api/qt/lenh", map[string]string{"lenh": "tiep_quan"}, "")
	y := d.dangNhap("sen")
	if y.soViec() != 2 {
		t.Error("quản trị trường mất kỳ thi sau khi máy dự phòng tiếp quản")
	}
	y.ok("GET", "/api/ca/"+idCu+"/ket-qua", nil, "")
	d.ok("POST", "/api/ts/nhip", map[string]any{}, p)
	if _, raw := y.ok("GET", "/api/qt/nhat-ky", nil, ""); !bytes.Contains(raw, []byte("ca_mo_dap_an")) {
		t.Errorf("nhật ký không theo sang máy dự phòng: %s", raw)
	}
}

// Học sinh vào bằng link trên GitHub: link tự mang địa chỉ máy chủ khi GitHub chưa ghi, và gọn lại khi đã ghi.
func TestLinkGitHubChoHocSinh(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	link := func() string {
		k, _ := x.ok("GET", "/api/ca/"+id, nil, "")
		return k["link"].(string)
	}
	if l := link(); l != "" && !strings.HasPrefix(l, "https://khaothiso.vercel.app/hoc-sinh/?ca="+ma+"&mc=") {
		t.Error("link trong trường:", l)
	}
	noi := ""
	g := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, `{"dia_chi": %q}`, noi) }))
	defer g.Close()
	x.m.gitHub.goc = g.URL + "/"
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "dia_chi_ngoai", "dia_chi": "thi.phonggd.edu.vn"}, "")
	if l := link(); l != "https://khaothiso.vercel.app/hoc-sinh/?ca="+ma+"&mc=thi.phonggd.edu.vn" {
		t.Error(l)
	}
	noi = "https://thi.phonggd.edu.vn"
	x.m.gitHub.luc = time.Time{}
	x.m.gitHub.xem()
	if l := link(); l != "https://khaothiso.vercel.app/hoc-sinh/?ca="+ma {
		t.Error("GitHub đã ghi địa chỉ mà link vẫn dài:", l)
	}
	// Trình duyệt ở trang GitHub gọi chéo sang máy chủ: phải được phép cho phần học sinh, không cho phần giáo viên.
	for d, can := range map[string]string{"/api/ts/ca?ma=" + ma: "*", "/api/trang-chu": "*", "/api/gv/viec": "", "/api/toi": ""} {
		w := x.goiTu("127.0.0.1", "thi.phonggd.edu.vn", "GET", d, map[string]string{"X-Forwarded-For": "203.0.113.5", "Origin": "https://thiebithocsovn.github.io"}, nil)
		if c := w.Header().Get("Access-Control-Allow-Origin"); c != can {
			t.Errorf("%s: cho phép gọi chéo %q, phải là %q", d, c, can)
		}
	}
	// Giáo viên vào từ Internet: trang ca thi cần một mảng, và không chỉ địa chỉ trong trường cho người ở xa.
	w := x.goiTu("127.0.0.1", "thi.phonggd.edu.vn", "POST", "/api/gv/dang-nhap", map[string]string{"X-Forwarded-For": "203.0.113.5"}, map[string]string{"dang_nhap": "quantri", "mat_khau": mk})
	w = x.goiTu("127.0.0.1", "thi.phonggd.edu.vn", "GET", "/api/ca/"+id, map[string]string{"X-Forwarded-For": "203.0.113.5", "Cookie": strings.Split(w.Header().Get("Set-Cookie"), ";")[0]}, nil)
	if !strings.Contains(w.Body.String(), `"dia_chi":[]`) {
		t.Errorf("địa chỉ cho người ở xa: %d %.300s", w.Code, w.Body)
	}
	if w := x.goiTu("127.0.0.1", "thi.phonggd.edu.vn", "OPTIONS", "/api/ts/nhip", map[string]string{"X-Forwarded-For": "203.0.113.5"}, nil); w.Code != 204 {
		t.Error("trình duyệt hỏi trước bị từ chối", w.Code)
	}
}
