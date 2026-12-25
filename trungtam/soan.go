package trungtam

import (
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/matma"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// Soạn câu hỏi ngay trên trang. Mỗi câu có mã riêng không đổi khi xếp lại và số lần sửa, nên hai cửa sổ
// (một ở localhost, một mở từ GitHub) cùng sửa một đề mà không ghi đè lên nhau.

var (
	ErrCauDaXoa = errors.New("câu này vừa bị xóa ở cửa sổ khác")
	ErrCauDaSua = errors.New("câu này vừa được sửa ở cửa sổ khác")
)

// SoCauToiDa khớp với giới hạn số câu trả lời của máy chủ thi.
const SoCauToiDa = 500

func (t *TrungTam) CauHoi(id string) ([]CauHoi, error) { return docCauHoi(t.db, id) }

func docCauHoi(q interface {
	QueryRow(string, ...any) *sql.Row
}, id string) (ds []CauHoi, err error) {
	var b []byte
	if err = q.QueryRow("SELECT cau_hoi FROM ky_thi WHERE id=?", id).Scan(&b); err != nil || b == nil {
		return
	}
	if err = json.Unmarshal(b, &ds); err != nil {
		return
	}
	for i := range ds {
		if ds[i].ID == "" { // đề nhập từ bản trước: mã theo vị trí, được ghi lại ở lần sửa đầu tiên
			ds[i].ID = fmt.Sprintf("g%d", ds[i].So)
		}
	}
	return
}

func maCau() string { return "c" + hex.EncodeToString(matma.NgauNhien(6)) }

// suaCauHoi cho f sửa danh sách câu rồi đánh số lại. Đề đã trộn phải trộn lại.
func (t *TrungTam) suaCauHoi(id string, f func(ds []CauHoi) ([]CauHoi, error)) error {
	return t.doiKy(id, func(tx *sql.Tx) error {
		if err := t.coKetQua(tx, id); err != nil {
			return err
		}
		ds, err := docCauHoi(tx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return errKhongCoKy
		}
		if err != nil {
			return err
		}
		if ds, err = f(ds); err != nil {
			return err
		}
		if len(ds) > SoCauToiDa {
			return fmt.Errorf("đề có tối đa %d câu", SoCauToiDa)
		}
		for i := range ds {
			ds[i].So = i + 1
		}
		var j any
		if len(ds) > 0 {
			j, _ = json.Marshal(ds)
		}
		_, err = tx.Exec("UPDATE ky_thi SET cau_hoi=?, da_tron=0 WHERE id=?", j, id)
		return err
	})
}

// ThemCauHoi ghi các câu vừa đọc từ file: thay cả đề, hoặc nối vào cuối.
func (t *TrungTam) ThemCauHoi(id string, moi []CauHoi, noi bool) error {
	for i := range moi {
		moi[i].ID, moi[i].Lan = maCau(), 1
	}
	return t.suaCauHoi(id, func(ds []CauHoi) ([]CauHoi, error) {
		if noi {
			return append(ds, moi...), nil
		}
		return moi, nil
	})
}

func (t *TrungTam) NhapCauHoi(id string, f io.Reader) (int, error) {
	ds, err := excel.DocCauHoi(f)
	if err != nil {
		return 0, err
	}
	return len(ds), t.ThemCauHoi(id, ds, false)
}

// LuuCau thêm câu mới (không có mã) hoặc ghi lại câu đã có. ep: ghi đè dù cửa sổ khác vừa sửa.
func (t *TrungTam) LuuCau(id string, c CauHoi, ep bool) (CauHoi, error) {
	c = GonCau(c)
	hinh := []string{c.Anh}
	for _, p := range slices.Concat(c.PhuongAn, c.Phai, c.Y) {
		hinh = append(hinh, p.Anh)
	}
	for _, a := range hinh {
		if !AnhHopLe(a) {
			return c, errors.New("hình không dùng được: chọn PNG hoặc JPG, nhỏ hơn 1,5 MB")
		}
	}
	if !slices.Contains(ThuTuPhan, c.Loai) {
		return c, errors.New("không có loại câu này")
	}
	if len(c.PhuongAn) > 10 || len(c.Phai) > 12 {
		return c, errors.New("câu có quá nhiều ý")
	}
	if l := LoiTay(c); len(l) > 0 {
		return c, errors.New(strings.Join(l, "; "))
	}
	if c.Diem < BuocDiem || c.Diem > 100 || !DungBuoc(c.Diem) {
		return c, errors.New("điểm mỗi câu đặt từ 0,25, tăng theo bước 0,25")
	}
	return c, t.suaCauHoi(id, func(ds []CauHoi) ([]CauHoi, error) {
		if c.ID == "" {
			c.ID, c.Lan = maCau(), 1
			return append(ds, c), nil
		}
		i := slices.IndexFunc(ds, func(x CauHoi) bool { return x.ID == c.ID })
		if i < 0 {
			return nil, ErrCauDaXoa
		}
		if ds[i].Lan != c.Lan && !ep {
			return nil, ErrCauDaSua
		}
		c.Lan = ds[i].Lan + 1
		if len(c.Gan) == 0 && c.Loai == ds[i].Loai { // khung soạn không biết phần này nên không gửi lên
			c.Gan = GonGan(ds[i].Gan, c)
		}
		c.Kho = ds[i].Kho
		ds[i] = c
		return ds, nil
	})
}

func (t *TrungTam) voiCau(id, cau string, f func(ds []CauHoi, i int) []CauHoi) error {
	return t.suaCauHoi(id, func(ds []CauHoi) ([]CauHoi, error) {
		i := slices.IndexFunc(ds, func(x CauHoi) bool { return x.ID == cau })
		if i < 0 {
			return nil, ErrCauDaXoa
		}
		return f(ds, i), nil
	})
}

func (t *TrungTam) XoaCau(id, cau string) error {
	return t.voiCau(id, cau, func(ds []CauHoi, i int) []CauHoi { return slices.Delete(ds, i, i+1) })
}

// ChepCau tạo một bản giống hệt ngay sau câu gốc.
func (t *TrungTam) ChepCau(id, cau string) error {
	return t.voiCau(id, cau, func(ds []CauHoi, i int) []CauHoi {
		c := ds[i]
		c.ID, c.Lan = maCau(), 1
		return slices.Insert(ds, i+1, c)
	})
}

// ChuyenCau đưa một câu lên (-1) hoặc xuống (+1) một chỗ.
func (t *TrungTam) ChuyenCau(id, cau string, buoc int) error {
	return t.voiCau(id, cau, func(ds []CauHoi, i int) []CauHoi {
		if j := i + buoc; j >= 0 && j < len(ds) {
			ds[i], ds[j] = ds[j], ds[i]
		}
		return ds
	})
}

// XoaMoiCau bỏ cả đề để soạn lại từ đầu.
func (t *TrungTam) XoaMoiCau(id string) error {
	return t.suaCauHoi(id, func([]CauHoi) ([]CauHoi, error) { return nil, nil })
}

// MucSanSang là một dòng trong khung “Kiểm tra tính sẵn sàng”.
type MucSanSang struct {
	Kieu string `json:"kieu"` // loi: chặn mở ca; canh: phải xác nhận
	Chu  string `json:"chu"`
	Den  string `json:"den"` // nơi cần sửa: cau-hoi, phieu, thong-tin, hoc-sinh, tron
}

// SanSang liệt kê những gì còn phải sửa trước khi mở ca. tenTruong là tên trường in trên phiếu khi giáo viên để trống.
func (k *KyThi) SanSang(bayGio time.Time, tenTruong string) []MucSanSang {
	ds := []MucSanSang{}
	loi := func(den, s string, a ...any) { ds = append(ds, MucSanSang{"loi", fmt.Sprintf(s, a...), den}) }
	canh := func(den, s string, a ...any) { ds = append(ds, MucSanSang{"canh", fmt.Sprintf(s, a...), den}) }
	soEm := 0
	for _, x := range k.Truong {
		soEm += x.SoEm
	}
	if k.SoCau == 0 {
		loi("cau-hoi", "Kỳ thi chưa có câu hỏi.")
	}
	for i, x := range k.LoiCauHoi {
		if i == 5 && len(k.LoiCauHoi) > 6 {
			loi("cau-hoi", "Còn %d lỗi khác trong đề.", len(k.LoiCauHoi)-5)
			break
		}
		loi("cau-hoi", "%s.", strings.TrimSuffix(x, "."))
	}
	if soEm == 0 {
		loi("hoc-sinh", "Chưa có danh sách học sinh.")
	}
	if k.SoCau > 0 && len(k.LoiCauHoi) == 0 && soEm > 0 && !k.DaTron {
		loi("tron", "Chưa trộn đề, hoặc đề vừa đổi nên phải trộn lại.")
	}
	if k.CaiDat == (CaiDat{}) { // ca tạo từ bản cũ: giữ cách làm cũ, không hỏi thêm
		return ds
	}
	if k.GioDuKien.Before(bayGio.Add(-2 * time.Hour)) {
		canh("thong-tin", "Thời gian mở thi đã qua.")
	}
	if !k.CaiDat.Thang10 && k.SoCau > 0 && k.TongDiem != 10 {
		canh("cau-hoi", "Tổng điểm của đề là %s, không phải 10.", soViet(k.TongDiem))
	}
	if n := len(k.LechBuoc); n > 0 {
		canh("cau-hoi", "%d câu có điểm không theo bước 0,25 (câu %s).", n, cauDau(k.LechBuoc))
	}
	if n := k.SoLoai[ThucHanh]; k.haiPhan() {
		canh("cau-hoi", "Đề có %d câu thực hành: học sinh nộp phần trắc nghiệm xong mới thấy. Từ lúc đó máy học sinh không giữ toàn màn hình và không báo rời màn hình.", n)
	} else if n > 0 {
		canh("cau-hoi", "Đề có %d câu thực hành nên máy học sinh không giữ toàn màn hình và không báo rời màn hình.", n)
	}
	if p := k.CaiDat.Phieu; p.TuIn {
		if strings.TrimSpace(k.Mon) == "" {
			canh("phieu", "Biên bản làm bài chưa có môn kiểm tra.")
		}
		if p.Truong == "" && tenTruong == "" {
			canh("phieu", "Biên bản làm bài chưa có tên trường.")
		}
		if p.GiamThi == "" {
			canh("phieu", "Biên bản làm bài chưa có họ tên giám thị.")
		}
		if p.InDapAn {
			canh("phieu", "Biên bản in cả đáp án trắc nghiệm ngay khi từng em nộp. Em đang thi có thể nhìn thấy.")
		}
	}
	return ds
}

func soViet(x float64) string {
	return strings.ReplaceAll(strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", x), "0"), "."), ".", ",")
}

func cauDau(ds []int) string {
	var r []string
	for i, x := range ds {
		if i == 6 {
			r = append(r, "…")
			break
		}
		r = append(r, fmt.Sprint(x))
	}
	return strings.Join(r, ", ")
}
