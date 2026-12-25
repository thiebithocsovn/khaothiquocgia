package truong

import (
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// Trạng thái của ca thi.
const (
	Cho     = "cho"
	DangThi = "dang_thi"
	KetThuc = "ket_thuc"
	DaCham  = "da_cham"
)

const (
	choBatDau  = 10_000  // sau khi nhập mã mở đề, mọi máy đếm ngược cùng lúc (ms)
	anHan      = 60_000  // thời gian gửi nốt phần cuối sau khi hết giờ (ms)
	matKetNoi  = 16_000  // không thấy nhịp trong khoảng này là mất kết nối (ms), khi nhịp là 5 giây
	hanChoPhep = 600_000 // giám thị cho đổi máy thì có hiệu lực 10 phút (ms)
	khoaDoMa   = 30_000  // gõ sai 5 lần thì chờ (ms)
)

var (
	ErrPhienCu   = errors.New("phiên này không còn hiệu lực")
	ErrSaiMa     = errors.New("Số báo danh hoặc mã riêng chưa đúng. Em xem lại phiếu dự thi.")
	ErrSaiSBD    = errors.New("Số báo danh không có trong danh sách của kỳ thi này.")
	ErrSaiLop    = errors.New("Không có số báo danh này trong lớp em vừa nhập. Em xem lại số báo danh và lớp.")
	ErrThuNhieu  = errors.New("Em đã gõ sai nhiều lần. Chờ 30 giây rồi thử lại.")
	ErrChoDoiMay = errors.New("Em đang thi ở máy khác. Chờ giám thị cho phép đổi máy.")
	ErrDaNop     = errors.New("Bài của em đã được nộp.")
	ErrHetCa     = errors.New("Kỳ thi đã kết thúc.")
	ErrHetGio    = errors.New("Em đã hết giờ làm bài.")
	ErrHetHanVao = errors.New("Đã quá giờ vào làm bài của kỳ thi này. Em báo thầy cô.")
)

// TraLoiGui là một câu gửi từ máy học sinh: số câu, số thứ tự lần sửa, giá trị.
type TraLoiGui struct {
	C int    `json:"c"`
	L int64  `json:"l"`
	G string `json:"g"`
}

type SuKien struct {
	Loai    string `json:"loai"`
	ChiTiet string `json:"ct"`
	Luc     int64  `json:"t,omitempty"` // lúc xảy ra, tính theo giờ máy chủ; có khi máy học sinh gửi bù sau lúc mất mạng
}

type YeuCauNhip struct {
	TraLoi  []TraLoiGui `json:"tl"`
	SuKien  []SuKien    `json:"sk"`
	Roi     bool        `json:"roi"`
	Nop     string      `json:"nop"`
	DaTaiDe bool        `json:"da_tai_de"`
	CanKhoa bool        `json:"khoa"`
	Lam     bool        `json:"lam,omitempty"` // em vừa bấm “Làm bài”, ở ca tính giờ riêng từng em

	NopPhan1 bool `json:"nop_phan1,omitempty"` // em nộp phần đầu để sang phần thực hành, ở ca chia hai phần
}

type TraNhip struct {
	Gio       int64  `json:"gio"`
	TrangThai string `json:"trang_thai"`
	BatDau    int64  `json:"bat_dau"`
	HanNop    int64  `json:"han_nop"`
	CongGio   int64  `json:"cong_gio"`
	NopLuc    int64  `json:"nop_luc"`
	SoLuu     int    `json:"so_luu"`
	Muon      bool   `json:"muon,omitempty"`
	Khoa      []byte `json:"khoa,omitempty"`
	ViPham    int    `json:"vi_pham"`             // số lần cảnh báo gian lận máy chủ đã ghi
	GioRieng  bool   `json:"gio_rieng,omitempty"` // giờ tính từ lúc em bấm “Làm bài”
	LamLuc    int64  `json:"lam_luc,omitempty"`   // lúc em đã bấm; 0 là chưa bấm
	HanVao    int64  `json:"han_vao,omitempty"`   // sau lúc này không bấm được nữa
	HaiPhan   bool   `json:"hai_phan,omitempty"`  // nộp phần đầu xong mới mở phần thực hành
	Phan1Luc  int64  `json:"phan1_luc,omitempty"` // lúc em nộp phần đầu; 0 là chưa nộp
	KhoaTH    []byte `json:"khoa_th,omitempty"`   // khóa mở phần thực hành
	NhiemKy   int64  `json:"nhiem_ky"`
	NhipMs    int64  `json:"nhip_ms"` // bao lâu báo có mặt một lần; máy chủ giãn ra khi đông em
}

type KetQuaDangNhap struct {
	Phien   string         `json:"phien"`
	PhienSo int64          `json:"phien_so"`
	ThiSinh ThiSinh        `json:"thi_sinh"`
	Ca      map[string]any `json:"ca"`
	TraLoi  []TraLoiGui    `json:"tra_loi"`
	MayChu  []string       `json:"may_chu"`
	Tep     []TepNop       `json:"tep,omitempty"` // tệp em đã nộp, để mở lại trên máy khác vẫn thấy
	TraNhip TraNhip        `json:"nhip"`
}

type traLoi struct {
	GiaTri string
	Lan    int64
}

type bai struct {
	ts ThiSinh // không kèm ảnh và mã riêng khi gửi ra ngoài

	mu             sync.Mutex
	phien          string // SHA-256 của phiên, không lưu phiên gốc
	phienSo        int64
	may, ip        string
	batDau         int64 // lúc em bấm “Làm bài”, ở ca tính giờ riêng từng em
	phan1Luc       int64 // lúc em nộp phần đầu, ở ca chia hai phần
	congGio        int64
	nopLuc         int64
	nopKieu        string
	roiManHinh     int
	thoatMan       int // số lần thoát toàn màn hình mà không rời trang
	chuotPhai      int
	skDaGhi        map[SuKien]bool // các sự kiện đã nhận trong lần chạy này, để máy em gửi lại thì không đếm hai lần
	dangRoi        bool
	daTaiDe, coAnh bool
	tuKhoa         string
	thayLuc        int64
	traLoi         map[int]traLoi
	muon           map[int]traLoi
	coMuon         bool // từng có bài muộn được nhận
	diem           float64
	choCham        int // số câu có bài làm mà giáo viên chưa chấm
	tep            map[int][]TepNop
	tay            map[int]diemTay
	inLuc          int64
	nopTep         sync.Mutex   // giữ trước mu
	dangNop        []*phanNop   // các tệp gửi dở, giữ nopTep khi đọc ghi
	guiLuc         atomic.Int64 // lần gần nhất nhận được một phần tệp; 0 khi không gửi gì
	xinMay         string
	xinIP          string
	xinLuc         int64
	choDen         int64
	sai            map[string][2]int64 // ip -> số lần sai, khóa đến
}

type Ca struct {
	kho   *kho
	gio   func() int64
	vo    goi.Goi
	moLuc int64 // lúc nạp ca vào bộ nhớ: ngay sau đó chưa biết em nào còn kết nối

	lenh   sync.Mutex // mỗi lúc một lệnh mở đề, kết thúc, chấm
	khoaIn sync.Mutex // mỗi lúc một trạm in nhận bài

	// Thứ tự khóa: bai.mu trước, Ca.mu sau. Không chờ ghi đĩa khi đang giữ Ca.mu.
	mu        sync.RWMutex
	trangThai string
	batDau    int64
	hanVao    int64
	ketThuc   int64
	khoa      map[string][]byte
	dapAn     map[string]DapAnDe
	dapAnTam  map[string]DapAnDe // mở sớm để chấm bài đã nộp giữa ca, chỉ nằm trong bộ nhớ
	deMo      map[string]*DeThi
	theoPhien map[string]*bai

	bai   map[string]*bai
	soGon map[string]string // số báo danh bỏ các số 0 ở đầu -> số báo danh, để em gõ "12" thay cho "000012"
	thuTu []string
	phong []string // cố định từ lúc nạp ca
	de    map[string][]byte
	nhip  atomic.Int64
}

// TaoCa ghi gói đề đã mở vỏ thành một file SQLite mới.
func TaoCa(f string, g *goi.Goi) error {
	if len(g.ThiSinh) == 0 {
		return errors.New("gói đề không có thí sinh nào")
	}
	for _, t := range g.ThiSinh {
		if g.De[t.MaDe] == nil {
			return fmt.Errorf("thí sinh %s được chia mã đề %s nhưng gói không có mã đề này", t.SBD, t.MaDe)
		}
	}
	tam := f + ".tam"
	XoaFileCa(tam)
	k, err := moKho(tam)
	if err != nil {
		return err
	}
	vo := *g
	vo.De, vo.ThiSinh = nil, nil
	vj, _ := json.Marshal(vo)
	err = <-k.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("INSERT INTO ca_thi (id, vo, trang_thai, rev) VALUES (1,?,?,?)", string(vj), Cho, rev); err != nil {
			return err
		}
		for m, d := range g.De {
			if _, err := tx.Exec("INSERT INTO de_thi VALUES (?,?)", m, d); err != nil {
				return err
			}
		}
		for _, t := range g.ThiSinh {
			if _, err := tx.Exec("INSERT INTO thi_sinh VALUES (?,?,?,?,?,?,?,?)", t.SBD, t.HoTen, t.NgaySinh, t.Lop, t.Phong, t.MaDe, t.MaRieng, t.Anh); err != nil {
				return err
			}
			if _, err := tx.Exec("INSERT INTO bai_thi (sbd, rev) VALUES (?,?)", t.SBD, rev); err != nil {
				return err
			}
		}
		return nil
	}, nil)
	k.dong()
	if err != nil {
		XoaFileCa(tam)
		return err
	}
	return os.Rename(tam, f)
}

// XoaFileCa bỏ cả file của ca lẫn các tệp học sinh đã nộp.
func XoaFileCa(f string) {
	XoaCSDL(f)
	os.RemoveAll(thuMucTep(f))
}

// XoaCSDL chỉ bỏ file SQLite, để chép lại bản mới mà không phải chép lại các tệp đã nộp.
func XoaCSDL(f string) {
	for _, d := range []string{"", "-wal", "-shm", "-journal"} {
		os.Remove(f + d)
	}
}

// SaoFileCa chép trọn ca thi sang file mới, an toàn cả khi đang có người thi.
func SaoFileCa(c *Ca, f string) error {
	XoaFileCa(f)
	_, err := c.kho.doc.Exec("VACUUM INTO ?", f)
	return err
}

func MoCa(f string, gio func() int64) (*Ca, error) {
	k, err := moKho(f)
	if err != nil {
		return nil, err
	}
	c := &Ca{kho: k, gio: gio, moLuc: gio(), bai: map[string]*bai{}, de: map[string][]byte{}, theoPhien: map[string]*bai{}, soGon: map[string]string{}}
	c.nhip.Store(5000)
	k.boTam = true
	k.donTep()
	if err := c.nap(); err != nil {
		k.dong()
		return nil, err
	}
	daCo := map[string]bool{}
	for _, s := range c.thuTu {
		if p := c.bai[s].ts.Phong; !daCo[p] {
			c.phong = append(c.phong, p)
			daCo[p] = true
		}
		g := strings.TrimLeft(s, "0")
		if _, co := c.soGon[g]; co {
			c.soGon[g] = "" // hai số báo danh cùng dạng gọn: bắt buộc gõ đủ
		} else {
			c.soGon[g] = s
		}
	}
	return c, nil
}

func (c *Ca) Dong() { c.kho.dong() }

func (c *Ca) nap() error {
	var vo, khoa, da string
	if err := c.kho.doc.QueryRow("SELECT vo, trang_thai, bat_dau, han_vao, ket_thuc, khoa_mo, dap_an FROM ca_thi").Scan(&vo, &c.trangThai, &c.batDau, &c.hanVao, &c.ketThuc, &khoa, &da); err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(vo), &c.vo); err != nil {
		return err
	}
	c.vo.Ten = TenKyThi(c.vo.Ten)
	if khoa != "" {
		if err := json.Unmarshal([]byte(khoa), &c.khoa); err != nil {
			return err
		}
	}
	if da != "" {
		if err := json.Unmarshal([]byte(da), &c.dapAn); err != nil {
			return err
		}
	}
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
	if err := errors.Join(
		quet("SELECT ma_de, du_lieu FROM de_thi", func(r *sql.Rows) error {
			var m string
			var d []byte
			err := r.Scan(&m, &d)
			c.de[m] = d
			return err
		}),
		quet(`SELECT t.sbd, ho_ten, ngay_sinh, lop, phong, ma_de, ma_rieng, phien, phien_so, may, ip, b.bat_dau, phan1_luc, cong_gio, nop_luc, nop_kieu, roi_man_hinh, coalesce(diem, 0), coalesce(length(anh),0)>0
			FROM thi_sinh t JOIN bai_thi b ON b.sbd = t.sbd ORDER BY phong, t.sbd`, func(r *sql.Rows) error {
			b := &bai{traLoi: map[int]traLoi{}, muon: map[int]traLoi{}, sai: map[string][2]int64{}, tep: map[int][]TepNop{}, tay: map[int]diemTay{}}
			err := r.Scan(&b.ts.SBD, &b.ts.HoTen, &b.ts.NgaySinh, &b.ts.Lop, &b.ts.Phong, &b.ts.MaDe, &b.ts.MaRieng, &b.phien, &b.phienSo, &b.may, &b.ip,
				&b.batDau, &b.phan1Luc, &b.congGio, &b.nopLuc, &b.nopKieu, &b.roiManHinh, &b.diem, &b.coAnh)
			b.tuKhoa = khoaTim(b.ts.SBD + " " + b.ts.HoTen + " " + b.ts.Lop + " " + b.ts.Phong)
			c.bai[b.ts.SBD] = b
			c.thuTu = append(c.thuTu, b.ts.SBD)
			if b.phien != "" {
				c.theoPhien[b.phien] = b
			}
			return err
		}),
		quet("SELECT sbd, cau, gia_tri, lan FROM cau_tra_loi", func(r *sql.Rows) error {
			var s string
			var n int
			var t traLoi
			err := r.Scan(&s, &n, &t.GiaTri, &t.Lan)
			if b := c.bai[s]; b != nil {
				b.traLoi[n] = t
			}
			return err
		}),
		quet("SELECT sbd, loai, count(*) FROM nhat_ky WHERE loai IN ('thoat_toan_man_hinh','chuot_phai') GROUP BY sbd, loai", func(r *sql.Rows) error {
			var s, loai string
			var n int
			err := r.Scan(&s, &loai, &n)
			if b := c.bai[s]; b != nil {
				if loai == "chuot_phai" {
					b.chuotPhai = n
				} else {
					b.thoatMan = n
				}
			}
			return err
		}),
		quet("SELECT sbd, cau, gia_tri, lan, xu_ly FROM tra_loi_muon", func(r *sql.Rows) error {
			var s string
			var n, xl int
			var t traLoi
			err := r.Scan(&s, &n, &t.GiaTri, &t.Lan, &xl)
			if b := c.bai[s]; b != nil {
				if xl == 0 {
					b.muon[n] = t
				}
				b.coMuon = b.coMuon || xl == 1
			}
			return err
		}),
	); err != nil {
		return err
	}
	if err := c.napPhanNop(); err != nil {
		return err
	}
	c.demChoCham()
	return nil
}

func bam(phien string) string {
	h := sha256.Sum256([]byte(phien))
	return hex.EncodeToString(h[:])
}

func ghiNhatKy(tx *sql.Tx, rev, luc int64, sbd, nguoi, loai, ct string) error {
	_, err := tx.Exec(sqlNhatKy, luc, sbd, nguoi, loai, ct, rev)
	return err
}

// hanNop là 0 khi giờ của em chưa bắt đầu tính. Cần giữ b.mu và c.mu.
func (c *Ca) hanNop(b *bai) int64 {
	dau := c.batDau
	if c.vo.GioRieng {
		dau = b.batDau
	}
	if dau == 0 {
		return 0
	}
	return dau + c.vo.ThoiLuong*1000 + b.congGio
}

// duThi cho biết em có làm bài không. Ở ca tính giờ riêng, vào phòng mà không bấm “Làm bài” thì chưa phải là dự thi. Cần giữ b.mu.
func (c *Ca) duThi(b *bai) bool { return b.phienSo > 0 && (!c.vo.GioRieng || b.batDau > 0) }

// HanVao là lúc ca tính giờ riêng ngừng nhận em mới bấm “Làm bài”; 0 là chưa mở đề hoặc không giới hạn.
func (c *Ca) HanVao() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.hanVao
}

func (c *Ca) ThongTin() goi.ThongTin { return c.vo.ThongTin }

func (c *Ca) TrangThai() (string, int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.trangThai, c.batDau
}

// DatNhip đặt khoảng cách giữa hai lần báo có mặt của mỗi máy học sinh.
func (c *Ca) DatNhip(ms int64) { c.nhip.Store(ms) }

func (c *Ca) hanMatKetNoi() int64 { return max(matKetNoi, 3*c.nhip.Load()+1000) }

// conNgoi cho biết máy đang giữ bài của em còn liên lạc với máy chủ. Máy chủ vừa bật lại thì chờ một lúc cho các máy nối lại
// rồi mới kết luận. Cần giữ b.mu.
func (c *Ca) conNgoi(b *bai, luc int64) bool {
	return luc-max(b.thayLuc, c.moLuc) <= c.hanMatKetNoi()
}

// viPham là tổng số lần cảnh báo gian lận của em. Cần giữ b.mu.
func (b *bai) viPham() int { return b.roiManHinh + b.thoatMan + b.chuotPhai }

// SoEm là số em trong danh sách.
func (c *Ca) SoEm() int { return len(c.thuTu) }

// SoPhien đếm số em đang giữ phiên làm bài.
func (c *Ca) SoPhien() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.theoPhien)
}

func gonLop(s string) string { return strings.ToUpper(strings.Join(strings.Fields(s), "")) }

func (c *Ca) timEm(sbd string) *bai {
	s := strings.ToUpper(strings.TrimSpace(sbd))
	if b := c.bai[s]; b != nil || s == "" {
		return b
	}
	return c.bai[c.soGon[strings.TrimLeft(s, "0")]]
}

// VaoThi là những gì một em nhập để vào phòng thi.
type VaoThi struct {
	SBD, Lop, MaRieng, May, IP string
	CanMaRieng                 bool // ca này đòi thêm mã riêng in trên phiếu
	VaoBangSBD                 bool // do máy chủ xác định, không nhận từ trình duyệt
}

// CoSoBaoDanh chỉ khớp số đầy đủ. Gõ dở "1" không được trả tên của "000001".
func (c *Ca) CoSoBaoDanh(sbd string) bool {
	return sbd != "" && c.bai[sbd] != nil
}

// kiemTraVao dùng chung cho tra tên và vào phòng. Bên gọi giữ khóa của bài.
func (b *bai) kiemTraVao(y VaoThi, luc int64) error {
	ip := y.IP
	sai := ErrSaiLop
	boQuaLop := y.VaoBangSBD && gonLop(y.Lop) == ""
	if boQuaLop {
		sai = ErrSaiSBD
	}
	if y.CanMaRieng {
		sai = ErrSaiMa
	}
	if s := b.sai[ip]; s[1] > luc {
		return ErrThuNhieu
	}
	dung := boQuaLop || gonLop(b.ts.Lop) == "" || gonLop(b.ts.Lop) == gonLop(y.Lop)
	if y.CanMaRieng {
		dung = subtle.ConstantTimeCompare([]byte(strings.TrimSpace(y.MaRieng)), []byte(b.ts.MaRieng)) == 1
	}
	if !dung {
		s := b.sai[ip]
		if s[0]++; s[0] >= 5 {
			s = [2]int64{0, luc + khoaDoMa}
		}
		b.sai[ip] = s
		return sai
	}
	delete(b.sai, ip)
	return nil
}

// TenTruocKhiVao trả họ tên và lớp để em tự kiểm tra. Không tạo phiên, xin đổi máy hay đánh dấu học sinh có mặt.
func (c *Ca) TenTruocKhiVao(y VaoThi) (hoTen, lop string, err error) {
	b := c.bai[y.SBD]
	if b == nil {
		return "", "", ErrSaiSBD
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	luc := c.gio()
	if err := b.kiemTraVao(y, luc); err != nil {
		return "", "", err
	}
	c.mu.RLock()
	tt, han, hanVao := c.trangThai, c.hanNop(b), c.hanVao
	c.mu.RUnlock()
	switch {
	case tt != Cho && tt != DangThi, !c.vo.GioRieng && han > 0 && luc >= han:
		return "", "", ErrHetCa
	case b.nopLuc != 0:
		return "", "", ErrDaNop
	case c.vo.GioRieng && han > 0 && luc >= han:
		return "", "", ErrHetGio
	case c.vo.GioRieng && han == 0 && hanVao > 0 && luc > hanVao:
		return "", "", ErrHetHanVao
	}
	return b.ts.HoTen, b.ts.Lop, nil
}

// Vao cấp phiên mới cho một em; phiên cũ của em đó hết hiệu lực ngay.
func (c *Ca) Vao(y VaoThi) (*KetQuaDangNhap, error) {
	may, ip, luc := y.May, y.IP, c.gio()
	tt, _ := c.TrangThai()
	b := c.timEm(y.SBD)
	if b == nil {
		if y.CanMaRieng {
			return nil, ErrSaiMa
		}
		if y.VaoBangSBD && gonLop(y.Lop) == "" {
			return nil, ErrSaiSBD
		}
		return nil, ErrSaiLop
	}
	if len(may) > 80 {
		may = may[:80]
	}
	b.mu.Lock()
	if err := b.kiemTraVao(y, luc); err != nil {
		b.mu.Unlock()
		return nil, err
	}
	var loi error
	switch {
	case b.nopLuc != 0:
		loi = ErrDaNop
	case tt == KetThuc || tt == DaCham:
		loi = ErrHetCa
	// Máy đang giữ bài còn kết nối thì máy khác phải chờ giám thị, vì bạn cùng lớp cũng gõ được số báo danh của em.
	// Máy đó đã mất kết nối (rớt mạng, tắt máy, đóng trình duyệt) thì em đăng nhập lại được ngay ở máy bất kỳ.
	case (tt == DangThi || !y.CanMaRieng) && b.phienSo > 0 && b.may != may && b.choDen < luc && c.conNgoi(b, luc):
		b.xinMay, b.xinIP, b.xinLuc = may, ip, luc
		loi = ErrChoDoiMay
	}
	if loi != nil {
		b.mu.Unlock()
		return nil, loi
	}
	phien := matma.ChuoiNgauNhien(24)
	cu, moi := b.phien, bam(phien)
	loai, ct := "dang_nhap", ip
	switch {
	case b.phienSo > 0 && b.may == may:
		loai = "dang_nhap_lai"
	case b.phienSo > 0:
		loai = "doi_may"
		if tt == DangThi && b.choDen < luc {
			ct += ", máy cũ đã mất kết nối"
		}
	}
	b.phien, b.may, b.ip = moi, may, ip
	b.phienSo++
	b.daTaiDe = false
	so := b.phienSo
	b.xinMay, b.choDen, b.dangRoi, b.thayLuc = "", 0, false, luc
	c.mu.Lock()
	delete(c.theoPhien, cu)
	c.theoPhien[moi] = b
	c.mu.Unlock()
	xong := c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("UPDATE bai_thi SET phien=?, phien_so=?, may=?, ip=?, rev=? WHERE sbd=?", moi, so, may, ip, rev, b.ts.SBD); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, b.ts.SBD, "", loai, ct)
	}, nil)
	b.mu.Unlock()
	if err := <-xong; err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	k := &KetQuaDangNhap{Phien: phien, PhienSo: so, ThiSinh: b.ts, Ca: map[string]any{
		"ky_thi": c.vo.KyThi, "ten": c.vo.Ten, "mon": c.vo.Mon, "truong": c.vo.TenTruong, "thoi_luong": c.vo.ThoiLuong, "loai_hinh": c.vo.CaiDat.LoaiHinh, "tep_to": TepLonNhat, "tep_phan": PhanLonNhat,
	}}
	k.ThiSinh.MaRieng = ""
	for _, ds := range b.tep {
		k.Tep = append(k.Tep, ds...)
	}
	for n, t := range b.traLoi {
		k.TraLoi = append(k.TraLoi, TraLoiGui{n, t.Lan, t.GiaTri})
	}
	k.TraNhip = c.traNhip(b, luc)
	return k, nil
}

// traNhip cần giữ b.mu.
func (c *Ca) traNhip(b *bai, luc int64) TraNhip {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ms := c.nhip.Load()
	// Giữ ít nhất một cơ hội nhận lệnh trong 10 giây đếm ngược, kể cả khi nhịp làm bài đã tăng tới 15 giây.
	if c.trangThai == Cho {
		ms = min(ms, 7000)
	}
	return TraNhip{Gio: luc, TrangThai: c.trangThai, BatDau: c.batDau, HanNop: c.hanNop(b), CongGio: b.congGio, NopLuc: b.nopLuc, SoLuu: len(b.traLoi), ViPham: b.viPham(), NhipMs: ms,
		GioRieng: c.vo.GioRieng, LamLuc: b.batDau, HanVao: c.hanVao, HaiPhan: c.vo.HaiPhan, Phan1Luc: b.phan1Luc}
}

func (c *Ca) timPhien(phien string) *bai {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.theoPhien[bam(phien)]
}

// DeMaHoa trả về mã đề của em, vẫn còn mã hóa.
func (c *Ca) DeMaHoa(phien string) (string, []byte, error) {
	b := c.timPhien(phien)
	if b == nil {
		return "", nil, ErrPhienCu
	}
	return b.ts.MaDe, c.de[b.ts.MaDe], nil
}

var suKienHopLe = map[string]bool{"roi_man_hinh": true, "quay_lai": true, "thoat_toan_man_hinh": true, "chuot_phai": true, "khong_mo_duoc_de": true, "chuyen_may_chu": true}

// Nhip nhận câu trả lời, sự kiện, lệnh nộp. Khi hàm trả về không lỗi thì mọi câu gửi lên đã nằm trên đĩa.
func (c *Ca) Nhip(phien string, y YeuCauNhip) (TraNhip, error) {
	luc := c.gio()
	b := c.timPhien(phien)
	if b == nil {
		return TraNhip{}, ErrPhienCu
	}
	if len(y.TraLoi) > 500 || len(y.SuKien) > 50 {
		return TraNhip{}, errors.New("gói tin quá lớn")
	}
	for i := range y.TraLoi {
		if t := &y.TraLoi[i]; t.C < 1 || t.C > 500 || t.L < 1 || len(t.G) > traLoiDai {
			return TraNhip{}, errors.New("câu trả lời không hợp lệ")
		}
	}
	h := bam(phien)
	var de *DeThi
	if c.vo.HaiPhan {
		de, _ = c.deRo(b.ts.MaDe) // chưa mở đề thì chưa có gì để nhận
	}

	b.mu.Lock()
	if b.phien != h {
		b.mu.Unlock()
		return TraNhip{}, ErrPhienCu
	}
	matTu := b.thayLuc
	b.thayLuc, b.dangRoi, b.daTaiDe = luc, y.Roi, y.DaTaiDe
	c.mu.RLock()
	tt, batDau, han := c.trangThai, c.batDau, c.hanNop(b)
	khoa, khoaTH, hanVao := c.khoa[b.ts.MaDe], c.khoa[goi.KhoaThucHanh(b.ts.MaDe)], c.hanVao
	c.mu.RUnlock()
	// Giờ của em bắt đầu từ lần bấm đầu tiên mà máy chủ nhận được; bấm lại hay gửi lại thì không tính lại.
	vaoLam := y.Lam && c.vo.GioRieng && tt == DangThi && b.batDau == 0 && b.nopLuc == 0 && luc >= batDau && (hanVao == 0 || luc <= hanVao)

	muon := tt == KetThuc || tt == DaCham || (han > 0 && luc > han+anHan) || b.nopLuc != 0
	var moi []TraLoiGui
	if tt != Cho {
		for _, t := range y.TraLoi {
			if de != nil && t.C <= len(de.Cau) && (de.Cau[t.C-1].Loai == ThucHanh) != (b.phan1Luc > 0) {
				continue // chưa nộp phần đầu thì chưa làm thực hành; nộp rồi thì phần đầu không sửa được nữa
			}
			if t.L > b.traLoi[t.C].Lan && (!muon || t.L > b.muon[t.C].Lan) {
				moi = append(moi, t)
			}
		}
	}
	nop := y.Nop != "" && b.nopLuc == 0 && tt == DangThi && c.duThi(b)
	nopPhan1 := y.NopPhan1 && c.vo.HaiPhan && tt == DangThi && luc >= batDau && !muon && b.phan1Luc == 0 && c.duThi(b)
	kieu := "tu_nop"
	if y.Nop == "het_gio" {
		kieu = "het_gio"
	}
	var sk []SuKien
	if tt == DangThi && c.duThi(b) && matTu > 0 && luc-matTu > c.hanMatKetNoi() { // để giám thị biết em mất bao lâu mà cộng giờ
		sk = append(sk, SuKien{Loai: "noi_lai", ChiTiet: fmt.Sprintf("mất kết nối %d giây", (luc-matTu)/1000), Luc: luc})
	}
	roi, thoat, chuot := 0, 0, 0
	var nhan []SuKien
	for _, s := range y.SuKien {
		// Mạng yếu: máy chủ đã ghi mà câu trả lời rớt giữa đường thì máy em gửi lại y nguyên.
		if khoa := (SuKien{Loai: s.Loai, Luc: s.Luc}); s.Luc > 0 && suKienHopLe[s.Loai] {
			if b.skDaGhi[khoa] {
				continue
			}
			if b.skDaGhi == nil {
				b.skDaGhi = map[SuKien]bool{}
			}
			b.skDaGhi[khoa] = true
			nhan = append(nhan, khoa)
		}
		if suKienHopLe[s.Loai] {
			if len(s.ChiTiet) > 200 {
				s.ChiTiet = s.ChiTiet[:200]
			}
			if s.Luc < batDau || s.Luc <= 0 || s.Luc > luc { // máy cũ không gửi giờ, hoặc giờ không tin được
				s.Luc = luc
			}
			switch s.Loai {
			case "roi_man_hinh":
				roi++
			case "thoat_toan_man_hinh":
				thoat++
			case "chuot_phai":
				chuot++
			}
			sk = append(sk, s)
		}
	}
	var xong <-chan error
	if len(moi) > 0 || nop || len(sk) > 0 || vaoLam || nopPhan1 {
		sbd := b.ts.SBD
		xong = c.kho.xep(func(tx *sql.Tx, rev int64) error {
			if muon {
				for _, t := range moi {
					if _, err := tx.Exec(sqlMuon, sbd, t.C, t.G, t.L, luc, rev); err != nil {
						return err
					}
				}
			} else if len(moi) > 0 {
				s := tx.Stmt(c.kho.luu)
				for _, t := range moi {
					if _, err := s.Exec(sbd, t.C, t.G, t.L, luc, rev); err != nil {
						return err
					}
				}
			}
			for _, s := range sk {
				if err := ghiNhatKy(tx, rev, s.Luc, sbd, "", s.Loai, s.ChiTiet); err != nil {
					return err
				}
			}
			if roi > 0 {
				if _, err := tx.Exec("UPDATE bai_thi SET roi_man_hinh=roi_man_hinh+?, rev=? WHERE sbd=?", roi, rev, sbd); err != nil {
					return err
				}
			}
			// Hai mốc này chỉ đặt một lần; máy em gửi lại thì không ghi gì thêm.
			for _, m := range []struct {
				dat      bool
				cot, vic string
			}{{vaoLam, "bat_dau", "lam_bai"}, {nopPhan1, "phan1_luc", "nop_phan1"}} {
				if !m.dat {
					continue
				}
				r, err := tx.Exec("UPDATE bai_thi SET "+m.cot+"=?, rev=? WHERE sbd=? AND "+m.cot+"=0", luc, rev, sbd)
				if err != nil {
					return err
				}
				if n, err := r.RowsAffected(); err == nil && n > 0 {
					if err := ghiNhatKy(tx, rev, luc, sbd, "", m.vic, ""); err != nil {
						return err
					}
				}
			}
			if nop {
				if _, err := tx.Exec("UPDATE bai_thi SET nop_luc=?, nop_kieu=?, rev=? WHERE sbd=? AND nop_luc=0", luc, kieu, rev, sbd); err != nil {
					return err
				}
				return ghiNhatKy(tx, rev, luc, sbd, "", "nop_bai", kieu)
			}
			return nil
		}, func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			dich := b.traLoi
			if muon {
				dich = b.muon
			}
			for _, t := range moi {
				if t.L > dich[t.C].Lan {
					dich[t.C] = traLoi{t.G, t.L}
				}
			}
			b.roiManHinh += roi
			b.thoatMan += thoat
			b.chuotPhai += chuot
			if vaoLam && b.batDau == 0 {
				b.batDau = luc
			}
			if nopPhan1 && b.phan1Luc == 0 {
				b.phan1Luc = luc
			}
			if nop && b.nopLuc == 0 {
				b.nopLuc, b.nopKieu = luc, kieu
			}
		})
	}
	b.mu.Unlock()
	if xong != nil {
		if err := <-xong; err != nil {
			b.mu.Lock()
			for _, k := range nhan { // chưa ghi được: lần gửi lại phải được nhận
				delete(b.skDaGhi, k)
			}
			b.mu.Unlock()
			return TraNhip{}, err
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	r := c.traNhip(b, luc)
	r.Muon = muon && len(moi) > 0
	if (y.CanKhoa || y.NopPhan1) && tt == DangThi && luc >= batDau && b.nopLuc == 0 && c.duThi(b) { // giờ riêng: chưa bấm “Làm bài” thì chưa được mở đề
		if y.CanKhoa {
			r.Khoa = khoa
		}
		if b.phan1Luc > 0 {
			r.KhoaTH = khoaTH
		}
	}
	return r, nil
}

const hanVaoXa = 30 * 24 * 3600_000 // nhận học sinh vào làm lâu nhất 30 ngày (ms)

// MoDe dùng mã trung tâm cấp để bắt đầu ca thi.
func (c *Ca) MoDe(ma, nguoi string) error { return c.MoDeDen(ma, nguoi, 0) }

// MoDeDen mở đề. Ca tính giờ riêng thì hanVao là lúc ngừng nhận em mới vào làm; 0 thì lấy bằng một lượt làm bài kể từ lúc mở.
func (c *Ca) MoDeDen(ma, nguoi string, hanVao int64) error {
	khoa, err := c.vo.MoDe(ma)
	if err != nil {
		return err
	}
	kj, _ := json.Marshal(khoa)
	c.lenh.Lock()
	defer c.lenh.Unlock()
	if tt, _ := c.TrangThai(); tt != Cho {
		return errors.New("kỳ thi này đã bắt đầu rồi")
	}
	bd := c.gio()
	switch {
	case !c.vo.GioRieng:
		bd, hanVao = bd+choBatDau, 0 // mọi máy đếm ngược rồi cùng vào
	case hanVao == 0:
		hanVao = bd + c.vo.ThoiLuong*1000
	default:
		if err := kiemHanVao(hanVao, bd); err != nil {
			return err
		}
	}
	return <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("UPDATE ca_thi SET trang_thai=?, bat_dau=?, han_vao=?, khoa_mo=?, rev=?", DangThi, bd, hanVao, string(kj), rev); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, bd, "", nguoi, "bat_dau", "")
	}, func() {
		c.mu.Lock()
		c.trangThai, c.batDau, c.hanVao, c.khoa = DangThi, bd, hanVao, khoa
		c.mu.Unlock()
	})
}

func kiemHanVao(han, luc int64) error {
	if han <= luc {
		return errors.New("giờ ngừng nhận học sinh phải sau lúc này")
	}
	if han > luc+hanVaoXa {
		return errors.New("chỉ nhận học sinh vào làm trong 30 ngày kể từ lúc này")
	}
	return nil
}

// DatHanVao đổi giờ ngừng nhận em mới vào làm, khi ca đang thi. Em đang làm không bị ảnh hưởng.
func (c *Ca) DatHanVao(han int64, nguoi string) error {
	c.lenh.Lock()
	defer c.lenh.Unlock()
	if tt, _ := c.TrangThai(); tt != DangThi || !c.vo.GioRieng {
		return errors.New("chỉ đổi được khi kỳ thi tính giờ riêng đang diễn ra")
	}
	luc := c.gio()
	if err := kiemHanVao(han, luc); err != nil {
		return err
	}
	return <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("UPDATE ca_thi SET han_vao=?, rev=?", han, rev); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, "", nguoi, "doi_han_vao", time.UnixMilli(han).Format("15:04 02/01/2006"))
	}, func() {
		c.mu.Lock()
		c.hanVao = han
		c.mu.Unlock()
	})
}

func (c *Ca) chon(sbd []string) ([]*bai, error) {
	var r []*bai
	for _, s := range sbd {
		b := c.bai[s]
		if b == nil {
			return nil, fmt.Errorf("không có số báo danh %s", s)
		}
		r = append(r, b)
	}
	if len(r) == 0 {
		return nil, errors.New("chưa chọn thí sinh nào")
	}
	return r, nil
}

// SBDTheoPhong trả về mọi số báo danh của một phòng, hoặc cả trường nếu phong trống.
func (c *Ca) SBDTheoPhong(phong string) (r []string) {
	for _, s := range c.thuTu {
		if phong == "" || c.bai[s].ts.Phong == phong {
			r = append(r, s)
		}
	}
	return
}

func (c *Ca) PhongCua(sbd string) string {
	if b := c.bai[sbd]; b != nil {
		return b.ts.Phong
	}
	return ""
}

func (c *Ca) CacPhong() []string { return slices.Clone(c.phong) }

// CongGio cộng (hoặc bớt) phút. Bài bị khóa vì hết giờ sẽ tự mở lại nếu còn giờ.
func (c *Ca) CongGio(sbd []string, phut int, nguoi, lyDo string) error {
	if phut == 0 || phut < -180 || phut > 180 {
		return errors.New("số phút phải từ 1 đến 180")
	}
	ds, err := c.chon(sbd)
	if err != nil {
		return err
	}
	c.lenh.Lock() // không chen vào lúc máy chủ đang tự thu bài hay kết thúc ca
	defer c.lenh.Unlock()
	if tt, _ := c.TrangThai(); tt != Cho && tt != DangThi {
		return ErrHetCa
	}
	luc := c.gio()
	them := int64(phut) * 60_000
	return <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		for _, b := range ds {
			if _, err := tx.Exec(`UPDATE bai_thi SET cong_gio=max(0, cong_gio+?1), rev=?2,
				nop_luc=CASE WHEN nop_kieu='het_gio' AND ?1>0 THEN 0 ELSE nop_luc END,
				nop_kieu=CASE WHEN nop_kieu='het_gio' AND ?1>0 THEN '' ELSE nop_kieu END WHERE sbd=?3`, them, rev, b.ts.SBD); err != nil {
				return err
			}
			if err := ghiNhatKy(tx, rev, luc, b.ts.SBD, nguoi, "cong_gio", strings.TrimSpace(fmt.Sprintf("%+d phút. %s", phut, lyDo))); err != nil {
				return err
			}
		}
		return nil
	}, func() {
		for _, b := range ds {
			b.mu.Lock()
			b.congGio = max(0, b.congGio+them)
			if b.nopKieu == "het_gio" && them > 0 {
				b.nopLuc, b.nopKieu = 0, ""
			}
			b.mu.Unlock()
		}
	})
}

func (c *Ca) ChoDoiMay(sbd []string, nguoi string) error {
	ds, err := c.chon(sbd)
	if err != nil {
		return err
	}
	luc := c.gio()
	return <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		for _, b := range ds {
			if err := ghiNhatKy(tx, rev, luc, b.ts.SBD, nguoi, "cho_doi_may", ""); err != nil {
				return err
			}
		}
		return nil
	}, func() {
		for _, b := range ds {
			b.mu.Lock()
			b.choDen, b.xinMay = luc+hanChoPhep, ""
			b.mu.Unlock()
		}
	})
}

func (c *Ca) datNop(sbd, nguoi, loai string, nopLuc int64, kieu string) error {
	ds, err := c.chon([]string{sbd})
	if err != nil {
		return err
	}
	c.lenh.Lock()
	defer c.lenh.Unlock()
	if tt, _ := c.TrangThai(); tt != DangThi {
		return errors.New("chỉ làm được khi kỳ thi đang diễn ra")
	}
	b, luc := ds[0], c.gio()
	return <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("UPDATE bai_thi SET nop_luc=?, nop_kieu=?, rev=? WHERE sbd=?", nopLuc, kieu, rev, sbd); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, sbd, nguoi, loai, "")
	}, func() {
		b.mu.Lock()
		b.nopLuc, b.nopKieu = nopLuc, kieu
		b.mu.Unlock()
	})
}

// MoLaiPhan1 cho em quay lại sửa phần đầu, khi em lỡ bấm nộp. Bài thực hành đã làm vẫn giữ.
func (c *Ca) MoLaiPhan1(sbd, nguoi string) error {
	ds, err := c.chon([]string{sbd})
	if err != nil {
		return err
	}
	c.lenh.Lock()
	defer c.lenh.Unlock()
	if tt, _ := c.TrangThai(); tt != DangThi {
		return errors.New("chỉ làm được khi kỳ thi đang diễn ra")
	}
	b, luc := ds[0], c.gio()
	b.mu.Lock()
	duoc := b.phan1Luc > 0 && b.nopLuc == 0
	b.mu.Unlock()
	if !duoc {
		return errors.New("em này không ở phần thực hành nên không có gì để mở lại")
	}
	return <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("UPDATE bai_thi SET phan1_luc=0, rev=? WHERE sbd=?", rev, sbd); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, sbd, nguoi, "mo_lai_phan1", "")
	}, func() {
		b.mu.Lock()
		b.phan1Luc = 0
		b.mu.Unlock()
	})
}

func (c *Ca) MoLaiBai(sbd, nguoi string) error { return c.datNop(sbd, nguoi, "mo_lai_bai", 0, "") }
func (c *Ca) ThuBai(sbd, nguoi string) error {
	if b := c.bai[sbd]; b != nil && c.vo.GioRieng {
		b.mu.Lock()
		lam := b.batDau > 0
		b.mu.Unlock()
		if !lam {
			return errors.New("em này chưa bấm “Làm bài” nên chưa có bài để thu")
		}
	}
	return c.datNop(sbd, nguoi, "thu_bai", c.gio(), "giam_thi")
}

// XuLyMuon nhận hoặc bỏ phần bài đến sau hạn. Phần bị bỏ vẫn nằm trong file để tra lại.
func (c *Ca) XuLyMuon(sbd string, nhan bool, nguoi string) error {
	ds, err := c.chon([]string{sbd})
	if err != nil {
		return err
	}
	b, luc := ds[0], c.gio()
	b.mu.Lock()
	ph := make(map[int]traLoi, len(b.muon))
	for k, v := range b.muon {
		ph[k] = v
	}
	b.mu.Unlock()
	if len(ph) == 0 {
		return errors.New("em này không có bài muộn")
	}
	xl, loai := 2, "bo_bai_muon"
	if nhan {
		xl, loai = 1, "nhan_bai_muon"
	}
	if err := <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		for n, t := range ph {
			if nhan {
				if _, err := tx.Exec(sqlLuu, sbd, n, t.GiaTri, t.Lan, luc, rev); err != nil {
					return err
				}
			}
			if _, err := tx.Exec("UPDATE tra_loi_muon SET xu_ly=?, rev=? WHERE sbd=? AND cau=? AND lan=?", xl, rev, sbd, n, t.Lan); err != nil {
				return err
			}
		}
		return ghiNhatKy(tx, rev, luc, sbd, nguoi, loai, fmt.Sprintf("%d câu", len(ph)))
	}, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		for n, t := range ph {
			if nhan && t.Lan > b.traLoi[n].Lan {
				b.traLoi[n] = t
			}
			if b.muon[n].Lan == t.Lan {
				delete(b.muon, n)
			}
		}
		b.coMuon = b.coMuon || nhan
	}); err != nil {
		return err
	}
	if tt, _ := c.TrangThai(); tt == DaCham {
		return c.cham(ds)
	}
	return nil
}

// ConDangLam đếm số em đã vào thi, chưa nộp và còn giờ, hoặc hết giờ mà tệp còn đang gửi nốt.
func (c *Ca) ConDangLam() (n int) {
	luc := c.gio()
	for _, s := range c.thuTu {
		b := c.bai[s]
		b.mu.Lock()
		c.mu.RLock()
		if g := b.guiLuc.Load(); c.duThi(b) && b.nopLuc == 0 && (luc <= c.hanNop(b)+anHan || g != 0 && luc-g < conGui) {
			n++
		}
		c.mu.RUnlock()
		b.mu.Unlock()
	}
	return
}

func (c *Ca) KetThuc(ep bool, nguoi string) error {
	c.lenh.Lock()
	defer c.lenh.Unlock()
	if tt, _ := c.TrangThai(); tt != DangThi {
		return errors.New("kỳ thi chưa bắt đầu hoặc đã kết thúc")
	}
	if n := c.ConDangLam(); n > 0 && !ep {
		return fmt.Errorf("còn %d em chưa nộp và chưa hết giờ, hoặc đang gửi nốt tệp", n)
	}
	return c.ketThucCa(nguoi, "")
}

// ketThucCa khóa ca thi và thu mọi bài chưa nộp. Cần giữ c.lenh.
func (c *Ca) ketThucCa(nguoi, ct string) error {
	luc := c.gio()
	if err := <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("UPDATE ca_thi SET trang_thai=?, ket_thuc=?, rev=?", KetThuc, luc, rev); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE bai_thi SET nop_luc=?, nop_kieu='tu_khoa', rev=? WHERE phien_so>0 AND nop_luc=0 AND (bat_dau>0 OR ?)", luc, rev, !c.vo.GioRieng); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, "", nguoi, "ket_thuc", ct)
	}, func() {
		c.mu.Lock()
		c.trangThai, c.ketThuc = KetThuc, luc
		c.mu.Unlock()
		for _, b := range c.bai {
			b.mu.Lock()
			if c.duThi(b) && b.nopLuc == 0 {
				b.nopLuc, b.nopKieu = luc, "tu_khoa"
			}
			b.mu.Unlock()
		}
	}); err != nil {
		return err
	}
	c.boMoiPhan()
	return nil
}

// chotLuc là lúc không còn phải chờ em này nữa: hết giờ làm bài, hoặc quá giờ vào làm mà em chưa bấm “Làm bài”.
// Trả về -1 khi phải chờ mãi, vì ca không đặt giờ ngừng nhận. Cần giữ b.mu và c.mu.
func (c *Ca) chotLuc(b *bai) int64 {
	if han := c.hanNop(b); han > 0 {
		return han + anHan
	}
	if c.hanVao == 0 {
		return -1
	}
	return c.hanVao + anHan
}

// TuKetLuc là lúc mọi em đã hết giờ, kể cả em được cộng giờ, cộng thêm khoảng chờ gửi nốt.
// Trả về 0 khi ca không đang thi, hoặc chưa biết đến lúc nào.
func (c *Ca) TuKetLuc() int64 {
	tt, bd := c.TrangThai()
	if tt != DangThi {
		return 0
	}
	cuoi := bd + c.vo.ThoiLuong*1000 + anHan
	for _, b := range c.bai {
		b.mu.Lock()
		c.mu.RLock()
		x := c.chotLuc(b)
		c.mu.RUnlock()
		b.mu.Unlock()
		if x < 0 {
			return 0
		}
		cuoi = max(cuoi, x)
	}
	return cuoi
}

// HetGio được gọi đều đặn khi ca đang thi. Em nào quá hạn mà máy chưa tự nộp (mất mạng, tắt máy, đóng trang) thì máy chủ
// thu bài theo những câu đã lưu. ketThuc: mọi em đều quá hạn thì kết thúc luôn ca. Trả về true khi ca vừa kết thúc.
func (c *Ca) HetGio(ketThuc bool, nguoi string) (bool, error) {
	if tt, bd := c.TrangThai(); tt != DangThi || c.gio() <= bd+c.vo.ThoiLuong*1000+anHan { // không em nào vào làm trước lúc mở đề, và giờ cộng thêm không bao giờ âm
		return false, nil
	}
	c.lenh.Lock()
	defer c.lenh.Unlock()
	if tt, _ := c.TrangThai(); tt != DangThi {
		return false, nil
	}
	luc, het := c.gio(), true
	var thu []*bai
	for _, s := range c.thuTu {
		b := c.bai[s]
		coTep := b.dangGuiDo()
		b.mu.Lock()
		c.mu.RLock()
		han, chot := c.hanNop(b), c.chotLuc(b)
		c.mu.RUnlock()
		g := b.guiLuc.Load()
		guiTiep := coTep && luc <= han+guiNot && (g != 0 && luc-g < conGui || luc-b.thayLuc <= c.hanMatKetNoi())
		switch chuaNop := c.duThi(b) && b.nopLuc == 0; {
		case chot < 0, luc <= chot, chuaNop && guiTiep:
			het = false
		case chuaNop:
			thu = append(thu, b)
		}
		b.mu.Unlock()
	}
	if len(thu) > 0 {
		if err := <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
			for _, b := range thu {
				// Đúng lúc này máy của em có thể vừa tự nộp xong: khi đó giữ lần nộp của em.
				r, err := tx.Exec("UPDATE bai_thi SET nop_luc=?, nop_kieu='het_gio', rev=? WHERE sbd=? AND nop_luc=0", luc, rev, b.ts.SBD)
				if err != nil {
					return err
				}
				if n, err := r.RowsAffected(); err != nil || n == 0 {
					continue
				}
				if err := ghiNhatKy(tx, rev, luc, b.ts.SBD, nguoi, "nop_bai", "tu_thu"); err != nil {
					return err
				}
			}
			return nil
		}, func() {
			for _, b := range thu {
				b.mu.Lock()
				if b.nopLuc == 0 {
					b.nopLuc, b.nopKieu = luc, "het_gio"
				}
				b.mu.Unlock()
			}
		}); err != nil {
			return false, err
		}
	}
	if !het || !ketThuc {
		return false, nil
	}
	return true, c.ketThucCa(nguoi, "het_gio")
}

// MoDapAn dùng mã trung tâm cấp sau ca thi để mở đáp án và chấm mọi bài.
func (c *Ca) MoDapAn(ma, nguoi string) error {
	c.lenh.Lock()
	defer c.lenh.Unlock()
	if tt, _ := c.TrangThai(); tt != KetThuc {
		return errors.New("chỉ chấm được sau khi kỳ thi kết thúc")
	}
	da, err := c.vo.MoDapAn(ma)
	if err != nil {
		return err
	}
	m := map[string]DapAnDe{}
	for _, d := range da {
		m[d.MaDe] = d
	}
	mj, _ := json.Marshal(m)
	luc := c.gio()
	if err := <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		if _, err := tx.Exec("UPDATE ca_thi SET dap_an=?, trang_thai=?, rev=?", string(mj), DaCham, rev); err != nil {
			return err
		}
		return ghiNhatKy(tx, rev, luc, "", nguoi, "cham_bai", "")
	}, func() {
		c.mu.Lock()
		c.dapAn, c.trangThai = m, DaCham
		c.mu.Unlock()
	}); err != nil {
		return err
	}
	var ds []*bai
	for _, s := range c.thuTu {
		ds = append(ds, c.bai[s])
	}
	return c.cham(ds)
}

// cham tính lại điểm và ghi xuống đĩa.
func (c *Ca) cham(ds []*bai) error {
	kq := make([]KetQuaCham, len(ds))
	dapAn := c.dapAnHien()
	for i, b := range ds {
		b.mu.Lock()
		tl, tay := b.baiLam(dapAn[b.ts.MaDe])
		b.mu.Unlock()
		kq[i] = ChamDu(dapAn[b.ts.MaDe], tl, tay, c.vo.CaiDat)
	}
	return <-c.kho.xep(func(tx *sql.Tx, rev int64) error {
		for i, b := range ds {
			if _, err := tx.Exec("UPDATE bai_thi SET diem=?, rev=? WHERE sbd=?", kq[i].Diem, rev, b.ts.SBD); err != nil {
				return err
			}
		}
		return nil
	}, func() {
		for i, b := range ds {
			b.mu.Lock()
			b.diem, b.choCham = kq[i].Diem, len(kq[i].ChoCham)
			if !c.duThi(b) { // vắng: không có gì để chấm
				b.choCham = 0
			}
			b.mu.Unlock()
		}
	})
}

// DongGiamThi là một em trên màn hình giám thị.
type DongGiamThi struct {
	CoAnh      bool    `json:"co_anh"`
	DaTaiDe    bool    `json:"da_tai_de"`
	SBD        string  `json:"sbd"`
	HoTen      string  `json:"ho_ten"`
	NgaySinh   string  `json:"ngay_sinh"`
	Lop        string  `json:"lop"`
	Phong      string  `json:"phong"`
	MaDe       string  `json:"ma_de"`
	TrangThai  string  `json:"trang_thai"`
	SoLuu      int     `json:"so_luu"`
	RoiManHinh int     `json:"roi"`
	ThoatMan   int     `json:"thoat_man"`
	ChuotPhai  int     `json:"chuot_phai"`
	ViPham     int     `json:"vi_pham"` // tổng ba số trên: số lần em bị cảnh báo gian lận
	LanVao     int64   `json:"lan_vao"` // số lần đăng nhập
	CongGio    int64   `json:"cong_gio"`
	LamLuc     int64   `json:"lam_luc,omitempty"`   // lúc em bấm “Làm bài”
	Phan1Luc   int64   `json:"phan1_luc,omitempty"` // lúc em nộp phần đầu và sang phần thực hành
	HanNop     int64   `json:"han_nop"`
	NopLuc     int64   `json:"nop_luc"`
	NopKieu    string  `json:"nop_kieu"`
	ThayLuc    int64   `json:"thay_luc"`
	IP         string  `json:"ip"`
	XinDoiMay  string  `json:"xin_doi_may,omitempty"`
	ChoPhepDen int64   `json:"cho_phep_den,omitempty"`
	CauMuon    int     `json:"cau_muon"`
	Diem       float64 `json:"diem"`
	ChoCham    int     `json:"cho_cham,omitempty"`
	InLuc      int64   `json:"in_luc,omitempty"`
}

// tinhTrang cần giữ b.mu.
func (c *Ca) tinhTrang(b *bai, tt string, luc int64) string {
	switch {
	case b.nopLuc != 0:
		return "da_nop"
	case !c.duThi(b) && (tt == KetThuc || tt == DaCham):
		return "vang"
	case b.phienSo == 0:
		return "chua_vao"
	case luc-b.thayLuc > c.hanMatKetNoi():
		return "mat_ket_noi"
	case tt == Cho, !c.duThi(b):
		return "san_sang"
	case b.dangRoi:
		return "roi_man_hinh"
	}
	return "dang_lam"
}

// PhongThi là số liệu gộp của một phòng, đủ cho trang tổng quan mà không phải gửi cả danh sách.
type PhongThi struct {
	Ten  string         `json:"ten"`
	SoEm int            `json:"so_em"`
	Dem  map[string]int `json:"dem"`
}

type TongHop struct {
	Phong                 []*PhongThi
	SoEm                  int
	DaVao, DaNop, DaTaiDe int
	BaiMuon, XinDoiMay    int
	ViPham                int // số em từng bị cảnh báo gian lận
}

func (c *Ca) TongHop() (t TongHop) {
	luc := c.gio()
	tt, _ := c.TrangThai()
	theo := map[string]*PhongThi{}
	for _, s := range c.thuTu {
		b := c.bai[s]
		p := theo[b.ts.Phong]
		if p == nil {
			p = &PhongThi{Ten: b.ts.Phong, Dem: map[string]int{}}
			theo[b.ts.Phong] = p
			t.Phong = append(t.Phong, p)
		}
		b.mu.Lock()
		x := c.tinhTrang(b, tt, luc)
		if b.phienSo > 0 && x != "vang" {
			t.DaVao++
			if b.daTaiDe && x != "mat_ket_noi" {
				t.DaTaiDe++
			}
		}
		if len(b.muon) > 0 {
			t.BaiMuon++
		}
		if b.viPham() > 0 {
			t.ViPham++
		}
		if b.xinMay != "" && luc-b.xinLuc < 20_000 {
			t.XinDoiMay++
		}
		b.mu.Unlock()
		p.SoEm++
		p.Dem[x]++
		if x == "da_nop" {
			t.DaNop++
		}
	}
	t.SoEm = len(c.thuTu)
	return
}

// SoEmThieuLop đếm các em không có lớp trong danh sách: các em này vào thi chỉ cần số báo danh.
func (c *Ca) SoEmThieuLop() (n int) {
	for _, b := range c.bai {
		if gonLop(b.ts.Lop) == "" {
			n++
		}
	}
	return
}

// Cùng cách đọc cho xuất kết quả và giám sát. Người gọi đang giữ b.mu.
func (c *Ca) dongGiamThi(b *bai, tt string, luc int64) DongGiamThi {
	c.mu.RLock()
	d := DongGiamThi{SBD: b.ts.SBD, CoAnh: b.coAnh, DaTaiDe: b.daTaiDe, HoTen: b.ts.HoTen, NgaySinh: b.ts.NgaySinh, Lop: b.ts.Lop, Phong: b.ts.Phong, MaDe: b.ts.MaDe, SoLuu: len(b.traLoi), RoiManHinh: b.roiManHinh,
		ThoatMan: b.thoatMan, ChuotPhai: b.chuotPhai, ViPham: b.viPham(), LanVao: b.phienSo, CongGio: b.congGio, LamLuc: b.batDau, Phan1Luc: b.phan1Luc, HanNop: c.hanNop(b), NopLuc: b.nopLuc, NopKieu: b.nopKieu, ThayLuc: b.thayLuc, IP: b.ip, CauMuon: len(b.muon), Diem: b.diem, ChoCham: b.choCham, InLuc: b.inLuc}

	if b.xinMay != "" && luc-b.xinLuc < 20_000 {
		d.XinDoiMay = b.xinIP
	}
	if b.choDen > luc {
		d.ChoPhepDen = b.choDen
	}
	d.TrangThai = c.tinhTrang(b, tt, luc)
	c.mu.RUnlock()
	return d
}

func (c *Ca) DanhSach(phong string) []DongGiamThi {
	luc := c.gio()
	tt, _ := c.TrangThai()
	r := []DongGiamThi{}
	for _, s := range c.thuTu {
		b := c.bai[s]
		if phong != "" && b.ts.Phong != phong {
			continue
		}
		b.mu.Lock()
		r = append(r, c.dongGiamThi(b, tt, luc))
		b.mu.Unlock()
	}
	return r
}

func (c *Ca) Anh(sbd string) (a []byte) {
	c.kho.doc.QueryRow("SELECT anh FROM thi_sinh WHERE sbd=?", sbd).Scan(&a)
	return
}

// Phieu trả về danh sách kèm mã riêng để in phiếu dự thi.
func (c *Ca) Phieu() (r []ThiSinh) {
	for _, s := range c.thuTu {
		r = append(r, c.bai[s].ts)
	}
	return
}

func (c *Ca) NhatKy(toiDa int) []DongNhatKy {
	q := "SELECT luc, sbd, nguoi, loai, chi_tiet FROM nhat_ky ORDER BY id DESC"
	if toiDa > 0 {
		q += fmt.Sprintf(" LIMIT %d", toiDa)
	}
	ds := []DongNhatKy{}
	r, err := c.kho.doc.Query(q)
	if err != nil {
		return ds
	}
	defer r.Close()
	for r.Next() {
		var d DongNhatKy
		if r.Scan(&d.Luc, &d.SBD, &d.Nguoi, &d.Loai, &d.ChiTiet) == nil {
			ds = append(ds, d)
		}
	}
	return ds
}

func (c *Ca) KetQua() KetQua {
	k := KetQua{KyThi: c.vo.KyThi, Truong: c.vo.MaTruong, XuatLuc: time.UnixMilli(c.gio()).UTC()}
	_, k.BatDau = c.TrangThai()
	for _, s := range c.thuTu {
		b := c.bai[s]
		b.mu.Lock()
		q := KetQuaBai{SBD: s, MaDe: b.ts.MaDe, Vang: !c.duThi(b), LamLuc: b.batDau, NopLuc: b.nopLuc, NopKieu: b.nopKieu, CongGio: b.congGio / 1000, RoiManHinh: b.roiManHinh, ViPham: b.viPham(), BaiMuon: b.coMuon, Diem: b.diem, ChoCham: b.choCham}
		q.TraLoi, q.DiemTay = b.baiLam(c.dapAnHien()[b.ts.MaDe])
		b.mu.Unlock()
		k.Bai = append(k.Bai, q)
	}
	sort.Slice(k.Bai, func(i, j int) bool { return k.Bai[i].SBD < k.Bai[j].SBD })
	return k
}

// XuatKetQua tạo file gửi về trung tâm: đã niêm phong và ký.
func (c *Ca) XuatKetQua() ([]byte, error) {
	if tt, _ := c.TrangThai(); tt != KetThuc && tt != DaCham {
		return nil, errors.New("chỉ xuất được sau khi kỳ thi kết thúc")
	}
	k := c.KetQua()
	k.NhatKy = c.NhatKy(0)
	slices.Reverse(k.NhatKy)
	return goi.DongKetQua(k, c.vo.KhoaKy, c.vo.KhoaTrungTam)
}

func (c *Ca) ThayDoi(tu int64) (GoiThayDoi, error) { return c.kho.thayDoi(tu) }
