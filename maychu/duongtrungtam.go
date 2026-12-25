package maychu

import (
	"archive/zip"
	"bytes"
	"cmp"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/goi"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
	"github.com/thiebithocsovn/khaothiquocgia/word"
)

type hamTT func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error)

// duongTrungTam là phần soạn đề. Giáo viên chỉ vào được kỳ thi của mình.
func (m *MayChu) duongTrungTam(x *http.ServeMux) {
	co := func(duong string, f hamTT) {
		pt, _, _ := strings.Cut(duong, " ")
		x.Handle(duong, m.gv(func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
			m.mu.RLock()
			t, vai := m.tt, m.ch.Vai
			m.mu.RUnlock()
			if t == nil {
				return nil, loi(404, "Máy này không dùng để soạn đề.")
			}
			if vai == VaiTrungTam && !taiCho(r) { // máy trung tâm giữ đề của nhiều trường: không mở qua mạng
				return nil, loi(403, "Trang trung tâm chỉ mở được ngay trên máy trung tâm.")
			}
			if id := r.PathValue("id"); id != "" {
				chu, err := t.Chu(id)
				if err != nil {
					return nil, loi(404, cauDay(err))
				}
				if ch := m.CauHinh(); !ch.laChuDe(n, chu) {
					return nil, loi(403, "Kỳ thi này của giáo viên khác.")
				}
				if sua := pt == "PUT" || strings.HasSuffix(duong, "/cau") || strings.HasSuffix(duong, "/cau-hoi") || strings.HasSuffix(duong, "/thi-sinh") || strings.HasSuffix(duong, "/tron"); sua && pt != "GET" {
					if len(m.caCuaKy(id)) > 0 {
						return nil, loi(400, "Kỳ thi của đề này đang mở. Đóng kỳ thi trước rồi mới sửa được.")
					}
					defer func() { m.boDuyet(id) }() // đề đã duyệt mà sửa thì phải duyệt lại
				}
			}
			v, err := f(t, n, w, r)
			if err != nil {
				var l loiHTTP
				if errors.As(err, &l) {
					return nil, l
				}
				return nil, loi(400, cauDay(err))
			}
			return v, nil
		}))
	}
	docKy := func(r *http.Request) (k trungtam.KyThi, err error) {
		var y struct {
			Ten       string    `json:"ten"`
			Mon       string    `json:"mon"`
			GioDuKien time.Time `json:"gio_du_kien"`
			Phut      int64     `json:"phut"`
			SoMaDe    int       `json:"so_ma_de"`
			MaDeDau   int       `json:"ma_de_dau"`
		}
		err = docJSON(r, &y)
		return trungtam.KyThi{ID: r.PathValue("id"), Ten: y.Ten, Mon: y.Mon, GioDuKien: y.GioDuKien, ThoiLuong: y.Phut * 60, SoMaDe: y.SoMaDe, MaDeDau: y.MaDeDau}, err
	}
	co("POST /api/tt/ky", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		k, err := docKy(r)
		if err != nil {
			return nil, err
		}
		k.Chu = n.ID
		id, err := t.TaoKy(k)
		return map[string]string{"id": id}, err
	})
	co("POST /api/tt/mau", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		y := struct {
			SoEm int `json:"so_em"`
		}{30}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if y.SoEm < 1 || y.SoEm > 20000 {
			y.SoEm = 30
		}
		var truongs [][2]string
		if ch := m.CauHinh(); ch.NhieuTruong && n.TaiKhoan.Truong == "" { // quản trị hệ thống thử một đề chung cho các trường đang có
			for _, x := range ch.Truong {
				if x.TrangThai == HoatDong && len(truongs) < 20 {
					truongs = append(truongs, [2]string{x.Ma, x.Ten})
				}
			}
			if len(truongs) == 0 {
				return nil, loi(400, "Chưa có trường nào trong hệ thống. Thêm trường trước rồi tạo kỳ thi thử.")
			}
		}
		id, err := t.TaoMau(y.SoEm, n.ID, truongs...)
		return map[string]string{"id": id}, err
	})
	co("GET /api/tt/mau/{ten}", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		switch r.PathValue("ten") {
		case "cau-hoi.xlsx":
			return tepTra{"mau-cau-hoi.xlsx", loaiXLSX, excel.MauCauHoi()}, nil
		case "cau-hoi.docx":
			return tepTra{"mau-cau-hoi.docx", loaiDOCX, word.Mau()}, nil
		}
		return tepTra{"mau-thi-sinh.xlsx", loaiXLSX, excel.MauThiSinh()}, nil
	})
	m.duongDuyet(co)
	m.duongChiaDe(co)
	m.duongSoan(co)
	m.duongDan(co)
	m.duongLop(co)
	co("GET /api/tt/ky/{id}", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		k, err := t.Ky(r.PathValue("id"))
		if err != nil {
			return nil, err
		}
		ch := m.CauHinh()
		v := struct {
			*trungtam.KyThi
			ChuTen  string           `json:"chu_ten,omitempty"`
			Phan    []phanCa         `json:"phan"`
			Chung   bool             `json:"de_chung"`
			ChuaCo  []string         `json:"chua_co"`
			Duyet   *PhieuDuyet      `json:"duyet,omitempty"`
			MoChung bool             `json:"mo_chung"` // người này mở được ca chung cho nhiều trường
			PhaiXin bool             `json:"phai_xin"`
			DuyetDc bool             `json:"duyet_duoc"`
			CacCa   []map[string]any `json:"cac_ca"`
			TheoLop bool             `json:"ca_theo_lop"` // mỗi lớp một ca riêng
			Gio     int64            `json:"gio"`
			ChiaDc  bool             `json:"chia_duoc"`

			SanSang  []trungtam.MucSanSang `json:"san_sang"`
			Dau      string                `json:"dau"`
			TruongIn string                `json:"truong_in"` // tên trường in trên phiếu khi để trống
			GitHub   map[string]any        `json:"git_hub"`
		}{SanSang: m.sanSang(k), Dau: m.dauKy(k.ID, k.Ban), TruongIn: m.tenTruongIn(k), GitHub: m.linkGiaoVien(k.ID), KyThi: k, MoChung: ch.NhieuTruong && n.QuanTri(), PhaiXin: n.phaiXin(), ChiaDc: n.chiaDuoc(), DuyetDc: n.quanLyTruong(ch.truongCuaNguoi(k.Chu)), CacCa: []map[string]any{}}
		v.Phan, v.Chung, v.ChuaCo = ch.phanTheoTruong(k)
		if p, co := ch.Duyet[k.ID]; co {
			v.Duyet = &p
		}
		for i := range ch.TaiKhoan {
			if ch.TaiKhoan[i].ID == k.Chu && k.Chu != n.ID {
				v.ChuTen = ch.TaiKhoan[i].Ten
			}
		}
		v.Gio = m.gio()
		v.TheoLop = !v.Chung && m.caTheoLop(k)
		for _, x := range m.caCuaKy(k.ID) {
			var hanVao int64
			if x.c != nil {
				hanVao = x.c.HanVao()
			}
			v.CacCa = append(v.CacCa, map[string]any{"han_vao": hanVao, "cac_lop": x.CacLop, "gio_rieng": x.GioRieng, "ky": x.Ky, "ten_truong": x.TenTruong, "ma": x.Ma, "trang_thai": x.TrangThai, "bat_dau": x.BatDau, "so_em": x.SoEm, "da_vao": x.DaVao, "da_nop": x.DaNop, "tu_bat_dau": x.TuBatDau})
		}
		return v, nil
	})
	// Ra lệnh cho mọi trường cùng thi một đề. Trường nào chưa làm được thì báo tên, các trường khác vẫn làm.
	co("POST /api/tt/ky/{id}/lenh", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Lenh string `json:"lenh"`
			Ep   bool   `json:"ep"`
			Bat  bool   `json:"bat"`
			Den  int64  `json:"den"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		can := map[string]string{"mo_de": truong.Cho, "ket_thuc": truong.DangThi, "mo_dap_an": truong.KetThuc, "dong": truong.Cho, "cho_bat_dau": truong.Cho}[y.Lenh]
		if can == "" {
			return nil, loi(400, "Không có lệnh này.")
		}
		if err := m.nhanBai(); err != nil {
			return nil, loi(409, err.Error()+" Làm việc này trên máy đang nhận bài.")
		}
		xong, chua := 0, []string{}
		for _, x := range m.caCuaKy(r.PathValue("id")) {
			if x.TrangThai != can {
				continue
			}
			c, the, err := m.caTen(x.Ky)
			if err == nil {
				_, err = m.lamLenhCa(n, x.Ky, c, the, y.Lenh, "", y.Ep, y.Bat, "", y.Den)
			}
			if err != nil {
				chua = append(chua, cmp.Or(x.tenLop(), x.TenTruong)+": "+cauDay(err))
			} else {
				xong++
			}
		}
		if xong == 0 && len(chua) == 0 {
			return nil, loi(400, "Không có kỳ thi nào đang ở bước này.")
		}
		return map[string]any{"xong": xong, "chua": chua}, nil
	})
	co("PUT /api/tt/ky/{id}", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		k, err := docKy(r)
		if err != nil {
			return nil, err
		}
		return nil, t.SuaKy(k)
	})
	co("DELETE /api/tt/ky/{id}", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id := r.PathValue("id")
		cas := m.caCuaKy(id)
		for _, x := range cas {
			if x.TrangThai == truong.DangThi {
				return nil, loi(400, "Kỳ thi đang diễn ra. Kết thúc kỳ thi trước.")
			}
		}
		for _, x := range cas {
			if _, _, err := m.caTen(x.Ky); err != nil {
				return nil, err
			}
			if err := m.xoaCa(x.Ky, false); err != nil {
				return nil, err
			}
		}
		ten, tr := id, ""
		if k, err := t.Ky(id); err == nil {
			ch := m.CauHinh()
			ten, tr = k.Ten, ch.truongCuaNguoi(k.Chu)
		}
		m.boDuyet(id)
		err := t.XoaKy(id)
		if err == nil {
			m.ghiQT(n, tr, "ca_xoa", ten)
		}
		return nil, err
	})
	co("POST /api/tt/ky/{id}/nhan-ban", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id, err := t.NhanBan(r.PathValue("id"), n.ID)
		if err == nil && m.bn != nil {
			if bd := m.bn.KyDung(r.PathValue("id")); bd != "" { // câu hỏi mang theo phần gắn yêu cầu cần đạt
				err = m.bn.NoiKy(id, bd)
			}
		}
		return map[string]string{"id": id}, err
	})
	// Mở ca thi ngay trên máy này: giáo viên không phải tải gói, nạp gói hay gõ các mã mở.
	co("POST /api/tt/ky/{id}/mo-ca", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			XacNhan bool     `json:"xac_nhan"` // giáo viên đã đọc và đồng ý với các cảnh báo
			Lop     []string `json:"lop"`      // chỉ mở cho các lớp này
			// Giờ thi của các ca sắp mở, khi đề cũ dùng lại cho lớp khác. Trống là theo giờ của kỳ thi.
			GioDuKien time.Time `json:"gio_du_kien"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if id := r.PathValue("id"); !y.GioDuKien.IsZero() && len(m.caCuaKy(id)) == 0 { // chưa mở ca nào thì đây là giờ của cả kỳ thi
			if _, err := t.SuaMot(id, func(k *trungtam.KyThi) error { k.GioDuKien = y.GioDuKien; return nil }); err != nil {
				return nil, err
			}
		}
		return m.moCaThi(t, n, r.PathValue("id"), y.XacNhan, y.Lop, y.GioDuKien)
	})
	co("GET /api/tt/ky/{id}/cau-hoi", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		ds, err := t.CauHoi(r.PathValue("id"))
		for i, c := range ds {
			if c.Loai == TuLuan && len(c.TieuChi) == 0 {
				ds[i].Tach = TachHuongDan(c.DapAn, c.Diem, true)
			}
		}
		return ds, err
	})
	co("POST /api/tt/ky/{id}/thi-sinh", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := docTep(w, r, "file", 1<<30)
		if err != nil {
			return nil, err
		}
		so, err := t.NhapThiSinh(r.PathValue("id"), bytes.NewReader(f[0]))
		return map[string]int{"so": so}, err
	})
	co("GET /api/tt/ky/{id}/phieu", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id, tr := r.PathValue("id"), r.URL.Query().Get("truong")
		k, err := t.Ky(id)
		if err != nil {
			return nil, err
		}
		ts, err := t.ThiSinh(id, tr, false)
		if err != nil {
			return nil, err
		}
		tt := goi.ThongTin{Ten: k.Ten, Mon: k.Mon, GioDuKien: k.GioDuKien, ThoiLuong: k.ThoiLuong}
		for _, x := range k.Truong {
			if x.Ma == tr {
				tt.TenTruong = x.Ten
			}
		}
		return m.phieu(tt, ts, TheCa{CanMaRieng: true}, tt.TenTruong), nil
	})
	co("POST /api/tt/ky/{id}/tron", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, t.Tron(r.PathValue("id"))
	})
	co("GET /api/tt/ky/{id}/de/{ma}", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		d, a, err := t.XemDe(r.PathValue("id"), r.PathValue("ma"))
		return map[string]any{"de": d, "dap_an": a}, err
	})
	co("GET /api/tt/ky/{id}/ma", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		return t.Ma(r.PathValue("id"))
	})
	co("GET /api/tt/ky/{id}/goi/{truong}", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id, tr := r.PathValue("id"), r.PathValue("truong")
		b, err := t.Goi(id, tr)
		return tepTra{"GoiDe_" + tenTep(tr) + "_" + tenTep(id) + ".goide", "application/octet-stream", b}, err
	})
	co("GET /api/tt/ky/{id}/moi-goi.zip", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id := r.PathValue("id")
		k, err := t.Ky(id)
		if err != nil {
			return nil, err
		}
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		for _, x := range k.Truong {
			g, err := t.Goi(id, x.Ma)
			if err != nil {
				return nil, err
			}
			f, err := z.CreateHeader(&zip.FileHeader{Name: "GoiDe_" + tenTep(x.Ma) + "_" + tenTep(id) + ".goide", Method: zip.Store, Modified: time.Now()})
			if err != nil {
				return nil, err
			}
			f.Write(g)
		}
		z.Close()
		return tepTra{"GoiDe_" + tenTep(id) + ".zip", "application/zip", b.Bytes()}, nil
	})
	co("POST /api/tt/ky/{id}/ket-qua", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		fs, err := docTep(w, r, "file", 1<<30)
		if err != nil {
			return nil, err
		}
		kq := []any{}
		for _, f := range fs {
			s, err := t.NhapKetQua(r.PathValue("id"), f)
			if err != nil {
				kq = append(kq, map[string]string{"loi": cauDay(err)})
			} else {
				kq = append(kq, s)
			}
		}
		return kq, nil
	})
	co("GET /api/tt/ky/{id}/bang-diem", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		return t.BangDiem(r.PathValue("id"))
	})
	co("GET /api/tt/ky/{id}/{file}", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id := r.PathValue("id")
		switch strings.TrimSuffix(r.PathValue("file"), ".xlsx") {
		case "file-bang-diem":
			b, err := t.XuatBangDiem(id)
			return tepTra{"BangDiem_" + tenTep(id) + ".xlsx", loaiXLSX, b}, err
		case "file-dap-an":
			b, err := t.XuatDapAn(id)
			return tepTra{"DapAn_" + tenTep(id) + ".xlsx", loaiXLSX, b}, err
		}
		return nil, loi(404, "Không có trang này.")
	})
}
