package truong

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

func caDuLoai(t *testing.T, soEm int) *bo {
	pa := []LuaChon{{NoiDung: "1"}, {NoiDung: "2"}}
	cau := []CauThi{
		{So: 1, Loai: TracNghiem, NoiDung: "tn", PhuongAn: pa, Diem: 1}, {So: 2, Loai: GhepNoi, NoiDung: "gn", PhuongAn: pa, Phai: pa, Diem: 1},
		{So: 3, Loai: TuLuan, NoiDung: "Viết đoạn văn", Diem: 2}, {So: 4, Loai: ThucHanh, NoiDung: "Vẽ hình", Diem: 1},
	}
	da := DapAnDe{MaDe: "101", Cau: []DapAnCau{
		{So: 1, Goc: 1, Loai: TracNghiem, Dung: "A", Diem: 1}, {So: 2, Goc: 2, Loai: GhepNoi, Dung: "BA", Diem: 1},
		{So: 3, Goc: 3, Loai: TuLuan, Dung: "Đủ ý", Diem: 2}, {So: 4, Goc: 4, Loai: ThucHanh, Diem: 1},
	}}
	return dungCaVoi(t, soEm, cau, da, CaiDat{Thang10: true, LoaiHinh: TaiTruong})
}

func (b *bo) nop(p string) {
	b.t.Helper()
	if _, err := b.ca.Nhip(p, YeuCauNhip{Nop: "tu_nop"}); err != nil {
		b.t.Fatal(err)
	}
}

func TestNopTepVaChamTay(t *testing.T) {
	b := caDuLoai(t, 3)
	p := b.vao("001", "m1")
	if _, err := b.ca.NopTep(p, 4, "a.sb3", []byte("x")); err == nil {
		t.Fatal("nộp được tệp khi chưa bắt đầu")
	}
	b.moDe()
	for _, x := range []struct {
		cau int
		ten string
		b   []byte
	}{{3, "a.txt", []byte("x")}, {9, "a.txt", []byte("x")}, {4, "virus.EXE", []byte("x")}, {4, "to.docx", make([]byte, TepLonNhat+1)}, {4, "rong.docx", nil}} {
		if _, err := b.ca.NopTep(p, x.cau, x.ten, x.b); err == nil {
			t.Errorf("nhận %s ở câu %d", x.ten, x.cau)
		}
	}
	nd := []byte("nội dung bài thực hành")
	tep, err := b.ca.NopTep(p, 4, `C:\Bài làm\hình <vẽ>.sb3`, nd)
	if err != nil || tep.Ten != "hình vẽ.sb3" {
		t.Fatal(tep, err)
	}
	thua, _ := b.ca.NopTep(p, 4, "nham.txt", nd)
	if err := b.ca.XoaTep(p, thua.ID); err != nil {
		t.Fatal(err)
	}
	b.gui(p, TraLoiGui{1, 1, "A"}, TraLoiGui{2, 2, "B-"}, TraLoiGui{3, 3, strings.Repeat("Em làm bài. ", 900)}, TraLoiGui{4, 4, "hình vẽ.sb3"})
	// Em 2 khai đã nộp tệp nhưng máy chủ không giữ tệp nào.
	p2 := b.vao("002", "m2")
	b.gui(p2, TraLoiGui{4, 1, "khai-khong.docx"})
	if err := b.ca.ChamTay("001", 3, nil, "", "gv"); err == nil {
		t.Error("chấm được khi chưa mở đáp án")
	}
	b.nop(p)
	b.nop(p2)
	if _, err := b.ca.NopTep(p, 4, "muon.txt", nd); !errors.Is(err, ErrDaNop) {
		t.Error("nộp bài rồi vẫn thêm tệp:", err)
	}
	if err := b.ca.NapDapAn(b.ma.DapAn); err != nil {
		t.Fatal(err)
	}
	// Mở đáp án để chấm giữa ca không được làm lộ qua đường của học sinh, và không đổi trạng thái ca.
	if tt, _ := b.ca.TrangThai(); tt != DangThi {
		t.Fatal(tt)
	}
	ph, err := b.ca.PhieuCua("001", true, true, true)
	if err != nil || ph.ChoCham != 2 || ph.Tho != 1.5 || ph.Diem != 3 || ph.Cau[3].TraLoi != "hình vẽ.sb3" || ph.Cau[0].Dung != "A" || ph.Cau[2].NoiDung == "" || ph.Cau[0].NoiDung != "" || ph.Cau[2].Diem != nil {
		t.Fatalf("%+v %v", ph, err)
	}
	if ph, _ = b.ca.PhieuCua("001", false, false, false); ph.CoDiem || ph.Cau[0].Dung != "" || ph.Cau[2].NoiDung != "" {
		t.Error("phiếu lộ phần đã tắt")
	}
	if ph, _ = b.ca.PhieuCua("002", true, true, true); ph.ChoCham != 0 || ph.Cau[3].TraLoi != "" {
		t.Errorf("tin lời khai không có tệp: %+v", ph)
	}
	hai := 1.75
	if err := b.ca.ChamTay("001", 3, &hai, "Bài khá", "gv"); err != nil {
		t.Fatal(err)
	}
	for _, x := range []float64{2.25, -1, 0.3} {
		if b.ca.ChamTay("001", 3, &x, "", "gv") == nil {
			t.Errorf("nhận điểm %v", x)
		}
	}
	if b.ca.ChamTay("001", 1, &hai, "", "gv") == nil || b.ca.ChamTay("003", 3, &hai, "", "gv") == nil {
		t.Error("chấm tay câu trắc nghiệm hoặc em chưa nộp")
	}
	ds, err := b.ca.CauChamTay()
	if err != nil || len(ds) != 2 || len(ds[0].Bai) != 1 || *ds[0].Bai[0].Diem != 1.75 || ds[0].BoTrong != 1 || len(ds[1].Bai[0].Tep) != 1 {
		t.Fatalf("%+v %v", ds, err)
	}
	mot := 1.0
	if err := b.ca.KetThuc(true, "gv"); err != nil {
		t.Fatal(err)
	}
	if err := b.ca.MoDapAn(b.ma.DapAn, "gv"); err != nil {
		t.Fatal(err)
	}
	if d := b.ca.DanhSach("")[0]; d.Diem != 6.5 || d.ChoCham != 1 {
		t.Fatalf("%+v", d)
	}
	if err := b.ca.ChamTay("001", 4, &mot, "", "gv"); err != nil {
		t.Fatal(err)
	}
	// Mở lại chương trình: tệp, điểm tay và tổng điểm còn nguyên.
	b.ca.Dong()
	b.mo()
	if d := b.ca.DanhSach("")[0]; d.Diem != 8.5 || d.ChoCham != 0 {
		t.Fatalf("%+v", d)
	}
	if s, ten, du, err := b.ca.DocTep(tep.ID); err != nil || s != "001" || ten != "hình vẽ.sb3" || !bytes.Equal(du, nd) {
		t.Fatal(s, ten, err)
	}
	if _, _, _, err := b.ca.DocTep(thua.ID); err == nil {
		t.Error("tệp đã xóa vẫn tải được")
	}
	if q := b.ca.KetQua().Bai[0]; q.DiemTay[3] != 1.75 || q.TraLoi[4] != "hình vẽ.sb3" || q.Diem != 8.5 {
		t.Errorf("%+v", q)
	}
}

func TestHaiTramInKhongInTrung(t *testing.T) {
	b := caDuLoai(t, 40)
	var ph []string
	for i := 1; i <= 40; i++ {
		ph = append(ph, b.vaoNhanh(b.ca.thuTu[i-1]))
	}
	b.moDe()
	b.ca.NapDapAn(b.ma.DapAn)
	for i, p := range ph[:30] {
		b.gio += int64(1000 - i)
		b.nop(p)
	}
	b.gio += 5000
	var g sync.WaitGroup
	var mu sync.Mutex
	in := map[string]int{}
	var thuTu []string
	for range 3 {
		g.Go(func() {
			for {
				s, _, err := b.ca.NhanIn()
				if err != nil {
					t.Error(err)
					return
				}
				if s == "" {
					return
				}
				mu.Lock()
				in[s]++
				thuTu = append(thuTu, s)
				mu.Unlock()
			}
		})
	}
	g.Wait()
	if len(in) != 30 {
		t.Fatalf("in %d phiếu, cần 30", len(in))
	}
	for s, n := range in {
		if n != 1 {
			t.Errorf("%s in %d lần", s, n)
		}
	}
	b.gio += 1000
	if err := b.ca.MoLaiBai("005", "gv"); err != nil {
		t.Fatal(err)
	}
	if s, _, _ := b.ca.NhanIn(); s != "" {
		t.Error("in phiếu của em đang làm lại:", s)
	}
	b.gio += 1000
	b.nop(ph[4])
	if s, con, _ := b.ca.NhanIn(); s != "005" || con != 0 {
		t.Errorf("nộp lại phải in phiếu mới, được %q", s)
	}
}

func TestBanSaoCoTepVaDiemTay(t *testing.T) {
	b := caDuLoai(t, 2)
	f := filepath.Join(t.TempDir(), "sao.db")
	if err := SaoFileCa(b.ca, f); err != nil {
		t.Fatal(err)
	}
	sao, err := MoBanSao(f)
	if err != nil {
		t.Fatal(err)
	}
	p := b.vao("001", "m")
	b.moDe()
	du := bytes.Repeat([]byte{0, 255, 1}, 1000)
	tep, err := b.ca.NopTep(p, 4, "a.bin", du)
	if err != nil {
		t.Fatal(err)
	}
	b.gio++
	bo, _ := b.ca.NopTep(p, 4, "bo.bin", du)
	b.ca.XoaTep(p, bo.ID)
	b.nop(p)
	b.ca.NapDapAn(b.ma.DapAn)
	x := 0.5
	if err := b.ca.ChamTay("001", 4, &x, "ổn", "gv"); err != nil {
		t.Fatal(err)
	}
	b.gio++
	b.ca.NhanIn()
	// Đi qua JSON như khi chép qua mạng.
	g, err := b.ca.ThayDoi(sao.Rev())
	if err != nil {
		t.Fatal(err)
	}
	j, _ := json.Marshal(g)
	var g2 GoiThayDoi
	d := json.NewDecoder(bytes.NewReader(j))
	d.UseNumber()
	if err := d.Decode(&g2); err != nil {
		t.Fatal(err)
	}
	if err := sao.ApDung(g2); err != nil {
		t.Fatal(err)
	}
	th := sao.TepThieu(10)
	if len(th) != 1 || th[0] != tep.ID {
		t.Fatalf("tệp cần chép: %v", th)
	}
	_, _, y, _ := b.ca.DocTep(th[0])
	if err := sao.LuuTep(th[0], y); err != nil || len(sao.TepThieu(10)) != 0 {
		t.Fatal(err)
	}
	sao.Dong()
	c, err := MoCa(f, b.dongHo)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Dong()
	if _, _, z, err := c.DocTep(tep.ID); err != nil || !bytes.Equal(z, du) {
		t.Error("tệp trên máy dự phòng khác bản gốc", err)
	}
	if e := c.bai["001"]; e.tay[4].Diem != 0.5 || !e.tay[4].Co || e.inLuc == 0 {
		t.Errorf("%+v", e.tay)
	}
	if s, _, _ := c.NhanIn(); s != "" {
		t.Error("máy dự phòng in lại phiếu đã in")
	}
}
