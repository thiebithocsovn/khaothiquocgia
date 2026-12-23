package bonao

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// Lời nhắc và khuôn trả lời của từng vai.

const luatBieuThuc = `Cách viết biểu thức để máy tính lại (chỉ dùng đúng những thứ này, không dùng LaTeX):
- Số: 3, 2.5 (dấu chấm thập phân). Hằng: pi, e. Biến duy nhất: x.
- Phép: + - * / % ^ và ngoặc tròn. So sánh: == != < <= > >=. Nối: && || !
- Hàm: sqrt(a) canbac(a,n) abs(a) ucln(a,b) bcnn(a,b) giaithua(n) C(n,k) A(n,k) sin cos tan (radian; độ thì viết sin(do(30))) ln log exp floor ceil round(a,n) min max nguyento(n)`

const heSoan = `Bạn là giáo viên Việt Nam ra đề kiểm tra theo Chương trình giáo dục phổ thông 2018. Mỗi lần bạn soạn đúng một câu hỏi cho một ô của bản đặc tả.

Nội dung
- Câu hỏi phải kiểm tra đúng yêu cầu cần đạt được giao, không kiểm tra điều khác. Chỉ dùng kiến thức của các bài đã học được liệt kê.
- Đúng mức độ được giao. Biết: nhận ra, nhắc lại điều đã học. Hiểu: giải thích, so sánh, áp dụng trực tiếp trong tình huống quen thuộc. Vận dụng: giải quyết vấn đề trong tình huống mới hoặc thực tiễn, cần từ hai bước trở lên.
- Đề đủ dữ kiện và chỉ có một cách hiểu. Số liệu thực tế phải hợp lý. Ngữ cảnh gần gũi với học sinh Việt Nam, không nêu tên người thật, thương hiệu hay chuyện gây tranh cãi.
- Tự giải câu của mình từ đầu trước khi ghi đáp án.

Trình bày
- Tiếng Việt chuẩn chính tả, câu ngắn. Viết bằng chữ thường; công thức đặt giữa hai dấu $ theo LaTeX, ví dụ $\dfrac{3}{4}$. Số thập phân dùng dấu phẩy: $2,5$.
- Không nhắc tới hình vẽ, bảng, đồ thị vì không kèm được hình. Cần thì tả đủ bằng lời.
- Không nhắc tới sách giáo khoa, số trang, mã hay chữ “yêu cầu cần đạt”.
- Phần nội dung không ghi số câu, không ghi “A.”, “a)” ở đầu phương án hay ý.
- Lời giải ngắn gọn, đủ bước để giáo viên soát. Không gọi phương án bằng chữ cái, vì phương án sẽ bị đảo.

Từng dạng câu
- Nhiều lựa chọn: đúng 4 phương án, một phương án đúng. Ba phương án sai phải là kết quả của lỗi học sinh hay mắc, dài ngắn và cách viết tương đương phương án đúng. Không dùng “tất cả đều đúng”, “không có đáp án đúng”.
- Đúng sai: một đoạn dẫn chung và đúng 4 ý, mỗi ý là một khẳng định trọn vẹn, đúng sai rõ ràng, không ý nào phụ thuộc đáp án của ý khác. Có cả ý đúng và ý sai. Mỗi ý bám yêu cầu và mức độ riêng đã giao.
- Trả lời ngắn: đáp án là một số hoặc cụm từ rất ngắn gõ được bằng bàn phím. Nếu phải làm tròn thì nói rõ làm tròn tới đâu; nếu có đơn vị thì nói rõ tính theo đơn vị nào, đáp án chỉ ghi số.
- Tự luận: ghi lời giải mẫu ở dap_an, đáp số cuối cùng (nếu là một con số) ở dap_so, và các tiêu chí chấm có điểm theo bước 0,25, cộng lại đúng bằng điểm của câu.

Phần kiem_tinh để máy tự tính lại đáp án
- cach là "tinh": bieu_thuc tính ra đúng giá trị của đáp án, viết lại từ dữ kiện của đề chứ không chép đáp số.
- cach là "dieu_kien": bieu_thuc là mệnh đề theo x mà chỉ đáp án đúng thỏa mãn, ví dụ nghiệm của phương trình: 2*x - 6 == 0.
- cach là "khong": câu lý thuyết không tính được; bieu_thuc để trống, gia_tri để mảng rỗng.
- Câu nhiều lựa chọn mà cach khác "khong" thì gia_tri ghi giá trị số của cả 4 phương án theo đúng thứ tự. Các dạng khác để mảng rỗng.
- Câu đúng sai: kiem của mỗi ý là mệnh đề máy tính được giá trị đúng sai, ví dụ "ucln(12,18) == 6"; không tính được thì để trống.
` + luatBieuThuc

const heGiai = `Bạn là giáo viên phản biện đề kiểm tra phổ thông Việt Nam. Bạn chỉ được xem đề, không được xem đáp án. Hãy tự giải cẩn thận từ đầu rồi soát xem đề có chỗ nào sai.

- dap_an: nhiều lựa chọn thì ghi một chữ cái; ghi "khong" nếu không phương án nào đúng, "nhieu" nếu có từ hai phương án cùng đúng. Đúng sai thì ghi đủ các ý theo thứ tự, Đ là đúng, S là sai, ví dụ "D,S,S,D". Trả lời ngắn thì ghi đúng số hoặc cụm từ cần gõ. Tự luận thì ghi đáp số cuối cùng nếu là một con số, không thì để trống.
- van_de: nêu ngắn gọn nếu đề thiếu dữ kiện, hiểu được nhiều cách, sai kiến thức, số liệu vô lý hoặc sai chính tả. Đề ổn thì để trống. Không khen, không góp ý về độ khó.
- chac: true nếu bạn chắc chắn về đáp án và đề không có lỗi làm đổi đáp án.`

func chuoi() map[string]any { return map[string]any{"type": "string"} }
func mang(x any) map[string]any {
	return map[string]any{"type": "array", "items": x}
}
func doiTuong(k map[string]any) map[string]any {
	ten := make([]string, 0, len(k))
	for t := range k {
		ten = append(ten, t)
	}
	slices.Sort(ten)
	return map[string]any{"type": "object", "properties": k, "required": ten, "additionalProperties": false}
}

func khuonSoan(l Loai) map[string]any {
	k := map[string]any{"noi_dung": chuoi(), "loi_giai": chuoi()}
	kiem := doiTuong(map[string]any{"cach": map[string]any{"type": "string", "enum": []string{"tinh", "dieu_kien", "khong"}}, "bieu_thuc": chuoi(), "gia_tri": mang(chuoi())})
	switch l {
	case TracNghiem:
		k["phuong_an"], k["dap_an"], k["kiem_tinh"] = mang(chuoi()), map[string]any{"type": "string", "enum": []string{"A", "B", "C", "D"}}, kiem
	case DungSai:
		k["y"] = mang(doiTuong(map[string]any{"noi_dung": chuoi(), "dung": map[string]any{"type": "boolean"}, "kiem": chuoi()}))
	case TraLoiNgan:
		k["dap_an"], k["kiem_tinh"] = chuoi(), kiem
	case TuLuan:
		k["dap_an"], k["dap_so"], k["kiem_tinh"] = chuoi(), chuoi(), kiem
		k["tieu_chi"] = mang(doiTuong(map[string]any{"ten": chuoi(), "diem": map[string]any{"type": "number"}}))
	}
	return doiTuong(k)
}

func khuonGiai() map[string]any {
	return doiTuong(map[string]any{"dap_an": chuoi(), "chac": map[string]any{"type": "boolean"}, "van_de": chuoi()})
}

var tenLoai = map[Loai]string{TracNghiem: "nhiều lựa chọn (4 phương án, 1 đúng)", DungSai: "đúng sai (4 ý)", TraLoiNgan: "trả lời ngắn", TuLuan: "tự luận"}

// deBai mô tả một ô đặc tả cho người soạn. mau là các câu giáo viên đã duyệt, tranh là các câu đã có.
func (b *BanDo) deBai(o O, mau []CauKho, tranh []string) string {
	var s strings.Builder
	fmt.Fprintf(&s, "Môn %s, lớp %s.\nDạng câu: %s. Điểm: %s.\n", b.Mon, b.Lop, tenLoai[o.Loai], soViet(o.Diem))
	yc := func(ma string, m Muc) string {
		y := b.TimYC(ma)
		if y == nil {
			return ""
		}
		return fmt.Sprintf("“%s” (mức %s)", y.Chu, TenMuc[m])
	}
	if len(o.Y) > 0 {
		s.WriteString("Yêu cầu cần đạt của từng ý:\n")
		for i, y := range o.Y {
			fmt.Fprintf(&s, "- Ý %c): %s\n", 'a'+i, yc(y.YC, y.Muc))
		}
	} else {
		fmt.Fprintf(&s, "Yêu cầu cần đạt: %s\n", yc(o.YC, o.Muc))
	}
	if y := b.TimYC(o.YC); y != nil && y.ChuDe != "" {
		fmt.Fprintf(&s, "Chủ đề: %s\n", y.ChuDe)
	}
	if x := b.timBai(o.Bai); x != nil {
		var hoc []string
		for _, z := range b.Bai {
			if !z.Phu {
				hoc = append(hoc, z.Ten)
			}
			if z.ID == x.ID {
				break
			}
		}
		if n := len(hoc); n > 40 {
			hoc = hoc[n-40:]
		}
		fmt.Fprintf(&s, "Bài đang kiểm tra: %s\nCác bài đã học tới lúc đó: %s\n", x.Ten, strings.Join(hoc, "; "))
	}
	if len(mau) > 0 {
		s.WriteString("\nCâu giáo viên đã duyệt, dùng làm mẫu về giọng văn và độ khó, không chép lại:\n")
		for _, c := range mau {
			fmt.Fprintf(&s, "- %s\n", catChu(chuCauHoi(c.Cau), 400))
		}
	}
	if len(tranh) > 0 {
		s.WriteString("\nĐã có các câu sau, hãy soạn câu khác hẳn về tình huống và số liệu:\n")
		for _, c := range tranh {
			fmt.Fprintf(&s, "- %s\n", catChu(c, 160))
		}
	}
	return s.String()
}

func phanHoi(truoc BanThao, loi []string) string {
	b, _ := json.Marshal(truoc)
	return fmt.Sprintf("\nBản trước của bạn:\n%s\n\nBộ kiểm định trả lại vì:\n- %s\n\nSửa hết các lỗi trên. Nếu ý tưởng của câu đã hỏng thì soạn câu mới.", b, strings.Join(loi, "\n- "))
}

// deCho viết đề cho người giải mù. thuTu là thứ tự phương án sau khi đảo; người giải không biết phương án nào vốn đứng đầu.
func deCho(o O, b BanThao, thuTu []int) string {
	var s strings.Builder
	fmt.Fprintf(&s, "Dạng câu: %s.\n\n%s\n", tenLoai[o.Loai], b.NoiDung)
	switch o.Loai {
	case TracNghiem:
		for i, j := range thuTu {
			fmt.Fprintf(&s, "%c. %s\n", 'A'+i, b.PhuongAn[j])
		}
	case DungSai:
		for i, y := range b.Y {
			fmt.Fprintf(&s, "%c) %s\n", 'a'+i, y.NoiDung)
		}
	}
	return s.String()
}

// ---- Cách dùng không cần khóa: chép lời nhắc sang một trợ lý AI bất kỳ, rồi dán câu trả lời về ----

const mauTra = `Mỗi phần tử có "o" là số ô, và các trường theo dạng câu:
- Nhiều lựa chọn: {"o":1,"noi_dung":"","phuong_an":["","","",""],"dap_an":"A","loi_giai":"","kiem_tinh":{"cach":"tinh","bieu_thuc":"","gia_tri":["","","",""]}}
- Đúng sai: {"o":1,"noi_dung":"","y":[{"noi_dung":"","dung":true,"kiem":""},{"noi_dung":"","dung":false,"kiem":""},{"noi_dung":"","dung":true,"kiem":""},{"noi_dung":"","dung":false,"kiem":""}],"loi_giai":""}
- Trả lời ngắn: {"o":1,"noi_dung":"","dap_an":"","loi_giai":"","kiem_tinh":{"cach":"tinh","bieu_thuc":"","gia_tri":[]}}
- Tự luận: {"o":1,"noi_dung":"","dap_an":"","dap_so":"","tieu_chi":[{"ten":"","diem":0.5}],"loi_giai":"","kiem_tinh":{"cach":"khong","bieu_thuc":"","gia_tri":[]}}
Trong JSON, mỗi dấu \ của LaTeX viết thành \\.`

type thaoDan struct {
	O int `json:"o"`
	BanThao
}

type giaiDan struct {
	O int `json:"o"`
	GiaiMu
}

var reLenhToan = regexp.MustCompile(`^(?:frac|dfrac|tfrac|times|text|textbf|theta|tan|tau|to|top|triangle|tilde|beta|bar|binom|begin|big|Big|boxed|bot|bullet|ne|neq|neg|notin|nu|nabla|not|ni|nmid|nparallel|right|rightarrow|rho|rangle|rceil|rfloor|rm|forall|flat)(?:[^a-zA-Z]|$)`)

// suaGach chữa JSON do trợ lý AI viết tay: “\frac” phải là “\\frac”, nhưng “\n” xuống dòng thì giữ.
func suaGach(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		c := s[i+1]
		switch {
		case c == '\\' || c == '"' || c == '/':
			b.WriteByte('\\')
			b.WriteByte(c)
			i++
			continue
		case c == 'u' && regexp.MustCompile(`^[0-9a-fA-F]{4}`).MatchString(s[i+2:]):
		case strings.IndexByte("bfnrt", c) >= 0 && !reLenhToan.MatchString(s[i+1:]):
		default:
			b.WriteByte('\\')
		}
		b.WriteByte('\\')
	}
	return b.String()
}

// docMang tìm mảng JSON trong phần người dùng dán vào, bỏ qua lời chào và dấu ```.
func docMang[T any](s string) (ds []T, err error) {
	loi := errors.New("không thấy kết quả dạng JSON trong phần vừa dán. Chép trọn câu trả lời của trợ lý AI, từ dấu [ đến dấu ]")
	i, j := strings.Index(s, "["), strings.LastIndex(s, "]")
	if i < 0 || j < i {
		return nil, loi
	}
	for _, x := range []string{suaGach(s[i : j+1]), s[i : j+1]} {
		ds = nil
		if json.Unmarshal([]byte(x), &ds) == nil && len(ds) > 0 {
			return ds, nil
		}
	}
	return nil, loi
}
