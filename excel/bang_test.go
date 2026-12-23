package excel

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestDocMoiBang(t *testing.T) {
	f := excelize.NewFile()
	f.SetCellStr("Sheet1", "A1", "Tuần")
	f.SetCellStr("Sheet1", "B1", "Bài học")
	f.SetCellInt("Sheet1", "A2", 1)
	f.SetCellStr("Sheet1", "B2", "Bài 1")
	f.SetCellStr("Sheet1", "B3", "Bài 2")
	f.MergeCell("Sheet1", "A2", "A3")
	f.NewSheet("Trống")
	b, _ := f.WriteToBuffer()
	bs, err := DocMoiBang(bytes.NewReader(b.Bytes()))
	if err != nil || len(bs) != 1 {
		t.Fatal(bs, err)
	}
	if bs[0][2][0] != "1" || bs[0][2][1] != "Bài 2" {
		t.Errorf("ô gộp không được điền xuống: %q", bs[0])
	}
}
