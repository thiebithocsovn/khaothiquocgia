package word

import (
	"encoding/base64"
	"errors"
	"html"
	"regexp"
	"strings"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// KhoiDan là một phần của nội dung dán vào trang soạn: các dòng chữ, hoặc một bảng. Chữ là HTML gọn với các thẻ
// b, i, u, sup, sub, mark (chữ tô nền), <c rrggbb> (màu chữ) và img (hình đã nằm sẵn trong nội dung).
type KhoiDan struct {
	Dong []string   `json:"d,omitempty"`
	Bang [][]string `json:"b,omitempty"`
}

var (
	reTheDan = regexp.MustCompile(`(?i)<(/?)(b|i|u|sup|sub|mark)>|<c ([0-9a-f]{6})>|</c>|<img src="data:image/(?:png|jpeg|gif);base64,([A-Za-z0-9+/=]+)">|<[^>]*>`)
	// Chép từ nơi khác hay bị dồn cả câu vào một dòng: “… D. bốn Đáp án: A”.
	reDaDon = regexp.MustCompile(`(?i)\s(đáp\s*án\s*(?:đúng\s*)?:)`)
	reCot   = regexp.MustCompile(`\t|\|`)
)

func dongTuHTML(s string) (d dong) {
	dem, mau := map[string]int{}, ""
	k := &kieu{}
	doi := func() {
		k = &kieu{dam: dem["b"] > 0, nghieng: dem["i"] > 0, gach: dem["u"] > 0, to: dem["mark"] > 0, mau: strings.ToUpper(mau)}
		if dem["sup"] > 0 {
			k.viTri = 1
		} else if dem["sub"] > 0 {
			k.viTri = -1
		}
	}
	viet := func(x string) {
		for _, r := range html.UnescapeString(x) {
			if r != '\n' && r != '\r' && r != '\ufffc' {
				d = append(d, kyTu{r, k})
			}
		}
	}
	cuoi := 0
	for _, m := range reTheDan.FindAllStringSubmatchIndex(s, -1) {
		viet(s[cuoi:m[0]])
		cuoi = m[1]
		switch {
		case m[4] >= 0:
			dem[strings.ToLower(s[m[4]:m[5]])] += map[bool]int{true: -1, false: 1}[m[3] > m[2]]
			doi()
		case m[6] >= 0:
			mau = s[m[6]:m[7]]
			doi()
		case s[m[0]:m[1]] == "</c>":
			mau = ""
			doi()
		case m[8] >= 0:
			if b, err := base64.StdEncoding.DecodeString(s[m[8]:m[9]]); err == nil {
				d = append(d, kyTu{'\ufffc', &kieu{anh: b}})
			}
		}
	}
	viet(s[cuoi:])
	return
}

// tachDapAn cắt dòng ở chỗ “Đáp án:” đứng giữa dòng, khi dòng đó có câu hỏi hoặc phương án.
func tachDapAn(d dong) []dong {
	s := d.chu()
	m := reDaDon.FindStringSubmatchIndex(s)
	if m == nil || !reCau.MatchString(s) && !reLua.MatchString(s) {
		return []dong{d}
	}
	return []dong{d[:d.viTri(m[0])], d[d.viTri(m[2]):]}
}

// DocDan đọc phần giáo viên dán vào, chép từ Word, Excel hay gõ tay. Các câu còn thiếu vẫn được trả về để xem và sửa.
func DocDan(ks []KhoiDan) (ds []CauHoi, ghiChu []string, err error) {
	var ra []khoi
	var bang [][]string
	coCau, coChu, deuCot := false, false, true
	var tho []string
	for _, k := range ks {
		var x khoi
		for _, s := range k.Dong {
			d := dongTuHTML(s)
			chu := d.chu()
			if strings.TrimSpace(chu) != "" {
				coChu, coCau = true, coCau || reCau.MatchString(chu)
				deuCot = deuCot && reCot.MatchString(s)
				tho = append(tho, s)
			}
			x.d = append(x.d, tachDapAn(d)...)
		}
		for _, h := range k.Bang {
			bang = append(bang, h)
			var o []string
			for _, y := range h {
				for _, z := range strings.Split(y, "<br>") {
					d := dongTuHTML(z)
					x.d = append(x.d, d)
					coCau = coCau || reCau.MatchString(d.chu())
				}
				o = append(o, dongTuHTML(strings.ReplaceAll(y, "<br>", " ")).thuan())
			}
			x.bang = append(x.bang, o)
		}
		ra = append(ra, x)
	}
	switch {
	case !coChu && len(bang) == 0:
		return nil, nil, errors.New("Chưa có nội dung để đọc. Dán câu hỏi vào khung rồi thử lại.")
	case !coChu: // chỉ có bảng: chép từ Excel
		ds, ghiChu = excel.DocBang(bang)
	case !coCau && deuCot && len(bang) == 0: // chữ gõ tay, các cột ngăn bằng tab hoặc dấu |
		for _, s := range tho {
			bang = append(bang, reCot.Split(strings.Trim(strings.TrimSpace(s), "|"), -1))
		}
		ds, ghiChu = excel.DocBang(bang)
	default:
		ds, ghiChu, err = docKhoi(ra)
	}
	return
}
