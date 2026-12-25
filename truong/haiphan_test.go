package truong

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/goi"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// dungCaHaiPhan: câu 1, 2 trắc nghiệm và câu 3 tự luận là phần đầu, câu 4 thực hành chỉ mở sau khi nộp phần đầu.
func dungCaHaiPhan(t *testing.T, soEm int) *bo {
	pa := []LuaChon{{NoiDung: "1"}, {NoiDung: "2"}}
	cau := []CauThi{{So: 1, Loai: TracNghiem, NoiDung: "tn1", PhuongAn: pa, Diem: 1}, {So: 2, Loai: TracNghiem, NoiDung: "tn2", PhuongAn: pa, Diem: 1},
		{So: 3, Loai: TuLuan, NoiDung: "Viết đoạn văn", Diem: 2}, {So: 4, Loai: ThucHanh, NoiDung: "Đề bài thực hành", Diem: 6}}
	da := DapAnDe{MaDe: "101", Cau: []DapAnCau{{So: 1, Goc: 1, Loai: TracNghiem, Dung: "A", Diem: 1}, {So: 2, Goc: 2, Loai: TracNghiem, Dung: "B", Diem: 1},
		{So: 3, Goc: 3, Loai: TuLuan, Diem: 2}, {So: 4, Goc: 4, Loai: ThucHanh, Diem: 6}}}
	return dungCaVoi(t, soEm, cau, da, CaiDat{}, func(x *goi.ThongTin) { x.GioRieng, x.HaiPhan = true, true })
}

func (b *bo) nhip(p string, y YeuCauNhip) TraNhip {
	b.t.Helper()
	r, err := b.ca.Nhip(p, y)
	if err != nil {
		b.t.Fatal(err)
	}
	return r
}

func TestNopPhanDauMoiMoThucHanh(t *testing.T) {
	b := dungCaHaiPhan(t, 2)
	p := b.vao("001", "m1")
	if r := b.nhip(p, YeuCauNhip{NopPhan1: true}); r.Phan1Luc != 0 {
		t.Fatal("chưa mở đề mà đã nộp được phần đầu")
	}
	b.moRieng(0)
	r := b.lam(p)
	if !r.HaiPhan || r.Phan1Luc != 0 || len(r.Khoa) == 0 || len(r.KhoaTH) != 0 {
		t.Fatalf("mới vào làm thì chưa được có khóa phần thực hành: %+v", r)
	}
	// Mở đề bằng khóa đã nhận: chỉ thấy phần đầu.
	_, kin, _ := b.ca.DeMaHoa(p)
	de, err := goi.GiaiMaDe("k1", "101", r.Khoa, kin)
	if err != nil || len(de.Cau) != 3 || len(de.KinTH) == 0 {
		t.Fatalf("%d câu %v", len(de.Cau), err)
	}
	if err := goi.MoThucHanh("k1", &de, r.Khoa); err == nil {
		t.Fatal("khóa phần đầu mở được phần thực hành")
	}
	if r := b.nhip(p, YeuCauNhip{CanKhoa: true}); len(r.KhoaTH) != 0 {
		t.Fatal("xin là được khóa phần thực hành")
	}
	// Chưa nộp phần đầu thì không làm được thực hành.
	b.gui(p, TraLoiGui{1, 1, "A"}, TraLoiGui{4, 2, "bai.docx"})
	if c := b.cau("001"); c[1] != "A" || c[4] != "" {
		t.Fatal("nhận bài thực hành khi chưa nộp phần đầu:", c)
	}
	if _, err := b.ca.NopTep(p, 4, "bai.docx", []byte("x")); err == nil || !strings.Contains(err.Error(), "trước") {
		t.Fatal("nhận tệp thực hành khi chưa nộp phần đầu:", err)
	}

	b.gio += 10 * motPhut
	luc := b.gio
	r = b.nhip(p, YeuCauNhip{NopPhan1: true, TraLoi: []TraLoiGui{{2, 3, "B"}}}) // câu vừa sửa đi cùng lệnh nộp
	if r.Phan1Luc != luc || len(r.KhoaTH) == 0 || r.NopLuc != 0 {
		t.Fatalf("%+v", r)
	}
	if err := goi.MoThucHanh("k1", &de, r.KhoaTH); err != nil || len(de.Cau) != 4 || de.Cau[3].NoiDung != "Đề bài thực hành" || de.KinTH != nil {
		t.Fatal(err, len(de.Cau))
	}
	// Nộp rồi thì phần đầu khóa hẳn, phần thực hành làm được. Giờ vẫn tính chung.
	b.gio += motPhut
	r = b.nhip(p, YeuCauNhip{NopPhan1: true, TraLoi: []TraLoiGui{{1, 9, "C"}, {3, 10, "viết thêm"}, {4, 11, "bai.docx"}}})
	if c := b.cau("001"); c[1] != "A" || c[2] != "B" || c[3] != "" || c[4] != "bai.docx" {
		t.Fatal(c)
	}
	if r.Phan1Luc != luc || r.Muon || r.HanNop != r.LamLuc+motGio {
		t.Fatalf("nộp lại phần đầu làm đổi giờ nộp: %+v", r)
	}
	if _, err := b.ca.NopTep(p, 4, "bai.docx", []byte("nội dung")); err != nil {
		t.Fatal(err)
	}
	// Giám thị thấy em nào đã sang phần thực hành.
	p2 := b.vao("002", "m2")
	b.lam(p2)
	x := b.ca.TrangGiamThi("", "", "thuc_hanh", 1)
	if x.Dem["thuc_hanh"] != 1 || x.Dem["dang_lam"] != 2 || len(x.Em) != 1 || x.Em[0].SBD != "001" || x.Em[0].Phan1Luc != luc {
		t.Fatalf("%+v", x)
	}

	// Mất điện, đăng nhập lại ở máy khác: vẫn ở phần thực hành và nhận lại đủ hai khóa.
	b.ca.Dong()
	b.mo()
	if err := b.ca.ChoDoiMay([]string{"001"}, "gt"); err != nil {
		t.Fatal(err)
	}
	k, err := b.ca.DangNhap("001", "123456", "m9", "ip")
	if err != nil || k.TraNhip.Phan1Luc != luc || !k.TraNhip.HaiPhan {
		t.Fatalf("%+v %v", k, err)
	}
	p = k.Phien
	if r := b.nhip(p, YeuCauNhip{CanKhoa: true}); len(r.Khoa) == 0 || len(r.KhoaTH) == 0 {
		t.Fatalf("%+v", r)
	}
	b.nop(p)
	if r := b.nhip(p, YeuCauNhip{CanKhoa: true}); r.NopLuc == 0 || len(r.KhoaTH) != 0 {
		t.Fatalf("%+v", r)
	}
	if err := b.ca.KetThuc(true, "gt"); err != nil {
		t.Fatal(err)
	}
	if err := b.ca.MoDapAn(b.ma.DapAn, "gt"); err != nil {
		t.Fatal(err)
	}
	if e := b.ca.DanhSach("")[0]; e.Diem != 2 || e.ChoCham != 1 {
		t.Errorf("chấm sai: %+v", e)
	}
	if _, err := b.ca.PhieuCua("001", true, true, true); err != nil {
		t.Error(err)
	}
}

// Em bấm nhầm: giám thị mở lại phần đầu cho sửa, bài thực hành đã làm vẫn giữ.
func TestGiamThiMoLaiPhanDau(t *testing.T) {
	b := dungCaHaiPhan(t, 1)
	p := b.vao("001", "m1")
	b.moRieng(0)
	b.lam(p)
	if err := b.ca.MoLaiPhan1("001", "Cô Lan"); err == nil {
		t.Error("chưa nộp phần đầu mà mở lại được")
	}
	b.nhip(p, YeuCauNhip{NopPhan1: true, TraLoi: []TraLoiGui{{1, 1, "A"}}})
	b.gui(p, TraLoiGui{4, 2, "bai.docx"})
	if err := b.ca.MoLaiPhan1("001", "Cô Lan"); err != nil {
		t.Fatal(err)
	}
	if r := b.gui(p, TraLoiGui{1, 3, "B"}, TraLoiGui{4, 4, "khac.docx"}); r.Phan1Luc != 0 || b.cau("001")[1] != "B" || b.cau("001")[4] != "bai.docx" {
		t.Fatalf("%+v %v", r, b.cau("001"))
	}
	b.ca.Dong()
	b.mo()
	if r := b.nhip(p, YeuCauNhip{NopPhan1: true}); r.Phan1Luc != b.gio || len(r.KhoaTH) == 0 {
		t.Fatalf("%+v", r)
	}
	var co []string
	for _, x := range b.ca.NhatKy(50) {
		co = append(co, x.Loai)
	}
	if s := strings.Join(co, " "); strings.Count(s, "nop_phan1") != 2 || strings.Count(s, "mo_lai_phan1") != 1 {
		t.Error(s)
	}
	b.nop(p)
	if err := b.ca.MoLaiPhan1("001", "Cô Lan"); err == nil {
		t.Error("đã nộp cả bài thì phải mở lại bài trước")
	}
}

// Hết giờ khi còn ở phần đầu: thu bài như thường, không nhận nộp phần đầu muộn.
func TestHetGioKhiConOPhanDau(t *testing.T) {
	b := dungCaHaiPhan(t, 1)
	p := b.vao("001", "m1")
	b.moRieng(0)
	b.lam(p)
	b.gui(p, TraLoiGui{1, 1, "A"})
	b.gio += motGio + anHan + 1
	if r := b.nhip(p, YeuCauNhip{NopPhan1: true, CanKhoa: true}); r.Phan1Luc != 0 || len(r.KhoaTH) != 0 {
		t.Fatalf("hết giờ rồi vẫn sang được phần thực hành: %+v", r)
	}
	if r := b.nhip(p, YeuCauNhip{Nop: "het_gio"}); r.NopLuc == 0 {
		t.Fatalf("%+v", r)
	}
}

// Ca mở từ bản trước không chia phần: thực hành làm lúc nào cũng được.
func TestCaCuKhongChiaPhan(t *testing.T) {
	b := caDuLoai(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	r := b.nhip(p, YeuCauNhip{NopPhan1: true, CanKhoa: true, TraLoi: []TraLoiGui{{4, 1, "bai.docx"}}})
	if r.HaiPhan || r.Phan1Luc != 0 || len(r.KhoaTH) != 0 || b.cau("001")[4] != "bai.docx" {
		t.Fatalf("%+v", r)
	}
	if err := b.ca.MoLaiPhan1("001", "gt"); err == nil {
		t.Error("kỳ thi không chia phần")
	}
}

// Máy dự phòng tiếp quản giữa chừng phải biết em nào đã nộp phần đầu.
func TestMayDuPhongBietPhanDauDaNop(t *testing.T) {
	b := dungCaHaiPhan(t, 1)
	p := b.vao("001", "m1")
	f := filepath.Join(t.TempDir(), "sao.db")
	if err := SaoFileCa(b.ca, f); err != nil {
		t.Fatal(err)
	}
	s, err := MoBanSao(f)
	if err != nil {
		t.Fatal(err)
	}
	b.moRieng(0)
	b.lam(p)
	luc := b.nhip(p, YeuCauNhip{NopPhan1: true}).Phan1Luc
	g, err := b.ca.ThayDoi(s.Rev())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApDung(g); err != nil {
		t.Fatal(err)
	}
	s.Dong()
	c, err := MoCa(f, b.dongHo)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Dong()
	if r, err := c.Nhip(p, YeuCauNhip{CanKhoa: true}); err != nil || luc == 0 || r.Phan1Luc != luc || len(r.KhoaTH) == 0 {
		t.Fatalf("máy dự phòng: %+v %v", r, err)
	}
}
