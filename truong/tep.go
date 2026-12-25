package truong

import (
	"bytes"
	"cmp"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
	"github.com/thiebithocsovn/khaothiquocgia/may"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

/*
Tệp học sinh nộp, tới 1 GB mỗi tệp.

Trình duyệt gửi từng phần. Mỗi phần ghi thẳng xuống đĩa rồi mới trả lời, nên máy chủ không giữ tệp trong bộ nhớ và rớt mạng
thì gửi tiếp từ chỗ dở. Đủ mọi phần thì tệp được đổi sang tên chính thức, rồi tên tệp mới vào SQLite. Tệp nằm trong thư mục
<ca>.db.tep cạnh file của ca. Tệp nộp bằng bản 3.7 về trước nằm trong bảng tep_du_lieu, vẫn đọc được.
*/

const (
	TepLonNhat  = 1 << 30 // một tệp
	TepMoiCau   = 5       // số tệp của một câu
	PhanLonNhat = 8 << 20 // một lần gửi

	guiNot   = 15 * 60_000 // tệp bắt đầu gửi trước giờ nộp được nhận nốt trong khoảng này
	conGui   = 60_000      // quá lâu không có phần mới thì coi như em đã ngừng gửi
	chuaDia  = 2 << 30     // luôn chừa lại cho bài làm, nhật ký và điểm
	duoiTam  = ".tam"
	soDangMo = 4 * TepMoiCau // số tệp một em gửi dở cùng lúc
)

var (
	ErrGuiLai  = errors.New("Máy chủ không còn giữ phần đã gửi. Gửi lại tệp từ đầu.")
	ErrDangGhi = errors.New("Phần trước của tệp còn đang ghi.")

	conTrong = may.ConTrong // đổi được khi kiểm thử
)

// phanNop là một tệp đang gửi dở. Chỉ nằm trong bộ nhớ: máy chủ khởi động lại thì em gửi lại tệp đó.
//
// Thứ tự khóa: ghi, rồi bai.nopTep, rồi bai.mu. Đang giữ nopTep thì chỉ được TryLock ghi, không được chờ.
type phanNop struct {
	ma, ten, dau string // dau: dấu nhận ra tệp ở máy học sinh, để chọn lại đúng tệp đó thì gửi tiếp
	cau          int
	co           int64
	moLuc        int64

	ghi sync.Mutex // giữ suốt lúc nhận và ghi một phần

	// Các trường dưới giữ bằng bai.nopTep.
	da   int64
	luc  int64
	xong *TepNop // đã đủ; giữ lại để em hỏi lại khi câu trả lời bị rớt giữa đường
	bo   bool
}

func thuMucTep(f string) string        { return f + ".tep" }
func (k *kho) tepDia(ma string) string { return filepath.Join(k.dirTep, ma) }
func maTepHopLe(s string) bool         { _, err := hex.DecodeString(s); return err == nil && len(s) == 24 }
func coTep(f string) (int64, bool)     { s, err := os.Stat(f); return tepCo(s, err) }
func tepCo(s os.FileInfo, err error) (int64, bool) {
	if err != nil || !s.Mode().IsRegular() {
		return 0, false
	}
	return s.Size(), true
}

// donTep bỏ các phần gửi dở và những tệp không còn tên trong ca. Chỉ gọi khi vừa mở file, lúc chưa ai gửi gì.
func (k *kho) donTep() {
	ds, err := os.ReadDir(k.dirTep)
	if err != nil {
		return
	}
	giu := map[string]bool{}
	r, err := k.doc.Query("SELECT id FROM tep_nop WHERE bo=0")
	if err != nil {
		return
	}
	defer r.Close()
	for r.Next() {
		var s string
		if r.Scan(&s) != nil {
			return
		}
		giu[s] = true
	}
	if r.Err() != nil { // đọc chưa trọn danh sách thì không xóa gì
		return
	}
	for _, d := range ds {
		if !giu[strings.TrimSuffix(d.Name(), duoiTam)] || k.boTam && strings.HasSuffix(d.Name(), duoiTam) {
			os.Remove(filepath.Join(k.dirTep, d.Name()))
		}
	}
}

// kiemTep kiểm những gì biết được trước khi nhận tệp. Trả về tên đã làm sạch.
func (c *Ca) kiemTep(e *bai, cau int, ten string, co int64) (string, error) {
	ten = tenTepSach(ten)
	switch {
	case co <= 0:
		return "", errors.New("Tệp này trống.")
	case co > TepLonNhat:
		return "", errors.New("Tệp lớn quá 1 GB.")
	case duoiCam[strings.ToLower(path.Ext(ten))]:
		return "", errors.New("Không nhận tệp chạy được. Em nộp tệp bài làm.")
	}
	de, err := c.deRo(e.ts.MaDe)
	if err != nil {
		return "", errors.New("Kỳ thi chưa bắt đầu.")
	}
	if cau < 1 || cau > len(de.Cau) || de.Cau[cau-1].Loai != ThucHanh || de.Cau[cau-1].Nop == NopLienKet || de.Cau[cau-1].Nop == NopTrucTiep {
		return "", errors.New("Câu này không nộp tệp.")
	}
	if e.mu.Lock(); c.vo.HaiPhan && e.phan1Luc == 0 {
		e.mu.Unlock()
		return "", errors.New("Em nộp phần trắc nghiệm trước rồi mới nộp bài thực hành.")
	}
	e.mu.Unlock()
	if l := TimLoaiTep(de.Cau[cau-1].LoaiTep); l != nil && !slices.Contains(l.Duoi, strings.ToLower(path.Ext(ten))) {
		return "", fmt.Errorf("Câu này chỉ nhận tệp %s. Em lưu bài đúng loại rồi nộp lại.", l.Ten)
	}
	return ten, nil
}

func (c *Ca) conCho(them int64) error {
	con, err := conTrong(filepath.Dir(c.kho.dirTep))
	if err != nil || con >= them+chuaDia { // không đo được thì cứ nhận, lúc ghi hỏng sẽ báo
		return nil
	}
	log.Printf("Ổ đĩa chỉ còn %d MB, không nhận thêm tệp nộp", con>>20)
	return errors.New("Máy chủ sắp hết chỗ chứa nên chưa nhận được tệp. Em báo thầy cô.")
}

// conNhanPhan như conNhan, nhưng tệp đã bắt đầu gửi trước giờ thì được gửi nốt. Cần giữ b.mu.
func (c *Ca) conNhanPhan(b *bai, luc, moLuc int64) error {
	c.mu.RLock()
	han := c.hanNop(b)
	c.mu.RUnlock()
	if moLuc <= han+anHan && luc <= han+guiNot {
		luc = min(luc, han)
	}
	return c.conNhan(b, luc)
}

func quaSoTep() error {
	return fmt.Errorf("Mỗi câu nộp nhiều nhất %d tệp. Xóa bớt tệp cũ trước.", TepMoiCau)
}

// MoTep xin gửi một tệp. Trả về mã để gửi các phần và số byte máy chủ đã có: khác 0 khi em gửi tiếp tệp đang dở.
func (c *Ca) MoTep(phien string, cau int, ten string, co int64, dau string) (string, int64, error) {
	e := c.timPhien(phien)
	if e == nil {
		return "", 0, ErrPhienCu
	}
	ten, err := c.kiemTep(e, cau, ten, co)
	if err != nil {
		return "", 0, err
	}
	luc := c.gio()
	e.nopTep.Lock()
	defer e.nopTep.Unlock()
	e.mu.Lock()
	err = c.conNhan(e, luc)
	n := len(e.tep[cau])
	e.mu.Unlock()
	if err != nil {
		return "", 0, err
	}
	for _, p := range e.dangNop {
		if p.cau == cau && p.ten == ten && p.co == co && p.dau == dau && dau != "" && (p.xong != nil || n < TepMoiCau) {
			return p.ma, p.da, nil
		}
	}
	if n >= TepMoiCau {
		return "", 0, quaSoTep()
	}
	if err := c.conCho(co); err != nil {
		return "", 0, err
	}
	for len(e.dangNop) >= soDangMo { // em chọn tệp khác liên tục: bỏ tệp lâu nhất không có phần mới
		cu := slices.MinFunc(e.dangNop, func(a, b *phanNop) int { return cmp.Compare(a.luc, b.luc) })
		c.boPhan(e, cu)
	}
	p := &phanNop{ma: hex.EncodeToString(matma.NgauNhien(12)), ten: ten, dau: dau, cau: cau, co: co, moLuc: luc, luc: luc}
	if err := os.MkdirAll(c.kho.dirTep, 0o700); err != nil {
		return "", 0, loiGhiTep(err)
	}
	f, err := os.OpenFile(c.kho.tepDia(p.ma)+duoiTam, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", 0, loiGhiTep(err)
	}
	f.Close()
	e.dangNop = append(e.dangNop, p)
	return p.ma, 0, nil
}

func loiGhiTep(err error) error {
	log.Printf("Không ghi được tệp nộp: %v", err)
	return errors.New("Máy chủ chưa ghi được tệp. Em báo thầy cô.")
}

// boPhan bỏ một tệp gửi dở. Cần giữ e.nopTep.
func (c *Ca) boPhan(e *bai, p *phanNop) {
	p.bo = true
	e.dangNop = slices.DeleteFunc(e.dangNop, func(x *phanNop) bool { return x == p })
	e.guiLuc.Store(0)
	if p.xong == nil && p.ghi.TryLock() { // đang ghi dở thì bên ghi tự xóa khi ghi xong
		os.Remove(c.kho.tepDia(p.ma) + duoiTam)
		p.ghi.Unlock()
	}
}

// dangGuiDo cho biết em còn tệp nào gửi chưa xong.
func (e *bai) dangGuiDo() bool {
	e.nopTep.Lock()
	defer e.nopTep.Unlock()
	return slices.ContainsFunc(e.dangNop, func(p *phanNop) bool { return p.xong == nil })
}

// boMoiPhan dọn các tệp gửi dở khi ca thi kết thúc.
func (c *Ca) boMoiPhan() {
	for _, e := range c.bai {
		e.nopTep.Lock()
		for _, p := range slices.Clone(e.dangNop) {
			c.boPhan(e, p)
		}
		e.nopTep.Unlock()
	}
}

// GhiPhan nhận một phần của tệp, bắt đầu từ byte thứ tu. Trả về số byte đã có trên đĩa; đủ cả tệp thì trả về tệp đã nộp.
// tu khác chỗ máy chủ đang chờ thì không ghi gì, chỉ báo lại chỗ cần gửi tiếp.
func (c *Ca) GhiPhan(phien, ma string, tu int64, r io.Reader) (int64, *TepNop, error) {
	e := c.timPhien(phien)
	if e == nil {
		return 0, nil, ErrPhienCu
	}
	e.nopTep.Lock()
	i := slices.IndexFunc(e.dangNop, func(p *phanNop) bool { return p.ma == ma })
	if i < 0 {
		e.nopTep.Unlock()
		return 0, nil, ErrGuiLai
	}
	p := e.dangNop[i]
	if !p.ghi.TryLock() { // đường truyền cũ chưa đứt hẳn: em thử lại sau vài giây
		e.nopTep.Unlock()
		return 0, nil, ErrDangGhi
	}
	defer p.ghi.Unlock()
	da, xong := p.da, p.xong
	e.nopTep.Unlock()
	if xong != nil || tu != da {
		return da, xong, nil
	}
	luc := c.gio()
	e.mu.Lock()
	err := c.conNhanPhan(e, luc, p.moLuc)
	e.mu.Unlock()
	if err == nil {
		err = c.conCho(PhanLonNhat)
	}
	if err != nil {
		return da, nil, err
	}
	e.guiLuc.Store(luc)
	n, loiGhi := ghiTiep(c.kho.tepDia(ma)+duoiTam, da, io.LimitReader(r, min(PhanLonNhat, p.co-da)))
	luc = c.gio()

	e.nopTep.Lock()
	defer e.nopTep.Unlock()
	if p.bo {
		os.Remove(c.kho.tepDia(ma) + duoiTam)
		return 0, nil, ErrGuiLai
	}
	p.da += n
	p.luc = luc
	e.guiLuc.Store(luc)
	if loiGhi != nil || p.da < p.co {
		return p.da, nil, loiGhi
	}
	e.guiLuc.Store(0)
	if p.xong, err = c.chotTep(e, p); err != nil {
		return p.da, nil, err
	}
	return p.da, p.xong, nil
}

// ghiTiep ghi vào giữa tệp rồi ép xuống đĩa. n là số byte đã nằm chắc trên đĩa, kể cả khi đường truyền đứt giữa chừng.
func ghiTiep(ten string, tu int64, r io.Reader) (n int64, err error) {
	f, err := os.OpenFile(ten, os.O_WRONLY, 0)
	if err != nil {
		return 0, loiGhiTep(err)
	}
	defer f.Close()
	d := &docNho{r: r}
	n, err = io.CopyBuffer(struct{ io.Writer }{io.NewOffsetWriter(f, tu)}, d, make([]byte, 256<<10))
	if s := f.Sync(); s != nil {
		return 0, loiGhiTep(s)
	}
	if err != nil && d.loi == nil { // hỏng ở phía ghi, không phải do đường truyền
		return 0, loiGhiTep(err)
	}
	if err != nil {
		err = errors.New("Đường truyền đứt giữa chừng.")
	}
	return
}

// docNho nhớ lỗi của bên gửi, để phân biệt với lỗi ghi đĩa.
type docNho struct {
	r   io.Reader
	loi error
}

func (d *docNho) Read(b []byte) (int, error) {
	n, err := d.r.Read(b)
	if err != nil && err != io.EOF {
		d.loi = err
	}
	return n, err
}

// chotTep đổi tệp đã đủ sang tên chính thức và ghi vào bài của em. Cần giữ e.nopTep, để hai tệp xong cùng lúc không vượt số tệp.
func (c *Ca) chotTep(e *bai, p *phanNop) (*TepNop, error) {
	luc := c.gio()
	e.mu.Lock()
	err := c.conNhanPhan(e, luc, p.moLuc)
	n, sbd := len(e.tep[p.cau]), e.ts.SBD
	e.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if n >= TepMoiCau {
		return nil, quaSoTep()
	}
	f := c.kho.tepDia(p.ma)
	if co, ok := coTep(f + duoiTam); !ok || co != p.co {
		return nil, ErrGuiLai
	}
	if err := os.Rename(f+duoiTam, f); err != nil {
		return nil, loiGhiTep(err)
	}
	t := TepNop{ID: p.ma, Cau: p.cau, Ten: p.ten, Co: int(p.co), Luc: luc}
	if err := <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("INSERT INTO tep_nop (id, sbd, cau, ten, co, luc, bo, rev) VALUES (?,?,?,?,?,?,0,?)", t.ID, sbd, t.Cau, t.Ten, t.Co, luc, rev); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, sbd, "", "nop_tep", fmt.Sprintf("Câu %d: %s", t.Cau, t.Ten))
	}, func() {
		e.mu.Lock()
		e.tep[t.Cau] = append(e.tep[t.Cau], t)
		e.mu.Unlock()
	}); err != nil {
		os.Rename(f, f+duoiTam)
		return nil, loiGhiTep(err)
	}
	return &t, nil
}

// HuyTep bỏ một tệp đang gửi dở.
func (c *Ca) HuyTep(phien, ma string) error {
	e := c.timPhien(phien)
	if e == nil {
		return ErrPhienCu
	}
	e.nopTep.Lock()
	defer e.nopTep.Unlock()
	for _, p := range e.dangNop {
		if p.ma == ma {
			c.boPhan(e, p)
			break
		}
	}
	return nil
}

// NopTep nhận trọn một tệp nhỏ trong một lần gửi, như trang học sinh trước bản 3.8.
func (c *Ca) NopTep(phien string, cau int, ten string, b []byte) (TepNop, error) {
	return c.NopTepLien(phien, cau, ten, int64(len(b)), bytes.NewReader(b))
}

// NopTepLien nhận trọn một tệp từ một luồng đọc.
func (c *Ca) NopTepLien(phien string, cau int, ten string, co int64, r io.Reader) (TepNop, error) {
	ma, _, err := c.MoTep(phien, cau, ten, co, "")
	if err != nil {
		return TepNop{}, err
	}
	for tu := int64(0); ; {
		da, t, err := c.GhiPhan(phien, ma, tu, r)
		if err == nil && t == nil && da == tu {
			err = errors.New("Tệp gửi chưa trọn. Em nộp lại.")
		}
		if err != nil {
			c.HuyTep(phien, ma)
			return TepNop{}, err
		}
		if t != nil {
			return *t, nil
		}
		tu = da
	}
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
	if err := <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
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
	}); err != nil {
		return err
	}
	e.dangNop = slices.DeleteFunc(e.dangNop, func(p *phanNop) bool { return p.ma == id })
	os.Remove(c.kho.tepDia(id)) // đang có người tải thì chưa xóa được, lần mở sau sẽ dọn
	return nil
}

// ---- Đọc lại ----

// TepMo là một tệp đã nộp đang mở để đọc. Nhớ gọi Close.
type TepMo struct {
	io.ReadSeeker
	SBD, Ten string
	Co       int64
	dong     func() error
}

func (t *TepMo) Close() error { return t.dong() }

func (k *kho) moTepDia(id string) (io.ReadSeeker, int64, func() error, error) {
	if maTepHopLe(id) {
		if f, err := os.Open(k.tepDia(id)); err == nil {
			if co, ok := tepCo(f.Stat()); ok {
				return f, co, f.Close, nil
			}
			f.Close()
		}
	}
	var b []byte // tệp nộp bằng bản 3.7 về trước
	if err := k.doc.QueryRow("SELECT du_lieu FROM tep_du_lieu WHERE id=?", id).Scan(&b); err != nil {
		return nil, 0, nil, err
	}
	return bytes.NewReader(b), int64(len(b)), func() error { return nil }, nil
}

// MoTepNop mở một tệp cho người chấm hoặc máy dự phòng.
func (c *Ca) MoTepNop(id string) (*TepMo, error) {
	t := &TepMo{}
	err := c.kho.doc.QueryRow("SELECT sbd, ten FROM tep_nop WHERE id=? AND bo=0", id).Scan(&t.SBD, &t.Ten)
	if err == nil {
		t.ReadSeeker, t.Co, t.dong, err = c.kho.moTepDia(id)
	}
	if errors.Is(err, sql.ErrNoRows) {
		err = errors.New("không có tệp này")
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// DocTep đọc trọn một tệp vào bộ nhớ. Chỉ dùng cho tệp nhỏ.
func (c *Ca) DocTep(id string) (sbd, ten string, b []byte, err error) {
	t, err := c.MoTepNop(id)
	if err != nil {
		return
	}
	defer t.Close()
	b, err = io.ReadAll(t)
	return t.SBD, t.Ten, b, err
}

// ---- Máy dự phòng ----

// TepThieu liệt kê các tệp đã có tên trong bản sao mà chưa chép xong nội dung. Chỉ vòng chép của máy dự phòng gọi.
func (b *BanSao) TepThieu(toiDa int) (ds []string) {
	if b.du == nil {
		b.du = map[string]bool{}
	}
	r, err := b.k.doc.Query("SELECT id FROM tep_nop n WHERE bo=0 AND NOT EXISTS (SELECT 1 FROM tep_du_lieu d WHERE d.id=n.id) ORDER BY co, id")
	if err != nil {
		return nil
	}
	defer r.Close()
	for r.Next() && len(ds) < toiDa {
		var s string
		if r.Scan(&s) != nil || b.du[s] {
			continue
		}
		if _, co := coTep(b.k.tepDia(s)); co {
			b.du[s] = true
		} else {
			ds = append(ds, s)
		}
	}
	return
}

// DaChep cho biết bản sao đã có bao nhiêu byte đầu của một tệp.
func (b *BanSao) DaChep(id string) int64 {
	n, _ := coTep(b.k.tepDia(id) + duoiTam)
	return n
}

// ChepPhan nối một đoạn vào tệp đang chép dở. Trả về true khi tệp đã đủ.
func (b *BanSao) ChepPhan(id string, du []byte) (bool, error) {
	var co int64
	if !maTepHopLe(id) {
		return false, errors.New("mã tệp không hợp lệ")
	}
	if err := b.k.doc.QueryRow("SELECT co FROM tep_nop WHERE id=? AND bo=0", id).Scan(&co); err != nil {
		return false, err
	}
	if err := os.MkdirAll(b.k.dirTep, 0o700); err != nil {
		return false, err
	}
	ten := b.k.tepDia(id)
	f, err := os.OpenFile(ten+duoiTam, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return false, err
	}
	_, err = f.Write(du)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return false, err
	}
	switch n := b.DaChep(id); {
	case n < co:
		return false, nil
	case n > co: // chép lẫn hai lần: làm lại từ đầu
		os.Remove(ten + duoiTam)
		return false, errors.New("tệp chép về dài hơn bản gốc")
	}
	return true, os.Rename(ten+duoiTam, ten)
}

func (b *BanSao) LuuTep(id string, du []byte) error {
	_, err := b.ChepPhan(id, du)
	return err
}
