package maychu

import (
	"cmp"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// Máy giáo viên tổng hợp: theo dõi mọi ca đang diễn ra trên một trang, và gộp điểm nhiều môn vào một bảng.

func (m *MayChu) duongTongHop(x *http.ServeMux) {
	x.Handle("GET /api/gv/theo-doi", m.gv(m.theoDoi))
	x.Handle("GET /api/gv/tong-hop", m.gv(func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) { return m.tongHopDiem(n, r) }))
	x.Handle("GET /api/gv/tong-hop.xlsx", m.gv(m.fileTongHop))
	x.Handle("GET /api/gv/bien-ban", m.gv(m.bienBan))
	x.Handle("GET /api/qt/nhat-ky", m.gv(m.xemNhatKyQT))
}

type caTheoDoi struct {
	ID        string         `json:"id"`
	Ten       string         `json:"ten"`
	Lop       string         `json:"lop,omitempty"` // một đề nhiều lớp: ca này của lớp nào
	GioRieng  bool           `json:"gio_rieng,omitempty"`
	Mon       string         `json:"mon"`
	Ma        string         `json:"ma"`
	Truong    string         `json:"truong"`
	TenTruong string         `json:"ten_truong"`
	ChuTen    string         `json:"chu_ten"`
	TrangThai string         `json:"trang_thai"`
	BatDau    int64          `json:"bat_dau"`
	ThoiLuong int64          `json:"thoi_luong"`
	SoEm      int            `json:"so_em"`
	DaVao     int            `json:"da_vao"`
	DaNop     int            `json:"da_nop"`
	XinDoiMay int            `json:"xin_doi_may"`
	Dem       map[string]int `json:"dem"` // số em theo tình trạng: đang làm, mất kết nối, rời màn hình...
}

type truongTheoDoi struct {
	ID    string `json:"id"`
	Ten   string `json:"ten"`
	CaCho int    `json:"ca_cho"`
	CaThi int    `json:"ca_thi"`
	Em    int    `json:"em"`
	DaVao int    `json:"da_vao"`
	DaNop int    `json:"da_nop"`
	Mat   int    `json:"mat_ket_noi"`
	Roi   int    `json:"roi_man_hinh"`
}

// theoDoi trả về các ca chưa xong mà người này được trông coi, kèm số liệu gộp theo trường và những việc đang chờ duyệt.
func (m *MayChu) theoDoi(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	ch := m.CauHinh()
	ten := map[string]string{}
	for i := range ch.TaiKhoan {
		ten[ch.TaiKhoan[i].ID] = ch.TaiKhoan[i].Ten
	}
	cas, theo := []caTheoDoi{}, map[string]*truongTheoDoi{}
	for _, x := range m.cacCa(func(_ string, t TheCa) bool { return t.Cat == nil && ch.dieuHanh(n, t) }) {
		if x.TrangThai == truong.DaCham {
			continue
		}
		c := caTheoDoi{ID: x.Ky, Ten: x.Ten, Lop: x.tenLop(), GioRieng: x.GioRieng, Mon: x.Mon, Ma: x.Ma, Truong: x.Truong, TenTruong: x.TenTruong, ChuTen: ten[x.Chu], TrangThai: x.TrangThai, BatDau: x.BatDau, ThoiLuong: x.ThoiLuong,
			SoEm: x.SoEm, DaVao: x.DaVao, DaNop: x.DaNop, XinDoiMay: x.xinDoiMay, Dem: map[string]int{}}
		for _, p := range x.phong {
			for k, v := range p.Dem {
				c.Dem[k] += v
			}
		}
		cas = append(cas, c)
		t := theo[x.Truong]
		if t == nil {
			t = &truongTheoDoi{ID: x.Truong, Ten: x.TenTruong}
			theo[x.Truong] = t
		}
		switch x.TrangThai {
		case truong.Cho:
			t.CaCho++
		case truong.DangThi:
			t.CaThi++
		}
		t.Em += c.SoEm
		t.DaVao += c.DaVao
		t.DaNop += c.DaNop
		t.Mat += c.Dem["mat_ket_noi"]
		t.Roi += c.Dem["roi_man_hinh"]
	}
	slices.SortFunc(cas, func(a, b caTheoDoi) int {
		return cmp.Or(uuTien[a.TrangThai]-uuTien[b.TrangThai], strings.Compare(a.TenTruong, b.TenTruong), strings.Compare(a.Ten, b.Ten), strings.Compare(a.Lop, b.Lop), strings.Compare(a.ID, b.ID))
	})
	trs := []*truongTheoDoi{}
	for _, t := range theo {
		trs = append(trs, t)
	}
	slices.SortFunc(trs, func(a, b *truongTheoDoi) int { return cmp.Or(b.CaThi-a.CaThi, strings.Compare(a.Ten, b.Ten)) })
	return map[string]any{"ca": cas, "truong": trs, "cho": ch.viecCho(n), "gio": m.gio()}, nil
}

// viecCho đếm những việc đang chờ người này quyết định.
func (ch *CauHinh) viecCho(n nguoiDung) map[string]int {
	k := map[string]int{"truong": 0, "tai_khoan": 0, "ca": 0}
	if n.Vai == GiaoVien {
		return k
	}
	if n.QuanTri() {
		for i := range ch.Truong {
			if ch.Truong[i].TrangThai == ChoDuyet {
				k["truong"]++
			}
		}
	}
	for i := range ch.TaiKhoan {
		if t := &ch.TaiKhoan[i]; t.TrangThai == ChoDuyet && n.quanLyTruong(t.Truong) {
			k["tai_khoan"]++
		}
	}
	for _, p := range ch.Duyet {
		if p.TrangThai == dangChoDuyet && n.quanLyTruong(p.Truong) {
			k["ca"]++
		}
	}
	return k
}

// ---- Tổng hợp điểm nhiều ca ----

type caTongHop struct {
	ID        string `json:"id"`
	Ten       string `json:"ten"`
	Mon       string `json:"mon"`
	TenTruong string `json:"ten_truong"`
}

type emTongHop struct {
	SBD       string     `json:"sbd"`
	HoTen     string     `json:"ho_ten"`
	NgaySinh  string     `json:"ngay_sinh"`
	Lop       string     `json:"lop"`
	TenTruong string     `json:"ten_truong"`
	Diem      []*float64 `json:"diem"` // null: không có tên trong ca đó
	Vang      []bool     `json:"vang"`
	Tong      float64    `json:"tong"`
	SoBai     int        `json:"so_bai"`
}

type lopTongHop struct {
	Lop       string     `json:"lop"`
	TenTruong string     `json:"ten_truong"`
	SoEm      int        `json:"so_em"`
	TB        []*float64 `json:"tb"`
}

type bangTongHop struct {
	Ca  []caTongHop   `json:"ca"`
	Em  []*emTongHop  `json:"em"`
	Lop []*lopTongHop `json:"lop"`
}

func tron2(x float64) float64 { return math.Round(x*100) / 100 }

func (m *MayChu) tongHopDiem(n nguoiDung, r *http.Request) (*bangTongHop, error) {
	kys := slices.DeleteFunc(strings.Split(r.URL.Query().Get("ca"), ","), func(s string) bool { return s == "" })
	if len(kys) == 0 || len(kys) > 60 {
		return nil, loi(400, "Chọn từ 1 đến 60 kỳ thi đã chấm.")
	}
	b := &bangTongHop{Ca: []caTongHop{}, Em: []*emTongHop{}, Lop: []*lopTongHop{}}
	ch := m.CauHinh()
	em := map[string]*emTongHop{}
	cotLop := map[string]int{} // một đề nhiều lớp: mọi lớp chung một cột điểm
	for _, ky := range kys {
		c, t, err := m.caCuaToi(n, ky)
		if err != nil {
			return nil, err
		}
		tt := c.ThongTin()
		if s, _ := c.TrangThai(); s != truong.DaCham {
			return nil, loi(400, "Kỳ thi “"+tt.Ten+"” chưa chấm bài.")
		}
		tenTruong := ch.tenTruongCua(t, tt.TenTruong)
		i, co := cotLop[tt.KyThi]
		if !co || len(t.CacLop) == 0 {
			i = len(b.Ca)
			b.Ca = append(b.Ca, caTongHop{ky, tt.Ten, tt.Mon, tenTruong})
			if len(t.CacLop) > 0 {
				cotLop[tt.KyThi] = i
			}
		}
		for _, d := range c.DanhSach("") {
			// Cùng trường, cùng số báo danh và cùng tên thì là một em. Trùng số mà khác tên thì để riêng.
			k := tenTruong + "\x00" + d.SBD + "\x00" + soTen(d.HoTen)
			e := em[k]
			if e == nil {
				e = &emTongHop{SBD: d.SBD, HoTen: d.HoTen, NgaySinh: d.NgaySinh, Lop: d.Lop, TenTruong: tenTruong, Diem: make([]*float64, len(kys)), Vang: make([]bool, len(kys))}
				em[k] = e
				b.Em = append(b.Em, e)
			}
			if d.TrangThai == "vang" {
				e.Vang[i] = true
				continue
			}
			x := d.Diem
			e.Diem[i] = &x
			e.Tong = tron2(e.Tong + x)
			e.SoBai++
		}
	}
	for _, e := range b.Em {
		e.Diem, e.Vang = e.Diem[:len(b.Ca)], e.Vang[:len(b.Ca)]
	}
	slices.SortStableFunc(b.Em, func(a, c *emTongHop) int {
		return cmp.Or(strings.Compare(a.TenTruong, c.TenTruong), strings.Compare(a.Lop, c.Lop), strings.Compare(a.SBD, c.SBD))
	})
	tong := map[string][]float64{}
	dem := map[string][]int{}
	lop := map[string]*lopTongHop{}
	for _, e := range b.Em {
		k := e.TenTruong + "\x00" + e.Lop
		l := lop[k]
		if l == nil {
			l = &lopTongHop{Lop: e.Lop, TenTruong: e.TenTruong, TB: make([]*float64, len(b.Ca))}
			lop[k], tong[k], dem[k] = l, make([]float64, len(b.Ca)), make([]int, len(b.Ca))
			b.Lop = append(b.Lop, l)
		}
		l.SoEm++
		for i, d := range e.Diem {
			if d != nil {
				tong[k][i] += *d
				dem[k][i]++
			}
		}
	}
	for k, l := range lop {
		for i := range l.TB {
			if dem[k][i] > 0 {
				x := tron2(tong[k][i] / float64(dem[k][i]))
				l.TB[i] = &x
			}
		}
	}
	return b, nil
}

func (m *MayChu) fileTongHop(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	b, err := m.tongHopDiem(n, r)
	if err != nil {
		return nil, err
	}
	nhieuTruong := false
	for _, c := range b.Ca {
		nhieuTruong = nhieuTruong || c.TenTruong != b.Ca[0].TenTruong
	}
	ten := b.Ca[0].Ten // các môn của một đợt thi thường cùng tên; khác tên thì để trống cho người dùng tự ghi
	for _, c := range b.Ca {
		if c.Ten != ten {
			ten = ""
		}
	}
	dau := []string{TieuDeBienBan(ten)}
	if !nhieuTruong {
		dau = append(dau, b.Ca[0].TenTruong)
	}
	bd := excel.Trang{Ten: "Tổng hợp", Dau: dau, TieuDe: []string{"SBD", "Họ và tên", "Ngày sinh", "Lớp", "Trường"}, Rong: []float64{12, 28, 13, 8, 28}}
	lp := excel.Trang{Ten: "Theo lớp", TieuDe: []string{"Lớp", "Trường", "Số em"}, Rong: []float64{10, 28, 9}}
	for i, c := range b.Ca {
		ten := c.Mon
		if ten == "" || slices.ContainsFunc(b.Ca, func(x caTongHop) bool { return x.Mon == c.Mon && x.ID != c.ID }) {
			ten = fmt.Sprintf("%s: %s", c.Mon, c.Ten)
			if nhieuTruong {
				ten = fmt.Sprintf("%s: %s, %s", c.Mon, c.Ten, b.Ca[i].TenTruong)
			}
		}
		bd.TieuDe, bd.Rong = append(bd.TieuDe, ten), append(bd.Rong, 14)
		lp.TieuDe, lp.Rong = append(lp.TieuDe, ten), append(lp.Rong, 14)
	}
	bd.TieuDe, bd.Rong = append(bd.TieuDe, "Tổng điểm", "Số bài đã thi"), append(bd.Rong, 11, 14)
	for _, e := range b.Em {
		h := []any{e.SBD, e.HoTen, e.NgaySinh, e.Lop, e.TenTruong}
		for i, d := range e.Diem {
			switch {
			case d != nil:
				h = append(h, *d)
			case e.Vang[i]:
				h = append(h, "Vắng")
			default:
				h = append(h, "")
			}
		}
		bd.Hang = append(bd.Hang, append(h, e.Tong, e.SoBai))
	}
	for _, l := range b.Lop {
		h := []any{l.Lop, l.TenTruong, l.SoEm}
		for _, x := range l.TB {
			if x != nil {
				h = append(h, *x)
			} else {
				h = append(h, "")
			}
		}
		lp.Hang = append(lp.Hang, h)
	}
	return tepTra{"TongHopDiem.xlsx", loaiXLSX, excel.Viet(bd, lp)}, nil
}
