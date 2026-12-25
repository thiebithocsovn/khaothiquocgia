package maychu

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/may"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// Ca thi kết thúc thì máy chủ tự lưu thành một thư mục trong thư mục dữ liệu, xếp theo năm, tháng, ngày, giờ và lớp:
//
//	luu-tru/Năm 2026/Tháng 12/Ngày 24/07h30 - Lớp 6A - Kiểm tra giữa kỳ/
//	    Thông tin ca thi.txt, Kết quả.xlsx, Đáp án.xlsx, Bài thực hành/…, ca/<mã ca>.db
//
// Chấm thêm, chấm lại hay nhận bài gửi muộn thì chính thư mục đó được cập nhật. Vòng lưu so số lần ghi của ca với lần
// lưu trước, nên không phải nhớ gọi ở từng chỗ làm thay đổi điểm. Xóa ca trong chương trình không đụng tới thư mục này.

const (
	goLuuTru     = "luu-tru"
	choYenLuu    = 2 * time.Second // ca không thay đổi gì trong chừng này mới lưu, để chấm liền tay thì chỉ lưu một lần
	cachLuu      = 8 * time.Second // hai lần lưu cùng một ca cách nhau ít nhất chừng này
	vuaThiXong   = 10 * time.Minute
	choThuLai    = time.Minute // lưu hỏng thì thử lại sau chừng này
	chepRieng    = 20 << 20    // tệp thực hành nhỏ hơn mức này được chép riêng, lớn hơn thì dùng chung nội dung với bản gốc
	chuaDiaLuu   = 1 << 30     // luôn chừa lại ổ đĩa cho bài thi
	tepKetQua    = "Kết quả.xlsx"
	tepDapAn     = "Đáp án.xlsx"
	tepThongTin  = "Thông tin kỳ thi.txt"
	thuMucTHNop  = "Bài thực hành"
	soLopGhiTen  = 4
	daiTenCa     = 50
	daiTenEm     = 45
	daiTenTepNop = 60
)

var moThuMuc = may.MoThuMuc // đổi được khi kiểm thử

// dangLuu là tình trạng lưu của một ca, chỉ nằm trong bộ nhớ.
type dangLuu struct {
	rev int64
	tu  time.Time // từ lúc này ca không đổi nữa
	sau time.Time // chưa lưu trước lúc này
	loi string
}

// sachTen bỏ những ký tự Windows không cho đặt tên thư mục và cắt bớt cho đường dẫn khỏi quá dài.
func sachTen(s string, dai int) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '/' || r == '\\':
			return '-'
		case r < 32 || strings.ContainsRune(`<>:"|?*`, r):
			return ' '
		}
		return r
	}, s)
	s = strings.Trim(gonChu(strings.ReplaceAll(s, " -", " - ")), " .-")
	if r := []rune(s); len(r) > dai {
		s = strings.TrimRight(string(r[:dai]), " .-")
	}
	return s
}

// chuLop là chữ ghi các lớp của ca trong tên thư mục.
func chuLop(lop []string) string {
	var ds []string
	for _, l := range lop {
		if l = sachTen(l, 20); l != "" {
			ds = append(ds, l)
		}
	}
	if len(ds) == 0 {
		return ""
	}
	them := ""
	if n := len(ds) - soLopGhiTen; n > 0 {
		ds, them = ds[:soLopGhiTen], fmt.Sprintf(" và %d lớp nữa", n)
	}
	return "Lớp " + strings.Join(ds, ", ") + them
}

// duongLuuTru là chỗ của một ca bắt đầu lúc luc, tính từ thư mục luu-tru. tenTruong chỉ có khi nhiều trường dùng chung máy chủ.
func duongLuuTru(luc time.Time, tenTruong string, lop []string, ten string) string {
	p := []string{}
	if tenTruong != "" {
		s := sachTen(tenTruong, daiTenCa)
		if s == "" {
			s = "Trường"
		}
		p = append(p, s)
	}
	t := []string{fmt.Sprintf("%02dh%02d", luc.Hour(), luc.Minute())}
	for _, s := range []string{chuLop(lop), sachTen(ten, daiTenCa)} {
		if s != "" {
			t = append(t, s)
		}
	}
	return filepath.Join(append(p, fmt.Sprintf("Năm %d", luc.Year()), fmt.Sprintf("Tháng %02d", luc.Month()), fmt.Sprintf("Ngày %02d", luc.Day()), strings.Join(t, " - "))...)
}

// lopCuaCa là các lớp có học sinh trong ca.
func lopCuaCa(c *truong.Ca, t TheCa) []string {
	if strings.Join(t.CacLop, "") != "" {
		return t.CacLop
	}
	var ds []string
	for _, s := range c.Phieu() {
		if s.Lop != "" && !coLop(ds, s.Lop) {
			ds = append(ds, s.Lop)
		}
	}
	slices.SortFunc(ds, trungtam.SoSanhLop)
	return ds
}

// vongLuuTru chạy riêng một luồng, vì chép bài thực hành có khi lâu và không được làm chậm việc tự thu bài.
func (m *MayChu) vongLuuTru() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-m.nc.Done():
			return
		case <-t.C:
			m.luuTruCacCa()
		}
	}
}

func daThiXong(c *truong.Ca) bool {
	tt, _ := c.TrangThai()
	return tt == truong.KetThuc || tt == truong.DaCham
}

func (m *MayChu) luuTruCacCa() {
	if m.nhanBai() != nil { // máy dự phòng và máy đã bị thay thế không tự lưu
		return
	}
	m.mu.RLock()
	ch, cas := m.ch, maps.Clone(m.ca)
	m.mu.RUnlock()
	for ky, c := range cas {
		if m.nc.Err() != nil {
			return
		}
		t, co := ch.Ca[ky]
		if !co || !daThiXong(c) {
			continue
		}
		if rev := c.Rev(); rev != t.LuuRev && m.denLuotLuu(ky, rev) {
			m.luuTruCa(ky, c)
		}
	}
}

// denLuotLuu cho biết ca đã yên đủ lâu và đã tới giờ được lưu chưa.
func (m *MayChu) denLuotLuu(ky string, rev int64) bool {
	m.khoLuu.Lock()
	defer m.khoLuu.Unlock()
	v, luc := m.dangLuu[ky], time.Now()
	if v == nil {
		v = &dangLuu{}
		m.dangLuu[ky] = v
	}
	if v.rev != rev || v.tu.IsZero() {
		v.rev, v.tu = rev, luc
		return false
	}
	return luc.Sub(v.tu) >= choYenLuu && !luc.Before(v.sau)
}

// luuTruCa lưu một ca ngay bây giờ. Hỏng thì ghi lại lỗi cho giáo viên biết và để vòng lưu thử lại, không chặn việc gì khác.
func (m *MayChu) luuTruCa(ky string, c *truong.Ca) error {
	m.motLuu.Lock()
	defer m.motLuu.Unlock()
	dau, rev := time.Now(), c.Rev()
	err := m.ghiLuuTru(ky, c)
	if err == nil {
		err = m.suaLuuTru(ky, func(t *TheCa) { t.LuuRev, t.LuuLuc = rev, m.gio() })
	}
	m.khoLuu.Lock()
	defer m.khoLuu.Unlock()
	v := m.dangLuu[ky]
	if v == nil {
		v = &dangLuu{}
		m.dangLuu[ky] = v
	}
	if err == nil {
		v.loi, v.sau = "", time.Now().Add(max(cachLuu, 10*time.Since(dau)))
		return nil
	}
	if s := loiLuuTru(err); s != v.loi {
		log.Printf("Chưa lưu được kỳ thi %s ra thư mục: %v", ky, err)
		v.loi = s
	}
	v.sau = time.Now().Add(choThuLai)
	return err
}

// luuTruTruocKhiXoa lưu nốt ca vừa thi xong mà chưa tới lượt lưu. Không lưu được thì vẫn cho xóa.
func (m *MayChu) luuTruTruocKhiXoa(ky string) {
	m.mu.RLock()
	c, t := m.ca[ky], m.ch.Ca[ky]
	m.mu.RUnlock()
	if c == nil || !daThiXong(c) || c.Rev() == t.LuuRev {
		return
	}
	if t.LuuTru != "" || m.gio()-c.LucKetThuc() < vuaThiXong.Milliseconds() {
		m.luuTruCa(ky, c)
	}
}

type tepDangMo struct {
	ten string
	loi error
}

func (e tepDangMo) Error() string { return e.ten + ": " + e.loi.Error() }
func (e tepDangMo) Unwrap() error { return e.loi }

var errGanDayDia = errors.New("ổ đĩa máy chủ gần đầy")

func loiLuuTru(err error) string {
	var t tepDangMo
	switch {
	case errors.Is(err, errGanDayDia), errors.Is(err, syscall.ENOSPC):
		return "Ổ đĩa máy chủ gần đầy. Dọn bớt ổ đĩa, máy chủ sẽ tự lưu tiếp."
	case errors.As(err, &t):
		return "Chưa ghi được “" + t.ten + "”, thường do tệp đang mở trong Excel. Đóng tệp đó lại, máy chủ sẽ tự ghi tiếp."
	}
	return "Máy chủ chưa ghi được thư mục lưu trữ và sẽ tự thử lại. Lỗi: " + err.Error()
}

// suaLuuTru sửa thẻ của ca rồi ghi cấu hình. Ca vừa bị xóa thì thôi.
func (m *MayChu) suaLuuTru(ky string, f func(*TheCa)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, co := m.ch.Ca[ky]
	if !co {
		return nil
	}
	f(&t)
	m.datTheCa(ky, t)
	return m.luuCH()
}

// thuMucLuuTru trả về thư mục của ca, chọn mới ở lần lưu đầu. Hai ca trùng giờ, lớp và tên thì ca sau thêm số.
func (m *MayChu) thuMucLuuTru(ky string, c *truong.Ca) (string, error) {
	ch := m.CauHinh()
	t := ch.Ca[ky]
	if t.LuuTru != "" {
		return m.tep(t.LuuTru), nil
	}
	tt := c.ThongTin()
	tenTruong := ""
	if ch.NhieuTruong || len(ch.Truong) > 1 {
		tenTruong = ch.tenTruongCua(t, tt.TenTruong)
	}
	_, bd := c.TrangThai()
	goc := filepath.Join(goLuuTru, duongLuuTru(time.UnixMilli(bd).Local(), tenTruong, lopCuaCa(c, t), tt.Ten))
	d := goc
	for i := 2; ; i++ {
		_, err := os.Stat(m.tep(d))
		if errors.Is(err, fs.ErrNotExist) || err == nil && coTep(filepath.Join(m.tep(d), "ca", ky+".db")) {
			break
		}
		if err != nil {
			return "", err
		}
		d = fmt.Sprintf("%s (%d)", goc, i)
	}
	if err := os.MkdirAll(m.tep(d), 0o700); err != nil {
		return "", err
	}
	return m.tep(d), m.suaLuuTru(ky, func(t *TheCa) { t.LuuTru = d })
}

func (m *MayChu) ghiLuuTru(ky string, c *truong.Ca) error {
	d, err := m.thuMucLuuTru(ky, c)
	if err != nil {
		return err
	}
	ch, tt := m.CauHinh(), c.ThongTin()
	the := ch.Ca[ky]
	db := filepath.Join(d, "ca", ky+".db")
	if err := c.LuuCSDL(db); err != nil {
		return err
	}
	var hong []error
	ghi := func(ten string, b []byte) {
		if err := luuFile(filepath.Join(d, ten), b); err != nil {
			os.Remove(filepath.Join(d, ten+".tam"))
			hong = append(hong, tepDangMo{ten, err})
		}
	}
	tep, err := c.CacTepNop()
	if err != nil {
		return err
	}
	lop := lopCuaCa(c, the)
	ghi(tepKetQua, excel.Viet(m.trangLuuTru(c, the, lop, tep)...))
	if s, _ := c.TrangThai(); s == truong.DaCham {
		if b := m.dapAnCua(tt.KyThi); b != nil {
			ghi(tepDapAn, b)
		}
	}
	ghi(tepThongTin, m.chuLuuTru(c, the, lop, len(tep)))
	os.Remove(filepath.Join(d, "Thông tin ca thi.txt")) // tên file của bản 3.20.0 về trước
	return errors.Join(append(hong, m.luuBaiThucHanh(c, d, db, lop, tep))...)
}

// dapAnCua là bảng đáp án khi đề soạn ngay trên máy này.
func (m *MayChu) dapAnCua(id string) []byte {
	m.mu.RLock()
	tt := m.tt
	m.mu.RUnlock()
	if tt == nil {
		return nil
	}
	b, err := tt.XuatDapAn(id)
	if err != nil {
		return nil
	}
	return b
}

// luuBaiThucHanh chép các tệp học sinh nộp: một bản có tên dễ đọc cho giáo viên, một bản đúng chỗ để nhập lại được.
func (m *MayChu) luuBaiThucHanh(c *truong.Ca, d, db string, lop []string, tep []truong.TepCuaEm) error {
	if len(tep) == 0 {
		return nil
	}
	can := int64(chuaDiaLuu)
	for _, t := range tep {
		if t.Co <= chepRieng {
			can += int64(t.Co)
		}
	}
	con, err := conTrong(m.thuMuc)
	if err == nil && con < can {
		return errGanDayDia
	}
	em := map[string]ThiSinh{}
	for _, s := range c.Phieu() {
		em[s.SBD] = s
	}
	co := map[string]int{}
	for _, t := range tep {
		if m.nc.Err() != nil {
			return m.nc.Err()
		}
		if err := c.LuuTepGoc(t, db); err != nil {
			return err
		}
		p := filepath.Join(d, thuMucTHNop)
		if len(lop) > 1 {
			l := sachTen(em[t.SBD].Lop, 20)
			if l == "" {
				l = "Chưa ghi lớp"
			}
			p = filepath.Join(p, l)
		}
		p = filepath.Join(p, sachTen(t.SBD+" "+em[t.SBD].HoTen, daiTenEm))
		duoi := filepath.Ext(t.Ten)
		if len([]rune(duoi)) > 12 {
			duoi = ""
		}
		ten := fmt.Sprintf("Câu %d - %s", t.Cau, sachTen(strings.TrimSuffix(t.Ten, duoi), daiTenTepNop))
		khoa := strings.ToLower(filepath.Join(p, ten+duoi))
		if co[khoa]++; co[khoa] > 1 {
			ten += fmt.Sprintf(" (%d)", co[khoa])
		}
		if err := c.LuuTep(t, filepath.Join(p, ten+duoi), t.Co > chepRieng); err != nil {
			return err
		}
	}
	return nil
}

// trangLuuTru là các trang của “Kết quả.xlsx”: bảng điểm chung, từng lớp nếu ca có nhiều lớp, và bài làm từng câu.
func (m *MayChu) trangLuuTru(c *truong.Ca, the TheCa, lop []string, tep []truong.TepCuaEm) []excel.Trang {
	chung := m.trangBangDiem(c, the)
	ds := []excel.Trang{chung}
	if len(lop) > 1 {
		daCo := map[string]bool{"bảng điểm": true, "bài làm": true}
		for _, l := range lop {
			t := chung
			t.Ten = tenTrang("Lớp "+l, daCo)
			t.Dau = append(slices.Clone(chung.Dau), "Lớp "+l)
			t.Hang = nil
			for _, h := range chung.Hang {
				if x, _ := h[3].(string); coLop([]string{l}, x) {
					t.Hang = append(t.Hang, h)
				}
			}
			ds = append(ds, t)
		}
	}
	return append(ds, trangBaiLam(c, chung.Dau, tep))
}

// tenTrang đặt tên trang Excel hợp lệ và không trùng.
func tenTrang(s string, daCo map[string]bool) string {
	s = strings.Trim(strings.NewReplacer("[", "(", "]", ")", "'", "’").Replace(sachTen(s, 26)), " ")
	t := s
	for i := 2; daCo[strings.ToLower(t)]; i++ {
		t = fmt.Sprintf("%s (%d)", s, i)
	}
	daCo[strings.ToLower(t)] = true
	return t
}

func trangBaiLam(c *truong.Ca, dau []string, tep []truong.TepCuaEm) excel.Trang {
	k := c.KetQua()
	nop := map[string]map[int][]string{}
	nhieu := 0
	for _, t := range tep {
		if nop[t.SBD] == nil {
			nop[t.SBD] = map[int][]string{}
		}
		nop[t.SBD][t.Cau] = append(nop[t.SBD][t.Cau], t.Ten)
		nhieu = max(nhieu, t.Cau)
	}
	for _, b := range k.Bai {
		for so := range b.TraLoi {
			nhieu = max(nhieu, so)
		}
	}
	nhieu = max(nhieu, c.SoCau())
	tr := excel.Trang{Ten: "Bài làm", Dau: append(slices.Clone(dau), "Số câu tính theo mã đề của từng em."), TieuDe: []string{"SBD", "Họ và tên", "Lớp", "Mã đề"}, Rong: []float64{12, 28, 8, 9}}
	for i := range nhieu {
		tr.TieuDe, tr.Rong = append(tr.TieuDe, "Câu "+strconv.Itoa(i+1)), append(tr.Rong, 11)
	}
	em := map[string]ThiSinh{}
	for _, s := range c.Phieu() {
		em[s.SBD] = s
	}
	for _, b := range k.Bai {
		h := []any{b.SBD, em[b.SBD].HoTen, em[b.SBD].Lop, b.MaDe}
		for so := 1; so <= nhieu; so++ {
			chu := b.TraLoi[so]
			if t := nop[b.SBD][so]; len(t) > 0 && !strings.Contains(chu, t[0]) {
				chu = strings.TrimSpace(chu + "\n" + strings.Join(t, "\n"))
			}
			h = append(h, chu)
		}
		tr.Hang = append(tr.Hang, h)
	}
	return tr
}

// chuLuuTru là tệp chữ để mở thư mục ra là biết ca nào, và biết cách xem lại trong chương trình.
func (m *MayChu) chuLuuTru(c *truong.Ca, the TheCa, lop []string, soTep int) []byte {
	tt := c.ThongTin()
	ch := m.CauHinh()
	s, bd := c.TrangThai()
	gio := func(ms int64) string { return time.UnixMilli(ms).Local().Format("15:04 ngày 02/01/2006") }
	h := c.TongHop()
	vang, cho := 0, 0
	for _, d := range c.DanhSach("") {
		if d.TrangThai == "vang" {
			vang++
		} else if d.ChoCham > 0 {
			cho++
		}
	}
	cham := "Chưa chấm"
	if s == truong.DaCham {
		if cham = "Đã chấm xong"; cho > 0 {
			cham = fmt.Sprintf("Đã chấm phần máy, còn %d em có câu chờ giáo viên chấm", cho)
		}
	}
	chuLop := strings.Join(lop, ", ")
	if chuLop == "" {
		chuLop = "Không ghi"
	}
	d := []string{
		"CA THI: " + tt.Ten,
		"Môn: " + tt.Mon,
		"Trường: " + ch.tenTruongCua(the, tt.TenTruong),
		"Lớp: " + chuLop,
		"Bắt đầu: " + gio(bd),
		"Kết thúc: " + gio(c.LucKetThuc()),
		fmt.Sprintf("Thời gian làm bài: %d phút", tt.ThoiLuong/60),
		fmt.Sprintf("Số học sinh: %d", h.SoEm),
		fmt.Sprintf("Đã nộp: %d", h.DaNop),
		fmt.Sprintf("Vắng: %d", vang),
		fmt.Sprintf("Tệp thực hành: %d", soTep),
		"Chấm bài: " + cham,
		"",
		"Thư mục này do Khảo Thí Số EDU tự lưu khi kỳ thi kết thúc và tự cập nhật khi chấm thêm.",
		"Muốn xem lại trong chương trình sau khi đã xóa kỳ thi hoặc trên máy khác: đăng nhập quản trị, vào mục Máy chủ,",
		"phần Dữ liệu cũ, bấm “Chọn thư mục khác” rồi chọn chính thư mục này. Đừng đổi tên thư mục “kỳ thi” bên trong.",
		"",
	}
	return []byte("\ufeff" + strings.Join(d, "\r\n"))
}

// ttLuuTru là phần báo chỗ lưu cho trang kết quả. Người dùng đã dọn thư mục đi thì không báo nữa.
func (m *MayChu) ttLuuTru(n nguoiDung, ky string, c *truong.Ca, t TheCa, r *http.Request) any {
	if !daThiXong(c) {
		return nil
	}
	k := map[string]any{}
	if t.LuuTru != "" && coTep(m.tep(t.LuuTru)) {
		k["duong"], k["luc"], k["mo"] = t.LuuTru, t.LuuLuc, taiCho(r)
		k["hien"] = filepath.Join(filepath.Base(m.thuMuc), t.LuuTru)
		if n.QuanTri() && taiCho(r) { // như thu_muc ở /api/toi
			k["hien"] = m.tep(t.LuuTru)
		}
	}
	m.khoLuu.Lock()
	if v := m.dangLuu[ky]; v != nil && v.loi != "" {
		k["loi"] = v.loi
	}
	m.khoLuu.Unlock()
	if len(k) == 0 {
		return nil
	}
	return k
}

// moThuMucCa mở thư mục đã lưu trên màn hình máy chủ, nên chỉ nhận lệnh bấm ngay tại máy đó.
func (m *MayChu) moThuMucCa(_ nguoiDung, _ string, _ *truong.Ca, t TheCa, _ http.ResponseWriter, r *http.Request) (any, error) {
	if !taiCho(r) {
		return nil, loi(403, "Thư mục nằm trên máy chủ, chỉ mở được khi ngồi tại máy chủ.")
	}
	d := m.tep(t.LuuTru)
	if t.LuuTru == "" || !coTep(d) {
		return nil, loi(404, "Không còn thư mục lưu của kỳ thi này.")
	}
	if err := moThuMuc(d); err != nil {
		return nil, loi(500, "Windows chưa mở được thư mục. Hãy tự mở theo đường dẫn đang hiện.")
	}
	return nil, nil
}

// quenLuuTru để máy vừa tiếp quản lưu lại các ca đã xong, vì thư mục cũ nằm trên máy hỏng. Cần giữ m.mu.
func (m *MayChu) quenLuuTru() {
	for ky, t := range m.ch.Ca {
		if t.LuuTru != "" {
			t.LuuTru, t.LuuRev, t.LuuLuc = "", 0, 0
			m.datTheCa(ky, t)
		}
	}
}
