package excel

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"

	"github.com/xuri/excelize/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Trang là một sheet để ghi ra file. O nhận chữ hoặc số.
type Trang struct {
	Ten    string
	Dau    []string // các dòng chữ phía trên bảng
	TieuDe []string
	Rong   []float64
	Hang   [][]any
}

// Viet ghi các trang thành một file Excel có tiêu đề cố định và bộ lọc.
func Viet(ds ...Trang) []byte { return viet(nil, ds...) }

func viet(them func(*excelize.File), ds ...Trang) []byte {
	f := excelize.NewFile()
	dam, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1F4E9E"}},
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true}})
	to, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}})
	o, _ := f.NewStyle(&excelize.Style{Alignment: &excelize.Alignment{Vertical: "top", WrapText: true}})
	for i, t := range ds {
		if i == 0 {
			f.SetSheetName("Sheet1", t.Ten)
		} else {
			f.NewSheet(t.Ten)
		}
		h := 1
		for k, d := range t.Dau {
			f.SetCellStr(t.Ten, fmt.Sprintf("A%d", h), d)
			if k == 0 {
				f.SetCellStyle(t.Ten, "A1", "A1", to)
			}
			h++
		}
		if len(t.TieuDe) == 0 {
			continue
		}
		cuoi, _ := excelize.ColumnNumberToName(len(t.TieuDe))
		for j, td := range t.TieuDe {
			c, _ := excelize.ColumnNumberToName(j + 1)
			f.SetCellStr(t.Ten, fmt.Sprintf("%s%d", c, h), td)
			if j < len(t.Rong) {
				f.SetColWidth(t.Ten, c, c, t.Rong[j])
			}
		}
		f.SetCellStyle(t.Ten, fmt.Sprintf("A%d", h), fmt.Sprintf("%s%d", cuoi, h), dam)
		f.SetRowHeight(t.Ten, h, 24)
		for k, r := range t.Hang {
			f.SetSheetRow(t.Ten, fmt.Sprintf("A%d", h+1+k), &r)
		}
		if n := len(t.Hang); n > 0 {
			f.SetCellStyle(t.Ten, fmt.Sprintf("A%d", h+1), fmt.Sprintf("%s%d", cuoi, h+n), o)
			f.AutoFilter(t.Ten, fmt.Sprintf("A%d:%s%d", h, cuoi, h+n), nil)
		}
		f.SetPanes(t.Ten, &excelize.Panes{Freeze: true, YSplit: h, TopLeftCell: fmt.Sprintf("A%d", h+1), ActivePane: "bottomLeft"})
	}
	if them != nil {
		them(f)
	}
	b, err := f.WriteToBuffer()
	if err != nil {
		panic(err)
	}
	return b.Bytes()
}

func MauCauHoi() []byte {
	dan := "Một phòng máy có 40 máy tính, trong đó 10% đang bảo trì. Trong một đợt thi, mỗi máy còn lại phục vụ một học sinh."
	h := [][]any{
		{1, "TN", "Nghiệm của phương trình $2x - 6 = 0$ là", "$x = 3$", "$x = -3$", "$x = 2$", "$x = 6$", "A", 0.75, "", "", "", ""},
		{2, "TN", "Giá trị của biểu thức $\\sqrt{16} + \\sqrt{9}$ là", "5", "7", "12", "25", "B", 0.75, "", "", "", ""},
		{3, "TN", "Cho tam giác $ABC$ vuông tại $A$ như hình vẽ, $AB = 3$ cm, $AC = 4$ cm. Độ dài cạnh $BC$ là", "5 cm", "7 cm", "$\\sqrt{7}$ cm", "25 cm", "A", 0.75, "", "", "", ""},
		{4, "TN", "Đồ thị hàm số $y = 2x^2$ đi qua điểm nào sau đây?", "$(1;\\,2)$", "$(2;\\,1)$", "$(-1;\\,-2)$", "$(0;\\,2)$", "A", 0.75, "", "", "", ""},
		{5, "TN", "Số học sinh nhiều nhất có thể thi trong một đợt là", "36", "30", "40", "4", "A", 0.75, "", "Phòng máy", dan, ""},
		{6, "TN", "Cần ít nhất bao nhiêu đợt để 100 học sinh thi xong?", "2", "3", "4", "5", "B", 0.75, "", "Phòng máy", "", "x"},
		{7, "DS", "Cho phương trình $x^2 - 5x + 6 = 0$.", "Biệt thức $\\Delta = 1$.", "Phương trình có hai nghiệm phân biệt.", "Tổng hai nghiệm bằng $-5$.", "$x = 2$ là một nghiệm.", "Đ,Đ,S,Đ", 1.75, "", "", "", ""},
		{8, "DS", "Cho đường tròn $(O)$ có bán kính 5 cm.", "Đường kính bằng 10 cm.", "Chu vi bằng $10\\pi$ cm.", "Diện tích bằng $10\\pi$ cm².", "Dây lớn nhất dài 5 cm.", "Đ,Đ,S,S", 1.75, "", "", "", ""},
		{9, "TLN", "Tính $\\dfrac{3}{4} + \\dfrac{7}{4}$. Viết kết quả ở dạng số thập phân.", "", "", "", "", "2,5", 1, "", "", "", ""},
		{10, "TLN", "Số nguyên tố chẵn duy nhất là số nào?", "", "", "", "", "2", 1, "", "", "", ""},
	}
	them := [][]any{
		{1, "GN", "Nối mỗi nước với thủ đô của nước đó.", "Việt Nam => Hà Nội", "Lào => Viêng Chăn", "Nhật Bản => Tokyo", "", "Bắc Kinh | Seoul", 1, "", "", "", ""},
		{2, "TL", "Giải bài toán bằng cách lập phương trình. Tìm hai số biết tổng bằng 20 và hiệu bằng 4.", "", "", "", "", "Hai số là 12 và 8", 2, "", "", "", "", "", "Ý 1: Lập đúng hệ phương trình | 1\nÝ 2: Giải ra 12 và 8 | 1"},
		{3, "TH", "Tạo bảng tính tính điểm trung bình của lớp rồi nộp tệp.", "Nhập điểm của năm bạn.", "Tính điểm trung bình bằng hàm AVERAGE.", "", "", "Công thức ở cột E dạng =AVERAGE(B2:D2)", 2, "", "", "", "", "Excel (.xlsx)", "a) Đủ dữ liệu của năm bạn | 0,5\nb) Công thức đúng | 1\nLưu tệp đúng tên | 0,5"},
	}
	return viet(func(f *excelize.File) {
		f.SetRowHeight("Câu hỏi", 4, 96)
		f.AddPictureFromBytes("Câu hỏi", "J4", &excelize.Picture{Extension: ".png", File: hinhTamGiac(), Format: &excelize.GraphicOptions{ScaleX: 0.28, ScaleY: 0.28, OffsetX: 4, OffsetY: 4, AltText: "Tam giác ABC vuông tại A"}})
	}, Trang{
		Ten:    "Câu hỏi",
		TieuDe: []string{"Câu", "Loại", "Nội dung", "A", "B", "C", "D", "Đáp án", "Điểm", "Hình ảnh", "Nhóm", "Đoạn dẫn chung", "Không đảo", "Nộp bài", "Tiêu chí chấm"},
		Rong:   []float64{6, 8, 52, 22, 22, 22, 22, 11, 8, 18, 14, 40, 11, 16, 44},
		Hang:   h,
	}, Trang{
		Ten:    "Ghép nối, tự luận, thực hành",
		Dau:    []string{"Chép các dòng cần dùng sang trang “Câu hỏi”"},
		TieuDe: []string{"Câu", "Loại", "Nội dung", "A", "B", "C", "D", "Đáp án", "Điểm", "Hình ảnh", "Nhóm", "Đoạn dẫn chung", "Không đảo", "Nộp bài", "Tiêu chí chấm"},
		Rong:   []float64{6, 8, 52, 22, 22, 22, 22, 28, 8, 18, 14, 40, 11, 16, 44},
		Hang:   them,
	}, Trang{
		Ten: "Hướng dẫn",
		Dau: []string{"Cách điền",
			"Loại: TN là chọn một phương án; DS là đúng/sai từng ý; TLN là trả lời ngắn; GN là ghép nối; TL là tự luận; TH là thực hành nộp tệp.",
			"Đáp án: TN ghi chữ cái (B). DS ghi lần lượt từng ý (Đ,S,Đ,S). TLN ghi đáp số; nếu chấp nhận nhiều cách viết thì ngăn bằng dấu |.",
			"Ghép nối: mỗi ô A, B, C, D ghi một cặp dạng “vế trái => vế phải”. Cột Đáp án ghi thêm các ý nhiễu của cột phải, ngăn bằng dấu |.",
			"Tự luận, thực hành: cột Đáp án ghi gợi ý đáp án, học sinh không thấy. Giáo viên chấm ở bước Kết quả.",
			"Thực hành: các cột A, B, C, D là các ý a, b, c, d. Cột Nộp bài ghi Word, Excel, PowerPoint, PDF, Hình ảnh, Scratch, Python, Liên kết hoặc Chấm trực tiếp.",
			"Tiêu chí chấm (câu tự luận, thực hành): mỗi dòng trong ô một tiêu chí, điểm đứng sau dấu |, ví dụ: a) Có chữ in đậm | 0,5. Xuống dòng trong ô bằng Alt+Enter. Có tiêu chí thì điểm của câu bằng tổng các tiêu chí.",
			"Công thức: gõ LaTeX giữa hai dấu $, ví dụ $x^2 + 1$. Chữ đậm, nghiêng, gạch chân, chỉ số trên/dưới định dạng ngay trong ô.",
			"Hình ảnh: dán hình vào ô cột Hình ảnh của câu đó. Phương án là hình thì dán vào ô A, B, C, D.",
			"Nhóm: các câu cùng tên nhóm luôn đi liền nhau và dùng chung đoạn dẫn. Chỉ cần ghi đoạn dẫn ở câu đầu nhóm.",
			"Không đảo: ghi x nếu phương án phải giữ nguyên thứ tự (ví dụ “Cả A và B đều đúng”).",
			"Điểm: theo bước 0,25. Để trống thì TN 0,25; DS 1; TLN 0,5; GN 1; TL 1; TH 2. Câu DS bốn ý: đúng 1 ý được 10%, 2 ý 25%, 3 ý 50%, 4 ý 100% điểm của câu.",
		},
	})
}

//go:embed mau-thi-sinh.xlsx
var mauThiSinh []byte

// MauThiSinh là file mẫu danh sách học sinh duy nhất của phần mềm: mọi máy, mọi tài khoản và trang chủ đều đưa ra đúng file này.
// Muốn đổi mẫu thì thay excel/mau-thi-sinh.xlsx, không tạo mẫu ở nơi khác.
func MauThiSinh() []byte { return mauThiSinh }

// DanhSachThu tạo n em có tên giả cho ca thi thử, không phải file mẫu.
// truong: các cặp mã, tên trường để chia đều n em; để trống thì một trường mẫu.
func DanhSachThu(n int, truong ...[2]string) []byte {
	if len(truong) == 0 {
		truong = [][2]string{{"MAU01", "Trường THCS Mẫu"}}
	}
	moiTruong := (n + len(truong) - 1) / len(truong)
	ho := []string{"Nguyễn", "Trần", "Lê", "Phạm", "Hoàng", "Vũ", "Đặng", "Bùi", "Nông", "Triệu"}
	dem := []string{"Văn", "Thị", "Minh", "Thu", "Đức", "Ngọc", "Quang"}
	ten := []string{"An", "Bình", "Chi", "Dũng", "Giang", "Hà", "Khánh", "Linh", "Mai", "Nam", "Phúc", "Quân", "Sơn", "Trang", "Uyên", "Vy"}
	var h [][]any
	for i := 0; i < n; i++ {
		h = append(h, []any{fmt.Sprintf("%06d", i+1), strings.Join([]string{ho[i%len(ho)], dem[(i*3+i/7)%len(dem)], ten[(i*5+i/3)%len(ten)]}, " "),
			fmt.Sprintf("%02d/%02d/2012", i%28+1, i%12+1), fmt.Sprintf("9%c", 'A'+i/15%4), truong[i/moiTruong][0], truong[i/moiTruong][1], fmt.Sprintf("P%02d", i%moiTruong/20+1), "", "", ""})
	}
	return Viet(Trang{
		Ten:    "Thí sinh",
		TieuDe: []string{"SBD", "Họ và tên", "Ngày sinh", "Lớp", "Mã trường", "Tên trường", "Phòng thi", "Mã đề", "Mã riêng", "Ảnh"},
		Rong:   []float64{12, 28, 13, 8, 12, 28, 11, 9, 11, 14}, Hang: h,
	})
}

// hinhTamGiac vẽ hình minh họa cho câu 3 của đề mẫu.
func hinhTamGiac() []byte {
	m := image.NewRGBA(image.Rect(0, 0, 460, 360))
	draw.Draw(m, m.Bounds(), image.White, image.Point{}, draw.Src)
	doan := func(x1, y1, x2, y2, day float64) {
		dx, dy := x2-x1, y2-y1
		for y := 0; y < 360; y++ {
			for x := 0; x < 460; x++ {
				px, py := float64(x)-x1, float64(y)-y1
				k := max(0, min(1, (px*dx+py*dy)/(dx*dx+dy*dy)))
				ex, ey := px-k*dx, py-k*dy
				if d := ex*ex + ey*ey; d < (day+1)*(day+1) {
					a := min(1, max(0, (day+1)*(day+1)-d)/(2*day+1))
					v := uint8(35 + (1-a)*220)
					if c := m.RGBAAt(x, y); v < c.R {
						m.SetRGBA(x, y, color.RGBA{v, v, v, 255})
					}
				}
			}
		}
	}
	doan(60, 60, 60, 300, 2)
	doan(60, 300, 380, 300, 2)
	doan(60, 60, 380, 300, 2)
	doan(60, 274, 86, 274, 1.2)
	doan(86, 274, 86, 300, 1.2)
	if f, err := opentype.Parse(goitalic.TTF); err == nil {
		if chu, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 34, DPI: 72, Hinting: font.HintingFull}); err == nil {
			for _, x := range []struct {
				chu  string
				x, y int
			}{{"A", 26, 332}, {"B", 26, 58}, {"C", 392, 332}} {
				(&font.Drawer{Dst: m, Src: image.NewUniform(color.RGBA{35, 35, 35, 255}), Face: chu, Dot: fixed.P(x.x, x.y)}).DrawString(x.chu)
			}
		}
	}
	var b bytes.Buffer
	png.Encode(&b, m)
	return b.Bytes()
}
