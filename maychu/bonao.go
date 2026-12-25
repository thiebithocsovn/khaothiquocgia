package maychu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/bonao"
	"github.com/thiebithocsovn/khaothiquocgia/excel"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
	"github.com/thiebithocsovn/khaothiquocgia/word"
)

/*
Bộ não đề thi trên web giáo viên: bản đồ chương trình, ma trận, soạn và duyệt câu, phân tích sau thi.

Quyền: người tạo bản đồ, quản trị trường của người đó và quản trị hệ thống làm được mọi việc. Bản đồ được chia sẻ thì giáo viên
cùng trường lập ma trận, soạn và duyệt câu được, nhưng không sửa phần chương trình.
*/

type hamBN func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error)
type hamBD func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error)

func loiBN(err error) error {
	var l loiHTTP
	switch {
	case err == nil:
		return nil
	case errors.As(err, &l):
		return l
	case errors.Is(err, bonao.ErrBanCu):
		return loi(409, cauDay(err))
	}
	return loi(400, cauDay(err))
}

func (m *MayChu) dungBanDo(n nguoiDung, chu string, chiaSe bool) (dung, sua bool) {
	ch := m.CauHinh()
	sua = ch.laChuDe(n, chu)
	tr := ch.truongCuaNguoi(chu)
	return sua || chiaSe && tr != "" && tr == n.TaiKhoan.Truong, sua
}

const thanBN = 8 << 20 // bản đồ cả năm và phần AI trả lời dài hơn yêu cầu thường

func docJSONLon(w http.ResponseWriter, r *http.Request, v any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return loi(415, "Yêu cầu không đúng dạng.")
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, thanBN)).Decode(v); err != nil {
		return loi(400, "Yêu cầu không đọc được.")
	}
	return nil
}

// docBangChuongTrinh đọc bảng từ file Word hoặc Excel của giáo viên.
func docBangChuongTrinh(b []byte) ([][][]string, error) {
	switch {
	case bytes.HasPrefix(b, []byte("%PDF")):
		return nil, loi(400, "Phần mềm chưa đọc được PDF. Mở file bằng Word, chọn Lưu thành và lưu dạng .docx rồi nạp lại.")
	case bytes.HasPrefix(b, []byte("\xd0\xcf\x11\xe0")):
		return nil, loi(400, "Đây là file kiểu cũ (.doc hoặc .xls). Mở bằng Word hoặc Excel, chọn Lưu thành và lưu dạng .docx hoặc .xlsx rồi nạp lại.")
	case word.LaWord(b):
		return word.DocBang(b)
	}
	return excel.DocMoiBang(bytes.NewReader(b))
}

var reMoHinh = regexp.MustCompile(`^[a-z0-9][a-z0-9.\-]{2,59}$`)

func (m *MayChu) duongBoNao(x *http.ServeMux) {
	co := func(duong string, f hamBN) {
		x.Handle(duong, m.gv(func(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
			m.mu.RLock()
			k, vai := m.bn, m.ch.Vai
			m.mu.RUnlock()
			if k == nil {
				return nil, loi(404, "Máy này không dùng để soạn đề.")
			}
			if vai == VaiTrungTam && !taiCho(r) {
				return nil, loi(403, "Trang trung tâm chỉ mở được ngay trên máy trung tâm.")
			}
			v, err := f(k, n, w, r)
			return v, loiBN(err)
		}))
	}
	doc := func(k *bonao.BoNao, n nguoiDung, id string, canSua bool) (*bonao.BanDo, error) {
		b, err := k.DocBanDo(id)
		if err != nil {
			return nil, loi(404, cauDay(err))
		}
		dung, sua := m.dungBanDo(n, b.Chu, b.ChiaSe)
		if !dung || canSua && !sua {
			return nil, loi(403, "Bản đồ chương trình này của giáo viên khác.")
		}
		return b, nil
	}
	bd := func(duong string, canSua bool, f hamBD) {
		co(duong, func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
			b, err := doc(k, n, r.PathValue("id"), canSua)
			if err != nil {
				return nil, err
			}
			return f(k, n, b, w, r)
		})
	}
	dot := func(duong string, f func(k *bonao.BoNao, n nguoiDung, d *bonao.Dot, w http.ResponseWriter, r *http.Request) (any, error)) {
		co(duong, func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
			d, err := k.DocDot(r.PathValue("dot"))
			if err != nil {
				return nil, loi(404, cauDay(err))
			}
			if _, err := doc(k, n, d.BanDo, false); err != nil {
				return nil, err
			}
			return f(k, n, d, w, r)
		})
	}

	// ---- Bản đồ ----
	co("GET /api/bn", func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		het, err := k.CacBanDo()
		if err != nil {
			return nil, err
		}
		type muc struct {
			bonao.TomTatBanDo
			ChuTen string `json:"chu_ten,omitempty"`
			Sua    bool   `json:"sua"`
		}
		ch, ds := m.CauHinh(), []muc{}
		for _, x := range het {
			dung, sua := m.dungBanDo(n, x.Chu, x.ChiaSe)
			if !dung {
				continue
			}
			y := muc{TomTatBanDo: x, Sua: sua}
			for i := range ch.TaiKhoan {
				if ch.TaiKhoan[i].ID == x.Chu && x.Chu != n.ID {
					y.ChuTen = ch.TaiKhoan[i].Ten
				}
			}
			ds = append(ds, y)
		}
		c, err := k.CaiDat()
		return map[string]any{"ds": ds, "co_ai": c.Khoa != "", "quan_tri": n.QuanTri()}, err
	})
	co("GET /api/bn/mau.xlsx", func(*bonao.BoNao, nguoiDung, http.ResponseWriter, *http.Request) (any, error) {
		return tepTra{"mau-chuong-trinh.xlsx", loaiXLSX, bonao.MauExcel()}, nil
	})
	co("POST /api/bn/ban-do", func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Mon string `json:"mon"`
			Lop string `json:"lop"`
			Ten string `json:"ten"`
			Mau bool   `json:"mau"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		b := &bonao.BanDo{Mon: y.Mon, Lop: y.Lop, Ten: y.Ten}
		if y.Mau {
			b = bonao.BanDoMau()
		}
		b.Chu = n.ID
		if err := k.LuuBanDo(b); err != nil {
			return nil, err
		}
		return map[string]string{"id": b.ID}, nil
	})
	bd("GET /api/bn/ban-do/{id}", false, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		_, sua := m.dungBanDo(n, b.Chu, b.ChiaSe)
		c, err := k.CaiDat()
		return struct {
			*bonao.BanDo
			Sua     bool        `json:"sua"`
			CoAI    bool        `json:"co_ai"`
			QuanTri bool        `json:"quan_tri"`
			Khung   bonao.Khung `json:"khung"`
		}{b, sua, c.Khoa != "", n.QuanTri(), bonao.KhungChuan()}, err
	})
	bd("PUT /api/bn/ban-do/{id}", true, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		moi := *b
		moi.Ban, moi.YC, moi.Bai = 0, nil, nil
		if err := docJSONLon(w, r, &moi); err != nil {
			return nil, err
		}
		moi.ID, moi.Chu, moi.So = b.ID, b.Chu, max(b.So, moi.So)
		err := k.LuuBanDo(&moi)
		return moi, err
	})
	bd("DELETE /api/bn/ban-do/{id}", true, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		m.ghiQT(n, m.truongCua(b.Chu), "bn_xoa", b.Mon+" "+b.Lop)
		return nil, k.XoaBanDo(b.ID)
	})
	// Nạp một hay nhiều file cùng lúc. Lần đầu chỉ đọc để xem trước; có luu=1 mới ghi. them=1: file chỉ là một phần.
	bd("POST /api/bn/ban-do/{id}/tep", true, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		fs, err := docTep(w, r, "file", 100<<20)
		if err != nil {
			return nil, err
		}
		var bs [][][]string
		for _, f := range fs {
			x, err := docBangChuongTrinh(f)
			if err != nil {
				return nil, err
			}
			bs = append(bs, x...)
		}
		nap := b.Nap
		if r.URL.Query().Get("them") == "1" {
			nap = b.NapThem
		}
		kq, err := nap(bs)
		if err != nil {
			return nil, err
		}
		noi := b.GoiYNoi()
		luu := r.URL.Query().Get("luu") == "1"
		if luu {
			if err := k.LuuBanDo(b); err != nil {
				return nil, err
			}
		}
		return struct {
			bonao.KetNap
			Noi   int            `json:"noi"` // số yêu cầu máy tự xếp vào bài, cần giáo viên xác nhận
			DaLuu bool           `json:"da_luu"`
			Xem   []bonao.YeuCau `json:"xem"`
			Bai   []bonao.Bai    `json:"bai"`
		}{kq, noi, luu, b.YC[:min(len(b.YC), 8)], b.Bai[:min(len(b.Bai), 8)]}, nil
	})
	bd("POST /api/bn/ban-do/{id}/noi", true, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			AI bool `json:"ai"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		so := 0
		var err error
		if y.AI {
			nc, huy := context.WithTimeout(r.Context(), 10*time.Minute)
			defer huy()
			so, err = k.NoiAI(nc, n.ID, b)
		} else {
			so = b.GoiYNoi()
		}
		if so > 0 {
			err = errors.Join(err, k.LuuBanDo(b))
		}
		return map[string]int{"so": so}, err
	})

	// ---- Ma trận ----
	traMT := func(b *bonao.BanDo, mt bonao.MaTran) any {
		return map[string]any{"ma_tran": mt, "tong": mt.Tong(), "bang": b.Bang(mt)}
	}
	bd("POST /api/bn/ban-do/{id}/ma-tran", false, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Bai   []string    `json:"bai"`
			Khung bonao.Khung `json:"khung"`
			O     []bonao.O   `json:"o"` // có thì chỉ kiểm và cộng lại sau khi giáo viên sửa
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if len(y.O) > 0 {
			mt := bonao.MaTran{O: y.O, CanhBao: []string{}}
			if err := b.KiemMaTran(&mt); err != nil {
				return nil, err
			}
			b.Xep(&mt)
			return traMT(b, mt), nil
		}
		mt, err := b.LapMaTran(y.Bai, y.Khung)
		if err != nil {
			return nil, err
		}
		return traMT(b, mt), nil
	})
	bd("POST /api/bn/ban-do/{id}/xuat", false, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Ten string    `json:"ten"`
			O   []bonao.O `json:"o"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		mt := bonao.MaTran{O: y.O}
		if err := b.KiemMaTran(&mt); err != nil {
			return nil, err
		}
		b.Xep(&mt)
		if y.Ten = gonChu(y.Ten); y.Ten == "" || len([]rune(y.Ten)) > 150 {
			y.Ten = "Đề kiểm tra"
		}
		return tepTra{"ma-tran-dac-ta.docx", loaiDOCX, b.XuatWord(mt, y.Ten)}, nil
	})

	// ---- Soạn ----
	bd("POST /api/bn/ban-do/{id}/dot", false, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			O      []bonao.O `json:"o"`
			TuChay bool      `json:"tu_chay"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if d, err := k.DotMoiNhat(b.ID); err != nil {
			return nil, err
		} else if d != nil && d.TrangThai == "chay" {
			return nil, loi(409, "Đang có một đợt soạn chạy cho bản đồ này. Chờ xong hoặc bấm dừng rồi mới soạn đợt khác.")
		}
		id, err := k.TaoDot(b, n.ID, y.O, y.TuChay)
		return map[string]string{"id": id}, err
	})
	bd("GET /api/bn/ban-do/{id}/dot", false, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		d, err := k.DotMoiNhat(b.ID)
		return map[string]any{"dot": d}, err
	})
	dot("GET /api/bn/dot/{dot}", func(k *bonao.BoNao, n nguoiDung, d *bonao.Dot, w http.ResponseWriter, r *http.Request) (any, error) {
		return d, nil
	})
	dot("POST /api/bn/dot/{dot}/lenh", func(k *bonao.BoNao, n nguoiDung, d *bonao.Dot, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Lenh string `json:"lenh"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		return nil, k.LenhDot(d.ID, y.Lenh)
	})
	dot("GET /api/bn/dot/{dot}/loi-nhac", func(k *bonao.BoNao, n nguoiDung, d *bonao.Dot, w http.ResponseWriter, r *http.Request) (any, error) {
		s, err := k.LoiNhac(d.ID, r.URL.Query().Get("buoc"))
		return map[string]string{"chu": s}, err
	})
	dot("POST /api/bn/dot/{dot}/dan", func(k *bonao.BoNao, n nguoiDung, d *bonao.Dot, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Buoc string `json:"buoc"`
			Chu  string `json:"chu"`
		}
		if err := docJSONLon(w, r, &y); err != nil {
			return nil, err
		}
		return k.NhanDan(d.ID, y.Buoc, y.Chu)
	})

	// ---- Kho và duyệt ----
	bd("GET /api/bn/ban-do/{id}/kho", false, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		ds, err := k.CacCau(b.ID, r.URL.Query().Get("tt"))
		for i := range ds {
			ds[i].Thao = nil
		}
		return map[string]any{"ds": ds}, err
	})
	bd("POST /api/bn/ban-do/{id}/cau", false, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Viec string  `json:"viec"`
			ID   string  `json:"id"`
			Cau  *CauHoi `json:"cau"`
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			return nil, loi(415, "Yêu cầu không đúng dạng.")
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 24<<20)).Decode(&y); err != nil {
			return nil, loi(400, "Câu hỏi không đọc được, hoặc các hình trong câu quá lớn.")
		}
		if y.Cau != nil {
			if err := kiemHinh(*y.Cau); err != nil {
				return nil, err
			}
		}
		return k.Duyet(b.ID, y.ID, y.Viec, n.Ten, y.Cau)
	})
	// Đưa câu đã duyệt vào một đề mới, hoặc nối vào đề đang soạn.
	bd("POST /api/bn/ban-do/{id}/vao-de", false, func(k *bonao.BoNao, n nguoiDung, b *bonao.BanDo, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Cau []string `json:"cau"`
			Ky  string   `json:"ky"`
			Ten string   `json:"ten"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		kho, err := k.CacCau(b.ID, bonao.DaDuyet)
		if err != nil {
			return nil, err
		}
		var ds []CauHoi
		for _, l := range bonao.CacLoaiMT {
			for _, id := range y.Cau {
				if i := slices.IndexFunc(kho, func(c bonao.CauKho) bool { return c.ID == id && c.Cau.Loai == l }); i >= 0 {
					c := kho[i].Cau
					c.ID, c.Lan, c.Kho = "", 0, id
					ds = append(ds, c)
				}
			}
		}
		if len(ds) == 0 || len(ds) != len(y.Cau) {
			return nil, loi(400, "Chỉ câu đã duyệt mới vào được đề. Duyệt hết các câu đã chọn rồi làm lại.")
		}
		m.mu.RLock()
		t := m.tt
		m.mu.RUnlock()
		if y.Ky == "" {
			g := time.Now().AddDate(0, 0, 1)
			ten := gonChu(y.Ten)
			if ten == "" {
				ten = "Kiểm tra " + b.Mon + " " + b.Lop
			}
			if y.Ky, err = t.TaoKy(trungtam.KyThi{Chu: n.ID, Ten: ten, Mon: b.Mon + " " + b.Lop, GioDuKien: time.Date(g.Year(), g.Month(), g.Day(), 7, 30, 0, 0, g.Location()), ThoiLuong: 90 * 60, SoMaDe: 4, MaDeDau: 101,
				CaiDat: CaiDat{LoaiHinh: TaiTruong, Thang10: true, Phieu: PhieuNop{TuIn: true, InDapAn: true, InCauHoi: true}}}); err != nil {
				return nil, err
			}
		} else {
			chu, err := t.Chu(y.Ky)
			if err != nil {
				return nil, err
			}
			if ch := m.CauHinh(); !ch.laChuDe(n, chu) {
				return nil, loi(403, "Kỳ thi này của giáo viên khác.")
			}
			if len(m.caCuaKy(y.Ky)) > 0 {
				return nil, loi(400, "Kỳ thi của đề này đang mở. Đóng kỳ thi trước rồi mới thêm câu được.")
			}
			m.boDuyet(y.Ky)
		}
		if err := t.ThemCauHoi(y.Ky, ds, true); err != nil {
			return nil, err
		}
		return map[string]any{"ky": y.Ky, "so": len(ds)}, k.NoiKy(y.Ky, b.ID)
	})

	// ---- Sau khi thi ----
	ky := func(duong string, f func(k *bonao.BoNao, n nguoiDung, t *trungtam.TrungTam, id string, w http.ResponseWriter, r *http.Request) (any, error)) {
		co(duong, func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
			m.mu.RLock()
			t := m.tt
			m.mu.RUnlock()
			id := r.PathValue("ky")
			chu, err := t.Chu(id)
			if err != nil {
				return nil, loi(404, cauDay(err))
			}
			if ch := m.CauHinh(); !ch.laChuDe(n, chu) {
				return nil, loi(403, "Kỳ thi này của giáo viên khác.")
			}
			return f(k, n, t, id, w, r)
		})
	}
	ky("GET /api/bn/ky/{ky}/phan-tich", func(k *bonao.BoNao, n nguoiDung, t *trungtam.TrungTam, id string, w http.ResponseWriter, r *http.Request) (any, error) {
		cau, err := t.CauHoi(id)
		if err != nil {
			return nil, err
		}
		bai, err := t.BaiTheoGoc(id)
		if err != nil {
			return nil, err
		}
		p := bonao.PhanTich(cau, bai)
		cs := map[string]bonao.ChiSo{}
		for _, c := range p.Cau {
			if c.Kho != "" && c.So > 0 {
				cs[c.Kho] = c.ChiSo
			}
		}
		if len(cs) > 0 {
			if err := k.GhiChiSo(id, cs); err != nil {
				return nil, err
			}
		}
		type dongYC struct {
			bonao.KetYC
			Chu   string `json:"chu"`
			ChuDe string `json:"chu_de"`
		}
		yc, banDo := []dongYC{}, k.KyDung(id)
		b, _ := k.DocBanDo(banDo)
		for _, y := range p.YC {
			d := dongYC{KetYC: y}
			if b != nil {
				if z := b.TimYC(y.YC); z != nil {
					d.Chu, d.ChuDe = z.Chu, z.ChuDe
				}
			}
			yc = append(yc, d)
		}
		return map[string]any{"so_bai": p.SoBai, "it_bai": p.ItBai, "chua_gan": p.ChuaGan, "cau": p.Cau, "yc": yc, "ban_do": banDo}, nil
	})
	// Gắn yêu cầu cần đạt cho đề có sẵn. ai=true chỉ trả về đề xuất, chưa lưu.
	ky("POST /api/bn/ky/{ky}/gan", func(k *bonao.BoNao, n nguoiDung, t *trungtam.TrungTam, id string, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			BanDo string             `json:"ban_do"`
			AI    bool               `json:"ai"`
			Gan   map[string][]GanYC `json:"gan"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		b, err := doc(k, n, y.BanDo, false)
		if err != nil {
			return nil, err
		}
		if y.AI {
			cau, err := t.CauHoi(id)
			if err != nil {
				return nil, err
			}
			nc, huy := context.WithTimeout(r.Context(), 10*time.Minute)
			defer huy()
			g, err := k.GanAI(nc, n.ID, b, cau)
			return map[string]any{"gan": g}, err
		}
		for _, g := range y.Gan {
			for _, x := range g {
				if b.TimYC(x.YC) == nil {
					return nil, loi(400, "Có mã yêu cầu cần đạt không thuộc bản đồ đã chọn.")
				}
			}
		}
		if err := t.GanYC(id, y.Gan); err != nil {
			return nil, err
		}
		return nil, k.NoiKy(id, b.ID)
	})

	// ---- Cài đặt AI, chỉ quản trị ----
	qt := func(f hamBN) hamBN {
		return func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
			if !n.QuanTri() {
				return nil, loi(403, "Việc này chỉ quản trị làm được.")
			}
			return f(k, n, w, r)
		}
	}
	co("GET /api/bn/cai-dat", qt(func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		c, err := k.CaiDat()
		if err != nil {
			return nil, err
		}
		d, err := k.DaDung()
		cuoi := ""
		if len(c.Khoa) > 12 {
			cuoi = c.Khoa[len(c.Khoa)-4:]
		}
		return map[string]any{"co_khoa": c.Khoa != "", "khoa_cuoi": cuoi, "soan": c.Soan, "giai": c.Giai, "han_muc": c.HanMuc, "dia_chi": c.DiaChi, "da_dung": d}, err
	}))
	co("POST /api/bn/cai-dat", qt(func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Khoa    string   `json:"khoa"`
			XoaKhoa bool     `json:"xoa_khoa"`
			Soan    *string  `json:"soan"`
			Giai    *string  `json:"giai"`
			DiaChi  *string  `json:"dia_chi"`
			HanMuc  *float64 `json:"han_muc"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		c, err := k.CaiDat()
		if err != nil {
			return nil, err
		}
		if y.Khoa = strings.TrimSpace(y.Khoa); y.Khoa != "" {
			if len(y.Khoa) < 16 || len(y.Khoa) > 400 || strings.IndexFunc(y.Khoa, func(r rune) bool { return r <= ' ' || r > '~' }) >= 0 {
				return nil, loi(400, "Khóa AI không đúng dạng. Chép lại trọn khóa từ trang của nhà cung cấp.")
			}
			c.Khoa = y.Khoa
		}
		if y.XoaKhoa {
			c.Khoa = ""
		}
		dat(&c.Soan, y.Soan)
		dat(&c.Giai, y.Giai)
		dat(&c.DiaChi, y.DiaChi)
		dat(&c.HanMuc, y.HanMuc)
		for _, s := range []string{c.Soan, c.Giai} {
			if s != "" && !reMoHinh.MatchString(s) {
				return nil, loi(400, "Tên mô hình AI không hợp lệ.")
			}
		}
		if c.HanMuc < 0 || c.HanMuc > 100000 {
			return nil, loi(400, "Hạn mức không hợp lệ.")
		}
		if c.DiaChi = strings.TrimSpace(c.DiaChi); c.DiaChi != "" {
			u, err := url.Parse(c.DiaChi)
			if err != nil || u.Host == "" || u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")) {
				return nil, loi(400, "Địa chỉ cổng AI phải bắt đầu bằng https://.")
			}
		}
		if err := k.LuuCaiDat(c); err != nil {
			return nil, err
		}
		m.ghiQT(n, "", "bn_cai_dat", map[bool]string{true: "đổi khóa AI", false: "đổi cài đặt AI"}[y.Khoa != "" || y.XoaKhoa])
		return nil, nil
	}))
	co("POST /api/bn/cai-dat/thu", qt(func(k *bonao.BoNao, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		nc, huy := context.WithTimeout(r.Context(), 2*time.Minute)
		defer huy()
		return nil, k.ThuKhoa(nc, n.ID)
	}))
}

func (m *MayChu) truongCua(nguoi string) string {
	ch := m.CauHinh()
	return ch.truongCuaNguoi(nguoi)
}

func kiemHinh(c CauHoi) error {
	hinh := []string{c.Anh}
	for _, p := range slices.Concat(c.PhuongAn, c.Phai, c.Y) {
		hinh = append(hinh, p.Anh)
	}
	for _, a := range hinh {
		if !AnhHopLe(a) {
			return loi(400, "Hình không dùng được: chọn PNG hoặc JPG, nhỏ hơn 1,5 MB.")
		}
	}
	return nil
}
