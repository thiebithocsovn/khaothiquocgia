package maychu

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
)

// Một đề gán cho nhiều lớp. Mỗi lớp là một ca riêng: mã kỳ thi riêng, giáo viên mở đề vào tiết của lớp đó, chấm riêng.
// Điểm của mọi lớp gộp về một bảng ở kỳ thi gốc.

// caTheoLop cho biết kỳ thi này mở ca theo từng lớp.
func (m *MayChu) caTheoLop(k *trungtam.KyThi) bool {
	if len(k.Truong) > 1 {
		return false
	}
	return k.CaiDat.TheoLop && len(k.Lop) > 1 || slices.ContainsFunc(m.caCuaKy(k.ID), func(x mucCa) bool { return len(x.CacLop) > 0 })
}

func coLop(ds []string, lop string) bool {
	return slices.ContainsFunc(ds, func(x string) bool { return trungtam.KhoaLop(x) == trungtam.KhoaLop(lop) })
}

// lopChuaMo trả về phần của từng lớp chưa có ca, trong các lớp được chọn.
func (m *MayChu) lopChuaMo(k *trungtam.KyThi, goc phanCa, chon []string) (ds []phanCa) {
	var daMo []string
	for _, x := range m.caCuaKy(k.ID) {
		daMo = append(daMo, x.CacLop...)
	}
	for _, l := range k.Lop {
		if coLop(daMo, l.Ten) || len(chon) > 0 && !coLop(chon, l.Ten) {
			continue
		}
		p := goc
		v := sha256.Sum256([]byte(trungtam.KhoaLop(l.Ten)))
		p.Ky, p.Lop, p.SoEm = k.ID+"l"+hex.EncodeToString(v[:4]), []string{l.Ten}, l.SoEm
		ds = append(ds, p)
	}
	return
}

// tachCaTheoLop: ca đã mở khi đề còn chung một mã thì từ nay là ca của các lớp có lúc đó, để lớp gán thêm có ca riêng.
func (m *MayChu) tachCaTheoLop(id string, lop []trungtam.LopThi) error {
	return m.suaChung(func(ch *CauHinh) error {
		t := ch.Ca[id]
		if m.ca[id] == nil && t.Cat == nil || t.Goc != "" || len(t.CacLop) > 0 {
			return nil
		}
		t.Goc = id
		for _, l := range lop {
			t.CacLop = append(t.CacLop, l.Ten)
		}
		ch.Ca = maps.Clone(ch.Ca)
		ch.Ca[id] = t
		return nil
	})
}

func (m *MayChu) duongLop(co func(string, hamTT)) {
	// them gán thêm lớp vào kỳ thi, kể cả khi lớp khác đang thi hoặc đã thi xong.
	them := func(t *trungtam.TrungTam, id string, ds []ThiSinh, doiSBD bool) (any, error) {
		k, err := t.Ky(id)
		if err != nil {
			return nil, err
		}
		if err := t.ThemLop(id, ds, doiSBD); err != nil {
			var e *trungtam.TrungSBD
			if errors.As(err, &e) {
				return nil, loiHTTP{ma: 409, loi: cauDay(err), them: map[string]any{"ly_do": "trung_sbd", "lop": e.Lop, "cu": e.SBD, "moi": e.Moi}}
			}
			return nil, err
		}
		m.boDuyet(id)
		if len(k.Lop) > 0 {
			if err := m.tachCaTheoLop(id, k.Lop); err != nil {
				return nil, err
			}
		}
		return map[string]int{"so": len(ds)}, nil
	}
	co("POST /api/tt/ky/{id}/them-lop", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := docTep(w, r, "file", 1<<30)
		if err != nil {
			return nil, err
		}
		x, err := excel.DocThiSinh(bytes.NewReader(f[0]))
		if err != nil {
			return nil, err
		}
		ds := make([]ThiSinh, len(x))
		ma := ""
		for i := range x {
			ds[i] = x[i].ThiSinh
			if ma == "" {
				ma = ds[i].Truong
			} else if ds[i].Truong != "" && ds[i].Truong != ma {
				return nil, loi(400, "File có học sinh của nhiều trường. Gán theo lớp chỉ dùng cho một trường.")
			}
		}
		return them(t, r.PathValue("id"), ds, r.URL.Query().Get("doi_sbd") == "1")
	})
	co("GET /api/tt/ky/{id}/lop-cu", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		return t.LopTruocDay(n.ID, r.PathValue("id"))
	})
	co("POST /api/tt/ky/{id}/gan-lop", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Tu []struct {
				Ky  string `json:"ky"`
				Lop string `json:"lop"`
			} `json:"tu"`
			DoiSBD bool `json:"doi_sbd"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if len(y.Tu) == 0 || len(y.Tu) > 60 {
			return nil, loi(400, "Chọn từ 1 đến 60 lớp.")
		}
		ch := m.CauHinh()
		var ds []ThiSinh
		for _, x := range y.Tu {
			chu, err := t.Chu(x.Ky)
			if err != nil {
				return nil, loi(404, "Kỳ thi có danh sách lớp này vừa bị xóa.")
			}
			if !ch.laChuDe(n, chu) {
				return nil, loi(403, "Danh sách lớp này của giáo viên khác.")
			}
			em, err := t.ThiSinhLop(x.Ky, x.Lop)
			if err != nil {
				return nil, err
			}
			for _, s := range em {
				s.MaDe, s.MaRieng, s.Truong = "", "", "" // mã đề và mã riêng là của kỳ thi trước
				ds = append(ds, s)
			}
		}
		return them(t, r.PathValue("id"), ds, y.DoiSBD)
	})
	co("POST /api/tt/ky/{id}/bo-lop", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id := r.PathValue("id")
		var y struct {
			Lop string `json:"lop"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		for _, x := range m.caCuaKy(id) {
			if len(x.CacLop) == 0 || coLop(x.CacLop, y.Lop) {
				return nil, loi(400, "Lớp "+strings.TrimSpace(y.Lop)+" đã mở kỳ thi. Đóng kỳ thi của lớp đó trước rồi mới bỏ được.")
			}
		}
		if err := t.BoLop(id, y.Lop); err != nil {
			return nil, err
		}
		m.boDuyet(id)
		return nil, nil
	})
}
