package maychu

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
)

func readFull(r io.Reader, b []byte) (int, error) { return io.ReadFull(r, b) }

// nguoiDung là quản trị (Phong trống) hoặc giám thị một phòng.
type nguoiDung struct {
	QuanTri bool   `json:"q,omitempty"`
	Ky      string `json:"k,omitempty"`
	Phong   string `json:"p,omitempty"`
	Ten     string `json:"t,omitempty"`
	Het     int64  `json:"h"`
}

func (n nguoiDung) Nguoi() string {
	if n.QuanTri {
		return "Quản trị"
	}
	return strings.TrimSpace("Giám thị phòng " + n.Phong + " " + n.Ten)
}

func (m *MayChu) mac(loai, s string) []byte {
	h := hmac.New(sha256.New, m.CauHinh().BiMat)
	h.Write([]byte(loai + "\x00" + s))
	return h.Sum(nil)
}

func (m *MayChu) datCookie(w http.ResponseWriter, r *http.Request, n nguoiDung) {
	n.Het = time.Now().Add(16 * time.Hour).Unix()
	j, _ := json.Marshal(n)
	s := base64.RawURLEncoding.EncodeToString(j)
	http.SetCookie(w, &http.Cookie{Name: "khaothi", Value: s + "." + base64.RawURLEncoding.EncodeToString(m.mac("cookie", s)), Path: "/", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: 16 * 3600})
}

func xoaCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "khaothi", Path: "/", HttpOnly: true, MaxAge: -1})
}

func (m *MayChu) nguoi(r *http.Request) (n nguoiDung, ok bool) {
	c, err := r.Cookie("khaothi")
	if err != nil {
		return
	}
	s, k, co := strings.Cut(c.Value, ".")
	kb, err := base64.RawURLEncoding.DecodeString(k)
	if !co || err != nil || !hmac.Equal(kb, m.mac("cookie", s)) {
		return
	}
	j, _ := base64.RawURLEncoding.DecodeString(s)
	return n, json.Unmarshal(j, &n) == nil && n.Het > time.Now().Unix()
}

// maPhong là mã đăng nhập của giám thị một phòng trong một ca. Tính ra từ bí mật của trường,
// nên máy dự phòng có cùng mã mà không cần chép.
func (m *MayChu) maPhong(ky, phong string) string {
	return fmt.Sprintf("%06d", binary.BigEndian.Uint64(m.mac("phong", ky+"\x00"+phong))%1_000_000)
}

func (m *MayChu) quanTri(f func(w http.ResponseWriter, r *http.Request) (any, error)) ham {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		if n, ok := m.nguoi(r); !ok || !n.QuanTri {
			return nil, errDangNhap
		}
		return f(w, r)
	}
}

// chanDo chặn dò mật khẩu theo địa chỉ máy.
type chanDo struct {
	mu sync.Mutex
	m  map[string][]time.Time
}

func taoChanDo() *chanDo { return &chanDo{m: map[string][]time.Time{}} }

func (c *chanDo) duoc(k string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	var con []time.Time
	for _, t := range c.m[k] {
		if time.Since(t) < time.Minute {
			con = append(con, t)
		}
	}
	if len(con) == 0 {
		delete(c.m, k)
	} else {
		c.m[k] = con
	}
	return len(con) < 8
}

func (c *chanDo) sai(k string) {
	c.mu.Lock()
	c.m[k] = append(c.m[k], time.Now())
	c.mu.Unlock()
}

var errThuNhieu = loi(429, "Gõ sai nhiều lần. Chờ một phút rồi thử lại.")

func (m *MayChu) dangNhapQuanTri(w http.ResponseWriter, r *http.Request) (any, error) {
	var y struct {
		MatKhau string `json:"mat_khau"`
	}
	if err := docJSON(r, &y); err != nil {
		return nil, err
	}
	k := "qt" + ipKhach(r)
	if !m.chanDo.duoc(k) {
		return nil, errThuNhieu
	}
	if !matma.DungMatKhau(m.CauHinh().MatKhau, y.MatKhau) {
		m.chanDo.sai(k)
		return nil, loi(400, "Mật khẩu chưa đúng.")
	}
	m.datCookie(w, r, nguoiDung{QuanTri: true})
	return nil, nil
}

func urlMa(s string) string { return url.QueryEscape(s) }
