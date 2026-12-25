package excel

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

func TestFileMauDocLaiDuoc(t *testing.T) {
	ds, err := DocCauHoi(bytes.NewReader(MauCauHoi()))
	if err != nil {
		t.Fatal(err)
	}
	if l := KiemTra(ds); len(l) != 0 {
		t.Fatalf("file mẫu có lỗi: %v", l)
	}
	if len(ds) != 10 || TongDiem(ds) != 10 {
		t.Fatalf("mẫu cần 10 câu, 10 điểm; được %d câu, %v điểm", len(ds), TongDiem(ds))
	}
	if !strings.HasPrefix(ds[2].Anh, "data:image/png;base64,") {
		t.Fatal("câu 3 phải kèm hình")
	}
	if ds[6].DapAn != "DDSD" || ds[4].Nhom == "" || ds[4].Dan == "" {
		t.Fatalf("đọc sai: %+v", ds[6])
	}
	if !strings.Contains(ds[0].NoiDung, "$2x - 6 = 0$") {
		t.Fatal("công thức phải giữ nguyên")
	}
	ts, err := DocThiSinh(bytes.NewReader(DanhSachThu(30)))
	if err != nil {
		t.Fatal(err)
	}
	if len(ts) != 30 || ts[0].SBD != "000001" || ts[0].Truong == "" || ts[0].Phong == "" {
		t.Fatalf("đọc sai danh sách mẫu: %d em, %+v", len(ts), ts[0])
	}
}

func taoFile(hang ...[]any) []byte {
	f := excelize.NewFile()
	for i, h := range hang {
		o, _ := excelize.CoordinatesToCellName(1, i+1)
		f.SetSheetRow("Sheet1", o, &h)
	}
	b, _ := f.WriteToBuffer()
	return b.Bytes()
}

func TestTieuDeDoiThuTuVaDapAnNhieuKieuViet(t *testing.T) {
	b := taoFile(
		[]any{"đáp án", "NỘI DUNG", "a", "b", "c", "d", "loại", "Điểm"},
		[]any{"b", "Câu một", 1, 2, 3, 4, "Trắc nghiệm", "0,25"},
		[]any{"Đ, s, Đúng, Sai", "Câu hai", "x", "y", "z", "t", "Đúng/Sai", 1},
		[]any{},
		[]any{-2.5, "Câu ba", "", "", "", "", "trả lời ngắn", 0.5},
		[]any{"a", "Câu bốn <b>&", "x", "y", "", "", "", ""},
	)
	ds, err := DocCauHoi(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 4 {
		t.Fatalf("được %d câu", len(ds))
	}
	if ds[0].DapAn != "B" || ds[0].Diem != 0.25 || ds[1].DapAn != "DSDS" || ds[2].DapAn != "-2.5" || ds[2].Loai != TraLoiNgan {
		t.Fatalf("sai: %+v", ds)
	}
	if ds[3].Loai != TracNghiem || len(ds[3].PhuongAn) != 2 || ds[3].NoiDung != "Câu bốn &lt;b&gt;&amp;" {
		t.Fatalf("sai câu bốn: %+v", ds[3])
	}
	if l := KiemTra(ds); len(l) != 0 {
		t.Fatal(l)
	}
}

func TestChuDinhDangTrongO(t *testing.T) {
	f := excelize.NewFile()
	f.SetSheetRow("Sheet1", "A1", &[]any{"Nội dung", "A", "B", "Đáp án"})
	f.SetSheetRow("Sheet1", "A2", &[]any{"", "x", "y", "A"})
	f.SetCellRichText("Sheet1", "A2", []excelize.RichTextRun{
		{Text: "H"}, {Text: "2", Font: &excelize.Font{VertAlign: "subscript"}}, {Text: "O < "},
		{Text: "gạch", Font: &excelize.Font{Underline: "single", Bold: true}},
	})
	b, _ := f.WriteToBuffer()
	ds, err := DocCauHoi(b)
	if err != nil {
		t.Fatal(err)
	}
	if ds[0].NoiDung != "H<sub>2</sub>O &lt; <u><b>gạch</b></u>" {
		t.Fatalf("được %q", ds[0].NoiDung)
	}
}

func TestDanhSachThiSinhBaoLoiRo(t *testing.T) {
	_, err := DocThiSinh(bytes.NewReader(taoFile([]any{"SBD", "Họ và tên"}, []any{"001", "A"}, []any{"001", "B"}, []any{"", "C"})))
	if err == nil || !strings.Contains(err.Error(), "Dòng 3") || !strings.Contains(err.Error(), "Dòng 4") {
		t.Fatalf("cần nêu rõ dòng 3 trùng và dòng 4 thiếu số báo danh: %v", err)
	}
	if _, err := DocThiSinh(bytes.NewReader(taoFile([]any{"Tên", "Tuổi"}))); err == nil {
		t.Fatal("thiếu cột phải báo lỗi")
	}
	if _, err := DocCauHoi(strings.NewReader("không phải excel")); err == nil {
		t.Fatal("file lạ phải báo lỗi")
	}
}

func TestNgaySinhKieuNgay(t *testing.T) {
	f := excelize.NewFile()
	f.SetSheetRow("Sheet1", "A1", &[]any{"SBD", "Họ và tên", "Ngày sinh"})
	st, _ := f.NewStyle(&excelize.Style{NumFmt: 14})
	f.SetSheetRow("Sheet1", "A2", &[]any{"1", "A", 40210})
	f.SetCellStyle("Sheet1", "C2", "C2", st)
	b, _ := f.WriteToBuffer()
	ts, err := DocThiSinh(b)
	if err != nil || ts[0].NgaySinh != "01/02/2010" {
		t.Fatalf("%v %+v", err, ts)
	}
}

func TestDocBaLoaiCauMoi(t *testing.T) {
	b := Viet(Trang{Ten: "Câu hỏi", TieuDe: []string{"Câu", "Loại", "Nội dung", "A", "B", "C", "D", "Đáp án", "Điểm"}, Hang: [][]any{
		{1, "GN", "Nối", "Việt Nam => Hà Nội", "Lào → Viêng Chăn", "", "", "Bắc Kinh | Seoul", 1.5},
		{2, "Tự luận", "Viết đoạn văn", "", "", "", "", "Đủ ý 1 điểm", ""},
		{3, "TH", "Vẽ hình", "", "", "", "", "", 2},
	}})
	ds, err := DocCauHoi(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if l := KiemTra(ds); l != nil {
		t.Fatal(l)
	}
	if c := ds[0]; c.DapAn != "AB" || len(c.Phai) != 4 || c.PhuongAn[1].NoiDung != "Lào" || c.Phai[1].NoiDung != "Viêng Chăn" || c.Diem != 1.5 {
		t.Errorf("%+v", c)
	}
	if ds[1].Loai != TuLuan || ds[1].DapAn != "Đủ ý 1 điểm" || ds[1].Diem != 1 || ds[2].Loai != ThucHanh {
		t.Errorf("%+v", ds[1:])
	}
}
