package word

import (
	"reflect"
	"testing"
)

func o(kieu string, doan ...string) string {
	s := "<w:tc><w:tcPr>" + kieu + "</w:tcPr>"
	for _, d := range doan {
		s += p(d)
	}
	return s + "</w:tc>"
}

func TestDocBangGiuXuongDongVaOGop(t *testing.T) {
	b := dung(p("PHÂN PHỐI CHƯƠNG TRÌNH") +
		`<w:tbl><w:tr>` + o("", "Tuần") + o("", "Bài học") + o("", "Yêu cầu cần đạt") + `</w:tr>` +
		`<w:tr>` + o(`<w:gridSpan w:val="3"/>`, "Chương I") + `</w:tr>` +
		`<w:tr>` + o(`<w:vMerge w:val="restart"/>`, "1") + o("", "Bài 1. Tập hợp") + o("", "– Nhận biết được tập hợp.", "– Sử dụng được kí hiệu.") + `</w:tr>` +
		`<w:tr>` + o(`<w:vMerge/>`) + o("", "Bài 2") + o("", "Đọc được số") + `</w:tr></w:tbl>`)
	bs, err := DocBang(b)
	if err != nil || len(bs) != 1 {
		t.Fatal(bs, err)
	}
	muon := [][]string{
		{"Tuần", "Bài học", "Yêu cầu cần đạt"},
		{"Chương I", "Chương I", "Chương I"},
		{"1", "Bài 1. Tập hợp", "– Nhận biết được tập hợp.\n– Sử dụng được kí hiệu."},
		{"1", "Bài 2", "Đọc được số"},
	}
	if !reflect.DeepEqual(bs[0], muon) {
		t.Errorf("%q", bs[0])
	}
	if _, err := DocBang([]byte("không phải word")); err == nil {
		t.Error("nhận cả file hỏng")
	}
}

func TestVietVanBanDocLaiDuoc(t *testing.T) {
	b := Viet(VanBan{Ngang: true, Doan: []Doan{
		{Chu: "MA TRẬN & ĐẶC TẢ", Dam: true, Giua: true},
		{Bang: &Bang{Rong: []int{1000, 3000, 3000}, Hang: [][]O{
			{{Chu: "TT", Doc: 2}, {Chu: "Mức độ", Ngang: 2}},
			{{Chu: "Biết"}, {Chu: "Hiểu <1"}},
			{{Chu: "1"}, {Chu: "2\n(0,5 điểm)"}, {Chu: ""}},
		}}},
	}})
	if x := Viet(VanBan{Doan: []Doan{{Chu: "Một"}, {Chu: "Hai", SangTrang: true}}}); !LaWord(x) || len(x) <= len(Viet(VanBan{Doan: []Doan{{Chu: "Một"}, {Chu: "Hai"}}})) {
		t.Error("không có dấu sang trang")
	}
	if !LaWord(b) {
		t.Fatal("không phải file Word")
	}
	bs, err := DocBang(b)
	if err != nil || len(bs) != 1 {
		t.Fatal(bs, err)
	}
	muon := [][]string{{"TT", "Mức độ", "Mức độ"}, {"TT", "Biết", "Hiểu <1"}, {"1", "2\n(0,5 điểm)", ""}}
	if !reflect.DeepEqual(bs[0], muon) {
		t.Errorf("%q", bs[0])
	}
}
