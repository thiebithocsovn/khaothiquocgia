package truong

import (
	"os"
	"path/filepath"
	"testing"
)

// Ca thi mang từ thư mục cũ sang phải còn đủ bài làm, điểm, nhật ký và tệp học sinh nộp; thư mục cũ không bị đụng tới.
func TestChepCaSangThuMucKhac(t *testing.T) {
	b := caDuLoai(t, 2)
	p := b.vao("001", "m1")
	b.moDe()
	b.gui(p, TraLoiGui{1, 1, "A"})
	tep, err := b.ca.NopTep(p, 4, "bài làm.docx", []byte("nội dung tệp"))
	if err != nil {
		t.Fatal(err)
	}
	// Chép ngay khi ca còn đang mở: phần mới ghi nằm trong tệp -wal.
	den := filepath.Join(t.TempDir(), "nhận", "ca1.db")
	if err := ChepCa(b.f, den); err != nil {
		t.Fatal(err)
	}
	if ds, _ := os.ReadDir(filepath.Dir(den)); len(ds) != 2 {
		t.Fatal("chỉ được có tệp kỳ thi và thư mục tệp nộp:", ds)
	}
	cuoi := filepath.Join(t.TempDir(), "ca1.db")
	if err := DoiChoCa(den, cuoi); err != nil {
		t.Fatal(err)
	}
	c, err := MoCa(cuoi, b.dongHo)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Dong()
	if _, ten, du, err := c.DocTep(tep.ID); err != nil || ten != "bài làm.docx" || string(du) != "nội dung tệp" {
		t.Fatal(ten, string(du), err)
	}
	if s, _ := c.TrangThai(); s != DangThi || c.SoEm() != 2 || c.TongHop().DaVao != 1 || c.Rev() != b.ca.Rev() {
		t.Fatal(s, c.SoEm(), c.TongHop())
	}
	if n := c.SoTepThieu(); n != 0 {
		t.Error("báo thiếu tệp nhầm:", n)
	}
	// Máy cũ vẫn chạy tiếp được.
	b.gui(p, TraLoiGui{1, 2, "B"})
	if b.cau("001")[1] != "B" {
		t.Error("chép xong thì kỳ thi ở thư mục cũ hỏng")
	}

	// Người dùng chỉ chép tệp .db, quên thư mục tệp nộp.
	thieu := filepath.Join(t.TempDir(), "a.db")
	if err := ChepCa(b.f, thieu); err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(thuMucTep(thieu))
	x, err := MoCa(thieu, b.dongHo)
	if err != nil {
		t.Fatal(err)
	}
	defer x.Dong()
	if n := x.SoTepThieu(); n != 1 {
		t.Error("không biết là thiếu tệp học sinh nộp:", n)
	}
}
