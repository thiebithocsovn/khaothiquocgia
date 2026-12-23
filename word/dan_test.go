package word

import (
	"strings"
	"testing"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

func dan(t *testing.T, s string) ([]CauHoi, string) {
	t.Helper()
	ds, gc, err := DocDan([]KhoiDan{{Dong: strings.Split(s, "\n")}})
	if err != nil {
		t.Fatal(err)
	}
	for i := range ds {
		ds[i] = GonCau(ds[i])
	}
	return ds, strings.Join(append(gc, KiemTra(ds)...), "\n")
}

// Mẫu đã đưa cho giáo viên: đọc phải ra đúng từng phần.
func TestDanCauThucHanh(t *testing.T) {
	ds, l := dan(t, `Câu 1 [TH] (2,5 điểm): Soạn thông báo bằng Word.
a) Gõ nội dung thông báo theo mẫu.
b) Định dạng và chèn hình minh họa.
Nộp bài: Word (.docx)
Tiêu chí chấm:
a) Gõ đúng nội dung: HỘI KHỎE PHÙ ĐỔNG | 1
b) Căn giữa tiêu đề | 0,5
b) Có chữ in đậm | 0,5
b) Chèn được hình ảnh | 0,5

Câu 2 [Thực hành]: Tạo trang web giới thiệu lớp.
Nộp bài: liên kết
Tiêu chí chấm: Có ảnh lớp (0,5 điểm); Có danh sách tổ (0,5 điểm)
Gợi ý đáp án: Xem trang mẫu

Câu 3 [TL] (1 điểm) Nêu hai cách giữ an toàn mật khẩu.
Các ý chấm:
- Không chia sẻ mật khẩu | 0,5
- Đặt mật khẩu dài, khó đoán | 0,5
Câu 4: Tắt máy tính đúng cách.
Cách nhận bài: chấm trực tiếp tại lớp
Tiêu chí chấm:
1. Đóng hết cửa sổ	0,5`)
	if len(ds) != 4 || l != "" {
		t.Fatalf("%d câu, %s", len(ds), l)
	}
	c := ds[0]
	if c.Loai != ThucHanh || c.NoiDung != "Soạn thông báo bằng Word." || len(c.Y) != 2 || c.Y[1].NoiDung != "Định dạng và chèn hình minh họa." || c.Nop != NopTep || c.LoaiTep != "word" || c.Diem != 2.5 || len(c.TieuChi) != 4 || c.TieuChi[0] != (TieuChi{Y: 1, Ten: "Gõ đúng nội dung: HỘI KHỎE PHÙ ĐỔNG", Diem: 1}) || c.TieuChi[3].Y != 2 {
		t.Errorf("%+v", c)
	}
	if c = ds[1]; c.Loai != ThucHanh || c.Nop != NopLienKet || c.Diem != 1 || len(c.TieuChi) != 2 || c.DapAn != "Xem trang mẫu" || c.TieuChi[1].Ten != "Có danh sách tổ" {
		t.Errorf("%+v", c)
	}
	if c = ds[2]; c.Loai != TuLuan || len(c.TieuChi) != 2 || c.NoiDung != "Nêu hai cách giữ an toàn mật khẩu." {
		t.Errorf("%+v", c)
	}
	if c = ds[3]; c.Loai != ThucHanh || c.Nop != NopTrucTiep || c.Diem != 0.5 || c.TieuChi[0].Ten != "Đóng hết cửa sổ" {
		t.Errorf("%+v", c)
	}
}

func TestDanBaoLoiKhongImLang(t *testing.T) {
	ds, l := dan(t, "Câu 1 [TH] (3 điểm). Vẽ hình\nNộp bài: cho cô Lan\nTiêu chí chấm:\nVẽ đúng hình vuông cạnh 5\nTô màu | 1")
	for _, x := range []string{"“Vẽ đúng hình vuông cạnh 5” chưa có điểm", "chưa rõ cách nộp bài “cho cô Lan”", "đề ghi 3 điểm nhưng các tiêu chí cộng lại là 1"} {
		if !strings.Contains(l, x) {
			t.Errorf("thiếu %q trong:\n%s", x, l)
		}
	}
	if len(ds[0].TieuChi) != 2 {
		t.Errorf("%+v", ds[0])
	}
	if _, _, err := DocDan([]KhoiDan{{Dong: []string{"", "  "}}}); err == nil {
		t.Error("khung trống mà không báo")
	}
	if _, _, err := DocDan([]KhoiDan{{Dong: []string{"Chào các em"}}}); err == nil {
		t.Error("không có câu nào mà không báo")
	}
}

// Ba mẫu Word trong hộp nhập, kể cả khi cả câu bị dồn vào một dòng.
func TestDanBaMauWord(t *testing.T) {
	ds, l := dan(t, `Câu 1: Thiết bị nào là thiết bị vào? A. Màn hình B. Bàn phím C. Loa D. Máy in Đáp án: B
Câu 2: Trái Đất quay quanh Mặt Trời. A. Đúng B. Sai Đáp án: A
Câu 3: Thủ đô của Việt Nam là gì?
Đáp án: Hà Nội
Câu 4: Trong câu này “Đáp án: A” chỉ là chữ thường
Đáp án: 5`)
	if len(ds) != 4 {
		t.Fatalf("%d câu %s", len(ds), l)
	}
	if c := ds[0]; c.Loai != TracNghiem || c.DapAn != "B" || len(c.PhuongAn) != 4 || c.PhuongAn[3].NoiDung != "Máy in" {
		t.Errorf("%+v", c)
	}
	if c := ds[1]; c.Loai != TracNghiem || c.DapAn != "A" || len(c.PhuongAn) != 2 {
		t.Errorf("%+v", c)
	}
	if c := ds[2]; c.Loai != TraLoiNgan || c.DapAn != "Hà Nội" {
		t.Errorf("%+v", c)
	}
}

func TestDanGiuDinhDang(t *testing.T) {
	ds, l := dan(t, "<b>Câu 1.</b> H<sub>2</sub>O &lt; x<sup>2</sup> là <i>gì</i>?<script>alert(1)</script>\nA. một\n<mark>B. hai</mark>\nC. ba\n<b>Câu 2.</b> Chọn\n<u>A</u>. x\nB. y\nCâu 3. Màu\n<c 0070c0>A.</c> x\n<c ff0000>B. y</c>\n<c 0070c0>C.</c> z")
	if len(ds) != 3 || ds[2].DapAn != "B" {
		t.Errorf("%+v", ds)
	}
	if l != "" || ds[0].NoiDung != "H<sub>2</sub>O &lt; x<sup>2</sup> là <i>gì</i>?alert(1)" || ds[0].DapAn != "B" || ds[1].DapAn != "A" {
		t.Errorf("%+v %s", ds, l)
	}
}

func TestDanTuExcel(t *testing.T) {
	bang := func(h ...[]string) []CauHoi {
		ds, gc, err := DocDan([]KhoiDan{{Bang: h}})
		if err != nil || len(gc) > 0 {
			t.Fatal(err, gc)
		}
		for i := range ds {
			ds[i] = GonCau(ds[i])
		}
		if l := KiemTra(ds); l != nil {
			t.Error(l)
		}
		return ds
	}
	ds := bang([]string{"1 + 1 = ?", "1", "2", "3", "4", "B"}, []string{"Nước sôi ở 100°C", "Đúng", "Sai", "A", "", ""}, []string{"Thủ đô nước ta", "Hà Nội", "", "", "", ""}, []string{"3", "2<sup>3</sup> = ?", "6", "8", "B", "0,5"})
	if len(ds) != 4 || ds[0].DapAn != "B" || len(ds[0].PhuongAn) != 4 || len(ds[1].PhuongAn) != 2 || ds[1].DapAn != "A" || ds[2].Loai != TraLoiNgan || ds[2].DapAn != "Hà Nội" || ds[3].NoiDung != "2<sup>3</sup> = ?" || ds[3].Diem != 0.5 || ds[3].So != 4 {
		t.Errorf("%+v", ds)
	}
	// Chép từ file mẫu, có và không có dòng tiêu đề.
	td := []string{"Câu", "Loại", "Nội dung", "A", "B", "C", "D", "Đáp án", "Điểm", "Hình ảnh", "Nhóm", "Đoạn dẫn chung", "Không đảo", "Nộp bài", "Tiêu chí chấm"}
	th := []string{"1", "TH", "Lập bảng điểm", "Nhập dữ liệu", "Tính trung bình", "", "", "Xem mẫu", "2", "", "", "", "", "Excel (.xlsx)", "a) Đủ dữ liệu | 0,5<br>b) Công thức đúng | 1"}
	for _, x := range [][]CauHoi{bang(td, th), bang(th)} {
		if c := x[0]; len(x) != 1 || c.Loai != ThucHanh || len(c.Y) != 2 || c.LoaiTep != "excel" || c.Diem != 1.5 || len(c.TieuChi) != 2 || c.TieuChi[1].Y != 2 || c.DapAn != "Xem mẫu" {
			t.Errorf("%+v", x)
		}
	}
	// Gõ tay các cột bằng dấu |.
	if ds, l := dan(t, "1 + 1 = ? | 1 | 2 | B\nThủ đô nước ta | Hà Nội"); len(ds) != 2 || ds[0].DapAn != "B" || ds[1].DapAn != "Hà Nội" || l != "" {
		t.Errorf("%+v %s", ds, l)
	}
}
