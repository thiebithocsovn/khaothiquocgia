package maychu

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// kyMoi tạo kỳ thi có câu hỏi mẫu mà chưa có học sinh.
func (x *mayThu) kyMoi() string {
	x.t.Helper()
	k, _ := x.ok("POST", "/api/tt/nhap", map[string]any{}, "")
	id := k["id"].(string)
	x.guiTep("/api/tt/ky/"+id+"/cau-hoi", excel.MauCauHoi(), nil)
	return id
}

func (x *mayThu) guiTep(duong string, b []byte, them map[string]string) (int, string) {
	x.t.Helper()
	than, loai := tepGui("ds.xlsx", b, them)
	ma, _, raw := x.goi("POST", duong, than, loai)
	return ma, string(raw)
}

func dsLop(lop string, n int) []byte {
	var h [][]any
	for i := 1; i <= n; i++ {
		h = append(h, []any{fmt.Sprintf("%02d", i), fmt.Sprintf("Em %s %d", lop, i), lop})
	}
	return excel.Viet(excel.Trang{Ten: "DS", TieuDe: []string{"SBD", "Họ và tên", "Lớp"}, Rong: []float64{9, 30, 9}, Hang: h})
}

// vaoMoi vào thi bằng trang học sinh bản mới.
func (x *mayThu) vaoMoi(ma, sbd string) string {
	x.t.Helper()
	k, _ := x.ok("POST", "/api/ts/dang-nhap", map[string]any{"ma_ca": ma, "sbd": sbd, "may": "m" + ma + sbd, "giao_dien": 3140}, "")
	return k["phien"].(string)
}

func TestMotDeGanNhieuLop(t *testing.T) {
	x := dungTruong(t)
	gio := x.chinhGio()
	cu := x.kyMoi()
	if ma, s := x.guiTep("/api/tt/ky/"+cu+"/them-lop", dsLop("6C", 3), nil); ma != 200 {
		t.Fatal(ma, s)
	}
	id := x.kyMoi()
	T := "/api/tt/ky/" + id
	if ma, s := x.guiTep(T+"/them-lop", dsLop("6A", 3), nil); ma != 200 {
		t.Fatal(ma, s)
	}
	x.ok("POST", T+"/tron", nil, "")
	// Lớp đầu mở như một ca thường.
	k, _ := x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	maA := k["ma"].(string)
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	pA := x.vaoMoi(maA, "01")
	k, _ = x.ok("POST", "/api/ts/nhip", map[string]any{"khoa": true, "lam": true}, pA)
	if k["khoa"] == nil || k["lam_luc"].(float64) == 0 || k["han_nop"].(float64) != k["lam_luc"].(float64)+45*60_000 {
		t.Fatalf("bấm làm bài là có đề và có giờ riêng: %v", k)
	}
	lamLuc := k["lam_luc"]
	// Đang thi vẫn gán thêm được lớp khác. Lớp 6B cũng đánh số 01, 02 nên phải hỏi trước khi đổi số.
	ma, s := x.guiTep(T+"/them-lop", dsLop("6B", 2), nil)
	if ma != 409 || !strings.Contains(s, `"trung_sbd"`) || !strings.Contains(s, "6B01") {
		t.Fatal(ma, s)
	}
	if ma, s = x.guiTep(T+"/them-lop?doi_sbd=1", dsLop("6B", 2), nil); ma != 200 {
		t.Fatal(ma, s)
	}
	k, raw := x.ok("GET", T+"/lop-cu", nil, "")
	if !strings.Contains(string(raw), `"lop":"6C"`) {
		t.Fatal("chưa thấy lớp đã nhập ở kỳ thi trước:", string(raw))
	}
	x.ok("POST", T+"/gan-lop", map[string]any{"tu": []any{map[string]string{"ky": cu, "lop": "6C"}}, "doi_sbd": true}, "")
	k, _ = x.ok("GET", T, nil, "")
	if k["ca_theo_lop"] != true || len(k["lop"].([]any)) != 3 {
		t.Fatalf("%v", k["lop"])
	}
	ca := k["cac_ca"].([]any)
	if len(ca) != 1 || fmt.Sprint(ca[0].(map[string]any)["cac_lop"]) != "[6A]" {
		t.Fatal("kỳ thi đang diễn ra phải được ghi là của lớp 6A:", ca)
	}
	// Mở riêng lớp 6B.
	k, _ = x.ok("POST", T+"/mo-ca", map[string]any{"lop": []string{"6B"}}, "")
	moi := k["ca"].([]any)
	if len(moi) != 1 {
		t.Fatal(moi)
	}
	b := moi[0].(map[string]any)
	kyB, maB := b["ky"].(string), b["ma"].(string)
	if kyB == id || maB == maA || b["so_em"].(float64) != 2 {
		t.Fatal(b)
	}
	if n, _, _ := x.goi("POST", "/api/ts/tra-cuu", map[string]any{"ma_ca": maB, "sbd": "01", "giao_dien": 3110}, ""); n != 404 {
		t.Fatal("em lớp 6A không được vào kỳ thi của lớp 6B:", n)
	}
	k, _ = x.ok("GET", "/api/ca/"+kyB, nil, "")
	if k["de_chung"] != false || fmt.Sprint(k["cac_lop"]) != "[6B]" || k["goc"] != id {
		t.Fatalf("%v %v %v", k["de_chung"], k["cac_lop"], k["goc"])
	}
	if n, _, _ := x.goi("POST", T+"/bo-lop", map[string]string{"lop": "6B"}, ""); n != 400 {
		t.Fatal("lớp đang mở kỳ thi mà vẫn bỏ được:", n)
	}
	x.ok("POST", T+"/bo-lop", map[string]string{"lop": "6C"}, "")

	// Lớp 6A thi xong, máy chủ chấm ngay, không đợi lớp 6B.
	x.ok("POST", "/api/ts/nhip", map[string]any{"nop": "tu_nop"}, pA)
	if k, _ := x.ok("GET", "/api/ca/"+id+"/phieu-nop?sbd=01", nil, ""); k["bai"].([]any)[0].(map[string]any)["bat_dau"] != lamLuc {
		t.Error("biên bản ghi sai giờ em bắt đầu", k["bai"], lamLuc)
	}
	gio.Add(47 * 60_000)
	cho(t, "lớp 6A tự kết thúc và được chấm", func() bool { return x.trangThai(id) == truong.DaCham })
	if s := x.trangThai(kyB); s != truong.Cho {
		t.Fatal(s)
	}
	diem := func() (co int) {
		_, raw := x.ok("GET", T+"/bang-diem", nil, "")
		return strings.Count(string(raw), `"diem_truong"`) - strings.Count(string(raw), `"diem":null`)
	}
	cho(t, "điểm lớp 6A", func() bool { return diem() == 3 })
	if n, _, s := x.goi("GET", "/api/gv/bien-ban?ca="+id+","+kyB, nil, ""); n != 400 || !strings.Contains(string(s), "chưa chấm bài") {
		t.Fatal("lớp chưa thi xong mà in được biên bản:", n, string(s))
	}
	// Rồi tới lớp 6B.
	x.ok("POST", "/api/ca/"+kyB+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	pB := x.vaoMoi(maB, "6B01")
	x.ok("POST", "/api/ts/nhip", map[string]any{"lam": true}, pB)
	x.ok("POST", "/api/ca/"+kyB+"/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	x.ok("POST", "/api/ca/"+kyB+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
	if n := diem(); n != 5 {
		t.Fatal("bảng điểm gộp hai lớp phải có 5 em:", n)
	}
	k, _ = x.ok("GET", "/api/gv/tong-hop?ca="+id+","+kyB, nil, "")
	if len(k["ca"].([]any)) != 1 || len(k["em"].([]any)) != 5 {
		t.Fatal("một đề nhiều lớp là một cột điểm:", k["ca"])
	}
	// Biên bản: hai lớp chung một đề có cùng mã kỳ thi để in gộp; số liệu khớp bảng điểm.
	_, _, raw = x.goi("GET", "/api/gv/bien-ban?ca="+id+","+kyB, nil, "")
	var bb []banKetQua
	if err := json.Unmarshal(raw, &bb); err != nil || len(bb) != 2 || bb[0].KyThi != bb[1].KyThi || len(bb[0].Em) != 3 || len(bb[1].Em) != 2 {
		t.Fatal(err, string(raw))
	}
	if bb[0].TieuDe != "BIÊN BẢN TỔNG HỢP KẾT QUẢ KỲ THI MỚI" || bb[0].BatDau == 0 || bb[0].Em[0].Vang || !bb[0].Em[1].Vang || bb[1].Em[0].Lop != "6B" {
		t.Fatal(string(raw))
	}
	if n, _, _ := x.goi("GET", "/api/gv/bien-ban?ca=", nil, ""); n != 400 {
		t.Fatal(n)
	}
	_, raw = x.ok("GET", "/api/gv/viec", nil, "")
	if !strings.Contains(string(raw), `"so_lop":2`) || !strings.Contains(string(raw), `"lop":["6A","6B"]`) {
		t.Fatal(string(raw))
	}
	x.ok("DELETE", T, nil, "")
	if n, _, _ := x.goi("GET", "/api/ca/"+kyB, nil, ""); n != 404 {
		t.Fatal("xóa kỳ thi thì kỳ thi của mọi lớp phải mất theo:", n)
	}
}

func TestMoCaMoiLopCungLucVaGiaHan(t *testing.T) {
	x := dungTruong(t)
	gio := x.chinhGio()
	id := x.kyMoi()
	T := "/api/tt/ky/" + id
	x.guiTep(T+"/them-lop", dsLop("7A", 2), nil)
	x.guiTep(T+"/them-lop?doi_sbd=1", dsLop("7B", 2), nil)
	x.ok("POST", T+"/tron", nil, "")
	k, _ := x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	ca := k["ca"].([]any)
	if len(ca) != 2 {
		t.Fatal(ca)
	}
	if n, _, _ := x.goi("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, ""); n != 400 {
		t.Fatal("mọi lớp đã mở mà vẫn mở thêm được:", n)
	}
	ky, ma := ca[0].(map[string]any)["ky"].(string), ca[0].(map[string]any)["ma"].(string)
	luc := x.m.gio()
	x.ok("POST", T+"/lenh", map[string]any{"lenh": "mo_de", "den": luc + 10*60_000}, "")
	k, _ = x.ok("GET", "/api/ca/"+ky, nil, "")
	if k["han_vao"].(float64) != float64(luc+10*60_000) || k["trang_thai"] != truong.DangThi {
		t.Fatal(k["han_vao"], k["trang_thai"])
	}
	p := x.vaoMoi(ma, "01")
	gio.Add(11 * 60_000)
	k, _ = x.ok("POST", "/api/ts/nhip", map[string]any{"khoa": true, "lam": true}, p)
	if k["khoa"] != nil || k["lam_luc"] != nil {
		t.Fatal("quá giờ vào mà vẫn làm được", k)
	}
	x.ok("POST", "/api/ca/"+ky+"/lenh", map[string]any{"lenh": "han_vao", "den": x.m.gio() + 5*60_000}, "")
	k, _ = x.ok("POST", "/api/ts/nhip", map[string]any{"khoa": true, "lam": true}, p)
	if k["khoa"] == nil {
		t.Fatal("đã gia hạn mà chưa vào làm được", k)
	}
	k, _ = x.ok("GET", "/api/gt/"+ky+"/phong?trang=1", nil, "")
	if k["gio_rieng"] != true || k["han_vao"].(float64) == 0 {
		t.Fatal(k["gio_rieng"], k["han_vao"])
	}
	// Trang học sinh bản cũ không có nút “Làm bài”: báo ngay từ lúc vào phòng.
	if n, _, raw := x.goi("POST", "/api/ts/tra-cuu", map[string]any{"ma_ca": ma, "sbd": "02", "giao_dien": 370}, ""); n != 409 || !strings.Contains(string(raw), "giao_dien_cu") {
		t.Fatal(n, string(raw))
	}
}

func TestGanLopCuaNguoiKhac(t *testing.T) {
	x := dungTruong(t)
	cu := x.kyMoi()
	x.guiTep("/api/tt/ky/"+cu+"/them-lop", dsLop("8A", 2), nil)
	y := x.giaoVien("ba")
	id := y.kyMoi()
	if n, _, _ := y.goi("POST", "/api/tt/ky/"+id+"/gan-lop", map[string]any{"tu": []any{map[string]string{"ky": cu, "lop": "8A"}}}, ""); n != 403 {
		t.Fatal("lấy được danh sách lớp của giáo viên khác:", n)
	}
	if _, raw := y.ok("GET", "/api/tt/ky/"+id+"/lop-cu", nil, ""); strings.Contains(string(raw), "8A") {
		t.Fatal(string(raw))
	}
}

func TestNhapCauCoDatDiem(t *testing.T) {
	x := dungTruong(t)
	k, _ := x.ok("POST", "/api/tt/nhap", map[string]any{}, "")
	T := "/api/tt/ky/" + k["id"].(string)
	khoi := []any{map[string]any{"d": []string{"Câu 1: 1 + 1 bằng mấy?", "A. 1", "B. 2", "C. 3", "D. 4", "Đáp án: B", "Câu 2: 2 + 1 bằng mấy?", "A. 1", "B. 2", "C. 3", "D. 4", "Đáp án: C"}}}
	if n, _, raw := x.goi("POST", T+"/dan", map[string]any{"khoi": khoi, "luu": true, "diem": []float64{0.5, 0.3}}, ""); n != 400 {
		t.Fatal(n, string(raw))
	}
	x.ok("POST", T+"/dan", map[string]any{"khoi": khoi, "luu": true, "diem": []float64{0.5, 1.25}}, "")
	k, _ = x.ok("GET", T, nil, "")
	if k["tong_diem"].(float64) != 1.75 {
		t.Fatal(k["tong_diem"])
	}
	// Nhập cả file: xem trước không ghi gì, rồi nhập kèm điểm.
	ma, s := x.guiTep(T+"/cau-hoi?xem=1", excel.MauCauHoi(), nil)
	if ma != 200 || !strings.Contains(s, `"cau":[`) {
		t.Fatal(ma, s)
	}
	if k, _ = x.ok("GET", T, nil, ""); k["so_cau"].(float64) != 2 {
		t.Fatal("mới xem trước mà đã ghi vào đề")
	}
	if ma, s = x.guiTep(T+"/cau-hoi", excel.MauCauHoi(), map[string]string{"diem": "[1]"}); ma != 400 {
		t.Fatal(ma, s)
	}
}

// Đề đã thi xong được dùng lại cho lớp khác: lớp mới có mã riêng và giờ thi của mình, điểm lớp trước giữ nguyên.
func TestDungLaiDeCuChoLopKhac(t *testing.T) {
	x := dungTruong(t)
	id := x.kyMoi()
	T := "/api/tt/ky/" + id
	cu := time.Now().Add(-240 * time.Hour).Truncate(time.Second)
	x.ok("PATCH", T, map[string]any{"gio_du_kien": cu}, "")
	x.guiTep(T+"/them-lop", dsLop("5A", 2), nil)
	x.ok("POST", T+"/tron", nil, "")
	k, _ := x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	x.thiXong(id, k["ma"].(string), "01")

	if ma, s := x.guiTep(T+"/them-lop?doi_sbd=1", dsLop("5B", 3), nil); ma != 200 {
		t.Fatal(ma, s)
	}
	moi := time.Now().Add(2 * time.Hour).Truncate(time.Second)
	k, _ = x.ok("POST", T+"/mo-ca", map[string]any{"lop": []string{"5B"}, "gio_du_kien": moi}, "")
	b := k["ca"].([]any)[0].(map[string]any)
	gio := func(ky string) time.Time {
		k, _ := x.ok("GET", "/api/ca/"+ky, nil, "")
		g, err := time.Parse(time.RFC3339, k["thong_tin"].(map[string]any)["gio_du_kien"].(string))
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	if g := gio(b["ky"].(string)); !g.Equal(moi) {
		t.Error("phiếu dự thi của lớp mới phải in giờ mới:", g)
	}
	if g := gio(id); !g.Equal(cu) {
		t.Error("kỳ thi của lớp đã thi bị đổi giờ:", g)
	}
	x.coDiem(id, "01", 2)
	_, raw := x.ok("GET", "/api/gv/viec", nil, "")
	var ds struct {
		DS []struct {
			GioDuKien time.Time `json:"gio_du_kien"`
		}
	}
	json.Unmarshal(raw, &ds)
	if len(ds.DS) != 1 || !ds.DS[0].GioDuKien.Equal(moi) {
		t.Errorf("danh sách phải xếp theo giờ của kỳ thi mới mở: %s", raw)
	}
	x.thiXong(b["ky"].(string), b["ma"].(string), "5B01")
	if _, raw := x.ok("GET", T+"/bang-diem", nil, ""); strings.Count(string(raw), `"diem_truong"`) != 5 {
		t.Errorf("%s", raw)
	}

	// Đề soạn từ trước mà chưa mở ca nào: giờ mới là giờ của cả kỳ thi, không còn bị nhắc là đã qua giờ.
	id = x.kyMoi()
	T = "/api/tt/ky/" + id
	x.ok("PATCH", T, map[string]any{"gio_du_kien": cu, "mon": "Tin học", "ten": "Đề cũ"}, "")
	x.guiTep(T+"/them-lop", dsLop("5C", 2), nil)
	x.ok("POST", T+"/tron", nil, "")
	_, _, raw = x.goi("POST", T+"/mo-ca", map[string]any{"gio_du_kien": moi}, "")
	if strings.Contains(string(raw), "đã qua") {
		t.Errorf("%s", raw)
	}
	k, _ = x.ok("GET", T, nil, "")
	if g, _ := time.Parse(time.RFC3339, k["gio_du_kien"].(string)); !g.Equal(moi) {
		t.Error(g)
	}
}
