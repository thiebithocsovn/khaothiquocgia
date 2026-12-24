package trungtam

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

/*
Chia sẻ đề giữa các giáo viên. Người nhận xem được câu hỏi và đáp án, muốn dùng thì lấy một bản riêng: từ đó hai đề
không còn liên quan, ai sửa đề của người nấy. Danh sách học sinh, mã đề và điểm không đi theo.
*/

const (
	ChoNguoi    = "nguoi"
	ChoTruong   = "truong"
	ChoMoiNguoi = "tat_ca"
)

type DenAi struct {
	Loai string `json:"loai"`
	ID   string `json:"id"`
}

// LuotChia là một người hay một trường được chia đề.
type LuotChia struct {
	DenAi
	Nguoi   string `json:"nguoi"` // tài khoản đã chia
	Luc     int64  `json:"luc"`
	LoiNhan string `json:"loi_nhan,omitempty"`
}

type DaLay struct {
	ID  string `json:"id"`
	Luc int64  `json:"luc"`
}

type ChiaDe struct {
	Ky     string     `json:"ky"`
	Den    []LuotChia `json:"den"`
	DaDung []DaLay    `json:"da_dung"`
}

// DeDuocChia là một đề người khác chia cho mình.
type DeDuocChia struct {
	Ky        string `json:"ky"`
	Chu       string `json:"chu"`
	Ten       string `json:"ten"`
	Mon       string `json:"mon"`
	ThoiLuong int64  `json:"thoi_luong"`
	SoCau     int    `json:"so_cau"`
	Nguoi     string `json:"nguoi"`
	Luc       int64  `json:"luc"`
	LoiNhan   string `json:"loi_nhan,omitempty"`
	Moi       bool   `json:"moi"`
	Ban       string `json:"ban,omitempty"` // bản riêng đã lấy
}

func (t *TrungTam) Chia(ky, nguoi, loiNhan string, den []DenAi) error {
	return t.giaoDich(func(tx *sql.Tx) error {
		for _, d := range den {
			if _, err := tx.Exec("INSERT OR REPLACE INTO chia_de VALUES (?,?,?,?,?,?)", ky, d.Loai, d.ID, nguoi, time.Now().UnixMilli(), loiNhan); err != nil {
				return err
			}
		}
		return nil
	})
}

func (t *TrungTam) BoChia(ky string, den []DenAi) error {
	return t.giaoDich(func(tx *sql.Tx) error {
		for _, d := range den {
			if _, err := tx.Exec("DELETE FROM chia_de WHERE ky=? AND loai=? AND den=?", ky, d.Loai, d.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

// BoNguoi dọn các lượt chia tới một tài khoản vừa bị xóa.
func (t *TrungTam) BoNguoi(id string) error {
	return t.giaoDich(func(tx *sql.Tx) error {
		_, e1 := tx.Exec("DELETE FROM chia_de WHERE loai='nguoi' AND den=?", id)
		_, e2 := tx.Exec("DELETE FROM chia_ban WHERE nguoi=?", id)
		_, e3 := tx.Exec("DELETE FROM chia_xem WHERE nguoi=?", id)
		return errors.Join(e1, e2, e3)
	})
}

// toiAi lọc các lượt chia tới người ?1 thuộc trường ?2, không kể đề của chính mình.
const toiAi = ` (c.loai='tat_ca' OR c.loai='nguoi' AND c.den=?1 OR c.loai='truong' AND c.den=?2 AND ?2<>'') AND k.chu<>?1`

// DuocChia liệt kê các đề người khác chia cho mình, mới nhất trước. Một đề đến bằng nhiều đường thì chỉ hiện lượt mới nhất.
func (t *TrungTam) DuocChia(ai, truong string) ([]DeDuocChia, error) {
	r, err := t.db.Query(`SELECT k.id, k.chu, k.ten, k.mon, k.thoi_luong, coalesce(json_array_length(CAST(k.cau_hoi AS TEXT)), 0), c.nguoi, c.luc, c.loi_nhan,
		c.luc > coalesce((SELECT luc FROM chia_xem WHERE nguoi=?1), 0), coalesce((SELECT ban FROM chia_ban b WHERE b.ky=k.id AND b.nguoi=?1), '')
		FROM chia_de c JOIN ky_thi k ON k.id=c.ky WHERE`+toiAi+` ORDER BY c.luc DESC, c.loai`, ai, truong)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	ds := []DeDuocChia{}
	for r.Next() {
		var d DeDuocChia
		if err := r.Scan(&d.Ky, &d.Chu, &d.Ten, &d.Mon, &d.ThoiLuong, &d.SoCau, &d.Nguoi, &d.Luc, &d.LoiNhan, &d.Moi, &d.Ban); err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(ds, func(x DeDuocChia) bool { return x.Ky == d.Ky }) {
			ds = append(ds, d)
		}
	}
	return ds, r.Err()
}

// SoDeMoi đếm đề được chia từ lần xem trước.
func (t *TrungTam) SoDeMoi(ai, truong string) (n int, err error) {
	err = t.db.QueryRow(`SELECT count(DISTINCT c.ky) FROM chia_de c JOIN ky_thi k ON k.id=c.ky
		WHERE c.luc > coalesce((SELECT luc FROM chia_xem WHERE nguoi=?1), 0) AND`+toiAi, ai, truong).Scan(&n)
	return
}

func (t *TrungTam) DaXemChia(ai string, luc int64) error {
	return t.giaoDich(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT OR REPLACE INTO chia_xem VALUES (?,?)", ai, luc)
		return err
	})
}

// LayBan tạo bản riêng của một đề được chia cho người ai. Đã lấy rồi thì trả về bản cũ.
func (t *TrungTam) LayBan(ky, ai string, gio time.Time) (string, error) {
	var co string
	if t.db.QueryRow("SELECT ban FROM chia_ban WHERE ky=? AND nguoi=?", ky, ai).Scan(&co); co != "" {
		return co, nil
	}
	k, err := t.Ky(ky)
	if err != nil {
		return "", err
	}
	if k.SoCau == 0 {
		return "", errors.New("đề này chưa có câu hỏi nào")
	}
	k.Chu, k.GioDuKien = ai, gio
	k.CaiDat.Phieu.GiamThi, k.CaiDat.TheoLop = "", false // phần riêng của người soạn
	moi, err := t.chepDe(k)
	if err != nil {
		return "", err
	}
	return moi, t.giaoDich(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT OR REPLACE INTO chia_ban VALUES (?,?,?,?)", ky, ai, moi, time.Now().UnixMilli())
		return err
	})
}

// ChiaCua cho biết một đề đang chia cho những ai, ai đã lấy bản riêng.
func (t *TrungTam) ChiaCua(ky string) (ChiaDe, error) {
	x := ChiaDe{Ky: ky, Den: []LuotChia{}, DaDung: []DaLay{}}
	r, err := t.db.Query("SELECT loai, den, nguoi, luc, loi_nhan FROM chia_de WHERE ky=? ORDER BY luc DESC, loai, den", ky)
	if err != nil {
		return x, err
	}
	for r.Next() {
		var d LuotChia
		if err = r.Scan(&d.Loai, &d.ID, &d.Nguoi, &d.Luc, &d.LoiNhan); err != nil {
			break
		}
		x.Den = append(x.Den, d)
	}
	if err = errors.Join(err, r.Err(), r.Close()); err != nil {
		return x, err
	}
	if r, err = t.db.Query("SELECT nguoi, luc FROM chia_ban WHERE ky=? ORDER BY luc DESC", ky); err != nil {
		return x, err
	}
	for r.Next() {
		var d DaLay
		if err = r.Scan(&d.ID, &d.Luc); err != nil {
			break
		}
		x.DaDung = append(x.DaDung, d)
	}
	return x, errors.Join(err, r.Err(), r.Close())
}

// DeDaChia là một đề đang được chia, kèm người soạn.
type DeDaChia struct {
	ChiaDe
	Chu   string `json:"chu"`
	Ten   string `json:"ten"`
	Mon   string `json:"mon"`
	SoCau int    `json:"so_cau"`
}

// CacDeDaChia liệt kê đề đang chia của các tài khoản, lượt chia mới nhất trước; chu là nil thì mọi đề.
func (t *TrungTam) CacDeDaChia(chu []string) ([]DeDaChia, error) {
	var loc any
	if chu != nil {
		b, _ := json.Marshal(chu)
		loc = string(b)
	}
	r, err := t.db.Query(`SELECT id, chu, ten, mon, coalesce(json_array_length(CAST(cau_hoi AS TEXT)), 0) FROM ky_thi
		WHERE id IN (SELECT ky FROM chia_de) AND (?1 IS NULL OR chu IN (SELECT value FROM json_each(?1)))`, loc)
	if err != nil {
		return nil, err
	}
	ds := []DeDaChia{}
	for r.Next() {
		var d DeDaChia
		if err = r.Scan(&d.Ky, &d.Chu, &d.Ten, &d.Mon, &d.SoCau); err != nil {
			break
		}
		ds = append(ds, d)
	}
	if err = errors.Join(err, r.Err(), r.Close()); err != nil {
		return nil, err
	}
	for i := range ds {
		if ds[i].ChiaDe, err = t.ChiaCua(ds[i].Ky); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(ds, func(a, b DeDaChia) int {
		if len(a.Den) == 0 || len(b.Den) == 0 {
			return len(b.Den) - len(a.Den)
		}
		return cmp.Compare(b.Den[0].Luc, a.Den[0].Luc)
	})
	return ds, nil
}

// chepChia đưa các lượt chia của những kỳ thi vừa nhập sang máy này. Người hay trường không còn ở đây thì bỏ lượt đó.
func chepChia(tx *sql.Tx, ky []string, doi func(string) string) error {
	if doi == nil {
		return nil
	}
	type dong struct {
		ky, loai, den, nguoi, loiNhan string
		luc                           int64
	}
	for _, id := range ky {
		r, err := tx.Query("SELECT ky, loai, den, nguoi, luc, loi_nhan FROM cu.chia_de WHERE ky=?", id)
		if err != nil {
			return err
		}
		var ds []dong
		for r.Next() {
			var d dong
			if err = r.Scan(&d.ky, &d.loai, &d.den, &d.nguoi, &d.luc, &d.loiNhan); err != nil {
				break
			}
			ds = append(ds, d)
		}
		if err = errors.Join(err, r.Err(), r.Close()); err != nil {
			return err
		}
		for _, d := range ds {
			if d.loai != ChoMoiNguoi {
				if d.den = doi(d.den); d.den == "" {
					continue
				}
			}
			if _, err := tx.Exec("INSERT OR REPLACE INTO main.chia_de VALUES (?,?,?,?,?,?)", d.ky, d.loai, d.den, doi(d.nguoi), d.luc, d.loiNhan); err != nil {
				return fmt.Errorf("chép phần chia sẻ đề: %w", err)
			}
		}
	}
	return nil
}

// SoDeCua đếm số đề của từng tài khoản.
func (t *TrungTam) SoDeCua() (map[string]int, error) {
	r, err := t.db.Query("SELECT chu, count(*) FROM ky_thi GROUP BY chu")
	if err != nil {
		return nil, err
	}
	defer r.Close()
	m := map[string]int{}
	for r.Next() {
		var c string
		var n int
		if err := r.Scan(&c, &n); err != nil {
			return nil, err
		}
		m[c] = n
	}
	return m, r.Err()
}
