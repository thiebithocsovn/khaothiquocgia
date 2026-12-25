package truong

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// Câu 1 nộp tệp Word hoặc liên kết, câu 2 chỉ liên kết, câu 3 chấm tại lớp.
func caThucHanh(t *testing.T, soEm int) *bo {
	tc := []TieuChi{{Y: 1, Ten: "Gõ đúng", Diem: 1}, {Y: 2, Ten: "Có hình", Diem: 0.5}, {Ten: "Lưu đúng tên", Diem: 0.5}}
	cau := []CauThi{
		{So: 1, Loai: ThucHanh, NoiDung: "Soạn thông báo", Y: []LuaChon{{NoiDung: "Gõ"}, {NoiDung: "Chèn hình"}}, Nop: NopTep, LoaiTep: "word", Diem: 2},
		{So: 2, Loai: ThucHanh, NoiDung: "Trang web", Nop: NopLienKet, Diem: 1}, {So: 3, Loai: ThucHanh, NoiDung: "Tắt máy đúng cách", Nop: NopTrucTiep, Diem: 1},
	}
	da := DapAnDe{MaDe: "101", Cau: []DapAnCau{
		{So: 1, Goc: 1, Loai: ThucHanh, Nop: NopTep, Dung: "Xem mẫu", Diem: 2, TieuChi: tc}, {So: 2, Goc: 2, Loai: ThucHanh, Nop: NopLienKet, Diem: 1},
		{So: 3, Goc: 3, Loai: ThucHanh, Nop: NopTrucTiep, Diem: 1, TieuChi: []TieuChi{{Ten: "Đúng thứ tự", Diem: 1}}},
	}}
	return dungCaVoi(t, soEm, cau, da, CaiDat{LoaiHinh: TaiTruong})
}

func TestChamTheoTieuChi(t *testing.T) {
	b := caThucHanh(t, 3)
	p1, p2 := b.vao("001", "m1"), b.vao("002", "m2")
	b.moDe()
	for _, x := range []struct {
		cau int
		ten string
		co  string
	}{{1, "bai.xlsx", "chỉ nhận tệp Word"}, {1, "bai.docx.exe", "Không nhận tệp chạy được"}, {2, "bai.docx", "không nộp tệp"}, {3, "bai.docx", "không nộp tệp"}} {
		if _, err := b.ca.NopTep(p1, x.cau, x.ten, []byte("x")); err == nil || !strings.Contains(err.Error(), x.co) {
			t.Errorf("%s câu %d: %v", x.ten, x.cau, err)
		}
	}
	if _, err := b.ca.NopTep(p1, 1, "Thông báo.DOCX", []byte("x")); err != nil {
		t.Fatal(err)
	}
	b.gui(p1, TraLoiGui{1, 1, "Thông báo.DOCX\nhttps://drive.google.com/x\njavascript:alert(1)"}, TraLoiGui{2, 2, "javascript:alert(1)"}, TraLoiGui{3, 3, "Đã làm xong"})
	b.gui(p2, TraLoiGui{1, 1, "khai-khong.docx"}, TraLoiGui{2, 2, "https://a.vn/bai"})
	if err := b.ca.NapDapAn(b.ma.DapAn); err != nil {
		t.Fatal(err)
	}

	// Đang thi: chỉ thấy câu chấm tại lớp, gồm cả em chưa bấm gì; em chưa vào phòng thì không có.
	ds, err := b.ca.CauChamTay()
	if err != nil || len(ds) != 1 || ds[0].Goc != 3 || len(ds[0].Bai) != 2 || !ds[0].Bai[0].DangLam || ds[0].Bai[0].TraLoi != "Đã làm xong" || ds[0].Bai[1].TraLoi != "" {
		t.Fatalf("%+v %v", ds, err)
	}
	mot, ruoi, khong := 1.0, 1.5, 0.0
	if err := b.ca.ChamTieuChi("001", 3, &mot, []int{0}, "", "gv"); err != nil {
		t.Fatal(err)
	}
	if b.ca.ChamTieuChi("001", 1, &mot, []int{0}, "", "gv") == nil || b.ca.ChamTieuChi("003", 3, &mot, []int{0}, "", "gv") == nil {
		t.Error("chấm được bài chưa nộp, hoặc em chưa vào thi")
	}
	b.nop(p1)
	b.nop(p2)
	ds, _ = b.ca.CauChamTay()
	if len(ds) != 3 || len(ds[0].TieuChi) != 3 || len(ds[0].Y) != 2 || len(ds[0].Bai) != 1 || ds[0].BoTrong != 1 || ds[2].BoTrong != 0 {
		t.Fatalf("%+v", ds)
	}
	if x := ds[0].Bai[0]; !slices.Equal(x.LienKet, []string{"https://drive.google.com/x"}) || len(x.Tep) != 1 || x.TraLoi != "Thông báo.DOCX\nhttps://drive.google.com/x" {
		t.Errorf("%+v", x)
	}
	if x := ds[1]; len(x.Bai) != 1 || x.Bai[0].SBD != "002" || x.BoTrong != 1 { // em 1 gửi liên kết hỏng
		t.Errorf("%+v", x)
	}
	if b.ca.ChamTieuChi("001", 1, &ruoi, []int{3}, "", "gv") == nil || b.ca.ChamTieuChi("001", 1, &ruoi, []int{-1}, "", "gv") == nil {
		t.Error("nhận tiêu chí không có trong đề")
	}
	if err := b.ca.ChamTieuChi("001", 1, &ruoi, []int{2, 0, 2}, "Thiếu hình", "gv"); err != nil {
		t.Fatal(err)
	}
	if err := b.ca.KetThuc(true, "gv"); err != nil {
		t.Fatal(err)
	}
	if err := b.ca.MoDapAn(b.ma.DapAn, "gv"); err != nil {
		t.Fatal(err)
	}
	b.ca.Dong()
	b.mo()
	d := b.ca.DanhSach("")
	if d[0].Diem != 2.5 || d[0].ChoCham != 0 || d[1].ChoCham != 2 || d[2].ChoCham != 0 { // em 3 vắng
		t.Fatalf("%+v", d)
	}
	ds, _ = b.ca.CauChamTay()
	if x := ds[0].Bai[0]; !slices.Equal(x.Dat, []int{0, 2}) || *x.Diem != 1.5 || x.NhanXet != "Thiếu hình" {
		t.Errorf("%+v", x)
	}
	// Không đạt tiêu chí nào khác với chưa chấm.
	if err := b.ca.ChamTieuChi("002", 3, &khong, nil, "", "gv"); err != nil || b.ca.DanhSach("")[1].ChoCham != 1 {
		t.Error(err)
	}
	ph, err := b.ca.PhieuCua("001", true, true, true)
	if err != nil || ph.Cau[2].TraLoi != "Chấm trực tiếp tại lớp" || ph.Cau[0].NoiDung != "Soạn thông báo<br>a) Gõ<br>b) Chèn hình" {
		t.Errorf("%+v %v", ph, err)
	}
	// Kỳ thi xong rồi thì biên bản in kèm hướng dẫn chấm, trừ khi giáo viên tắt in đáp án.
	if len(ph.Cau[0].TieuChi) == 0 {
		t.Errorf("biên bản thiếu hướng dẫn chấm: %+v", ph.Cau[0])
	}
	ph, _ = b.ca.PhieuCua("001", false, true, true)
	if j, _ := json.Marshal(ph); strings.Contains(string(j), "Xem mẫu") || strings.Contains(string(j), "Lưu đúng tên") || strings.Contains(string(j), "tieu_chi") {
		t.Error("đã tắt in đáp án mà biên bản vẫn lộ đáp án hoặc hướng dẫn chấm")
	}
}

// Ca tạo và chấm dở bằng bản 3.6 chưa có cột tiêu chí.
func TestMoCaBan36(t *testing.T) {
	b := caDuLoai(t, 1)
	p := b.vao("001", "m1")
	b.moDe()
	b.gui(p, TraLoiGui{3, 1, "bài"})
	b.nop(p)
	b.ca.NapDapAn(b.ma.DapAn)
	hai := 2.0
	if err := b.ca.ChamTay("001", 3, &hai, "Tốt", "gv"); err != nil {
		t.Fatal(err)
	}
	b.ca.Dong()
	tep, _ := filepath.Glob(filepath.Join(filepath.Dir(b.f), "*"))
	db, err := moDB(b.f, 1)
	if err != nil {
		t.Fatal(err, tep)
	}
	if _, err := db.Exec("ALTER TABLE diem_tay DROP COLUMN dat"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	b.mo()
	b.ca.NapDapAn(b.ma.DapAn)
	ds, err := b.ca.CauChamTay()
	if err != nil || *ds[0].Bai[0].Diem != 2 || ds[0].Bai[0].NhanXet != "Tốt" || ds[0].Bai[0].Dat != nil {
		t.Fatalf("%+v %v", ds, err)
	}
	var s sql.NullString
	if err := b.ca.kho.doc.QueryRow("SELECT dat FROM diem_tay").Scan(&s); err != nil || s.String != "" {
		t.Error(s, err)
	}
}

func TestBanSaoCoTieuChiDaTich(t *testing.T) {
	b := caThucHanh(t, 1)
	f := filepath.Join(t.TempDir(), "sao.db")
	if err := SaoFileCa(b.ca, f); err != nil {
		t.Fatal(err)
	}
	sao, err := MoBanSao(f)
	if err != nil {
		t.Fatal(err)
	}
	b.vao("001", "m")
	b.moDe()
	b.ca.NapDapAn(b.ma.DapAn)
	mot := 1.0
	if err := b.ca.ChamTieuChi("001", 3, &mot, []int{0}, "", "gv"); err != nil {
		t.Fatal(err)
	}
	g, err := b.ca.ThayDoi(sao.Rev())
	if err != nil {
		t.Fatal(err)
	}
	if err := sao.ApDung(g); err != nil {
		t.Fatal(err)
	}
	sao.Dong()
	c, err := MoCa(f, b.dongHo)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Dong()
	if e := c.bai["001"].tay[3]; !slices.Equal(e.Dat, []int{0}) || e.Diem != 1 {
		t.Errorf("%+v", e)
	}
}
