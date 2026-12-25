package maychu

import (
	"log"
	"maps"

	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// Hết giờ thì máy chủ tự thu bài các em chưa nộp. Khi mọi em đã hết giờ thì kết thúc ca, chấm điểm và gộp vào bảng điểm,
// giáo viên không phải bấm gì. Giáo viên tắt được phần này cho từng ca ở mục Tùy chọn ca thi.

const (
	tuDong = "Máy chủ" // tên ghi trong nhật ký cho những việc không do ai bấm

	// Máy chủ vừa bật lại giữa ca (mất điện, treo máy): chờ chừng này để giáo viên kịp cộng giờ bù trước khi bài bị thu.
	choSauKhiBat = 10 * 60_000
)

// tuKetLuc là lúc máy chủ sẽ tự kết thúc ca; 0 khi ca chưa thi, đã xong, hoặc giáo viên chọn tự làm.
func (m *MayChu) tuKetLuc(c *truong.Ca, t TheCa) int64 {
	luc := c.TuKetLuc()
	if luc == 0 || t.KhongTuKet {
		return 0
	}
	if _, bd := c.TrangThai(); bd < m.batLuc {
		luc = max(luc, m.batLuc+choSauKhiBat)
	}
	return luc
}

// hetGioCacCa chạy mỗi 2 giây trong vòng nền.
func (m *MayChu) hetGioCacCa() {
	if m.nhanBai() != nil { // máy dự phòng hoặc máy đã bị thay thế thì không đụng tới bài
		return
	}
	m.mu.RLock()
	ch, cas := m.ch, maps.Clone(m.ca)
	m.mu.RUnlock()
	for ky, c := range cas {
		tt, bd := c.TrangThai()
		if tt != truong.DangThi || bd < m.batLuc && m.gio() < m.batLuc+choSauKhiBat {
			continue
		}
		t := ch.Ca[ky]
		xong, err := c.HetGio(!t.KhongTuKet, tuDong)
		if err != nil {
			log.Printf("Chưa tự thu được bài của kỳ thi %s: %v", ky, err)
		}
		if err == nil && xong {
			m.chamSauKhiHetGio(ky, c, t)
		}
	}
}

func (m *MayChu) chamSauKhiHetGio(ky string, c *truong.Ca, t TheCa) {
	ch, ten := m.CauHinh(), c.ThongTin().Ten
	tr := ch.truongCuaCa(t)
	ai := nguoiDung{TaiKhoan: TaiKhoan{Ten: tuDong}}
	m.ghiQT(ai, tr, "ca_ket_thuc", ten)
	if t.DapAn == "" { // gói đề của trung tâm khác: phải chờ mã mở đáp án
		return
	}
	cham := map[string]*truong.Ca{ky: c}
	if t.deChung() { // một đề nhiều trường: chờ trường cuối cùng thi xong rồi chấm một lượt, để đề và điểm không lộ trước
		for _, x := range m.cacCa(func(_ string, y TheCa) bool { return y.Goc == t.Goc }) {
			switch x.TrangThai {
			case truong.Cho, truong.DangThi:
				return
			case truong.KetThuc:
				cham[x.Ky] = x.c
			}
		}
	}
	for ky, c := range cham {
		if err := c.MoDapAn(t.DapAn, tuDong); err != nil {
			log.Printf("Chưa tự chấm được kỳ thi %s: %v", ky, err)
			continue
		}
		m.gopKetQua(ky, c)
		m.ghiQT(ai, ch.truongCuaCa(ch.Ca[ky]), "ca_mo_dap_an", ten)
	}
}
