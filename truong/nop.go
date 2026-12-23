package truong

import (
	"cmp"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// Bài thực hành nộp bằng tệp, điểm giáo viên chấm tay, và phiếu xác nhận nộp bài.

const (
	TepLonNhat = 10 << 20 // một tệp
	TepMoiCau  = 5        // số tệp của một câu
	traLoiDai  = 20_000   // byte, đủ cho một bài tự luận dài
)

// TepNop là một tệp học sinh đã nộp cho một câu thực hành.
type TepNop struct {
	ID  string `json:"id"`
	Cau int    `json:"c"`
	Ten string `json:"ten"`
	Co  int    `json:"co"`
	Luc int64  `json:"luc"`
}

type diemTay struct {
	Diem    float64
	Co      bool // false: đã xóa điểm, chờ chấm lại
	NhanXet string
}

var duoiCam = map[string]bool{".exe": true, ".com": true, ".bat": true, ".cmd": true, ".msi": true, ".scr": true, ".pif": true, ".vbs": true, ".vbe": true, ".js": true, ".jse": true, ".wsf": true, ".hta": true, ".ps1": true, ".lnk": true, ".reg": true, ".dll": true, ".jar": true}

func tenTepSach(s string) string {
	s = path.Base(strings.ReplaceAll(s, `\`, "/"))
	s = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return -1
		}
		return r
	}, s)
	s = strings.Trim(s, ". ")
	if r := []rune(s); len(r) > 120 {
		s = string(r[len(r)-120:]) // giữ phần đuôi
	}
	if s == "" {
		s = "bai-lam"
	}
	return s
}

// deRo trả về nội dung một mã đề. Chỉ mở được sau khi ca thi bắt đầu.
func (c *Ca) deRo(maDe string) (*DeThi, error) {
	c.mu.RLock()
	k, d := c.khoa[maDe], c.deMo[maDe]
	c.mu.RUnlock()
	if d != nil {
		return d, nil
	}
	if k == nil {
		return nil, errors.New("ca thi chưa bắt đầu")
	}
	x, err := goi.GiaiMaDe(c.vo.KyThi, maDe, k, c.de[maDe])
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	if c.deMo == nil {
		c.deMo = map[string]*DeThi{}
	}
	c.deMo[maDe] = &x
	c.mu.Unlock()
	return &x, nil
}

// NopTep nhận một tệp của câu thực hành. Trả về khi tệp đã nằm trên đĩa.
func (c *Ca) NopTep(phien string, cau int, ten string, b []byte) (TepNop, error) {
	var t TepNop
	e := c.timPhien(phien)
	if e == nil {
		return t, ErrPhienCu
	}
	ten = tenTepSach(ten)
	switch {
	case len(b) == 0:
		return t, errors.New("Tệp này trống.")
	case len(b) > TepLonNhat:
		return t, errors.New("Tệp lớn quá 10 MB.")
	case duoiCam[strings.ToLower(path.Ext(ten))]:
		return t, errors.New("Không nhận tệp chạy được. Em nộp tệp bài làm.")
	}
	de, err := c.deRo(e.ts.MaDe)
	if err != nil {
		return t, errors.New("Ca thi chưa bắt đầu.")
	}
	if cau < 1 || cau > len(de.Cau) || de.Cau[cau-1].Loai != ThucHanh {
		return t, errors.New("Câu này không nộp tệp.")
	}
	luc := c.gio()
	e.nopTep.Lock() // từng tệp một, để hai lần bấm không vượt số tệp
	defer e.nopTep.Unlock()
	e.mu.Lock()
	loi := c.conNhan(e, luc)
	n := len(e.tep[cau])
	sbd := e.ts.SBD
	e.mu.Unlock()
	if loi != nil {
		return t, loi
	}
	if n >= TepMoiCau {
		return t, fmt.Errorf("Mỗi câu nộp nhiều nhất %d tệp. Xóa bớt tệp cũ trước.", TepMoiCau)
	}
	t = TepNop{ID: hex.EncodeToString(matma.NgauNhien(12)), Cau: cau, Ten: ten, Co: len(b), Luc: luc}
	return t, <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("INSERT INTO tep_du_lieu VALUES (?,?)", t.ID, b); err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO tep_nop (id, sbd, cau, ten, co, luc, bo, rev) VALUES (?,?,?,?,?,?,0,?)", t.ID, sbd, cau, ten, len(b), luc, rev); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, sbd, "", "nop_tep", fmt.Sprintf("Câu %d: %s", cau, ten))
	}, func() {
		e.mu.Lock()
		e.tep[cau] = append(e.tep[cau], t)
		e.mu.Unlock()
	})
}

// conNhan cần giữ b.mu.
func (c *Ca) conNhan(b *bai, luc int64) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	switch {
	case c.trangThai != DangThi:
		return ErrHetCa
	case b.nopLuc != 0:
		return ErrDaNop
	case luc > c.hanNop(b)+anHan:
		return errors.New("Đã hết giờ làm bài.")
	}
	return nil
}

// XoaTep bỏ một tệp em vừa nộp nhầm.
func (c *Ca) XoaTep(phien, id string) error {
	e := c.timPhien(phien)
	if e == nil {
		return ErrPhienCu
	}
	luc := c.gio()
	e.nopTep.Lock()
	defer e.nopTep.Unlock()
	e.mu.Lock()
	loi := c.conNhan(e, luc)
	var t *TepNop
	for _, ds := range e.tep {
		for i := range ds {
			if ds[i].ID == id {
				x := ds[i]
				t = &x
			}
		}
	}
	e.mu.Unlock()
	if loi != nil {
		return loi
	}
	if t == nil {
		return errors.New("Không có tệp này.")
	}
	return <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("UPDATE tep_nop SET bo=1, rev=? WHERE id=?", rev, id); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM tep_du_lieu WHERE id=?", id); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, e.ts.SBD, "", "xoa_tep", fmt.Sprintf("Câu %d: %s", t.Cau, t.Ten))
	}, func() {
		e.mu.Lock()
		e.tep[t.Cau] = slices.DeleteFunc(slices.Clone(e.tep[t.Cau]), func(x TepNop) bool { return x.ID == id })
		e.mu.Unlock()
	})
}

// DocTep trả về nội dung một tệp cho người chấm.
func (c *Ca) DocTep(id string) (sbd, ten string, b []byte, err error) {
	err = c.kho.doc.QueryRow("SELECT n.sbd, n.ten, d.du_lieu FROM tep_nop n JOIN tep_du_lieu d ON d.id=n.id WHERE n.id=? AND n.bo=0", id).Scan(&sbd, &ten, &b)
	if errors.Is(err, sql.ErrNoRows) {
		err = errors.New("không có tệp này")
	}
	return
}

// TepThieu liệt kê các tệp đã có tên trong bản sao mà chưa chép nội dung sang.
func (b *BanSao) TepThieu(toiDa int) (ds []string) {
	r, err := b.k.doc.Query("SELECT id FROM tep_nop n WHERE bo=0 AND NOT EXISTS (SELECT 1 FROM tep_du_lieu d WHERE d.id=n.id) LIMIT ?", toiDa)
	if err != nil {
		return nil
	}
	defer r.Close()
	for r.Next() {
		var s string
		if r.Scan(&s) == nil {
			ds = append(ds, s)
		}
	}
	return
}

func (b *BanSao) LuuTep(id string, du []byte) error {
	_, err := b.k.ghi.Exec("INSERT OR IGNORE INTO tep_du_lieu VALUES (?,?)", id, du)
	return err
}

// ---- Chấm ----

// NapDapAn mở đáp án trong bộ nhớ để chấm bài đã nộp ngay giữa ca. Không đổi trạng thái ca, không ghi đáp án xuống đĩa.
func (c *Ca) NapDapAn(ma string) error {
	if c.dapAnHien() != nil {
		return nil
	}
	da, err := c.vo.MoDapAn(ma)
	if err != nil {
		return err
	}
	m := map[string]DapAnDe{}
	for _, d := range da {
		m[d.MaDe] = d
	}
	c.mu.Lock()
	c.dapAnTam = m
	c.mu.Unlock()
	return nil
}

func (c *Ca) dapAnHien() map[string]DapAnDe {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.dapAn != nil {
		return c.dapAn
	}
	return c.dapAnTam
}

// CoDapAn cho biết đã chấm được bài chưa.
func (c *Ca) CoDapAn() bool { return c.dapAnHien() != nil }

// baiLam gom câu trả lời để chấm. Câu thực hành chỉ tính khi máy chủ thật sự giữ tệp. Cần giữ b.mu.
func (b *bai) baiLam(da DapAnDe) (tl map[int]string, tay map[int]float64) {
	tl, tay = make(map[int]string, len(b.traLoi)), map[int]float64{}
	for n, t := range b.traLoi {
		tl[n] = t.GiaTri
	}
	for _, q := range da.Cau {
		if q.Loai == ThucHanh {
			tl[q.So] = tenCacTep(b.tep[q.So])
		}
	}
	for n, ds := range b.tep { // chưa mở đáp án thì vẫn biết câu nào có tệp
		tl[n] = tenCacTep(ds)
	}
	for n, d := range b.tay {
		if d.Co {
			tay[n] = d.Diem
		}
	}
	return
}

func tenCacTep(ds []TepNop) string {
	var r []string
	for _, t := range ds {
		r = append(r, t.Ten)
	}
	return strings.Join(r, "\n")
}

// ChamTay ghi điểm một câu tự luận hoặc thực hành. diem nil là xóa điểm đã chấm.
func (c *Ca) ChamTay(sbd string, cau int, diem *float64, nhanXet, nguoi string) error {
	ds, err := c.chon([]string{sbd})
	if err != nil {
		return err
	}
	b := ds[0]
	da := c.dapAnHien()[b.ts.MaDe]
	if cau < 1 || cau > len(da.Cau) || !da.Cau[cau-1].Loai.ChamTay() {
		return errors.New("câu này không chấm tay")
	}
	d := diemTay{NhanXet: strings.TrimSpace(nhanXet)}
	if len([]rune(d.NhanXet)) > 500 {
		return errors.New("nhận xét dài quá 500 ký tự")
	}
	ct := fmt.Sprintf("Câu %d: xóa điểm", cau)
	if diem != nil {
		d.Diem, d.Co = *diem, true
		if toi := da.Cau[cau-1].Diem; d.Diem < 0 || d.Diem > toi || !DungBuoc(d.Diem) && d.Diem != toi {
			return fmt.Errorf("điểm câu này từ 0 đến %v, theo bước 0,25", toi)
		}
		ct = fmt.Sprintf("Câu %d: %v", cau, d.Diem)
	}
	b.mu.Lock()
	nop := b.nopLuc != 0
	b.mu.Unlock()
	if !nop {
		return errors.New("em này chưa nộp bài")
	}
	luc := c.gio()
	if err := <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		var x any
		if d.Co {
			x = d.Diem
		}
		if _, err := tx.Exec("INSERT OR REPLACE INTO diem_tay (sbd, cau, diem, nhan_xet, nguoi, luc, rev) VALUES (?,?,?,?,?,?,?)", sbd, cau, x, d.NhanXet, nguoi, luc, rev); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, sbd, nguoi, "cham_tay", ct)
	}, func() {
		b.mu.Lock()
		b.tay[cau] = d
		b.mu.Unlock()
	}); err != nil {
		return err
	}
	return c.cham(ds)
}

// BaiTay là bài làm của một em ở một câu chấm tay.
type BaiTay struct {
	SBD     string   `json:"sbd"`
	HoTen   string   `json:"ho_ten"`
	Lop     string   `json:"lop"`
	Cau     int      `json:"c"` // số câu trong mã đề của em
	TraLoi  string   `json:"tra_loi"`
	Tep     []TepNop `json:"tep"`
	Diem    *float64 `json:"diem"`
	NhanXet string   `json:"nhan_xet"`
}

// CauTay gom bài của mọi em ở cùng một câu gốc, để giáo viên chấm lần lượt theo câu.
type CauTay struct {
	Goc      int      `json:"goc"`
	Loai     Loai     `json:"loai"`
	NoiDung  string   `json:"nd"`
	Anh      string   `json:"anh,omitempty"`
	HuongDan string   `json:"huong_dan"`
	Diem     float64  `json:"diem"`
	BoTrong  int      `json:"bo_trong"` // số em nộp mà không làm câu này, tự nhận 0 điểm
	Bai      []BaiTay `json:"bai"`
}

func (c *Ca) CauChamTay() ([]*CauTay, error) {
	da := c.dapAnHien()
	if da == nil {
		return nil, errors.New("chưa mở được đáp án để chấm")
	}
	theo := map[int]*CauTay{}
	for _, s := range c.thuTu {
		b := c.bai[s]
		b.mu.Lock()
		nop := b.nopLuc != 0
		tl, _ := b.baiLam(da[b.ts.MaDe])
		tay, tep := maps.Clone(b.tay), maps.Clone(b.tep)
		b.mu.Unlock()
		if !nop {
			continue
		}
		for _, q := range da[b.ts.MaDe].Cau {
			if !q.Loai.ChamTay() {
				continue
			}
			x := theo[q.Goc]
			if x == nil {
				de, err := c.deRo(b.ts.MaDe)
				if err != nil {
					return nil, err
				}
				g := de.Cau[q.So-1]
				x = &CauTay{Goc: q.Goc, Loai: q.Loai, NoiDung: g.NoiDung, Anh: g.Anh, HuongDan: q.Dung, Diem: q.Diem, Bai: []BaiTay{}}
				theo[q.Goc] = x
			}
			if strings.TrimSpace(tl[q.So]) == "" {
				x.BoTrong++
				continue
			}
			y := BaiTay{SBD: s, HoTen: b.ts.HoTen, Lop: b.ts.Lop, Cau: q.So, TraLoi: tl[q.So], Tep: append([]TepNop{}, tep[q.So]...), NhanXet: tay[q.So].NhanXet}
			if d := tay[q.So]; d.Co {
				y.Diem = &d.Diem
			}
			x.Bai = append(x.Bai, y)
		}
	}
	return slices.SortedFunc(maps.Values(theo), func(a, b *CauTay) int { return cmp.Compare(a.Goc, b.Goc) }), nil
}

// CoCauChamTay cho biết đề có câu tự luận hay thực hành không.
func (c *Ca) CoCauChamTay() bool {
	for _, d := range c.dapAnHien() {
		return slices.ContainsFunc(d.Cau, func(q DapAnCau) bool { return q.Loai.ChamTay() })
	}
	return false
}

// ---- Phiếu xác nhận nộp bài ----

type CauPhieu struct {
	So      int      `json:"so"`
	Loai    Loai     `json:"loai"`
	SoY     int      `json:"so_y,omitempty"` // số ý của câu đúng sai, ghép nối
	TraLoi  string   `json:"tra_loi"`
	Dung    string   `json:"dung,omitempty"`
	Diem    *float64 `json:"diem,omitempty"` // không có khi chưa mở đáp án hoặc còn chờ chấm
	Toi     float64  `json:"toi"`
	NoiDung string   `json:"nd,omitempty"`
	NhanXet string   `json:"nhan_xet,omitempty"`
}

type PhieuBai struct {
	SBD      string     `json:"sbd"`
	HoTen    string     `json:"ho_ten"`
	NgaySinh string     `json:"ngay_sinh"`
	Lop      string     `json:"lop"`
	Phong    string     `json:"phong"`
	MaDe     string     `json:"ma_de"`
	NopLuc   int64      `json:"nop_luc"`
	NopKieu  string     `json:"nop_kieu"`
	Cau      []CauPhieu `json:"cau"`
	CoDiem   bool       `json:"co_diem"`
	Diem     float64    `json:"diem"`
	Tho      float64    `json:"tho"`
	Toi      float64    `json:"toi"`
	ChoCham  int        `json:"cho_cham"`
}

// PhieuCua dựng phiếu của một em đã nộp. coDung: kèm đáp án đúng; coDiem: kèm điểm; coNoiDung: kèm câu hỏi của phần tự luận, trả lời ngắn.
func (c *Ca) PhieuCua(sbd string, coDung, coDiem, coNoiDung bool) (*PhieuBai, error) {
	b := c.bai[sbd]
	if b == nil {
		return nil, fmt.Errorf("không có số báo danh %s", sbd)
	}
	de, err := c.deRo(b.ts.MaDe)
	if err != nil {
		return nil, err
	}
	dapAn := c.dapAnHien()
	da := dapAn[b.ts.MaDe]
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.nopLuc == 0 {
		return nil, errors.New("em này chưa nộp bài")
	}
	tl, tay := b.baiLam(da)
	p := &PhieuBai{SBD: sbd, HoTen: b.ts.HoTen, NgaySinh: b.ts.NgaySinh, Lop: b.ts.Lop, Phong: b.ts.Phong, MaDe: b.ts.MaDe, NopLuc: b.nopLuc, NopKieu: b.nopKieu, CoDiem: coDiem && dapAn != nil}
	var k KetQuaCham
	if p.CoDiem {
		k = ChamDu(da, tl, tay, c.vo.CaiDat)
		p.Diem, p.Tho, p.Toi, p.ChoCham = k.Diem, k.Tho, k.Toi, len(k.ChoCham)
	}
	for i, q := range de.Cau {
		x := CauPhieu{So: q.So, Loai: q.Loai, SoY: len(q.PhuongAn), TraLoi: tl[q.So], Toi: q.Diem, NhanXet: b.tay[q.So].NhanXet}
		if q.Loai == ThucHanh {
			x.TraLoi = tenCacTep(b.tep[q.So])
		}
		if q.Loai == TracNghiem {
			x.SoY = 0
		}
		if p.CoDiem {
			if d, co := k.TheoCau[q.So]; co {
				x.Diem = &d
			}
			if coDung && !q.Loai.ChamTay() {
				x.Dung = da.Cau[i].Dung
			}
		}
		if coNoiDung && (q.Loai == TraLoiNgan || q.Loai.ChamTay()) {
			x.NoiDung = q.NoiDung
		}
		p.Cau = append(p.Cau, x)
	}
	return p, nil
}

// NhanIn chọn bài nộp sớm nhất chưa in và đánh dấu luôn, nên hai trạm in cùng bật cũng không in trùng.
// Bài được mở lại rồi nộp lần nữa thì in lại phiếu mới. con: số bài còn chờ in sau bài này.
func (c *Ca) NhanIn() (sbd string, con int, err error) {
	c.khoaIn.Lock()
	defer c.khoaIn.Unlock()
	som := int64(0)
	for _, s := range c.thuTu {
		b := c.bai[s]
		b.mu.Lock()
		if b.nopLuc != 0 && b.inLuc < b.nopLuc {
			con++
			if sbd == "" || b.nopLuc < som {
				sbd, som = s, b.nopLuc
			}
		}
		b.mu.Unlock()
	}
	if sbd == "" {
		return "", 0, nil
	}
	if err := c.DanhDauIn([]string{sbd}); err != nil {
		return "", 0, err
	}
	if c.CoDapAn() {
		err = c.cham([]*bai{c.bai[sbd]})
	}
	return sbd, con - 1, err
}

// DanhDauIn ghi nhận đã gửi lệnh in phiếu của các em này.
func (c *Ca) DanhDauIn(sbd []string) error {
	ds, err := c.chon(sbd)
	if err != nil {
		return err
	}
	luc := c.gio()
	return <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		for _, b := range ds {
			if _, err := tx.Exec("INSERT INTO phieu_in (sbd, luc, lan, rev) VALUES (?1,?2,1,?3) ON CONFLICT (sbd) DO UPDATE SET luc=?2, lan=lan+1, rev=?3", b.ts.SBD, luc, rev); err != nil {
				return err
			}
		}
		return nil
	}, func() {
		for _, b := range ds {
			b.mu.Lock()
			b.inLuc = luc
			b.mu.Unlock()
		}
	})
}

// napPhanNop đọc tệp nộp, điểm chấm tay và dấu đã in khi mở lại ca.
func (c *Ca) napPhanNop() error {
	quet := func(q string, f func(*sql.Rows) error) error {
		r, err := c.kho.doc.Query(q)
		if err != nil {
			return err
		}
		defer r.Close()
		for r.Next() {
			if err := f(r); err != nil {
				return err
			}
		}
		return r.Err()
	}
	return errors.Join(
		quet("SELECT sbd, id, cau, ten, co, luc FROM tep_nop WHERE bo=0 ORDER BY luc, id", func(r *sql.Rows) error {
			var s string
			var t TepNop
			err := r.Scan(&s, &t.ID, &t.Cau, &t.Ten, &t.Co, &t.Luc)
			if b := c.bai[s]; b != nil {
				b.tep[t.Cau] = append(b.tep[t.Cau], t)
			}
			return err
		}),
		quet("SELECT sbd, cau, diem, nhan_xet FROM diem_tay", func(r *sql.Rows) error {
			var s string
			var n int
			var x sql.NullFloat64
			var d diemTay
			err := r.Scan(&s, &n, &x, &d.NhanXet)
			d.Diem, d.Co = x.Float64, x.Valid
			if b := c.bai[s]; b != nil {
				b.tay[n] = d
			}
			return err
		}),
		quet("SELECT sbd, luc FROM phieu_in", func(r *sql.Rows) error {
			var s string
			var l int64
			err := r.Scan(&s, &l)
			if b := c.bai[s]; b != nil {
				b.inLuc = l
			}
			return err
		}))
}

// demChoCham tính lại số câu còn chờ chấm của từng em khi mở một ca đã chấm.
func (c *Ca) demChoCham() {
	if c.dapAn == nil {
		return
	}
	for _, b := range c.bai {
		da := c.dapAn[b.ts.MaDe]
		tl, tay := b.baiLam(da)
		b.choCham = len(ChamDu(da, tl, tay, c.vo.CaiDat).ChoCham)
	}
}
