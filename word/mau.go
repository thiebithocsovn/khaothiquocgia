package word

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"strings"
)

// Mau tạo file Word mẫu có đủ sáu loại câu. Đọc lại chính file này phải ra đề không lỗi.
func Mau() []byte {
	var b strings.Builder
	esc := func(s string) string {
		var x bytes.Buffer
		xml.EscapeText(&x, []byte(s))
		return x.String()
	}
	r := func(s, kieu string) string {
		return `<w:r><w:rPr>` + kieu + `</w:rPr><w:t xml:space="preserve">` + esc(s) + `</w:t></w:r>`
	}
	// Trong mẫu: _chữ_ là gạch chân, *chữ* là đậm, ⟦…⟧ là công thức viết sẵn dạng OMML.
	p := func(kieu, s string) {
		b.WriteString(`<w:p><w:pPr>` + kieu + `</w:pPr>`)
		for s != "" {
			i := strings.IndexAny(s, "_*⟦")
			if i < 0 {
				b.WriteString(r(s, ""))
				break
			}
			if i > 0 {
				b.WriteString(r(s[:i], ""))
				s = s[i:]
			}
			mo, dong := s[:1], s[:1]
			if strings.HasPrefix(s, "⟦") {
				mo, dong = "⟦", "⟧"
			}
			j := strings.Index(s[len(mo):], dong)
			x := s[len(mo) : len(mo)+j]
			switch mo {
			case "_":
				b.WriteString(r(x, `<w:b/><w:u w:val="single"/>`))
			case "*":
				b.WriteString(r(x, `<w:b/>`))
			default:
				b.WriteString(`<m:oMath>` + x + `</m:oMath>`)
			}
			s = s[len(mo)+j+len(dong):]
		}
		b.WriteString(`</w:p>`)
	}
	mr := func(s string) string {
		return `<m:r><w:rPr><w:rFonts w:ascii="Cambria Math" w:hAnsi="Cambria Math"/></w:rPr><m:t>` + s + `</m:t></m:r>`
	}
	phanSo := func(a, c string) string {
		return `<m:f><m:num>` + mr(a) + `</m:num><m:den>` + mr(c) + `</m:den></m:f>`
	}
	const giua, tieu = `<w:jc w:val="center"/>`, `<w:spacing w:before="240" w:after="80"/><w:keepNext/>`
	p(giua, "*MẪU SOẠN ĐỀ THI TRONG WORD*")
	p("", "Mỗi câu bắt đầu bằng “Câu” và số câu. Phương án đúng: gạch chân chữ cái A, B, C, D, hoặc thêm dòng Đáp án.")
	p("", "Điểm của câu ghi trong ngoặc ngay sau số câu. Công thức gõ bằng Equation (Alt và dấu =), hoặc LaTeX giữa hai dấu $.")
	p("", "Câu thực hành, tự luận: ghi mỗi tiêu chí chấm một dòng, điểm đứng sau dấu |. Điểm của câu bằng tổng các tiêu chí.")
	p("", "Hình dán thẳng vào câu. Xóa các dòng hướng dẫn này hay để lại đều được.")
	p(tieu, "*PHẦN I. Câu trắc nghiệm nhiều phương án lựa chọn*")
	p("", "*Câu 1* (0,5 điểm). Nghiệm của phương trình ⟦"+mr("2x-6=0")+"⟧ là")
	p("", "_A_. ⟦"+mr("x=3")+"⟧\tB. ⟦"+mr("x=-3")+"⟧\tC. ⟦"+mr("x=2")+"⟧\tD. ⟦"+mr("x=6")+"⟧")
	p("", "*Câu 2* (0,5 điểm). Thiết bị nào sau đây là thiết bị vào?")
	p("", "A. Màn hình")
	p("", "_B_. Bàn phím")
	p("", "C. Loa")
	p("", "D. Máy in")
	p(tieu, "*PHẦN II. Câu trắc nghiệm đúng sai*")
	p("", "*Câu 1* (1 điểm). Cho đường tròn tâm O bán kính 5 cm.")
	p("", "a) Đường kính bằng 10 cm.")
	p("", "b) Chu vi bằng ⟦"+mr("10π")+"⟧ cm.")
	p("", "c) Diện tích bằng ⟦"+mr("10π")+"⟧ cm².")
	p("", "d) Dây lớn nhất dài 5 cm.")
	p("", "Đáp án: Đ, Đ, S, S")
	p(tieu, "*PHẦN III. Câu trắc nghiệm trả lời ngắn*")
	p("", "*Câu 1* (1 điểm). Tính ⟦"+phanSo("3", "4")+mr("+")+phanSo("7", "4")+"⟧. Viết kết quả ở dạng số thập phân.")
	p("", "Đáp án: 2,5")
	p(tieu, "*PHẦN IV. Câu ghép nối*")
	p("", "*Câu 1* (1 điểm). Nối mỗi nước với thủ đô của nước đó.")
	p("", "1. Việt Nam => Hà Nội")
	p("", "2. Lào => Viêng Chăn")
	p("", "3. Nhật Bản => Tokyo")
	p("", "=> Bắc Kinh")
	p(tieu, "*PHẦN V. Tự luận*")
	p("", "*Câu 1* (3 điểm). Giải bài toán bằng cách lập phương trình.")
	p("", "a) Hai xe khởi hành cùng lúc từ A và B cách nhau 200 km, đi ngược chiều và gặp nhau sau 2 giờ. Tìm vận tốc mỗi xe, biết xe đi từ A nhanh hơn xe đi từ B 10 km/h.")
	p("", "b) Thử lại kết quả.")
	p("", "Các ý chấm:")
	p("", "Ý 1: Đặt ẩn và điều kiện | 0,5")
	p("", "Ý 2: Lập được phương trình | 1")
	p("", "Ý 3: Giải đúng 55 km/h và 45 km/h | 1")
	p("", "Ý 4: Thử lại kết quả | 0,5")
	p("", "Gợi ý đáp án: Đặt ẩn x (km/h) là vận tốc xe đi từ B, ta có 2(x + x + 10) = 200, suy ra x = 45.")
	p(tieu, "*PHẦN VI. Thực hành*")
	p("", "*Câu 1* (3 điểm). Tạo bảng tính tính điểm trung bình của lớp, lưu tệp với tên của em rồi nộp tệp.")
	p("", "a) Nhập họ tên và điểm ba môn của năm bạn.")
	p("", "b) Tính điểm trung bình bằng hàm AVERAGE.")
	p("", "Nộp bài: Excel (.xlsx)")
	p("", "Tiêu chí chấm:")
	p("", "a) Đủ dữ liệu của năm bạn | 1")
	p("", "b) Công thức AVERAGE đúng | 1,5")
	p("", "Trình bày rõ, lưu tệp đúng tên | 0,5")
	p("", "Gợi ý đáp án: Có dữ liệu ở A2:D6, công thức ở cột E dạng =AVERAGE(B2:D2).")

	var z bytes.Buffer
	w := zip.NewWriter(&z)
	for _, f := range [][2]string{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/></Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/_rels/document.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`},
		{"word/styles.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Times New Roman" w:hAnsi="Times New Roman" w:cs="Times New Roman"/><w:sz w:val="26"/><w:lang w:val="vi-VN"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="60" w:line="276" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults></w:styles>`},
		{"word/document.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:m="` + nsToan + `"><w:body>` + b.String() + `<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1417" w:header="567" w:footer="567" w:gutter="0"/></w:sectPr></w:body></w:document>`},
	} {
		x, _ := w.Create(f[0])
		x.Write([]byte(f[1]))
	}
	w.Close()
	return z.Bytes()
}
