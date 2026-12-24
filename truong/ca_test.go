package truong

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

type bo struct {
	t   *testing.T
	ca  *Ca
	ma  goi.Ma
	gio int64
	f   string
}

// DangNhap vào thi ở ca có đòi mã riêng.
func (c *Ca) DangNhap(sbd, maRieng, may, ip string) (*KetQuaDangNhap, error) {
	return c.Vao(VaoThi{SBD: sbd, MaRieng: maRieng, May: may, IP: ip, CanMaRieng: true})
}

func (b *bo) dongHo() int64 { return b.gio }

func dungCa(t *testing.T, soEm int) *bo {
	t.Helper()
	var cau []CauThi
	da := DapAnDe{MaDe: "101"}
	for i := 1; i <= 4; i++ {
		cau = append(cau, CauThi{So: i, Loai: TracNghiem, NoiDung: "?"})
		da.Cau = append(da.Cau, DapAnCau{So: i, Loai: TracNghiem, Dung: "A", Diem: 2.5})
	}
	return dungCaVoi(t, soEm, cau, da, CaiDat{})
}

func dungCaVoi(t *testing.T, soEm int, cau []CauThi, da DapAnDe, cd CaiDat, them ...func(*goi.ThongTin)) *bo {
	t.Helper()
	b := &bo{t: t, gio: 1_800_000_000_000, f: filepath.Join(t.TempDir(), "Ca thi số 1.db")}
	b.ma = goi.Ma{Nap: matma.TaoMa(), MoDe: matma.TaoMa(), DapAn: matma.TaoMa()}
	var ts []ThiSinh
	for i := 1; i <= soEm; i++ {
		ts = append(ts, ThiSinh{SBD: fmt.Sprintf("%03d", i), HoTen: fmt.Sprintf("Em %d", i), Phong: fmt.Sprintf("P%d", (i-1)/20+1), MaDe: "101", MaRieng: "123456", Lop: fmt.Sprintf("9 a%d", (i-1)/20+1), Anh: []byte{1}})
	}
	dk, _ := goi.KhoaDe([]DeThi{{MaDe: "101", Cau: cau}})
	cong, _ := goi.TaoKhoaTrungTam()
	tt := goi.ThongTin{KyThi: "k1", Ten: "Thi", MaTruong: "T1", ThoiLuong: 3600, CaiDat: cd}
	for _, f := range them {
		f(&tt)
	}
	raw, err := goi.Dong(tt, dk, []DapAnDe{da}, ts, b.ma, goi.TaoKhoaTruong().Rieng, cong)
	if err != nil {
		t.Fatal(err)
	}
	g, err := goi.Mo(raw, b.ma.Nap)
	if err != nil {
		t.Fatal(err)
	}
	if err := TaoCa(b.f, g); err != nil {
		t.Fatal(err)
	}
	b.mo()
	t.Cleanup(func() { b.ca.Dong() })
	return b
}

func (b *bo) mo() {
	b.t.Helper()
	ca, err := MoCa(b.f, b.dongHo)
	if err != nil {
		b.t.Fatal(err)
	}
	b.ca = ca
}

func (b *bo) vao(sbd, may string) string {
	b.t.Helper()
	k, err := b.ca.DangNhap(sbd, "123456", may, "10.0.0.1")
	if err != nil {
		b.t.Fatalf("đăng nhập %s: %v", sbd, err)
	}
	return k.Phien
}

func (b *bo) vaoNhanh(sbd string) string {
	k, err := b.ca.DangNhap(sbd, "123456", "m", "ip")
	if err != nil {
		b.t.Fatal(err)
	}
	return k.Phien
}

func (b *bo) moDe() {
	b.t.Helper()
	if err := b.ca.MoDe(b.ma.MoDe, "tr"); err != nil {
		b.t.Fatal(err)
	}
	b.gio += choBatDau
}

func (b *bo) gui(phien string, tl ...TraLoiGui) TraNhip {
	b.t.Helper()
	r, err := b.ca.Nhip(phien, YeuCauNhip{TraLoi: tl})
	if err != nil {
		b.t.Fatal(err)
	}
	return r
}

func (b *bo) cau(sbd string) map[int]string {
	r := map[int]string{}
	for c, t := range b.ca.bai[sbd].traLoi {
		r[c] = t.GiaTri
	}
	return r
}

func TestDaBaoLuuThiNamTrenDia(t *testing.T) {
	b := dungCa(t, 2)
	p := b.vao("001", "m1")
	b.moDe()
	b.gui(p, TraLoiGui{1, 1, "A"}, TraLoiGui{2, 2, "C"})
	// Mở thẳng file bằng một kết nối khác, không đóng ca: mô phỏng chương trình chết ngang.
	k, err := moKho(b.f)
	if err != nil {
		t.Fatal(err)
	}
	defer k.dong()
	var n int
	k.doc.QueryRow("SELECT count(*) FROM cau_tra_loi WHERE sbd='001'").Scan(&n)
	if n != 2 {
		t.Fatalf("trên đĩa có %d câu, đã báo lưu 2", n)
	}
}

func TestKhoiDongLaiGiuPhienVaBai(t *testing.T) {
	b := dungCa(t, 2)
	p := b.vao("001", "m1")
	b.moDe()
	b.gui(p, TraLoiGui{1, 1, "A"})
	b.ca.Dong()
	b.mo()
	r, err := b.ca.Nhip(p, YeuCauNhip{CanKhoa: true})
	if err != nil || len(r.Khoa) != 32 || r.HanNop == 0 || r.TrangThai != DangThi {
		t.Fatalf("sau khởi động lại em phải làm tiếp được: %+v %v", r, err)
	}
	if b.cau("001")[1] != "A" {
		t.Fatal("mất câu 1")
	}
}

func TestGoiTinDenTreKhongDe(t *testing.T) {
	b := dungCa(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	b.gui(p, TraLoiGui{1, 5, "B"})
	b.gui(p, TraLoiGui{1, 3, "A"})
	b.gui(p, TraLoiGui{1, 5, "C"})
	if g := b.cau("001")[1]; g != "B" {
		t.Fatalf("đáp án mới bị đè, còn %q", g)
	}
	b.ca.Dong()
	b.mo()
	if g := b.cau("001")[1]; g != "B" {
		t.Fatalf("trên đĩa bị đè, còn %q", g)
	}
}

func TestChiPhienMoiNhatDuocGhi(t *testing.T) {
	b := dungCa(t, 1)
	cu := b.vao("001", "m1")
	moi := b.vao("001", "m2") // chưa bắt đầu nên đổi máy tự do
	b.moDe()
	if _, err := b.ca.Nhip(cu, YeuCauNhip{TraLoi: []TraLoiGui{{1, 1, "A"}}}); !errors.Is(err, ErrPhienCu) {
		t.Fatalf("phiên cũ phải bị từ chối, được %v", err)
	}
	b.gui(moi, TraLoiGui{1, 1, "D"})
}

func TestDoiMayTrongGioCanGiamThi(t *testing.T) {
	b := dungCa(t, 25)
	p := b.vao("001", "m1")
	b.moDe()
	b.gui(p, TraLoiGui{1, 1, "A"})
	b.vao("001", "m1") // cùng máy, tải lại trang: không cần xin
	if _, err := b.ca.DangNhap("001", "123456", "m2", "x"); !errors.Is(err, ErrChoDoiMay) {
		t.Fatalf("cần chờ giám thị, được %v", err)
	}
	if ds := b.ca.DanhSach("P1"); ds[0].XinDoiMay == "" {
		t.Fatal("giám thị chưa thấy yêu cầu đổi máy")
	}
	if err := b.ca.ChoDoiMay([]string{"001"}, "gt"); err != nil {
		t.Fatal(err)
	}
	k, err := b.ca.DangNhap("001", "123456", "m2", "x")
	if err != nil {
		t.Fatal(err)
	}
	if len(k.TraLoi) != 1 || k.TraLoi[0].G != "A" {
		t.Fatalf("máy mới phải nhận lại bài đã làm: %+v", k.TraLoi)
	}
	// Em vào muộn, chưa từng đăng nhập: không cần xin.
	b.vao("025", "m9")
}

func TestKhongPhatKhoaTruocGio(t *testing.T) {
	b := dungCa(t, 1)
	p := b.vao("001", "m1")
	hoi := func() TraNhip {
		r, err := b.ca.Nhip(p, YeuCauNhip{CanKhoa: true})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if hoi().Khoa != nil {
		t.Fatal("phát khóa khi chưa nhập mã")
	}
	if err := b.ca.MoDe(b.ma.DapAn, "tr"); err == nil {
		t.Fatal("mã đáp án không được mở đề")
	}
	if err := b.ca.MoDe(b.ma.MoDe, "tr"); err != nil {
		t.Fatal(err)
	}
	if r := hoi(); r.Khoa != nil || r.BatDau <= r.Gio {
		t.Fatal("còn đang đếm ngược mà đã phát khóa")
	}
	b.gio += choBatDau
	if hoi().Khoa == nil {
		t.Fatal("đến giờ mà không có khóa")
	}
	if err := b.ca.MoDe(b.ma.MoDe, "tr"); err == nil {
		t.Fatal("không được bắt đầu hai lần")
	}
}

func TestBaiMuonDuocGiuRiengChoGiamThi(t *testing.T) {
	b := dungCa(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	b.gui(p, TraLoiGui{1, 1, "A"})
	b.gio += 3600_000 + 59_000
	if r := b.gui(p, TraLoiGui{2, 2, "A"}); r.Muon {
		t.Fatal("trong 60 giây cuối vẫn là đúng hạn")
	}
	b.gio += 2_000
	if r := b.gui(p, TraLoiGui{3, 3, "A"}); !r.Muon {
		t.Fatal("quá 60 giây phải báo muộn")
	}
	if len(b.cau("001")) != 2 || b.ca.DanhSach("")[0].CauMuon != 1 {
		t.Fatal("bài muộn phải nằm riêng và hiện cho giám thị")
	}
	if err := b.ca.XuLyMuon("001", true, "gt"); err != nil {
		t.Fatal(err)
	}
	if b.cau("001")[3] != "A" || b.ca.DanhSach("")[0].CauMuon != 0 {
		t.Fatal("nhận bài muộn mà câu không vào bài")
	}
	b.ca.Dong()
	b.mo()
	if b.cau("001")[3] != "A" || b.ca.DanhSach("")[0].CauMuon != 0 {
		t.Fatal("khởi động lại thì mất quyết định của giám thị")
	}
}

func TestCongGioMoLaiBaiBiKhoaViHetGio(t *testing.T) {
	b := dungCa(t, 2)
	p := b.vao("001", "m1")
	p2 := b.vao("002", "m2")
	b.moDe()
	b.ca.Nhip(p2, YeuCauNhip{Nop: "tu_nop"})
	b.gio += 3600_000
	r, _ := b.ca.Nhip(p, YeuCauNhip{Nop: "het_gio"})
	if r.NopLuc == 0 {
		t.Fatal("chưa nộp")
	}
	if err := b.ca.CongGio([]string{"001", "002"}, 5, "gt", "mất điện"); err != nil {
		t.Fatal(err)
	}
	r = b.gui(p, TraLoiGui{1, 1, "A"})
	if r.NopLuc != 0 || r.HanNop != b.gio+5*60_000 {
		t.Fatalf("cộng 5 phút phải mở lại bài: %+v", r)
	}
	if r, _ = b.ca.Nhip(p2, YeuCauNhip{}); r.NopLuc == 0 {
		t.Fatal("em tự nộp thì cộng giờ không được mở lại bài")
	}
	if err := b.ca.MoLaiBai("002", "gt"); err != nil {
		t.Fatal(err)
	}
	if r, _ = b.ca.Nhip(p2, YeuCauNhip{}); r.NopLuc != 0 {
		t.Fatal("giám thị mở lại bài không có tác dụng")
	}
}

func TestCauGuiSauKhiNopKhongMat(t *testing.T) {
	b := dungCa(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	b.ca.Nhip(p, YeuCauNhip{TraLoi: []TraLoiGui{{1, 1, "A"}}, Nop: "tu_nop"})
	b.gui(p, TraLoiGui{1, 1, "A"}) // gửi lại vì không nhận được báo: vô hại
	if b.ca.DanhSach("")[0].CauMuon != 0 {
		t.Fatal("gửi lại y nguyên không phải bài muộn")
	}
	b.gui(p, TraLoiGui{1, 2, "B"})
	if b.cau("001")[1] != "A" || b.ca.DanhSach("")[0].CauMuon != 1 {
		t.Fatal("sửa sau khi nộp phải để riêng")
	}
}

func TestChamSauKhiKetThuc(t *testing.T) {
	b := dungCa(t, 3)
	p := b.vao("001", "m1")
	b.vao("002", "m2")
	b.moDe()
	b.gui(p, TraLoiGui{1, 1, "A"}, TraLoiGui{2, 2, "A"}, TraLoiGui{3, 3, "B"})
	if err := b.ca.MoDapAn(b.ma.DapAn, "tr"); err == nil {
		t.Fatal("đang thi mà mở được đáp án")
	}
	if err := b.ca.KetThuc(false, "tr"); err == nil {
		t.Fatal("còn em đang làm, phải hỏi lại trước khi kết thúc")
	}
	if err := b.ca.KetThuc(true, "tr"); err != nil {
		t.Fatal(err)
	}
	if err := b.ca.MoDapAn(b.ma.MoDe, "tr"); err == nil {
		t.Fatal("mã đề không được mở đáp án")
	}
	if err := b.ca.MoDapAn(b.ma.DapAn, "tr"); err != nil {
		t.Fatal(err)
	}
	kq := b.ca.KetQua()
	if kq.Bai[0].Diem != 5 || kq.Bai[1].Diem != 0 || kq.Bai[1].Vang || !kq.Bai[2].Vang {
		t.Fatalf("sai kết quả: %+v", kq.Bai)
	}
	// Bài muộn được nhận sau khi chấm thì điểm phải tính lại.
	b.gui(p, TraLoiGui{4, 9, "A"})
	b.ca.XuLyMuon("001", true, "tr")
	if d := b.ca.KetQua().Bai[0]; d.Diem != 7.5 || !d.BaiMuon {
		t.Fatalf("điểm sau khi nhận bài muộn: %+v", d)
	}
	b.ca.Dong()
	b.mo()
	if b.ca.KetQua().Bai[0].Diem != 7.5 {
		t.Fatal("khởi động lại mất điểm")
	}
}

func TestMayDuPhongTiepQuan(t *testing.T) {
	b := dungCa(t, 2)
	p := b.vao("001", "m1")
	f2 := filepath.Join(t.TempDir(), "dp.db")
	if err := SaoFileCa(b.ca, f2); err != nil {
		t.Fatal(err)
	}
	dp, err := moKho(f2)
	if err != nil {
		t.Fatal(err)
	}
	dongBo := func() {
		td, err := b.ca.ThayDoi(dp.revHienTai())
		if err != nil {
			t.Fatal(err)
		}
		if err := dp.apDung(td); err != nil {
			t.Fatal(err)
		}
	}
	b.moDe()
	b.gui(p, TraLoiGui{1, 1, "A"})
	dongBo()
	b.gui(p, TraLoiGui{1, 2, "B"}, TraLoiGui{2, 3, "C"})
	b.ca.CongGio([]string{"001"}, 10, "gt", "")
	dongBo()
	dongBo()                       // gửi lại không hỏng gì
	b.gui(p, TraLoiGui{3, 4, "D"}) // máy chính chết trước khi kịp chép câu này
	nk := len(b.ca.NhatKy(0))
	dp.dong()
	b.ca.Dong()

	b.f = f2
	b.mo()
	r, err := b.ca.Nhip(p, YeuCauNhip{CanKhoa: true, TraLoi: []TraLoiGui{{1, 2, "B"}, {2, 3, "C"}, {3, 4, "D"}}})
	if err != nil || r.Khoa == nil || r.CongGio != 600_000 {
		t.Fatalf("máy học sinh phải làm tiếp với phiên cũ: %+v %v", r, err)
	}
	if c := b.cau("001"); c[1] != "B" || c[2] != "C" || c[3] != "D" {
		t.Fatalf("sau tiếp quản còn thiếu: %v", c)
	}
	if n := len(b.ca.NhatKy(0)); n != nk {
		t.Fatalf("nhật ký chép %d/%d dòng", n, nk)
	}
}

func TestNhatKyChiThemKhongSua(t *testing.T) {
	b := dungCa(t, 1)
	b.vao("001", "m1")
	for _, q := range []string{"UPDATE nhat_ky SET loai='x'", "DELETE FROM nhat_ky"} {
		if _, err := b.ca.kho.ghi.Exec(q); err == nil {
			t.Fatalf("%s: phải bị chặn", q)
		}
	}
}

func TestSaiMaRiengBiTamKhoa(t *testing.T) {
	b := dungCa(t, 1)
	for i := 0; i < 5; i++ {
		if _, err := b.ca.DangNhap("001", "000000", "m1", "ip1"); !errors.Is(err, ErrSaiMa) {
			t.Fatal(err)
		}
	}
	if _, err := b.ca.DangNhap("001", "123456", "m1", "ip1"); !errors.Is(err, ErrThuNhieu) {
		t.Fatalf("sai 5 lần phải chờ, được %v", err)
	}
	if _, err := b.ca.DangNhap("001", "123456", "m2", "ip2"); err != nil {
		t.Fatal("máy khác không bị khóa lây:", err)
	}
	b.gio += 31_000
	b.vao("001", "m1")
}

func TestNhieuEmCungLuc(t *testing.T) {
	const n = 300
	b := dungCa(t, n)
	ph := make([]string, n)
	var w sync.WaitGroup
	for i := range ph {
		w.Add(1)
		go func() {
			defer w.Done()
			k, err := b.ca.DangNhap(fmt.Sprintf("%03d", i+1), "123456", "m", fmt.Sprint(i))
			if err != nil {
				t.Error(err)
				return
			}
			ph[i] = k.Phien
		}()
	}
	w.Wait()
	b.moDe()
	dau := time.Now()
	for i := range ph {
		w.Add(1)
		go func() {
			defer w.Done()
			for c := 1; c <= 4; c++ {
				if _, err := b.ca.Nhip(ph[i], YeuCauNhip{TraLoi: []TraLoiGui{{c, int64(c), "A"}}}); err != nil {
					t.Error(err)
				}
				b.ca.DanhSach("")
			}
		}()
	}
	w.Wait()
	t.Logf("%d lượt lưu trong %v", n*4, time.Since(dau))
	b.ca.Dong()
	b.mo()
	for i := 1; i <= n; i++ {
		if len(b.cau(fmt.Sprintf("%03d", i))) != 4 {
			t.Fatalf("em %d thiếu câu", i)
		}
	}
}

func TestVaoBangSoBaoDanhVaLop(t *testing.T) {
	b := dungCa(t, 25)
	vao := func(sbd, lop, may string) error {
		_, err := b.ca.Vao(VaoThi{SBD: sbd, Lop: lop, May: may, IP: may})
		return err
	}
	for _, x := range []struct{ sbd, lop string }{{"001", "9A1"}, {"2", "9a1"}, {" 021 ", "9 A2"}} {
		if err := vao(x.sbd, x.lop, "m"+x.sbd); err != nil {
			t.Errorf("%q lớp %q phải vào được: %v", x.sbd, x.lop, err)
		}
	}
	for _, x := range []struct{ sbd, lop string }{{"003", "9A2"}, {"003", ""}, {"999", "9A1"}, {"", "9A1"}, {"0", "9A1"}} {
		if err := vao(x.sbd, x.lop, "m9"); !errors.Is(err, ErrSaiLop) {
			t.Errorf("%q lớp %q phải bị từ chối: %v", x.sbd, x.lop, err)
		}
	}
}

func TestBanCungLopKhongChiemDuocChoDangNgoi(t *testing.T) {
	b := dungCa(t, 2)
	vao := func(may string) error {
		_, err := b.ca.Vao(VaoThi{SBD: "001", Lop: "9A1", May: may, IP: may})
		return err
	}
	if err := vao("m1"); err != nil {
		t.Fatal(err)
	}
	if err := vao("m2"); !errors.Is(err, ErrChoDoiMay) {
		t.Fatalf("máy khác chiếm được chỗ em đang ngồi: %v", err)
	}
	if err := vao("m1"); err != nil {
		t.Fatalf("chính máy đó phải vào lại được: %v", err)
	}
	b.gio += matKetNoi + 1 // máy cũ đã tắt
	if err := vao("m2"); err != nil {
		t.Fatalf("máy cũ mất kết nối thì đổi máy trước giờ thi không cần xin: %v", err)
	}
}

func TestTongHopTheoPhong(t *testing.T) {
	b := dungCa(t, 25)
	p := b.vao("001", "m1")
	b.vao("021", "m2")
	b.moDe()
	b.gui(p)
	if _, err := b.ca.Nhip(p, YeuCauNhip{Nop: "tu_nop"}); err != nil {
		t.Fatal(err)
	}
	h := b.ca.TongHop()
	if h.SoEm != 25 || h.DaVao != 2 || h.DaNop != 1 || len(h.Phong) != 2 || h.Phong[0].SoEm != 20 || h.Phong[0].Dem["da_nop"] != 1 || h.Phong[0].Dem["chua_vao"] != 19 {
		t.Fatalf("%+v %+v", h, h.Phong[0])
	}
}

func TestNhipGianRaThiHanMatKetNoiCungGian(t *testing.T) {
	b := dungCa(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	b.gui(p)
	b.ca.DatNhip(15000)
	if r := b.gui(p); r.NhipMs != 15000 {
		t.Fatal("máy học sinh không nhận được nhịp mới", r.NhipMs)
	}
	b.gio += 30_000
	if x := b.ca.DanhSach("")[0].TrangThai; x != "dang_lam" {
		t.Fatal("nhịp 15 giây mà 30 giây đã báo mất kết nối:", x)
	}
}
