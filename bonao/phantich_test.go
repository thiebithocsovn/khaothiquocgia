package bonao

import (
	"fmt"
	"math"
	"testing"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

func TestPhanTichTheoYeuCau(t *testing.T) {
	tn := func(so int, yc string) CauHoi {
		return CauHoi{ID: fmt.Sprint("c", so), So: so, Loai: TracNghiem, NoiDung: "x", PhuongAn: make([]LuaChon, 4), DapAn: "A", Diem: 1, Gan: []GanYC{{YC: yc, Muc: Biet}}}
	}
	cau := []CauHoi{tn(1, "Y1"), tn(2, "Y1"), tn(3, "Y2"),
		{ID: "c4", So: 4, Loai: DungSai, PhuongAn: make([]LuaChon, 4), DapAn: "DSDS", Diem: 1, Gan: []GanYC{{YC: "Y1", Muc: Biet}, {YC: "Y1", Muc: Biet}, {YC: "Y2", Muc: Hieu}, {YC: "Y3", Muc: Hieu}}},
		{ID: "c5", So: 5, Loai: TuLuan, DapAn: "x", Diem: 2, Gan: []GanYC{{YC: "Y3", Muc: VanDung}}}, tn(6, "")}
	cau[5].Gan = nil
	var bai []BaiLam
	for i := range 40 {
		gioi := i < 20
		b := BaiLam{Lop: map[bool]string{true: "6A", false: "6B"}[gioi], Diem: map[int]float64{1: 1, 2: 0, 3: 0, 4: 0.5, 5: 0.5, 6: 1}, TraLoi: map[int]string{1: "A", 2: "B", 3: "C", 4: "DSSS", 6: "A"}}
		if gioi { // em giỏi đúng câu 2, 3; câu 6 ai cũng đúng
			b.Diem = map[int]float64{1: 1, 2: 1, 3: 1, 4: 1, 5: 2, 6: 1}
			b.TraLoi = map[int]string{1: "A", 2: "A", 3: "A", 4: "DSDS", 6: "A"}
		}
		bai = append(bai, b)
	}
	k := PhanTich(cau, bai)
	c := k.Cau
	if c[0].DoKho != 1 || c[0].PhanBiet != 0 || c[1].DoKho != 0.5 || c[1].PhanBiet != 1 || c[1].So != 40 {
		t.Errorf("%+v", c[:2])
	}
	if c[1].Chon["A"] != 20 || c[1].Chon["B"] != 20 {
		t.Errorf("đếm phương án: %v", c[1].Chon)
	}
	if len(c[0].NhanXet) == 0 || len(c[1].NhanXet) != 0 {
		t.Errorf("câu quá dễ phải được nhắc, câu tốt thì không: %q %q", c[0].NhanXet, c[1].NhanXet)
	}
	yc := map[string]KetYC{}
	for _, y := range k.YC {
		yc[y.YC] = y
	}
	// Y1: câu 1 (40/40), câu 2 (20/40), hai ý đúng sai đúng hết. Trung bình các câu, ý.
	if x := yc["Y1"]; math.Abs(x.Dat-0.875) > 1e-9 || x.SoCau != 4 {
		t.Errorf("%+v", x)
	}
	// Y2: câu 3 một nửa, ý c) nhóm sau chọn S là sai.
	if x := yc["Y2"]; math.Abs(x.Dat-0.5) > 1e-9 || math.Abs(x.TheoLop["6A"]-1) > 1e-9 || x.TheoLop["6B"] != 0 {
		t.Errorf("%+v", x)
	}
	if k.ChuaGan != 1 || k.SoBai != 40 {
		t.Errorf("%+v", k)
	}
	if k := PhanTich(cau, bai[:5]); k.Cau[1].PhanBiet != 0 || !k.ItBai {
		t.Error("ít bài quá thì không tính độ phân biệt")
	}
	if k := PhanTich(cau, nil); k.SoBai != 0 || len(k.YC) != 3 {
		t.Errorf("%+v", k)
	}
}

func TestGhiChiSoVaoKho(t *testing.T) {
	n, b := moThu(t, nil)
	c := CauKho{BanDo: b.ID, Cau: thaoTN().ThanhCau(oTN), YC: b.YC[0].Ma, TrangThai: DaDuyet}
	n.themCau(&c)
	for range 2 { // ghi hai lần cùng một kỳ thi thì không cộng dồn
		n.GhiChiSo("ky1", map[string]ChiSo{c.ID: {So: 40, DoKho: .5, PhanBiet: .4}, "khongco": {So: 1}})
	}
	ds, _ := n.CacCau(b.ID, DaDuyet)
	if len(ds[0].ChiSo) != 1 || ds[0].ChiSo["ky1"].So != 40 {
		t.Errorf("%+v", ds[0].ChiSo)
	}
}
