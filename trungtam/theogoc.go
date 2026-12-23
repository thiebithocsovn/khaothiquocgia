package trungtam

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/thiebithocsovn/khaothiquocgia/bonao"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// BaiTheoGoc đưa mọi bài đã chấm về số câu và thứ tự phương án của đề gốc, để thống kê chung các mã đề.
// Kết quả không mang tên hay số báo danh.
func (t *TrungTam) BaiTheoGoc(id string) ([]bonao.BaiLam, error) {
	ds, err := t.BangDiem(id)
	if err != nil {
		return nil, err
	}
	de, da, err := t.deDapAn(id)
	if errors.Is(err, errChuaTron) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cau, err := t.CauHoi(id)
	if err != nil {
		return nil, err
	}
	goc := map[int]CauHoi{}
	for _, c := range cau {
		goc[c.So] = c
	}
	type cauMa struct {
		goc   int
		loai  Loai
		viTri []int // phương án thứ j trong mã đề là phương án thứ mấy của đề gốc
	}
	theo, dapAn := map[string]map[int]cauMa{}, map[string]DapAnDe{}
	for i, d := range da {
		dapAn[d.MaDe] = d
		m := map[int]cauMa{}
		for j, c := range d.Cau {
			x := cauMa{goc: c.Goc, loai: c.Loai}
			if j < len(de[i].De.Cau) {
				dung := map[int]bool{}
				for _, p := range de[i].De.Cau[j].PhuongAn {
					vt := -1
					for k, q := range goc[c.Goc].PhuongAn {
						if !dung[k] && p == q {
							vt, dung[k] = k, true
							break
						}
					}
					x.viTri = append(x.viTri, vt)
				}
			}
			m[c.So] = x
		}
		theo[d.MaDe] = m
	}
	var kq []bonao.BaiLam
	for _, d := range ds {
		if d.Diem == nil || d.Vang {
			continue
		}
		b := bonao.BaiLam{Lop: d.Lop, Diem: map[int]float64{}, TraLoi: map[int]string{}}
		for so, x := range ChamDu(dapAn[d.MaDe], d.bai.TraLoi, d.bai.DiemTay, CaiDat{}).TheoCau {
			b.Diem[theo[d.MaDe][so].goc] = x
		}
		for so, s := range d.bai.TraLoi {
			c, co := theo[d.MaDe][so]
			if !co {
				continue
			}
			switch c.loai {
			case TracNghiem:
				if len(s) == 1 && int(s[0]-'A') < len(c.viTri) && s[0] >= 'A' && c.viTri[s[0]-'A'] >= 0 {
					s = string(rune('A' + c.viTri[s[0]-'A']))
				} else {
					s = ""
				}
			case DungSai:
				r := make([]byte, len(c.viTri))
				for j := range r {
					r[j] = '-'
				}
				for j, k := range c.viTri {
					if k >= 0 && j < len(s) {
						r[k] = s[j]
					}
				}
				s = string(r)
			}
			b.TraLoi[c.goc] = s
		}
		kq = append(kq, b)
	}
	return kq, nil
}

// GanYC gắn yêu cầu cần đạt cho các câu của một đề. Không đổi nội dung đề nên không phải trộn lại,
// và làm được cả khi đề đã thi xong.
func (t *TrungTam) GanYC(id string, gan map[string][]GanYC) error {
	return t.doiKy(id, func(tx *sql.Tx) error {
		ds, err := docCauHoi(tx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return errKhongCoKy
		}
		if err != nil {
			return err
		}
		for i := range ds {
			if g, co := gan[ds[i].ID]; co {
				ds[i].Gan = GonGan(g, ds[i])
			}
		}
		j, err := json.Marshal(ds)
		if err != nil {
			return err
		}
		_, err = tx.Exec("UPDATE ky_thi SET cau_hoi=? WHERE id=?", j, id)
		return err
	})
}
