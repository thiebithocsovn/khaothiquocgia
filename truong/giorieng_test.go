package truong

import (
	"errors"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/goi"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

const motPhut = 60_000

// dungCaRieng dựng ca mà giờ làm bài của từng em tính từ lúc em bấm “Làm bài”.
func dungCaRieng(t *testing.T, soEm int) *bo {
	t.Helper()
	var cau []CauThi
	da := DapAnDe{MaDe: "101"}
	for i := 1; i <= 4; i++ {
		cau = append(cau, CauThi{So: i, Loai: TracNghiem, NoiDung: "?"})
		da.Cau = append(da.Cau, DapAnCau{So: i, Loai: TracNghiem, Dung: "A", Diem: 2.5})
	}
	return dungCaVoi(t, soEm, cau, da, CaiDat{}, func(x *goi.ThongTin) { x.GioRieng = true })
}

func (b *bo) moRieng(hanVao int64) {
	b.t.Helper()
	if err := b.ca.MoDeDen(b.ma.MoDe, "Cô Lan", hanVao); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bo) lam(phien string) TraNhip {
	b.t.Helper()
	r, err := b.ca.Nhip(phien, YeuCauNhip{Lam: true, CanKhoa: true})
	if err != nil {
		b.t.Fatal(err)
	}
	return r
}

func TestGioTinhTuLucTungEmBamLamBai(t *testing.T) {
	b := dungCaRieng(t, 2)
	p1, p2 := b.vao("001", "m1"), b.vao("002", "m2")
	if r := b.lam(p1); r.LamLuc != 0 || len(r.Khoa) > 0 {
		t.Fatalf("chưa mở đề mà đã vào làm được: %+v", r)
	}
	b.moRieng(0)
	r, err := b.ca.Nhip(p1, YeuCauNhip{CanKhoa: true})
	if err != nil || r.TrangThai != DangThi || !r.GioRieng || r.HanNop != 0 || len(r.Khoa) > 0 {
		t.Fatalf("chưa bấm làm bài thì chưa có giờ và chưa được mở đề: %+v %v", r, err)
	}
	b.gio += 3 * motPhut
	luc1 := b.gio
	if r = b.lam(p1); r.LamLuc != luc1 || r.HanNop != luc1+motGio || len(r.Khoa) == 0 {
		t.Fatalf("em 1: %+v", r)
	}
	b.gio += 7 * motPhut
	if r = b.lam(p2); r.LamLuc != b.gio || r.HanNop != b.gio+motGio {
		t.Fatalf("em 2: %+v", r)
	}
	if r = b.lam(p1); r.LamLuc != luc1 || r.HanNop != luc1+motGio {
		t.Fatal("bấm lại thì giờ không được tính lại từ đầu")
	}
	// Mất điện: mở lại vẫn đúng giờ của từng em.
	b.ca.Dong()
	b.mo()
	if r = b.gui(p1, TraLoiGui{1, 1, "A"}); r.LamLuc != luc1 || r.HanNop != luc1+motGio || r.Muon {
		t.Fatalf("sau khi mở lại: %+v", r)
	}
	if err := b.ca.CongGio([]string{"001"}, 5, "gt", "máy treo"); err != nil {
		t.Fatal(err)
	}
	if d := b.dong1("001"); d.HanNop != luc1+motGio+5*motPhut || d.LamLuc != luc1 {
		t.Fatalf("cộng giờ: %+v", d)
	}
}

func TestGioRiengTuThuBaiTheoTungEm(t *testing.T) {
	b := dungCaRieng(t, 3)
	p1, p2 := b.vao("001", "m1"), b.vao("002", "m2")
	b.moRieng(0)
	mo := b.gio
	b.lam(p1)
	b.gui(p1, TraLoiGui{1, 1, "A"})
	b.gio += 30 * motPhut
	b.lam(p2)
	if l := b.ca.TuKetLuc(); l != mo+90*motPhut+anHan {
		t.Fatal("kỳ thi tự kết thúc khi em cuối cùng hết giờ:", (l-mo)/motPhut)
	}
	b.gio = mo + motGio + anHan + 1
	if b.hetGio(true) {
		t.Fatal("em 2 còn 30 phút mà kỳ thi đã kết thúc")
	}
	if b.dong1("001").NopKieu != "het_gio" || b.dong1("002").NopLuc != 0 {
		t.Fatal("chỉ được thu bài em đã hết giờ")
	}
	if r := b.gui(p2, TraLoiGui{1, 1, "A"}); r.Muon || r.NopLuc != 0 {
		t.Fatalf("em 2 vẫn đang làm: %+v", r)
	}
	b.gio = mo + 90*motPhut + anHan + 1
	if !b.hetGio(true) {
		t.Fatal("mọi em đã hết giờ và đã quá giờ nhận vào thì kỳ thi phải tự kết thúc")
	}
	if err := b.ca.MoDapAn(b.ma.DapAn, "Máy chủ"); err != nil {
		t.Fatal(err)
	}
	kq := b.ca.KetQua().Bai
	if kq[0].Diem != 2.5 || kq[1].Diem != 2.5 || !kq[2].Vang || kq[0].LamLuc != mo || kq[1].LamLuc != mo+30*motPhut {
		t.Fatalf("%+v", kq)
	}
}

func TestQuaGioNhanVaoThiKhongBatDauDuoc(t *testing.T) {
	b := dungCaRieng(t, 3)
	p1, p2 := b.vao("001", "m1"), b.vao("002", "m2")
	mo := b.gio
	if b.ca.MoDeDen(b.ma.MoDe, "gv", b.gio-1) == nil {
		t.Fatal("giờ ngừng nhận đã qua mà vẫn mở được đề")
	}
	b.moRieng(mo + 20*motPhut)
	b.gio = mo + 20*motPhut
	if r := b.lam(p1); r.LamLuc != b.gio || r.HanNop != b.gio+motGio {
		t.Fatalf("vào đúng phút cuối vẫn đủ giờ làm bài: %+v", r)
	}
	b.gio++
	if r := b.lam(p2); r.LamLuc != 0 || len(r.Khoa) > 0 || r.HanVao != mo+20*motPhut {
		t.Fatalf("quá giờ nhận mà vẫn vào làm được: %+v", r)
	}
	v := VaoThi{SBD: "003", VaoBangSBD: true}
	if _, _, err := b.ca.TenTruocKhiVao(v); !errors.Is(err, ErrHetHanVao) {
		t.Fatal(err)
	}
	v.SBD = "001"
	if ten, _, err := b.ca.TenTruocKhiVao(v); err != nil || ten == "" {
		t.Fatal("em đang làm dở mà rớt mạng vẫn phải vào lại được:", err)
	}
	if err := b.ca.DatHanVao(b.gio+10*motPhut, "gv"); err != nil {
		t.Fatal(err)
	}
	b.gio += 5 * motPhut
	if r := b.lam(p2); r.LamLuc != b.gio {
		t.Fatalf("đã gia hạn mà chưa vào làm được: %+v", r)
	}
	b.ca.Dong()
	b.mo()
	if b.ca.HanVao() != mo+30*motPhut+1 {
		t.Fatal("mở lại thì mất giờ ngừng nhận")
	}
}

func TestVaoPhongMaKhongLamThiTinhVang(t *testing.T) {
	b := dungCaRieng(t, 2)
	p1 := b.vao("001", "m1")
	b.vao("002", "m2")
	b.moRieng(0)
	b.lam(p1)
	if d := b.dong1("002"); d.TrangThai != "san_sang" {
		t.Fatal(d.TrangThai)
	}
	if n := b.ca.ConDangLam(); n != 1 {
		t.Fatal("đang làm:", n)
	}
	if err := b.ca.KetThuc(true, "gv"); err != nil {
		t.Fatal(err)
	}
	if d := b.dong1("002"); d.TrangThai != "vang" || d.NopLuc != 0 {
		t.Fatalf("em không bấm làm bài: %+v", d)
	}
	if h := b.ca.TongHop(); h.DaVao != 1 {
		t.Fatal("số em dự thi:", h.DaVao)
	}
	if err := b.ca.MoDapAn(b.ma.DapAn, "gv"); err != nil {
		t.Fatal(err)
	}
	if kq := b.ca.KetQua().Bai; kq[0].Vang || !kq[1].Vang {
		t.Fatalf("%+v", kq)
	}
}

func TestDuPhongGiuGioRieng(t *testing.T) {
	b := dungCaRieng(t, 1)
	p := b.vao("001", "m1")
	f := t.TempDir() + "/sao.db"
	if err := SaoFileCa(b.ca, f); err != nil {
		t.Fatal(err)
	}
	s, err := MoBanSao(f)
	if err != nil {
		t.Fatal(err)
	}
	b.moRieng(0)
	b.gio += 2 * motPhut
	r := b.lam(p)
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
	k, err := c.Nhip(p, YeuCauNhip{CanKhoa: true})
	if err != nil || k.LamLuc != r.LamLuc || k.HanNop != r.HanNop || len(k.Khoa) == 0 || c.HanVao() != b.ca.HanVao() {
		t.Fatalf("máy dự phòng: %+v %v", k, err)
	}
}
