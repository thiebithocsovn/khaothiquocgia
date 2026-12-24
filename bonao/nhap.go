package bonao

import (
	"context"
	"errors"

	"github.com/thiebithocsovn/khaothiquocgia/csdl"
)

// GonDia dồn phần mới ghi vào tệp chính.
func (n *BoNao) GonDia() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	return csdl.Gon(n.db)
}

// NhapTu chép thêm bản đồ chương trình và ngân hàng câu trong một file bo-nao.db khác. Bản đồ đã có thì giữ nguyên.
// Đợt AI đang soạn dở không mang sang, để máy này không tự gọi AI. caiDat: chép cả cài đặt AI, khi dùng tiếp trọn dữ liệu cũ.
func (n *BoNao) NhapTu(tep string, chu func(string) string, caiDat bool) (so int, err error) {
	cu, err := Mo(tep) // thêm các bảng mà file của bản trước chưa có
	if err != nil {
		return 0, err
	}
	type banDo struct{ id, chu string }
	var ds []banDo
	r, err := cu.db.Query("SELECT id, chu FROM ban_do")
	if err == nil {
		for r.Next() {
			var b banDo
			if err = r.Scan(&b.id, &b.chu); err != nil {
				break
			}
			ds = append(ds, b)
		}
		err = errors.Join(err, r.Err(), r.Close())
	}
	cu.Dong()
	if err != nil {
		return 0, err
	}

	n.mu.Lock()
	defer n.mu.Unlock()
	nc := context.Background()
	c, err := n.db.Conn(nc)
	if err != nil {
		return 0, err
	}
	defer c.Close()
	if _, err := c.ExecContext(nc, "ATTACH DATABASE ? AS cu", tep); err != nil {
		return 0, err
	}
	defer c.ExecContext(nc, "DETACH DATABASE cu")
	tx, err := c.BeginTx(nc, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	for _, b := range ds {
		k, err := tx.Exec(`INSERT OR IGNORE INTO main.ban_do (id, chu, mon, lop, ten, chia_se, so_yc, so_bai, ban, sua_luc, du_lieu)
			SELECT id, ?2, mon, lop, ten, chia_se, so_yc, so_bai, ban, sua_luc, CAST(json_set(CAST(du_lieu AS TEXT), '$.chu', ?2) AS BLOB) FROM cu.ban_do WHERE id=?1`, b.id, chu(b.chu))
		if err != nil {
			return 0, err
		}
		if them, _ := k.RowsAffected(); them == 0 {
			continue
		}
		so++
		if _, err := tx.Exec("INSERT OR IGNORE INTO main.cau (id, ban_do, trang_thai, tao_luc, du_lieu) SELECT id, ban_do, trang_thai, tao_luc, du_lieu FROM cu.cau WHERE ban_do=?", b.id); err != nil {
			return 0, err
		}
		if _, err := tx.Exec("INSERT OR IGNORE INTO main.ky_ban_do (ky, ban_do) SELECT ky, ban_do FROM cu.ky_ban_do WHERE ban_do=?", b.id); err != nil {
			return 0, err
		}
	}
	if caiDat {
		if _, err := tx.Exec("INSERT OR IGNORE INTO main.cai_dat (khoa, gia_tri) SELECT khoa, gia_tri FROM cu.cai_dat"); err != nil {
			return 0, err
		}
	}
	return so, tx.Commit()
}
