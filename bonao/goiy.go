package bonao

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// Hai việc AI chỉ đề xuất, giáo viên xác nhận: nối bài với yêu cầu cần đạt, và gắn yêu cầu cho câu hỏi có sẵn.

const heNoi = `Bạn là tổ trưởng chuyên môn, nắm rõ Chương trình giáo dục phổ thông 2018. Nhiệm vụ: xếp mỗi yêu cầu cần đạt vào bài học dạy yêu cầu đó.
- Chỉ dùng mã yêu cầu và mã bài có trong danh sách.
- Mỗi yêu cầu xếp vào một bài phù hợp nhất. Không chắc thì bỏ qua yêu cầu đó, đừng đoán.`

const heGan = `Bạn là tổ trưởng chuyên môn, nắm rõ Chương trình giáo dục phổ thông 2018. Nhiệm vụ: cho biết mỗi câu hỏi kiểm tra yêu cầu cần đạt nào, ở mức nào.
- Mức: B là Biết (nhận ra, nhắc lại), H là Hiểu (giải thích, áp dụng trực tiếp), V là Vận dụng (giải quyết tình huống mới, từ hai bước trở lên). Xét theo việc học sinh phải làm trong câu, không theo động từ của yêu cầu.
- Chỉ dùng mã yêu cầu có trong danh sách. Không có yêu cầu nào khớp thì bỏ qua câu đó.`

func (b *BanDo) lietKeYC(ds []*YeuCau) string {
	var s strings.Builder
	for _, y := range ds {
		fmt.Fprintf(&s, "%s | %s | %s\n", y.Ma, y.ChuDe, y.Chu)
	}
	return s.String()
}

const moiLuotNoi = 60

// NoiAI nhờ AI xếp các yêu cầu chưa có bài. Bản đồ được sửa tại chỗ, người gọi tự lưu.
func (n *BoNao) NoiAI(nc context.Context, nguoi string, b *BanDo) (so int, err error) {
	var bai strings.Builder
	for _, x := range b.Bai {
		if !x.Phu {
			fmt.Fprintf(&bai, "%s | %s | %s\n", x.ID, x.ChuDe, x.Ten)
		}
	}
	khuon := doiTuong(map[string]any{"noi": mang(doiTuong(map[string]any{"yc": chuoi(), "bai": chuoi()}))})
	con := b.chuaNoi()
	for i := 0; i < len(con); i += moiLuotNoi {
		phan := con[i:min(len(con), i+moiLuotNoi)]
		var k struct {
			Noi []struct{ YC, Bai string }
		}
		de := fmt.Sprintf("Môn %s, lớp %s.\n\nCác bài (mã | chủ đề | tên):\n%s\nCác yêu cầu cần đạt cần xếp (mã | chủ đề | nguyên văn):\n%s", b.Mon, b.Lop, bai.String(), b.lietKeYC(phan))
		if err := n.goiAI(nc, nguoi, YeuCauAI{Viec: "noi", HeThong: heNoi, Nguoi: de, Khuon: khuon, ToiDa: 12000}, &k); err != nil {
			return so, err
		}
		for _, x := range k.Noi {
			y := b.timBai(x.Bai)
			if y == nil || y.Phu || slices.Contains(y.YC, x.YC) || !slices.ContainsFunc(phan, func(z *YeuCau) bool { return z.Ma == x.YC }) {
				continue
			}
			y.YC, y.DaNhan = append(y.YC, x.YC), false
			so++
		}
	}
	return so, nil
}

// GanAI đề xuất yêu cầu cần đạt và mức độ cho các câu của một đề. Trả về mã câu -> phần gắn.
func (n *BoNao) GanAI(nc context.Context, nguoi string, b *BanDo, cau []CauHoi) (map[string][]GanYC, error) {
	var ds []*YeuCau
	for i := range b.YC {
		if !b.YC[i].Bo {
			ds = append(ds, &b.YC[i])
		}
	}
	khuon := doiTuong(map[string]any{"gan": mang(doiTuong(map[string]any{"so": map[string]any{"type": "integer"}, "yc": chuoi(), "muc": map[string]any{"type": "string", "enum": []string{"B", "H", "V"}}}))})
	ra := map[string][]GanYC{}
	const moiLuot = 30
	for i := 0; i < len(cau); i += moiLuot {
		phan := cau[i:min(len(cau), i+moiLuot)]
		var s strings.Builder
		for _, c := range phan {
			fmt.Fprintf(&s, "Câu %d: %s\n", c.So, catChu(chuCauHoi(c), 700))
		}
		var k struct {
			Gan []struct {
				So  int
				YC  string
				Muc Muc
			}
		}
		de := fmt.Sprintf("Môn %s, lớp %s.\n\nCác yêu cầu cần đạt (mã | chủ đề | nguyên văn):\n%s\nCác câu hỏi:\n%s", b.Mon, b.Lop, b.lietKeYC(ds), s.String())
		if err := n.goiAI(nc, nguoi, YeuCauAI{Viec: "gan", HeThong: heGan, Nguoi: de, Khuon: khuon, ToiDa: 12000}, &k); err != nil {
			return ra, err
		}
		for _, g := range k.Gan {
			j := slices.IndexFunc(phan, func(c CauHoi) bool { return c.So == g.So })
			if j < 0 || b.TimYC(g.YC) == nil || !g.Muc.HopLe() {
				continue
			}
			ra[phan[j].ID] = []GanYC{{YC: g.YC, Muc: g.Muc}}
		}
	}
	return ra, nil
}

// ---- File mẫu và bản đồ thử ----

// Câu chữ dưới đây chỉ để minh họa cách điền, không phải nguyên văn văn bản của Bộ.
var hangMau = []struct {
	tuan, bai string
	tiet      int
	chuDe, yc string
}{
	{"1", "Bài 1. Tập hợp", 2, "Số tự nhiên", "– Nhận biết được một phần tử thuộc hay không thuộc một tập hợp.\n– Viết được một tập hợp theo hai cách."},
	{"1-2", "Bài 2. Các phép tính với số tự nhiên", 4, "Số tự nhiên", "– Thực hiện được phép cộng, trừ, nhân, chia số tự nhiên.\n– Vận dụng được tính chất phép tính để tính nhanh và giải bài toán thực tế."},
	{"3", "Bài 3. Lũy thừa với số mũ tự nhiên", 3, "Số tự nhiên", "– Nhận biết được cơ số và số mũ của một lũy thừa.\n– Tính được giá trị biểu thức có lũy thừa theo đúng thứ tự phép tính."},
	{"4", "Bài 4. Dấu hiệu chia hết", 3, "Tính chia hết", "– Nhận biết được số chia hết cho 2, 3, 5, 9.\n– Giải thích được vì sao một tổng chia hết hay không chia hết cho một số."},
	{"5", "Bài 5. Số nguyên tố", 2, "Tính chia hết", "– Nhận biết được số nguyên tố và hợp số.\n– Phân tích được một số ra thừa số nguyên tố."},
	{"5-6", "Bài 6. Ước chung lớn nhất, bội chung nhỏ nhất", 4, "Tính chia hết", "– Tìm được ước chung lớn nhất, bội chung nhỏ nhất của hai hoặc ba số.\n– Vận dụng được ước chung, bội chung để giải quyết bài toán chia nhóm, xếp hàng."},
	{"7", "Bài 7. Số nguyên âm", 2, "Số nguyên", "– Nhận biết được số nguyên âm trong tình huống thực tế.\n– So sánh được hai số nguyên."},
	{"7-8", "Bài 8. Cộng, trừ số nguyên", 4, "Số nguyên", "– Thực hiện được phép cộng, trừ hai số nguyên.\n– Vận dụng được phép cộng, trừ số nguyên để tính nhiệt độ, độ cao, lỗ lãi."},
	{"9", "Ôn tập và kiểm tra giữa kỳ", 4, "", ""},
}

// MauExcel là file mẫu để giáo viên điền chương trình.
func MauExcel() []byte {
	var h [][]any
	for _, x := range hangMau {
		h = append(h, []any{x.tuan, x.bai, x.tiet, x.chuDe, x.yc})
	}
	return excel.Viet(excel.Trang{Ten: "Chương trình", TieuDe: []string{"Tuần", "Bài học", "Số tiết", "Chủ đề", "Yêu cầu cần đạt"}, Rong: []float64{9, 40, 9, 24, 80}, Hang: h},
		excel.Trang{Ten: "Hướng dẫn", Dau: []string{"Cách điền",
			"Mỗi dòng một bài. Câu chữ trong file mẫu chỉ để minh họa: hãy thay bằng nguyên văn trong chương trình môn học.",
			"Yêu cầu cần đạt: mỗi yêu cầu một dòng, bắt đầu bằng dấu gạch. Xuống dòng trong ô bằng Alt+Enter.",
			"Tuần ghi 3 hoặc 3-4. Chưa có tuần hay chủ đề thì để trống được.",
			"Không bắt buộc dùng file mẫu: phần mềm đọc thẳng file Word, Excel của tổ, miễn là bảng có cột “Yêu cầu cần đạt”, hoặc “Bài học” kèm “Số tiết”.",
			"Có thể chọn cùng lúc hai file: chương trình môn học và phân phối chương trình.",
		}})
}

// BanDoMau dựng một bản đồ thử từ chính file mẫu.
func BanDoMau() *BanDo {
	b := &BanDo{Mon: "Toán", Lop: "6", Ten: "Dữ liệu mẫu để thử, không phải nguyên văn chương trình"}
	bs, err := excel.DocMoiBang(bytes.NewReader(MauExcel()))
	if err == nil {
		_, err = b.Nap(bs)
	}
	if err != nil {
		panic(err)
	}
	return b
}
