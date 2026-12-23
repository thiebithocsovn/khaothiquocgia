package word

import (
	"archive/zip"
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

func TestDocLaiFileMau(t *testing.T) {
	b := Mau()
	if !LaWord(b) || LaWord([]byte("PK")) {
		t.Fatal("nhận dạng file sai")
	}
	ds, gc, err := Doc(b)
	if err != nil || len(gc) > 0 {
		t.Fatal(err, gc)
	}
	if l := KiemTra(ds); l != nil {
		t.Fatal(l)
	}
	muon := []struct {
		l      Loai
		diem   float64
		da, co string
		pa, ph int
	}{
		{TracNghiem, 0.5, "A", "$2x-6=0$", 4, 0}, {TracNghiem, 0.5, "B", "thiết bị vào", 4, 0}, {DungSai, 1, "DDSS", "5 cm", 4, 0},
		{TraLoiNgan, 1, "2,5", `$\dfrac{3}{4}+\dfrac{7}{4}$`, 0, 0}, {GhepNoi, 1, "ABC", "thủ đô", 3, 4},
		{TuLuan, 3, "Đặt ẩn", "b) Thử lại", 0, 0}, {ThucHanh, 3, "Có dữ liệu", "nộp tệp", 0, 0},
	}
	if len(ds) != len(muon) {
		t.Fatalf("%d câu", len(ds))
	}
	for i, m := range muon {
		c := ds[i]
		if c.Loai != m.l || c.Diem != m.diem || !strings.HasPrefix(c.DapAn, m.da) || !strings.Contains(c.NoiDung, m.co) || len(c.PhuongAn) != m.pa || len(c.Phai) != m.ph {
			t.Errorf("câu %d: %+v", i+1, c)
		}
	}
	if s := ds[0].PhuongAn[0].NoiDung + ds[1].PhuongAn[1].NoiDung; s != "$x=3$Bàn phím" {
		t.Errorf("phương án đúng còn dấu vết: %s", s)
	}
	if TongDiem(ds) != 10 {
		t.Error("đề mẫu phải đủ 10 điểm")
	}
}

// dung tạo một file .docx tối thiểu từ phần thân XML.
func dung(than string, them ...[2]string) []byte {
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	x, _ := w.Create("word/document.xml")
	x.Write([]byte(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:m="` + nsToan + `" xmlns:a="a" xmlns:r="r" xmlns:v="v"><w:body>` + than + `</w:body></w:document>`))
	for _, f := range them {
		x, _ := w.Create(f[0])
		x.Write([]byte(f[1]))
	}
	w.Close()
	return z.Bytes()
}

func p(s string) string { return `<w:p><w:r><w:t xml:space="preserve">` + s + `</w:t></w:r></w:p>` }
func pk(kieu, s string) string {
	return `<w:r><w:rPr>` + kieu + `</w:rPr><w:t xml:space="preserve">` + s + `</w:t></w:r>`
}

func docThu(t *testing.T, b []byte) ([]CauHoi, []string) {
	t.Helper()
	ds, gc, err := Doc(b)
	if err != nil {
		t.Fatal(err)
	}
	return ds, gc
}

func TestDapAnTheoCachDanhDau(t *testing.T) {
	do := `<w:color w:val="FF0000"/>`
	ds, gc := docThu(t, dung(
		p("TRƯỜNG THCS A")+p("Câu 1: Hỏi một")+
			`<w:p>`+pk("", "A. a1   ")+pk(do, "B. a2")+pk("", "   C. a3   D. a4")+`</w:p>`+ // màu đỏ cả phương án
			p("Câu 2. Hỏi hai")+p("A. 1")+`<w:p>`+pk(`<w:highlight w:val="yellow"/>`, "B")+pk("", ". 2")+`</w:p>`+p("C. 3")+
			p("Câu 3. Hỏi ba")+p("A. x B. y C. z D. t")+p("Đáp án: D")+
			p("Câu 4. Hỏi bốn")+`<w:p>`+pk(`<w:u w:val="single"/>`, "C. không phải")+`</w:p>`+
			p("Câu 5. Chọn")+`<w:p>`+pk(`<w:b/>`, "A.")+pk("", " một")+`</w:p><w:p>`+pk(`<w:b/><w:u w:val="single"/>`, "B. hai")+`</w:p>`))
	if ds[0].DapAn != "B" || ds[1].DapAn != "B" || ds[2].DapAn != "D" || ds[4].DapAn != "B" {
		t.Errorf("%q %q %q %q", ds[0].DapAn, ds[1].DapAn, ds[2].DapAn, ds[4].DapAn)
	}
	if ds[4].PhuongAn[1].NoiDung != "hai" {
		t.Errorf("đề còn gạch chân ở phương án đúng: %s", ds[4].PhuongAn[1].NoiDung)
	}
	if ds[3].Loai != TuLuan || !strings.Contains(ds[3].NoiDung, "không phải") {
		t.Errorf("dòng chữ C lẻ loi bị nhận thành phương án: %+v", ds[3])
	}
	_ = gc
}

func TestBangDapAnCuoiDe(t *testing.T) {
	o := func(s string) string { return `<w:tc>` + p(s) + `</w:tc>` }
	bang := `<w:tbl><w:tr>` + o("Câu") + o("1") + o("2") + o("3") + `</w:tr><w:tr>` + o("Đ/A") + o("C") + o("A") + o("B") + `</w:tr></w:tbl>`
	cau := func(n string) string { return p("Câu "+n+". Hỏi") + p("A. 1 B. 2 C. 3 D. 4") }
	ds, gc := docThu(t, dung(cau("1")+cau("2")+cau("3")+p("-----HẾT-----")+p("BẢNG ĐÁP ÁN")+bang))
	if s := ds[0].DapAn + ds[1].DapAn + ds[2].DapAn; s != "CAB" || len(gc) > 0 {
		t.Error(s, gc)
	}
	ds, _ = docThu(t, dung(cau("1")+cau("2")+cau("3")+p("ĐÁP ÁN")+p("1.D 2-B 3.A")))
	if s := ds[0].DapAn + ds[1].DapAn + ds[2].DapAn; s != "DBA" {
		t.Error(s)
	}
}

func TestDanhSoTuDong(t *testing.T) {
	so := `<w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
	<w:abstractNum w:abstractNumId="0"><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="Câu %1."/></w:lvl></w:abstractNum>
	<w:abstractNum w:abstractNumId="1"><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="upperLetter"/><w:lvlText w:val="%1."/></w:lvl></w:abstractNum>
	<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>
	<w:num w:numId="2"><w:abstractNumId w:val="1"/></w:num>
	<w:num w:numId="3"><w:abstractNumId w:val="1"/><w:lvlOverride w:ilvl="0"><w:startOverride w:val="1"/></w:lvlOverride></w:num></w:numbering>`
	d := func(id, kieu, s string) string {
		return `<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="` + id + `"/></w:numPr><w:rPr>` + kieu + `</w:rPr></w:pPr><w:r><w:t>` + s + `</w:t></w:r></w:p>`
	}
	ds, gc := docThu(t, dung(d("1", "", "Hỏi một")+d("2", "", "a")+d("2", `<w:color w:val="FF0000"/>`, "b")+d("1", "", "Hỏi hai")+d("3", `<w:u w:val="single"/>`, "c")+d("3", "", "d"), [2]string{"word/numbering.xml", so}))
	if len(ds) != 2 || ds[0].NoiDung != "Hỏi một" || ds[0].DapAn != "B" || ds[1].DapAn != "A" || len(gc) > 0 {
		t.Fatalf("%+v %v", ds, gc)
	}
}

func TestCongThucVaHinh(t *testing.T) {
	r := func(s string) string { return `<m:r><m:t>` + s + `</m:t></m:r>` }
	var h bytes.Buffer
	png.Encode(&h, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	hinh := `<w:p><w:r><w:drawing><a:blip r:embed="h1"/></w:drawing></w:r></w:p>`
	ds, gc := docThu(t, dung(
		`<w:p>`+pk("", "Câu 1. Tính ")+`<m:oMath><m:rad><m:radPr><m:degHide m:val="1"/></m:radPr><m:deg/><m:e><m:sSup><m:e>`+r("x")+`</m:e><m:sup>`+r("2")+`</m:sup></m:sSup></m:e></m:rad>`+r("≤ 5%")+`</m:oMath>`+pk(`<w:vertAlign w:val="superscript"/>`, "mũ")+pk("", " &lt;b&gt;")+`</w:p>`+
			hinh+hinh+p("Đáp số: 5")+
			p("Câu 2. Hệ")+`<w:p><m:oMathPara><m:oMath><m:d><m:dPr><m:begChr m:val="{"/><m:endChr m:val=""/></m:dPr><m:e><m:eqArr><m:e>`+r("x+y=1")+`</m:e><m:e>`+r("x-y=3")+`</m:e></m:eqArr></m:e></m:d></m:oMath></m:oMathPara></w:p>`+p("Đáp án: 2")+
			p("Câu 3. Công thức cũ")+`<w:p><w:r><w:object><v:imagedata r:id="h2"/></w:object></w:r></w:p>`+p("Đáp án: 2"),
		[2]string{"word/_rels/document.xml.rels", `<Relationships><Relationship Id="h1" Target="media/a.png"/><Relationship Id="h2" Target="media/b.wmf"/></Relationships>`},
		[2]string{"word/media/a.png", h.String()}, [2]string{"word/media/b.wmf", "x"}))
	if s := ds[0].NoiDung; s != `Tính $\sqrt{{x}^{2}}≤ 5\%$<sup>mũ</sup> &lt;b&gt;` {
		t.Error(s)
	}
	if !strings.HasPrefix(ds[0].Anh, "data:image/png;base64,") {
		t.Error("mất hình")
	}
	if s := ds[1].NoiDung; s != `Hệ<br>$\left\{\begin{aligned}x+y=1 \\ x-y=3\end{aligned}\right.$` {
		t.Error(s)
	}
	if len(gc) != 1 || !strings.HasPrefix(gc[0], "Câu 3:") {
		t.Error(gc)
	}
}

func TestGhepNoiBangHaiCot(t *testing.T) {
	o := func(s string) string { return `<w:tc>` + p(s) + `</w:tc>` }
	ds, gc := docThu(t, dung(p("PHẦN IV. GHÉP NỐI")+p("Câu 1. Nối cột A với cột B")+
		`<w:tbl><w:tr>`+o("Cột A")+o("Cột B")+`</w:tr><w:tr>`+o("1. CPU")+o("a. Lưu trữ")+`</w:tr><w:tr>`+o("2. Ổ cứng")+o("b. Xử lý")+`</w:tr><w:tr>`+o("")+o("c. In")+`</w:tr></w:tbl>`+p("Đáp án: 1-b, 2-a")))
	if len(gc) > 0 || ds[0].Loai != GhepNoi || ds[0].DapAn != "BA" || len(ds[0].Phai) != 3 || KiemTra(ds) != nil {
		t.Fatalf("%+v %v", ds, gc)
	}
}

func TestFileHongVaDeTrong(t *testing.T) {
	if _, _, err := Doc([]byte("không phải zip")); err != ErrKhongPhaiWord {
		t.Error(err)
	}
	if _, _, err := Doc(dung(p("Chỉ có chữ"))); err == nil {
		t.Error("đề không có câu nào mà không báo")
	}
	if _, _, err := Doc(dung("")); err == nil {
		t.Error("file trống mà không báo")
	}
}
