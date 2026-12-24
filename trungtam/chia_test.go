package trungtam

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestChiaDeVaLayBanRieng(t *testing.T) {
	tt, id := coCauHoi(t)
	if _, err := tt.SuaMot(id, func(k *KyThi) error { k.Chu, k.CaiDat.Phieu.GiamThi = "lan", "Cô Lan"; return nil }); err != nil {
		t.Fatal(err)
	}
	tt.db.Exec("UPDATE ky_thi SET chu='lan' WHERE id=?", id)
	if err := tt.Chia(id, "lan", "Dùng cho khối 6", []DenAi{{ChoNguoi, "nam"}, {ChoTruong, "t1"}}); err != nil {
		t.Fatal(err)
	}
	thay := func(ai, truong string) (r []string) {
		ds, err := tt.DuocChia(ai, truong)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range ds {
			r = append(r, d.Ky)
		}
		return
	}
	if len(thay("nam", "t2")) != 1 || len(thay("hoa", "t1")) != 1 || len(thay("la", "t2")) != 0 || len(thay("lan", "t1")) != 0 {
		t.Fatal(thay("nam", "t2"), thay("hoa", "t1"), thay("la", "t2"), thay("lan", "t1"))
	}
	ds, _ := tt.DuocChia("nam", "t1") // vừa chia riêng vừa chia cả trường: chỉ một dòng
	if len(ds) != 1 || ds[0].SoCau != 10 || ds[0].LoiNhan != "Dùng cho khối 6" || ds[0].Nguoi != "lan" || !ds[0].Moi || ds[0].Ban != "" {
		t.Fatalf("%+v", ds)
	}
	if n, _ := tt.SoDeMoi("nam", "t1"); n != 1 {
		t.Error("chưa báo có đề mới", n)
	}
	if err := tt.DaXemChia("nam", time.Now().UnixMilli()+1); err != nil {
		t.Fatal(err)
	}
	if n, _ := tt.SoDeMoi("nam", "t1"); n != 0 {
		t.Error("xem rồi vẫn báo mới", n)
	}

	gio := time.Now().Add(48 * time.Hour)
	moi, err := tt.LayBan(id, "nam", gio)
	if err != nil {
		t.Fatal(err)
	}
	k, _ := tt.Ky(moi)
	goc, _ := tt.Ky(id)
	if k.Chu != "nam" || k.Ten != goc.Ten || k.SoCau != 10 || k.DaTron || k.CaiDat.Phieu.GiamThi != "" || k.GioDuKien.Unix() != gio.Unix() {
		t.Fatalf("%+v", k)
	}
	if lai, err := tt.LayBan(id, "nam", gio); err != nil || lai != moi { // bấm lại không sinh thêm bản
		t.Fatal(lai, moi, err)
	}
	if ds, _ = tt.DuocChia("nam", "t1"); ds[0].Ban != moi {
		t.Fatalf("%+v", ds[0])
	}
	if x, _ := tt.ChiaCua(id); len(x.Den) != 2 || len(x.DaDung) != 1 || x.DaDung[0].ID != "nam" {
		t.Fatalf("%+v", x)
	}
	// Sửa hay xóa bản riêng không đụng tới đề gốc; xóa bản riêng thì lấy lại được.
	if err := tt.XoaKy(moi); err != nil {
		t.Fatal(err)
	}
	if ds, _ = tt.DuocChia("nam", "t1"); len(ds) != 1 || ds[0].Ban != "" {
		t.Fatalf("%+v", ds)
	}

	if err := tt.BoChia(id, []DenAi{{ChoTruong, "t1"}}); err != nil {
		t.Fatal(err)
	}
	if len(thay("hoa", "t1")) != 0 || len(thay("nam", "t1")) != 1 {
		t.Error("thu hồi sai chỗ")
	}
	if err := tt.BoNguoi("nam"); err != nil || len(thay("nam", "t1")) != 0 {
		t.Error("tài khoản đã xóa mà lượt chia còn", err)
	}
	tt.Chia(id, "qt", "", []DenAi{{ChoMoiNguoi, ""}})
	if len(thay("ai-do", "t9")) != 1 {
		t.Error("chia cho mọi người")
	}
	if ds, err := tt.CacDeDaChia(nil); err != nil || len(ds) != 1 || ds[0].Ky != id || len(ds[0].Den) != 1 {
		t.Fatal(ds, err)
	}
	if ds, _ := tt.CacDeDaChia([]string{"khac"}); len(ds) != 0 {
		t.Error("thấy đề người khác đã chia")
	}
	if err := tt.XoaKy(id); err != nil || len(thay("ai-do", "t9")) != 0 {
		t.Error("xóa đề gốc mà lượt chia còn", err)
	}
}

func TestNhapDuLieuCuGiuPhanChiaDe(t *testing.T) {
	cu, id := coCauHoi(t)
	cu.Chia(id, "a", "ghi chú", []DenAi{{ChoNguoi, "b"}, {ChoTruong, "t"}, {ChoMoiNguoi, ""}, {ChoNguoi, "mat"}})
	f := filepath.Join(t.TempDir(), "cu.db")
	if _, err := cu.db.Exec("VACUUM INTO ?", f); err != nil {
		t.Fatal(err)
	}
	moi, err := Mo(filepath.Join(t.TempDir(), "moi.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer moi.Dong()
	doi := func(id string) string { return map[string]string{"a": "A", "b": "B", "t": "T"}[id] }
	if _, err := moi.NhapTu(f, func(string) string { return "A" }, nil, doi); err != nil {
		t.Fatal(err)
	}
	x, err := moi.ChiaCua(id)
	var co []string
	for _, d := range x.Den {
		co = append(co, d.Loai+":"+d.ID+":"+d.Nguoi)
	}
	slices.Sort(co)
	if err != nil || !slices.Equal(co, []string{"nguoi:B:A", "tat_ca::A", "truong:T:A"}) {
		t.Fatal(co, err)
	}
}
