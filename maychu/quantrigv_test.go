package maychu

import (
	"bytes"
	"strings"
	"testing"
)

func (x *mayThu) tk(dn string) map[string]any {
	x.t.Helper()
	k, _ := x.ok("GET", "/api/gv/tai-khoan", nil, "")
	for _, t := range k["ds"].([]any) {
		if t := t.(map[string]any); t["dang_nhap"] == dn {
			return t
		}
	}
	return nil
}

func (x *mayThu) lenhTK(them map[string]any) map[string]any {
	x.t.Helper()
	k, _ := x.ok("POST", "/api/gv/tai-khoan", them, "")
	return k
}

func TestQuanTriThemSuaXoaGiaoVien(t *testing.T) {
	x := dungHeThong(t)
	sen := x.truongMoi("THCS Hoa Sen", "sen")
	x.truongMoi("THCS Hoa Mai", "mai")
	tSen, tMai := x.idTruong("THCS Hoa Sen"), x.idTruong("THCS Hoa Mai")
	x.ok("POST", "/api/qt/truong", map[string]any{"id": tSen, "lenh": "tinh", "tinh": "Thái Nguyên"}, "")
	x.cam(400, "POST", "/api/qt/truong", map[string]any{"id": tSen, "lenh": "tinh", "tinh": "Tỉnh Lạ"})
	sen.cam(403, "POST", "/api/qt/truong", map[string]any{"id": tMai, "lenh": "tinh", "tinh": "Cao Bằng"})

	// Quản trị trường chỉ thêm được giáo viên của trường mình.
	k := sen.lenhTK(map[string]any{"lenh": "them", "ho_ten": "Nông  Thị Lam", "dang_nhap": "lam", "cap_hoc": "thcs", "don_vi": "KHTN", "truong": tMai})
	tam := k["mat_khau"].(string)
	lam := x.tk("lam")
	if lam["ten"] != "Nông Thị Lam" || lam["truong"] != tSen || lam["cap_hoc"] != "thcs" || lam["trang_thai"] != HoatDong || lam["tinh"] != "Thái Nguyên" || lam["phai_doi"] != true || lam["vao_luc"].(float64) != 0 {
		t.Fatal(lam)
	}
	sen.cam(400, "POST", "/api/gv/tai-khoan", map[string]any{"lenh": "them", "ho_ten": "Trùng tên", "dang_nhap": "LAM"})
	sen.cam(403, "POST", "/api/gv/tai-khoan", map[string]any{"lenh": "them", "ho_ten": "Kẻ leo quyền", "dang_nhap": "leo", "vai_moi": QuanTri})
	sen.cam(400, "POST", "/api/gv/tai-khoan", map[string]any{"lenh": "them", "ho_ten": "Sai cấp", "dang_nhap": "sai", "cap_hoc": "dai_hoc"})

	// Mật khẩu tạm: đăng nhập được nhưng phải đặt mật khẩu mới rồi mới làm việc khác.
	y := x.trinhDuyetMoi()
	y.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "lam", "mat_khau": tam}, "")
	if k, _ := y.ok("GET", "/api/toi", nil, ""); k["phai_doi"] != true {
		t.Error(k)
	}
	if ma, k, _ := y.goi("GET", "/api/gv/viec", nil, ""); ma != 403 || k["ly_do"] != "doi_mat_khau" {
		t.Error("dùng mật khẩu tạm mà vẫn vào việc được", ma, k)
	}
	y.cam(400, "POST", "/api/gv/doi-mat-khau", map[string]string{"moi": tam})
	y.ok("POST", "/api/gv/doi-mat-khau", map[string]string{"moi": mk}, "")
	y.ok("GET", "/api/gv/viec", nil, "")
	y.cam(400, "POST", "/api/gv/doi-mat-khau", map[string]string{"moi": "matkhaukhac"}) // lần sau phải gõ mật khẩu đang dùng
	if x.tk("lam")["vao_luc"].(float64) == 0 {
		t.Error("không ghi lần đăng nhập gần nhất")
	}

	// Sửa hồ sơ. Chuyển trường là việc của quản trị hệ thống, sang trường mới thì chỉ còn quyền giáo viên.
	id := lam["id"]
	sen.lenhTK(map[string]any{"id": id, "lenh": "sua", "ho_ten": "Nông Thị Lam", "dang_nhap": "nonglam1990", "cap_hoc": "tieu_hoc", "don_vi": "Tổ 4", "truong": tMai})
	if l := x.tk("nonglam1990"); l["cap_hoc"] != "tieu_hoc" || l["truong"] != tSen {
		t.Error("quản trị trường chuyển được người sang trường khác", l)
	}
	sen.lenhTK(map[string]any{"id": id, "lenh": "vai", "vai_moi": QuanTriTruong})
	x.lenhTK(map[string]any{"id": id, "lenh": "sua", "ho_ten": "Nông Thị Lam", "dang_nhap": "nonglam1990", "truong": tMai})
	if l := x.tk("nonglam1990"); l["vai"] != GiaoVien || l["truong"] != tMai {
		t.Error("chuyển trường mà vẫn giữ quyền quản trị", l)
	}
	sen.cam(403, "POST", "/api/gv/tai-khoan", map[string]any{"id": id, "lenh": "sua", "ho_ten": "Lấy lại"})
	x.cam(400, "POST", "/api/gv/tai-khoan", map[string]any{"id": id, "lenh": "sua", "ho_ten": "Nông Thị Lam", "dang_nhap": "sen"})

	// Giáo viên tự sửa hồ sơ của mình, không tự đổi quyền hay trường.
	y.ok("POST", "/api/gv/ho-so", map[string]any{"ho_ten": "Nông Lam", "cap_hoc": "thcs", "don_vi": "KHTN", "vai": QuanTri, "truong": tSen}, "")
	if l := x.tk("nonglam1990"); l["ten"] != "Nông Lam" || l["cap_hoc"] != "thcs" || l["vai"] != GiaoVien || l["truong"] != tMai {
		t.Error(l)
	}

	// Khóa có lý do, đăng xuất khỏi mọi máy.
	x.lenhTK(map[string]any{"id": id, "lenh": "dang_xuat"})
	if ma, _, _ := y.goi("GET", "/api/gv/viec", nil, ""); ma != 401 {
		t.Error("đăng xuất khỏi mọi máy không có tác dụng", ma)
	}
	x.lenhTK(map[string]any{"id": id, "lenh": "khoa", "ly_do": "Chuyển công tác"})
	if ma, k, _ := y.goi("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "nonglam1990", "mat_khau": mk}, ""); ma != 403 || !strings.Contains(k["loi"].(string), "Chuyển công tác") {
		t.Error(ma, k)
	}
	if l := x.tk("nonglam1990"); l["khoa_ly_do"] != "Chuyển công tác" || l["khoa_luc"].(float64) == 0 {
		t.Error(l)
	}
	x.lenhTK(map[string]any{"id": id, "lenh": "mo"})
	if l := x.tk("nonglam1990"); l["khoa_ly_do"] != "" {
		t.Error(l)
	}

	// Còn đề thì không xóa được, hết đề thì xóa được.
	y = x.dangNhap("nonglam1990")
	de := y.kyMoi()
	if l := x.tk("nonglam1990"); l["so_de"].(float64) != 1 {
		t.Error(l)
	}
	x.cam(400, "POST", "/api/gv/tai-khoan", map[string]any{"id": id, "lenh": "xoa"})
	y.ok("DELETE", "/api/tt/ky/"+de, nil, "")
	x.lenhTK(map[string]any{"id": id, "lenh": "xoa"})
	if x.tk("nonglam1990") != nil {
		t.Error("chưa xóa")
	}

	// Nhật ký riêng của một người: việc người đó làm và việc quản trị làm với tài khoản đó.
	_, raw := x.ok("GET", "/api/qt/nhat-ky?tk="+x.idTK("sen"), nil, "")
	if !bytes.Contains(raw, []byte("tk_them")) || bytes.Contains(raw, []byte(`"nguoi":"Cô mai"`)) {
		t.Errorf("%s", raw)
	}
}

func TestLamNhieuTaiKhoanCungLuc(t *testing.T) {
	x := dungHeThong(t)
	sen := x.truongMoi("THCS Hoa Sen", "sen")
	x.truongMoi("THCS Hoa Mai", "mai")
	var ids []any
	for _, dn := range []string{"gv1", "gv2", "gv3"} {
		sen.lenhTK(map[string]any{"lenh": "them", "ho_ten": "Thầy " + dn, "dang_nhap": dn})
		ids = append(ids, x.idTK(dn))
	}
	// Người ngoài trường và chính mình bị bỏ qua kèm lý do, các người khác vẫn làm.
	k := sen.lenhTK(map[string]any{"ids": append(ids, x.idTK("mai"), x.idTK("sen")), "lenh": "khoa", "ly_do": "Nghỉ hè"})
	if k["xong"].(float64) != 3 || len(k["chua"].([]any)) != 2 || x.tk("gv2")["trang_thai"] != DaKhoa || x.tk("mai")["trang_thai"] != HoatDong {
		t.Fatal(k)
	}
	sen.lenhTK(map[string]any{"ids": ids, "lenh": "mo"})
	k = sen.lenhTK(map[string]any{"ids": ids, "lenh": "dat_lai"})
	mks := k["mat_khaus"].([]any)
	if len(mks) != 3 || mks[0].(map[string]any)["mat_khau"] == mks[1].(map[string]any)["mat_khau"] {
		t.Fatal(k)
	}
	y := x.trinhDuyetMoi()
	y.ok("POST", "/api/gv/dang-nhap", map[string]any{"dang_nhap": mks[1].(map[string]any)["dang_nhap"], "mat_khau": mks[1].(map[string]any)["mat_khau"]}, "")
	sen.lenhTK(map[string]any{"ids": ids, "lenh": "cap_hoc", "cap_hoc": "thcs"})
	sen.lenhTK(map[string]any{"ids": ids, "lenh": "tu_mo_ca", "bat": true})
	if l := x.tk("gv3"); l["cap_hoc"] != "thcs" || l["tu_mo_ca"] != true {
		t.Error(l)
	}
	sen.cam(400, "POST", "/api/gv/tai-khoan", map[string]any{"ids": ids, "lenh": "la"})
}

func TestLanVaoDocLaiTuNhatKy(t *testing.T) {
	x := dungTruong(t)
	x.dangNhap("quantri")
	luc := x.tk("quantri")["vao_luc"].(float64)
	if luc == 0 {
		t.Fatal("chưa có lần đăng nhập")
	}
	x.tat()
	y := bat(t, x.m.thuMuc)
	if y.m.lanVao()[y.idTK("quantri")] != int64(luc) {
		t.Error("tắt bật lại thì mất lần đăng nhập gần nhất")
	}
}
