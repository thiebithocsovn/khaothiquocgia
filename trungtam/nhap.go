package trungtam

import (
	"context"
	"database/sql"
	"errors"

	"github.com/thiebithocsovn/khaothiquocgia/csdl"
)

// cotNhap là các cột chép sang khi nhập kỳ thi từ máy khác. Ghi rõ tên cột, vì cột của bản cũ được thêm vào cuối bảng.
var cotNhap = []struct{ bang, khoa, cot string }{
	{"ky_thi", "id", "id, ten, mon, gio_du_kien, thoi_luong, so_ma_de, ma_de_dau, tao_luc, cau_hoi, da_tron, de, dap_an, ma_mo_de, ma_dap_an, khoa_cong, khoa_rieng, chu, cai_dat, ban"},
	{"truong", "ky", "ky, ma, ten, ma_nap, khoa_cong, khoa_rieng, nhap_luc, xuat_luc, tep"},
	{"thi_sinh", "ky", "ky, sbd, ho_ten, ngay_sinh, lop, truong, phong, ma_de_dat, ma_de, ma_rieng, anh"},
	{"ket_qua", "ky", "ky, sbd, bai, diem"},
}

// NhapTu chép thêm các kỳ thi trong một file trung-tam.db khác vào đây: đề, danh sách, mã và điểm. Kỳ thi đã có thì
// giữ nguyên, trừ khi thay cho phép. chu đổi tài khoản ở máy cũ thành tài khoản ở máy này. File nguồn được nâng lên
// dạng mới ngay tại chỗ, nên phải đưa vào một bản chép. doi đổi mã tài khoản hay mã trường ở máy cũ, trống là không còn.
func (t *TrungTam) NhapTu(tep string, chu func(string) string, thay func(id string) bool, doi func(id string) string) (moi []string, err error) {
	cu, err := Mo(tep)
	if err != nil {
		return nil, err
	}
	type ky struct{ id, chu string }
	var ds []ky
	r, err := cu.db.Query("SELECT id, chu FROM ky_thi ORDER BY tao_luc, id")
	if err == nil {
		for r.Next() {
			var k ky
			if err = r.Scan(&k.id, &k.chu); err != nil {
				break
			}
			ds = append(ds, k)
		}
		err = errors.Join(err, r.Err(), r.Close())
	}
	cu.Dong()
	if err != nil {
		return nil, err
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	nc := context.Background()
	c, err := t.db.Conn(nc)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if _, err := c.ExecContext(nc, "ATTACH DATABASE ? AS cu", tep); err != nil {
		return nil, err
	}
	defer c.ExecContext(nc, "DETACH DATABASE cu")
	tx, err := c.BeginTx(nc, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	for _, k := range ds {
		var co bool
		if err := tx.QueryRow("SELECT EXISTS (SELECT 1 FROM main.ky_thi WHERE id=?)", k.id).Scan(&co); err != nil {
			return nil, err
		}
		if co && (thay == nil || !thay(k.id)) {
			continue
		}
		if err := chepKy(tx, k.id, chu(k.chu)); err != nil {
			return nil, err
		}
		moi = append(moi, k.id)
	}
	if err := chepChia(tx, moi, doi); err != nil {
		return nil, err
	}
	return moi, tx.Commit()
}

// GonDia dồn phần mới ghi vào tệp chính.
func (t *TrungTam) GonDia() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return csdl.Gon(t.db)
}

func chepKy(tx *sql.Tx, id, chu string) error {
	if _, err := tx.Exec("DELETE FROM main.ky_thi WHERE id=?", id); err != nil {
		return err
	}
	for _, b := range cotNhap {
		if _, err := tx.Exec("INSERT INTO main."+b.bang+" ("+b.cot+") SELECT "+b.cot+" FROM cu."+b.bang+" WHERE "+b.khoa+"=?", id); err != nil {
			return err
		}
	}
	_, err := tx.Exec("UPDATE main.ky_thi SET chu=?, ban=ban+1 WHERE id=?", chu, id)
	return err
}
