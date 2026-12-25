package maychu

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/may"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
	"github.com/thiebithocsovn/khaothiquocgia/word"
)

/*
Trang soạn ca thi, chấm tay và phiếu nộp bài.

Localhost và trang GitHub cùng dẫn vào một máy chủ, nên chỉ có một bản dữ liệu. Mỗi cửa sổ gửi riêng trường vừa sửa và hỏi
“dấu” của ca thi vài giây một lần; dấu đổi nghĩa là cửa sổ khác vừa sửa, trang đọc lại phần của mình.
*/

const loaiDOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

// dauKy tóm tắt trạng thái của một kỳ thi: đổi đề, đổi thông tin, mở ca hay duyệt ca đều làm dấu đổi.
func (m *MayChu) dauKy(id string, ban int64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d", ban)
	for _, x := range m.caCuaKy(id) {
		fmt.Fprintf(&b, "|%s:%s:%s", x.Ky, x.TrangThai, x.Ma)
	}
	if p, co := m.CauHinh().Duyet[id]; co {
		fmt.Fprintf(&b, "|%s:%d", p.TrangThai, p.Luc)
	}
	return b.String()
}

func (m *MayChu) sanSang(k *trungtam.KyThi) []trungtam.MucSanSang {
	ds := k.SanSang(time.UnixMilli(m.gio()), m.tenTruongIn(k))
	if k.SoLoai[ThucHanh] > 0 {
		if con, err := conTrong(m.thuMuc); err == nil && con < itDia {
			ds = append(ds, trungtam.MucSanSang{Kieu: "canh", Chu: fmt.Sprintf("Ổ đĩa máy chủ chỉ còn %d GB. Mỗi tệp thực hành có thể tới 1 GB, nên dọn bớt ổ đĩa trước khi thi.", con>>30), Den: "cau-hoi"})
		}
	}
	return ds
}

const itDia = 20 << 30 // ổ đĩa còn ít hơn chừng này thì nhắc trước khi mở ca có câu thực hành

var conTrong = may.ConTrong // đổi được khi kiểm thử

// tenTruongIn là tên trường in trên phiếu khi giáo viên không tự nhập.
func (m *MayChu) tenTruongIn(k *trungtam.KyThi) string {
	ch := m.CauHinh()
	if t := timTruong(ch.Truong, ch.truongCuaNguoi(k.Chu)); t != nil && t.Ten != tenTruongTam {
		return t.Ten
	}
	if ch.TrangChu.TenTruong != "" || len(k.Truong) != 1 {
		return ch.TrangChu.TenTruong
	}
	return k.Truong[0].Ten
}

// linkGiaoVien là đường vào đúng ca thi này từ trang chủ.
func (m *MayChu) linkGiaoVien(id string) map[string]any {
	d := strings.TrimPrefix(m.diaChiInternet(), "https://")
	khop := d != "" && m.gitHub.dangGhi() == d
	link := trangChu + "giao-vien/"
	if d != "" && !khop {
		link += "?may=" + d
	}
	return map[string]any{"link": link + "#/thi/" + id, "dia_chi": d, "khop": khop, "tam": d != "" && m.CauHinh().DiaChiNgoai == ""}
}

// moCaCanXacNhan trả lỗi khi còn chỗ chặn, hoặc còn cảnh báo mà giáo viên chưa xác nhận.
func (m *MayChu) moCaCanXacNhan(k *trungtam.KyThi, xacNhan bool) error {
	var loiDau, canh []string
	for _, x := range m.sanSang(k) {
		if x.Kieu == "loi" {
			loiDau = append(loiDau, x.Chu)
		} else {
			canh = append(canh, x.Chu)
		}
	}
	if len(loiDau) > 0 {
		return loi(400, "Chưa mở được kỳ thi. "+strings.Join(loiDau, " "))
	}
	if len(canh) > 0 && !xacNhan {
		return loiHTTP{ma: 409, loi: "Còn cảnh báo cần xác nhận trước khi mở kỳ thi.", them: map[string]any{"canh_bao": canh}}
	}
	return nil
}

func (m *MayChu) duongSoan(co func(string, hamTT)) {
	// Bản nháp mới, kèm các lựa chọn mặc định của trang soạn.
	co("POST /api/tt/nhap", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			GioDuKien time.Time `json:"gio_du_kien"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if y.GioDuKien.IsZero() {
			y.GioDuKien = time.Now()
		}
		id, err := t.TaoKy(trungtam.KyThi{Chu: n.ID, Ten: "Kỳ thi mới", GioDuKien: y.GioDuKien, ThoiLuong: 45 * 60, SoMaDe: 4, MaDeDau: 101,
			CaiDat: CaiDat{LoaiHinh: TaiTruong, Thang10: true, Phieu: PhieuNop{TuIn: true, InDapAn: true, InCauHoi: true}}})
		return map[string]string{"id": id}, err
	})
	co("GET /api/tt/ky/{id}/dau", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id := r.PathValue("id")
		b, err := t.Ban(id)
		return map[string]any{"dau": m.dauKy(id, b), "git_hub": m.linkGiaoVien(id)}, err
	})
	// Chỉ nhận các trường vừa sửa; trường không gửi thì giữ nguyên.
	co("PATCH /api/tt/ky/{id}", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id := r.PathValue("id")
		var y struct {
			Ten       *string         `json:"ten"`
			Mon       *string         `json:"mon"`
			GioDuKien *time.Time      `json:"gio_du_kien"`
			Phut      *int64          `json:"phut"`
			SoMaDe    *int            `json:"so_ma_de"`
			MaDeDau   *int            `json:"ma_de_dau"`
			CaiDat    json.RawMessage `json:"cai_dat"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		dangMo := len(m.caCuaKy(id)) > 0
		muc, err := t.SuaMot(id, func(k *trungtam.KyThi) error {
			cu := *k
			dat(&k.Ten, y.Ten)
			dat(&k.Mon, y.Mon)
			dat(&k.GioDuKien, y.GioDuKien)
			dat(&k.SoMaDe, y.SoMaDe)
			dat(&k.MaDeDau, y.MaDeDau)
			if y.Phut != nil {
				k.ThoiLuong = *y.Phut * 60
			}
			if len(y.CaiDat) > 0 {
				if err := json.Unmarshal(y.CaiDat, &k.CaiDat); err != nil {
					return errors.New("cài đặt không đúng dạng")
				}
				k.CaiDat.Phieu.Truong, k.CaiDat.Phieu.GiamThi = gonChu(k.CaiDat.Phieu.Truong), gonChu(k.CaiDat.Phieu.GiamThi)
			}
			if cd := cu.CaiDat; dangMo {
				cd.Phieu = k.CaiDat.Phieu
				if y.Ten != nil || y.Mon != nil || y.GioDuKien != nil || y.Phut != nil || y.SoMaDe != nil || y.MaDeDau != nil || cd != k.CaiDat {
					return loi(400, "Kỳ thi của đề này đang mở. Đóng kỳ thi trước rồi mới sửa được. Riêng khung Biên bản làm bài vẫn sửa được.")
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		if muc == trungtam.DoiThongTin {
			m.boDuyet(id)
		}
		return m.tomTatKy(t, id)
	})
	co("POST /api/tt/ky/{id}/cau", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		id := r.PathValue("id")
		var y struct {
			Viec string `json:"viec"`
			ID   string `json:"id"`
			Buoc int    `json:"buoc"`
			Ep   bool   `json:"ep"`
			Cau  CauHoi `json:"cau"`
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			return nil, loi(415, "Yêu cầu không đúng dạng.")
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 24<<20)).Decode(&y); err != nil { // câu có hình nên lớn hơn yêu cầu thường
			return nil, loi(400, "Câu hỏi không đọc được, hoặc các hình trong câu quá lớn.")
		}
		var err error
		switch y.Viec {
		case "luu":
			y.Cau, err = t.LuuCau(id, y.Cau, y.Ep)
		case "xoa":
			err = t.XoaCau(id, y.ID)
		case "chep":
			err = t.ChepCau(id, y.ID)
		case "chuyen":
			err = t.ChuyenCau(id, y.ID, max(-1, min(y.Buoc, 1)))
		case "xoa_het":
			err = t.XoaMoiCau(id)
		default:
			err = loi(400, "Không có việc này.")
		}
		switch {
		case errors.Is(err, trungtam.ErrCauDaSua):
			return nil, loiHTTP{ma: 409, loi: cauDay(err), them: map[string]any{"ly_do": "da_sua"}}
		case errors.Is(err, trungtam.ErrCauDaXoa):
			return nil, loiHTTP{ma: 409, loi: cauDay(err), them: map[string]any{"ly_do": "da_xoa"}}
		case err != nil:
			return nil, err
		}
		return m.tomTatKy(t, id)
	})
	co("POST /api/tt/ky/{id}/cau-hoi", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := docTep(w, r, "file", 300<<20)
		if err != nil {
			return nil, err
		}
		var ds []CauHoi
		ghiChu := []string{}
		if word.LaWord(f[0]) {
			ds, ghiChu, err = word.Doc(f[0])
		} else {
			ds, err = excel.DocCauHoi(bytes.NewReader(f[0]))
		}
		if err != nil {
			return nil, err
		}
		for i := range ds {
			ds[i] = GonCau(ds[i])
		}
		if r.URL.Query().Get("xem") == "1" {
			return xemTruocCau(ds, ghiChu), nil
		}
		if s := r.FormValue("diem"); s != "" {
			var diem []float64
			if json.Unmarshal([]byte(s), &diem) != nil {
				return nil, loi(400, "Ô điểm không đọc được.")
			}
			if err := trungtam.DatDiem(ds, diem); err != nil {
				return nil, err
			}
		}
		return map[string]any{"so": len(ds), "ghi_chu": append([]string{}, ghiChu...)}, t.ThemCauHoi(r.PathValue("id"), ds, r.URL.Query().Get("noi") == "1")
	})
}

// duongDan nhận câu hỏi dán vào trang soạn. Lần đầu chỉ đọc và trả về để xem trước; có luu thì mới ghi vào đề.
func (m *MayChu) duongDan(co func(string, hamTT)) {
	co("POST /api/tt/ky/{id}/dan", func(t *trungtam.TrungTam, n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Khoi []word.KhoiDan `json:"khoi"`
			Luu  bool           `json:"luu"`
			Noi  bool           `json:"noi"`
			Diem []float64      `json:"diem"` // điểm giáo viên đặt ở phần xem trước, theo thứ tự câu
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			return nil, loi(415, "Yêu cầu không đúng dạng.")
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 40<<20)).Decode(&y); err != nil {
			return nil, loi(400, "Phần vừa dán không đọc được, hoặc các hình quá lớn.")
		}
		ds, ghiChu, err := word.DocDan(y.Khoi)
		if err != nil {
			return nil, loi(400, cauDay(err))
		}
		for i := range ds {
			ds[i] = GonCau(ds[i])
		}
		if y.Luu {
			if y.Diem != nil {
				if err := trungtam.DatDiem(ds, y.Diem); err != nil {
					return nil, err
				}
			}
			if err := t.ThemCauHoi(r.PathValue("id"), ds, y.Noi); err != nil {
				return nil, err
			}
			return map[string]any{"so": len(ds)}, nil
		}
		return xemTruocCau(ds, ghiChu), nil
	})
}

// xemTruocCau là những gì trang soạn cần để giáo viên soát lại và đặt điểm trước khi nhập.
func xemTruocCau(ds []CauHoi, ghiChu []string) map[string]any {
	loiCau := map[int][]string{} // số câu -> các lỗi phải sửa trước khi mở ca
	for _, c := range ds {
		for _, x := range KiemTra([]CauHoi{c}) {
			loiCau[c.So] = append(loiCau[c.So], strings.TrimPrefix(x, fmt.Sprintf("Câu %d: ", c.So)))
		}
	}
	return map[string]any{"cau": append([]CauHoi{}, ds...), "loi": loiCau, "ghi_chu": append([]string{}, ghiChu...)}
}

func dat[T any](noi, moi *T) {
	if moi != nil {
		*noi = *moi
	}
}

// tomTatKy là những gì khung soạn cần cập nhật sau mỗi lần sửa, không kèm nội dung đề.
func (m *MayChu) tomTatKy(t *trungtam.TrungTam, id string) (any, error) {
	k, err := t.Ky(id)
	if err != nil {
		return nil, err
	}
	return struct {
		*trungtam.KyThi
		SanSang []trungtam.MucSanSang `json:"san_sang"`
		Dau     string                `json:"dau"`
	}{k, m.sanSang(k), m.dauKy(id, k.Ban)}, nil
}

// ---- Tệp học sinh nộp ----

// Mỗi lượt gửi được ghi thẳng xuống đĩa nên tốn ít bộ nhớ; giới hạn này chỉ để chặn số lượt gửi tăng vô hạn.
var nhanTep = make(chan struct{}, 200)

// docDeu đọc phần thân, cho thêm thời gian chừng nào dữ liệu còn đến. Đứng yên quá lâu thì cắt.
type docDeu struct {
	r  io.Reader
	dk *http.ResponseController
}

const tepDungYen = 30 * time.Second

func (d docDeu) Read(b []byte) (int, error) {
	d.dk.SetReadDeadline(time.Now().Add(tepDungYen))
	return d.r.Read(b)
}

// tsTep nhận tệp của câu thực hành.
//
//	?mo=1&c=câu&ten=tên&co=số byte&dau=dấu   xin gửi một tệp, trả về {ma, da}
//	?ma=mã&tu=vị trí, thân là một phần        gửi tiếp, trả về {da} hoặc {da, tep} khi đã đủ
//	?huy=mã                                  bỏ tệp đang gửi dở
//	?xoa=mã                                  bỏ tệp vừa nộp nhầm
//	?c=câu&ten=tên, thân là cả tệp            cách gửi của trang học sinh trước bản 3.8
func (m *MayChu) tsTep(w http.ResponseWriter, r *http.Request) (any, error) {
	if r.Method != http.MethodPost {
		return nil, loi(405, "Yêu cầu không đúng dạng.")
	}
	c, p, err := m.caTheoPhien(r)
	if err != nil {
		return nil, err
	}
	q := r.URL.Query()
	var cau int
	fmt.Sscan(q.Get("c"), &cau)
	so := func(ten string) (n int64) { fmt.Sscan(q.Get(ten), &n); return }
	tra := func(v any, err error) (any, error) {
		switch {
		case errors.Is(err, truong.ErrPhienCu):
			return nil, errPhienCu
		case errors.Is(err, truong.ErrGuiLai):
			return nil, loiHTTP{ma: 409, loi: err.Error(), them: map[string]any{"ly_do": "gui_lai"}}
		case errors.Is(err, truong.ErrDangGhi):
			return nil, loiHTTP{ma: 409, loi: err.Error(), them: map[string]any{"ly_do": "dang_ghi"}}
		case err != nil:
			return nil, loi(400, err.Error())
		}
		return v, nil
	}
	switch {
	case q.Has("xoa"):
		return tra(map[string]bool{"ok": true}, c.XoaTep(p, q.Get("xoa")))
	case q.Has("huy"):
		return tra(map[string]bool{"ok": true}, c.HuyTep(p, q.Get("huy")))
	case q.Has("mo"):
		ma, da, err := c.MoTep(p, cau, q.Get("ten"), so("co"), q.Get("dau"))
		return tra(map[string]any{"ma": ma, "da": da}, err)
	}
	select {
	case nhanTep <- struct{}{}:
		defer func() { <-nhanTep }()
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	than := docDeu{r.Body, http.NewResponseController(w)}
	if q.Has("ma") {
		da, t, err := c.GhiPhan(p, q.Get("ma"), so("tu"), than)
		k := map[string]any{"da": da}
		if t != nil {
			k["tep"] = t
		}
		return tra(k, err)
	}
	if r.ContentLength < 0 { // qua một số đường hầm thì không biết trước độ dài: trang cũ chỉ gửi tới 10 MB
		b, err := io.ReadAll(io.LimitReader(than, 11<<20))
		if err != nil || len(b) > 10<<20 {
			return nil, loi(400, "Tệp gửi chưa trọn. Em nộp lại.")
		}
		t, err := c.NopTep(p, cau, q.Get("ten"), b)
		return tra(t, err)
	}
	t, err := c.NopTepLien(p, cau, q.Get("ten"), r.ContentLength, than)
	return tra(t, err)
}

// ---- Chấm tay và phiếu nộp bài ----

var loaiPhim = map[string]string{".mp4": "video/mp4", ".m4v": "video/mp4", ".mov": "video/mp4", ".webm": "video/webm", ".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".wav": "audio/wav", ".ogg": "audio/ogg"}

type hamCa func(n nguoiDung, ky string, c *truong.Ca, t TheCa, w http.ResponseWriter, r *http.Request) (any, error)

// moDapAnDeCham: ca soạn ngay trên máy này thì mở được đáp án để chấm bài đã nộp giữa ca.
func moDapAnDeCham(c *truong.Ca, t TheCa) {
	if t.DapAn != "" && !c.CoDapAn() {
		c.NapDapAn(t.DapAn) // không mở được thì phiếu in không có điểm
	}
}

func (m *MayChu) duongCham(ca func(string, hamCa)) {
	chiChu := func(f hamCa) hamCa { // người chấm phải đọc được đề và hướng dẫn chấm
		return func(n nguoiDung, ky string, c *truong.Ca, t TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
			if ch := m.CauHinh(); !ch.laChuDe(n, t.Chu) {
				return nil, loi(403, "Chỉ người ra đề chấm được phần tự luận và thực hành.")
			}
			moDapAnDeCham(c, t)
			return f(n, ky, c, t, w, r)
		}
	}
	ca("GET /api/ca/{ky}/cham-tay", chiChu(func(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		return c.CauChamTay()
	}))
	ca("POST /api/ca/{ky}/cham-tay", chiChu(func(n nguoiDung, ky string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			SBD     string   `json:"sbd"`
			Cau     int      `json:"c"`
			Diem    *float64 `json:"diem"`
			Dat     []int    `json:"dat"` // các tiêu chí đã tích
			NhanXet string   `json:"nhan_xet"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if err := m.nhanBai(); err != nil {
			return nil, loi(409, err.Error()+" Chấm bài trên máy đang nhận bài.")
		}
		if err := c.ChamTieuChi(y.SBD, y.Cau, y.Diem, y.Dat, y.NhanXet, n.Ten); err != nil {
			return nil, err
		}
		if tt, _ := c.TrangThai(); tt == truong.DaCham {
			m.henGopKetQua(ky, c)
		}
		return nil, nil
	}))
	ca("GET /api/ca/{ky}/tep/{tep}", chiChu(func(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		t, err := c.MoTepNop(r.PathValue("tep"))
		if err != nil {
			return nil, loi(404, "Không có tệp này, hoặc tệp chưa kịp chép sang máy dự phòng.")
		}
		defer t.Close()
		sbd, ten := t.SBD, t.Ten
		duoi := path.Ext(ten)
		if tenTep(duoi) != strings.TrimPrefix(duoi, ".") {
			duoi = ""
		}
		// Luôn tải về, không mở trong trang: đây là tệp do học sinh gửi. Riêng phim và tiếng thì trang chấm phát được ngay,
		// nên ghi đúng loại; các loại này không chạy được mã.
		h := w.Header()
		h.Set("Content-Type", "application/octet-stream")
		if l := loaiPhim[strings.ToLower(duoi)]; l != "" && r.URL.Query().Has("phat") {
			h.Set("Content-Type", l)
		}
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Disposition", `attachment; filename="`+tenTep(sbd)+duoi+`"; filename*=UTF-8''`+url.PathEscape(sbd+"_"+ten))
		h.Set("ETag", `"`+r.PathValue("tep")+`"`)   // tải đứt giữa chừng thì trình duyệt tải tiếp được
		http.ServeContent(w, r, "", time.Time{}, t) // gửi dần từ đĩa, và cho tua tới giữa phim
		return daTra{}, nil
	}))
	// Bảng tính được đọc ở máy chủ rồi gửi ra chữ và số để trang chấm vẽ lại.
	ca("GET /api/ca/{ky}/tep/{tep}/bang", chiChu(func(_ nguoiDung, _ string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		t, err := c.MoTepNop(r.PathValue("tep"))
		if err != nil {
			return nil, loi(404, "Không có tệp này, hoặc tệp chưa kịp chép sang máy dự phòng.")
		}
		defer t.Close()
		if t.Co > 40<<20 {
			return nil, loi(400, "Bảng tính này lớn quá 40 MB. Tải về để mở bằng Excel.")
		}
		b, err := io.ReadAll(t)
		if err != nil {
			return nil, err
		}
		x, err := excel.XemBang(b)
		if err != nil {
			return nil, loi(400, cauDay(err))
		}
		return x, nil
	}))
	ca("GET /api/ca/{ky}/phieu-nop", func(n nguoiDung, ky string, c *truong.Ca, t TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		var sbd []string
		for _, s := range strings.Split(r.URL.Query().Get("sbd"), ",") {
			if s = strings.TrimSpace(s); s != "" {
				sbd = append(sbd, s)
			}
		}
		if r.URL.Query().Get("tat_ca") == "1" {
			for _, d := range c.DanhSach("") {
				if d.NopLuc != 0 {
					sbd = append(sbd, d.SBD)
				}
			}
		}
		return m.phieuNop(n, ky, c, t, sbd)
	})
	// nhan: trạm in lấy bài nộp sớm nhất chưa in. da_in: vừa in tay các phiếu này.
	ca("POST /api/ca/{ky}/phieu-nop", func(n nguoiDung, ky string, c *truong.Ca, t TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		var y struct {
			Viec string   `json:"viec"`
			SBD  []string `json:"sbd"`
		}
		if err := docJSON(r, &y); err != nil {
			return nil, err
		}
		if err := m.nhanBai(); err != nil {
			return nil, loi(409, err.Error()+" In biên bản trên máy đang nhận bài.")
		}
		switch y.Viec {
		case "da_in":
			return nil, c.DanhDauIn(y.SBD)
		case "nhan":
			moDapAnDeCham(c, t)
			k, err := m.phieuNop(n, ky, c, t, nil)
			if err != nil || k["tu_in"] != true { // giáo viên đã tắt tự động in: để dành bài, không đánh dấu
				return k, err
			}
			s, con, err := c.NhanIn()
			if err != nil {
				return nil, err
			}
			ds := []string{}
			if s != "" {
				ds = append(ds, s)
			}
			if k, err = m.phieuNop(n, ky, c, t, ds); err == nil {
				k["con"] = con
			}
			return k, err
		}
		return nil, loi(400, "Không có việc này.")
	})
	ca("GET /api/ca/{ky}/tram-in.cmd", func(_ nguoiDung, ky string, c *truong.Ca, _ TheCa, w http.ResponseWriter, r *http.Request) (any, error) {
		if !hostHop.MatchString(r.Host) {
			return nil, loi(400, "Địa chỉ máy chủ không hợp lệ.")
		}
		goc := "http://" + r.Host
		if r.TLS != nil {
			goc = "https://" + r.Host
		}
		return tepTra{"Tram-in.cmd", "application/octet-stream", []byte(lenhTramIn(goc + "/phieu-nop?ca=" + ky + "&tram=1"))}, nil
	})
}

var hostHop = regexp.MustCompile(`^[A-Za-z0-9.-]+(:\d{1,5})?$`)

// lenhTramIn mở trạm in bằng Chrome hoặc Edge ở chế độ in thẳng, không hiện hộp thoại in.
func lenhTramIn(link string) string {
	return strings.Join([]string{
		"@echo off", "chcp 65001 >nul", "title Tram in phieu nop bai", `set "LINK=` + link + `"`, `set "TRINH="`,
		`for %%P in ("%ProgramFiles%\Google\Chrome\Application\chrome.exe" "%ProgramFiles(x86)%\Google\Chrome\Application\chrome.exe" "%LocalAppData%\Google\Chrome\Application\chrome.exe" "%ProgramFiles(x86)%\Microsoft\Edge\Application\msedge.exe" "%ProgramFiles%\Microsoft\Edge\Application\msedge.exe") do if not defined TRINH if exist %%P set "TRINH=%%~P"`,
		`if not defined TRINH (`, `  echo Khong tim thay Chrome hoac Edge tren may nay.`, `  pause`, `  exit /b 1`, `)`,
		`start "" "%TRINH%" --kiosk-printing --user-data-dir="%LocalAppData%\KhaoThi\TramIn" --new-window "%LINK%"`, "",
	}, "\r\n")
}

// phieuNop gom dữ liệu cho trang phiếu A4. Cách in lấy theo bản đang có ở phần soạn, nên đổi giữa ca vẫn có hiệu lực.
func (m *MayChu) phieuNop(n nguoiDung, ky string, c *truong.Ca, t TheCa, sbd []string) (map[string]any, error) {
	ch := m.CauHinh()
	tt := c.ThongTin()
	cd := tt.CaiDat.Phieu
	m.mu.RLock()
	kho := m.tt
	m.mu.RUnlock()
	if kho != nil {
		if k, err := kho.ThongTin(tt.KyThi); err == nil {
			cd = k.CaiDat.Phieu
		}
	}
	trang, _ := c.TrangThai()
	chu := ch.laChuDe(n, t.Chu)
	if chu || !t.deChung() {
		moDapAnDeCham(c, t)
	}
	coDiem := chu || trang == truong.DaCham // trường trông coi đề chung: chờ nơi ra đề chấm rồi mới có điểm
	bai := []*truong.PhieuBai{}
	for _, s := range sbd {
		p, err := c.PhieuCua(s, chu && cd.InDapAn, coDiem, cd.InCauHoi && (chu || trang == truong.DaCham))
		if err != nil {
			return nil, loi(400, cauDay(err))
		}
		p.MaBai = ky + "-" + s
		bai = append(bai, p)
	}
	ten := cd.Truong
	if ten == "" {
		ten = ch.tenTruongCua(t, cmp.Or(ch.TrangChu.TenTruong, tt.TenTruong))
	}
	_, bd := c.TrangThai()
	return map[string]any{"ten": tt.Ten, "mon": tt.Mon, "truong": ten, "giam_thi": cd.GiamThi, "in_dap_an": cd.InDapAn && chu, "tu_in": cd.TuIn, "thang_10": tt.CaiDat.Thang10, "lam_tron": tt.CaiDat.LamTron,
		"bat_dau": bd, "thoi_luong": tt.ThoiLuong, "trang_thai": trang, "bai": bai}, nil
}

// henGopKetQua gộp điểm sang phần soạn đề sau khi giáo viên ngừng chấm vài giây, thay vì sau từng điểm một.
func (m *MayChu) henGopKetQua(ky string, c *truong.Ca) {
	if x, co := henGop.LoadAndDelete(ky); co {
		x.(*time.Timer).Stop()
	}
	henGop.Store(ky, time.AfterFunc(3*time.Second, func() {
		henGop.Delete(ky)
		m.gopKetQua(ky, c)
	}))
}

var henGop sync.Map
