package maychu

import (
	"cmp"
	"net/http"
	"slices"
	"strings"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// Biên bản tổng hợp kết quả kỳ thi, in khổ A4 để ký và lưu hồ sơ. Số liệu lấy thẳng từ bài đã chấm, giống bảng điểm trên màn hình.

type emBienBan struct {
	SBD      string  `json:"sbd"`
	HoTen    string  `json:"ho_ten"`
	NgaySinh string  `json:"ngay_sinh"`
	Lop      string  `json:"lop"`
	MaDe     string  `json:"ma_de"`
	Diem     float64 `json:"diem"`
	Vang     bool    `json:"vang,omitempty"`
	ChoCham  int     `json:"cho_cham,omitempty"`
}

type banKetQua struct {
	Ky        string      `json:"ky"`
	KyThi     string      `json:"ky_thi"` // một đề nhiều lớp: các lớp cùng mã này thì gộp được vào một biên bản
	Truong    string      `json:"truong"`
	Ten       string      `json:"ten"`
	TieuDe    string      `json:"tieu_de"`
	Mon       string      `json:"mon"`
	BatDau    int64       `json:"bat_dau"`
	ThoiLuong int64       `json:"thoi_luong"`
	GiamThi   string      `json:"giam_thi"`
	Thang10   bool        `json:"thang_10"`
	Em        []emBienBan `json:"em"`
}

func (m *MayChu) bienBan(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	kys := slices.DeleteFunc(strings.Split(r.URL.Query().Get("ca"), ","), func(s string) bool { return s == "" })
	if len(kys) == 0 || len(kys) > 60 {
		return nil, loi(400, "Chọn từ 1 đến 60 kỳ thi đã chấm.")
	}
	ch, ds := m.CauHinh(), []banKetQua{}
	for _, ky := range kys {
		c, t, err := m.caCuaToi(n, ky)
		if err != nil {
			return nil, err
		}
		tt := c.ThongTin()
		tang, bd := c.TrangThai()
		if tang != truong.DaCham {
			return nil, loi(400, "Kỳ thi “"+tt.Ten+"” chưa chấm bài. Chấm xong mới in được biên bản.")
		}
		p := tt.CaiDat.Phieu
		b := banKetQua{Ky: ky, KyThi: tt.KyThi, Truong: cmp.Or(p.Truong, ch.tenTruongCua(t, cmp.Or(ch.TrangChu.TenTruong, tt.TenTruong))), Ten: tt.Ten, TieuDe: TieuDeBienBan(tt.Ten), Mon: tt.Mon,
			BatDau: bd, ThoiLuong: tt.ThoiLuong, GiamThi: p.GiamThi, Thang10: tt.CaiDat.Thang10, Em: []emBienBan{}}
		for _, d := range c.DanhSach("") {
			b.Em = append(b.Em, emBienBan{SBD: d.SBD, HoTen: d.HoTen, NgaySinh: d.NgaySinh, Lop: d.Lop, MaDe: d.MaDe, Diem: d.Diem, Vang: d.TrangThai == "vang", ChoCham: d.ChoCham})
		}
		ds = append(ds, b)
	}
	return ds, nil
}
