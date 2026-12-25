package truong

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// luongGia sinh ra dữ liệu theo vị trí, để thử tệp lớn mà không cần bộ nhớ.
type luongGia struct{ tu, den int64 }

func (l *luongGia) Read(b []byte) (int, error) {
	n := min(int64(len(b)), l.den-l.tu)
	if n == 0 {
		return 0, io.EOF
	}
	for i := range b[:n] {
		x := l.tu + int64(i)
		b[i] = byte(x ^ x>>9 ^ x>>17)
	}
	l.tu += n
	return int(n), nil
}

// dutGiua trả lỗi sau khi đã đưa hết phần đầu, như lúc rớt mạng.
type dutGiua struct{ io.Reader }

func (d dutGiua) Read(b []byte) (int, error) {
	n, err := d.Reader.Read(b)
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

func (b *bo) soTepDia() int {
	ds, _ := os.ReadDir(b.f + ".tep")
	return len(ds)
}

func TestGuiTepTungPhan(t *testing.T) {
	b := caDuLoai(t, 2)
	p, p2 := b.vao("001", "m1"), b.vao("002", "m2")
	b.moDe()
	const co = 20<<20 + 123
	if _, _, err := b.ca.MoTep(p, 4, "phim.mp4", TepLonNhat+1, "d"); err == nil || !strings.Contains(err.Error(), "1 GB") {
		t.Error("nhận tệp quá 1 GB:", err)
	}
	if _, _, err := b.ca.MoTep(p, 4, "phim.mp4", TepLonNhat, "d1gb"); err != nil {
		t.Error("từ chối tệp đúng 1 GB:", err)
	}
	ma, da, err := b.ca.MoTep(p, 4, "phim.mp4", co, "d1")
	if err != nil || da != 0 || ma == "" {
		t.Fatal(ma, da, err)
	}
	// Em khác không chen được vào tệp của em này.
	if _, _, err := b.ca.GhiPhan(p2, ma, 0, &luongGia{0, 10}); !errors.Is(err, ErrGuiLai) {
		t.Error(err)
	}
	da, _, err = b.ca.GhiPhan(p, ma, 0, &luongGia{0, co}) // gửi dư một phần thì chỉ nhận đúng một phần
	if err != nil || da != PhanLonNhat {
		t.Fatal(da, err)
	}
	// Đứt giữa chừng: giữ đúng phần đã tới.
	if da, _, err = b.ca.GhiPhan(p, ma, da, dutGiua{&luongGia{da, da + 1000}}); err == nil || da != PhanLonNhat+1000 {
		t.Fatal(da, err)
	}
	// Sai chỗ thì không ghi, chỉ báo lại chỗ đang chờ.
	if k, x, err := b.ca.GhiPhan(p, ma, 0, &luongGia{0, 99}); k != da || x != nil || err != nil {
		t.Fatal(k, x, err)
	}
	// Tải lại trang rồi chọn lại đúng tệp đó: gửi tiếp. Tệp cùng tên mà khác dấu: gửi từ đầu.
	if ma2, da2, err := b.ca.MoTep(p, 4, "phim.mp4", co, "d1"); ma2 != ma || da2 != da || err != nil {
		t.Fatal(ma2, da2, err)
	}
	if ma2, da2, _ := b.ca.MoTep(p, 4, "phim.mp4", co, "d2"); ma2 == ma || da2 != 0 {
		t.Fatal("gửi tiếp nhầm tệp")
	} else if err := b.ca.HuyTep(p, ma2); err != nil {
		t.Fatal(err)
	} else if _, _, err := b.ca.GhiPhan(p, ma2, 0, &luongGia{0, 9}); !errors.Is(err, ErrGuiLai) {
		t.Error("còn nhận tệp đã hủy:", err)
	}
	var tep *TepNop
	for tep == nil {
		if da, tep, err = b.ca.GhiPhan(p, ma, da, &luongGia{da, co}); err != nil {
			t.Fatal(err)
		}
	}
	if tep.Co != co || tep.Ten != "phim.mp4" || tep.ID != ma {
		t.Fatalf("%+v", tep)
	}
	// Câu trả lời bị rớt, em hỏi lại: vẫn nhận được đúng tệp đó, không thành hai tệp.
	if da, x, err := b.ca.GhiPhan(p, ma, -1, nil); da != co || x == nil || x.ID != ma || err != nil {
		t.Fatal(da, x, err)
	}
	if n := len(b.ca.bai["001"].tep[4]); n != 1 {
		t.Fatal("số tệp", n)
	}
	b.ca.Dong()
	b.mo() // mở lại: tệp đủ còn nguyên, phần gửi dở được dọn
	if n := b.soTepDia(); n != 1 {
		t.Error("còn", n, "tệp trên đĩa")
	}
	m, err := b.ca.MoTepNop(ma)
	if err != nil || m.Co != co || m.SBD != "001" {
		t.Fatal(err)
	}
	h1, h2 := sha256.New(), sha256.New()
	io.Copy(h1, m)
	m.Close()
	io.Copy(h2, &luongGia{0, co})
	if !bytes.Equal(h1.Sum(nil), h2.Sum(nil)) {
		t.Error("nội dung tệp sai")
	}
	if _, _, err := b.ca.GhiPhan(p, ma, 0, &luongGia{0, 9}); !errors.Is(err, ErrGuiLai) {
		t.Error(err)
	}
	if err := b.ca.XoaTep(p, ma); err != nil || b.soTepDia() != 0 {
		t.Error("bỏ tệp mà còn trên đĩa", err)
	}
}

func TestNamTepMoiCau(t *testing.T) {
	b := caDuLoai(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	// Mở sáu tệp cùng lúc: tệp thứ sáu xong sau bị từ chối.
	var ma []string
	for range 6 {
		m, _, err := b.ca.MoTep(p, 4, "a.docx", 4, "")
		if err != nil {
			t.Fatal(err)
		}
		ma = append(ma, m)
	}
	for i, m := range ma {
		_, x, err := b.ca.GhiPhan(p, m, 0, strings.NewReader("abcd"))
		if (i < 5) != (x != nil && err == nil) {
			t.Errorf("tệp %d: %v %v", i+1, x, err)
		}
	}
	if _, _, err := b.ca.MoTep(p, 4, "a.docx", 4, ""); err == nil {
		t.Error("mở được tệp thứ sáu")
	}
	// Mở liên tục mà không gửi thì chỉ giữ một số có hạn.
	b2 := caDuLoai(t, 1)
	p = b2.vao("001", "m1")
	b2.moDe()
	for range 60 {
		if _, _, err := b2.ca.MoTep(p, 4, "a.docx", 4, ""); err != nil {
			t.Fatal(err)
		}
	}
	if n := b2.soTepDia(); n != soDangMo {
		t.Error("giữ", n, "tệp gửi dở")
	}
	if err := b2.ca.KetThuc(true, "gv"); err != nil || b2.soTepDia() != 0 {
		t.Error("kết thúc kỳ thi mà còn tệp gửi dở", err, b2.soTepDia())
	}
}

func TestHetGioGuiNot(t *testing.T) {
	b := caDuLoai(t, 2)
	p, p2 := b.vao("001", "m1"), b.vao("002", "m2")
	b.moDe()
	han := b.ca.hanNop(b.ca.bai["001"])
	ma, _, err := b.ca.MoTep(p, 4, "a.mp4", 30, "")
	muon, _, _ := b.ca.MoTep(p2, 4, "b.mp4", 30, "")
	if err != nil {
		t.Fatal(err)
	}
	b.gio = han + anHan + 30_000
	if _, _, err := b.ca.MoTep(p, 4, "moi.mp4", 30, ""); err == nil {
		t.Error("hết giờ mà còn nhận tệp mới")
	}
	if _, _, err := b.ca.GhiPhan(p, ma, 0, &luongGia{0, 10}); err != nil {
		t.Fatal("không cho gửi nốt:", err)
	}
	if n := b.ca.ConDangLam(); n != 1 {
		t.Error("em đang gửi nốt tệp không được đếm:", n)
	}
	if b.ca.KetThuc(false, "gv") == nil {
		t.Fatal("kết thúc kỳ thi khi còn em gửi nốt tệp mà không hỏi lại")
	}
	b.gio += 5 * 60_000
	if _, x, err := b.ca.GhiPhan(p, ma, 10, &luongGia{10, 30}); err != nil || x == nil {
		t.Fatal(x, err)
	}
	if n := b.ca.ConDangLam(); n != 0 {
		t.Error("còn đếm", n)
	}
	b.gio = han + guiNot + 1000
	if _, x, err := b.ca.GhiPhan(p2, muon, 0, &luongGia{0, 30}); err == nil || x != nil {
		t.Error("nhận tệp quá 15 phút sau giờ nộp")
	}
}

func TestHetChoTrenDia(t *testing.T) {
	cu := conTrong
	t.Cleanup(func() { conTrong = cu })
	b := caDuLoai(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	conTrong = func(string) (int64, error) { return chuaDia + 100, nil }
	if _, _, err := b.ca.MoTep(p, 4, "a.mp4", 101, ""); err == nil || !strings.Contains(err.Error(), "hết chỗ") {
		t.Error(err)
	}
	ma, _, err := b.ca.MoTep(p, 4, "a.mp4", 99, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.ca.GhiPhan(p, ma, 0, &luongGia{0, 9}); err == nil { // các em khác vừa ghi hết chỗ
		t.Error("ghi vào phần chừa cho bài làm")
	}
	b.gui(p, TraLoiGui{1, 1, "A"}) // bài làm vẫn lưu bình thường
}

// Bỏ tệp trong lúc một phần còn đang tới không được làm kẹt và không để sót tệp.
func TestHuyGiuaLucGhi(t *testing.T) {
	b := caDuLoai(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	ma, _, _ := b.ca.MoTep(p, 4, "a.mp4", 100, "")
	r, w := io.Pipe()
	xong := make(chan error)
	go func() { _, _, err := b.ca.GhiPhan(p, ma, 0, r); xong <- err }()
	w.Write([]byte("abc"))
	if _, _, err := b.ca.GhiPhan(p, ma, -1, nil); !errors.Is(err, ErrDangGhi) {
		t.Error(err)
	}
	huy := make(chan error)
	go func() { huy <- b.ca.HuyTep(p, ma) }()
	select {
	case err := <-huy:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("hủy bị kẹt vì đang ghi")
	}
	w.Close()
	if err := <-xong; !errors.Is(err, ErrGuiLai) {
		t.Error(err)
	}
	if n := b.soTepDia(); n != 0 {
		t.Error("sót", n, "tệp")
	}
}

func TestTepBanCuVaBanSao(t *testing.T) {
	b := caDuLoai(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	moi, err := b.ca.NopTep(p, 4, "moi.docx", []byte("tệp mới"))
	if err != nil {
		t.Fatal(err)
	}
	b.ca.Dong()
	// Tệp nộp bằng bản 3.7: nội dung nằm trong SQLite.
	k, err := moKho(b.f)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"INSERT INTO tep_nop (id, sbd, cau, ten, co, luc, bo, rev) VALUES ('cu1','001',4,'cu.txt',3,1,0,1)", "INSERT INTO tep_du_lieu (id, du_lieu) VALUES ('cu1', x'616263')"} {
		if _, err := k.ghi.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	k.dong()
	b.mo()
	if _, ten, du, err := b.ca.DocTep("cu1"); err != nil || ten != "cu.txt" || string(du) != "abc" {
		t.Fatal(ten, du, err)
	}
	if err := b.ca.XoaTep(p, "cu1"); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := b.ca.DocTep("cu1"); err == nil {
		t.Error("còn đọc được tệp đã bỏ")
	}

	sao := filepath.Join(t.TempDir(), "sao.db")
	if err := SaoFileCa(b.ca, sao); err != nil {
		t.Fatal(err)
	}
	s, err := MoBanSao(sao)
	if err != nil {
		t.Fatal(err)
	}
	if ds := s.TepThieu(9); len(ds) != 1 || ds[0] != moi.ID {
		t.Fatal(ds)
	}
	nd := []byte("tệp mới")
	if xong, err := s.ChepPhan(moi.ID, nd[:3]); xong || err != nil || s.DaChep(moi.ID) != 3 {
		t.Fatal(xong, err)
	}
	s.Dong()
	if s, err = MoBanSao(sao); err != nil || s.DaChep(moi.ID) != 3 { // mở lại thì chép tiếp, không chép lại
		t.Fatal(err, s.DaChep(moi.ID))
	}
	if xong, err := s.ChepPhan(moi.ID, nd[3:]); !xong || err != nil || len(s.TepThieu(9)) != 0 {
		t.Fatal(xong, err)
	}
	if _, err := s.ChepPhan("../../x", nd); err == nil {
		t.Error("nhận mã tệp lạ")
	}
	s.Dong()
	c, err := MoCa(sao, b.dongHo) // tiếp quản
	if err != nil {
		t.Fatal(err)
	}
	defer c.Dong()
	if _, _, du, err := c.DocTep(moi.ID); err != nil || !bytes.Equal(du, nd) {
		t.Error(string(du), err)
	}
	XoaFileCa(b.f)
	if _, err := os.Stat(b.f + ".tep"); !os.IsNotExist(err) {
		t.Error("xóa kỳ thi mà còn thư mục tệp")
	}
}
