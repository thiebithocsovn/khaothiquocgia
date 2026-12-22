package maychu

import "slices"

// DungMau dựng hai trường và vài tài khoản để dùng thử cả ba cấp quyền trên bản chạy trong trình duyệt.
// Gọi nhiều lần cũng chỉ dựng phần còn thiếu. Trả về true nếu vừa thêm tài khoản.
func (m *MayChu) DungMau(matKhau string) (bool, error) {
	ch := m.CauHinh()
	co := func(dn string) bool {
		return slices.ContainsFunc(ch.TaiKhoan, func(t TaiKhoan) bool { return t.DangNhap == dn })
	}
	if co("giaovien") && co("truongmau") {
		return false, nil
	}
	bam := m.bamMatKhau(matKhau)
	return true, m.suaChung(func(ch *CauHinh) error {
		ch.NhieuTruong = true
		if len(ch.Truong) == 0 {
			if _, err := ch.themTruong(Truong{Ten: "Trường THCS Mẫu", Noi: "Phường 1", LienHe: "0900 000 001", TrangThai: HoatDong, DuyetCa: true}); err != nil {
				return err
			}
		} else if ch.Truong[0].Ten == tenTruongTam {
			ch.Truong[0].Ten = "Trường THCS Mẫu"
		}
		dau := ch.Truong[0].ID
		if len(ch.Truong) == 1 {
			if _, err := ch.themTruong(Truong{Ten: "Trường THCS Thứ Hai", Noi: "Phường 2", LienHe: "0900 000 002", TrangThai: HoatDong, DuyetCa: true}); err != nil {
				return err
			}
		}
		hai := ch.Truong[1].ID
		for _, x := range []struct {
			ten, dn, vai, truong string
			tuMo                 bool
		}{{"Cô Hiệu Mẫu", "truongmau", QuanTriTruong, dau, false}, {"Thầy Giáo Mẫu", "giaovien", GiaoVien, dau, true}, {"Cô Hiệu Hai", "truonghai", QuanTriTruong, hai, false}} {
			t, err := taoTaiKhoan(x.ten, "", x.dn)
			if err != nil {
				return err
			}
			if slices.ContainsFunc(ch.TaiKhoan, func(y TaiKhoan) bool { return y.DangNhap == t.DangNhap }) {
				continue
			}
			t.Vai, t.Truong, t.TuMoCa, t.TrangThai, t.MatKhau = x.vai, x.truong, x.tuMo, HoatDong, bam
			if err := ch.themTaiKhoan(t); err != nil {
				return err
			}
		}
		return nil
	})
}
