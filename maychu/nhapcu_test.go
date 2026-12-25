package maychu

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/may"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// duLieuCu là một máy đã dùng: quản trị có một ca đã chấm, một đề hai lớp mới thi một lớp và một đề đang soạn;
// thầy An có một ca đã chấm. Máy đã tắt hẳn.
type duLieuCu struct {
	dir                      string
	mau, haiLop, nhap, cuaAn string // mã các kỳ thi
	caA, caB                 string // hai ca của đề hai lớp
	maMau                    string
}

func (x *mayThu) thiXong(ky, ma, sbd string) {
	x.t.Helper()
	p := x.vaoMoi(ma, sbd)
	x.ok("POST", "/api/ca/"+ky+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	x.ok("POST", "/api/ts/nhip", map[string]any{"lam": true}, p)
	x.ok("POST", "/api/ts/nhip", lam(1, 1, "A"), p)
	x.ok("POST", "/api/ts/nhip", map[string]any{"nop": "tu_nop"}, p)
	x.ok("POST", "/api/ca/"+ky+"/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	x.ok("POST", "/api/ca/"+ky+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
}

func (x *mayThu) lamDuLieuCu() (d duLieuCu) {
	x.t.Helper()
	d.dir = x.dir
	d.mau, d.maMau = x.moCaMau()
	x.thiXong(d.mau, d.maMau, "000001")

	d.haiLop = x.kyMoi()
	T := "/api/tt/ky/" + d.haiLop
	x.guiTep(T+"/them-lop", dsLop("9A", 3), nil)
	x.guiTep(T+"/them-lop?doi_sbd=1", dsLop("9B", 2), nil)
	x.ok("POST", T+"/tron", nil, "")
	k, _ := x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	for _, v := range k["ca"].([]any) {
		v := v.(map[string]any)
		if x.m.CauHinh().Ca[v["ky"].(string)].CacLop[0] == "9A" {
			d.caA = v["ky"].(string)
			x.thiXong(d.caA, v["ma"].(string), "01")
		} else {
			d.caB = v["ky"].(string)
		}
	}
	d.nhap = x.kyMoi()

	an := x.giaoVien("an")
	var ma string
	d.cuaAn, ma = an.moCaMau()
	an.thiXong(d.cuaAn, ma, "000002")
	x.tat()
	return d
}

type viecThay struct {
	ID  string `json:"id"`
	Ten string `json:"ten"`
	Ca  *struct {
		TrangThai string   `json:"trang_thai"`
		Ky        []string `json:"ky"`
		Lop       []string `json:"lop"`
		DaNop     int      `json:"da_nop"`
	} `json:"ca"`
	Soan map[string]any `json:"soan"`
}

// thay là danh sách ca thi người này nhìn thấy.
func (x *mayThu) thay() map[string]viecThay {
	x.t.Helper()
	_, raw := x.ok("GET", "/api/gv/viec", nil, "")
	var k struct{ DS []viecThay }
	if err := json.Unmarshal(raw, &k); err != nil {
		x.t.Fatal(err)
	}
	r := map[string]viecThay{}
	for _, v := range k.DS {
		r[v.ID] = v
	}
	return r
}

func chepTep(t testing.TB, tu, den string) {
	t.Helper()
	b, err := os.ReadFile(tu)
	if err == nil {
		os.MkdirAll(filepath.Dir(den), 0o700)
		err = os.WriteFile(den, b, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// coDiem kiểm tra mở được ca, xem được danh sách, bài làm và điểm.
func (x *mayThu) coDiem(ky, sbd string, soEm int) {
	x.t.Helper()
	k, raw := x.ok("GET", "/api/ca/"+ky+"/ket-qua", nil, "")
	if n := len(k["bai"].([]any)); n != soEm || !strings.Contains(string(raw), `"sbd":"`+sbd+`"`) || !strings.Contains(string(raw), `"nop_kieu":"tu_nop"`) {
		x.t.Fatalf("kỳ thi %s thiếu bài hoặc điểm (%d em): %.400s", ky, n, raw)
	}
	x.ok("GET", "/api/ca/"+ky+"/bang-diem.xlsx", nil, "")
	if _, raw := x.ok("GET", "/api/ca/"+ky+"/nhat-ky", nil, ""); !strings.Contains(string(raw), `"sbd":"`+sbd+`"`) {
		x.t.Fatal("mất nhật ký của kỳ thi", ky)
	}
}

// Chép tay các tệp ca thi, có hoặc không có trung-tam.db, sang một máy mới rồi mở chương trình.
func TestChepTayTepCaThiSangMayMoi(t *testing.T) {
	x := dungTruong(t)
	cu := x.lamDuLieuCu()
	for _, kem := range []bool{false, true} {
		t.Run(fmt.Sprintf("kem_trung_tam=%v", kem), func(t *testing.T) {
			y := dungHeThong(t)
			y.tat()
			fs, _ := filepath.Glob(filepath.Join(cu.dir, "ca", "*.db"))
			if len(fs) != 4 {
				t.Fatal(fs)
			}
			for _, f := range fs {
				chepTep(t, f, filepath.Join(y.dir, "ca", filepath.Base(f)))
			}
			if kem {
				chepTep(t, filepath.Join(cu.dir, "trung-tam.db"), filepath.Join(y.dir, "trung-tam.db"))
			}
			z := bat(t, y.dir).dangNhap("quantri")
			ds := z.thay()
			if kem {
				if len(ds) != 4 {
					t.Fatalf("phải thấy 4 việc: %+v", ds)
				}
				if v := ds[cu.haiLop]; v.Ca == nil || fmt.Sprint(v.Ca.Lop) != "[9A 9B]" || len(v.Ca.Ky) != 2 {
					t.Errorf("đề hai lớp phải gộp hai kỳ thi vào một dòng: %+v", v.Ca)
				}
			}
			tt := map[string]string{}
			for _, v := range ds {
				if v.Ca != nil {
					for _, k := range v.Ca.Ky {
						tt[k] = v.Ca.TrangThai
					}
				}
			}
			if len(tt) != 4 {
				t.Fatalf("thiếu kỳ thi: %v", tt)
			}
			z.coDiem(cu.mau, "000001", 30)
			z.coDiem(cu.caA, "01", 3)
			z.coDiem(cu.cuaAn, "000002", 30)
			if ch := z.m.CauHinh(); ch.Ca[cu.mau].Chu != z.idTK("quantri") {
				t.Errorf("kỳ thi không rõ chủ phải thuộc về quản trị, đang là %q", ch.Ca[cu.mau].Chu)
			}
			if s := z.trangThai(cu.caB); s != truong.Cho {
				t.Error(s)
			}
		})
	}
}

// ---- Nhập dữ liệu cũ bằng nút trên trang Máy chủ ----

// xongNhap chờ lượt nhập chạy xong rồi trả về kết quả.
func (x *mayThu) xongNhap() (k ketQuaNhap, loi string) {
	x.t.Helper()
	cho(x.t, "nhập xong", func() bool {
		_, raw := x.ok("GET", "/api/qt/du-lieu-cu", nil, "")
		var v struct {
			Viec struct {
				Dang bool        `json:"dang"`
				Loi  string      `json:"loi"`
				KQ   *ketQuaNhap `json:"kq"`
			} `json:"viec"`
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			x.t.Fatal(err)
		}
		if v.Viec.KQ != nil {
			k = *v.Viec.KQ
		}
		loi = v.Viec.Loi
		return !v.Viec.Dang && (loi != "" || v.Viec.KQ != nil)
	})
	return
}

func (x *mayThu) nhapTu(dir string) ketQuaNhap {
	x.t.Helper()
	x.ok("POST", "/api/qt/du-lieu-cu", map[string]any{"viec": "nhap", "duong": dir}, "")
	k, loi := x.xongNhap()
	if loi != "" {
		x.t.Fatal(loi)
	}
	return k
}

// danhMuc ghi lại tên, cỡ và nội dung mọi tệp trong thư mục, để biết thư mục cũ có bị đụng tới không.
func danhMuc(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if !i.IsDir() {
			nd, _ := os.ReadFile(p)
			fmt.Fprintf(&b, "%s %x\n", p, sha256.Sum256(nd))
		}
		return nil
	})
	return b.String()
}

func TestNhapDuLieuCu(t *testing.T) {
	cu := dungTruong(t).lamDuLieuCu()
	truoc := danhMuc(t, cu.dir)

	x := dungHeThong(t) // máy mới, đã dùng một thời gian: có trường, có giáo viên, có ca riêng
	x.truongMoi("THCS Mới", "binh")
	coSan, _ := x.moCaMau()
	k := x.nhapTu(cu.dir)
	if k.Ca != 4 || k.De != 4 || k.TaiKhoan != 1 || k.DaCo != 0 || len(k.Hong) != 0 || len(k.Khac) != 0 {
		t.Fatalf("%+v", k)
	}
	if danhMuc(t, cu.dir) != truoc {
		t.Error("nhập mà làm thay đổi thư mục cũ")
	}
	if ds, _ := filepath.Glob(filepath.Join(x.dir, "nhap-cu-*")); len(ds) != 0 {
		t.Error("để lại thư mục tạm:", ds)
	}
	xem := func(x *mayThu) {
		t.Helper()
		ds := x.thay()
		if len(ds) != 5 || ds[coSan].Ca == nil {
			t.Fatalf("phải thấy 4 đề cũ và 1 kỳ thi đang có: %+v", ds)
		}
		if v := ds[cu.haiLop]; v.Ca == nil || fmt.Sprint(v.Ca.Lop) != "[9A 9B]" || len(v.Ca.Ky) != 2 {
			t.Errorf("%+v", v.Ca)
		}
		if ds[cu.nhap].Soan["so_cau"].(float64) != 10 {
			t.Error("mất đề đang soạn")
		}
		x.coDiem(cu.mau, "000001", 30)
		x.coDiem(cu.caA, "01", 3)
		x.coDiem(cu.cuaAn, "000002", 30)
		if _, raw := x.ok("GET", "/api/tt/ky/"+cu.mau+"/bang-diem", nil, ""); !strings.Contains(string(raw), `"diem_truong"`) {
			t.Error("mất bảng điểm của đề")
		}
		// Giáo viên cũ đăng nhập bằng tài khoản cũ, thấy đúng ca của mình.
		an := x.dangNhap("an@truong.vn")
		if ds := an.thay(); len(ds) != 1 || ds[cu.cuaAn].Ca == nil {
			t.Errorf("%+v", ds)
		}
		an.coDiem(cu.cuaAn, "000002", 30)
	}
	xem(x)
	ch := x.m.CauHinh()
	if ch.Ca[cu.mau].Chu != x.idTK("quantri") || ch.Ca[cu.cuaAn].Truong == "" || ch.Ca[cu.mau].Cat == nil {
		t.Errorf("%+v", ch.Ca[cu.mau])
	}
	ma := map[string]string{}
	for ky, t2 := range ch.Ca {
		if ma[t2.Ma] != "" || len(t2.Ma) != 6 {
			t.Error("mã vào thi trùng hoặc trống:", ky, ma[t2.Ma], t2.Ma)
		}
		ma[t2.Ma] = ky
	}
	if ch.Ca[cu.mau].Ma != cu.maMau {
		t.Error("mã vào thi cũ phải giữ nguyên khi không trùng")
	}
	// Lớp 9B chưa thi ở máy cũ: thi tiếp ở máy mới được.
	x.thiXong(cu.caB, ch.Ca[cu.caB].Ma, "9B01")

	if k := x.nhapTu(cu.dir); k.Ca != 0 || k.De != 0 || k.TaiKhoan != 0 || k.DaCo != 4 {
		t.Errorf("nhập lần hai sinh thêm: %+v", k)
	}
	if s := x.trangThai(cu.caB); s != truong.DaCham {
		t.Error("nhập lại đè lên kỳ thi vừa thi:", s)
	}
	x.tat()
	y := bat(t, x.dir)
	xem(y.dangNhap("quantri"))
	_, raw := y.dangNhap("quantri").ok("GET", "/api/qt/nhat-ky", nil, "")
	if !strings.Contains(string(raw), `"viec":"nhap_cu"`) {
		t.Error("nhật ký quản trị chưa ghi việc nhập dữ liệu")
	}
}

// Máy mới chưa thiết lập gì: dùng tiếp trọn dữ liệu cũ, kể cả tài khoản quản trị.
func TestDungTiepDuLieuCuKhiMoLanDau(t *testing.T) {
	cu := dungTruong(t).lamDuLieuCu()
	ch := docCauHinh(t, cu.dir)
	x := bat(t, t.TempDir())
	moi := map[string]string{"vai": VaiTatCa, "ho_ten": "Người Khác", "dang_nhap": "khac", "mat_khau": mk}
	x.m.nhap.Dang = true
	x.cam(409, "POST", "/api/thiet-lap", moi)
	x.m.nhap.Dang = false
	x.nhapTu(cu.dir)
	x.cam(400, "POST", "/api/thiet-lap", moi)
	x.cam(401, "GET", "/api/gv/viec", nil)
	y := x.dangNhap("quantri")
	if ds := y.thay(); len(ds) != 4 {
		t.Fatalf("%+v", ds)
	}
	y.coDiem(cu.mau, "000001", 30)
	x.dangNhap("an@truong.vn").coDiem(cu.cuaAn, "000002", 30)
	nay := docCauHinh(t, x.dir)
	if nay.Vai != ch.Vai || len(nay.TaiKhoan) != len(ch.TaiKhoan) || nay.Ca[cu.caB].Ma != ch.Ca[cu.caB].Ma || nay.NhieuTruong || len(nay.Truong) != 1 {
		t.Errorf("%+v", nay)
	}
	a, _ := os.ReadFile(filepath.Join(cu.dir, "chung-chi.pem"))
	if b, _ := os.ReadFile(filepath.Join(x.dir, "chung-chi.pem")); string(a) != string(b) {
		t.Error("đổi chứng chỉ thì các máy học sinh đã cài phải cài lại")
	}
	x.tat()
	bat(t, x.dir).dangNhap("quantri").coDiem(cu.caA, "01", 3)
}

func docCauHinh(t *testing.T, dir string) (c CauHinh) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "cau-hinh.json"))
	if err == nil {
		err = json.Unmarshal(b, &c)
	}
	if err != nil {
		t.Fatal(err)
	}
	return
}

// Thư mục cũ chỉ còn các tệp ca thi, có một tệp hỏng: nhập được bao nhiêu thì nhập, tệp hỏng thì nói rõ.
func TestNhapThuMucThieuVaTepHong(t *testing.T) {
	cu := dungTruong(t).lamDuLieuCu()
	os.Remove(filepath.Join(cu.dir, "cau-hinh.json"))
	os.Remove(filepath.Join(cu.dir, "trung-tam.db"))
	os.Remove(filepath.Join(cu.dir, "bo-nao.db"))
	hong := filepath.Join(cu.dir, "ca", cu.caB+".db")
	os.WriteFile(hong, []byte(strings.Repeat("hỏng", 5000)), 0o600)

	moi := bat(t, t.TempDir())
	if ma, _, raw := moi.goi("POST", "/api/qt/du-lieu-cu", map[string]any{"viec": "nhap", "duong": cu.dir}, ""); ma != 400 || !strings.Contains(string(raw), "tài khoản") {
		t.Error("dữ liệu không có tài khoản thì phải tạo tài khoản trước:", ma, string(raw))
	}
	x := dungHeThong(t)
	os.WriteFile(filepath.Join(cu.dir, "cau-hinh.json"), []byte(`{"vai":`), 0o600) // chép dở
	k := x.nhapTu(cu.dir)
	if k.Ca != 3 || len(k.Hong) != 2 || !strings.Contains(k.Hong[0], cu.caB) || !strings.Contains(k.Hong[1], "cau-hinh.json") {
		t.Fatalf("%+v", k)
	}
	if ds := x.thay(); len(ds) != 3 {
		t.Errorf("%+v", ds)
	}
	x.coDiem(cu.caA, "01", 3)
	x.coDiem(cu.cuaAn, "000002", 30)
}

// Chép dữ liệu sang máy mới từ sớm, sau đó vẫn thi ở máy cũ: bản đã thi phải thắng bản chưa thi.
func TestNhapCaThiSauKhiDaChepMotPhan(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	nhap := x.kyMoi()
	x.tat()
	y := bat(t, t.TempDir())
	y.nhapTu(x.dir)
	y = y.dangNhap("quantri")
	if s := y.trangThai(id); s != truong.Cho {
		t.Fatal(s)
	}
	soTruoc := len(y.thay())

	z := bat(t, x.dir).dangNhap("quantri")
	z.thiXong(id, ma, "000001")
	T := "/api/tt/ky/" + nhap
	z.guiTep(T+"/them-lop", dsLop("9A", 3), nil)
	z.ok("POST", T+"/tron", nil, "")
	k, _ := z.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	z.thiXong(nhap, k["ma"].(string), "01")
	z.tat()

	kq := y.nhapTu(x.dir)
	if kq.Ca != 2 || kq.De != 2 {
		t.Errorf("%+v", kq)
	}
	y.coDiem(id, "000001", 30)
	y.coDiem(nhap, "01", 3)
	if _, raw := y.ok("GET", T+"/bang-diem", nil, ""); strings.Count(string(raw), `"diem_truong"`) != 3 {
		t.Errorf("đề phải theo bản đã thi: %s", raw)
	}
	if n := len(y.thay()); n != soTruoc {
		t.Error("sinh thêm dòng:", n, soTruoc)
	}
}

func TestNhapKhiDangBan(t *testing.T) {
	cu := dungTruong(t)
	cu.moCaMau()
	x := dungHeThong(t)
	khoa, err := may.KhoaThuMuc(cu.dir) // chương trình cũ còn mở
	if err != nil {
		t.Fatal(err)
	}
	thu := map[string]any{"viec": "nhap", "duong": cu.dir}
	if ma, _, raw := x.goi("POST", "/api/qt/du-lieu-cu", thu, ""); ma != 409 || !strings.Contains(string(raw), "đang chạy") {
		t.Error(ma, string(raw))
	}
	khoa.Close()
	gv := x.truongMoi("THCS Khác", "chi")
	id, _ := x.moCaMau()
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	if ma, _, raw := x.goi("POST", "/api/qt/du-lieu-cu", thu, ""); ma != 409 || !strings.Contains(string(raw), "đang diễn ra") {
		t.Error(ma, string(raw))
	}
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	x.cam(400, "POST", "/api/qt/du-lieu-cu", map[string]any{"viec": "nhap", "duong": t.TempDir()})
	x.cam(400, "POST", "/api/qt/du-lieu-cu", map[string]any{"viec": "nhap", "duong": x.dir})
	gv.cam(403, "POST", "/api/qt/du-lieu-cu", thu)
	gv.cam(403, "GET", "/api/qt/du-lieu-cu", nil)
	if k := x.nhapTu(cu.dir); k.Ca != 1 {
		t.Errorf("%+v", k)
	}
}

// Máy chủ tự tìm thư mục dữ liệu của bản trước nằm quanh đó.
func TestTuTimDuLieuCu(t *testing.T) {
	cu := dungTruong(t).lamDuLieuCu()
	x := dungHeThong(t)
	goc := t.TempDir()
	noi := noiTimCu
	t.Cleanup(func() { noiTimCu = noi })
	noiTimCu = func(string) []noiTim { return []noiTim{{goc, 2}, {filepath.Join(goc, "khong-co"), 2}} }
	ben := filepath.Join(goc, "KhaoThi 3.9 [cũ]", "KhaoThi-DuLieu")
	os.MkdirAll(filepath.Dir(ben), 0o700)
	if err := os.CopyFS(ben, os.DirFS(cu.dir)); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(goc, "sâu", "quá", "mức", "ca"), 0o700)
	os.WriteFile(filepath.Join(goc, "sâu", "quá", "mức", "trung-tam.db"), nil, 0o600)
	trong := filepath.Join(x.dir, "du lieu cu") // chép cả thư mục cũ vào trong thư mục mới
	if err := os.CopyFS(trong, os.DirFS(cu.dir)); err != nil {
		t.Fatal(err)
	}
	tim := func(q string) map[string]nguonCu {
		_, raw := x.ok("GET", "/api/qt/du-lieu-cu"+q, nil, "")
		var k struct{ Tim []nguonCu }
		if err := json.Unmarshal(raw, &k); err != nil {
			t.Fatal(err)
		}
		r := map[string]nguonCu{}
		for _, n := range k.Tim {
			r[n.Duong] = n
		}
		return r
	}
	ds := tim("")
	if len(ds) != 2 || ds[ben].Moi != 4 || ds[ben].SoCa != 4 || ds[trong].Moi != 4 || !ds[ben].DayDu || ds[ben].Luc == 0 {
		t.Fatalf("%+v", ds)
	}
	x.nhapTu(ben)
	if ds := tim(""); ds[ben].Moi != 0 || ds[trong].Moi != 0 {
		t.Errorf("nhập xong mà vẫn báo có kỳ thi chưa nhập: %+v", ds)
	}
	os.RemoveAll(trong)
	if ds := tim("?tim=1"); len(ds) != 1 {
		t.Errorf("%+v", ds)
	}
}

// Chọn thư mục bằng trình duyệt: dùng khi dữ liệu cũ ở máy khác hoặc ở chỗ máy chủ không tự tìm thấy.
func TestGuiThuMucCuQuaTrinhDuyet(t *testing.T) {
	cu := dungTruong(t).lamDuLieuCu()
	x := dungHeThong(t)
	k, _ := x.ok("POST", "/api/qt/du-lieu-cu", map[string]any{"viec": "mo_lo"}, "")
	lo := k["lo"].(string)
	gui := func(ten string, b []byte) int {
		ma, _, _ := x.tho("POST", "/api/qt/du-lieu-cu/tep?lo="+lo+"&ten="+urlMa(ten), b, "", "Content-Type", "application/octet-stream")
		return ma
	}
	for _, sai := range []string{"../cau-hinh.json", "ca/../../x.db", `ca\..\x.db`, "KhaoThi.exe", "ca/x.db.tep/../../a", ""} {
		if ma := gui(sai, []byte("x")); ma != 400 {
			t.Error("nhận tên tệp lạ:", sai, ma)
		}
	}
	fs.WalkDir(os.DirFS(cu.dir), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && tepCu.MatchString(p) {
			b, _ := os.ReadFile(filepath.Join(cu.dir, p))
			if ma := gui(p, b); ma != 200 {
				t.Error(p, ma)
			}
		}
		return nil
	})
	x.ok("POST", "/api/qt/du-lieu-cu", map[string]any{"viec": "nhap", "lo": lo}, "")
	kq, loi := x.xongNhap()
	if loi != "" || kq.Ca != 4 || kq.De != 4 {
		t.Fatalf("%+v %s", kq, loi)
	}
	x.coDiem(cu.mau, "000001", 30)
	if ds, _ := filepath.Glob(filepath.Join(x.dir, "nhap-cu-*")); len(ds) != 0 {
		t.Error("để lại thư mục tạm:", ds)
	}
	x.cam(400, "POST", "/api/qt/du-lieu-cu", map[string]any{"viec": "nhap", "lo": "../ca"})
}

// Gộp hai hệ thống nhiều trường: trường và tài khoản khớp theo tên, không ai có thêm quyền quản trị hệ thống.
func TestNhapGhepTruongVaTaiKhoan(t *testing.T) {
	a := dungHeThong(t)
	qa := a.truongMoi("THCS Một", "mot")
	a.truongMoi("THCS Hai", "hai")
	idMot, _ := qa.moCaMau()
	a.tat()
	c := docCauHinh(t, a.dir)
	c.TaiKhoan = append(c.TaiKhoan, TaiKhoan{ID: "qt2", Ten: "Quản trị cũ", DangNhap: "quantri2", MatKhau: c.TaiKhoan[0].MatKhau, Vai: QuanTri, TrangThai: HoatDong})
	b, _ := json.Marshal(c)
	os.WriteFile(filepath.Join(a.dir, "cau-hinh.json"), b, 0o600)

	x := dungHeThong(t)
	x.truongMoi("Thcs - Một", "khac")
	k := x.nhapTu(a.dir)
	if k.Truong != 1 || k.TaiKhoan != 2 {
		t.Errorf("%+v", k)
	}
	ch := x.m.CauHinh()
	if len(ch.Truong) != 2 {
		t.Fatalf("%+v", ch.Truong)
	}
	if ch.Ca[idMot].Truong != ch.Truong[0].ID || ch.truongCuaNguoi(x.idTK("mot")) != ch.Truong[0].ID {
		t.Error("trường cùng tên phải là một")
	}
	if ch.coDangNhap("quantri2") {
		t.Error("quản trị hệ thống của máy cũ không được tự thành quản trị ở máy này")
	}
	ma := map[string]bool{}
	for _, t2 := range ch.Truong {
		if ma[t2.Ma] {
			t.Error("trùng mã trường", t2.Ma)
		}
		ma[t2.Ma] = true
	}
	if ds := x.dangNhap("mot").thay(); len(ds) != 1 {
		t.Errorf("%+v", ds)
	}
}

// Thi xong, người dùng chép riêng tệp .db khi chương trình còn mở: dữ liệu phải nằm đủ trong tệp đó, không còn sót ở -wal.
func TestTepCaDuNgayKhiDangMo(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	x.m.gonDia()
	for _, f := range []string{"ca/" + id + ".db", "trung-tam.db", "bo-nao.db"} {
		if s, err := os.Stat(filepath.Join(x.dir, f+"-wal")); err == nil && s.Size() > 0 {
			t.Errorf("%s còn %d byte chưa vào tệp chính", f, s.Size())
		}
	}
	y := dungHeThong(t)
	y.tat()
	chepTep(t, filepath.Join(x.dir, "ca", id+".db"), filepath.Join(y.dir, "ca", id+".db"))
	bat(t, y.dir).dangNhap("quantri").coDiem(id, "000001", 30)
}

// Tệp ca thi chép sang bị hỏng thì trang Máy chủ phải nói ra, không để ca biến mất không lý do.
func TestBaoTepCaKhongMoDuoc(t *testing.T) {
	x := dungHeThong(t)
	x.tat()
	os.WriteFile(filepath.Join(x.dir, "ca", "261224abcdef12.db"), []byte(strings.Repeat("hỏng", 3000)), 0o600)
	_, raw := bat(t, x.dir).dangNhap("quantri").ok("GET", "/api/qt/may-chu", nil, "")
	if !strings.Contains(string(raw), `"ca_hong":["261224abcdef12"]`) {
		t.Errorf("%s", raw)
	}
}

// Chép tay tệp ca thi vào thư mục khi chương trình đang mở: ca tự hiện, không phải tắt mở lại.
func TestChepTayKhiChuongTrinhDangMo(t *testing.T) {
	x := dungTruong(t)
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	xoa, _ := x.moCaMau()
	x.tat()
	y := dungHeThong(t)
	for _, ky := range []string{id, xoa} {
		chepTep(t, filepath.Join(x.dir, "ca", ky+".db"), filepath.Join(y.dir, "ca", ky+".db"))
	}
	os.WriteFile(filepath.Join(y.dir, "ca", "261224chepdo.db"), []byte("chép dở"), 0o600)
	y.m.nhanTepMoi()
	if ds := y.thay(); len(ds) != 0 {
		t.Fatal("tệp vừa có mặt có thể còn đang chép, phải chờ một lúc:", ds)
	}
	y.m.nhanTepMoi() // lần sau tệp không đổi nữa: đã chép xong
	if ds := y.thay(); len(ds) != 2 {
		t.Fatalf("%+v", ds)
	}
	y.coDiem(id, "000001", 30)
	y.ok("POST", "/api/ca/"+xoa+"/lenh", map[string]any{"lenh": "xoa"}, "")
	chepTep(t, filepath.Join(x.dir, "ca", xoa+".db"), filepath.Join(y.dir, "ca", xoa+".db"))
	y.m.nhanTepMoi()
	y.m.nhanTepMoi()
	if ds := y.thay(); len(ds) != 1 {
		t.Error("kỳ thi người dùng đã xóa không được tự hiện lại:", ds)
	}
}

// Hai máy tình cờ cấp cùng một mã vào thi: ca đang có giữ mã đã phát cho học sinh, ca nhập vào nhận mã khác.
func TestNhapTrungMaVaoThi(t *testing.T) {
	a := dungTruong(t)
	cu, ma := a.moCaMau()
	a.tat()
	x := dungTruong(t)
	co, _ := x.moCaMau()
	x.m.mu.Lock()
	the := x.m.ch.Ca[co]
	the.Ma = ma
	x.m.datTheCa(co, the)
	x.m.mu.Unlock()
	x.nhapTu(a.dir)
	ch := x.m.CauHinh()
	if ch.Ca[co].Ma != ma || ch.Ca[cu].Ma == ma || len(ch.Ca[cu].Ma) != 6 {
		t.Fatal(ma, ch.Ca[co].Ma, ch.Ca[cu].Ma)
	}
	x.vaoThi(ch.Ca[cu].Ma, "000001")
}
