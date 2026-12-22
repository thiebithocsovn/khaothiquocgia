//go:build js && wasm

// Bản chạy trong trình duyệt: cùng máy chủ với bản cài ở trường, nhưng nhận yêu cầu trực tiếp từ
// trang web thay vì qua mạng. Mọi dữ liệu nằm trong trình duyệt của người dùng.
package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"syscall/js"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/may"
	"github.com/thiebithocsovn/khaothiquocgia/maychu"
)

const (
	thuMuc   = "/du-lieu"
	tepPhu   = thuMuc + "/ban-web.json"
	matKhau  = "lamthu2026" // hiện sẵn trên trang đăng nhập: dữ liệu chỉ có trong trình duyệt của chính người dùng
)

// Mỗi “máy” trên trang có địa chỉ và cookie riêng, như những máy tính khác nhau trong trường.
var diaChi = map[string]string{"quan-tri": "127.0.0.1", "giao-vien": "192.168.1.30", "giam-thi": "192.168.1.20", "hoc-sinh-1": "192.168.1.101", "hoc-sinh-2": "192.168.1.102"}

// Tài khoản dùng sẵn trên từng máy.
var taiKhoan = map[string]string{"quan-tri": "quantri", "giao-vien": "giaovien", "giam-thi": "giaovien"}

type cau struct {
	h      http.Handler
	mu     sync.Mutex
	cookie map[string]string
}

type traLoi struct {
	ma  int
	dau http.Header
	b   bytes.Buffer
}

func (t *traLoi) Header() http.Header { return t.dau }
func (t *traLoi) WriteHeader(ma int) {
	if t.ma == 0 {
		t.ma = ma
	}
}
func (t *traLoi) Write(b []byte) (int, error) { t.WriteHeader(200); return t.b.Write(b) }

func (c *cau) goi(tuMay, pt, duong string, dau map[string]string, than []byte) *traLoi {
	t := &traLoi{dau: http.Header{}}
	u, err := url.ParseRequestURI(duong)
	if err != nil {
		t.WriteHeader(400)
		return t
	}
	ip := diaChi[tuMay]
	if ip == "" {
		ip = "192.168.1.250"
	}
	r := &http.Request{Method: pt, URL: u, RequestURI: duong, Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1, Header: http.Header{}, Body: noiDung{bytes.NewReader(than)}, ContentLength: int64(len(than)), Host: "localhost", RemoteAddr: net.JoinHostPort(ip, "50000")}
	if ip != "127.0.0.1" {
		r.Host, r.TLS = "192.168.1.10", &tls.ConnectionState{}
	}
	for k, v := range dau {
		r.Header.Set(k, v)
	}
	c.mu.Lock()
	if k := c.cookie[tuMay]; k != "" {
		r.Header.Set("Cookie", k)
	}
	c.mu.Unlock()
	c.h.ServeHTTP(t, r)
	t.WriteHeader(200)
	for _, k := range (&http.Response{Header: t.dau}).Cookies() {
		c.mu.Lock()
		if k.MaxAge < 0 {
			delete(c.cookie, tuMay)
		} else {
			c.cookie[tuMay] = k.Name + "=" + k.Value
		}
		b, _ := json.Marshal(c.cookie)
		c.mu.Unlock()
		os.WriteFile(tepPhu, b, 0o600)
	}
	return t
}

type noiDung struct{ *bytes.Reader }

func (noiDung) Close() error { return nil }

func (c *cau) json(tuMay, duong string, v any) *traLoi {
	b, _ := json.Marshal(v)
	return c.goi(tuMay, "POST", duong, map[string]string{"Content-Type": "application/json"}, b)
}

func (c *cau) daVao(tuMay string) bool {
	var k struct {
		DangNhap bool `json:"dang_nhap"`
	}
	json.Unmarshal(c.goi(tuMay, "GET", "/api/toi", nil, nil).b.Bytes(), &k)
	return k.DangNhap
}

func main() {
	bao := js.Global().Get("khaothiBao") // khaothiBao(lỗi hoặc null, hàm gọi)
	may.ChiDinh = net.IPv4(192, 168, 1, 10).To4()
	m, err := maychu.Mo(thuMuc)
	if err != nil {
		bao.Invoke(err.Error())
		return
	}
	c := &cau{h: m.Handler(), cookie: map[string]string{}}
	if b, err := os.ReadFile(tepPhu); err == nil {
		json.Unmarshal(b, &c.cookie)
	}
	if m.CauHinh().Vai == "" {
		if t := c.json("quan-tri", "/api/thiet-lap", map[string]any{"vai": maychu.VaiTatCa, "nhieu_truong": true, "ten_truong": "Hệ thống thi dùng thử", "ho_ten": "Quản trị hệ thống", "dang_nhap": "quantri", "mat_khau": matKhau}); t.ma != 200 {
			bao.Invoke(t.b.String())
			return
		}
	}
	moi, err := m.DungMau(matKhau)
	if err != nil {
		bao.Invoke(err.Error())
		return
	}
	if moi { // vừa dựng hai trường mẫu: máy giáo viên trước đây dùng tài khoản quản trị, nay mỗi máy một vai
		delete(c.cookie, "giao-vien")
		delete(c.cookie, "giam-thi")
	}
	for may, ten := range taiKhoan {
		if !c.daVao(may) { // đã đổi mật khẩu thì lệnh này không vào được, trang sẽ hỏi mật khẩu
			c.json(may, "/api/gv/dang-nhap", map[string]string{"dang_nhap": ten, "mat_khau": matKhau})
		}
	}
	bao.Invoke(js.Null(), js.FuncOf(func(_ js.Value, a []js.Value) any {
		// (máy, phương thức, đường dẫn, tiêu đề, thân, hàm trả lời)
		tuMay, pt, duong, tra := a[0].String(), a[1].String(), a[2].String(), a[5]
		dau := map[string]string{}
		for i, k := 0, js.Global().Get("Object").Call("keys", a[3]); i < k.Length(); i++ {
			dau[k.Index(i).String()] = a[3].Get(k.Index(i).String()).String()
		}
		var than []byte
		if a[4].Truthy() {
			than = make([]byte, a[4].Length())
			js.CopyBytesToGo(than, a[4])
		}
		go func() {
			t := c.goi(tuMay, pt, duong, dau, than)
			b := js.Global().Get("Uint8Array").New(t.b.Len())
			js.CopyBytesToJS(b, t.b.Bytes())
			d := map[string]any{}
			for k, v := range t.dau {
				if k != "Set-Cookie" {
					d[strings.ToLower(k)] = strings.Join(v, ", ")
				}
			}
			tra.Invoke(t.ma, d, b)
		}()
		return nil
	}))
	for {
		time.Sleep(time.Hour)
	}
}
