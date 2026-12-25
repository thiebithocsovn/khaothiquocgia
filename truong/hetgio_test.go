package truong

import (
	"errors"
	"testing"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

const motGio = 3600_000

func (b *bo) hetGio(ket bool) bool {
	b.t.Helper()
	xong, err := b.ca.HetGio(ket, "Máy chủ")
	if err != nil {
		b.t.Fatal(err)
	}
	return xong
}

func (b *bo) dong1(sbd string) DongGiamThi {
	b.t.Helper()
	for _, d := range b.ca.DanhSach("") {
		if d.SBD == sbd {
			return d
		}
	}
	b.t.Fatal("không có", sbd)
	return DongGiamThi{}
}

func (b *bo) soNhatKy(sbd, loai string) (n int, ct string) {
	for _, d := range b.ca.NhatKy(0) {
		if d.Loai == loai && (sbd == "" || d.SBD == sbd) {
			n++
			ct = d.ChiTiet
		}
	}
	return
}

func TestHetGioTuThuBaiVaKetThuc(t *testing.T) {
	b := dungCa(t, 4)
	p1, p2 := b.vao("001", "m1"), b.vao("002", "m2")
	b.vao("003", "m3")
	b.moDe()
	b.gui(p1, TraLoiGui{1, 1, "A"}, TraLoiGui{2, 2, "A"}) // rồi mất mạng tới hết giờ
	b.ca.Nhip(p2, YeuCauNhip{TraLoi: []TraLoiGui{{1, 1, "A"}}, Nop: "tu_nop"})
	if err := b.ca.CongGio([]string{"003"}, 10, "gt", "máy treo"); err != nil {
		t.Fatal(err)
	}
	if l := b.ca.TuKetLuc(); l != b.gio+motGio+600_000+anHan {
		t.Fatal("báo sai giờ tự kết thúc", l-b.gio)
	}
	b.gio += motGio + anHan
	if b.hetGio(true) || b.dong1("001").NopLuc != 0 {
		t.Fatal("còn trong 60 giây gửi nốt mà đã thu bài")
	}
	b.gio++
	if b.hetGio(true) {
		t.Fatal("còn em được cộng giờ mà đã kết thúc kỳ thi")
	}
	if d := b.dong1("001"); d.NopKieu != "het_gio" || d.NopLuc != b.gio {
		t.Fatalf("em mất mạng chưa được thu bài: %+v", d)
	}
	if d := b.dong1("002"); d.NopKieu != "tu_nop" {
		t.Fatalf("em tự nộp bị ghi đè: %+v", d)
	}
	if b.dong1("003").NopLuc != 0 {
		t.Fatal("em còn giờ mà bị thu bài")
	}
	b.hetGio(true)
	if n, ct := b.soNhatKy("001", "nop_bai"); n != 1 || ct != "tu_thu" {
		t.Fatal("nhật ký thu bài:", n, ct)
	}
	b.gio += 600_000
	if b.hetGio(false) {
		t.Fatal("giáo viên chọn tự kết thúc mà máy chủ vẫn kết thúc")
	}
	if tt, _ := b.ca.TrangThai(); tt != DangThi || b.dong1("003").NopLuc == 0 {
		t.Fatal("bài hết giờ vẫn phải được thu, kỳ thi vẫn mở:", tt)
	}
	if !b.hetGio(true) || b.hetGio(true) {
		t.Fatal("mọi em hết giờ thì kết thúc đúng một lần")
	}
	if err := b.ca.MoDapAn(b.ma.DapAn, "Máy chủ"); err != nil {
		t.Fatal(err)
	}
	b.ca.Dong()
	b.mo()
	kq := b.ca.KetQua().Bai
	if kq[0].Diem != 5 || kq[1].Diem != 2.5 || kq[2].Diem != 0 || kq[2].Vang || !kq[3].Vang {
		t.Fatalf("sai điểm: %+v", kq)
	}
	// Bài làm lúc mất mạng gửi lên sau đó không được mất, và không tự tính vào điểm.
	if r := b.gui(p1, TraLoiGui{3, 3, "A"}); !r.Muon || r.NopLuc == 0 {
		t.Fatalf("%+v", r)
	}
	if err := b.ca.XuLyMuon("001", true, "gt"); err != nil {
		t.Fatal(err)
	}
	if d := b.ca.KetQua().Bai[0].Diem; d != 7.5 {
		t.Fatal("nhận bài muộn mà điểm không đổi", d)
	}
}

func TestCongGioSauKhiMayChuThuBai(t *testing.T) {
	b := dungCa(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	b.gio += motGio + anHan + 1
	b.hetGio(false)
	if err := b.ca.CongGio([]string{"001"}, 15, "gt", "mất điện"); err != nil {
		t.Fatal(err)
	}
	if b.hetGio(true) {
		t.Fatal("vừa cộng giờ mà kỳ thi bị kết thúc")
	}
	if r := b.gui(p, TraLoiGui{1, 1, "A"}); r.NopLuc != 0 || r.Muon || b.cau("001")[1] != "A" {
		t.Fatalf("cộng giờ phải mở lại bài: %+v", r)
	}
}

func TestHetGioChoTepDangGui(t *testing.T) {
	da := DapAnDe{MaDe: "101", Cau: []DapAnCau{{So: 1, Loai: ThucHanh, Diem: 10}}}
	b := dungCaVoi(t, 1, []CauThi{{So: 1, Loai: ThucHanh, NoiDung: "?"}}, da, CaiDat{})
	p := b.vao("001", "m1")
	b.moDe()
	b.gio += motGio - 1000
	if _, _, err := b.ca.MoTep(p, 1, "bai.docx", 100, "x"); err != nil {
		t.Fatal(err)
	}
	b.gio += anHan + 5000
	b.gui(p)
	if b.hetGio(true) || b.dong1("001").NopLuc != 0 {
		t.Fatal("em đang gửi nốt tệp mà bị thu bài")
	}
	b.gio += conGui + 1 // máy em mất hẳn kết nối
	if !b.hetGio(true) {
		t.Fatal("tệp gửi dở của em đã mất mạng không được giữ kỳ thi mãi")
	}
}

func TestDangNhapLaiKhiMatMang(t *testing.T) {
	b := dungCa(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	b.gui(p, TraLoiGui{1, 1, "A"})
	if _, err := b.ca.DangNhap("001", "123456", "m2", "x"); !errors.Is(err, ErrChoDoiMay) {
		t.Fatal("máy cũ còn kết nối thì phải chờ giám thị:", err)
	}
	b.gio += matKetNoi + 1
	k, err := b.ca.DangNhap("001", "123456", "m2", "10.0.0.9")
	if err != nil {
		t.Fatal("máy cũ đã mất kết nối mà không đăng nhập lại được:", err)
	}
	if len(k.TraLoi) != 1 || k.TraLoi[0].G != "A" || k.TraNhip.HanNop != 1_800_000_000_000+choBatDau+motGio {
		t.Fatalf("phải nhận lại bài và giữ nguyên hạn nộp: %+v", k)
	}
	if _, ct := b.soNhatKy("001", "doi_may"); ct != "10.0.0.9, máy cũ đã mất kết nối" {
		t.Fatal("nhật ký:", ct)
	}
	if _, err := b.ca.Nhip(p, YeuCauNhip{}); !errors.Is(err, ErrPhienCu) {
		t.Fatal("máy cũ vẫn gửi bài được")
	}
	// Máy chủ vừa bật lại: chưa máy nào kịp báo có mặt, không được coi là mất kết nối ngay.
	b.ca.Dong()
	b.mo()
	if _, err := b.ca.DangNhap("001", "123456", "m3", "x"); !errors.Is(err, ErrChoDoiMay) {
		t.Fatal("chiếm được chỗ ngay khi máy chủ bật lại:", err)
	}
	if b.vao("001", "m2") == "" {
		t.Fatal("đúng máy đó phải vào lại được ngay")
	}
	if n, _ := b.soNhatKy("001", "dang_nhap_lai"); n != 1 {
		t.Fatal("chưa ghi lần đăng nhập lại", n)
	}
}

func TestDemCanhBaoGianLan(t *testing.T) {
	b := dungCa(t, 2)
	p := b.vao("001", "m1")
	b.moDe()
	dau := b.gio
	b.gio += 60_000 // mất mạng một phút, trong lúc đó em rời màn hình
	r, err := b.ca.Nhip(p, YeuCauNhip{SuKien: []SuKien{{Loai: "roi_man_hinh", Luc: dau + 20_000}, {Loai: "quay_lai"}, {Loai: "chuot_phai", Luc: b.gio + 9e6}, {Loai: "thoat_toan_man_hinh", Luc: 5}, {Loai: "bay_ba"}}})
	if err != nil || r.ViPham != 3 {
		t.Fatalf("%+v %v", r, err)
	}
	// Câu trả lời của máy chủ rớt giữa đường, máy em gửi lại: không đếm hai lần. Lần vi phạm mới thì vẫn đếm.
	lai := []SuKien{{Loai: "roi_man_hinh", Luc: dau + 20_000}, {Loai: "chuot_phai", Luc: b.gio + 9e6}}
	if r, _ := b.ca.Nhip(p, YeuCauNhip{SuKien: lai}); r.ViPham != 3 {
		t.Fatal("gửi lại bị đếm hai lần:", r.ViPham)
	}
	for _, d := range b.ca.NhatKy(0) {
		if d.Loai == "roi_man_hinh" && d.Luc != dau+20_000 || d.Loai == "chuot_phai" && d.Luc != b.gio || d.Loai == "thoat_toan_man_hinh" && d.Luc != b.gio {
			t.Fatalf("sai giờ: %+v", d)
		}
	}
	if n, ct := b.soNhatKy("001", "noi_lai"); n != 1 || ct != "mất kết nối 70 giây" {
		t.Fatal("chưa ghi lần mất kết nối", n, ct)
	}
	b.ca.Dong()
	b.mo()
	d := b.dong1("001")
	if d.RoiManHinh != 1 || d.ThoatMan != 1 || d.ChuotPhai != 1 || d.ViPham != 3 {
		t.Fatalf("mở lại thì mất số đếm: %+v", d)
	}
	x := b.ca.TrangGiamThi("", "", "vi_pham", 1)
	if x.Khop != 1 || x.Dem["vi_pham"] != 1 || x.Em[0].SBD != "001" || b.ca.TongHop().ViPham != 1 {
		t.Fatalf("lọc em có cảnh báo: %+v", x)
	}
	if k := b.ca.KetQua().Bai; k[0].ViPham != 3 || k[1].ViPham != 0 {
		t.Fatalf("%+v", k)
	}
}
