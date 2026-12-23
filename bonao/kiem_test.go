package bonao

import (
	"slices"
	"strings"
	"testing"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

var (
	oTN  = O{ID: 1, Loai: TracNghiem, Diem: 0.25, Muc: Biet, YC: "TOAN6.1.01"}
	oDS  = O{ID: 2, Loai: DungSai, Diem: 1, Muc: Hieu, YC: "TOAN6.1.02", Y: []OY{{"TOAN6.1.01", Biet, "b1"}, {"TOAN6.1.01", Biet, "b1"}, {"TOAN6.1.02", Hieu, "b1"}, {"TOAN6.1.02", Hieu, "b1"}}}
	oTLN = O{ID: 3, Loai: TraLoiNgan, Diem: 0.5, Muc: Hieu, YC: "TOAN6.1.02"}
	oTL  = O{ID: 4, Loai: TuLuan, Diem: 1, Muc: VanDung, YC: "TOAN6.1.03"}
)

func thaoTN() BanThao {
	return BanThao{NoiDung: "Kết quả của phép tính $2^3 + 4$ là", PhuongAn: []string{"$10$", "$12$", "$9$", "$24$"}, DapAn: "B", LoiGiai: "$2^3 + 4 = 8 + 4 = 12$.",
		Kiem: KiemTinh{Cach: "tinh", BieuThuc: "2^3+4", GiaTri: []string{"10", "12", "9", "24"}}}
}

func TestCauTotQuaMoiLop(t *testing.T) {
	b := thaoTN()
	if l := KiemHinhThuc(oTN, b); l.KQ != Dat {
		t.Error(l)
	}
	if l := KiemTinhLai(oTN, b); l.KQ != Dat {
		t.Error(l)
	}
	if l := KiemTrung(b, []string{"Số nguyên tố chẵn duy nhất là số nào?"}); l.KQ != Dat {
		t.Error(l)
	}
	if l := SoGiaiMu(oTN, b, GiaiMu{DapAn: "B", Chac: true}); l.KQ != Dat {
		t.Error(l)
	}
	c := b.ThanhCau(oTN)
	if len(KiemTra([]CauHoi{c})) != 0 || c.DapAn != "B" || c.Diem != 0.25 || !slices.Equal(c.Gan, []GanYC{{YC: "TOAN6.1.01", Muc: Biet}}) {
		t.Errorf("%+v", c)
	}
}

func TestHinhThucBatLoi(t *testing.T) {
	for ten, sua := range map[string]func(b *BanThao){
		"thiếu phương án":     func(b *BanThao) { b.PhuongAn = b.PhuongAn[:3] },
		"hai phương án trùng": func(b *BanThao) { b.PhuongAn[0] = "$ 12 $" },
		"đáp án ngoài A-D":    func(b *BanThao) { b.DapAn = "E" },
		"tất cả đều đúng":     func(b *BanThao) { b.PhuongAn[3] = "Tất cả các phương án trên" },
		"đáp án dài hơn hẳn": func(b *BanThao) {
			b.PhuongAn[1] = "$12$, vì phải tính lũy thừa trước rồi mới cộng với bốn theo đúng thứ tự"
		},
		"công thức thiếu dấu $": func(b *BanThao) { b.NoiDung = "Kết quả của $2^3 + 4 là" },
		"nhắc hình không có":    func(b *BanThao) { b.NoiDung = "Quan sát hình vẽ bên, kết quả là" },
		"nhắc trang sách":       func(b *BanThao) { b.NoiDung = "Theo SGK trang 12, kết quả là gì?" },
		"nội dung trống":        func(b *BanThao) { b.NoiDung = " " },
		"lộ mã yêu cầu cần đạt": func(b *BanThao) { b.NoiDung = "(TOAN6.1.01) Kết quả của phép tính $2+2$ là" },
	} {
		b := thaoTN()
		sua(&b)
		if l := KiemHinhThuc(oTN, b); l.KQ != Hong || len(l.ChiTiet) == 0 {
			t.Errorf("%s: %+v", ten, l)
		}
	}
	// Phương án chỉ khác dấu âm không phải là trùng.
	b := thaoTN()
	b.PhuongAn = []string{"$-12$", "$12$", "$\\dfrac{1}{12}$", "$-\\dfrac{1}{12}$"}
	if l := KiemHinhThuc(oTN, b); l.KQ != Dat {
		t.Error(l)
	}
}

func TestTinhLaiBatSaiDapAn(t *testing.T) {
	for ten, x := range map[string]struct {
		o   O
		sua func(b *BanThao)
		kq  string
	}{
		"chọn sai chữ":             {oTN, func(b *BanThao) { b.DapAn = "A" }, Hong},
		"hai phương án cùng đúng":  {oTN, func(b *BanThao) { b.PhuongAn[3], b.Kiem.GiaTri[3] = "$\\dfrac{24}{2}$", "24/2" }, Hong},
		"không phương án nào đúng": {oTN, func(b *BanThao) { b.Kiem.BieuThuc = "2^3+5" }, Hong},
		"giá trị khác chữ hiện ra": {oTN, func(b *BanThao) { b.PhuongAn[1] = "$13$" }, Hong},
		"biểu thức gõ hỏng":        {oTN, func(b *BanThao) { b.Kiem.BieuThuc = "2^^3" }, Canh},
		"thiếu giá trị phương án":  {oTN, func(b *BanThao) { b.Kiem.GiaTri = nil }, Canh},
		"câu lý thuyết":            {oTN, func(b *BanThao) { b.Kiem = KiemTinh{Cach: "khong"} }, BoQua},
		"nghiệm phương trình đúng": {oTN, func(b *BanThao) { b.Kiem = KiemTinh{Cach: "dieu_kien", BieuThuc: "x - 2 == 10", GiaTri: b.Kiem.GiaTri} }, Dat},
		"nghiệm phương trình thừa": {oTN, func(b *BanThao) { b.Kiem = KiemTinh{Cach: "dieu_kien", BieuThuc: "x > 9", GiaTri: b.Kiem.GiaTri} }, Hong},
		"trả lời ngắn đúng":        {oTLN, func(b *BanThao) { b.DapAn, b.Kiem = "2,5", KiemTinh{Cach: "tinh", BieuThuc: "3/4+7/4"} }, Dat},
		"trả lời ngắn sai":         {oTLN, func(b *BanThao) { b.DapAn, b.Kiem = "2,4", KiemTinh{Cach: "tinh", BieuThuc: "3/4+7/4"} }, Hong},
		"trả lời ngắn thử nghiệm":  {oTLN, func(b *BanThao) { b.DapAn, b.Kiem = "-3", KiemTinh{Cach: "dieu_kien", BieuThuc: "x^2 == 9 && x < 0"} }, Dat},
		"trả lời ngắn không là số": {oTLN, func(b *BanThao) { b.DapAn, b.Kiem = "tam giác", KiemTinh{Cach: "tinh", BieuThuc: "3"} }, Hong},
	} {
		b := thaoTN()
		x.sua(&b)
		if l := KiemTinhLai(x.o, b); l.KQ != x.kq {
			t.Errorf("%s: %+v, phải là %s", ten, l, x.kq)
		}
	}
	b := BanThao{NoiDung: "Cho $a = 12$, $b = 18$.", Y: []YThao{{"$a$ chia hết cho 4.", true, "12 % 4 == 0"}, {"$b$ là số nguyên tố.", true, "nguyento(18)"}, {"ƯCLN là 6.", true, "ucln(12,18)==6"}, {"Hai số khác 0.", true, ""}}}
	l := KiemTinhLai(oDS, b)
	if l.KQ != Hong || len(l.ChiTiet) != 1 || !strings.Contains(l.ChiTiet[0], "b)") {
		t.Errorf("%+v", l)
	}
	b.Y[1].Dung = false
	if l := KiemTinhLai(oDS, b); l.KQ != Dat {
		t.Error(l)
	}
	if l := KiemHinhThuc(oDS, b); l.KQ != Dat {
		t.Error(l)
	}
	b.Y[1].Dung = true
	if l := KiemHinhThuc(oDS, b); l.KQ != Hong {
		t.Error("cả bốn ý cùng đúng mà không báo")
	}
	if c := b.ThanhCau(oDS); c.DapAn != "DDDD" || len(c.PhuongAn) != 4 || len(c.Gan) != 4 {
		t.Errorf("%+v", c)
	}
}

func TestTuLuanDungBarem(t *testing.T) {
	b := BanThao{NoiDung: "Một khu vườn hình chữ nhật có chu vi 40 m, chiều dài hơn chiều rộng 4 m. Tính diện tích khu vườn.", DapAn: "Chiều rộng 8 m, chiều dài 12 m, diện tích 96 m².", DapSo: "96",
		TieuChi: []TieuChi{{Ten: "Tìm được chiều rộng 8 m", Diem: .5}, {Ten: "Tính đúng diện tích 96 m²", Diem: .5}}, Kiem: KiemTinh{Cach: "tinh", BieuThuc: "8*12"}}
	if l := KiemHinhThuc(oTL, b); l.KQ != Dat {
		t.Error(l)
	}
	if l := KiemTinhLai(oTL, b); l.KQ != Dat {
		t.Error(l)
	}
	if l := SoGiaiMu(oTL, b, GiaiMu{DapAn: "96", Chac: true}); l.KQ != Dat {
		t.Error(l)
	}
	if l := SoGiaiMu(oTL, b, GiaiMu{DapAn: "90", Chac: true}); l.KQ != Hong {
		t.Error(l)
	}
	c := b.ThanhCau(oTL)
	if len(KiemTra([]CauHoi{c})) != 0 || len(c.TieuChi) != 2 {
		t.Errorf("%v %+v", KiemTra([]CauHoi{c}), c)
	}
	b.TieuChi[0].Diem = 1
	if l := KiemHinhThuc(oTL, b); l.KQ != Hong {
		t.Error("tổng tiêu chí 1,5 mà câu 1 điểm")
	}
}

func TestGiaiMuVaTrungLap(t *testing.T) {
	b := thaoTN()
	for _, g := range []GiaiMu{{DapAn: "C", Chac: true}, {DapAn: "khong", Chac: true}, {DapAn: "nhieu"}, {DapAn: ""}} {
		if l := SoGiaiMu(oTN, b, g); l.KQ != Hong {
			t.Errorf("%+v: %+v", g, l)
		}
	}
	if l := SoGiaiMu(oTN, b, GiaiMu{DapAn: "B", VanDe: "Từ “kết quả” hơi thừa.", Chac: true}); l.KQ != Canh {
		t.Error(l)
	}
	ds := BanThao{Y: []YThao{{Dung: true}, {}, {Dung: true}, {}}}
	if l := SoGiaiMu(oDS, ds, GiaiMu{DapAn: "D,S,D,D", Chac: true}); l.KQ != Hong || !strings.Contains(l.ChiTiet[0], "d)") {
		t.Error(l)
	}
	if l := SoGiaiMu(oTLN, BanThao{DapAn: "2,5"}, GiaiMu{DapAn: "2.5", Chac: true}); l.KQ != Dat {
		t.Error(l)
	}
	if l := KiemTrung(b, []string{"Kết quả của phép tính $2^3+4$ là: 10; 12; 9; 24"}); l.KQ != Hong {
		t.Error(l)
	}
	if l := KiemTrung(b, []string{"Kết quả của phép tính $5^2 - 7 \\cdot 2$ là $11$ $36$ $3$ $25$"}); l.KQ != Dat {
		t.Error(l)
	}
}

func TestMaDocTrongCauBiVoHieu(t *testing.T) {
	b := thaoTN()
	b.NoiDung = "Cho $a < b$ và <img src=x onerror=alert(1)>\nTính **tổng**."
	c := b.ThanhCau(oTN)
	if strings.Contains(c.NoiDung, "<img") || !strings.Contains(c.NoiDung, "$a &lt; b$") || !strings.Contains(c.NoiDung, "<br>Tính <b>tổng</b>") {
		t.Error(c.NoiDung)
	}
}
