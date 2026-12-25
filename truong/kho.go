// Package truong là phần máy chủ đặt tại trường: phòng thi, giám thị, máy dự phòng.
package truong

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
)

// gomLo: máy chủ gom mọi thay đổi đến trong khoảng này rồi ghi xuống đĩa một lần.
const gomLo = 100 * time.Millisecond

const luocDo = `
CREATE TABLE IF NOT EXISTS so_rev (id INTEGER PRIMARY KEY CHECK (id = 1), rev INTEGER NOT NULL, ban TEXT NOT NULL);
INSERT OR IGNORE INTO so_rev VALUES (1, 0, lower(hex(randomblob(16))));
CREATE TABLE IF NOT EXISTS ca_thi (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  vo TEXT NOT NULL,              -- thông tin ca và các phần còn niêm phong
  trang_thai TEXT NOT NULL,      -- cho, dang_thi, ket_thuc, da_cham
  bat_dau INTEGER NOT NULL DEFAULT 0,
  ket_thuc INTEGER NOT NULL DEFAULT 0,
  khoa_mo TEXT NOT NULL DEFAULT '',
  dap_an TEXT NOT NULL DEFAULT '',
  rev INTEGER NOT NULL,
  han_vao INTEGER NOT NULL DEFAULT 0); -- giờ riêng từng em: sau lúc này không nhận em mới bấm “Làm bài”; 0 là không giới hạn
CREATE TABLE IF NOT EXISTS de_thi (ma_de TEXT PRIMARY KEY, du_lieu BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS thi_sinh (
  sbd TEXT PRIMARY KEY, ho_ten TEXT NOT NULL, ngay_sinh TEXT, lop TEXT, phong TEXT, ma_de TEXT NOT NULL, ma_rieng TEXT NOT NULL, anh BLOB);
CREATE TABLE IF NOT EXISTS bai_thi (
  sbd TEXT PRIMARY KEY, phien TEXT NOT NULL DEFAULT '', phien_so INTEGER NOT NULL DEFAULT 0, may TEXT NOT NULL DEFAULT '', ip TEXT NOT NULL DEFAULT '',
  cong_gio INTEGER NOT NULL DEFAULT 0, nop_luc INTEGER NOT NULL DEFAULT 0, nop_kieu TEXT NOT NULL DEFAULT '', roi_man_hinh INTEGER NOT NULL DEFAULT 0,
  diem REAL, rev INTEGER NOT NULL,
  bat_dau INTEGER NOT NULL DEFAULT 0, -- giờ riêng từng em: lúc em bấm “Làm bài”
  phan1_luc INTEGER NOT NULL DEFAULT 0); -- ca chia hai phần: lúc em nộp phần đầu và được mở phần thực hành
CREATE TABLE IF NOT EXISTS cau_tra_loi (
  sbd TEXT NOT NULL, cau INTEGER NOT NULL, gia_tri TEXT NOT NULL, lan INTEGER NOT NULL, luc INTEGER NOT NULL, rev INTEGER NOT NULL,
  PRIMARY KEY (sbd, cau)) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS tra_loi_muon (
  sbd TEXT NOT NULL, cau INTEGER NOT NULL, gia_tri TEXT NOT NULL, lan INTEGER NOT NULL, luc INTEGER NOT NULL, xu_ly INTEGER NOT NULL DEFAULT 0, rev INTEGER NOT NULL,
  PRIMARY KEY (sbd, cau)) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS nhat_ky (
  id INTEGER PRIMARY KEY, luc INTEGER NOT NULL, sbd TEXT NOT NULL, nguoi TEXT NOT NULL, loai TEXT NOT NULL, chi_tiet TEXT NOT NULL, rev INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS tep_nop (
  id TEXT PRIMARY KEY, sbd TEXT NOT NULL, cau INTEGER NOT NULL, ten TEXT NOT NULL, co INTEGER NOT NULL, luc INTEGER NOT NULL, bo INTEGER NOT NULL DEFAULT 0, rev INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS tep_du_lieu (id TEXT PRIMARY KEY, du_lieu BLOB NOT NULL); -- chép sang máy dự phòng riêng, từng tệp một
CREATE TABLE IF NOT EXISTS diem_tay (
  sbd TEXT NOT NULL, cau INTEGER NOT NULL, diem REAL, nhan_xet TEXT NOT NULL, nguoi TEXT NOT NULL, luc INTEGER NOT NULL, rev INTEGER NOT NULL,
  dat TEXT NOT NULL DEFAULT '', -- các tiêu chí đã tích, dạng "0,2,3"
  PRIMARY KEY (sbd, cau)) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS phieu_in (sbd TEXT PRIMARY KEY, luc INTEGER NOT NULL, lan INTEGER NOT NULL, rev INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS i5 ON tep_nop(rev);
CREATE INDEX IF NOT EXISTS i6 ON diem_tay(rev);
CREATE INDEX IF NOT EXISTS i7 ON phieu_in(rev);
CREATE INDEX IF NOT EXISTS i1 ON bai_thi(rev);
CREATE INDEX IF NOT EXISTS i2 ON cau_tra_loi(rev);
CREATE INDEX IF NOT EXISTS i3 ON tra_loi_muon(rev);
CREATE INDEX IF NOT EXISTS i4 ON nhat_ky(rev);
CREATE TRIGGER IF NOT EXISTS nk_sua BEFORE UPDATE ON nhat_ky BEGIN SELECT RAISE(ABORT, 'nhật ký chỉ thêm, không sửa'); END;
CREATE TRIGGER IF NOT EXISTS nk_xoa BEFORE DELETE ON nhat_ky BEGIN SELECT RAISE(ABORT, 'nhật ký chỉ thêm, không xóa'); END;
`

const (
	sqlLuu = `INSERT INTO cau_tra_loi (sbd, cau, gia_tri, lan, luc, rev) VALUES (?,?,?,?,?,?)
ON CONFLICT (sbd, cau) DO UPDATE SET gia_tri=excluded.gia_tri, lan=excluded.lan, luc=excluded.luc, rev=excluded.rev WHERE excluded.lan > lan`
	sqlMuon = `INSERT INTO tra_loi_muon (sbd, cau, gia_tri, lan, luc, xu_ly, rev) VALUES (?,?,?,?,?,0,?)
ON CONFLICT (sbd, cau) DO UPDATE SET gia_tri=excluded.gia_tri, lan=excluded.lan, luc=excluded.luc, xu_ly=0, rev=excluded.rev WHERE excluded.lan > lan`
	sqlNhatKy = `INSERT INTO nhat_ky (luc, sbd, nguoi, loai, chi_tiet, rev) VALUES (?,?,?,?,?,?)`
)

var (
	errDaDong     = errors.New("kỳ thi đã đóng")
	ErrCanChepLai = errors.New("bản sao không còn khớp, cần chép lại từ đầu")
)

// BanSao là ca thi trên máy dự phòng: chỉ nhận thay đổi, chưa phục vụ ai.
type BanSao struct {
	k  *kho
	du map[string]bool // các tệp nộp đã chép đủ, để khỏi hỏi ổ đĩa mỗi lượt
}

func MoBanSao(f string) (*BanSao, error) {
	k, err := moKho(f)
	if err != nil {
		return nil, err
	}
	k.donTep() // phần đang chép dở thì giữ để chép tiếp
	return &BanSao{k: k}, nil
}

func (b *BanSao) Rev() int64                { return b.k.revHienTai() }
func (b *BanSao) ApDung(g GoiThayDoi) error { return b.k.apDung(g) }
func (b *BanSao) Dong()                     { b.k.dong() }

// viec là một thay đổi. sau() chạy đúng thứ tự, chỉ sau khi dữ liệu đã nằm trên đĩa.
type viec struct {
	lam func(tx *sql.Tx, rev int64) error
	sau func()
	loi chan error
}

type kho struct {
	ghi, doc *sql.DB
	luu      *sql.Stmt

	mu   sync.Mutex
	hang []*viec
	co   chan struct{}
	tat  chan struct{}
	xong chan struct{}
	het  bool
	rev  int64 // chỉ goroutine ghi (hoặc máy dự phòng) thay đổi

	dirTep string // nơi giữ tệp học sinh nộp
	boTam  bool   // các phần gửi dở không dùng tiếp được sau khi mở lại
}

func moDB(f string, toiDa int) (*sql.DB, error) {
	db, err := driver.Open(f, func(c *sqlite3.Conn) error {
		// synchronous=FULL: mỗi lần commit đều ép dữ liệu xuống đĩa thật, chịu được mất điện.
		return c.Exec(`PRAGMA busy_timeout=10000; PRAGMA journal_mode=WAL; PRAGMA synchronous=FULL; PRAGMA foreign_keys=ON;`)
	})
	if err == nil {
		db.SetMaxOpenConns(toiDa)
		db.SetMaxIdleConns(toiDa)
	}
	return db, err
}

func moKho(f string) (*kho, error) {
	g, err := moDB(f, 1)
	if err != nil {
		return nil, err
	}
	k := &kho{dirTep: thuMucTep(f), ghi: g, co: make(chan struct{}, 1), tat: make(chan struct{}), xong: make(chan struct{})}
	if _, err = g.Exec(luocDo); err == nil {
		err = errors.Join(themCot(g, "diem_tay", "dat", "TEXT NOT NULL DEFAULT ''"), // ca tạo từ bản 3.6
			themCot(g, "ca_thi", "han_vao", "INTEGER NOT NULL DEFAULT 0"), themCot(g, "bai_thi", "bat_dau", "INTEGER NOT NULL DEFAULT 0"), // ca tạo từ bản 3.10
			themCot(g, "bai_thi", "phan1_luc", "INTEGER NOT NULL DEFAULT 0")) // ca tạo từ bản 3.13
	}
	if err == nil {
		if k.luu, err = g.Prepare(sqlLuu); err == nil {
			if err = g.QueryRow("SELECT rev FROM so_rev").Scan(&k.rev); err == nil {
				k.doc, err = moDB(f, 2)
			}
		}
	}
	if err != nil {
		g.Close()
		return nil, err
	}
	go k.vongGhi()
	return k, nil
}

// themCot thêm một cột vào bảng của ca thi cũ. Cột có rồi thì thôi.
func themCot(db *sql.DB, bang, cot, kieu string) error {
	n := 0
	if err := db.QueryRow("SELECT count(*) FROM pragma_table_info(?) WHERE name=?", bang, cot).Scan(&n); err != nil || n > 0 {
		return err
	}
	_, err := db.Exec("ALTER TABLE " + bang + " ADD COLUMN " + cot + " " + kieu)
	return err
}

func (k *kho) dong() {
	k.mu.Lock()
	if k.het {
		k.mu.Unlock()
		return
	}
	k.het = true
	k.mu.Unlock()
	close(k.tat)
	<-k.xong
	k.luu.Close()
	k.doc.Close()
	k.ghi.Close()
}

// Rev là số thứ tự lần ghi gần nhất của ca thi.
func (c *Ca) Rev() int64 { return c.kho.revHienTai() }

func (k *kho) revHienTai() int64 {
	var r int64
	k.doc.QueryRow("SELECT rev FROM so_rev").Scan(&r)
	return r
}

// xep đưa việc vào hàng, không bao giờ chờ, nên gọi được khi đang giữ khóa của một bài thi.
func (k *kho) xep(lam func(*sql.Tx, int64) error, sau func()) <-chan error {
	v := &viec{lam, sau, make(chan error, 1)}
	k.mu.Lock()
	if k.het {
		v.loi <- errDaDong
	} else {
		k.hang = append(k.hang, v)
	}
	k.mu.Unlock()
	select {
	case k.co <- struct{}{}:
	default:
	}
	return v.loi
}

func (k *kho) vongGhi() {
	defer close(k.xong)
	for {
		select {
		case <-k.co:
			time.Sleep(gomLo)
			k.ghiHet()
		case <-k.tat:
			k.ghiHet()
			return
		}
	}
}

func (k *kho) ghiHet() {
	k.mu.Lock()
	lo := k.hang
	k.hang = nil
	k.mu.Unlock()
	if len(lo) == 0 {
		return
	}
	if err := k.ghiLo(lo); err != nil {
		// Một việc hỏng không được kéo theo cả lô: ghi lại từng việc một.
		for _, v := range lo {
			err := k.ghiLo([]*viec{v})
			if err == nil && v.sau != nil {
				v.sau()
			}
			v.loi <- err
		}
		return
	}
	for _, v := range lo {
		if v.sau != nil {
			v.sau()
		}
		v.loi <- nil
	}
}

func (k *kho) ghiLo(lo []*viec) error {
	tx, err := k.ghi.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, v := range lo {
		if err := v.lam(tx, k.rev+1); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("UPDATE so_rev SET rev=?", k.rev+1); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	k.rev++
	return nil
}

// Các bảng chép sang máy dự phòng, theo số rev tăng dần.
var bangChep = []struct{ ten, cot, khoa string }{
	{"ca_thi", "id, vo, trang_thai, bat_dau, ket_thuc, khoa_mo, dap_an, rev, han_vao", ""},
	{"bai_thi", "sbd, phien, phien_so, may, ip, cong_gio, nop_luc, nop_kieu, roi_man_hinh, diem, rev, bat_dau, phan1_luc", ""},
	{"cau_tra_loi", "sbd, cau, gia_tri, lan, luc, rev", ""},
	{"tra_loi_muon", "sbd, cau, gia_tri, lan, luc, xu_ly, rev", ""},
	{"nhat_ky", "id, luc, sbd, nguoi, loai, chi_tiet, rev", ""},
	{"tep_nop", "id, sbd, cau, ten, co, luc, bo, rev", ""},
	{"diem_tay", "sbd, cau, diem, nhan_xet, nguoi, luc, rev, dat", ""},
	{"phieu_in", "sbd, luc, lan, rev", ""},
}

// GoiThayDoi chứa mọi dòng đổi sau một số rev; áp lại nhiều lần vẫn ra cùng kết quả.
type GoiThayDoi struct {
	Ban  string             `json:"ban"` // nhận diện file gốc, để không trộn hai lần nạp gói khác nhau
	Tu   int64              `json:"tu"`
	Den  int64              `json:"den"`
	Dong map[string][][]any `json:"dong"`
}

func (k *kho) thayDoi(tu int64) (g GoiThayDoi, err error) {
	g = GoiThayDoi{Tu: tu, Dong: map[string][][]any{}}
	tx, err := k.doc.Begin()
	if err != nil {
		return g, err
	}
	defer tx.Rollback()
	if err = tx.QueryRow("SELECT rev, ban FROM so_rev").Scan(&g.Den, &g.Ban); err != nil || g.Den <= tu {
		return g, err
	}
	for _, b := range bangChep {
		ds, err := docHang(tx, "SELECT "+b.cot+" FROM "+b.ten+" WHERE rev > ?", tu)
		if err != nil {
			return g, err
		}
		if len(ds) > 0 {
			g.Dong[b.ten] = ds
		}
	}
	return g, nil
}

func docHang(tx *sql.Tx, q string, a ...any) ([][]any, error) {
	r, err := tx.Query(q, a...)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	cot, _ := r.Columns()
	var ds [][]any
	for r.Next() {
		h, p := make([]any, len(cot)), make([]any, len(cot))
		for i := range h {
			p[i] = &h[i]
		}
		if err := r.Scan(p...); err != nil {
			return nil, err
		}
		ds = append(ds, h)
	}
	return ds, r.Err()
}

// apDung ghi thay đổi nhận từ máy chính. Chỉ dùng trên máy dự phòng.
func (k *kho) apDung(g GoiThayDoi) error {
	var ban string
	if err := k.doc.QueryRow("SELECT ban FROM so_rev").Scan(&ban); err != nil {
		return err
	}
	if g.Ban != ban || g.Tu > k.rev || g.Den < k.rev {
		return ErrCanChepLai
	}
	if g.Den == k.rev {
		return nil
	}
	tx, err := k.ghi.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, b := range bangChep {
		dau := "INSERT OR REPLACE INTO "
		if b.ten == "nhat_ky" {
			dau = "INSERT OR IGNORE INTO "
		}
		for _, h := range g.Dong[b.ten] {
			for i, v := range h { // số qua JSON về lại số nguyên
				if n, ok := v.(json.Number); ok {
					if x, err := n.Int64(); err == nil {
						h[i] = x
					} else {
						h[i], _ = n.Float64()
					}
				}
			}
			if _, err := tx.Exec(dau+b.ten+" ("+b.cot+") VALUES (?"+dauHoi(len(h)-1)+")", h...); err != nil {
				return err
			}
		}
	}
	if len(g.Dong["tep_nop"]) > 0 { // tệp em đã bỏ thì bản sao cũng không giữ
		if _, err := tx.Exec("DELETE FROM tep_du_lieu WHERE id IN (SELECT id FROM tep_nop WHERE bo=1)"); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("UPDATE so_rev SET rev=?", g.Den); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	k.rev = g.Den
	for _, h := range g.Dong["tep_nop"] { // id, sbd, cau, ten, co, luc, bo, rev
		if id, ok := h[0].(string); ok && maTepHopLe(id) && fmt.Sprint(h[6]) == "1" {
			os.Remove(k.tepDia(id))
			os.Remove(k.tepDia(id) + duoiTam)
		}
	}
	return nil
}

func dauHoi(n int) string {
	b := make([]byte, 0, 2*n)
	for ; n > 0; n-- {
		b = append(b, ',', '?')
	}
	return string(b)
}
