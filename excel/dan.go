package excel

import (
	"html"
	"regexp"
	"strings"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

var (
	reThe  = regexp.MustCompile(`<[^>]*>`)
	reSTT  = regexp.MustCompile(`(?i)^(?:câu\s*)?\d{1,3}\s*[.:)]?$`)
	reMot  = regexp.MustCompile(`^[A-Ha-h]$`)
	reDiem = regexp.MustCompile(`^\d+(?:[.,]\d+)?$`)
	// Thứ tự cột của file mẫu, dùng khi chép các dòng mà không chép dòng tiêu đề.
	cotMau = []string{"loai", "noi dung", "a", "b", "c", "d", "dap an", "diem", "hinh", "nhom", "dan", "khong dao", "nop", "tieu chi"}
)

// DocBang đọc các dòng chép từ Excel. Mỗi ô là HTML đã làm sạch. Có dòng tiêu đề của file mẫu thì theo tiêu đề;
// không có thì theo thứ tự: câu hỏi, các phương án, đáp án đúng.
func DocBang(o [][]string) (ds []CauHoi, loi []string) {
	var hang, oSach [][]string
	for _, h := range o {
		var chu, sach []string
		co := false
		for _, x := range h {
			x = LamSach(x)
			t := strings.TrimSpace(html.UnescapeString(reThe.ReplaceAllString(strings.ReplaceAll(x, "<br>", "\n"), "")))
			chu, sach, co = append(chu, t), append(sach, x), co || t != ""
		}
		if co {
			hang, oSach = append(hang, chu), append(oSach, sach)
		}
	}
	for i := 0; i < len(hang) && i < 5; i++ {
		cot := map[string]int{}
		for j, x := range hang[i] {
			if k, co := cotCauHoi[khongDau(x)]; co {
				if _, trung := cot[k]; !trung {
					cot[k] = j
				}
			}
		}
		if _, co := cot["noi dung"]; co && len(cot) >= 2 {
			b := &bang{hang: hang, o2: oSach, cot: cot, dau: i}
			return b.docCau()
		}
	}
	for i := range hang {
		b := &bang{hang: hang[i : i+1], o2: oSach[i : i+1], cot: cotTheoViTri(hang[i]), dau: -1}
		c, l := b.docCau()
		for _, x := range c {
			x.So = len(ds) + 1
			ds = append(ds, x)
		}
		loi = append(loi, l...)
	}
	return
}

func cotTheoViTri(h []string) map[string]int {
	n := len(h)
	for n > 0 && h[n-1] == "" {
		n--
	}
	dau := 0
	if n > 2 && reSTT.MatchString(h[0]) {
		dau = 1
	}
	cot := map[string]int{}
	if n-dau > 2 {
		if l := docLoai(h[dau], "", 0); h[dau] != "" && !reSTT.MatchString(h[dau]) && strings.Contains(" TN DS TLN GN TL TH ", " "+string(l)+" ") {
			for i, k := range cotMau {
				if dau+i < n {
					cot[k] = dau + i
				}
			}
			return cot
		}
	}
	cot["noi dung"] = dau
	if n-dau > 3 && reDiem.MatchString(h[n-1]) && reMot.MatchString(h[n-2]) { // cột cuối là điểm
		n--
		cot["diem"] = n
	}
	if n-dau > 1 {
		cot["dap an"] = n - 1
	}
	for i, k := range []string{"a", "b", "c", "d", "e", "f"} {
		if dau+1+i < n-1 {
			cot[k] = dau + 1 + i
		}
	}
	return cot
}
