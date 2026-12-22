// Package gialap đóng vai nhiều học sinh cùng thi, để đo máy chủ và mạng thật trước ngày thi.
package gialap

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"sort"
	"sync"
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
	for _, k := range []string{"đăng nhập", "tải đề", "nhận khóa", "lưu bài", "nộp bài"} {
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
	case *bytes.Buffer:
		b, loai, tok = v, tok, ""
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
	MaRieng string `json:"ma_rieng"`
	phien   string
	phienSo int64
	daLuu   map[int]string
}

// Chay là lệnh con "gia-lap".
func Chay(args []string) error {
	fs := flag.NewFlagSet("gia-lap", flag.ExitOnError)
	goc := fs.String("may-chu", "http://localhost:8080", "địa chỉ máy chủ, ví dụ https://192.168.1.10")
	mk := fs.String("mat-khau", "", "mật khẩu quản trị")
	so := fs.Int("so", 1000, "số học sinh giả lập khi tự tạo ca thi thử")
	giay := fs.Int("giay", 120, "thời gian làm bài giả lập, tính bằng giây")
	vao := fs.Int("vao", 30, "rải đăng nhập và tải đề trong bao nhiêu giây")
	nop := fs.Int("nop", 60, "rải nộp bài trong bao nhiêu giây")
	ma := fs.String("ma-mo-de", "", "mã mở đề của ca đang mở; để trống thì tự tạo ca thi thử (chỉ trên máy vai trò dùng thử)")
	fs.Parse(args)
	if *mk == "" {
		return errors.New("cần -mat-khau, là mật khẩu quản trị của máy chủ")
	}
	jar, _ := cookiejar.New(nil)
	// Chương trình đo không kiểm chứng chỉ: nó chỉ gửi bài giả, không gửi gì cần giữ kín ngoài mật khẩu của người chạy.
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, MaxIdleConnsPerHost: 20000, MaxIdleConns: 20000, Proxy: nil}
	qt := &may{*goc, &http.Client{Jar: jar, Timeout: 5 * time.Minute, Transport: tr}}
	hs := &may{*goc, &http.Client{Timeout: 60 * time.Second, Transport: tr}}
	if err := qt.goi("POST", "/api/qt/dang-nhap", "", map[string]string{"mat_khau": *mk}, nil); err != nil {
		return fmt.Errorf("đăng nhập quản trị: %w", err)
	}
	if *ma == "" {
		fmt.Printf("Tạo ca thi thử %d em…\n", *so)
		m, err := taoCa(qt, *so)
		if err != nil {
			return err
		}
		*ma = m
	}
	var ph struct {
		Ten     string `json:"ten"`
		ThiSinh []*em  `json:"thi_sinh"`
	}
	if err := qt.goi("GET", "/api/qt/phieu", "", nil, &ph); err != nil {
		return err
	}
	ds := ph.ThiSinh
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
		}
		if do1("đăng nhập", func() error {
			return hs.goi("POST", "/api/ts/dang-nhap", "", map[string]string{"sbd": e.SBD, "ma_rieng": e.MaRieng, "may": "gia-lap-" + e.SBD}, &k)
		}) != nil {
			return
		}
		e.phien, e.phienSo, e.daLuu = k.Phien, k.PhienSo, map[int]string{}
		var de []byte
		do1("tải đề", func() error { return hs.goi("GET", "/api/ts/de", e.phien, nil, &de) })
	})
	if err := qt.goi("POST", "/api/qt/lenh", "", map[string]string{"lenh": "mo_de", "ma": *ma}, nil); err != nil {
		return fmt.Errorf("mở đề: %w", err)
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
			err := hs.goi("POST", "/api/ts/nhip", e.phien, map[string]any{"khoa": true}, &k)
			if err == nil && len(k.Khoa) != 32 {
				err = errors.New("máy chủ chưa phát khóa")
			}
			return err
		})
		lan := e.phienSo * 1_000_000
		for time.Now().Before(het) {
			time.Sleep(time.Duration(4500+rand.IntN(1000)) * time.Millisecond)
			var tl []traLoi
			if rand.IntN(3) > 0 { // cứ ba nhịp thì hai nhịp có câu mới sửa
				lan++
				tl = append(tl, traLoi{1 + rand.IntN(10), lan, string(rune('A' + rand.IntN(4)))})
			}
			if do1("lưu bài", func() error {
				return hs.goi("POST", "/api/ts/nhip", e.phien, map[string]any{"tl": tl}, nil)
			}) == nil {
				for _, t := range tl {
					e.daLuu[t.C] = t.G
				}
			}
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

	var kq struct {
		Bai []struct {
			SBD       string `json:"sbd"`
			SoLuu     int    `json:"so_luu"`
			TrangThai string `json:"trang_thai"`
		} `json:"bai"`
	}
	if err := qt.goi("GET", "/api/qt/ket-qua", "", nil, &kq); err != nil {
		return err
	}
	tren := map[string]int{}
	chuaNop := 0
	for _, b := range kq.Bai {
		tren[b.SBD] = b.SoLuu
		if b.TrangThai != "da_nop" {
			chuaNop++
		}
	}
	gui, thieu := 0, 0
	for _, e := range ds {
		gui += len(e.daLuu)
		if tren[e.SBD] < len(e.daLuu) {
			thieu += len(e.daLuu) - tren[e.SBD]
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

func taoCa(qt *may, so int) (string, error) {
	var k struct{ ID string }
	if err := qt.goi("POST", "/api/tt/mau", "", map[string]int{"so_em": so}, &k); err != nil {
		return "", fmt.Errorf("tạo ca thử (cần chạy ngay trên máy có vai trò dùng thử): %w", err)
	}
	var ma struct {
		MoDe string `json:"mo_de"`
		Nap  map[string]string
	}
	if err := qt.goi("GET", "/api/tt/ky/"+k.ID+"/ma", "", nil, &ma); err != nil {
		return "", err
	}
	for tr, nap := range ma.Nap {
		var g []byte
		if err := qt.goi("GET", "/api/tt/ky/"+k.ID+"/goi/"+url.PathEscape(tr), "", nil, &g); err != nil {
			return "", err
		}
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		w.WriteField("ma", nap)
		p, _ := w.CreateFormFile("file", "g.goide")
		p.Write(g)
		w.Close()
		if err := qt.goi("POST", "/api/qt/nap-goi", w.FormDataContentType(), &b, nil); err != nil {
			return "", err
		}
	}
	if err := qt.goi("POST", "/api/qt/lenh", "", map[string]string{"lenh": "chon_ca", "ca": k.ID}, nil); err != nil {
		return "", err
	}
	return ma.MoDe, nil
}
