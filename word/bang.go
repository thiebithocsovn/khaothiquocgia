package word

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// DocBang lấy mọi bảng trong file Word ra dạng chữ. Khác với phần đọc câu hỏi: ô gộp được điền vào mọi hàng, cột mà nó phủ,
// và các đoạn trong một ô vẫn cách nhau bằng dấu xuống dòng. Phân phối chương trình hay gộp ô như vậy.
func DocBang(b []byte) ([][][]string, error) {
	t, than, err := moFile(b)
	if err != nil {
		return nil, err
	}
	var ds [][][]string
	than.quet(func(n *nut) bool {
		if n.ten != "tbl" {
			return true
		}
		ds = append(ds, t.docBangDay(n))
		return false
	})
	return ds, nil
}

func (t *taiLieu) docBangDay(b *nut) (r [][]string) {
	var hang func(n *nut)
	hang = func(n *nut) {
		for _, h := range n.con {
			if h.ten == "sdt" || h.ten == "sdtContent" || h.ten == "ins" {
				hang(h)
				continue
			}
			if h.ten != "tr" {
				continue
			}
			var o []string
			for _, c := range h.con {
				if c.ten != "tc" {
					continue
				}
				var s []string
				for _, k := range t.docKhoi(c) {
					for _, d := range k.d {
						if x := d.thuan(); x != "" {
							s = append(s, x)
						}
					}
				}
				chu, tt := strings.Join(s, "\n"), c.mot("tcPr")
				if v := tt.mot("vMerge"); v != nil && v.tt["val"] != "restart" && len(r) > 0 && len(o) < len(r[len(r)-1]) {
					chu = r[len(r)-1][len(o)]
				}
				so, _ := strconv.Atoi(tt.mot("gridSpan").val())
				for range max(1, min(so, 60)) {
					o = append(o, chu)
				}
			}
			r = append(r, o)
		}
	}
	hang(b)
	return
}

// ---- Viết văn bản có bảng ----

// O là một ô của bảng. Ngang, Doc là số cột, số hàng mà ô chiếm; hàng sau không phải ghi lại ô đã bị chiếm.
type O struct {
	Chu        string // xuống dòng là đoạn mới
	Dam, Giua  bool
	Ngang, Doc int
}

type Bang struct {
	Rong []int // bề rộng từng cột, đơn vị 1/20 điểm
	Hang [][]O
	Dau  int // số hàng đầu lặp lại ở mỗi trang
}

type Doan struct {
	Chu       string
	Dam, Giua bool
	SangTrang bool // bắt đầu một trang mới
	Bang      *Bang
}

type VanBan struct {
	Ngang bool // khổ A4 nằm ngang
	Doan  []Doan
}

// Viet tạo một file .docx.
func Viet(v VanBan) []byte {
	var b strings.Builder
	doan := func(s string, dam, giua bool, cach int) {
		fmt.Fprintf(&b, `<w:p><w:pPr><w:spacing w:after="%d"/>`, cach)
		if giua {
			b.WriteString(`<w:jc w:val="center"/>`)
		}
		b.WriteString(`</w:pPr><w:r><w:rPr>`)
		if dam {
			b.WriteString(`<w:b/>`)
		}
		b.WriteString(`</w:rPr><w:t xml:space="preserve">`)
		xml.EscapeText(&b, []byte(s))
		b.WriteString(`</w:t></w:r></w:p>`)
	}
	for _, d := range v.Doan {
		if d.SangTrang {
			b.WriteString(`<w:p><w:pPr><w:spacing w:after="0"/></w:pPr><w:r><w:br w:type="page"/></w:r></w:p>`)
		}
		if d.Bang == nil {
			doan(d.Chu, d.Dam, d.Giua, 80)
			continue
		}
		g := d.Bang
		b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="0" w:type="auto"/><w:tblBorders>`)
		for _, c := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
			b.WriteString(`<w:` + c + ` w:val="single" w:sz="4" w:space="0" w:color="000000"/>`)
		}
		b.WriteString(`</w:tblBorders><w:tblLayout w:type="fixed"/><w:tblCellMar><w:left w:w="30" w:type="dxa"/><w:right w:w="30" w:type="dxa"/></w:tblCellMar></w:tblPr><w:tblGrid>`)
		for _, r := range g.Rong {
			fmt.Fprintf(&b, `<w:gridCol w:w="%d"/>`, r)
		}
		b.WriteString(`</w:tblGrid>`)
		type giu struct{ con, ngang int }
		dang := map[int]giu{} // cột đầu của ô gộp dọc còn kéo xuống
		for i, h := range g.Hang {
			b.WriteString(`<w:tr><w:trPr><w:cantSplit/>`)
			if i < g.Dau {
				b.WriteString(`<w:tblHeader/>`)
			}
			b.WriteString(`</w:trPr>`)
			cot := 0
			o := func(x O, gop string) {
				n, rong := max(1, x.Ngang), 0
				for j := cot; j < cot+n && j < len(g.Rong); j++ {
					rong += g.Rong[j]
				}
				fmt.Fprintf(&b, `<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`, rong)
				if n > 1 {
					fmt.Fprintf(&b, `<w:gridSpan w:val="%d"/>`, n)
				}
				b.WriteString(gop + `<w:vAlign w:val="center"/></w:tcPr>`)
				for _, s := range strings.Split(x.Chu, "\n") {
					doan(s, x.Dam, x.Giua, 0)
				}
				b.WriteString(`</w:tc>`)
				cot += n
			}
			keo := func() {
				for {
					k, co := dang[cot]
					if !co {
						return
					}
					c := cot
					o(O{Ngang: k.ngang}, `<w:vMerge/>`)
					if k.con--; k.con == 0 {
						delete(dang, c)
					} else {
						dang[c] = k
					}
				}
			}
			for _, x := range h {
				keo()
				gop, c := "", cot
				if x.Doc > 1 {
					gop = `<w:vMerge w:val="restart"/>`
				}
				o(x, gop)
				if x.Doc > 1 {
					dang[c] = giu{x.Doc - 1, max(1, x.Ngang)}
				}
			}
			keo()
			b.WriteString(`</w:tr>`)
		}
		b.WriteString(`</w:tbl>`)
		doan("", false, false, 80)
	}
	kho := `<w:pgSz w:w="11906" w:h="16838"/>`
	if v.Ngang {
		kho = `<w:pgSz w:w="16838" w:h="11906" w:orient="landscape"/>`
	}
	return dongDocx(b.String()+`<w:sectPr>`+kho+`<w:pgMar w:top="850" w:right="850" w:bottom="850" w:left="850" w:header="450" w:footer="450" w:gutter="0"/></w:sectPr>`, 24)
}

func dongDocx(than string, coChu int) []byte {
	const dau = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	const ns = `http://schemas.openxmlformats.org/wordprocessingml/2006/main`
	const qh = `http://schemas.openxmlformats.org/officeDocument/2006/relationships`
	const goi = `http://schemas.openxmlformats.org/package/2006/`
	const loai = `application/vnd.openxmlformats-officedocument.wordprocessingml.`
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	for _, f := range [][2]string{
		{"[Content_Types].xml", `<Types xmlns="` + goi + `content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="` + loai + `document.main+xml"/><Override PartName="/word/styles.xml" ContentType="` + loai + `styles+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="` + goi + `relationships"><Relationship Id="rId1" Type="` + qh + `/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/_rels/document.xml.rels", `<Relationships xmlns="` + goi + `relationships"><Relationship Id="rId1" Type="` + qh + `/styles" Target="styles.xml"/></Relationships>`},
		{"word/styles.xml", fmt.Sprintf(`<w:styles xmlns:w="%s"><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Times New Roman" w:hAnsi="Times New Roman" w:cs="Times New Roman" w:eastAsia="Times New Roman"/><w:sz w:val="%d"/><w:szCs w:val="%d"/><w:lang w:val="vi-VN"/></w:rPr></w:rPrDefault></w:docDefaults><w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style></w:styles>`, ns, coChu, coChu)},
		{"word/document.xml", `<w:document xmlns:w="` + ns + `"><w:body>` + than + `</w:body></w:document>`},
	} {
		x, _ := w.Create(f[0])
		x.Write([]byte(dau + f[1]))
	}
	w.Close()
	return z.Bytes()
}
