package maychu

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
	"github.com/thiebithocsovn/khaothiquocgia/may"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

/*
Máy dự phòng kéo thay đổi từ máy chính mỗi 2 giây. Khi máy chính hỏng, kỹ thuật viên bấm
"Tiếp quản": máy dự phòng lên làm máy chính với nhiệm kỳ cao hơn. Máy học sinh chỉ nghe theo
nhiệm kỳ cao nhất từng thấy, và máy chính cũ nếu bật lại sẽ tự thấy mình đã bị thay thế, nên
không bao giờ có hai máy cùng nhận bài.
*/

type trangThaiDongBo struct {
	Luc int64            `json:"luc"` // lần chép thành công gần nhất
	Loi string           `json:"loi"`
	Ca  map[string]int64 `json:"ca"`
	Url string           `json:"url"`
}

type traDongBo struct {
	Ca     map[string]int64 `json:"ca"`
	Nhan   string           `json:"nhan"`            // vân tay của phần chung
	Chung  *PhanChung       `json:"chung,omitempty"` // chỉ gửi khi vân tay khác lần trước
	NhatKy int64            `json:"nhat_ky"`         // độ dài nhật ký quản trị
}

// PhanChung là phần cấu hình máy dự phòng phải giống máy chính, để tiếp quản xong mọi người dùng tiếp được ngay.
type PhanChung struct {
	NhiemKy     int64                 `json:"nhiem_ky"`
	ChoHTTP     bool                  `json:"cho_http"`
	ChiHTTPS    bool                  `json:"chi_https"`
	DaXoa       []string              `json:"da_xoa"`
	TaiKhoan    []TaiKhoan            `json:"tai_khoan"`
	TheCa       map[string]TheCa      `json:"the_ca"`
	TrangChu    TrangChu              `json:"trang_chu"`
	Ban         int                   `json:"ban"`
	NhieuTruong bool                  `json:"nhieu_truong"`
	Truong      []Truong              `json:"truong"`
	Duyet       map[string]PhieuDuyet `json:"duyet"`
	DiaChiNgoai string                `json:"dia_chi_ngoai"`
	TrucTuyen   *TrucTuyen            `json:"truc_tuyen,omitempty"`
	MotQuanTri  bool                  `json:"mot_quan_tri,omitempty"`
}

func (c *CauHinh) phanChung() PhanChung {
	return PhanChung{c.NhiemKy, c.ChoHTTP, c.ChiHTTPS, c.DaXoa, c.TaiKhoan, c.Ca, c.TrangChu, c.Ban, c.NhieuTruong, c.Truong, c.Duyet, c.DiaChiNgoai, c.TrucTuyen, c.MotQuanTri}
}

func (c *CauHinh) nhanChung(p PhanChung) {
	c.NhiemKy, c.ChoHTTP, c.ChiHTTPS, c.DaXoa, c.TaiKhoan, c.Ca, c.TrangChu = p.NhiemKy, p.ChoHTTP, p.ChiHTTPS, p.DaXoa, p.TaiKhoan, p.TheCa, p.TrangChu
	c.Ban, c.NhieuTruong, c.Truong, c.Duyet, c.DiaChiNgoai, c.TrucTuyen, c.MotQuanTri = p.Ban, p.NhieuTruong, p.Truong, p.Duyet, p.DiaChiNgoai, p.TrucTuyen, p.MotQuanTri
}

func (p PhanChung) vanTay() string {
	b, _ := json.Marshal(p)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:12])
}

func (m *MayChu) duongDuPhong(x *http.ServeMux) {
	may := func(f ham) ham {
		return func(w http.ResponseWriter, r *http.Request) (any, error) {
			d := m.CauHinh().MayDuPhong
			if d == nil || d.Token == "" || !hmac.Equal([]byte(d.Token), []byte(phien(r))) {
				return nil, errDangNhap
			}
			return f(w, r)
		}
	}
	x.Handle("POST /api/db/ghep", ham(m.nhanGhep))
	x.Handle("GET /api/db/nhiem-ky", ham(func(w http.ResponseWriter, r *http.Request) (any, error) {
		ch := m.CauHinh()
		return map[string]any{"nhiem_ky": ch.NhiemKy, "vai": ch.Vai}, nil
	}))
	x.Handle("GET /api/db/trang-thai", may(func(w http.ResponseWriter, r *http.Request) (any, error) {
		q := r.URL.Query()
		m.mu.Lock()
		defer m.mu.Unlock()
		if !m.laTruong() || m.ch.BiThayThe {
			return nil, loi(409, "Máy này không còn là máy chính.")
		}
		ip := ipKhach(r)
		u, uh := "https://"+ip+":"+q.Get("cong_https"), "http://"+ip+":"+q.Get("cong_http")
		if d := *m.ch.MayDuPhong; d.URL != u || d.URLHTTP != uh {
			d.URL, d.URLHTTP = u, uh
			m.ch.MayDuPhong = &d // thay cả con trỏ, vì nơi khác có thể đang đọc bản cũ
			if err := m.luuCH(); err != nil {
				return nil, err
			}
		}
		m.duPhongThay = time.Now()
		var rev map[string]int64
		if json.Unmarshal([]byte(q.Get("rev")), &rev) == nil {
			m.duPhongRev = rev
		}
		p := m.ch.phanChung()
		t := traDongBo{Ca: map[string]int64{}, Nhan: p.vanTay(), NhatKy: daiTep(m.tepNhatKy())}
		if q.Get("nhan") != t.Nhan {
			t.Chung = &p
		}
		for ky, x := range m.ch.Ca {
			if x.Cat != nil {
				t.Ca[ky] = x.Cat.Rev
			}
		}
		for ky, c := range m.ca {
			t.Ca[ky] = c.Rev()
		}
		return t, nil
	}))
	x.Handle("GET /api/db/thay-doi", may(func(w http.ResponseWriter, r *http.Request) (any, error) {
		c, _, err := m.caTen(r.URL.Query().Get("ca"))
		if err != nil {
			return nil, err
		}
		var tu int64
		fmt.Sscan(r.URL.Query().Get("tu"), &tu)
		return c.ThayDoi(tu)
	}))
	x.Handle("GET /api/db/tep", may(func(w http.ResponseWriter, r *http.Request) (any, error) { // tệp học sinh nộp, mỗi lần một đoạn
		c, _, err := m.caTen(r.URL.Query().Get("ca"))
		if err != nil {
			return nil, err
		}
		t, err := c.MoTepNop(r.URL.Query().Get("id"))
		if err != nil {
			return nil, loi(404, "Không có tệp này.")
		}
		defer t.Close()
		if !r.URL.Query().Has("tu") { // máy dự phòng trước bản 3.8 chỉ hỏi một lần và cần cả tệp
			w.Header().Set("Content-Type", "application/octet-stream")
			io.Copy(w, t)
			return daTra{}, nil
		}
		var tu int64
		fmt.Sscan(r.URL.Query().Get("tu"), &tu)
		if _, err := t.Seek(max(0, tu), io.SeekStart); err != nil {
			return nil, err
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		io.CopyN(w, t, phanChep)
		return daTra{}, nil
	}))
	x.Handle("GET /api/db/nhat-ky", may(func(w http.ResponseWriter, r *http.Request) (any, error) {
		var tu int64
		fmt.Sscan(r.URL.Query().Get("tu"), &tu)
		f, err := os.Open(m.tepNhatKy())
		if err != nil {
			return nil, err
		}
		defer f.Close()
		if _, err := f.Seek(tu, io.SeekStart); err != nil {
			return nil, err
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		io.Copy(w, f)
		return daTra{}, nil
	}))
	x.Handle("GET /api/db/file", may(func(w http.ResponseWriter, r *http.Request) (any, error) {
		c, _, err := m.caTen(r.URL.Query().Get("ca"))
		if err != nil {
			return nil, err
		}
		f := m.tep("sao-" + matma.ChuSo(8) + ".tam")
		defer truong.XoaFileCa(f)
		if err := truong.SaoFileCa(c, f); err != nil {
			return nil, err
		}
		http.ServeFile(w, r, f)
		return daTra{}, nil
	}))
}

// ---- Ghép đôi ----

func (m *MayChu) taoMaGhep() (any, error) {
	if !m.laTruongKhoa() {
		return nil, loi(400, "Chỉ tạo mã ghép trên máy chính.")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ghepMa, m.ghepHan, m.ghepSai = matma.ChuSo(12), time.Now().Add(10*time.Minute), 0
	s := m.ghepMa
	return map[string]any{"ma": s[:4] + " " + s[4:8] + " " + s[8:], "phut": 10}, nil
}

type thuGhep struct {
	Nonce     string `json:"nonce"`
	ChungMinh string `json:"chung_minh"`
}

type ruotGhep struct {
	Token string    `json:"token"`
	CA    []byte    `json:"ca"`
	BiMat []byte    `json:"bi_mat"`
	Chung PhanChung `json:"chung"`
}

// khoaGhep trộn mã ghép với vân tay chứng chỉ mà mỗi bên nhìn thấy. Nếu có kẻ đứng giữa
// với chứng chỉ khác thì hai bên ra hai khóa khác nhau và ghép thất bại.
func khoaGhep(ma string, vanTay []byte) []byte { return matma.KhoaTuMa("ghep"+ma, vanTay[:16]) }

func chungMinh(khoa []byte, nonce string) string {
	h := hmac.New(sha256.New, khoa)
	h.Write([]byte("du-phong" + nonce))
	return hex.EncodeToString(h.Sum(nil))
}

func (m *MayChu) nhanGhep(w http.ResponseWriter, r *http.Request) (any, error) {
	var y thuGhep
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ghepMa == "" || time.Now().After(m.ghepHan) || r.TLS == nil {
		return nil, loi(400, "Mã ghép đã hết hạn. Tạo mã mới trên máy chính.")
	}
	k := khoaGhep(m.ghepMa, m.caGoc.VanTay())
	if !hmac.Equal([]byte(chungMinh(k, y.Nonce)), []byte(y.ChungMinh)) {
		if m.ghepSai++; m.ghepSai >= 5 {
			m.ghepMa = ""
		}
		return nil, loi(400, "Mã ghép chưa đúng.")
	}
	m.ghepMa = ""
	t := matma.ChuoiNgauNhien(32)
	m.ch.MayDuPhong = &MayKhac{Token: t}
	m.duPhongRev = map[string]int64{}
	if err := m.luuCH(); err != nil {
		return nil, err
	}
	j, _ := json.Marshal(ruotGhep{t, m.caGoc.PEM(), m.ch.BiMat, m.ch.phanChung()})
	return map[string]any{"kin": matma.NiemPhong(k, j, "ghep:"+y.Nonce)}, nil
}

func (m *MayChu) ghepVaoMayChinh(diaChi, ma string) error {
	diaChi = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(diaChi), "https://"), "http://"), "/")
	so := chiSo(ma)
	if diaChi == "" || len(so) != 12 {
		return loi(400, "Cần địa chỉ máy chính và mã ghép 12 chữ số.")
	}
	ds := []string{diaChi}
	if _, _, err := net.SplitHostPort(diaChi); err != nil {
		ds = []string{net.JoinHostPort(diaChi, "443"), net.JoinHostPort(diaChi, "8443")}
	}
	var loiCuoi error = loi(400, "Không kết nối được máy chính. Kiểm tra địa chỉ và mạng.")
	for _, d := range ds {
		var vanTay []byte
		k := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // xác thực bằng mã ghép ở dưới
			VerifyConnection: func(c tls.ConnectionState) error {
				if len(c.PeerCertificates) < 2 {
					return errors.New("máy này không phải máy chính")
				}
				h := sha256.Sum256(c.PeerCertificates[1].Raw)
				vanTay = h[:]
				return c.PeerCertificates[0].CheckSignatureFrom(c.PeerCertificates[1])
			},
		}}}
		nonce := matma.ChuoiNgauNhien(16)
		if c, err := net.DialTimeout("tcp", d, 3*time.Second); err != nil {
			continue
		} else {
			c.Close()
		}
		// Lượt đầu chỉ để thấy chứng chỉ, lượt sau mới gửi bằng chứng.
		if r, err := k.Get("https://" + d + "/api/db/nhiem-ky"); err != nil {
			continue
		} else {
			r.Body.Close()
		}
		khoa := khoaGhep(so, vanTay)
		thay := bytes.Clone(vanTay)
		b, _ := json.Marshal(thuGhep{nonce, chungMinh(khoa, nonce)})
		r, err := k.Post("https://"+d+"/api/db/ghep", "application/json", bytes.NewReader(b))
		if err != nil {
			continue
		}
		var t struct {
			Kin []byte `json:"kin"`
			Loi string `json:"loi"`
		}
		err = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&t)
		r.Body.Close()
		if err != nil || !bytes.Equal(thay, vanTay) {
			continue
		}
		if t.Loi != "" {
			loiCuoi = loi(400, t.Loi)
			continue
		}
		j, err := matma.MoNiemPhong(khoa, t.Kin, "ghep:"+nonce)
		if err != nil {
			return loi(400, "Máy chính trả lời không đúng mã ghép.")
		}
		var g ruotGhep
		if err := json.Unmarshal(j, &g); err != nil {
			return err
		}
		ca, err := may.DocCA(g.CA)
		if err != nil {
			return err
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		m.caGoc = ca
		if err := errors.Join(luuFile(m.tep("chung-chi.pem"), ca.PEM()), m.capLaiChungChi()); err != nil {
			return err
		}
		m.ch.Vai, m.ch.BiMat = VaiDuPhong, g.BiMat
		m.ch.nhanChung(g.Chung)
		m.ch.MayChinh = &MayKhac{URL: "https://" + d, Token: g.Token}
		return errors.Join(m.khoiDongVai(), m.luuCH())
	}
	return loiCuoi
}

// ---- Chép và tiếp quản ----

func (m *MayChu) goiMay(nc context.Context, k *MayKhac, duong string, han time.Duration, v any) error {
	m.mu.RLock()
	goc := x509.NewCertPool()
	goc.AddCert(m.caGoc.Cert)
	m.mu.RUnlock()
	t := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: goc}, DisableKeepAlives: true}
	c := &http.Client{Timeout: han, Transport: t}
	r, err := http.NewRequestWithContext(nc, "GET", k.URL+duong, nil)
	if err != nil {
		return err
	}
	r.Header.Set("Authorization", "Bearer "+k.Token)
	p, err := c.Do(r)
	if err != nil {
		return err
	}
	defer p.Body.Close()
	if p.StatusCode != 200 {
		var l struct{ Loi string }
		json.NewDecoder(io.LimitReader(p.Body, 1<<16)).Decode(&l)
		return loi(p.StatusCode, l.Loi)
	}
	if f, ok := v.(io.Writer); ok {
		_, err = io.Copy(f, p.Body)
		return err
	}
	d := json.NewDecoder(p.Body)
	d.UseNumber()
	return d.Decode(v)
}

func (m *MayChu) chepTuMayChinh(nc context.Context) {
	err := m.chepMotLuot(nc)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dongBo.Loi = ""
	if err != nil {
		m.dongBo.Loi = "Chưa liên lạc được máy chính."
		var l loiHTTP
		if errors.As(err, &l) && l.loi != "" {
			m.dongBo.Loi = l.loi
		}
	} else {
		m.dongBo.Luc = time.Now().UnixMilli()
	}
	if m.ch.MayChinh != nil {
		m.dongBo.Url = m.ch.MayChinh.URL
	}
}

func (m *MayChu) chepMotLuot(nc context.Context) error {
	m.mu.RLock()
	k := *m.ch.MayChinh
	rev := map[string]int64{}
	for ky, b := range m.banSao {
		rev[ky] = b.Rev()
	}
	rj, _ := json.Marshal(rev)
	duong := fmt.Sprintf("/api/db/trang-thai?cong_https=%d&cong_http=%d&nhan=%s&rev=%s", m.congHTTPS, m.congHTTP, m.ch.phanChung().vanTay(), urlMa(string(rj)))
	san := m.congHTTPS != 0
	m.mu.RUnlock()
	if !san {
		return errors.New("chưa mở cổng")
	}
	var t traDongBo
	if err := m.goiMay(nc, &k, duong, 5*time.Second, &t); err != nil {
		return err
	}
	for ky, moi := range t.Ca {
		if !tenKy.MatchString(ky) {
			continue
		}
		m.mu.RLock()
		b := m.banSao[ky]
		m.mu.RUnlock()
		if b != nil && b.Rev() == moi {
			continue
		}
		if b != nil {
			var g truong.GoiThayDoi
			if err := m.goiMay(nc, &k, fmt.Sprintf("/api/db/thay-doi?ca=%s&tu=%d", ky, b.Rev()), 30*time.Second, &g); err != nil {
				return err
			}
			err := b.ApDung(g)
			if err == nil {
				continue
			}
			if !errors.Is(err, truong.ErrCanChepLai) {
				return err
			}
		}
		if err := m.chepFile(nc, &k, ky); err != nil {
			return err
		}
	}
	if err := m.chepTepNop(nc, &k); err != nil {
		return err
	}
	if err := m.chepNhatKy(func(duong string, v any) error { return m.goiMay(nc, &k, duong, 30*time.Second, v) }, t.NhatKy); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ch.Vai != VaiDuPhong {
		return nil
	}
	if t.Chung != nil {
		m.ch.nhanChung(*t.Chung)
		if err := m.luuCH(); err != nil {
			return err
		}
	}
	for _, ky := range m.ch.DaXoa {
		if b := m.banSao[ky]; b != nil {
			b.Dong()
			delete(m.banSao, ky)
			truong.XoaFileCa(m.tepCa(ky))
		}
	}
	m.dongBo.Ca = map[string]int64{}
	for ky, b := range m.banSao {
		m.dongBo.Ca[ky] = b.Rev()
	}
	return nil
}

const (
	phanChep = 16 << 20        // một đoạn tệp chép sang máy dự phòng
	lauChep  = 3 * time.Second // mỗi lượt chỉ chép tệp trong khoảng này
)

// chepTepNop chép nốt nội dung các tệp học sinh nộp, tệp nhỏ trước. Mỗi lượt dừng sau vài giây dù chưa xong,
// để bài làm và nhật ký của mọi em luôn được chép trước.
func (m *MayChu) chepTepNop(nc context.Context, k *MayKhac) error {
	m.mu.RLock()
	sao := maps.Clone(m.banSao)
	m.mu.RUnlock()
	het := time.Now().Add(lauChep)
	for ky, b := range sao {
		for _, id := range b.TepThieu(50) {
			for xong := false; !xong; {
				if time.Now().After(het) {
					return nil
				}
				var f bytes.Buffer
				err := m.goiMay(nc, k, fmt.Sprintf("/api/db/tep?ca=%s&id=%s&tu=%d", ky, urlMa(id), b.DaChep(id)), 60*time.Second, &f)
				var l loiHTTP
				if errors.As(err, &l) && l.ma == 404 {
					break // em vừa bỏ tệp này, lượt chép sau sẽ biết
				}
				if err == nil {
					xong, err = b.ChepPhan(id, f.Bytes())
				}
				if err != nil {
					return err
				}
				if f.Len() == 0 && !xong {
					break
				}
			}
		}
	}
	return nil
}

func (m *MayChu) chepFile(nc context.Context, k *MayKhac, ky string) error {
	tam := m.tepCa(ky) + ".tam"
	truong.XoaFileCa(tam)
	f, err := os.Create(tam)
	if err != nil {
		return err
	}
	err = errors.Join(m.goiMay(nc, k, "/api/db/file?ca="+ky, 5*time.Minute, io.Writer(f)), f.Sync(), f.Close())
	if err != nil {
		os.Remove(tam)
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ch.Vai != VaiDuPhong { // vừa tiếp quản xong, không được đè lên ca đang chạy
		os.Remove(tam)
		return nil
	}
	if b := m.banSao[ky]; b != nil {
		b.Dong()
		delete(m.banSao, ky)
	}
	truong.XoaCSDL(m.tepCa(ky)) // giữ các tệp nộp đã chép, chỉ thay phần dữ liệu
	if err := os.Rename(tam, m.tepCa(ky)); err != nil {
		return err
	}
	b, err := truong.MoBanSao(m.tepCa(ky))
	if err == nil {
		m.banSao[ky] = b
	}
	return err
}

// tiepQuan đưa máy dự phòng lên làm máy chính. Từ chối khi máy chính vẫn còn trả lời.
func (m *MayChu) tiepQuan() error {
	ch := m.CauHinh()
	if ch.Vai != VaiDuPhong || ch.MayChinh == nil {
		return loi(400, "Máy này không phải máy dự phòng.")
	}
	nc, huy := context.WithTimeout(context.Background(), 4*time.Second)
	defer huy()
	var t map[string]any
	if err := m.goiMay(nc, ch.MayChinh, "/api/db/nhiem-ky", 3*time.Second, &t); err == nil {
		return loi(409, "Máy chính vẫn đang chạy. Tắt hẳn máy chính rồi bấm lại.")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ch.Vai != VaiDuPhong {
		return loi(400, "Máy này đã tiếp quản rồi.")
	}
	for ky, b := range m.banSao {
		b.Dong()
		delete(m.banSao, ky)
	}
	cu := m.ch
	m.ch.Vai, m.ch.NhiemKy, m.ch.MayChinh = VaiChinh, m.ch.NhiemKy+1, nil
	m.nangCap()
	m.quenLuuTru()
	if err := m.luuCH(); err != nil {
		m.ch = cu
		return err
	}
	log.Printf("ĐÃ TIẾP QUẢN, nhiệm kỳ %d", m.ch.NhiemKy)
	return m.khoiDongVai()
}

// kiemTraBiThayThe chạy trên máy chính: nếu máy dự phòng đã lên thay thì máy này ngừng nhận bài.
func (m *MayChu) kiemTraBiThayThe(nc context.Context) {
	ch := m.CauHinh()
	var t struct {
		NhiemKy int64  `json:"nhiem_ky"`
		Vai     string `json:"vai"`
	}
	if err := m.goiMay(nc, ch.MayDuPhong, "/api/db/nhiem-ky", 2*time.Second, &t); err != nil {
		return
	}
	if t.NhiemKy > ch.NhiemKy && t.Vai == VaiChinh {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.ch.BiThayThe = true
		log.Print("Máy dự phòng đã tiếp quản. Máy này ngừng nhận bài.")
		if err := m.luuCH(); err != nil {
			log.Print(err)
		}
	}
}
