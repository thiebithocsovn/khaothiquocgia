// Package gialap đóng vai nhiều học sinh cùng thi, để đo máy chủ và mạng thật trước ngày thi.
package gialap

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type do struct {
	mu  sync.Mutex
	ms  map[string][]float64
	loi map[string]int
	mau map[string]string
}

func (d *do) ghi(loai string, t time.Duration, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ms[loai] = append(d.ms[loai], float64(t.Microseconds())/1000)
	if err != nil {
		d.loi[loai]++
		if d.mau[loai] == "" {
			d.mau[loai] = err.Error()
		}
	}
}

func (d *do) in(w io.Writer) (tongLoi int) {
	fmt.Fprintf(w, "\n%-14s %9s %7s %11s %11s %13s\n", "Việc", "Số lượt", "Lỗi", "Nửa số (ms)", "99% (ms)", "Chậm nhất (ms)")
	for _, k := range []string{"tra họ tên", "đăng nhập", "tải đề", "nhận khóa", "lưu bài", "nộp bài"} {
		m := d.ms[k]
		if len(m) == 0 {
			continue
		}
		sort.Float64s(m)
		fmt.Fprintf(w, "%-14s %9d %7d %11.0f %11.0f %13.0f\n", k, len(m), d.loi[k], m[len(m)/2], m[min(len(m)-1, len(m)*99/100)], m[len(m)-1])
		if d.loi[k] > 0 {
			fmt.Fprintf(w, "    lỗi đầu tiên: %s\n", d.mau[k])
		}
		tongLoi += d.loi[k]
	}
	return
}

type may struct {
	goc string
	c   *http.Client
}

func (m *may) goi(pt, duong, tok string, than any, ra any) error {
	var b io.Reader
	loai := "application/json"
	switch v := than.(type) {
	case nil:
	default:
		j, _ := json.Marshal(v)
		b = bytes.NewReader(j)
	}
	r, err := http.NewRequest(pt, m.goc+duong, b)
	if err != nil {
		return err
	}
	r.Header.Set("Content-Type", loai)
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	p, err := m.c.Do(r)
	if err != nil {
		return err
	}
	defer p.Body.Close()
	raw, err := io.ReadAll(p.Body)
	if err != nil {
		return err
	}
	if p.StatusCode != 200 {
		var l struct{ Loi string }
		json.Unmarshal(raw, &l)
		return fmt.Errorf("%d %s", p.StatusCode, l.Loi)
	}
	if x, ok := ra.(*[]byte); ok {
		*x = raw
		return nil
	}
	if ra != nil {
		return json.Unmarshal(raw, ra)
	}
	return nil
}

type traLoi struct {
	C int    `json:"c"`
	L int64  `json:"l"`
	G string `json:"g"`
}

type em struct {
	SBD     string `json:"sbd"`
	Lop     string `json:"lop"`
	MaRieng string `json:"ma_rieng"`
	ca      *ca
	nhip    time.Duration
	phien   string
	phienSo int64
	daLuu   map[int]string
}

// ca là một ca thi đang được giả lập.
type ca struct {
	ky, ma string
	em     []*em
}

// Chay là lệnh con "gia-lap".
func Chay(args []string) error {
	fs := flag.NewFlagSet("gia-lap", flag.ExitOnError)
	goc := fs.String("may-chu", "http://localhost", "địa chỉ máy chủ, ví dụ https://192.168.1.10")
	tk := fs.String("tai-khoan", "quantri", "tên đăng nhập của quản trị")
	mk := fs.String("mat-khau", "", "mật khẩu của tài khoản đó")
	so := fs.Int("so", 1000, "tổng số học sinh giả lập khi tự tạo kỳ thi thử")
	soCa := fs.Int("so-ca", 1, "chia số học sinh đó vào bao nhiêu kỳ thi chạy cùng lúc")
	giay := fs.Int("giay", 120, "thời gian làm bài giả lập, tính bằng giây")
	vao := fs.Int("vao", 30, "rải đăng nhập và tải đề trong bao nhiêu giây")
	nop := fs.Int("nop", 60, "rải nộp bài trong bao nhiêu giây")
	sua := fs.Float64("sua", 20, "trung bình bao nhiêu giây một em chọn hoặc sửa một câu")
	ma := fs.String("ma-ca", "", "mã của kỳ thi thử có sẵn; để trống thì tự tạo")
	fs.Parse(args)
	if *mk == "" {
		return errors.New("cần -mat-khau, là mật khẩu của tài khoản quản trị")
	}
	jar, _ := cookiejar.New(nil)
	// Chương trình đo không kiểm chứng chỉ: nó chỉ gửi bài giả, không gửi gì cần giữ kín ngoài mật khẩu của người chạy.
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, MaxIdleConnsPerHost: 20000, MaxIdleConns: 20000, Proxy: nil, DialContext: moiKetNoiMotMay()}
	qt := &may{*goc, &http.Client{Jar: jar, Timeout: 5 * time.Minute, Transport: tr}}
	hs := &may{*goc, &http.Client{Timeout: 60 * time.Second, Transport: tr}}
	if err := qt.goi("POST", "/api/gv/dang-nhap", "", map[string]string{"dang_nhap": *tk, "mat_khau": *mk}, nil); err != nil {
		return fmt.Errorf("đăng nhập: %w", err)
	}
	var cas []*ca
	if *ma != "" {
		var k struct {
			Ca string `json:"ca"`
		}
		if err := qt.goi("GET", "/api/ts/ca?ma="+url.QueryEscape(*ma), "", nil, &k); err != nil {
			return err
		}
		cas = append(cas, &ca{ky: k.Ca, ma: *ma})
	} else {
		fmt.Printf("Tạo %d kỳ thi thử, tổng %d em…\n", *soCa, *so)
		for i := range *soCa {
			var k struct {
				ID string
				Ca []struct{ Ky, Ma string } // máy chủ nhiều trường mở cho mỗi trường một ca
			}
			if err := qt.goi("POST", "/api/tt/mau", "", map[string]int{"so_em": (*so + i) / *soCa}, &k); err != nil {
				return fmt.Errorf("tạo kỳ thi thử: %w", err)
			}
			if err := qt.goi("POST", "/api/tt/ky/"+k.ID+"/mo-ca", "", map[string]any{}, &k); err != nil {
				return fmt.Errorf("mở kỳ thi thử: %w", err)
			}
			for _, c := range k.Ca {
				cas = append(cas, &ca{ky: c.Ky, ma: c.Ma})
			}
		}
	}
	var ds []*em
	for _, c := range cas {
		var ph struct {
			ThiSinh []*em `json:"thi_sinh"`
		}
		if err := qt.goi("GET", "/api/ca/"+c.ky+"/phieu", "", nil, &ph); err != nil {
			return err
		}
		for _, e := range ph.ThiSinh {
			e.ca = c
		}
		c.em = ph.ThiSinh
		ds = append(ds, c.em...)
	}
	d := &do{ms: map[string][]float64{}, loi: map[string]int{}, mau: map[string]string{}}
	motLuot := func(rai time.Duration, f func(e *em)) {
		var w sync.WaitGroup
		for _, e := range ds {
			w.Add(1)
			go func() {
				defer w.Done()
				time.Sleep(time.Duration(rand.Int64N(int64(rai) + 1)))
				f(e)
			}()
		}
		w.Wait()
	}
	do1 := func(loai string, f func() error) error {
		t := time.Now()
		err := f()
		d.ghi(loai, time.Since(t), err)
		return err
	}

	fmt.Printf("%d em đăng nhập và tải đề trong %d giây…\n", len(ds), *vao)
	motLuot(time.Duration(*vao)*time.Second, func(e *em) {
		var k struct {
			Phien   string `json:"phien"`
			PhienSo int64  `json:"phien_so"`
			Nhip    struct {
				Ms int64 `json:"nhip_ms"`
			} `json:"nhip"`
		}
		// Đúng như học sinh thật: tra họ tên trước, thấy đúng tên và lớp rồi mới bấm “Vào thi”.
		y := map[string]any{"ma_ca": e.ca.ma, "sbd": e.SBD, "lop": e.Lop, "ma_rieng": e.MaRieng, "may": "gia-lap-" + e.SBD, "giao_dien": 3140}
		if do1("tra họ tên", func() error {
			var t struct {
				Ca    string `json:"ca"`
				HoTen string `json:"ho_ten"`
				Lop   string `json:"lop"`
			}
			if err := hs.goi("POST", "/api/ts/tra-cuu", "", y, &t); err != nil {
				return err
			}
			if t.HoTen == "" || t.Lop != e.Lop {
				return fmt.Errorf("họ tên hoặc lớp của %s hiện sai", e.SBD)
			}
			y["ca"], y["ho_ten"] = t.Ca, t.HoTen
			return nil
		}) != nil {
			return
		}
		if do1("đăng nhập", func() error {
			return hs.goi("POST", "/api/ts/dang-nhap", "", y, &k)
		}) != nil {
			return
		}
		e.phien, e.phienSo, e.daLuu, e.nhip = k.Phien, k.PhienSo, map[int]string{}, time.Duration(k.Nhip.Ms)*time.Millisecond
		var de []byte
		do1("tải đề", func() error { return hs.goi("GET", "/api/ts/de", e.phien, nil, &de) })
	})
	for _, c := range cas {
		if err := qt.goi("POST", "/api/ca/"+c.ky+"/lenh", "", map[string]string{"lenh": "mo_de"}, nil); err != nil {
			return fmt.Errorf("mở đề: %w", err)
		}
	}
	fmt.Println("Đã mở đề, chờ đếm ngược…")
	time.Sleep(10500 * time.Millisecond)

	fmt.Printf("Mọi em nhận khóa trong 2 giây, rồi làm bài %d giây…\n", *giay)
	het := time.Now().Add(time.Duration(*giay) * time.Second)
	motLuot(2*time.Second, func(e *em) {
		if e.phien == "" {
			return
		}
		var k struct{ Khoa []byte }
		do1("nhận khóa", func() error {
			err := hs.goi("POST", "/api/ts/nhip", e.phien, map[string]any{"khoa": true, "lam": true}, &k)
			if err == nil && len(k.Khoa) != 32 {
				err = errors.New("máy chủ chưa phát khóa")
			}
			return err
		})
		lan := e.phienSo * 1_000_000
		// Như máy học sinh thật: báo có mặt theo nhịp máy chủ cho; vừa sửa câu nào thì gửi câu đó sau chừng 3 giây.
		keTiep := time.Now().Add(time.Duration(rand.Int64N(int64(e.nhip) + 1)))
		suaLuc := time.Now().Add(time.Duration(rand.ExpFloat64() * *sua * float64(time.Second)))
		for time.Now().Before(het) {
			var tl []traLoi
			if suaLuc.Before(keTiep) {
				if gui := suaLuc.Add(time.Duration(2500+rand.IntN(1000)) * time.Millisecond); gui.Before(keTiep) {
					keTiep = gui
				}
				lan++
				tl = append(tl, traLoi{1 + rand.IntN(10), lan, string(rune('A' + rand.IntN(4)))})
				suaLuc = keTiep.Add(time.Duration(rand.ExpFloat64() * *sua * float64(time.Second)))
			}
			time.Sleep(time.Until(keTiep))
			var k struct {
				Ms int64 `json:"nhip_ms"`
			}
			if do1("lưu bài", func() error {
				return hs.goi("POST", "/api/ts/nhip", e.phien, map[string]any{"tl": tl}, &k)
			}) == nil {
				for _, t := range tl {
					e.daLuu[t.C] = t.G
				}
				e.nhip = time.Duration(k.Ms) * time.Millisecond
			}
			keTiep = time.Now().Add(time.Duration(float64(e.nhip) * (.9 + .2*rand.Float64())))
		}
	})
	fmt.Printf("Nộp bài, rải trong %d giây…\n", *nop)
	motLuot(time.Duration(*nop)*time.Second, func(e *em) {
		if e.phien != "" {
			do1("nộp bài", func() error {
				return hs.goi("POST", "/api/ts/nhip", e.phien, map[string]any{"nop": "tu_nop"}, nil)
			})
		}
	})

	gui, thieu, chuaNop := 0, 0, 0
	for _, c := range cas {
		var kq struct {
			Bai []struct {
				SBD       string `json:"sbd"`
				SoLuu     int    `json:"so_luu"`
				TrangThai string `json:"trang_thai"`
			} `json:"bai"`
		}
		if err := qt.goi("GET", "/api/ca/"+c.ky+"/ket-qua", "", nil, &kq); err != nil {
			return err
		}
		tren := map[string]int{}
		for _, b := range kq.Bai {
			tren[b.SBD] = b.SoLuu
			if b.TrangThai != "da_nop" {
				chuaNop++
			}
		}
		for _, e := range c.em {
			gui += len(e.daLuu)
			if tren[e.SBD] < len(e.daLuu) {
				thieu += len(e.daLuu) - tren[e.SBD]
			}
		}
	}
	loi := d.in(os.Stdout)
	fmt.Printf("\nCâu trả lời máy chủ đã báo lưu: %d. Thiếu trên máy chủ: %d. Em chưa nộp được: %d.\n", gui, thieu, chuaNop)
	if loi > 0 || thieu > 0 || chuaNop > 0 {
		return errors.New("CHƯA ĐẠT: có lượt lỗi hoặc thiếu bài")
	}
	fmt.Println("ĐẠT: không có lượt lỗi, không mất câu nào.")
	return nil
}

// moiKetNoiMotMay cho mỗi kết nối tới chính máy này một địa chỉ 127.x.x.x khác nhau. Máy chủ giới hạn số lượt theo
// địa chỉ, nên nếu mọi em giả lập chung một địa chỉ thì bị chặn oan, không giống phòng máy thật.
func moiKetNoiMotMay() func(context.Context, string, string) (net.Conn, error) {
	var so atomic.Uint32
	return func(nc context.Context, mang, dia string) (net.Conn, error) {
		d := net.Dialer{Timeout: 30 * time.Second}
		if h, _, _ := net.SplitHostPort(dia); h == "localhost" || h == "127.0.0.1" {
			i := so.Add(1)
			mang, d.LocalAddr = "tcp4", &net.TCPAddr{IP: net.IPv4(127, 1, byte(i>>8), byte(i))}
		}
		return d.DialContext(nc, mang, dia)
	}
}
