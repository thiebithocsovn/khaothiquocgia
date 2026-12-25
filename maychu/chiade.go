package maychu

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
)

/*
Chia sẻ đề giữa các giáo viên.

	giáo viên          chia đề của mình cho đồng nghiệp cùng trường hoặc cả trường, trừ khi bị rút quyền chia
	quản trị trường    chia đề của mọi giáo viên trong trường, cho người trong trường
	quản trị hệ thống  chia đề của bất kỳ ai cho bất kỳ ai, cho một trường hay mọi giáo viên

Người nhận xem câu hỏi và đáp án rồi lấy bản riêng để dùng, không vào được đề gốc, danh sách học sinh và điểm.
*/

func (m *MayChu) trungTam() *trungtam.TrungTam {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tt
}

func (n nguoiDung) chiaDuoc() bool { return n.Vai != GiaoVien || !n.KhongChia }

// soDeMoi đếm đề được chia mà người này chưa xem.
func (m *MayChu) soDeMoi(n nguoiDung) int {
	t := m.trungTam()
	if t == nil {
		return 0
	}
	so, _ := t.SoDeMoi(n.ID, n.TaiKhoan.Truong)
	return so
}

// kiemDen kiểm nơi nhận có thuộc phạm vi người này được chia không.
func (ch *CauHinh) kiemDen(n nguoiDung, chu string, den []trungtam.DenAi) error {
	if len(den) == 0 {
		return loi(400, "Chưa chọn người nhận.")
	}
	if len(den) > 2000 {
		return loi(400, "Chọn quá nhiều người. Chia cho cả trường sẽ nhanh hơn.")
	}
	for i, d := range den {
		switch d.Loai {
		case trungtam.ChoMoiNguoi:
			if den[i].ID = ""; !n.QuanTri() {
				return loi(403, "Chỉ quản trị hệ thống chia được cho mọi giáo viên.")
			}
		case trungtam.ChoTruong:
			if !n.QuanTri() && d.ID != n.TaiKhoan.Truong {
				return loi(403, "Bạn chỉ chia đề được trong trường mình.")
			}
			if timTruong(ch.Truong, d.ID) == nil {
				return loi(404, "Không có trường này.")
			}
		case trungtam.ChoNguoi:
			i := slices.IndexFunc(ch.TaiKhoan, func(x TaiKhoan) bool { return x.ID == d.ID })
			if i < 0 {
				return loi(404, "Không có giáo viên này.")
			}
			if !n.QuanTri() && (ch.TaiKhoan[i].Truong == "" || ch.TaiKhoan[i].Truong != n.TaiKhoan.Truong) {
				return loi(403, "Bạn chỉ chia đề được cho người trong trường mình.")
			}
			if d.ID == chu {
				return loi(400, ch.TaiKhoan[i].Ten+" là người soạn đề này.")
			}
		default:
			return loi(400, "Không rõ chia cho ai.")
		}
	}
	return nil
}

// tenDen là tên người hay trường nhận, để hiện và ghi nhật ký.
func (ch *CauHinh) tenDen(d trungtam.DenAi) string {
	switch d.Loai {
	case trungtam.ChoMoiNguoi:
		return "Mọi giáo viên"
	case trungtam.ChoTruong:
		if t := timTruong(ch.Truong, d.ID); t != nil {
			return t.Ten
		}
	default:
		if t := ch.tenNguoi(d.ID); t != "" {
			return t
		}
	}
	return "Không còn trong hệ thống"
}

func (ch *CauHinh) tenNguoi(id string) string {
	if id == idTrungTam {
		return "Quản trị hệ thống"
	}
	for i := range ch.TaiKhoan {
		if ch.TaiKhoan[i].ID == id {
			return ch.TaiKhoan[i].Ten
		}
	}
	return ""
}

func (ch *CauHinh) chiaRo(x trungtam.ChiaDe) map[string]any {
	den, dung := []map[string]any{}, []map[string]any{}
	for _, d := range x.Den {
		den = append(den, map[string]any{"loai": d.Loai, "id": d.ID, "ten": ch.tenDen(d.DenAi), "luc": d.Luc, "nguoi_ten": ch.tenNguoi(d.Nguoi), "loi_nhan": d.LoiNhan})
	}
	for _, d := range x.DaDung {
		if t := ch.tenNguoi(d.ID); t != "" {
			dung = append(dung, map[string]any{"id": d.ID, "ten": t, "luc": d.Luc})
		}
	}
	return map[string]any{"ky": x.Ky, "den": den, "da_dung": dung}
}

func (m *MayChu) duongChiaDe(co func(string, hamTT)) {
	co("GET /api/tt/ky/{id}/chia", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		x, err := t.ChiaCua(r.PathValue("id"))
		ch := m.CauHinh()
		return ch.chiaRo(x), err
	})
	co("POST /api/tt/ky/{id}/chia", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Den     []trungtam.DenAi `json:"den"`
			LoiNhan string           `json:"loi_nhan"`
			Bo      bool             `json:"bo"` // thu hồi
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if y.LoiNhan = strings.TrimSpace(y.LoiNhan); len([]rune(y.LoiNhan)) > 300 {
			return nil, loi(400, "Lời nhắn dài quá 300 ký tự.")
		}
		id := r.PathValue("id")
		k, err := t.ThongTin(id)
		if err != nil {
			return nil, err
		}
		ch, viec := m.CauHinh(), "de_chia"
		if y.Bo {
			viec, err = "de_thu_hoi", t.BoChia(id, y.Den)
		} else {
			if !n.chiaDuoc() {
				return nil, loi(403, "Quản trị trường chưa cho tài khoản của bạn chia sẻ đề.")
			}
			if err := ch.kiemDen(n, k.Chu, y.Den); err != nil {
				return nil, err
			}
			err = t.Chia(id, n.ID, y.LoiNhan, y.Den)
		}
		if err != nil {
			return nil, err
		}
		var ten []string
		for i, d := range y.Den {
			if i == 5 {
				ten = append(ten, "…")
				break
			}
			ten = append(ten, ch.tenDen(d))
		}
		m.ghiQT(n, ch.truongCuaNguoi(k.Chu), viec, k.Ten+": "+strings.Join(ten, ", "))
		x, err := t.ChiaCua(id)
		return ch.chiaRo(x), err
	})
	// Danh bạ để chọn người nhận: chỉ có tên, tổ và trường, không có tên đăng nhập.
	co("GET /api/tt/nguoi-nhan", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		ch, ds, truongs := m.CauHinh(), []map[string]string{}, []map[string]string{}
		for _, x := range ch.TaiKhoan {
			if x.TrangThai == HoatDong && x.ID != n.ID && (n.QuanTri() || x.Truong != "" && x.Truong == n.TaiKhoan.Truong) {
				ds = append(ds, map[string]string{"id": x.ID, "ten": x.Ten, "don_vi": x.DonVi, "truong": x.Truong, "cap_hoc": x.CapHoc, "vai": x.Vai})
			}
		}
		for _, x := range ch.Truong {
			if x.TrangThai == HoatDong && (n.QuanTri() || x.ID == n.TaiKhoan.Truong) {
				truongs = append(truongs, map[string]string{"id": x.ID, "ten": x.Ten, "tinh": x.Tinh})
			}
		}
		return map[string]any{"ds": ds, "truong": truongs, "tat_ca": n.QuanTri()}, nil
	})
	co("GET /api/tt/da-chia", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		ch := m.CauHinh()
		var chu []string
		if !n.QuanTri() {
			chu = []string{n.ID}
			for _, x := range ch.TaiKhoan {
				if n.Vai == QuanTriTruong && n.quanLyTruong(x.Truong) && x.ID != n.ID {
					chu = append(chu, x.ID)
				}
			}
		}
		ds, err := t.CacDeDaChia(chu)
		if err != nil {
			return nil, err
		}
		ra := []map[string]any{}
		for _, d := range ds {
			x := ch.chiaRo(d.ChiaDe)
			x["ten"], x["mon"], x["so_cau"], x["chu"], x["chu_ten"] = d.Ten, d.Mon, d.SoCau, d.Chu, ch.tenNguoi(d.Chu)
			ra = append(ra, x)
		}
		return map[string]any{"ds": ra}, nil
	})

	// ---- Phần của người nhận ----
	co("GET /api/tt/duoc-chia", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		ds, err := t.DuocChia(n.ID, n.TaiKhoan.Truong)
		if err != nil {
			return nil, err
		}
		type dong struct {
			trungtam.DeDuocChia
			ChuTen    string `json:"chu_ten"`
			NguoiTen  string `json:"nguoi_ten"`
			TenTruong string `json:"ten_truong"`
		}
		ch, ra := m.CauHinh(), []dong{}
		for _, d := range ds {
			x := dong{DeDuocChia: d, ChuTen: ch.tenNguoi(d.Chu), NguoiTen: ch.tenNguoi(d.Nguoi)}
			if tr := timTruong(ch.Truong, ch.truongCuaNguoi(d.Chu)); tr != nil {
				x.TenTruong = tr.Ten
			}
			ra = append(ra, x)
		}
		return map[string]any{"ds": ra}, nil
	})
	co("POST /api/tt/duoc-chia/da-xem", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, t.DaXemChia(n.ID, time.Now().UnixMilli())
	})
	duoc := func(f func(t *trungtam.TrungTam, n nguoiDung, de string) (any, error)) hamTT {
		return func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
			de := r.PathValue("de")
			ds, err := t.DuocChia(n.ID, n.TaiKhoan.Truong)
			if err != nil {
				return nil, err
			}
			if !slices.ContainsFunc(ds, func(d trungtam.DeDuocChia) bool { return d.Ky == de }) {
				return nil, loi(403, "Đề này không được chia cho bạn, hoặc người chia vừa thu hồi.")
			}
			return f(t, n, de)
		}
	}
	co("GET /api/tt/duoc-chia/{de}/cau-hoi", duoc(func(t *trungtam.TrungTam, n nguoiDung, de string) (any, error) { return t.CauHoi(de) }))
	co("POST /api/tt/duoc-chia/{de}/dung", duoc(func(t *trungtam.TrungTam, n nguoiDung, de string) (any, error) {
		mai := time.Now().Add(24 * time.Hour)
		id, err := t.LayBan(de, n.ID, time.Date(mai.Year(), mai.Month(), mai.Day(), 7, 30, 0, 0, time.Local))
		if err == nil {
			if k, err := t.ThongTin(de); err == nil {
				ch := m.CauHinh()
				m.ghiQT(n, n.TaiKhoan.Truong, "de_lay_ban", k.Ten+", của "+ch.tenNguoi(k.Chu))
			}
		}
		return map[string]string{"id": id}, err
	}))
}
