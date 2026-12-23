package bonao

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

const luocDo = `
CREATE TABLE IF NOT EXISTS ban_do (
  id TEXT PRIMARY KEY, chu TEXT NOT NULL, mon TEXT NOT NULL, lop TEXT NOT NULL, ten TEXT NOT NULL, chia_se INTEGER NOT NULL DEFAULT 0,
  so_yc INTEGER NOT NULL, so_bai INTEGER NOT NULL, ban INTEGER NOT NULL, sua_luc INTEGER NOT NULL, du_lieu BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS cau (
  id TEXT PRIMARY KEY, ban_do TEXT NOT NULL REFERENCES ban_do(id) ON DELETE CASCADE, trang_thai TEXT NOT NULL, tao_luc INTEGER NOT NULL, du_lieu BLOB NOT NULL);
CREATE INDEX IF NOT EXISTS cau_ban_do ON cau(ban_do, trang_thai);
CREATE TABLE IF NOT EXISTS dot (
  id TEXT PRIMARY KEY, ban_do TEXT NOT NULL REFERENCES ban_do(id) ON DELETE CASCADE, nguoi TEXT NOT NULL, trang_thai TEXT NOT NULL, loi TEXT NOT NULL DEFAULT '', tao_luc INTEGER NOT NULL, du_lieu BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS ai_dung (
  luc INTEGER NOT NULL, nguoi TEXT NOT NULL, viec TEXT NOT NULL, mo_hinh TEXT NOT NULL, vao INTEGER NOT NULL, nho INTEGER NOT NULL, ra INTEGER NOT NULL, usd REAL NOT NULL);
CREATE TABLE IF NOT EXISTS ky_ban_do (ky TEXT PRIMARY KEY, ban_do TEXT NOT NULL REFERENCES ban_do(id) ON DELETE CASCADE);
CREATE TABLE IF NOT EXISTS cai_dat (khoa TEXT PRIMARY KEY, gia_tri TEXT NOT NULL);
`

// BoNao giữ dữ liệu và chạy các đợt soạn. Mọi thứ nằm trong một tệp riêng, không đụng tới đề và điểm đang có.
type BoNao struct {
	db    *sql.DB
	mu    sync.Mutex // mỗi lúc một thay đổi
	taoAI func(CaiDatAI) MoHinhAI

	nc    context.Context
	dung  context.CancelFunc
	nen   sync.WaitGroup
	chayM sync.Mutex
	chay  map[string]context.CancelFunc
}

func Mo(tep string) (*BoNao, error) {
	db, err := driver.Open(tep, func(c *sqlite3.Conn) error {
		return c.Exec("PRAGMA busy_timeout=10000; PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL; PRAGMA foreign_keys=ON;")
	})
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(3)
	if _, err := db.Exec(luocDo); err != nil {
		db.Close()
		return nil, err
	}
	n := &BoNao{db: db, chay: map[string]context.CancelFunc{}, taoAI: func(c CaiDatAI) MoHinhAI { return &Claude{Khoa: c.Khoa, DiaChi: c.DiaChi} }}
	n.nc, n.dung = context.WithCancel(context.Background())
	return n, nil
}

func (n *BoNao) Dong() {
	n.dung()
	n.nen.Wait()
	n.db.Close()
}

func (n *BoNao) giaoDich(f func(tx *sql.Tx) error) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	tx, err := n.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func maMoi(dau string) string { return dau + hex.EncodeToString(matma.NgauNhien(6)) }

// ---- Bản đồ ----

var (
	ErrBanCu      = errors.New("bản đồ này vừa được sửa ở cửa sổ khác. Tải lại trang để thấy bản mới")
	errKhongBanDo = errors.New("không có bản đồ chương trình này")
)

type TomTatBanDo struct {
	ID     string `json:"id"`
	Chu    string `json:"chu"`
	Mon    string `json:"mon"`
	Lop    string `json:"lop"`
	Ten    string `json:"ten"`
	ChiaSe bool   `json:"chia_se"`
	SoYC   int    `json:"so_yc"`
	SoBai  int    `json:"so_bai"`
	SoCau  int    `json:"so_cau"` // đã duyệt
	SoCho  int    `json:"so_cho"`
	SuaLuc int64  `json:"sua_luc"`
}

func (n *BoNao) CacBanDo() ([]TomTatBanDo, error) {
	r, err := n.db.Query(`SELECT id, chu, mon, lop, ten, chia_se, so_yc, so_bai, sua_luc,
		(SELECT count(*) FROM cau c WHERE c.ban_do=b.id AND trang_thai='duyet'), (SELECT count(*) FROM cau c WHERE c.ban_do=b.id AND trang_thai='cho') FROM ban_do b ORDER BY sua_luc DESC`)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	ds := []TomTatBanDo{}
	for r.Next() {
		var x TomTatBanDo
		if err := r.Scan(&x.ID, &x.Chu, &x.Mon, &x.Lop, &x.Ten, &x.ChiaSe, &x.SoYC, &x.SoBai, &x.SuaLuc, &x.SoCau, &x.SoCho); err != nil {
			return nil, err
		}
		ds = append(ds, x)
	}
	return ds, r.Err()
}

func (n *BoNao) DocBanDo(id string) (*BanDo, error) {
	var j []byte
	b := &BanDo{}
	err := n.db.QueryRow("SELECT du_lieu FROM ban_do WHERE id=?", id).Scan(&j)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errKhongBanDo
	}
	if err == nil {
		err = json.Unmarshal(j, b)
	}
	return b, err
}

// LuuBanDo ghi bản đồ mới (chưa có mã) hoặc bản sửa. Bản đang giữ đã cũ thì báo ErrBanCu, không ghi đè.
func (n *BoNao) LuuBanDo(b *BanDo) error {
	if err := b.Kiem(); err != nil {
		return err
	}
	if b.YC == nil {
		b.YC = []YeuCau{}
	}
	if b.Bai == nil {
		b.Bai = []Bai{}
	}
	return n.giaoDich(func(tx *sql.Tx) error {
		cu := b.Ban
		id := b.ID
		if id == "" {
			id = maMoi("bd")
		} else {
			var ban int64
			if err := tx.QueryRow("SELECT ban FROM ban_do WHERE id=?", id).Scan(&ban); err != nil {
				return errKhongBanDo
			}
			if ban != cu {
				return ErrBanCu
			}
		}
		x := *b
		x.ID, x.Ban = id, cu+1
		so := 0
		for _, y := range x.YC {
			if !y.Bo {
				so++
			}
		}
		j, err := json.Marshal(x)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO ban_do VALUES (?1,?2,?3,?4,?5,?6,?7,?8,?9,?10,?11) ON CONFLICT(id) DO UPDATE SET
			chu=?2, mon=?3, lop=?4, ten=?5, chia_se=?6, so_yc=?7, so_bai=?8, ban=?9, sua_luc=?10, du_lieu=?11`,
			x.ID, x.Chu, x.Mon, x.Lop, x.Ten, x.ChiaSe, so, len(x.Bai), x.Ban, time.Now().UnixMilli(), j)
		if err == nil {
			*b = x
		}
		return err
	})
}

func (n *BoNao) XoaBanDo(id string) error {
	r, err := n.db.Query("SELECT id FROM dot WHERE ban_do=?", id)
	if err != nil {
		return err
	}
	var ds []string
	for r.Next() {
		var x string
		r.Scan(&x)
		ds = append(ds, x)
	}
	r.Close()
	for _, x := range ds {
		n.dungChay(x)
	}
	return n.giaoDich(func(tx *sql.Tx) error { _, err := tx.Exec("DELETE FROM ban_do WHERE id=?", id); return err })
}

// ---- Kho câu hỏi ----

const (
	ChoDuyet = "cho"
	DaDuyet  = "duyet"
	DaBo     = "bo"
)

// CauKho là một câu trong kho, kèm mọi bằng chứng kiểm định và người chịu trách nhiệm.
type CauKho struct {
	ID         string           `json:"id"`
	BanDo      string           `json:"-"`
	YC         string           `json:"yc"`
	Muc        Muc              `json:"muc"`
	Cau        CauHoi           `json:"cau"`
	LoiGiai    string           `json:"loi_giai,omitempty"`
	Kiem       []LopKiem        `json:"kiem"`
	TrangThai  string           `json:"trang_thai"`
	Nguon      string           `json:"nguon"` // ai: dây chuyền tự chạy; dan: chép và dán
	DaSua      bool             `json:"da_sua,omitempty"`
	NguoiDuyet string           `json:"nguoi_duyet,omitempty"`
	DuyetLuc   int64            `json:"duyet_luc,omitempty"`
	TaoLuc     int64            `json:"tao_luc"`
	ChiSo      map[string]ChiSo `json:"chi_so,omitempty"` // kỳ thi -> số liệu sau khi thi
	Thao       *BanThao         `json:"thao,omitempty"`   // giữ để giải mù sau, khi soạn bằng cách chép dán
}

func (c *CauKho) lop(ten string) *LopKiem {
	for i := range c.Kiem {
		if c.Kiem[i].Lop == ten {
			return &c.Kiem[i]
		}
	}
	return nil
}

func (c *CauKho) datLop(l LopKiem) {
	if x := c.lop(l.Lop); x != nil {
		*x = l
		return
	}
	c.Kiem = append(c.Kiem, l)
}

func ghiCau(tx *sql.Tx, c *CauKho) error {
	j, err := json.Marshal(c)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO cau VALUES (?1,?2,?3,?4,?5) ON CONFLICT(id) DO UPDATE SET trang_thai=?3, du_lieu=?5", c.ID, c.BanDo, c.TrangThai, c.TaoLuc, j)
	return err
}

func (n *BoNao) themCau(c *CauKho) error {
	c.ID, c.TaoLuc = maMoi("k"), time.Now().UnixMilli()
	c.Cau.Kho = c.ID
	return n.giaoDich(func(tx *sql.Tx) error { return ghiCau(tx, c) })
}

func quetCau(r interface{ Scan(...any) error }) (*CauKho, error) {
	var j []byte
	var bd string
	if err := r.Scan(&bd, &j); err != nil {
		return nil, err
	}
	c := &CauKho{}
	err := json.Unmarshal(j, c)
	c.BanDo = bd
	return c, err
}

// CacCau liệt kê câu của một bản đồ, mới nhất trước. tt trống là mọi câu chưa bỏ.
func (n *BoNao) CacCau(banDo, tt string) ([]CauKho, error) {
	r, err := n.db.Query("SELECT ban_do, du_lieu FROM cau WHERE ban_do=?1 AND (?2='' AND trang_thai<>'bo' OR trang_thai=?2) ORDER BY tao_luc DESC, id LIMIT 3000", banDo, tt)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	ds := []CauKho{}
	for r.Next() {
		c, err := quetCau(r)
		if err != nil {
			return nil, err
		}
		ds = append(ds, *c)
	}
	return ds, r.Err()
}

// suaCauKho đọc một câu, cho f sửa rồi ghi lại trong cùng một lượt khóa.
func (n *BoNao) suaCauKho(id string, f func(c *CauKho) error) (c *CauKho, err error) {
	err = n.giaoDich(func(tx *sql.Tx) error {
		if c, err = quetCau(tx.QueryRow("SELECT ban_do, du_lieu FROM cau WHERE id=?", id)); err != nil {
			return errors.New("không có câu này trong kho")
		}
		if err := f(c); err != nil {
			return err
		}
		return ghiCau(tx, c)
	})
	return
}

// Duyet là việc của giáo viên: nhan, bo, sua (kèm bản đã sửa, coi như nhận), cho (đưa về chờ duyệt).
func (n *BoNao) Duyet(banDo, id, viec, nguoi string, sua *CauHoi) (*CauKho, error) {
	c, err := n.suaCauKho(id, func(c *CauKho) error {
		if c.BanDo != banDo {
			return errors.New("câu này thuộc bản đồ khác")
		}
		switch viec {
		case "sua":
			if sua == nil {
				return errors.New("chưa có bản sửa")
			}
			x := GonCau(*sua)
			x.ID, x.Lan, x.So, x.Kho = "", 0, 0, c.ID
			if x.Loai != c.Cau.Loai {
				return errors.New("không đổi được dạng câu")
			}
			if len(x.Gan) == 0 && (len(c.Cau.Gan) < 2 || len(c.Cau.Gan) == len(x.PhuongAn)) {
				x.Gan = c.Cau.Gan
			}
			if l := KiemTra([]CauHoi{x}); len(l) > 0 {
				return errors.New(strings.TrimPrefix(l[0], "Câu 0: "))
			}
			c.Cau, c.DaSua = x, true
			c.datLop(LopKiem{"sua", Canh, []string{"giáo viên đã sửa, các lớp kiểm bằng máy áp dụng cho bản trước khi sửa"}})
			fallthrough
		case "nhan":
			c.TrangThai, c.NguoiDuyet, c.DuyetLuc = DaDuyet, nguoi, time.Now().UnixMilli()
		case "bo":
			c.TrangThai, c.NguoiDuyet, c.DuyetLuc = DaBo, nguoi, time.Now().UnixMilli()
		case "cho":
			c.TrangThai, c.NguoiDuyet, c.DuyetLuc = ChoDuyet, "", 0
		default:
			return errors.New("không có việc này")
		}
		return nil
	})
	if err == nil && viec == "bo" {
		err = n.traO(banDo, id)
	}
	return c, err
}

// traO để trống lại ô của câu vừa bị bỏ, để soạn câu khác thay vào.
func (n *BoNao) traO(banDo, cau string) error {
	d, err := n.DotMoiNhat(banDo)
	if err != nil || d == nil || !slices.ContainsFunc(d.O, func(o TrangO) bool { return o.Cau == cau }) {
		return err
	}
	_, err = n.suaDot(d.ID, func(d *Dot) {
		for i := range d.O {
			if o := &d.O[i]; o.Cau == cau {
				*o = TrangO{O: o.O, TT: "cho"}
			}
		}
		if d.TrangThai == dotXong {
			d.TrangThai = dotDung
		}
	})
	return err
}

// daTungCo gom chữ của các câu trong kho, kể cả câu giáo viên đã bỏ, để không soạn lại câu như vậy.
func (n *BoNao) daTungCo(banDo string) (co []cauDaCo, mau []CauKho, err error) {
	bo, err := n.CacCau(banDo, DaBo)
	if err != nil {
		return nil, nil, err
	}
	con, err := n.CacCau(banDo, "")
	if err != nil {
		return nil, nil, err
	}
	for _, c := range append(bo, con...) {
		if c.TrangThai == DaBo && c.NguoiDuyet == "" { // máy loại vì đáp án sai: bản sửa được phép giống
			continue
		}
		co = append(co, cauDaCo{c.YC, chuCauHoi(c.Cau)})
		if c.TrangThai == DaDuyet {
			mau = append(mau, c)
		}
	}
	return
}

// ---- Cài đặt AI và hạn mức ----

type CaiDatAI struct {
	Khoa   string  `json:"khoa,omitempty"`
	DiaChi string  `json:"dia_chi,omitempty"` // cổng AI riêng; trống là gọi thẳng nhà cung cấp
	Soan   string  `json:"soan"`
	Giai   string  `json:"giai"`
	HanMuc float64 `json:"han_muc"` // USD mỗi tháng
}

func (n *BoNao) CaiDat() (c CaiDatAI, err error) {
	var s string
	if err = n.db.QueryRow("SELECT gia_tri FROM cai_dat WHERE khoa='ai'").Scan(&s); errors.Is(err, sql.ErrNoRows) {
		err = nil
	} else if err == nil {
		err = json.Unmarshal([]byte(s), &c)
	}
	c.Soan, c.Giai = cmp.Or(c.Soan, MoHinhSoan), cmp.Or(c.Giai, MoHinhGiai)
	return
}

func (n *BoNao) LuuCaiDat(c CaiDatAI) error {
	j, _ := json.Marshal(c)
	return n.giaoDich(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO cai_dat VALUES ('ai',?1) ON CONFLICT(khoa) DO UPDATE SET gia_tri=?1", string(j))
		return err
	})
}

type MucDung struct {
	SoLan int     `json:"so_lan"`
	USD   float64 `json:"usd"`
}

// DaDung cộng số tiền ước tính từ đầu tháng này.
func (n *BoNao) DaDung() (d MucDung, err error) {
	g := time.Now()
	err = n.db.QueryRow("SELECT count(*), coalesce(sum(usd),0) FROM ai_dung WHERE luc>=?", time.Date(g.Year(), g.Month(), 1, 0, 0, 0, 0, g.Location()).UnixMilli()).Scan(&d.SoLan, &d.USD)
	return
}

func (n *BoNao) ghiDung(nguoi, viec, moHinh string, t TraLoiAI) {
	n.giaoDich(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO ai_dung VALUES (?,?,?,?,?,?,?,?)", time.Now().UnixMilli(), nguoi, viec, moHinh, t.Vao+t.NhoGhi, t.NhoDoc, t.Ra, t.usd(moHinh))
		return err
	})
}

// goiAI gọi một lần, kiểm hạn mức trước và ghi mức dùng sau, rồi đọc JSON vào ra.
func (n *BoNao) goiAI(nc context.Context, nguoi string, y YeuCauAI, ra any) error {
	c, err := n.CaiDat()
	if err != nil {
		return err
	}
	if c.Khoa == "" {
		return ErrKhoa
	}
	if d, err := n.DaDung(); err != nil {
		return err
	} else if c.HanMuc > 0 && d.USD >= c.HanMuc {
		return errHanMuc
	}
	if y.MoHinh = c.Soan; y.Viec == "giai" {
		y.MoHinh = c.Giai
	}
	t, err := n.taoAI(c).Goi(nc, y)
	if t.Vao+t.Ra+t.NhoDoc > 0 {
		n.ghiDung(nguoi, y.Viec, y.MoHinh, t)
	}
	if err != nil {
		return err
	}
	if json.Unmarshal([]byte(t.Chu), ra) != nil {
		return ErrDoDang
	}
	return nil
}

// ThuKhoa gọi thử một câu rất ngắn để biết khóa và mô hình dùng được.
func (n *BoNao) ThuKhoa(nc context.Context, nguoi string) error {
	for _, v := range []string{"soan", "giai"} {
		var k GiaiMu
		if err := n.goiAI(nc, nguoi, YeuCauAI{Viec: v, Nguoi: "Tính 2 + 3. Ghi đáp số vào dap_an.", Khuon: khuonGiai(), ToiDa: 2000}, &k); err != nil {
			return err
		}
	}
	return nil
}

// ---- Đợt soạn ----

const (
	soVong  = 3 // soạn một lần, sửa tối đa hai lần
	soTho   = 3 // số ô làm cùng lúc
	dotChay = "chay"
	dotDung = "dung"
	dotXong = "xong"
	dotDan  = "dan" // chờ giáo viên chép và dán
)

// TrangO là tiến độ của một ô.
type TrangO struct {
	O
	TT    string   `json:"tt"` // cho, lam, xong, hong
	Vong  int      `json:"vong"`
	Cau   string   `json:"cau,omitempty"`
	LyDo  []string `json:"ly_do,omitempty"`
	Truoc *BanThao `json:"truoc,omitempty"` // bản bị trả lại, để lần sau sửa tiếp
}

type Dot struct {
	ID        string   `json:"id"`
	BanDo     string   `json:"ban_do"`
	Nguoi     string   `json:"nguoi"`
	TrangThai string   `json:"trang_thai"`
	Loi       string   `json:"loi,omitempty"`
	TaoLuc    int64    `json:"tao_luc"`
	O         []TrangO `json:"o"`
}

func docDot(q interface {
	QueryRow(string, ...any) *sql.Row
}, id string) (*Dot, error) {
	d := &Dot{ID: id}
	var j []byte
	if err := q.QueryRow("SELECT ban_do, nguoi, trang_thai, loi, tao_luc, du_lieu FROM dot WHERE id=?", id).Scan(&d.BanDo, &d.Nguoi, &d.TrangThai, &d.Loi, &d.TaoLuc, &j); err != nil {
		return nil, errors.New("không có đợt soạn này")
	}
	return d, json.Unmarshal(j, &d.O)
}

func (n *BoNao) DocDot(id string) (*Dot, error) { return docDot(n.db, id) }

func (n *BoNao) suaDot(id string, f func(d *Dot)) (d *Dot, err error) {
	err = n.giaoDich(func(tx *sql.Tx) error {
		if d, err = docDot(tx, id); err != nil {
			return err
		}
		f(d)
		j, _ := json.Marshal(d.O)
		_, err := tx.Exec("UPDATE dot SET trang_thai=?, loi=?, du_lieu=? WHERE id=?", d.TrangThai, d.Loi, j, id)
		return err
	})
	return
}

// DotMoiNhat trả về đợt gần nhất của một bản đồ, để mở lại trang là thấy tiến độ.
func (n *BoNao) DotMoiNhat(banDo string) (*Dot, error) {
	var id string
	err := n.db.QueryRow("SELECT id FROM dot WHERE ban_do=? ORDER BY tao_luc DESC, id LIMIT 1", banDo).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return n.DocDot(id)
}

// TaoDot ghi một đợt soạn. tuChay: gọi AI ngay; không thì chờ giáo viên chép lời nhắc và dán kết quả.
func (n *BoNao) TaoDot(b *BanDo, nguoi string, os []O, tuChay bool) (string, error) {
	m := MaTran{O: slices.Clone(os)}
	if err := b.KiemMaTran(&m); err != nil {
		return "", err
	}
	d := Dot{ID: maMoi("d"), TrangThai: dotDan}
	if tuChay {
		if c, err := n.CaiDat(); err != nil {
			return "", err
		} else if c.Khoa == "" {
			return "", errors.New("máy chủ chưa có khóa AI. Quản trị nhập khóa ở phần Cài đặt AI, hoặc dùng cách chép và dán")
		}
		d.TrangThai = dotChay
	}
	for i, o := range m.O {
		o.ID = i + 1
		d.O = append(d.O, TrangO{O: o, TT: "cho"})
	}
	j, _ := json.Marshal(d.O)
	err := n.giaoDich(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO dot (id, ban_do, nguoi, trang_thai, tao_luc, du_lieu) VALUES (?,?,?,?,?,?)", d.ID, b.ID, nguoi, d.TrangThai, time.Now().UnixMilli(), j)
		return err
	})
	if err == nil && tuChay {
		n.batChay(d.ID)
	}
	return d.ID, err
}

// ChayTiep nối lại các đợt đang dở khi chương trình bật lên.
func (n *BoNao) ChayTiep() {
	r, err := n.db.Query("SELECT id FROM dot WHERE trang_thai='chay'")
	if err != nil {
		return
	}
	var ds []string
	for r.Next() {
		var x string
		r.Scan(&x)
		ds = append(ds, x)
	}
	r.Close()
	for _, x := range ds {
		n.batChay(x)
	}
}

// LenhDot: dung, tiep (chạy các ô còn chờ), lai (soạn lại cả các ô hỏng).
func (n *BoNao) LenhDot(id, lenh string) error {
	switch lenh {
	case "dung":
		n.dungChay(id)
		_, err := n.suaDot(id, func(d *Dot) {
			if d.TrangThai == dotChay {
				d.TrangThai = dotDung
			}
		})
		return err
	case "tiep", "lai":
		if c, err := n.CaiDat(); err != nil || c.Khoa == "" {
			return cmp.Or(err, ErrKhoa)
		}
		n.dungChay(id)
		_, err := n.suaDot(id, func(d *Dot) {
			d.TrangThai, d.Loi = dotChay, ""
			for i := range d.O {
				if o := &d.O[i]; lenh == "lai" && o.TT == "hong" {
					o.TT, o.Vong, o.LyDo, o.Truoc = "cho", 0, nil, nil
				}
			}
		})
		if err == nil {
			n.batChay(id)
		}
		return err
	}
	return errors.New("không có lệnh này")
}

func (n *BoNao) dungChay(id string) {
	n.chayM.Lock()
	h := n.chay[id]
	n.chayM.Unlock()
	if h == nil {
		return
	}
	h()
	for { // chờ thợ dừng hẳn rồi mới cho sửa đợt
		n.chayM.Lock()
		_, con := n.chay[id]
		n.chayM.Unlock()
		if !con {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (n *BoNao) batChay(id string) {
	n.chayM.Lock()
	defer n.chayM.Unlock()
	if n.chay[id] != nil || n.nc.Err() != nil {
		return
	}
	nc, huy := context.WithCancel(n.nc)
	n.chay[id] = huy
	n.nen.Add(1)
	go func() {
		defer n.nen.Done()
		n.chayDot(nc, id)
		huy()
		n.chayM.Lock()
		delete(n.chay, id)
		n.chayM.Unlock()
	}()
}

func (n *BoNao) chayDot(nc context.Context, id string) {
	d, err := n.DocDot(id)
	if err != nil {
		return
	}
	hong := func(err error) {
		n.suaDot(id, func(d *Dot) {
			d.TrangThai, d.Loi = dotDung, dauHoa(err)
			for i := range d.O {
				if d.O[i].TT == "lam" {
					d.O[i].TT = "cho"
				}
			}
		})
	}
	b, err := n.DocBanDo(d.BanDo)
	if err != nil {
		hong(err)
		return
	}
	cv := &congViec{n: n, b: b, nguoi: d.Nguoi}
	if cv.co, cv.mau, err = n.daTungCo(b.ID); err != nil {
		hong(err)
		return
	}
	nc2, huy := context.WithCancel(nc)
	defer huy()
	hang := make(chan int)
	var nhom sync.WaitGroup
	var mot sync.Once
	var loiDot error
	for range soTho {
		nhom.Add(1)
		go func() {
			defer nhom.Done()
			for i := range hang {
				o := d.O[i]
				n.suaDot(id, func(x *Dot) { x.O[i].TT = "lam" })
				err := cv.lamO(nc2, &o)
				switch {
				case nc.Err() != nil || nc2.Err() != nil && err != nil: // tắt máy hoặc bấm dừng: ô này làm lại từ đầu
					o.TT = "cho"
				case err != nil:
					mot.Do(func() { loiDot = err; huy() })
					o.TT = "cho"
				}
				n.suaDot(id, func(x *Dot) { x.O[i] = o })
			}
		}()
	}
	for i := range d.O {
		if t := d.O[i].TT; t != "cho" && t != "lam" {
			continue
		}
		select {
		case hang <- i:
			continue
		case <-nc2.Done():
		}
		break
	}
	close(hang)
	nhom.Wait()
	switch {
	case loiDot != nil:
		hong(loiDot)
	case nc.Err() == nil:
		n.suaDot(id, func(d *Dot) { d.TrangThai = dotXong })
	}
}

func dauHoa(err error) string {
	r := []rune(err.Error())
	if len(r) == 0 {
		return ""
	}
	s := strings.ToUpper(string(r[0])) + string(r[1:])
	if !strings.HasSuffix(s, ".") {
		s += "."
	}
	return s
}

type cauDaCo struct{ yc, chu string }

// congViec là phần dùng chung của các thợ trong một đợt.
type congViec struct {
	n     *BoNao
	b     *BanDo
	nguoi string
	mau   []CauKho
	mu    sync.Mutex
	co    []cauDaCo
}

func (v *congViec) daCo() (ds []string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, c := range v.co {
		ds = append(ds, c.chu)
	}
	return
}

func (v *congViec) boiCanh(o O) (mau []CauKho, tranh []string) {
	for _, c := range v.mau { // ưu tiên câu giáo viên đã sửa: đó là chỗ thể hiện rõ nhất cách họ muốn
		if c.Cau.Loai == o.Loai && c.YC == o.YC {
			mau = append(mau, c)
		}
	}
	slices.SortStableFunc(mau, func(a, b CauKho) int {
		return cmp.Compare(map[bool]int{true: 0, false: 1}[a.DaSua], map[bool]int{true: 0, false: 1}[b.DaSua])
	})
	mau = mau[:min(len(mau), 2)]
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := len(v.co) - 1; i >= 0 && len(tranh) < 8; i-- {
		if v.co[i].yc == o.YC {
			tranh = append(tranh, v.co[i].chu)
		}
	}
	return
}

// kiemCode chạy ba lớp kiểm bằng code. loi là những gì phải sửa.
func kiemCode(o O, b BanThao, khac []string, khatKhe bool) (ls []LopKiem, loi []string) {
	ls = []LopKiem{KiemHinhThuc(o, b), KiemTinhLai(o, b), KiemTrung(b, khac)}
	for _, l := range ls {
		if l.KQ == Hong || l.KQ == Canh && khatKhe {
			loi = append(loi, l.ChiTiet...)
		}
	}
	return
}

// lamO là dây chuyền của một ô: soạn, kiểm bằng code, giải mù, trả lại để sửa. Chỉ trả lỗi khi cả đợt phải dừng.
func (v *congViec) lamO(nc context.Context, o *TrangO) error {
	mau, tranh := v.boiCanh(o.O)
	de := v.b.deBai(o.O, mau, tranh)
	toiDa := 10000
	o.TT, o.LyDo = "hong", nil
	for o.Vong = 1; ; o.Vong++ {
		y := YeuCauAI{Viec: "soan", HeThong: heSoan, Nguoi: de, Khuon: khuonSoan(o.Loai), ToiDa: toiDa}
		if o.Truoc != nil {
			y.Nguoi += phanHoi(*o.Truoc, o.LyDo)
		}
		var b BanThao
		var loi []string
		var ls []LopKiem
		err := v.n.goiAI(nc, v.nguoi, y, &b)
		if err == nil {
			// Lần đầu thì biểu thức kiểm gõ hỏng cũng phải sửa; lần cuối thì để giáo viên tự xem.
			ls, loi = kiemCode(o.O, b, v.daCo(), o.Vong < soVong)
			o.Truoc = &b
			if len(loi) == 0 {
				var l LopKiem
				if l, err = v.giaiMu(nc, o.O, b); err == nil {
					ls = append(ls, l)
					if l.KQ == Hong {
						loi = l.ChiTiet
					}
				}
			}
		}
		switch {
		case nc.Err() != nil:
			return nc.Err()
		case err != nil && !errors.Is(err, ErrDoDang) && !errors.Is(err, ErrTuChoi):
			return err
		case err != nil:
			loi = []string{err.Error()}
			toiDa = 16000
		}
		if len(loi) == 0 {
			c := &CauKho{BanDo: v.b.ID, YC: o.YC, Muc: o.Muc, Cau: b.ThanhCau(o.O), LoiGiai: b.LoiGiai, Kiem: ls, TrangThai: ChoDuyet, Nguon: "ai"}
			if err := v.n.themCau(c); err != nil {
				return err
			}
			v.mu.Lock()
			v.co = append(v.co, cauDaCo{o.YC, b.ChuCau()})
			v.mu.Unlock()
			o.TT, o.Cau, o.LyDo, o.Truoc = "xong", c.ID, nil, nil
			return nil
		}
		o.LyDo = loi
		if o.Vong == soVong {
			o.Truoc = nil
			return nil
		}
	}
}

func (v *congViec) giaiMu(nc context.Context, o O, b BanThao) (LopKiem, error) {
	thuTu := rand.Perm(len(b.PhuongAn))
	var g GiaiMu
	if err := v.n.goiAI(nc, v.nguoi, YeuCauAI{Viec: "giai", HeThong: heGiai, Nguoi: deCho(o, b, thuTu), Khuon: khuonGiai(), ToiDa: 12000}, &g); err != nil {
		return LopKiem{}, err
	}
	if i := chiSoPA(g.DapAn); o.Loai == TracNghiem && i >= 0 && i < len(thuTu) {
		g.DapAn = string(rune('A' + thuTu[i]))
	}
	return SoGiaiMu(o, b, g), nil
}

// ---- Chép và dán ----

// LoiNhac gộp mọi ô chưa đạt (buoc soan), hoặc mọi câu chưa giải mù (buoc giai), thành một lời nhắc để chép.
func (n *BoNao) LoiNhac(id, buoc string) (string, error) {
	d, err := n.DocDot(id)
	if err != nil {
		return "", err
	}
	b, err := n.DocBanDo(d.BanDo)
	if err != nil {
		return "", err
	}
	var s strings.Builder
	so := 0
	if buoc == "giai" {
		cau, err := n.CacCau(b.ID, ChoDuyet)
		if err != nil {
			return "", err
		}
		s.WriteString(heGiai + "\n\nGiải lần lượt từng câu. Trả lời bằng đúng một mảng JSON, không thêm chữ nào khác: [{\"o\":1,\"dap_an\":\"\",\"chac\":true,\"van_de\":\"\"}], trong đó \"o\" là số ô.\n")
		for _, o := range d.O {
			i := slices.IndexFunc(cau, func(c CauKho) bool { return c.ID == o.Cau && c.Thao != nil })
			if o.TT != "xong" || i < 0 {
				continue
			}
			so++
			fmt.Fprintf(&s, "\n=== Ô %d ===\n%s", o.ID, deCho(o.O, *cau[i].Thao, []int{0, 1, 2, 3}))
		}
		if so == 0 {
			return "", errors.New("không còn câu nào chờ giải mù")
		}
		return s.String(), nil
	}
	v := &congViec{b: b}
	if v.co, v.mau, err = n.daTungCo(b.ID); err != nil {
		return "", err
	}
	s.WriteString(heSoan + "\n\nSoạn đủ các ô dưới đây, mỗi ô một câu, các câu khác nhau về tình huống. Trả lời bằng đúng một mảng JSON, không thêm chữ nào khác.\n" + mauTra + "\n")
	for _, o := range d.O {
		if o.TT == "xong" {
			continue
		}
		so++
		mau, tranh := v.boiCanh(o.O)
		fmt.Fprintf(&s, "\n=== Ô %d ===\n%s", o.ID, b.deBai(o.O, mau, tranh))
		if o.Truoc != nil {
			s.WriteString(phanHoi(*o.Truoc, o.LyDo) + "\n")
		}
	}
	if so == 0 {
		return "", errors.New("mọi ô đã có câu")
	}
	return locRieng(s.String()), nil
}

// NhanDan nhận phần trợ lý AI trả lời. Câu dán về vẫn đi qua đủ các lớp kiểm bằng code.
func (n *BoNao) NhanDan(id, buoc, chu string) (*Dot, error) {
	d, err := n.DocDot(id)
	if err != nil {
		return nil, err
	}
	if d.TrangThai == dotChay {
		return nil, errors.New("đợt này đang tự chạy. Bấm dừng trước rồi mới dán")
	}
	tim := func(so int) int { return slices.IndexFunc(d.O, func(o TrangO) bool { return o.ID == so }) }
	if buoc == "giai" {
		ds, err := docMang[giaiDan](chu)
		if err != nil {
			return nil, err
		}
		for _, g := range ds {
			i := tim(g.O)
			if i < 0 || d.O[i].Cau == "" {
				continue
			}
			o := &d.O[i]
			var l LopKiem
			_, err := n.suaCauKho(o.Cau, func(c *CauKho) error {
				if c.Thao == nil || c.TrangThai != ChoDuyet {
					return errors.New("đã duyệt")
				}
				l = SoGiaiMu(o.O, *c.Thao, g.GiaiMu)
				c.datLop(l)
				if l.KQ == Hong {
					o.Truoc = c.Thao
					c.TrangThai = DaBo
				}
				c.Thao = nil
				return nil
			})
			if err == nil && l.KQ == Hong {
				o.TT, o.Cau, o.LyDo = "hong", "", l.ChiTiet
			}
		}
	} else {
		ds, err := docMang[thaoDan](chu)
		if err != nil {
			return nil, err
		}
		co, _, err := n.daTungCo(d.BanDo)
		if err != nil {
			return nil, err
		}
		var khac []string
		for _, c := range co {
			khac = append(khac, c.chu)
		}
		nhan := 0
		for _, x := range ds {
			i := tim(x.O)
			if i < 0 || d.O[i].TT == "xong" {
				continue
			}
			nhan++
			o, b := &d.O[i], x.BanThao
			o.Vong++
			ls, loi := kiemCode(o.O, b, khac, false)
			if len(loi) > 0 {
				o.TT, o.LyDo, o.Truoc = "hong", loi, &b
				continue
			}
			ls = append(ls, LopKiem{"giai_mu", Canh, []string{"chưa có AI thứ hai giải lại"}})
			c := &CauKho{BanDo: d.BanDo, YC: o.YC, Muc: o.Muc, Cau: b.ThanhCau(o.O), LoiGiai: b.LoiGiai, Kiem: ls, TrangThai: ChoDuyet, Nguon: "dan", Thao: &b}
			if err := n.themCau(c); err != nil {
				return nil, err
			}
			khac = append(khac, b.ChuCau())
			o.TT, o.Cau, o.LyDo, o.Truoc = "xong", c.ID, nil, nil
		}
		if nhan == 0 {
			return nil, errors.New("phần vừa dán không có câu nào khớp với các ô đang chờ của đợt này")
		}
	}
	return n.suaDot(id, func(x *Dot) {
		x.O, x.Loi = d.O, ""
		x.TrangThai = dotDan
		if !slices.ContainsFunc(x.O, func(o TrangO) bool { return o.TT != "xong" }) {
			x.TrangThai = dotXong
		}
	})
}
