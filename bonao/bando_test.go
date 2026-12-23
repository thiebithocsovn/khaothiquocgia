package bonao

import (
	"slices"
	"strings"
	"testing"
)

// phuLuc1 mô phỏng bảng phân phối chương trình của tổ theo Phụ lục I, Công văn 5512.
var phuLuc1 = [][]string{
	{"STT", "Bài học\n(1)", "Số tiết\n(2)", "Yêu cầu cần đạt\n(3)"},
	{"CHƯƠNG I. SỐ TỰ NHIÊN (12 tiết)", "CHƯƠNG I. SỐ TỰ NHIÊN (12 tiết)", "CHƯƠNG I. SỐ TỰ NHIÊN (12 tiết)", "CHƯƠNG I. SỐ TỰ NHIÊN (12 tiết)"},
	{"1", "Bài 1. Tập hợp", "1", "1. Kiến thức:\n– Nhận biết được tập hợp và phần tử của tập hợp.\n– Sử dụng được cách cho tập hợp.\n2. Năng lực:\n- Năng lực tự chủ, tự học.\n3. Phẩm chất:\n- Chăm chỉ, trung thực."},
	{"2", "Bài 2. Phép cộng, phép trừ", "2", "– Thực hiện được phép cộng, phép trừ\ntrong tập hợp số tự nhiên. – Vận dụng được tính chất của phép cộng để tính nhanh."},
	{"3", "Ôn tập giữa kì", "1", ""},
	{"CHƯƠNG II. SỐ NGUYÊN", "", "", ""},
	{"4", "Bài 3. Tập hợp số nguyên", "3", "– Nhận biết được số nguyên âm.\n– Nhận biết được tập hợp và phần tử của tập hợp."},
	{"5", "Kiểm tra giữa kì I", "2", ""},
}

func TestDocPhuLucMot(t *testing.T) {
	b := &BanDo{Mon: "Toán", Lop: "6"}
	k, err := b.Nap([][][]string{{{"Họ tên", "Nhiệm vụ"}, {"Nguyễn Văn A", "Tổ trưởng"}}, phuLuc1})
	if err != nil {
		t.Fatal(err)
	}
	if len(b.YC) != 5 || k.YCMoi != 5 || len(b.Bai) != 5 {
		t.Fatalf("%d yêu cầu, %d bài, %+v\n%+v", len(b.YC), len(b.Bai), k, b.YC)
	}
	y := b.YC[0]
	if y.Ma != "TOAN6.1.01" || y.Muc != "B" || y.ChuDe != "CHƯƠNG I. SỐ TỰ NHIÊN" || y.Chu != "Nhận biết được tập hợp và phần tử của tập hợp." {
		t.Errorf("%+v", y)
	}
	if y := b.YC[2]; y.Muc != "H" || y.Chu != "Thực hiện được phép cộng, phép trừ trong tập hợp số tự nhiên." {
		t.Errorf("dòng bị ngắt giữa câu không được nối lại: %+v", y)
	}
	if b.YC[3].Muc != "V" || b.YC[4].Ma != "TOAN6.2.01" {
		t.Errorf("%+v", b.YC[3:])
	}
	if x := b.Bai[0]; x.SoTiet != 1 || !slices.Equal(x.YC, []string{"TOAN6.1.01", "TOAN6.1.02"}) || !x.DaNhan {
		t.Errorf("%+v", x)
	}
	// Một yêu cầu dạy ở hai bài thì vẫn là một mã.
	if x := b.Bai[3]; !slices.Contains(x.YC, "TOAN6.1.01") || x.ChuDe != "CHƯƠNG II. SỐ NGUYÊN" {
		t.Errorf("%+v", x)
	}
	if !b.Bai[2].Phu || !b.Bai[4].Phu || b.Bai[1].Phu {
		t.Error("nhận sai tiết ôn tập, kiểm tra")
	}
	for _, y := range b.YC {
		if strings.Contains(y.Chu, "Năng lực") || strings.Contains(y.Chu, "Chăm chỉ") {
			t.Errorf("phần năng lực, phẩm chất lọt vào: %s", y.Chu)
		}
	}
}

func TestNapLaiGiuMaVaMucDaSua(t *testing.T) {
	b := &BanDo{Mon: "Toán", Lop: "6"}
	b.Nap([][][]string{phuLuc1})
	b.YC[1].Muc = "V"
	moi := slices.Clone(phuLuc1)
	moi[2] = []string{"1", "Bài 1. Tập hợp", "2", "– Sử dụng được cách cho tập hợp.\n– Nhận biết được phần tử thuộc tập hợp nào."}
	k, err := b.Nap([][][]string{moi})
	if err != nil {
		t.Fatal(err)
	}
	if k.YCMoi != 1 || k.YCGiu != 5 || k.YCBo != 0 {
		t.Errorf("%+v", k) // “Nhận biết được tập hợp…” còn ở chương II nên không mất
	}
	if y := b.TimYC("TOAN6.1.02"); y == nil || y.Muc != "V" {
		t.Error("mất mức giáo viên đã sửa")
	}
	if y := b.TimYC("TOAN6.1.05"); y == nil || !strings.Contains(y.Chu, "phần tử thuộc") {
		t.Errorf("mã mới phải nối tiếp, không dùng lại mã cũ: %+v", b.YC)
	}
	moi[6] = []string{"4", "Bài 3. Tập hợp số nguyên", "3", "– Nhận biết được số nguyên âm."}
	if k, _ = b.Nap([][][]string{moi}); k.YCBo != 1 || !b.TimYC("TOAN6.1.01").Bo {
		t.Errorf("câu chữ không còn trong file phải được đánh dấu: %+v", k)
	}
}

// Hai file rời: bảng chương trình của Bộ và phân phối chương trình không ghi yêu cầu cần đạt.
func TestHaiFileRoiRoiGoiYNoi(t *testing.T) {
	b := &BanDo{Mon: "Khoa học tự nhiên", Lop: "7"}
	if _, err := b.Nap([][][]string{{
		{"Nội dung", "Yêu cầu cần đạt"},
		{"Nguyên tử. Nguyên tố hoá học", "– Trình bày được mô hình nguyên tử của Rutherford – Bohr.\n– Nêu được khối lượng của một nguyên tử."},
		{"Tốc độ", "– Nêu được ý nghĩa vật lí của tốc độ.\n– Vẽ được đồ thị quãng đường – thời gian cho chuyển động thẳng."},
	}}); err != nil {
		t.Fatal(err)
	}
	if len(b.YC) != 4 || b.YC[0].Chu != "Trình bày được mô hình nguyên tử của Rutherford – Bohr." || b.YC[0].ChuDe != "Nguyên tử. Nguyên tố hoá học" || b.YC[0].Ma != "KHTN7.1.01" {
		t.Fatalf("%+v", b.YC)
	}
	k, err := b.Nap([][][]string{{
		{"Tuần", "Tiết", "Tên bài dạy", "Ghi chú"},
		{"1", "1, 2", "Bài 2: Nguyên tử", ""},
		{"2", "3", "Bài 2: Nguyên tử", ""},
		{"2-3", "4-6", "Bài 8: Tốc độ chuyển động", ""},
		{"4", "7", "Bài 10: Đồ thị quãng đường - thời gian", ""},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(b.YC) != 4 || k.YCBo != 0 || len(b.Bai) != 3 {
		t.Fatalf("%+v %+v", k, b.Bai)
	}
	if x := b.Bai[0]; x.SoTiet != 3 || x.Tuan != [2]int{1, 2} {
		t.Errorf("%+v", x)
	}
	if x := b.Bai[1]; x.SoTiet != 3 || x.Tuan != [2]int{2, 3} {
		t.Errorf("%+v", x)
	}
	if n := b.GoiYNoi(); n == 0 {
		t.Fatal("không gợi ý được nối nào")
	}
	if x := b.Bai[0]; x.DaNhan || !slices.Contains(x.YC, "KHTN7.1.01") || !slices.Contains(x.YC, "KHTN7.1.02") {
		t.Errorf("%+v", x)
	}
	if x := b.Bai[2]; !slices.Contains(x.YC, "KHTN7.2.02") {
		t.Errorf("%+v", x)
	}
}

func TestFileKhongCoBangCanThi(t *testing.T) {
	b := &BanDo{Mon: "Toán", Lop: "6"}
	if _, err := b.Nap([][][]string{{{"Họ tên", "Điểm"}, {"An", "9"}}}); err == nil {
		t.Error("phải báo không thấy cột cần đọc")
	}
}

func TestMucTheoDongTu(t *testing.T) {
	for s, m := range map[string]string{
		"Nhận biết được số nguyên tố.": "B", "Nêu được khái niệm.": "B", "Giải thích được vì sao.": "H", "Tính được giá trị biểu thức.": "H",
		"Giải quyết được những vấn đề thực tiễn gắn với tỉ số.": "V", "Vận dụng được tính chất chia hết.": "V", "Quan sát hình.": "H",
	} {
		if x := string(mucTheoDongTu(s)); x != m {
			t.Errorf("%s: %s, phải là %s", s, x, m)
		}
	}
}

func TestKiemBanDoGuiLen(t *testing.T) {
	b := banDoThu()
	b.YC = append(b.YC, YeuCau{Chu: "Giáo viên thêm tay một yêu cầu", ChuDe: "Số nguyên"}, YeuCau{Ma: `"><script>`, Chu: "Nhận biết được điều khác"})
	b.Bai = append(b.Bai, Bai{Ten: "  Bài   thêm ", Tuan: [2]int{5, 3}, YC: []string{"KHONG.1.01"}})
	if err := b.Kiem(); err != nil {
		t.Fatal(err)
	}
	if n := len(b.YC); b.YC[n-2].Ma != "TOAN6.2.04" || b.YC[n-1].Ma != "TOAN6.3.01" || b.YC[n-1].Muc != "B" {
		t.Errorf("%+v", b.YC[n-2:])
	}
	if x := b.Bai[len(b.Bai)-1]; x.Ten != "Bài thêm" || x.ID == "" || x.Tuan != [2]int{5, 5} || len(x.YC) != 0 {
		t.Errorf("%+v", x)
	}
	b.YC[1].Ma = b.YC[0].Ma
	if b.Kiem() == nil {
		t.Error("nhận hai yêu cầu cùng mã")
	}
}
