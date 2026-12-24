package truong

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Chuẩn hóa một lần khi nạp ca. Giám thị có thể gõ tên không dấu.
func khoaTim(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		if r == 'đ' {
			return 'd'
		}
		return r
	}, norm.NFD.String(strings.ToLower(strings.Join(strings.Fields(s), " "))))
}

const SoTheMoiTrang = 48

type TrangPhong struct {
	Em                     []DongGiamThi
	Dem                    map[string]int
	Trang, TongTrang, Khop int
}

// TrangGiamThi chỉ cấp phát thẻ trên trang cần xem. Bộ đếm bao trùm toàn phòng
// được phép coi, để lọc theo tên không làm khuất cảnh báo ở trang khác.
func (c *Ca) TrangGiamThi(phong, tim, loc string, trang int) TrangPhong {
	luc := c.gio()
	tt, _ := c.TrangThai()
	tu := khoaTim(tim)
	r := TrangPhong{Trang: max(1, min(trang, len(c.thuTu)/SoTheMoiTrang+1)), Dem: map[string]int{}, Em: make([]DongGiamThi, 0, SoTheMoiTrang)}
	// Nếu danh sách đang đổi, trang cuối có thể vừa biến mất.
	for {
		clear(r.Dem)
		r.Em = r.Em[:0]
		r.Khop = 0
		bo := (r.Trang - 1) * SoTheMoiTrang
		for _, s := range c.thuTu {
			b := c.bai[s]
			if phong != "" && b.ts.Phong != phong {
				continue
			}
			b.mu.Lock()
			x := c.tinhTrang(b, tt, luc)
			can := len(b.muon) > 0 || (b.xinMay != "" && luc-b.xinLuc < 20000)
			choDe := x == "san_sang" && !b.daTaiDe
			thucHanh := b.phan1Luc > 0 && x != "da_nop"
			r.Dem["tat_ca"]++
			r.Dem[x]++
			if can {
				r.Dem["xu_ly"]++
			}
			if x == "san_sang" && b.daTaiDe {
				r.Dem["da_tai_de"]++
			}
			if choDe {
				r.Dem["cho_de"]++
			}
			if thucHanh {
				r.Dem["thuc_hanh"]++
			}
			if b.viPham() > 0 {
				r.Dem["vi_pham"]++
			}
			if (loc == "" || loc == "tat_ca" || loc == x || loc == "xu_ly" && can || loc == "vi_pham" && b.viPham() > 0 || loc == "cho_de" && choDe || loc == "thuc_hanh" && thucHanh || loc == "da_tai_de" && x == "san_sang" && b.daTaiDe) && strings.Contains(b.tuKhoa, tu) {
				if r.Khop >= bo && len(r.Em) < SoTheMoiTrang {
					r.Em = append(r.Em, c.dongGiamThi(b, tt, luc))
				}
				r.Khop++
			}
			b.mu.Unlock()
		}
		r.TongTrang = max(1, (r.Khop+SoTheMoiTrang-1)/SoTheMoiTrang)
		if r.Trang <= r.TongTrang {
			return r
		}
		r.Trang = 1
	}
}
