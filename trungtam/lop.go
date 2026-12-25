package trungtam

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// Một đề gán cho nhiều lớp. Mỗi lớp thi vào giờ của mình, nên thêm lớp được cả khi đề đã trộn hay lớp khác đã thi xong:
// đề giữ nguyên, em mới chỉ nhận một trong các mã đề đang có.

// LopThi là một lớp trong danh sách học sinh của kỳ thi.
type LopThi struct {
	Ten   string `json:"ten"`
	SoEm  int    `json:"so_em"`
	SoBai int    `json:"so_bai"` // số em đã có kết quả
}

// LopCu là một lớp giáo viên đã nhập ở kỳ thi khác, lấy lại được mà không phải nhập file.
type LopCu struct {
	Ky    string `json:"ky"`
	TenKy string `json:"ten_ky"`
	Lop   string `json:"lop"`
	SoEm  int    `json:"so_em"`
}

// TrungSBD báo các lớp có số báo danh trùng với em khác trong kỳ thi, để hỏi giáo viên trước khi đổi số.
type TrungSBD struct {
	Lop []string
	SBD string // một số bị trùng, để nêu ví dụ
	Moi string // số đó sẽ đổi thành
}

func (e *TrungSBD) Error() string {
	return fmt.Sprintf("số báo danh của lớp %s trùng với em ở lớp khác, ví dụ %s", strings.Join(e.Lop, ", "), e.SBD)
}

// KhoaLop để so hai cách ghi tên lớp: “6a”, “6 A” và “6A” là một.
func KhoaLop(s string) string { return strings.ToUpper(strings.Join(strings.Fields(s), "")) }

// SoSanhLop xếp 6A, 6B, 10A theo số khối rồi tới chữ.
func SoSanhLop(a, b string) int {
	tach := func(s string) (int, string) {
		s = KhoaLop(s)
		i := strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' })
		if i < 0 {
			i = len(s)
		}
		n, _ := strconv.Atoi(s[:i])
		return n, s[i:]
	}
	x, p := tach(a)
	y, q := tach(b)
	return cmp.Or(cmp.Compare(x, y), strings.Compare(p, q))
}

// sbdTheoLop ghép tên lớp vào số báo danh: lớp 6B, số 000001 thành 6B01.
func sbdTheoLop(lop, sbd string) string {
	var b strings.Builder
	ngan := false
	for _, r := range strings.ToUpper(excel.KhongDau(KhoaLop(lop))) {
		if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			if ngan && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			ngan = false
		} else {
			ngan = true
		}
	}
	dau := b.String()
	if n, err := strconv.Atoi(sbd); err == nil {
		sbd = fmt.Sprintf("%02d", n)
	}
	if dau != "" && dau[len(dau)-1] >= '0' && dau[len(dau)-1] <= '9' {
		dau += "-"
	}
	return dau + sbd
}

func (t *TrungTam) cacLop(id string) ([]LopThi, error) {
	r, err := t.db.Query(`SELECT coalesce(s.lop, ''), count(*), count(q.sbd) FROM thi_sinh s LEFT JOIN ket_qua q ON q.ky=s.ky AND q.sbd=s.sbd WHERE s.ky=? GROUP BY s.lop ORDER BY min(s.rowid)`, id)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	ds := []LopThi{}
	for r.Next() {
		var x LopThi
		if err := r.Scan(&x.Ten, &x.SoEm, &x.SoBai); err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(ds, func(y LopThi) bool { return KhoaLop(y.Ten) == KhoaLop(x.Ten) }); i >= 0 {
			ds[i].SoEm += x.SoEm
			ds[i].SoBai += x.SoBai
			continue
		}
		ds = append(ds, x)
	}
	slices.SortStableFunc(ds, func(a, b LopThi) int { return SoSanhLop(a.Ten, b.Ten) })
	return ds, r.Err()
}

// ThiSinhLop trả về học sinh một lớp của kỳ thi, kèm ảnh.
func (t *TrungTam) ThiSinhLop(id, lop string) ([]ThiSinh, error) {
	ds, err := t.ThiSinh(id, "", true)
	return slices.DeleteFunc(ds, func(s ThiSinh) bool { return KhoaLop(s.Lop) != KhoaLop(lop) }), err
}

// LopTruocDay liệt kê các lớp trong những kỳ thi khác của giáo viên. Lớp nhập nhiều lần thì lấy danh sách mới nhất.
func (t *TrungTam) LopTruocDay(chu, boKy string) ([]LopCu, error) {
	r, err := t.db.Query(`SELECT k.id, k.ten, s.lop, count(*) FROM thi_sinh s JOIN ky_thi k ON k.id=s.ky WHERE k.chu=? AND k.id<>? AND trim(coalesce(s.lop, ''))<>''
		GROUP BY k.id, s.lop ORDER BY k.tao_luc DESC, k.id DESC, min(s.rowid)`, chu, boKy)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	ds := []LopCu{}
	for r.Next() {
		var x LopCu
		if err := r.Scan(&x.Ky, &x.TenKy, &x.Lop, &x.SoEm); err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(ds, func(y LopCu) bool { return KhoaLop(y.Lop) == KhoaLop(x.Lop) }); i >= 0 {
			if ds[i].Ky == x.Ky { // cùng một lớp mà trong file ghi hai kiểu
				ds[i].SoEm += x.SoEm
			}
			continue
		}
		ds = append(ds, x)
	}
	slices.SortStableFunc(ds, func(a, b LopCu) int { return SoSanhLop(a.Lop, b.Lop) })
	return ds, r.Err()
}

// ThemLop gán đề cho thêm một hay nhiều lớp. doiSBD: lớp nào có số báo danh trùng thì ghép tên lớp vào trước số.
func (t *TrungTam) ThemLop(id string, ds []ThiSinh, doiSBD bool) error {
	if len(ds) == 0 {
		return errors.New("lớp này không có học sinh nào")
	}
	ds = slices.Clone(ds)
	thieu := 0
	for i := range ds {
		s := &ds[i]
		s.Lop = strings.TrimSpace(s.Lop)
		if s.Lop == "" {
			thieu++
		}
		if s.Phong == "" {
			s.Phong = "1"
		}
		s.MaRieng = cmp.Or(s.MaRieng, matma.ChuSo(6))
	}
	if thieu > 0 {
		return fmt.Errorf("có %d em chưa ghi lớp. Điền cột Lớp cho đủ rồi nhập lại", thieu)
	}
	return t.doiKy(id, func(tx *sql.Tx) error {
		k, err := t.thongTin(tx, id)
		if err != nil {
			return err
		}
		var truong []string
		if err := cot(tx, &truong, "SELECT ma FROM truong WHERE ky=?", id); err != nil {
			return err
		}
		if len(truong) > 1 {
			return errors.New("danh sách này có nhiều trường nên không gán theo lớp được")
		}
		if len(truong) == 0 {
			x := goi.TaoKhoaTruong()
			if _, err := tx.Exec("INSERT INTO truong (ky, ma, ten, khoa_cong, khoa_rieng) VALUES (?,'TRUONG','Trường tổ chức thi',?,?)", id, x.Cong, x.Rieng); err != nil {
				return err
			}
			truong = []string{"TRUONG"}
			k.DaTron = false
		}
		var sbdCu, lopCu []string
		if err := errors.Join(cot(tx, &sbdCu, "SELECT sbd FROM thi_sinh WHERE ky=?", id), cot(tx, &lopCu, "SELECT DISTINCT coalesce(lop, '') FROM thi_sinh WHERE ky=?", id)); err != nil {
			return err
		}
		lop := map[string]bool{}
		for _, x := range lopCu {
			lop[KhoaLop(x)] = true
		}
		for _, s := range ds {
			if lop[KhoaLop(s.Lop)] {
				return fmt.Errorf("lớp %s đã có trong kỳ thi này. Muốn thay danh sách thì bỏ lớp đó trước", s.Lop)
			}
		}
		if err := tranhTrung(ds, sbdCu, doiSBD); err != nil {
			return err
		}
		var ma []string
		for i := 0; k.DaTron && i < k.SoMaDe; i++ {
			ma = append(ma, strconv.Itoa(k.MaDeDau+i))
		}
		// Chia mã đề như lúc trộn: lần lượt trong từng phòng của từng lớp, điểm bắt đầu ngẫu nhiên.
		r, truoc, viTri := nguonNgauNhien(), "", 0
		for i, s := range ds {
			m := ""
			if len(ma) > 0 {
				if p := KhoaLop(s.Lop) + "\x00" + s.Phong; i == 0 || p != truoc {
					truoc, viTri = p, r.IntN(len(ma))
				}
				m = ma[viTri%len(ma)]
				viTri++
				if s.MaDe != "" {
					if !slices.Contains(ma, s.MaDe) {
						return fmt.Errorf("thí sinh %s được chỉ định mã đề %s, nhưng kỳ thi chỉ có mã %s đến %s", s.SBD, s.MaDe, ma[0], ma[len(ma)-1])
					}
					m = s.MaDe
				}
			}
			if _, err := tx.Exec("INSERT INTO thi_sinh (ky, sbd, ho_ten, ngay_sinh, lop, truong, phong, ma_de_dat, ma_de, ma_rieng, anh) VALUES (?,?,?,?,?,?,?,?,?,?,?)",
				id, s.SBD, s.HoTen, s.NgaySinh, s.Lop, truong[0], s.Phong, s.MaDe, m, s.MaRieng, s.Anh); err != nil {
				return err
			}
			lop[KhoaLop(s.Lop)] = true
		}
		if len(lop) > 1 && !k.CaiDat.TheoLop {
			k.CaiDat.TheoLop = true
			_, err = tx.Exec("UPDATE ky_thi SET cai_dat=? WHERE id=?", ghiCaiDat(k.CaiDat), id)
		}
		return err
	})
}

// tranhTrung kiểm số báo danh của các lớp mới, và khi được phép thì đổi số của cả lớp bị trùng.
func tranhTrung(ds []ThiSinh, cu []string, doi bool) error {
	xet := func() *TrungSBD {
		co, e := map[string]string{}, &TrungSBD{}
		for _, s := range cu {
			co[s] = "\x00" // thuộc danh sách đang có
		}
		for _, s := range ds {
			if l, trung := co[s.SBD]; trung && !slices.ContainsFunc(e.Lop, func(x string) bool { return KhoaLop(x) == KhoaLop(s.Lop) }) {
				if l == KhoaLop(s.Lop) {
					e.Lop = nil
					e.SBD = s.SBD
					return e // trùng ngay trong một lớp: ghép tên lớp cũng không hết trùng
				}
				if e.SBD == "" {
					e.SBD, e.Moi = s.SBD, sbdTheoLop(s.Lop, s.SBD)
				}
				e.Lop = append(e.Lop, s.Lop)
			} else if !trung {
				co[s.SBD] = KhoaLop(s.Lop)
			}
		}
		if e.SBD == "" {
			return nil
		}
		return e
	}
	e := xet()
	if e == nil {
		return nil
	}
	if e.Lop == nil {
		return fmt.Errorf("số báo danh %s bị trùng trong cùng một lớp. Sửa trong danh sách rồi nhập lại", e.SBD)
	}
	if !doi {
		return e
	}
	for i := range ds {
		if slices.ContainsFunc(e.Lop, func(x string) bool { return KhoaLop(x) == KhoaLop(ds[i].Lop) }) {
			ds[i].SBD = sbdTheoLop(ds[i].Lop, ds[i].SBD)
		}
	}
	if e = xet(); e != nil {
		return fmt.Errorf("đổi số báo danh theo lớp vẫn còn trùng, ví dụ %s. Sửa trong danh sách rồi nhập lại", e.SBD)
	}
	return nil
}

func cot(tx *sql.Tx, ra *[]string, q string, a ...any) error {
	r, err := tx.Query(q, a...)
	if err != nil {
		return err
	}
	defer r.Close()
	for r.Next() {
		var s string
		if err := r.Scan(&s); err != nil {
			return err
		}
		*ra = append(*ra, s)
	}
	return r.Err()
}

// BoLop bỏ một lớp chưa thi khỏi kỳ thi. Đề đã trộn thì giữ nguyên cho các lớp còn lại.
func (t *TrungTam) BoLop(id, lop string) error {
	return t.doiKy(id, func(tx *sql.Tx) error {
		var ten []string
		if err := cot(tx, &ten, "SELECT DISTINCT coalesce(lop, '') FROM thi_sinh WHERE ky=?", id); err != nil {
			return err
		}
		con, co := false, false
		for _, x := range ten {
			if KhoaLop(x) != KhoaLop(lop) {
				con = true
				continue
			}
			co = true
			n := 0
			if err := tx.QueryRow("SELECT count(*) FROM ket_qua q JOIN thi_sinh s ON s.ky=q.ky AND s.sbd=q.sbd WHERE s.ky=? AND coalesce(s.lop, '')=?", id, x).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("lớp %s đã thi và có điểm nên không bỏ được", x)
			}
			if _, err := tx.Exec("DELETE FROM thi_sinh WHERE ky=? AND coalesce(lop, '')=?", id, x); err != nil {
				return err
			}
		}
		if !co {
			return errors.New("không có lớp này trong danh sách")
		}
		if !con {
			if _, err := tx.Exec("DELETE FROM truong WHERE ky=?", id); err != nil {
				return err
			}
			_, err := tx.Exec("UPDATE ky_thi SET da_tron=0 WHERE id=?", id)
			return err
		}
		return nil
	})
}

// DatDiem đặt điểm cho các câu vừa đọc, theo đúng thứ tự, trước khi ghi vào đề.
func DatDiem(ds []CauHoi, diem []float64) error {
	if len(diem) != len(ds) {
		return errors.New("số ô điểm không khớp số câu vừa đọc. Đọc lại câu hỏi rồi thử lại")
	}
	for i, x := range diem {
		c := &ds[i]
		switch {
		case x == c.Diem:
		case len(c.TieuChi) > 0:
			return fmt.Errorf("điểm câu %d là tổng điểm các ý chấm, muốn đổi thì sửa điểm từng ý", i+1)
		case x < BuocDiem || x > 100 || !DungBuoc(x):
			return fmt.Errorf("điểm câu %d phải từ 0,25 và tăng theo bước 0,25", i+1)
		default:
			c.Diem = x
		}
	}
	return nil
}
