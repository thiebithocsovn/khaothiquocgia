// Package trungtam là phần của trung tâm: soạn đề, trộn mã, đóng gói cho trường, gộp kết quả.
package trungtam

import (
	crand "crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

const luocDo = `
CREATE TABLE IF NOT EXISTS ky_thi (
  id TEXT PRIMARY KEY, ten TEXT NOT NULL, mon TEXT NOT NULL, gio_du_kien INTEGER NOT NULL, thoi_luong INTEGER NOT NULL,
  so_ma_de INTEGER NOT NULL, ma_de_dau INTEGER NOT NULL, tao_luc INTEGER NOT NULL,
  cau_hoi BLOB, da_tron INTEGER NOT NULL DEFAULT 0, de BLOB, dap_an BLOB, ma_mo_de TEXT NOT NULL DEFAULT '', ma_dap_an TEXT NOT NULL DEFAULT '',
  khoa_cong BLOB NOT NULL, khoa_rieng BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS truong (
  ky TEXT NOT NULL REFERENCES ky_thi(id) ON DELETE CASCADE, ma TEXT NOT NULL, ten TEXT NOT NULL, ma_nap TEXT NOT NULL DEFAULT '',
  khoa_cong BLOB NOT NULL, khoa_rieng BLOB NOT NULL, nhap_luc INTEGER NOT NULL DEFAULT 0, xuat_luc INTEGER NOT NULL DEFAULT 0,
  tep BLOB, -- file kết quả nguyên bản, có cả nhật ký phòng thi, giữ để tra lại
  PRIMARY KEY (ky, ma));
CREATE TABLE IF NOT EXISTS thi_sinh (
  ky TEXT NOT NULL REFERENCES ky_thi(id) ON DELETE CASCADE, sbd TEXT NOT NULL, ho_ten TEXT NOT NULL, ngay_sinh TEXT, lop TEXT, truong TEXT NOT NULL, phong TEXT,
  ma_de_dat TEXT NOT NULL, ma_de TEXT NOT NULL DEFAULT '', ma_rieng TEXT NOT NULL, anh BLOB, PRIMARY KEY (ky, sbd));
CREATE TABLE IF NOT EXISTS ket_qua (
  ky TEXT NOT NULL REFERENCES ky_thi(id) ON DELETE CASCADE, sbd TEXT NOT NULL, bai TEXT NOT NULL, diem REAL NOT NULL, PRIMARY KEY (ky, sbd));
CREATE TABLE IF NOT EXISTS chia_de ( -- đề được chia cho ai: một người, cả trường, hay mọi giáo viên
  ky TEXT NOT NULL REFERENCES ky_thi(id) ON DELETE CASCADE, loai TEXT NOT NULL, den TEXT NOT NULL,
  nguoi TEXT NOT NULL, luc INTEGER NOT NULL, loi_nhan TEXT NOT NULL DEFAULT '', PRIMARY KEY (ky, loai, den));
CREATE TABLE IF NOT EXISTS chia_ban ( -- ai đã lấy bản riêng nào từ đề được chia
  ky TEXT NOT NULL REFERENCES ky_thi(id) ON DELETE CASCADE, nguoi TEXT NOT NULL, ban TEXT NOT NULL REFERENCES ky_thi(id) ON DELETE CASCADE, luc INTEGER NOT NULL,
  PRIMARY KEY (ky, nguoi));
CREATE TABLE IF NOT EXISTS chia_xem (nguoi TEXT PRIMARY KEY, luc INTEGER NOT NULL);
`

type TrungTam struct {
	db *sql.DB
	mu sync.Mutex // mỗi lúc một thay đổi
}

type KyThi struct {
	ID        string    `json:"id"`
	Chu       string    `json:"chu"` // tài khoản giáo viên tạo kỳ thi
	Ten       string    `json:"ten"`
	Mon       string    `json:"mon"`
	GioDuKien time.Time `json:"gio_du_kien"`
	ThoiLuong int64     `json:"thoi_luong"`
	SoMaDe    int       `json:"so_ma_de"`
	MaDeDau   int       `json:"ma_de_dau"`
	DaTron    bool      `json:"da_tron"`
	CaiDat    CaiDat    `json:"cai_dat"`
	Ban       int64     `json:"ban"` // tăng sau mỗi thay đổi, để cửa sổ khác biết mà đọc lại

	SoCau     int              `json:"so_cau"`
	SoLoai    map[Loai]int     `json:"so_loai"`
	DiemLoai  map[Loai]float64 `json:"diem_loai"`
	LechBuoc  []int            `json:"lech_buoc"` // các câu có điểm không theo bước 0,25
	cauMoi    bool             // có câu thực hành soạn theo cách của bản 3.7
	VanDe     string           `json:"van_de"` // vân tay của phần câu hỏi, để trang biết có phải tải lại đề không
	TongDiem  float64          `json:"tong_diem"`
	LoiCauHoi []string         `json:"loi_cau_hoi"`
	Truong    []Truong         `json:"truong"`
	Lop       []LopThi         `json:"lop"`
}

type Truong struct {
	Ma      string `json:"ma"`
	Ten     string `json:"ten"`
	SoEm    int    `json:"so_em"`
	SoPhong int    `json:"so_phong"`
	NhapLuc int64  `json:"nhap_luc"`
	SoBai   int    `json:"so_bai"`
}

type CacMa struct {
	MoDe  string            `json:"mo_de"`
	DapAn string            `json:"dap_an"`
	Nap   map[string]string `json:"nap"`
}

func Mo(f string) (*TrungTam, error) {
	db, err := driver.Open(f, func(c *sqlite3.Conn) error {
		return c.Exec("PRAGMA busy_timeout=10000; PRAGMA journal_mode=WAL; PRAGMA synchronous=FULL; PRAGMA foreign_keys=ON;")
	})
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(3)
	if _, err := db.Exec(luocDo); err != nil {
		db.Close()
		return nil, err
	}
	for _, c := range []struct{ ten, kieu string }{ // dữ liệu tạo từ các bản trước chưa có những cột này
		{"chu", "TEXT NOT NULL DEFAULT ''"}, {"cai_dat", "TEXT NOT NULL DEFAULT ''"}, {"ban", "INTEGER NOT NULL DEFAULT 0"},
	} {
		var co int
		db.QueryRow("SELECT count(*) FROM pragma_table_info('ky_thi') WHERE name=?", c.ten).Scan(&co)
		if co > 0 {
			continue
		}
		if _, err := db.Exec("ALTER TABLE ky_thi ADD COLUMN " + c.ten + " " + c.kieu); err != nil {
			db.Close()
			return nil, err
		}
	}
	for _, cu := range []string{"Ca thi mới", "Ca thi thử"} { // tên mặc định của các bản trước
		if _, err := db.Exec("UPDATE ky_thi SET ten=? WHERE ten=?", TenKyThi(cu), cu); err != nil {
			db.Close()
			return nil, err
		}
	}
	return &TrungTam{db: db}, nil
}

func (t *TrungTam) Dong() { t.db.Close() }

func (t *TrungTam) giaoDich(f func(tx *sql.Tx) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	tx, err := t.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// doiKy là một thay đổi của một kỳ thi: làm xong thì số phiên bản tăng một.
func (t *TrungTam) doiKy(id string, f func(tx *sql.Tx) error) error {
	return t.giaoDich(func(tx *sql.Tx) error {
		if err := f(tx); err != nil {
			return err
		}
		_, err := tx.Exec("UPDATE ky_thi SET ban=ban+1 WHERE id=?", id)
		return err
	})
}

// Ban trả về số phiên bản hiện tại của một kỳ thi.
func (t *TrungTam) Ban(id string) (n int64, err error) {
	err = t.db.QueryRow("SELECT ban FROM ky_thi WHERE id=?", id).Scan(&n)
	return
}

func ghiCaiDat(c CaiDat) string {
	if c == (CaiDat{}) {
		return ""
	}
	b, _ := json.Marshal(c)
	return string(b)
}

func (k *KyThi) kiem() error {
	k.Ten, k.Mon = strings.TrimSpace(k.Ten), strings.TrimSpace(k.Mon)
	switch {
	case k.Ten == "":
		return errors.New("kỳ thi chưa có tên")
	case k.ThoiLuong < 60 || k.ThoiLuong > 6*3600:
		return errors.New("thời gian làm bài phải từ 1 đến 360 phút")
	case k.SoMaDe < 1 || k.SoMaDe > 48:
		return errors.New("số mã đề phải từ 1 đến 48")
	case k.MaDeDau < 1 || k.MaDeDau > 9000:
		return errors.New("mã đề đầu tiên không hợp lệ")
	case k.CaiDat.LoaiHinh != "" && k.CaiDat.LoaiHinh != TaiTruong:
		return errors.New("không có loại hình khảo thí này")
	case len([]rune(k.Ten)) > 200 || len([]rune(k.Mon)) > 100 || len([]rune(k.CaiDat.Phieu.Truong)) > 120 || len([]rune(k.CaiDat.Phieu.GiamThi)) > 120:
		return errors.New("nội dung nhập quá dài")
	}
	return nil
}

func (t *TrungTam) TaoKy(k KyThi) (string, error) {
	if err := k.kiem(); err != nil {
		return "", err
	}
	id := fmt.Sprintf("%s%x", k.GioDuKien.Format("060102"), matma.NgauNhien(4))
	cong, rieng := goi.TaoKhoaTrungTam()
	return id, t.giaoDich(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO ky_thi (id, ten, mon, gio_du_kien, thoi_luong, so_ma_de, ma_de_dau, tao_luc, khoa_cong, khoa_rieng, chu, cai_dat) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)",
			id, k.Ten, k.Mon, k.GioDuKien.Unix(), k.ThoiLuong, k.SoMaDe, k.MaDeDau, time.Now().Unix(), cong, rieng, k.Chu, ghiCaiDat(k.CaiDat))
		return err
	})
}

// SuaKy đổi các thông tin cơ bản, giữ nguyên phần cài đặt.
func (t *TrungTam) SuaKy(k KyThi) error {
	_, err := t.SuaMot(k.ID, func(x *KyThi) error {
		x.Ten, x.Mon, x.GioDuKien, x.ThoiLuong, x.SoMaDe, x.MaDeDau = k.Ten, k.Mon, k.GioDuKien, k.ThoiLuong, k.SoMaDe, k.MaDeDau
		return nil
	})
	return err
}

// MucSua cho biết một lần sửa đã đụng tới đâu.
type MucSua int

const (
	KhongDoi MucSua = iota
	DoiPhieu        // chỉ đổi cách in phiếu nộp bài, không ảnh hưởng đến đề
	DoiThongTin
)

// SuaMot đọc kỳ thi, cho f sửa rồi ghi lại trong cùng một lượt khóa, nên hai cửa sổ sửa hai trường khác nhau
// thì cả hai cùng được giữ. Gói đã xuất mang thông tin cũ nên phải xuất lại; đổi số mã đề thì phải trộn lại.
func (t *TrungTam) SuaMot(id string, f func(k *KyThi) error) (muc MucSua, err error) {
	err = t.giaoDich(func(tx *sql.Tx) error {
		k, err := t.thongTin(tx, id)
		if err != nil {
			return err
		}
		cu := *k
		if err := f(k); err != nil {
			return err
		}
		if err := k.kiem(); err != nil {
			return err
		}
		k.GioDuKien = time.Unix(k.GioDuKien.Unix(), 0)
		giong := func(a, b KyThi) bool {
			return a.Ten == b.Ten && a.Mon == b.Mon && a.GioDuKien.Equal(b.GioDuKien) && a.ThoiLuong == b.ThoiLuong && a.SoMaDe == b.SoMaDe && a.MaDeDau == b.MaDeDau && a.CaiDat == b.CaiDat
		}
		if giong(cu, *k) {
			return nil
		}
		x := cu
		x.CaiDat.Phieu = k.CaiDat.Phieu
		muc = DoiThongTin
		if giong(x, *k) {
			muc = DoiPhieu
		}
		_, err = tx.Exec(`UPDATE ky_thi SET da_tron = CASE WHEN so_ma_de=?1 AND ma_de_dau=?2 THEN da_tron ELSE 0 END,
			ten=?3, mon=?4, gio_du_kien=?5, thoi_luong=?6, so_ma_de=?1, ma_de_dau=?2, cai_dat=?8, ban=ban+1 WHERE id=?7`, k.SoMaDe, k.MaDeDau, k.Ten, k.Mon, k.GioDuKien.Unix(), k.ThoiLuong, id, ghiCaiDat(k.CaiDat))
		return err
	})
	if err != nil {
		muc = KhongDoi
	}
	return
}

// thongTin đọc phần thông tin của kỳ thi, chưa mở nội dung đề.
func (t *TrungTam) thongTin(q interface {
	QueryRow(string, ...any) *sql.Row
}, id string) (*KyThi, error) {
	k := &KyThi{ID: id, LoiCauHoi: []string{}, Truong: []Truong{}, SoLoai: map[Loai]int{}, DiemLoai: map[Loai]float64{}, LechBuoc: []int{}}
	var gio int64
	var cd string
	err := q.QueryRow("SELECT ten, mon, gio_du_kien, thoi_luong, so_ma_de, ma_de_dau, da_tron, chu, cai_dat, ban FROM ky_thi WHERE id=?", id).
		Scan(&k.Ten, &k.Mon, &gio, &k.ThoiLuong, &k.SoMaDe, &k.MaDeDau, &k.DaTron, &k.Chu, &cd, &k.Ban)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errKhongCoKy
	}
	if err == nil && cd != "" {
		err = json.Unmarshal([]byte(cd), &k.CaiDat)
	}
	if err != nil {
		return nil, err
	}
	k.GioDuKien = time.Unix(gio, 0)
	return k, nil
}

// ThongTin đọc nhanh tên, giờ và cài đặt, không đếm câu hỏi hay học sinh.
func (t *TrungTam) ThongTin(id string) (*KyThi, error) { return t.thongTin(t.db, id) }

var errKhongCoKy = errors.New("không có kỳ thi này")

func (t *TrungTam) XoaKy(id string) error {
	return t.giaoDich(func(tx *sql.Tx) error { _, err := tx.Exec("DELETE FROM ky_thi WHERE id=?", id); return err })
}

// MucKy là một dòng trong danh sách kỳ thi, đọc nhanh, không mở nội dung đề.
type MucKy struct {
	ID        string    `json:"id"`
	Chu       string    `json:"chu"`
	Ten       string    `json:"ten"`
	Mon       string    `json:"mon"`
	GioDuKien time.Time `json:"gio_du_kien"`
	ThoiLuong int64     `json:"thoi_luong"`
	DaTron    bool      `json:"da_tron"`
	SoCau     int       `json:"so_cau"`
	SoEm      int       `json:"so_em"`
	SoTruong  int       `json:"so_truong"`
	SoLop     int       `json:"so_lop"`  // số lớp được gán đề, chỉ đếm khi mỗi lớp là một ca riêng
	DaNhap    int       `json:"da_nhap"` // số trường đã có kết quả
}

// CacKy liệt kê kỳ thi của các tài khoản, mới nhất trước; chu là nil thì mọi kỳ thi.
func (t *TrungTam) CacKy(chu []string) ([]MucKy, error) {
	var loc any
	if chu != nil {
		b, _ := json.Marshal(chu)
		loc = string(b)
	}
	r, err := t.db.Query(`SELECT id, chu, ten, mon, gio_du_kien, thoi_luong, da_tron, coalesce(json_array_length(CAST(cau_hoi AS TEXT)), 0),
		(SELECT count(*) FROM thi_sinh s WHERE s.ky=k.id), (SELECT count(*) FROM truong t WHERE t.ky=k.id), (SELECT count(*) FROM truong t WHERE t.ky=k.id AND nhap_luc>0),
		CASE WHEN cai_dat LIKE '%"theo_lop":true%' THEN (SELECT count(DISTINCT upper(replace(coalesce(lop, ''), ' ', ''))) FROM thi_sinh s WHERE s.ky=k.id) ELSE 0 END
		FROM ky_thi k WHERE ?1 IS NULL OR chu IN (SELECT value FROM json_each(?1)) ORDER BY tao_luc DESC, id DESC`, loc)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	ds := []MucKy{}
	for r.Next() {
		var k MucKy
		var gio int64
		if err := r.Scan(&k.ID, &k.Chu, &k.Ten, &k.Mon, &gio, &k.ThoiLuong, &k.DaTron, &k.SoCau, &k.SoEm, &k.SoTruong, &k.DaNhap, &k.SoLop); err != nil {
			return nil, err
		}
		k.GioDuKien = time.Unix(gio, 0)
		ds = append(ds, k)
	}
	return ds, r.Err()
}

// Chu trả về tài khoản tạo kỳ thi.
func (t *TrungTam) Chu(id string) (string, error) {
	var c string
	err := t.db.QueryRow("SELECT chu FROM ky_thi WHERE id=?", id).Scan(&c)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errors.New("không có kỳ thi này")
	}
	return c, err
}

// NhanBan tạo kỳ thi mới dùng lại bộ câu hỏi, để thi lại với danh sách khác.
func (t *TrungTam) NhanBan(id, chu string) (string, error) {
	k, err := t.Ky(id)
	if err != nil {
		return "", err
	}
	k.Chu, k.Ten = chu, k.Ten+" (bản sao)"
	return t.chepDe(k)
}

// chepDe lập kỳ thi mới theo k, câu hỏi lấy từ chính kỳ k.ID. Không chép danh sách học sinh, mã đề và điểm.
func (t *TrungTam) chepDe(k *KyThi) (string, error) {
	id := k.ID
	moi, err := t.TaoKy(*k)
	if err != nil {
		return "", err
	}
	return moi, t.doiKy(moi, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE ky_thi SET cau_hoi=(SELECT cau_hoi FROM ky_thi WHERE id=?) WHERE id=?", id, moi)
		return err
	})
}

func (t *TrungTam) Ky(id string) (*KyThi, error) {
	k, err := t.thongTin(t.db, id)
	if err != nil {
		return nil, err
	}
	ds, err := t.CauHoi(id)
	if err != nil {
		return nil, err
	}
	k.SoCau, k.TongDiem = len(ds), TongDiem(ds)
	v := sha256.New()
	for _, c := range ds {
		fmt.Fprintf(v, "%s.%d.%d|", c.ID, c.Lan, c.So)
		k.SoLoai[c.Loai]++
		k.DiemLoai[c.Loai] += c.Diem
		k.cauMoi = k.cauMoi || c.Nop != "" || len(c.Y) > 0
		if !DungBuoc(c.Diem) {
			k.LechBuoc = append(k.LechBuoc, c.So)
		}
	}
	k.VanDe = hex.EncodeToString(v.Sum(nil)[:8])
	if l := KiemTra(ds); l != nil {
		k.LoiCauHoi = l
	}
	r, err := t.db.Query(`SELECT ma, ten, nhap_luc, (SELECT count(*) FROM thi_sinh s WHERE s.ky=t.ky AND s.truong=t.ma),
		(SELECT count(DISTINCT phong) FROM thi_sinh s WHERE s.ky=t.ky AND s.truong=t.ma),
		(SELECT count(*) FROM thi_sinh s JOIN ket_qua q ON q.ky=s.ky AND q.sbd=s.sbd WHERE s.ky=t.ky AND s.truong=t.ma) FROM truong t WHERE ky=? ORDER BY ma`, id)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	for r.Next() {
		var x Truong
		if err := r.Scan(&x.Ma, &x.Ten, &x.NhapLuc, &x.SoEm, &x.SoPhong, &x.SoBai); err != nil {
			return nil, err
		}
		k.Truong = append(k.Truong, x)
	}
	if err := r.Err(); err != nil {
		return nil, err
	}
	k.Lop, err = t.cacLop(id)
	return k, err
}

func (t *TrungTam) coKetQua(tx *sql.Tx, id string) error {
	var n int
	if err := tx.QueryRow("SELECT count(*) FROM ket_qua WHERE ky=?", id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return errors.New("kỳ thi này đã có kết quả, không đổi đề hay danh sách được nữa")
	}
	return nil
}

func (t *TrungTam) NhapThiSinh(id string, f io.Reader) (int, error) {
	ds, err := excel.DocThiSinh(f)
	if err != nil {
		return 0, err
	}
	ten := map[string]string{}
	for i := range ds {
		s := &ds[i]
		if s.Truong == "" {
			s.Truong = "TRUONG"
		}
		if s.Phong == "" {
			s.Phong = "1"
		}
		if ten[s.Truong] == "" {
			ten[s.Truong] = s.TenTruong
		}
		if s.MaRieng == "" {
			s.MaRieng = matma.ChuSo(6)
		}
	}
	return len(ds), t.doiKy(id, func(tx *sql.Tx) error {
		if err := t.coKetQua(tx, id); err != nil {
			return err
		}
		for _, q := range []string{"DELETE FROM thi_sinh WHERE ky=?", "DELETE FROM truong WHERE ky=?", "UPDATE ky_thi SET da_tron=0 WHERE id=?"} {
			if _, err := tx.Exec(q, id); err != nil {
				return err
			}
		}
		for ma, x := range ten {
			if x == "" {
				x = ma
				if ma == "TRUONG" {
					x = "Trường tổ chức thi"
				}
			}
			k := goi.TaoKhoaTruong()
			if _, err := tx.Exec("INSERT INTO truong (ky, ma, ten, khoa_cong, khoa_rieng) VALUES (?,?,?,?,?)", id, ma, x, k.Cong, k.Rieng); err != nil {
				return err
			}
		}
		st, err := tx.Prepare("INSERT INTO thi_sinh (ky, sbd, ho_ten, ngay_sinh, lop, truong, phong, ma_de_dat, ma_rieng, anh) VALUES (?,?,?,?,?,?,?,?,?,?)")
		if err != nil {
			return err
		}
		defer st.Close()
		for _, s := range ds {
			if _, err := st.Exec(id, s.SBD, s.HoTen, s.NgaySinh, s.Lop, s.Truong, s.Phong, s.MaDe, s.MaRieng, s.Anh); err != nil {
				return err
			}
		}
		return nil
	})
}

// ThiSinh liệt kê theo trường, phòng, số báo danh. truong trống là mọi trường.
func (t *TrungTam) ThiSinh(id, truong string, coAnh bool) ([]ThiSinh, error) {
	anh := "NULL"
	if coAnh {
		anh = "anh"
	}
	r, err := t.db.Query("SELECT sbd, ho_ten, ngay_sinh, lop, truong, phong, ma_de, ma_rieng, "+anh+" FROM thi_sinh WHERE ky=?1 AND (?2='' OR truong=?2) ORDER BY truong, phong, sbd", id, truong)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	ds := []ThiSinh{}
	for r.Next() {
		var s ThiSinh
		if err := r.Scan(&s.SBD, &s.HoTen, &s.NgaySinh, &s.Lop, &s.Truong, &s.Phong, &s.MaDe, &s.MaRieng, &s.Anh); err != nil {
			return nil, err
		}
		ds = append(ds, s)
	}
	return ds, r.Err()
}

func nguonNgauNhien() *rand.Rand {
	var hat [32]byte
	if _, err := crand.Read(hat[:]); err != nil {
		panic(err)
	}
	return rand.New(rand.NewChaCha8(hat))
}

// Tron tạo các mã đề, chia mã đề cho từng em và sinh mới mọi mã mở.
func (t *TrungTam) Tron(id string) error {
	k, err := t.Ky(id)
	if err != nil {
		return err
	}
	ch, err := t.CauHoi(id)
	if err != nil {
		return err
	}
	if len(ch) == 0 {
		return errors.New("chưa nhập câu hỏi")
	}
	if len(k.LoiCauHoi) > 0 {
		return fmt.Errorf("sửa %d lỗi trong file câu hỏi rồi nhập lại trước khi trộn", len(k.LoiCauHoi))
	}
	ts, err := t.ThiSinh(id, "", false)
	if err != nil {
		return err
	}
	if len(ts) == 0 {
		return errors.New("chưa nhập danh sách thí sinh")
	}
	r := nguonNgauNhien()
	var de []DeThi
	var da []DapAnDe
	var ma []string
	for i := 0; i < k.SoMaDe; i++ {
		m := strconv.Itoa(k.MaDeDau + i)
		x, y := TronDe(ch, m, r)
		de, da, ma = append(de, x), append(da, y), append(ma, m)
	}
	dk, err := goi.KhoaDe(de)
	if err != nil {
		return err
	}
	dj, _ := json.Marshal(dk)
	aj, _ := json.Marshal(da)
	return t.doiKy(id, func(tx *sql.Tx) error {
		if err := t.coKetQua(tx, id); err != nil {
			return err
		}
		dat := map[string]string{}
		q, err := tx.Query("SELECT sbd, ma_de_dat FROM thi_sinh WHERE ky=? AND ma_de_dat<>''", id)
		if err != nil {
			return err
		}
		for q.Next() {
			var s, m string
			q.Scan(&s, &m)
			dat[s] = m
		}
		q.Close()
		// Chia lần lượt theo số báo danh trong từng phòng; điểm bắt đầu của mỗi phòng ngẫu nhiên.
		phong, viTri := "", 0
		for _, s := range ts {
			if p := s.Truong + "\x00" + s.Phong; p != phong {
				phong, viTri = p, r.IntN(len(ma))
			}
			m := ma[viTri%len(ma)]
			viTri++
			if x := dat[s.SBD]; x != "" {
				if !slices.Contains(ma, x) {
					return fmt.Errorf("thí sinh %s được chỉ định mã đề %s, nhưng kỳ thi chỉ có mã %s đến %s", s.SBD, x, ma[0], ma[len(ma)-1])
				}
				m = x
			}
			if _, err := tx.Exec("UPDATE thi_sinh SET ma_de=? WHERE ky=? AND sbd=?", m, id, s.SBD); err != nil {
				return err
			}
		}
		for _, x := range k.Truong {
			if _, err := tx.Exec("UPDATE truong SET ma_nap=? WHERE ky=? AND ma=?", matma.TaoMa(), id, x.Ma); err != nil {
				return err
			}
		}
		_, err = tx.Exec("UPDATE ky_thi SET da_tron=1, de=?, dap_an=?, ma_mo_de=?, ma_dap_an=? WHERE id=?", dj, aj, matma.TaoMa(), matma.TaoMa(), id)
		return err
	})
}

var errChuaTron = errors.New("chưa trộn đề")

func (t *TrungTam) deDapAn(id string) (de []goi.DeCoKhoa, da []DapAnDe, err error) {
	var d, a []byte
	var tron bool
	if err = t.db.QueryRow("SELECT de, dap_an, da_tron FROM ky_thi WHERE id=?", id).Scan(&d, &a, &tron); err != nil {
		return
	}
	if !tron {
		return nil, nil, errChuaTron
	}
	err = errors.Join(json.Unmarshal(d, &de), json.Unmarshal(a, &da))
	return
}

func (t *TrungTam) Ma(id string) (*CacMa, error) {
	c := &CacMa{Nap: map[string]string{}}
	var tron bool
	if err := t.db.QueryRow("SELECT ma_mo_de, ma_dap_an, da_tron FROM ky_thi WHERE id=?", id).Scan(&c.MoDe, &c.DapAn, &tron); err != nil {
		return nil, err
	}
	if !tron {
		return nil, errChuaTron
	}
	r, err := t.db.Query("SELECT ma, ma_nap FROM truong WHERE ky=?", id)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	for r.Next() {
		var a, b string
		r.Scan(&a, &b)
		c.Nap[a] = b
	}
	return c, r.Err()
}

// XemDe trả về một mã đề kèm đáp án để trung tâm soát lại.
func (t *TrungTam) XemDe(id, maDe string) (*DeThi, *DapAnDe, error) {
	de, da, err := t.deDapAn(id)
	if err != nil {
		return nil, nil, err
	}
	for i := range de {
		if de[i].De.MaDe == maDe {
			return &de[i].De, &da[i], nil
		}
	}
	return nil, nil, errors.New("không có mã đề này")
}

// canGiaoDien: trang học sinh trước bản 3.6 bỏ qua ba loại câu mới mà không báo gì, còn bản 3.6 không hiện các ý
// và ô liên kết của câu thực hành, nên phải chặn từ lúc vào phòng. Trang trước bản 3.11 không có nút “Làm bài”,
// trang trước bản 3.14 không biết nộp từng phần.
func (k *KyThi) canGiaoDien() int {
	if k.haiPhan() {
		return GiaoDienHaiPhan
	}
	if !k.CaiDat.GioChung {
		return GiaoDienGioRieng
	}
	if k.cauMoi {
		return 370
	}
	if k.SoLoai[GhepNoi]+k.SoLoai[TuLuan]+k.SoLoai[ThucHanh] > 0 {
		return 360
	}
	return 0
}

// Số bản của trang học sinh: từ bản nào thì có nút “Làm bài”, từ bản nào thì biết nộp phần đầu rồi mới sang phần thực hành.
const (
	GiaoDienGioRieng = 3110
	GiaoDienHaiPhan  = 3140
)

// haiPhan đúng khi đề có câu thực hành lẫn câu loại khác, và thầy cô không chọn cho làm chung.
func (k *KyThi) haiPhan() bool {
	n := k.SoLoai[ThucHanh]
	return !k.CaiDat.ThucHanhChung && n > 0 && n < k.SoCau
}

// Goi đóng gói đề cho một trường. Có ghi lớp thì gói chỉ có học sinh các lớp đó.
func (t *TrungTam) Goi(id, truong string, lop ...string) ([]byte, error) {
	k, err := t.Ky(id)
	if err != nil {
		return nil, err
	}
	de, da, err := t.deDapAn(id)
	if err != nil {
		return nil, err
	}
	ma, err := t.Ma(id)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(k.Truong, func(x Truong) bool { return x.Ma == truong })
	if i < 0 {
		return nil, errors.New("không có trường này")
	}
	var kt, cong []byte
	if err := t.db.QueryRow("SELECT t.khoa_rieng, k.khoa_cong FROM truong t JOIN ky_thi k ON k.id=t.ky WHERE t.ky=? AND t.ma=?", id, truong).Scan(&kt, &cong); err != nil {
		return nil, err
	}
	ts, err := t.ThiSinh(id, truong, true)
	if err != nil {
		return nil, err
	}
	if len(lop) > 0 {
		ts = slices.DeleteFunc(ts, func(s ThiSinh) bool {
			return !slices.ContainsFunc(lop, func(l string) bool { return KhoaLop(l) == KhoaLop(s.Lop) })
		})
	}
	for i := range ts {
		ts[i].Truong = ""
	}
	return goi.Dong(goi.ThongTin{KyThi: id, Ten: k.Ten, Mon: k.Mon, MaTruong: truong, TenTruong: k.Truong[i].Ten, GioDuKien: k.GioDuKien.UTC(), ThoiLuong: k.ThoiLuong, CaiDat: k.CaiDat, GiaoDien: k.canGiaoDien(), GioRieng: !k.CaiDat.GioChung, HaiPhan: k.haiPhan()},
		de, da, ts, goi.Ma{Nap: ma.Nap[truong], MoDe: ma.MoDe, DapAn: ma.DapAn}, kt, cong)
}

type TomTatNhap struct {
	Truong   string `json:"truong"`
	SoBai    int    `json:"so_bai"`
	Vang     int    `json:"vang"`
	LechDiem int    `json:"lech_diem"`
}

// NhapKetQua kiểm chữ ký, tự chấm lại từng bài rồi ghi đè kết quả của các em có trong file.
// Gán theo lớp thì mỗi file chỉ có một lớp, nên không đụng tới điểm của lớp khác.
func (t *TrungTam) NhapKetQua(id string, f []byte) (*TomTatNhap, error) {
	ky, truong, err := goi.DocNhanKetQua(f)
	if err != nil {
		return nil, err
	}
	if ky != id {
		return nil, errors.New("file này thuộc kỳ thi khác")
	}
	var cong, rieng []byte
	var ten string
	var xuatCu int64
	if err := t.db.QueryRow("SELECT t.khoa_cong, k.khoa_rieng, t.ten, t.xuat_luc FROM truong t JOIN ky_thi k ON k.id=t.ky WHERE t.ky=? AND t.ma=?", id, truong).Scan(&cong, &rieng, &ten, &xuatCu); err != nil {
		return nil, fmt.Errorf("kỳ thi này không có trường mã %s", truong)
	}
	kq, err := goi.MoKetQua(f, cong, rieng)
	if err != nil {
		return nil, err
	}
	_, da, err := t.deDapAn(id)
	if err != nil {
		return nil, err
	}
	theo := map[string]DapAnDe{}
	for _, d := range da {
		theo[d.MaDe] = d
	}
	ts, err := t.ThiSinh(id, truong, false)
	if err != nil {
		return nil, err
	}
	maDe := map[string]string{}
	for _, s := range ts {
		maDe[s.SBD] = s.MaDe
	}
	k, err := t.thongTin(t.db, id)
	if err != nil {
		return nil, err
	}
	if kq.XuatLuc.UnixMilli() < xuatCu && len(kq.Bai) >= len(ts) { // file từng lớp thì không so với file của lớp khác
		return nil, fmt.Errorf("file của %s cũ hơn file đã nhập trước đó", ten)
	}
	r := &TomTatNhap{Truong: ten}
	return r, t.doiKy(id, func(tx *sql.Tx) error {
		for _, b := range kq.Bai {
			if maDe[b.SBD] == "" || maDe[b.SBD] != b.MaDe {
				return fmt.Errorf("số báo danh %s trong file không khớp danh sách của trường", b.SBD)
			}
			cham := ChamDu(theo[b.MaDe], b.TraLoi, b.DiemTay, k.CaiDat)
			diem := cham.Diem
			b.ChoCham = len(cham.ChoCham)
			if b.Vang {
				b.ChoCham = 0
				r.Vang++
			} else if math.Abs(diem-b.Diem) > 0.001 {
				r.LechDiem++
			}
			j, _ := json.Marshal(b)
			if _, err := tx.Exec("INSERT OR REPLACE INTO ket_qua VALUES (?,?,?,?)", id, b.SBD, string(j), diem); err != nil {
				return err
			}
			r.SoBai++
		}
		_, err := tx.Exec("UPDATE truong SET nhap_luc=?, xuat_luc=?, tep=? WHERE ky=? AND ma=?", time.Now().UnixMilli(), kq.XuatLuc.UnixMilli(), f, id, truong)
		return err
	})
}

type DongDiem struct {
	SBD        string   `json:"sbd"`
	HoTen      string   `json:"ho_ten"`
	NgaySinh   string   `json:"ngay_sinh"`
	Lop        string   `json:"lop"`
	Truong     string   `json:"truong"`
	Phong      string   `json:"phong"`
	MaDe       string   `json:"ma_de"`
	Diem       *float64 `json:"diem"` // nil: chưa có kết quả
	DiemTruong float64  `json:"diem_truong"`
	Vang       bool     `json:"vang"`
	RoiManHinh int      `json:"roi"`
	ViPham     int      `json:"vi_pham"`
	CongGio    int64    `json:"cong_gio"`
	BaiMuon    bool     `json:"bai_muon"`
	ChoCham    int      `json:"cho_cham,omitempty"` // số câu tự luận, thực hành giáo viên chưa chấm

	bai KetQuaBai
}

func (t *TrungTam) BangDiem(id string) ([]DongDiem, error) {
	r, err := t.db.Query(`SELECT s.sbd, ho_ten, ngay_sinh, lop, t.ten, phong, ma_de, bai, diem FROM thi_sinh s JOIN truong t ON t.ky=s.ky AND t.ma=s.truong
		LEFT JOIN ket_qua q ON q.ky=s.ky AND q.sbd=s.sbd WHERE s.ky=? ORDER BY s.truong, phong, s.sbd`, id)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	ds := []DongDiem{}
	for r.Next() {
		var d DongDiem
		var bai sql.NullString
		var diem sql.NullFloat64
		if err := r.Scan(&d.SBD, &d.HoTen, &d.NgaySinh, &d.Lop, &d.Truong, &d.Phong, &d.MaDe, &bai, &diem); err != nil {
			return nil, err
		}
		if bai.Valid {
			var b KetQuaBai
			if err := json.Unmarshal([]byte(bai.String), &b); err != nil {
				return nil, err
			}
			x := diem.Float64
			d.Diem, d.DiemTruong, d.Vang, d.RoiManHinh, d.ViPham, d.CongGio, d.BaiMuon, d.ChoCham, d.bai = &x, b.Diem, b.Vang, b.RoiManHinh, max(b.ViPham, b.RoiManHinh), b.CongGio, b.BaiMuon, b.ChoCham, b
		}
		ds = append(ds, d)
	}
	return ds, r.Err()
}

func (t *TrungTam) XuatBangDiem(id string) ([]byte, error) {
	k, err := t.Ky(id)
	if err != nil {
		return nil, err
	}
	ds, err := t.BangDiem(id)
	if err != nil {
		return nil, err
	}
	_, da, err := t.deDapAn(id)
	if err != nil {
		return nil, err
	}
	bd := excel.Trang{Ten: "Bảng điểm", Dau: []string{TieuDeBienBan(k.Ten), k.Mon}, TieuDe: []string{"SBD", "Họ và tên", "Ngày sinh", "Lớp", "Trường", "Phòng", "Mã đề", "Điểm", "Lần rời màn hình", "Cảnh báo gian lận", "Cộng giờ (phút)", "Bài muộn"}, Rong: []float64{12, 28, 13, 8, 28, 10, 9, 9, 16, 17, 15, 11}}
	theoCau := map[int][2]int{} // câu gốc -> số em đúng trọn, số em làm
	dapAn := map[string]DapAnDe{}
	for _, d := range da {
		dapAn[d.MaDe] = d
	}
	for _, d := range ds {
		var diem any = "Chưa có"
		if d.Vang {
			diem = "Vắng"
		} else if d.Diem != nil {
			diem = *d.Diem
			tung := ChamDu(dapAn[d.MaDe], d.bai.TraLoi, d.bai.DiemTay, CaiDat{}).TheoCau
			for _, c := range dapAn[d.MaDe].Cau {
				diemCau, co := tung[c.So]
				if !co { // còn chờ chấm tay
					continue
				}
				x := theoCau[c.Goc]
				x[1]++
				if c.Diem > 0 && diemCau == c.Diem {
					x[0]++
				}
				theoCau[c.Goc] = x
			}
		}
		muon := ""
		if d.BaiMuon {
			muon = "Có"
		}
		if x, co := diem.(float64); co && d.ChoCham > 0 {
			diem = fmt.Sprintf("%s (chờ chấm %d câu)", strings.ReplaceAll(strconv.FormatFloat(x, 'f', -1, 64), ".", ","), d.ChoCham)
		}
		bd.Hang = append(bd.Hang, []any{d.SBD, d.HoTen, d.NgaySinh, d.Lop, d.Truong, d.Phong, d.MaDe, diem, d.RoiManHinh, d.ViPham, d.CongGio / 60, muon})
	}
	tk := excel.Trang{Ten: "Theo câu", TieuDe: []string{"Câu gốc", "Số em dự thi", "Số em đúng trọn câu", "Tỉ lệ đúng (%)"}, Rong: []float64{10, 14, 20, 16}}
	var cau []int
	for c := range theoCau {
		cau = append(cau, c)
	}
	sort.Ints(cau)
	for _, c := range cau {
		x := theoCau[c]
		tk.Hang = append(tk.Hang, []any{c, x[1], x[0], math.Round(1000*float64(x[0])/float64(max(1, x[1]))) / 10})
	}
	return excel.Viet(bd, tk, trangDapAn(da)), nil
}

func trangDapAn(da []DapAnDe) excel.Trang {
	t := excel.Trang{Ten: "Đáp án", TieuDe: []string{"Câu"}, Rong: []float64{8}}
	for _, d := range da {
		t.TieuDe = append(t.TieuDe, "Mã "+d.MaDe)
		t.Rong = append(t.Rong, 11)
	}
	for i := range da[0].Cau {
		h := []any{i + 1}
		for _, d := range da {
			h = append(h, strings.ReplaceAll(hienDapAn(d.Cau[i]), "|", " hoặc "))
		}
		t.Hang = append(t.Hang, h)
	}
	return t
}

func hienDapAn(c DapAnCau) string {
	switch {
	case c.Loai == DungSai:
		return strings.ReplaceAll(c.Dung, "D", "Đ")
	case c.Loai == GhepNoi:
		var ds []string
		for i, x := range c.Dung {
			ds = append(ds, fmt.Sprintf("%d-%c", i+1, x))
		}
		return strings.Join(ds, " ")
	case c.Loai.ChamTay():
		return "Chấm tay"
	}
	return c.Dung
}

func (t *TrungTam) XuatDapAn(id string) ([]byte, error) {
	_, da, err := t.deDapAn(id)
	if err != nil {
		return nil, err
	}
	return excel.Viet(trangDapAn(da)), nil
}

// TaoMau dựng sẵn một kỳ thi thử với câu hỏi và danh sách mẫu, đã trộn xong.
func (t *TrungTam) TaoMau(soEm int, chu string, truong ...[2]string) (string, error) {
	id, err := t.TaoKy(KyThi{Chu: chu, Ten: "Kỳ thi thử", Mon: "Toán", GioDuKien: time.Now().Add(15 * time.Minute).Truncate(5 * time.Minute), ThoiLuong: 45 * 60, SoMaDe: 4, MaDeDau: 101,
		CaiDat: CaiDat{LoaiHinh: TaiTruong, Thang10: true, Phieu: PhieuNop{InDapAn: true, InCauHoi: true}}})
	if err != nil {
		return "", err
	}
	if _, err := t.NhapCauHoi(id, strings.NewReader(string(excel.MauCauHoi()))); err != nil {
		return "", err
	}
	if _, err := t.NhapThiSinh(id, strings.NewReader(string(excel.DanhSachThu(soEm, truong...)))); err != nil {
		return "", err
	}
	return id, t.Tron(id)
}
