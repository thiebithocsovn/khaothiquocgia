package maychu

import (
	"archive/zip"
	"bytes"
	"net/http"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/goi"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
)

type hamTT func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error)

// duongTrungTam chỉ trả lời yêu cầu từ chính máy trung tâm, vì ở đây có đề và đáp án chưa mã hóa.
func (m *MayChu) duongTrungTam(x *http.ServeMux) {
	co := func(duong string, f hamTT) {
		x.Handle(duong, m.quanTri(func(w http.ResponseWriter, r *http.Request) (any, error) {
			if !taiCho(r) {
				return nil, loi(403, "Trang trung tâm chỉ mở được ngay trên máy trung tâm.")
			}
			m.mu.RLock()
			t := m.tt
			m.mu.RUnlock()
			if t == nil {
				return nil, loi(404, "Máy này không giữ vai trò trung tâm.")
			}
			v, err := f(t, w, r)
			if err != nil {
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
	co("GET /api/tt/ky", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) { return t.CacKy() })
	co("POST /api/tt/ky", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		k, err := docKy(r)
		if err != nil {
			return nil, err
		}
		id, err := t.TaoKy(k)
		return map[string]string{"id": id}, err
	})
	co("POST /api/tt/mau", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		y := struct {
			SoEm int `json:"so_em"`
		}{30}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if y.SoEm < 1 || y.SoEm > 20000 {
			y.SoEm = 30
		}
		id, err := t.TaoMau(y.SoEm)
		return map[string]string{"id": id}, err
	})
	co("GET /api/tt/mau/{ten}", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		if r.PathValue("ten") == "cau-hoi.xlsx" {
			return tepTra{"mau-cau-hoi.xlsx", loaiXLSX, excel.MauCauHoi()}, nil
		}
		return tepTra{"mau-thi-sinh.xlsx", loaiXLSX, excel.MauThiSinh(30)}, nil
	})
	co("GET /api/tt/ky/{id}", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		return t.Ky(r.PathValue("id"))
	})
	co("PUT /api/tt/ky/{id}", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		k, err := docKy(r)
		if err != nil {
			return nil, err
		}
		return nil, t.SuaKy(k)
	})
	co("DELETE /api/tt/ky/{id}", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, t.XoaKy(r.PathValue("id"))
	})
	co("POST /api/tt/ky/{id}/cau-hoi", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := docTep(w, r, "file", 300<<20)
		if err != nil {
			return nil, err
		}
		n, err := t.NhapCauHoi(r.PathValue("id"), bytes.NewReader(f[0]))
		return map[string]int{"so": n}, err
	})
	co("GET /api/tt/ky/{id}/cau-hoi", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		return t.CauHoi(r.PathValue("id"))
	})
	co("POST /api/tt/ky/{id}/thi-sinh", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := docTep(w, r, "file", 1<<30)
		if err != nil {
			return nil, err
		}
		n, err := t.NhapThiSinh(r.PathValue("id"), bytes.NewReader(f[0]))
		return map[string]int{"so": n}, err
	})
	co("GET /api/tt/ky/{id}/phieu", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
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
		return m.phieu(tt, ts), nil
	})
	co("POST /api/tt/ky/{id}/tron", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, t.Tron(r.PathValue("id"))
	})
	co("GET /api/tt/ky/{id}/de/{ma}", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		d, a, err := t.XemDe(r.PathValue("id"), r.PathValue("ma"))
		return map[string]any{"de": d, "dap_an": a}, err
	})
	co("GET /api/tt/ky/{id}/ma", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		return t.Ma(r.PathValue("id"))
	})
	co("GET /api/tt/ky/{id}/goi/{truong}", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		id, tr := r.PathValue("id"), r.PathValue("truong")
		b, err := t.Goi(id, tr)
		return tepTra{"GoiDe_" + tenTep(tr) + "_" + tenTep(id) + ".goide", "application/octet-stream", b}, err
	})
	co("GET /api/tt/ky/{id}/moi-goi.zip", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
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
	co("POST /api/tt/ky/{id}/ket-qua", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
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
	co("GET /api/tt/ky/{id}/bang-diem", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
		return t.BangDiem(r.PathValue("id"))
	})
	co("GET /api/tt/ky/{id}/{file}", func(t *trungtam.TrungTam, w http.ResponseWriter, r *http.Request) (any, error) {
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
