package maychu

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/nacl/box"

	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

/*
Kết nối với trang quản trị trung tâm trên Vercel (mã nguồn ở truc-tuyen/). Máy này luôn là bên gọi đi, nên không phải mở
cổng hay có địa chỉ Internet. Mỗi phút hỏi nhanh xem có lệnh mới không. Khi có lệnh, có thay đổi, có người đang xem, hoặc
tới mốc đều đặn thì gửi số liệu và nhận lệnh.

Gửi đi: tên trường, tài khoản giáo viên, tên và tình trạng ca thi, số em, điểm trung bình, tên đề. Không gửi tên học sinh,
bài làm, điểm từng em, mật khẩu hay các mã mở đề. Mất Internet thì việc thi không bị ảnh hưởng.
*/

const (
	trungTamMacDinh = "https://khaothiso.vercel.app"
	tepLenhXa       = "lenh-tu-xa.json" // lệnh đã làm và kết quả chưa báo xong
	nhoLenhXa       = 300
	phanDe          = 3 << 20  // gửi đề theo từng phần, vì Vercel giới hạn cỡ mỗi yêu cầu
	deToiDa         = 50 << 20 // đề nhiều hình
	caGuiToiDa      = 400
	deGuiToiDa      = 1000
	idTrungTam      = "trung-tam"
)

const (
	nhipTrucTuyen = time.Minute
	nhipDangXem   = 15 * time.Second // có người đang mở trang trung tâm thì hỏi dày hơn để lệnh tới nhanh
	cachDangXem   = 45 * time.Second // và cứ chừng này gửi số liệu một lần
	gomThayDoi    = 3 * time.Second  // nhiều thay đổi liền nhau thì gửi chung một lần
)

// TrucTuyen là kết nối tới trang quản trị trung tâm. Đi theo cấu hình sang máy dự phòng, để tiếp quản xong vẫn còn.
type TrucTuyen struct {
	DiaChi    string `json:"dia_chi"`
	ID        string `json:"id"`
	Khoa      string `json:"khoa"`
	KhoaRieng []byte `json:"khoa_rieng"` // mở đề do máy chủ khác gửi
	Ten       string `json:"ten"`        // tên máy này trên trang trung tâm
	NoiLuc    int64  `json:"noi_luc"`

	Cho      bool   `json:"cho,omitempty"`       // đã gửi yêu cầu, chờ quản trị tổng duyệt
	DoiChieu string `json:"doi_chieu,omitempty"` // bốn chữ số để hai bên so, chắc là đúng máy này
	Truong   string `json:"truong,omitempty"`    // trường khai lúc thiết lập, được dùng khi yêu cầu được duyệt
}

// trucTuyenNho là phần chỉ nằm trong bộ nhớ.
type trucTuyenNho struct {
	mot     sync.Mutex // mỗi lúc một lượt đồng bộ
	mu      sync.Mutex
	loi     string
	lanCuoi time.Time
	choToi  time.Time         // trung tâm vừa từ chối hoặc đang hỏng: tới lúc này mới tự gọi lại
	sai     int               // số lần hỏng liền nhau
	nhan    map[string]string // vân tay phần số liệu mà trung tâm đã có
	quanTri []string          // mã những người còn là quản trị tổng, theo lần đồng bộ gần nhất
	suKien  string            // vân tay của những thứ đổi thì phải báo ngay
	xem     bool              // đang có người mở trang trung tâm
	hoiLai  time.Time         // trung tâm hẹn tới lúc này mới hỏi nhanh lần nữa
	nghi    int               // nhịp hỏi lúc vắng người, tính bằng giây, do trung tâm hẹn ở lần đồng bộ gần nhất
	goiNgay chan struct{}     // có người vừa đăng ký hay tài khoản vừa đổi: báo trung tâm luôn, không đợi tới lượt
	saoLam  func()            // chỉ dùng khi kiểm thử: chạy sau khi làm xong lệnh, trước khi báo kết quả
}

type lenhXa struct {
	ID    string          `json:"id"`
	Loai  string          `json:"loai"`
	Y     json.RawMessage `json:"y"`
	Nguoi string          `json:"nguoi"`
}

type ketQuaXa struct {
	ID  string          `json:"id"`
	OK  bool            `json:"ok"`
	Loi string          `json:"loi,omitempty"`
	KQ  json.RawMessage `json:"kq,omitempty"`
	Bao bool            `json:"bao,omitempty"` // trung tâm đã nhận kết quả
}

// trucTuyenDuoc: chỉ máy chính đang làm việc mới liên lạc với trung tâm.
func (ch *CauHinh) trucTuyenDuoc() bool {
	return ch.TrucTuyen != nil && !ch.BiThayThe && slices.Contains([]string{VaiTatCa, VaiChinh, VaiTrungTam}, ch.Vai)
}

func (m *MayChu) vongTrucTuyen() {
	t := time.NewTimer(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-m.nc.Done():
			return
		case <-t.C:
			if ch := m.CauHinh(); ch.trucTuyenDuoc() {
				m.luotTrucTuyen()
			}
			t.Reset(m.nhipXa())
		case <-m.trucTuyen.goiNgay:
			t.Reset(gomThayDoi)
		}
	}
}

// baoThayDoi nhắc vòng trên chạy sớm. Không chờ, gọi được cả khi đang giữ khóa cấu hình.
func (m *MayChu) baoThayDoi() {
	select {
	case m.trucTuyen.goiNgay <- struct{}{}:
	default:
	}
}

func (m *MayChu) nhipXa() time.Duration {
	v := &m.trucTuyen
	v.mu.Lock()
	defer v.mu.Unlock()
	if t := m.CauHinh().TrucTuyen; v.xem || t != nil && t.Cho && time.Since(time.UnixMilli(t.NoiLuc)) < 2*time.Hour {
		return nhipDangXem
	}
	return nhipTrucTuyen
}

// toiMocDeu: ban ngày mười lăm phút một lần, ban đêm mỗi giờ một lần, đúng vào mốc của đồng hồ. Các trường cùng gửi vào một
// lúc nên cơ sở dữ liệu trên mạng được nghỉ giữa hai mốc, không hết lượt miễn phí.
func toiMocDeu(truoc, nay time.Time) bool {
	moc := func(t time.Time) time.Time {
		p := 60
		if g := t.Hour(); g >= 6 && g < 22 {
			p = t.Minute() - t.Minute()%15
		} else {
			p = 0
		}
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), p, 0, 0, t.Location())
	}
	return truoc.IsZero() || truoc.Before(moc(nay))
}

func (m *MayChu) luotTrucTuyen() {
	if t := m.CauHinh().TrucTuyen; t != nil && t.Cho {
		m.luotChoDuyet(t)
		return
	}
	s := m.soLieuXa()
	v := &m.trucTuyen
	v.mu.Lock()
	luc := v.lanCuoi
	cho := time.Now().Before(v.choToi)
	can := !cho && (toiMocDeu(luc, time.Now()) || v.suKien != s.suKien || m.conKetQuaXa())
	chuaHen := time.Now().Before(v.hoiLai)
	v.mu.Unlock()
	if !can && chuaHen {
		return
	}
	if !can {
		ch := m.CauHinh()
		var k struct {
			Co, Xem bool
			Sau     int
		}
		if err := m.goiTrungTam(ch.TrucTuyen, "GET", "/api/may/goi/?may="+url.QueryEscape(ch.TrucTuyen.ID), nil, &k); err != nil {
			if !cho { // đang chờ gọi lại thì giữ nguyên lý do đang hiện
				m.datLoiXa(err)
			}
			return
		}
		v.mu.Lock()
		v.xem = k.Xem
		// Bớt hai giây để nhịp của vòng ngoài không lỡ hẹn rồi phải đợi thêm một lượt.
		v.hoiLai = time.Now().Add(min(15*time.Minute, time.Duration(cmp.Or(k.Sau, v.nghi))*time.Second) - 2*time.Second)
		v.mu.Unlock()
		if can = k.Co || !cho && k.Xem && time.Since(luc) >= cachDangXem; !can && !cho {
			m.datLoiXa(nil)
		}
	}
	if can {
		m.dongBoXa()
	}
}

// luotChoDuyet: đang chờ duyệt thì chỉ hỏi nhanh, trung tâm báo có thay đổi hoặc tới mốc đều đặn mới hỏi kỹ.
func (m *MayChu) luotChoDuyet(t *TrucTuyen) {
	v := &m.trucTuyen
	v.mu.Lock()
	can := toiMocDeu(v.lanCuoi, time.Now()) && !time.Now().Before(v.choToi)
	v.mu.Unlock()
	if !can {
		var k struct{ Co bool }
		if err := m.goiTrungTam(t, "GET", "/api/may/goi/?may="+url.QueryEscape(t.ID), nil, &k); err != nil {
			m.datLoiXa(err)
			return
		}
		can = k.Co
	}
	if can {
		m.hoiDuyet()
	}
}

// henGoiLai: máy bị khóa, bị trùng, hay trung tâm trả lời có lỗi thì giãn ra, kẻo mỗi phút một lần đánh thức cơ sở dữ liệu
// trên mạng tới khi hết lượt miễn phí của tháng. Mất Internet thì không giãn, vì chẳng tốn gì của ai.
func (m *MayChu) henGoiLai(err error) {
	v := &m.trucTuyen
	v.mu.Lock()
	defer v.mu.Unlock()
	e, co := err.(loiTrungTam)
	switch {
	case !co || e.ma == 0:
		v.sai, v.choToi = 0, time.Time{}
	case e.lyDo == "khoa" || e.lyDo == "trung":
		v.choToi = time.Now().Add(15 * time.Minute)
	default:
		v.choToi = time.Now().Add(min(15*time.Minute, time.Minute<<min(v.sai, 4)))
		v.sai++
	}
}

func (m *MayChu) datLoiXa(err error) {
	v := &m.trucTuyen
	v.mu.Lock()
	defer v.mu.Unlock()
	chu := ""
	if err != nil {
		chu = cauDay(err)
	}
	if chu != v.loi && chu != "" {
		log.Printf("Chưa liên lạc được trang quản trị trung tâm: %v", err)
	}
	v.loi = chu
}

// ---- Số liệu gửi đi ----

type soLieu struct {
	phan   map[string]json.RawMessage
	bam    map[string]string
	suKien string
}

type truongXa struct {
	ID        string `json:"id"`
	Ma        string `json:"ma"`
	Ten       string `json:"ten"`
	Tinh      string `json:"tinh"`
	Noi       string `json:"noi"`
	LienHe    string `json:"lien_he"`
	TrangThai string `json:"trang_thai"`
	DuyetCa   bool   `json:"duyet_ca"`
	ToiDaEm   int    `json:"toi_da_em"`
	GiaoVien  int    `json:"giao_vien"`
	ChoDuyet  int    `json:"cho_duyet"`
	SoCa      int    `json:"so_ca"`
}

type caXa struct {
	Ky        string  `json:"ky"`
	Ten       string  `json:"ten"`
	Mon       string  `json:"mon"`
	Truong    string  `json:"truong"`
	Lop       string  `json:"lop,omitempty"`
	Chu       string  `json:"chu"`
	TrangThai string  `json:"trang_thai"`
	GioDuKien int64   `json:"gio_du_kien"`
	BatDau    int64   `json:"bat_dau"`
	ThoiLuong int64   `json:"thoi_luong"`
	SoEm      int     `json:"so_em"`
	DaVao     int     `json:"da_vao"`
	DaNop     int     `json:"da_nop"`
	CoDiem    int     `json:"co_diem"`
	DiemTB    float64 `json:"diem_tb"`
}

type deXa struct {
	ID     string `json:"id"`
	Ten    string `json:"ten"`
	Mon    string `json:"mon"`
	Truong string `json:"truong"`
	Chu    string `json:"chu"`
	SoCau  int    `json:"so_cau"`
	Luc    int64  `json:"luc"`
}

func vanTay(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

func (m *MayChu) nguoiTuXa(ten string) nguoiDung {
	return nguoiDung{TaiKhoan: TaiKhoan{ID: idTrungTam, Ten: gonChu(ten) + " (quản trị trung tâm)", Vai: QuanTri, TrangThai: HoatDong}}
}

func (m *MayChu) soLieuXa() soLieu {
	ch, n := m.CauHinh(), m.nguoiTuXa("")
	var sk []any
	vao, so := map[string]*truongXa{}, map[string]any{}
	ts := []*truongXa{}
	for _, t := range ch.Truong {
		x := &truongXa{ID: t.ID, Ma: t.Ma, Ten: t.Ten, Tinh: t.Tinh, Noi: t.Noi, LienHe: t.LienHe, TrangThai: t.TrangThai, DuyetCa: t.DuyetCa, ToiDaEm: t.ToiDaEm}
		ts, vao[t.ID] = append(ts, x), x
	}
	hong := []string{} // phần đọc chưa được thì không gửi, để trung tâm giữ số liệu lần trước thay vì nhận danh sách rỗng
	tks := []dongTaiKhoan{}
	if k, err := m.danhSachTaiKhoan(n, nil, &http.Request{URL: &url.URL{}}); err == nil {
		tks = k.(map[string]any)["ds"].([]dongTaiKhoan)
	} else {
		hong = append(hong, "tai_khoan", "truong")
	}
	for _, t := range tks {
		if x := vao[t.Truong]; x != nil {
			if t.TrangThai == ChoDuyet {
				x.ChoDuyet++
			} else {
				x.GiaoVien++
			}
		}
		t.VaoLuc, t.SoDe, t.CaDangMo = 0, 0, 0
		sk = append(sk, t)
	}
	cas := []caXa{}
	for _, c := range m.cacCa(func(string, TheCa) bool { return true }) {
		x := caXa{Ky: c.Ky, Ten: c.Ten, Mon: c.Mon, Truong: c.Truong, Lop: strings.Join(c.CacLop, ", "), Chu: ch.tenNguoi(c.Chu), TrangThai: c.TrangThai, GioDuKien: c.GioDuKien.UnixMilli(), BatDau: c.BatDau, ThoiLuong: c.ThoiLuong,
			SoEm: c.SoEm, DaVao: c.DaVao, DaNop: c.DaNop, CoDiem: c.CoDiem, DiemTB: c.DiemTB}
		cas = append(cas, x)
		if t := vao[c.Truong]; t != nil {
			t.SoCa++
		}
	}
	slices.SortFunc(cas, func(a, b caXa) int {
		return cmp.Or(cmp.Compare(max(b.BatDau, b.GioDuKien), max(a.BatDau, a.GioDuKien)), cmp.Compare(a.Ky, b.Ky))
	})
	cas = cas[:min(len(cas), caGuiToiDa)]
	for _, x := range cas {
		sk = append(sk, x.Ky+x.TrangThai+x.Ten)
	}
	des := []deXa{}
	if t := m.trungTam(); t != nil {
		if ds, err := t.CacKy(nil); err == nil {
			for _, d := range ds[:min(len(ds), deGuiToiDa)] {
				if d.SoCau > 0 {
					des = append(des, deXa{d.ID, d.Ten, d.Mon, ch.truongCuaNguoi(d.Chu), ch.tenNguoi(d.Chu), d.SoCau, d.GioDuKien.UnixMilli()})
				}
			}
		} else {
			hong = append(hong, "de")
		}
	}
	for _, t := range ts {
		x := *t
		x.SoCa = 0
		sk = append(sk, x)
	}
	so["truong"], so["tai_khoan"], so["ca"], so["de"] = ts, tks, cas, des
	s := soLieu{phan: map[string]json.RawMessage{}, bam: map[string]string{}}
	for ten, v := range so {
		if slices.Contains(hong, ten) {
			continue
		}
		s.phan[ten], _ = json.Marshal(v)
		s.bam[ten] = vanTay(s.phan[ten])
	}
	b, _ := json.Marshal(append(sk, ch.NhieuTruong, ch.MotQuanTri, ch.DiaChiNgoai))
	s.suKien = vanTay(b)
	return s
}

// ---- Đồng bộ ----

type loiTrungTam struct {
	ma   int
	lyDo string
	loi  string
}

func (e loiTrungTam) Error() string { return e.loi }

var khachTrungTam = &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(r *http.Request, qua []*http.Request) error {
	if len(qua) > 3 || r.URL.Host != qua[0].URL.Host || r.URL.Scheme != qua[0].URL.Scheme { // khóa của máy không được theo sang nơi khác
		return errors.New("địa chỉ trang quản trị trung tâm bị chuyển hướng")
	}
	return nil
}}

// goiTrungTam gửi than (JSON, hoặc []byte để gửi nguyên) và đọc trả lời vào v (*[]byte để lấy nguyên).
func (m *MayChu) goiTrungTam(t *TrucTuyen, pt, duong string, than, v any) error {
	var b []byte
	loai := ""
	switch x := than.(type) {
	case nil:
	case []byte:
		b, loai = x, "application/octet-stream"
	default:
		var g bytes.Buffer
		w := gzip.NewWriter(&g)
		json.NewEncoder(w).Encode(x)
		w.Close()
		b, loai = g.Bytes(), "application/json"
	}
	nc, huy := context.WithTimeout(m.nc, 60*time.Second)
	defer huy()
	r, err := http.NewRequestWithContext(nc, pt, t.DiaChi+duong, bytes.NewReader(b))
	if err != nil {
		return err
	}
	if loai != "" {
		r.Header.Set("Content-Type", loai)
	}
	if loai == "application/json" {
		r.Header.Set("Content-Encoding", "gzip")
	}
	if t.ID != "" {
		r.Header.Set("Authorization", "Bearer "+t.ID+"."+t.Khoa)
	}
	p, err := khachTrungTam.Do(r)
	if err != nil {
		return loiTrungTam{loi: "Không liên lạc được trang quản trị trung tâm. Kiểm tra Internet của máy này."}
	}
	defer p.Body.Close()
	k, err := io.ReadAll(io.LimitReader(p.Body, deToiDa))
	if err != nil {
		return loiTrungTam{loi: "Trang quản trị trung tâm trả lời chưa trọn. Máy sẽ tự thử lại."}
	}
	if p.StatusCode != 200 {
		var e struct {
			Loi  string `json:"loi"`
			LyDo string `json:"ly_do"`
		}
		json.Unmarshal(k, &e)
		return loiTrungTam{p.StatusCode, e.LyDo, cmp.Or(e.Loi, fmt.Sprintf("Trang quản trị trung tâm đang bận (mã %d). Máy sẽ tự thử lại.", p.StatusCode))}
	}
	if x, co := v.(*[]byte); co {
		*x = k
		return nil
	}
	if json.Unmarshal(k, v) != nil {
		return loiTrungTam{loi: "Địa chỉ này không phải trang quản trị trung tâm của Khảo Thí Số EDU."}
	}
	return nil
}

// dongBoXa gửi số liệu, làm các lệnh đang chờ rồi báo kết quả. Có lệnh thì lặp thêm vài lượt cho tới khi báo xong.
func (m *MayChu) dongBoXa() error {
	v := &m.trucTuyen
	v.mot.Lock()
	defer v.mot.Unlock()
	guiCa := map[string]bool{}
	for range 8 {
		ch := m.CauHinh()
		if !ch.trucTuyenDuoc() || !ch.noiXong() || m.nc.Err() != nil {
			return nil
		}
		s, da := m.soLieuXa(), m.docLenhXa()
		kq := []ketQuaXa{}
		for _, x := range da {
			if !x.Bao {
				kq = append(kq, x)
			}
		}
		v.mu.Lock()
		phan := map[string]json.RawMessage{}
		for ten, b := range s.bam {
			if cu := v.nhan[ten]; guiCa[ten] || cu != "" && cu != b {
				phan[ten] = s.phan[ten]
			}
		}
		v.mu.Unlock()
		var k struct {
			Ten  string            `json:"ten"`
			Nhan []string          `json:"nhan"`
			Can  []string          `json:"can"`
			Lenh []lenhXa          `json:"lenh"`
			Xem  bool              `json:"xem"`
			Nghi int               `json:"nghi"`
			QT   []string          `json:"quan_tri"`
			MaTr map[string]string `json:"ma_truong"`
		}
		err := m.goiTrungTam(ch.TrucTuyen, "POST", "/api/may/dong-bo/", map[string]any{"phien_ban": PhienBan, "chay": m.lanChay, "ten_he_thong": ch.tenMay(), "bam": s.bam, "phan": phan, "ket_qua": kq,
			"tt": map[string]any{"vai": ch.Vai, "nhieu_truong": ch.NhieuTruong, "mot_quan_tri": ch.MotQuanTri, "dia_chi": ch.DiaChiNgoai}}, &k)
		if err != nil {
			if e, co := err.(loiTrungTam); co && e.lyDo == "da_go" {
				m.boTrucTuyen(ch.TrucTuyen.ID)
				err = loiTrungTam{e.ma, e.lyDo, "Quản trị trung tâm đã gỡ máy chủ này. Muốn dùng lại thì gửi yêu cầu kết nối."}
			}
			m.datLoiXa(err)
			m.henGoiLai(err)
			return err
		}
		m.datLoiXa(nil)
		m.henGoiLai(nil)
		v.mu.Lock()
		v.lanCuoi, v.suKien, v.xem, v.quanTri, v.nghi = time.Now(), s.suKien, k.Xem, k.QT, k.Nghi
		v.nhan = map[string]string{}
		for ten, b := range s.bam {
			if !slices.Contains(k.Can, ten) {
				v.nhan[ten] = b
			}
		}
		v.mu.Unlock()
		clear(guiCa)
		for _, ten := range k.Can {
			guiCa[ten] = true
		}
		if len(k.Nhan) > 0 {
			for i := range da {
				if slices.Contains(k.Nhan, da[i].ID) {
					da[i].Bao, da[i].KQ = true, nil // báo xong thì không giữ mật khẩu tạm nữa
				}
			}
			if err := m.ghiLenhXa(da); err != nil {
				return err
			}
		}
		if k.Ten != "" && k.Ten != ch.TrucTuyen.Ten {
			m.suaTrucTuyen(func(t *TrucTuyen) { t.Ten = k.Ten })
		}
		if err := m.nhanMaTruong(k.MaTr); err != nil {
			return err
		}
		lam := false
		for _, l := range k.Lenh {
			i := slices.IndexFunc(da, func(x ketQuaXa) bool { return x.ID == l.ID })
			if i >= 0 { // lệnh đã làm mà trung tâm chưa nhận được, hoặc đã quên kết quả: báo lại, không làm lại
				da[i].Bao, lam = false, true
				continue
			}
			x := ketQuaXa{ID: l.ID, OK: true}
			r, err := m.lamLenhXa(ch.TrucTuyen, l)
			if err != nil {
				x.OK, x.Loi = false, cauDay(err)
			} else if r != nil {
				x.KQ, _ = json.Marshal(r)
			}
			da, lam = append(da, x), true
			if err := m.ghiLenhXa(da); err != nil { // chưa ghi được thì đừng làm thêm, kẻo mất dấu lệnh đã làm
				return err
			}
			if v.saoLam != nil {
				v.saoLam()
			}
		}
		if lam {
			if err := m.ghiLenhXa(da); err != nil {
				return err
			}
		}
		if !lam && len(guiCa) == 0 {
			return nil
		}
	}
	return nil
}

func (ch *CauHinh) tenMay() string {
	if ch.TrangChu.TenTruong != "" {
		return ch.TrangChu.TenTruong
	}
	if len(ch.Truong) == 1 && ch.Truong[0].Ten != tenTruongTam {
		return ch.Truong[0].Ten
	}
	return ""
}

func (m *MayChu) docLenhXa() (ds []ketQuaXa) {
	if b, err := os.ReadFile(m.tep(tepLenhXa)); err == nil {
		json.Unmarshal(b, &ds)
	}
	return
}

func (m *MayChu) ghiLenhXa(ds []ketQuaXa) error {
	for len(ds) > nhoLenhXa && ds[0].Bao {
		ds = ds[1:]
	}
	b, _ := json.Marshal(ds)
	return luuFile(m.tep(tepLenhXa), b)
}

func (m *MayChu) conKetQuaXa() bool {
	return slices.ContainsFunc(m.docLenhXa(), func(x ketQuaXa) bool { return !x.Bao })
}

func (m *MayChu) suaTrucTuyen(f func(*TrucTuyen)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ch.TrucTuyen == nil {
		return nil
	}
	t := *m.ch.TrucTuyen
	f(&t)
	m.ch.TrucTuyen = &t
	return m.luuCH()
}

// boTrucTuyen bỏ kết nối nếu vẫn là kết nối mang mã id.
func (m *MayChu) boTrucTuyen(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ch.TrucTuyen == nil || m.ch.TrucTuyen.ID != id {
		return nil
	}
	m.ch.TrucTuyen = nil
	os.Remove(m.tep(tepLenhXa))
	return m.luuCH()
}

// ---- Làm lệnh ----

func (m *MayChu) lamLenhXa(t *TrucTuyen, l lenhXa) (any, error) {
	n := m.nguoiTuXa(l.Nguoi)
	yeuCau := func() *http.Request {
		return &http.Request{URL: &url.URL{}, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(l.Y))}
	}
	switch l.Loai {
	case "tai_khoan":
		var y struct{ Lenh string }
		if json.Unmarshal(l.Y, &y); strings.Contains(y.Lenh, "ma_dang_ky") { // mã đăng ký chỉ cấp tại trường
			return nil, loi(400, "Máy chủ này không nhận lệnh đó từ xa.")
		}
		return m.lenhTaiKhoan(n, nil, yeuCau())
	case "truong":
		return m.lenhTruong(n, nil, yeuCau())
	case "chia_de":
		var y struct {
			De      string           `json:"de"`
			Den     []trungtam.DenAi `json:"den"`
			LoiNhan string           `json:"loi_nhan"`
		}
		if err := json.Unmarshal(l.Y, &y); err != nil {
			return nil, err
		}
		return nil, m.chiaDeXa(n, y.De, y.LoiNhan, y.Den)
	case "gui_de":
		return nil, m.guiDeXa(t, n, l.Y)
	case "nhan_de":
		return nil, m.nhanDeXa(t, n, l.Y)
	}
	return nil, loi(400, "Máy chủ này chưa biết lệnh đó. Cập nhật Khảo Thí Số EDU lên bản mới rồi giao lại.")
}

var errKhongSoanDe = loi(400, "Máy chủ này không có phần soạn đề.")

func (m *MayChu) chiaDeXa(n nguoiDung, de, loiNhan string, den []trungtam.DenAi) error {
	t := m.trungTam()
	if t == nil {
		return errKhongSoanDe
	}
	k, err := t.ThongTin(de)
	if err != nil {
		return err
	}
	ch := m.CauHinh()
	if err := ch.kiemDen(n, k.Chu, den); err != nil {
		return err
	}
	if err := t.Chia(de, ch.chuMacDinh(), loiNhan, den); err != nil {
		return err
	}
	ten := []string{}
	for _, d := range den[:min(len(den), 5)] {
		ten = append(ten, ch.tenDen(d))
	}
	m.ghiQT(n, ch.truongCuaNguoi(k.Chu), "de_chia", k.Ten+": "+strings.Join(ten, ", "))
	return nil
}

// Đề đi qua trang trung tâm ở dạng khóa: khóa của đề được niêm phong riêng cho từng máy nhận, nên Vercel và cơ sở dữ liệu
// trên mạng không đọc được câu hỏi hay đáp án.
func nhanChuyen(c string) string { return "chuyen-de:" + c }

func (m *MayChu) guiDeXa(t *TrucTuyen, n nguoiDung, b []byte) error {
	var y struct {
		Chuyen, De string
		Nhan       []struct {
			May      string `json:"may"`
			KhoaCong string `json:"khoa_cong"`
		}
	}
	if err := json.Unmarshal(b, &y); err != nil {
		return err
	}
	tt := m.trungTam()
	if tt == nil {
		return errKhongSoanDe
	}
	de, err := tt.XuatDe(y.De)
	if err != nil {
		return err
	}
	var g bytes.Buffer
	w := gzip.NewWriter(&g)
	w.Write(de)
	w.Close()
	khoa := matma.NgauNhien(32)
	kin := matma.NiemPhong(khoa, g.Bytes(), nhanChuyen(y.Chuyen))
	if len(kin) > deToiDa {
		return loi(400, "Đề có quá nhiều hình lớn nên chưa gửi sang máy khác được.")
	}
	phong := map[string]string{}
	for _, x := range y.Nhan {
		cong, err := base64.StdEncoding.DecodeString(x.KhoaCong)
		if err != nil || len(cong) != 32 {
			return loi(400, "Khóa của máy nhận không hợp lệ.")
		}
		k, err := box.SealAnonymous(nil, khoa, (*[32]byte)(cong), rand.Reader)
		if err != nil {
			return err
		}
		phong[x.May] = base64.StdEncoding.EncodeToString(k)
	}
	so := 0
	for p := range slices.Chunk(kin, phanDe) {
		if err := m.goiTrungTam(t, "PUT", fmt.Sprintf("/api/may/chuyen/%s/%d/", y.Chuyen, so), p, &struct{}{}); err != nil {
			return err
		}
		so++
	}
	if err := m.goiTrungTam(t, "POST", "/api/may/chuyen/"+y.Chuyen+"/xong/", map[string]any{"so_phan": so, "khoa": phong}, &struct{}{}); err != nil {
		return err
	}
	if k, err := tt.ThongTin(y.De); err == nil {
		m.ghiQT(n, m.truongCuaNguoi(k.Chu), "de_gui", k.Ten)
	}
	return nil
}

func (m *MayChu) truongCuaNguoi(id string) string {
	ch := m.CauHinh()
	return ch.truongCuaNguoi(id)
}

func (m *MayChu) nhanDeXa(t *TrucTuyen, n nguoiDung, b []byte) error {
	var y struct {
		Chuyen  string           `json:"chuyen"`
		SoPhan  int              `json:"so_phan"`
		Khoa    string           `json:"khoa"`
		Den     []trungtam.DenAi `json:"den"`
		LoiNhan string           `json:"loi_nhan"`
		Tu      string           `json:"tu"`
	}
	if err := json.Unmarshal(b, &y); err != nil {
		return err
	}
	tt := m.trungTam()
	if tt == nil {
		return errKhongSoanDe
	}
	ch := m.CauHinh()
	chu := ch.chuMacDinh()
	if err := ch.kiemDen(n, chu, y.Den); err != nil {
		return err
	}
	var kin []byte
	for i := range min(y.SoPhan, 40) {
		var p []byte
		if err := m.goiTrungTam(t, "GET", fmt.Sprintf("/api/may/chuyen/%s/%d/", y.Chuyen, i), nil, &p); err != nil {
			return err
		}
		kin = append(kin, p...)
	}
	phong, err := base64.StdEncoding.DecodeString(y.Khoa)
	if err != nil || len(t.KhoaRieng) != 32 {
		return loi(400, "Khóa của đề không hợp lệ.")
	}
	khoa, duoc := box.OpenAnonymous(nil, phong, goi.CongTu(t.KhoaRieng), (*[32]byte)(t.KhoaRieng))
	if !duoc || len(khoa) != 32 {
		return loi(400, "Không mở được đề: khóa không dành cho máy này.")
	}
	ro, err := matma.MoNiemPhong(khoa, kin, nhanChuyen(y.Chuyen))
	if err != nil {
		return loi(400, "Đề nhận được không nguyên vẹn. Chia lại từ trang trung tâm.")
	}
	g, err := gzip.NewReader(bytes.NewReader(ro))
	if err != nil {
		return err
	}
	de, err := io.ReadAll(io.LimitReader(g, 4*deToiDa))
	if err != nil {
		return err
	}
	mai := time.Now().Add(24 * time.Hour)
	id, err := tt.NhapDe(de, chu, time.Date(mai.Year(), mai.Month(), mai.Day(), 7, 30, 0, 0, time.Local))
	if err != nil {
		return err
	}
	loiNhan := strings.TrimSpace(y.LoiNhan)
	if tu := gonChu(y.Tu); tu != "" {
		loiNhan = strings.TrimSpace(loiNhan + " (từ " + tu + ")")
	}
	return m.chiaDeXa(n, id, loiNhan, y.Den)
}

// ---- Trang Máy chủ ----

func (m *MayChu) duongTrucTuyen(x *http.ServeMux) {
	x.Handle("GET /api/qt/truc-tuyen", m.coiMay(func(_ nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) { return m.ttTrucTuyen(), nil }))
	x.Handle("POST /api/qt/truc-tuyen", m.coiMay(m.lenhTrucTuyen))
}

func (m *MayChu) ttTrucTuyen() any {
	ch, v := m.CauHinh(), &m.trucTuyen
	v.mu.Lock()
	defer v.mu.Unlock()
	k := map[string]any{"noi": ch.noiXong(), "cho": false, "mot": ch.MotQuanTri, "loi": v.loi, "mac_dinh": m.gocTrungTam, "lan_cuoi": int64(0)}
	if !v.lanCuoi.IsZero() {
		k["lan_cuoi"] = v.lanCuoi.UnixMilli()
	}
	if t := ch.TrucTuyen; t != nil {
		k["dia_chi"], k["ten"], k["noi_luc"], k["cho"], k["doi_chieu"] = t.DiaChi, t.Ten, t.NoiLuc, t.Cho, t.DoiChieu
	}
	if tr := timTruong(ch.Truong, ch.truongDuyNhat()); tr != nil && ch.noiXong() {
		k["ma_truong"] = tr.MaChung
	}
	return k
}

// gonDiaChiXa chỉ nhận trang có mã hóa; http chỉ dùng được với chính máy này, để chạy thử.
func gonDiaChiXa(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return trungTamMacDinh, nil
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || u.User != nil || u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")) {
		return "", loi(400, "Địa chỉ trang quản trị trung tâm phải có dạng https://…")
	}
	return u.Scheme + "://" + u.Host, nil
}

func (m *MayChu) lenhTrucTuyen(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		Viec   string `json:"viec"`
		Ma     string `json:"ma"`
		DiaChi string `json:"dia_chi"`
		Truong string `json:"truong"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	if !n.QuanTri() { // quản trị trường ngồi tại máy chỉ nối tới trang chung
		y.DiaChi = ""
	}
	loiKhach := func(err error) error { return loi(400, cauDay(err)) }
	ch := m.CauHinh()
	switch y.Viec {
	case "noi", "xin":
		if ch.noiXong() || ch.TrucTuyen != nil && y.Viec == "xin" {
			return nil, loi(400, "Máy chủ này đang nối với trung tâm. Ngắt kết nối cũ trước.")
		}
		if x := (CauHinh{Vai: ch.Vai, BiThayThe: ch.BiThayThe, TrucTuyen: &TrucTuyen{}}); !x.trucTuyenDuoc() {
			return nil, loi(400, "Làm việc này trên máy chính.")
		}
		if y.Viec == "xin" {
			t, err := m.xinNoi(y.DiaChi, ch.donCuaMay(n.Ten))
			if err != nil {
				return nil, err
			}
			if err := m.datTrucTuyen(t); err != nil {
				m.rutXin(t)
				return nil, err
			}
			m.ghiQT(n, "", "tt_xin", t.Ten)
			break
		}
		dc, err := gonDiaChiXa(cmp.Or(strings.TrimSpace(y.DiaChi), m.gocTrungTam))
		if err != nil {
			return nil, err
		}
		cong, rieng := goi.TaoKhoaTrungTam()
		t := &TrucTuyen{DiaChi: dc, KhoaRieng: rieng, NoiLuc: time.Now().UnixMilli()}
		var k struct{ ID, Khoa, Ten string }
		if err := m.goiTrungTam(t, "POST", "/api/may/ket-noi/", map[string]string{"ma": y.Ma, "ten": ch.tenMay(), "khoa_cong": base64.StdEncoding.EncodeToString(cong), "phien_ban": PhienBan}, &k); err != nil {
			return nil, loiKhach(err)
		}
		if k.ID == "" || k.Khoa == "" {
			return nil, loi(400, "Địa chỉ này không phải trang quản trị trung tâm của Khảo Thí Số EDU.")
		}
		t.ID, t.Khoa, t.Ten = k.ID, k.Khoa, k.Ten
		if ch.TrucTuyen != nil { // đang chờ duyệt mà có mã thì dùng mã, bỏ yêu cầu
			t.Truong = ch.TrucTuyen.Truong
			m.rutXin(ch.TrucTuyen)
		}
		truong := t.Truong
		t.Truong = ""
		if err := m.datTrucTuyen(t); err != nil {
			return nil, err
		}
		if truong != "" {
			if err := m.suaChung(func(ch *CauHinh) error {
				if tr := timTruong(ch.Truong, truong); tr != nil && tr.TrangThai == ChoDuyet {
					tr.TrangThai = HoatDong
				}
				return nil
			}); err != nil {
				return nil, err
			}
		}
		m.ghiQT(n, "", "tt_noi", k.Ten)
		if err := m.dongBoXa(); err != nil { // đã nối rồi, lần gửi đầu hỏng thì vòng nền gửi lại
			log.Print(err)
		}
	case "ngat":
		if ch.TrucTuyen == nil {
			return nil, loi(400, "Máy chủ này chưa nối với trung tâm.")
		}
		err := m.goiTrungTam(ch.TrucTuyen, "POST", "/api/may/ngat/", map[string]any{"chay": m.lanChay}, &struct{}{})
		if err := m.boTrucTuyen(ch.TrucTuyen.ID); err != nil {
			return nil, err
		}
		m.datLoiXa(nil)
		m.ghiQT(n, "", "tt_ngat", ch.TrucTuyen.Ten)
		if err != nil {
			return map[string]bool{"chua_bao": true}, nil // trung tâm còn hiện máy này, quản trị ở đó gỡ tay
		}
	case "dong_bo":
		if ch.TrucTuyen == nil {
			return nil, loi(400, "Máy chủ này chưa nối với trung tâm.")
		}
		gui := m.dongBoXa
		if ch.TrucTuyen.Cho {
			gui = m.hoiDuyet
		}
		if err := gui(); err != nil {
			return nil, loiKhach(err)
		}
	case "mot_quan_tri":
		if err := m.chuyenMotQuanTri(n, y.Truong); err != nil {
			return nil, err
		}
	case "nhieu_quan_tri":
		if !n.QuanTri() {
			return nil, loi(403, "Việc này chỉ quản trị làm được.")
		}
		if err := m.suaChung(func(ch *CauHinh) error { ch.MotQuanTri = false; return nil }); err != nil {
			return nil, err
		}
		m.ghiQT(n, "", "nhieu_quan_tri", "")
	case "dung_rieng":
		if err := m.dungRieng(n); err != nil {
			return nil, err
		}
	default:
		return nil, loi(400, "Không có lệnh này.")
	}
	return m.ttTrucTuyen(), nil
}

// tinhDiemTB: số em có điểm và điểm trung bình của ca đã chấm.
func tinhDiemTB(c *truong.Ca) (int, float64) {
	n, s := 0, 0.0
	for _, d := range c.DanhSach("") {
		if d.TrangThai != "vang" {
			n, s = n+1, s+d.Diem
		}
	}
	if n == 0 {
		return 0, 0
	}
	return n, float64(int(s/float64(n)*100+0.5)) / 100
}
