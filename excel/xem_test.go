package excel

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestXemBang(t *testing.T) {
	f := excelize.NewFile()
	f.SetSheetName("Sheet1", "Bảng điểm")
	f.SetSheetRow("Bảng điểm", "A1", &[]any{"BẢNG ĐIỂM"})
	f.MergeCell("Bảng điểm", "A1", "D1")
	f.SetSheetRow("Bảng điểm", "A3", &[]any{"An", 8, 9.5})
	f.SetCellFormula("Bảng điểm", "D3", "AVERAGE(B3:C3)")
	st, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "C00000"}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFFF00"}}, Alignment: &excelize.Alignment{Horizontal: "center"}, Border: []excelize.Border{{Type: "left", Style: 1}}})
	f.SetCellStyle("Bảng điểm", "A1", "A1", st)
	f.SetCellStr("Bảng điểm", "A4", "<img src=x onerror=alert(1)>")
	f.NewSheet("Ẩn")
	f.SetSheetVisible("Ẩn", false)
	f.NewSheet("To")
	f.SetCellInt("To", "A1", 1)
	f.SetCellInt("To", "A500", 1)
	for h := 1; h <= 300; h++ {
		f.SetCellInt("To", "B"+strings.TrimSpace(string(rune('0'+h/100))+string(rune('0'+h/10%10))+string(rune('0'+h%10))), int64(h))
	}
	b, _ := f.WriteToBuffer()
	r, err := XemBang(b.Bytes())
	if err != nil || len(r.Trang) != 2 {
		t.Fatalf("%+v %v", r, err)
	}
	s := r.Trang[0]
	if s.Ten != "Bảng điểm" || len(s.Hang) != 4 || len(s.Gop) != 1 || s.Gop[0] != [4]int{0, 0, 1, 4} || s.Hang[2][3].Chu != "8.75" || s.Hang[2][3].CongThu != "=AVERAGE(B3:C3)" || !s.Hang[2][1].So || s.Hang[2][0].So {
		t.Errorf("%+v", s)
	}
	if k := r.Kieu[s.Hang[0][0].Kieu]; !k.Dam || k.Mau != "#c00000" || k.Nen != "#ffff00" || k.Canh != "center" || !k.Vien {
		t.Errorf("%+v", k)
	}
	if !r.Trang[1].Cat || len(r.Trang[1].Hang) != xemHang {
		t.Error("bảng lớn phải cắt bớt và báo", len(r.Trang[1].Hang))
	}
}

func TestXemBangFileHong(t *testing.T) {
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	x, _ := w.Create("xl/workbook.xml")
	x.Write([]byte("<workbook"))
	w.Close()
	for _, b := range [][]byte{nil, []byte("PK\x03\x04 bảng tính"), z.Bytes()} {
		if r, err := XemBang(b); err == nil && len(r.Trang) > 0 {
			t.Errorf("%+v", r)
		}
	}
}

func TestDocBieuDo(t *testing.T) {
	const x = `<c:chartSpace xmlns:c="c" xmlns:a="a"><c:chart><c:title><c:tx><c:rich><a:p><a:r><a:t>Điểm </a:t></a:r><a:r><a:t>TB</a:t></a:r></a:p></c:rich></c:tx></c:title><c:plotArea>
<c:barChart><c:barDir val="col"/><c:ser><c:idx val="0"/><c:tx><c:strRef><c:f>S!$F$3</c:f><c:strCache><c:ptCount val="1"/><c:pt idx="0"><c:v>TB</c:v></c:pt></c:strCache></c:strRef></c:tx>
<c:cat><c:strRef><c:strCache><c:pt idx="0"><c:v>An</c:v></c:pt><c:pt idx="2"><c:v>Châu</c:v></c:pt></c:strCache></c:strRef></c:cat><c:val><c:numRef><c:numCache><c:formatCode>General</c:formatCode><c:pt idx="0"><c:v>8.5</c:v></c:pt><c:pt idx="2"><c:v>9</c:v></c:pt></c:numCache></c:numRef></c:val></c:ser></c:barChart>
<c:catAx><c:title><c:tx><c:rich><a:p><a:r><a:t>Tên</a:t></a:r></a:p></c:rich></c:tx></c:title></c:catAx></c:plotArea></c:chart></c:chartSpace>`
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	f, _ := w.Create("xl/charts/chart1.xml")
	f.Write([]byte(x))
	w.Close()
	j, _ := json.Marshal(docBieuDo(z.Bytes()))
	if s := string(j); s != `[{"loai":"cot","tieu_de":"Điểm TB","truc_x":"Tên","nhan":["An","","Châu"],"chuoi":[{"ten":"TB","so":[8.5,0,9]}]}]` {
		t.Error(s)
	}
}
