package trungtam

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// deChuyen là một đề gửi sang máy chủ khác: câu hỏi, đáp án và cách làm bài. Không có danh sách học sinh, mã đề hay điểm.
type deChuyen struct {
	Ban       int      `json:"ban"`
	Ten       string   `json:"ten"`
	Mon       string   `json:"mon"`
	ThoiLuong int64    `json:"thoi_luong"`
	SoMaDe    int      `json:"so_ma_de"`
	MaDeDau   int      `json:"ma_de_dau"`
	CaiDat    CaiDat   `json:"cai_dat"`
	CauHoi    []CauHoi `json:"cau_hoi"`
}

const banChuyen = 1

func (t *TrungTam) XuatDe(id string) ([]byte, error) {
	k, err := t.ThongTin(id)
	if err != nil {
		return nil, err
	}
	ds, err := t.CauHoi(id)
	if err != nil {
		return nil, err
	}
	if len(ds) == 0 {
		return nil, errors.New("đề này chưa có câu hỏi nào")
	}
	for i := range ds {
		ds[i].ID, ds[i].Kho, ds[i].Gan = "", "", nil // gắn với bản đồ chương trình của máy này
	}
	k.CaiDat.Phieu.Truong, k.CaiDat.Phieu.GiamThi, k.CaiDat.TheoLop = "", "", false // phần riêng của người soạn
	return json.Marshal(deChuyen{banChuyen, k.Ten, k.Mon, k.ThoiLuong, k.SoMaDe, k.MaDeDau, k.CaiDat, ds})
}

// NhapDe tạo kỳ thi mới từ đề của máy chủ khác, do tài khoản chu giữ. Nội dung được làm sạch như khi soạn trên trang.
func (t *TrungTam) NhapDe(b []byte, chu string, gio time.Time) (string, error) {
	var d deChuyen
	if json.Unmarshal(b, &d) != nil || d.Ban == 0 || len(d.CauHoi) == 0 {
		return "", errors.New("đề nhận được bị hỏng")
	}
	if d.Ban > banChuyen {
		return "", errors.New("đề gửi từ bản mới hơn, hãy cập nhật chương trình ở máy này")
	}
	if len(d.CauHoi) > SoCauToiDa {
		return "", errors.New("đề có quá nhiều câu")
	}
	for i, c := range d.CauHoi {
		if !slices.Contains(ThuTuPhan, c.Loai) {
			return "", errors.New("đề có loại câu mà máy này chưa biết, hãy cập nhật chương trình")
		}
		if !AnhHopLe(c.Anh) || slices.ContainsFunc(slices.Concat(c.PhuongAn, c.Phai, c.Y), func(p LuaChon) bool { return !AnhHopLe(p.Anh) }) {
			return "", errors.New("đề có hình không dùng được")
		}
		d.CauHoi[i] = GonCau(c)
	}
	id, err := t.TaoKy(KyThi{Chu: chu, Ten: d.Ten, Mon: d.Mon, GioDuKien: gio, ThoiLuong: d.ThoiLuong, SoMaDe: d.SoMaDe, MaDeDau: d.MaDeDau, CaiDat: d.CaiDat})
	if err != nil {
		return "", err
	}
	if err := t.ThemCauHoi(id, d.CauHoi, false); err != nil {
		t.XoaKy(id)
		return "", err
	}
	return id, nil
}
