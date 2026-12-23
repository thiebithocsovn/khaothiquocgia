package excel

import (
	"io"

	"github.com/xuri/excelize/v2"
)

// DocMoiBang lấy mọi trang tính có chữ ra dạng bảng, ô gộp được điền vào mọi ô mà nó phủ.
func DocMoiBang(r io.Reader) ([][][]string, error) {
	f, err := excelize.OpenReader(r, excelize.Options{UnzipSizeLimit: 1 << 30})
	if err != nil {
		return nil, ErrKhongPhaiExcel
	}
	defer f.Close()
	var ds [][][]string
	for _, sh := range f.GetSheetList() {
		hang, err := f.GetRows(sh)
		if err != nil || len(hang) == 0 {
			continue
		}
		gop, _ := f.GetMergeCells(sh)
		for _, g := range gop {
			c1, h1, e1 := excelize.CellNameToCoordinates(g.GetStartAxis())
			c2, h2, e2 := excelize.CellNameToCoordinates(g.GetEndAxis())
			if e1 != nil || e2 != nil || c2 > 200 {
				continue
			}
			for h := h1; h <= h2 && h <= len(hang); h++ {
				for len(hang[h-1]) < c2 {
					hang[h-1] = append(hang[h-1], "")
				}
				for c := c1; c <= c2; c++ {
					hang[h-1][c-1] = g.GetCellValue()
				}
			}
		}
		ds = append(ds, hang)
	}
	return ds, nil
}

// KhongDau đưa chữ về dạng thường, không dấu, chỉ còn chữ và số, để so khớp.
func KhongDau(s string) string { return khongDau(s) }
