package noidung

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestDocTieuChi(t *testing.T) {
	for vao, m := range map[string]struct {
		y    int
		ten  string
		diem float64
		co   bool
	}{
		"a) Có chữ in đậm | 0,5":              {1, "Có chữ in đậm", 0.5, true},
		"b. Chèn được hình ảnh | 1 điểm":      {2, "Chèn được hình ảnh", 1, true},
		"- Căn giữa tiêu đề (0,5 điểm)":       {0, "Căn giữa tiêu đề", 0.5, true},
		"• Căn giữa tiêu đề (0.25)":           {0, "Căn giữa tiêu đề", 0.25, true},
		"Đổi màu chữ: 0,5đ":                   {0, "Đổi màu chữ", 0.5, true},
		"Đổi màu chữ: 0,5":                    {0, "Đổi màu chữ", 0.5, true},
		"Có dữ liệu – 1,25 điểm.":             {0, "Có dữ liệu", 1.25, true},
		"Có bảng\t0,75":                       {0, "Có bảng", 0.75, true},
		"Ý 1: Lập đúng phương trình | 1":      {0, "Ý 1: Lập đúng phương trình", 1, true},
		"2. Trình bày sạch | 0,25":            {0, "Trình bày sạch", 0.25, true},
		"Gõ đúng nội dung: HỘI KHỎE 2026 | 1": {0, "Gõ đúng nội dung: HỘI KHỎE 2026", 1, true},
		"Gõ đúng số 5":                        {0, "Gõ đúng số 5", 0, false},
		"Lưu tệp đúng tên |":                  {0, "Lưu tệp đúng tên |", 0, false},
		"Bảng có 3 cột | 0,5":                 {0, "Bảng có 3 cột", 0.5, true},
	} {
		got, co := DocTieuChi(vao)
		if got != (TieuChi{m.y, m.ten, m.diem}) || co != m.co {
			t.Errorf("%q: %+v %v", vao, got, co)
		}
	}
}

func TestTachHuongDan(t *testing.T) {
	gon := func(ds []TieuChi) (s string) {
		for _, t := range ds {
			s += fmt.Sprintf("%s=%v|", t.Ten, t.Diem)
		}
		return
	}
	for _, x := range []struct {
		s    string
		diem float64
		chac bool
		ra   string
	}{
		{"Đặt ẩn và điều kiện 0,5. Lập phương trình 1. Giải đúng 55 km/h và 45 km/h 1. Thử lại 0,5.", 3, true, "Đặt ẩn và điều kiện=0.5|Lập phương trình=1|Giải đúng 55 km/h và 45 km/h=1|Thử lại=0.5|"},
		{"Lập hệ 1. Giải ra 12 và 8: 1.", 2, true, "Lập hệ=1|Giải ra 12 và 8=1|"},
		{"Ý 1: Không chia sẻ (0,5 điểm)\nÝ 2: Đặt dài (0,5 điểm)", 1, true, "Ý 1: Không chia sẻ=0.5|Ý 2: Đặt dài=0.5|"},
		{"- Mở bài | 0,5\n- Thân bài | 2", 1, false, "Mở bài=0.5|Thân bài=2|"}, // câu không ghi điểm: lấy theo các ý
		{"- Mở bài | 0,5\n- Thân bài | 2", 3, true, ""},                        // cộng lại lệch điểm của câu: để nguyên
		{"Lập hệ 1. Giải ra 12 và 8.", 2, true, ""},
		{"Đủ ý được 1 điểm", 1, true, ""},
		{"Có dữ liệu 1. Trình bày đẹp", 1, true, ""},
		{"", 1, true, ""},
	} {
		if got := gon(TachHuongDan(x.s, x.diem, x.chac)); got != x.ra {
			t.Errorf("%q: %s", x.s, got)
		}
	}
}

func TestTuLuanGiuChuY(t *testing.T) {
	c := GonCau(CauHoi{So: 1, Loai: TuLuan, NoiDung: "x", TieuChi: []TieuChi{{Y: 1, Ten: "Vẽ hình", Diem: 0.5}, {Ten: "Ý 2: Chứng minh", Diem: 1}}})
	if c.TieuChi[0].Ten != "a) Vẽ hình" || c.TieuChi[0].Y != 0 || c.Diem != 1.5 {
		t.Errorf("%+v", c)
	}
	c.Tach = c.TieuChi
	if d := GonCau(c); d.TieuChi[0].Ten != "a) Vẽ hình" || d.Tach != nil {
		t.Error("lưu lần nữa bị lặp chữ", d.TieuChi[0].Ten)
	}
}

func TestDocNopBai(t *testing.T) {
	for vao, m := range map[string][2]string{
		"Word (.docx)": {NopTep, "word"}, "tệp Excel": {NopTep, "excel"}, "bài trình chiếu": {NopTep, "powerpoint"}, "file .pptx hoặc liên kết": {NopTep, "powerpoint"},
		"hình chụp màn hình": {NopTep, "anh"}, "PDF": {NopTep, "pdf"}, "Scratch .sb3": {NopTep, "scratch"}, "Video .mp4": {NopTep, "video"}, "tệp hoặc liên kết": {NopTep, ""},
		"liên kết (URL)": {NopLienKet, ""}, "Link Google Drive": {NopLienKet, ""}, "Giáo viên chấm trực tiếp tại lớp": {NopTrucTiep, ""},
	} {
		if n, l, ok := DocNopBai(vao); n != m[0] || l != m[1] || !ok {
			t.Errorf("%q: %s %s %v", vao, n, l, ok)
		}
	}
	if _, _, ok := DocNopBai("cho cô Lan"); ok {
		t.Error("nhận bừa cách nộp")
	}
}

func TestCacLienKet(t *testing.T) {
	s := "bai.docx\nhttps://drive.google.com/a?b=1\njavascript:alert(1)\nhttp://localhost/x\nhttps://drive.google.com/a?b=1\n https://a.vn \nhttps://a.vn/\"onerror=\nhttps://ngan-hang.vn@xau.com/\nftp://a.vn"
	if ds := CacLienKet(s); !slices.Equal(ds, []string{"https://drive.google.com/a?b=1", "https://a.vn"}) {
		t.Error(ds)
	}
	if ds := CacLienKet(strings.Repeat("https://a.vn/1\nhttps://a.vn/2\nhttps://a.vn/3\n", 1) + "https://b.vn\nhttps://c.vn\nhttps://d.vn"); len(ds) != SoLienKet {
		t.Error(ds)
	}
}

func cauTH() CauHoi {
	return CauHoi{So: 1, Loai: ThucHanh, NoiDung: "Soạn thông báo", Y: []LuaChon{{NoiDung: "Gõ <i onclick=x>nội dung</i>"}, {NoiDung: "Chèn hình"}}, Nop: NopTep, LoaiTep: "word", DapAn: "Xem mẫu", Diem: 99,
		TieuChi: []TieuChi{{1, " Gõ  đúng ", 1}, {2, "Có hình", 0.5}, {7, "Lưu đúng tên", 0.25}}}
}

func TestGonCauThucHanh(t *testing.T) {
	c := GonCau(cauTH())
	if c.Diem != 1.75 || c.Y[0].NoiDung != "Gõ <i>nội dung</i>" || c.TieuChi[0].Ten != "Gõ đúng" || c.TieuChi[2].Y != 0 || c.LoaiTep != "word" {
		t.Fatalf("%+v", c)
	}
	if l := KiemTra([]CauHoi{c}); l != nil {
		t.Fatal(l)
	}
	c.Nop = NopLienKet
	if c = GonCau(c); c.LoaiTep != "" {
		t.Error("nộp liên kết mà còn loại tệp")
	}
	c.Loai = TuLuan
	if c = GonCau(c); c.Y != nil || c.Nop != "" || len(c.TieuChi) != 3 || c.TieuChi[0].Y != 0 {
		t.Errorf("%+v", c)
	}
	c.Loai, c.DapAn = TraLoiNgan, "5"
	if c = GonCau(c); c.TieuChi != nil {
		t.Error("câu trả lời ngắn giữ tiêu chí")
	}
	// Câu từ bản 3.6 đi qua nguyên vẹn, và ghi ra không có trường mới.
	cu := CauHoi{So: 1, Loai: ThucHanh, NoiDung: "Vẽ hình", DapAn: "Đúng 1", Diem: 2}
	j, _ := json.Marshal(GonCau(cu))
	if s := string(j); s != `{"so":1,"loai":"TH","nd":"Vẽ hình","dap_an":"Đúng 1","diem":2}` {
		t.Error(s)
	}
}

func TestLoiTieuChiBaoRo(t *testing.T) {
	c := cauTH()
	c.TieuChi = []TieuChi{{0, "", 1}, {0, "Thiếu điểm", 0}, {0, "Lẻ", 0.3}}
	c.Y = append(c.Y, LuaChon{})
	l := strings.Join(KiemTra([]CauHoi{GonCau(c)}), "\n")
	for _, x := range []string{"tiêu chí 1 chưa có nội dung", "“Thiếu điểm” chưa có điểm", "“Lẻ” phải theo bước", "ý c) chưa có nội dung"} {
		if !strings.Contains(l, x) {
			t.Errorf("thiếu %q trong %s", x, l)
		}
	}
}

func TestDeHocSinhKhongLoTieuChi(t *testing.T) {
	de, da := TronDe([]CauHoi{GonCau(cauTH())}, "101", rand.New(rand.NewPCG(1, 2)))
	j, _ := json.Marshal(de)
	if s := string(j); strings.Contains(s, "tieu_chi") || strings.Contains(s, "Gõ đúng") || strings.Contains(s, "Xem mẫu") || !strings.Contains(s, "Chèn hình") || !strings.Contains(s, `"loai_tep":"word"`) {
		t.Error(s)
	}
	if len(da.Cau[0].TieuChi) != 3 || da.Cau[0].Nop != NopTep {
		t.Errorf("%+v", da.Cau[0])
	}
}

func TestChamTrucTiepKhongTuNhanKhong(t *testing.T) {
	da := DapAnDe{Cau: []DapAnCau{{So: 1, Loai: ThucHanh, Nop: NopTrucTiep, Diem: 2}, {So: 2, Loai: ThucHanh, Nop: NopTep, Diem: 1}}}
	if k := ChamDu(da, nil, nil, CaiDat{}); !slices.Equal(k.ChoCham, []int{1}) {
		t.Errorf("%+v", k)
	}
	if k := ChamDu(da, nil, map[int]float64{1: 1.5}, CaiDat{}); k.Tho != 1.5 || len(k.ChoCham) != 0 {
		t.Errorf("%+v", k)
	}
}

// Trang học sinh và khung soạn ghi lại danh sách loại tệp: hai nơi phải giống nhau.
func TestLoaiTepKhopGiaoDien(t *testing.T) {
	b, err := os.ReadFile("../web/tinh/chung.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range CacLoaiTep {
		if x := l.Ma + ": ['" + l.Ten + "', '" + strings.Join(l.Duoi, ",") + "']"; !strings.Contains(string(b), x) {
			t.Errorf("chung.js thiếu %s", x)
		}
	}
}
