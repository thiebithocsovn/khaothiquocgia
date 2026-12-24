package bonao

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestNhapNganHangTuMayCu(t *testing.T) {
	mo := func() (*BoNao, string) {
		f := filepath.Join(t.TempDir(), "bo-nao.db")
		n, err := Mo(f)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(n.Dong)
		return n, f
	}
	cu, tep := mo()
	b := &BanDo{Mon: "Toán", Lop: "6", Ten: "Kết nối", Chu: "gv1"}
	if _, err := b.Nap([][][]string{phuLuc1}); err != nil {
		t.Fatal(err)
	}
	if err := cu.LuuBanDo(b); err != nil {
		t.Fatal(err)
	}
	if err := cu.giaoDich(func(tx *sql.Tx) error {
		for _, s := range []string{
			`INSERT INTO cau VALUES ('c1', '` + b.ID + `', 'duyet', 1, '{}')`,
			`INSERT INTO ky_ban_do VALUES ('ky1', '` + b.ID + `')`,
			`INSERT INTO cai_dat VALUES ('ai', '{"khoa":"bi-mat"}')`,
			`INSERT INTO dot (id, ban_do, nguoi, trang_thai, tao_luc, du_lieu) VALUES ('d1', '` + b.ID + `', 'gv1', 'chay', 1, '{}')`,
		} {
			if _, err := tx.Exec(s); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	cu.Dong()
	doi := func(string) string { return "gv-moi" }

	moi, _ := mo()
	if n, err := moi.NhapTu(tep, doi, false); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	ds, err := moi.CacBanDo()
	if err != nil || len(ds) != 1 || ds[0].Chu != "gv-moi" || ds[0].SoCau != 1 {
		t.Fatalf("%+v %v", ds, err)
	}
	x, err := moi.DocBanDo(b.ID)
	if err != nil || x.Chu != "gv-moi" || len(x.YC) != 5 || x.YC[0].Chu != b.YC[0].Chu {
		t.Fatalf("%+v %v", x, err)
	}
	x.Ten = "Sửa ở máy mới"
	if err := moi.LuuBanDo(x); err != nil {
		t.Fatal(err)
	}
	if n, err := moi.NhapTu(tep, doi, false); err != nil || n != 0 {
		t.Fatal("nhập lại sinh thêm hoặc đè lên bản đã sửa:", n, err)
	}
	if ds, _ := moi.CacBanDo(); ds[0].Ten != "Sửa ở máy mới" {
		t.Error(ds[0].Ten)
	}
	var n int
	moi.db.QueryRow("SELECT (SELECT count(*) FROM dot) + (SELECT count(*) FROM cai_dat)").Scan(&n)
	if n != 0 {
		t.Error("đợt soạn đang chạy dở và khóa AI không được tự mang sang")
	}
	if moi.db.QueryRow("SELECT count(*) FROM ky_ban_do").Scan(&n); n != 1 {
		t.Error("mất phần nối đề với bản đồ")
	}
	het, _ := mo()
	if _, err := het.NhapTu(tep, doi, true); err != nil {
		t.Fatal(err)
	}
	if c, _ := het.CaiDat(); c.Khoa != "bi-mat" {
		t.Error("chuyển hẳn sang thư mục mới thì phải giữ cài đặt AI")
	}
}
