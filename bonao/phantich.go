package bonao

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

/*
Phân tích sau khi thi. Chỉ là thống kê bằng code: không gọi AI, không gửi gì ra ngoài, và không đụng tới điểm của em nào.
*/

// BaiLam là bài của một em, đã đưa về số câu và thứ tự phương án của đề gốc. Không mang tên hay số báo danh.
type BaiLam struct {
	Lop    string
	Diem   map[int]float64 // câu chưa chấm tay thì không có
	TraLoi map[int]string
}

// ChiSo là số liệu của một câu sau một kỳ thi.
type ChiSo struct {
	So       int     `json:"so"`        // số em được tính
	DoKho    float64 `json:"do_kho"`    // tỉ lệ điểm đạt được, từ 0 đến 1; càng cao là càng dễ
	PhanBiet float64 `json:"phan_biet"` // nhóm điểm cao hơn nhóm điểm thấp bao nhiêu, từ -1 đến 1
}

type CauPT struct {
	Cau  int    `json:"cau"`
	Loai Loai   `json:"loai"`
	Kho  string `json:"kho,omitempty"`
	ChiSo
	Dung    string         `json:"dung,omitempty"`
	Chon    map[string]int `json:"chon,omitempty"` // nhiều lựa chọn: mỗi phương án bao nhiêu em chọn
	NhanXet []string       `json:"nhan_xet"`
}

type KetYC struct {
	YC      string             `json:"yc"`
	Muc     Muc                `json:"muc"`
	SoCau   int                `json:"so_cau"` // số câu, ý đã hỏi
	Cau     []int              `json:"cau"`
	Dat     float64            `json:"dat"`
	TheoLop map[string]float64 `json:"theo_lop"`
}

type KetPT struct {
	SoBai   int     `json:"so_bai"`
	ItBai   bool    `json:"it_bai"` // dưới 20 bài: chưa nói được gì về độ phân biệt
	ChuaGan int     `json:"chua_gan"`
	Cau     []CauPT `json:"cau"`
	YC      []KetYC `json:"yc"`
}

const baiToiThieu = 20

type binhQuan struct{ tong, so float64 }

func (b binhQuan) tb() float64 {
	if b.so == 0 {
		return 0
	}
	return math.Round(b.tong/b.so*1e4) / 1e4
}

func PhanTich(cau []CauHoi, bai []BaiLam) (k KetPT) {
	k.SoBai, k.ItBai = len(bai), len(bai) < baiToiThieu
	k.Cau, k.YC = []CauPT{}, []KetYC{}
	tong := make([]float64, len(bai))
	for i, b := range bai {
		for _, d := range b.Diem {
			tong[i] += d
		}
	}
	thuTu := make([]int, len(bai))
	for i := range thuTu {
		thuTu[i] = i
	}
	slices.SortStableFunc(thuTu, func(a, b int) int {
		switch {
		case tong[a] > tong[b]:
			return -1
		case tong[a] < tong[b]:
			return 1
		}
		return 0
	})
	n27 := int(math.Round(float64(len(bai)) * 0.27))

	vt := map[string]int{}
	het, lop := []binhQuan{}, []map[string]binhQuan{}
	for _, c := range cau {
		p := CauPT{Cau: c.So, Loai: c.Loai, Kho: c.Kho, NhanXet: []string{}}
		tl := func(i int) (float64, bool) {
			d, co := bai[i].Diem[c.So]
			return d / c.Diem, co && c.Diem > 0
		}
		var q, cao, thap binhQuan
		for i := range bai {
			if x, co := tl(i); co {
				q.tong, q.so = q.tong+x, q.so+1
			}
		}
		if !k.ItBai {
			for j := range n27 {
				if x, co := tl(thuTu[j]); co {
					cao.tong, cao.so = cao.tong+x, cao.so+1
				}
				if x, co := tl(thuTu[len(thuTu)-1-j]); co {
					thap.tong, thap.so = thap.tong+x, thap.so+1
				}
			}
			if cao.so > 0 && thap.so > 0 {
				p.PhanBiet = math.Round((cao.tb()-thap.tb())*1e4) / 1e4
			}
		}
		p.So, p.DoKho = int(q.so), q.tb()
		if c.Loai == TracNghiem {
			p.Dung, p.Chon = c.DapAn, map[string]int{}
			for _, b := range bai {
				p.Chon[b.TraLoi[c.So]]++
			}
		}
		if p.So >= baiToiThieu {
			switch {
			case p.PhanBiet < 0:
				p.NhanXet = append(p.NhanXet, "Em điểm cao lại làm sai nhiều hơn em điểm thấp. Xem lại đáp án và cách diễn đạt.")
			case p.DoKho > 0.95:
				p.NhanXet = append(p.NhanXet, "Gần như em nào cũng làm được.")
			case p.DoKho < 0.2:
				p.NhanXet = append(p.NhanXet, "Rất ít em làm được. Xem lại đáp án, hoặc phần này cần dạy lại.")
			case p.PhanBiet < 0.15:
				p.NhanXet = append(p.NhanXet, "Chưa phân biệt được em nắm bài với em chưa nắm bài.")
			}
		}
		k.Cau = append(k.Cau, p)

		if len(c.Gan) == 0 {
			k.ChuaGan++
			continue
		}
		cong := func(g GanYC, tl func(i int) (float64, bool)) {
			i, co := vt[g.YC]
			if !co {
				i = len(k.YC)
				vt[g.YC] = i
				k.YC = append(k.YC, KetYC{YC: g.YC, Muc: g.Muc, TheoLop: map[string]float64{}})
				het, lop = append(het, binhQuan{}), append(lop, map[string]binhQuan{})
			}
			y := &k.YC[i]
			y.SoCau++
			if bac(g.Muc) > bac(y.Muc) {
				y.Muc = g.Muc
			}
			if !slices.Contains(y.Cau, c.So) {
				y.Cau = append(y.Cau, c.So)
			}
			for j := range bai {
				if x, co := tl(j); co {
					het[i] = binhQuan{het[i].tong + x, het[i].so + 1}
					l := lop[i][bai[j].Lop]
					lop[i][bai[j].Lop] = binhQuan{l.tong + x, l.so + 1}
				}
			}
		}
		if c.Loai == DungSai && len(c.Gan) == len(c.DapAn) && len(c.Gan) > 1 {
			for j, g := range c.Gan {
				cong(g, func(i int) (float64, bool) {
					_, co := bai[i].Diem[c.So]
					s := bai[i].TraLoi[c.So]
					if j < len(s) && s[j] == c.DapAn[j] {
						return 1, co
					}
					return 0, co
				})
			}
		} else {
			cong(c.Gan[0], tl)
		}
	}
	for i := range k.YC {
		k.YC[i].Dat = het[i].tb()
		for l, q := range lop[i] {
			k.YC[i].TheoLop[l] = q.tb()
		}
	}
	return
}

// GhiChiSo lưu số liệu của một kỳ thi vào các câu lấy từ kho. Ghi lại cùng kỳ thi thì thay, không cộng dồn.
func (n *BoNao) GhiChiSo(ky string, ds map[string]ChiSo) error {
	return n.giaoDich(func(tx *sql.Tx) error {
		for id, x := range ds {
			c, err := quetCau(tx.QueryRow("SELECT ban_do, du_lieu FROM cau WHERE id=?", id))
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			if c.ChiSo[ky] == x {
				continue
			}
			if c.ChiSo == nil {
				c.ChiSo = map[string]ChiSo{}
			}
			c.ChiSo[ky] = x
			if err := ghiCau(tx, c); err != nil {
				return fmt.Errorf("không ghi được số liệu câu hỏi: %w", err)
			}
		}
		return nil
	})
}

// NoiKy nhớ một kỳ thi dùng bản đồ nào, để đọc ra câu chữ của yêu cầu cần đạt. KyDung hỏi lại điều đó.
func (n *BoNao) NoiKy(ky, banDo string) error {
	return n.giaoDich(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO ky_ban_do VALUES (?1,?2) ON CONFLICT(ky) DO UPDATE SET ban_do=?2", ky, banDo)
		return err
	})
}

func (n *BoNao) KyDung(ky string) (banDo string) {
	n.db.QueryRow("SELECT ban_do FROM ky_ban_do WHERE ky=?", ky).Scan(&banDo)
	return
}
