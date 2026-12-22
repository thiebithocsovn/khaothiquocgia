//go:build !js

package maychu

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// duongHam chạy chương trình cloudflared đặt cạnh KhaoThi.exe để có ngay một địa chỉ https tạm trên Internet.
// Cloudflare chỉ cho dùng loại này để thử: địa chỉ đổi mỗi lần bật, tối đa 200 yêu cầu cùng lúc. Dùng lâu dài thì
// lập đường hầm có tên miền riêng rồi khai vào DiaChiNgoai.
type duongHam struct {
	mu    sync.Mutex
	mien  string
	loi   string
	huy   context.CancelFunc
	xong  chan struct{}
	timTa func() string // đổi khi kiểm thử
}

var mauHam = regexp.MustCompile(`https://([a-z0-9-]+\.trycloudflare\.com)`)

func (d *duongHam) ten() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.mien
}

func (d *duongHam) trangThai() map[string]any {
	d.mu.Lock()
	defer d.mu.Unlock()
	return map[string]any{"bat": d.huy != nil, "ten": d.mien, "loi": d.loi, "co": d.tim() != ""}
}

func (d *duongHam) tim() string {
	if d.timTa != nil {
		return d.timTa()
	}
	if t, err := os.Executable(); err == nil {
		fs, _ := filepath.Glob(filepath.Join(filepath.Dir(t), "cloudflared*"))
		slices.Sort(fs)
		for _, f := range fs {
			if s, err := os.Stat(f); err == nil && s.Mode().IsRegular() && !strings.HasSuffix(f, ".tam") {
				return f
			}
		}
	}
	t, _ := exec.LookPath("cloudflared")
	return t
}

func (d *duongHam) bat(cong int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.huy != nil {
		return nil
	}
	tep := d.tim()
	if tep == "" {
		return errors.New("chưa có file cloudflared cạnh KhaoThi.exe")
	}
	nc, huy := context.WithCancel(context.Background())
	d.huy, d.xong, d.loi = huy, make(chan struct{}), ""
	go func(xong chan struct{}) {
		defer close(xong)
		for lan := 0; nc.Err() == nil; lan++ {
			loi := d.chay(nc, tep, cong)
			if nc.Err() != nil {
				return
			}
			d.mu.Lock()
			d.mien, d.loi = "", loi
			d.mu.Unlock()
			select {
			case <-nc.Done():
			case <-time.After(time.Duration(min(lan+1, 6)) * 5 * time.Second):
			}
		}
	}(d.xong)
	return nil
}

func (d *duongHam) chay(nc context.Context, tep string, cong int) string {
	c := exec.CommandContext(nc, tep, "tunnel", "--no-autoupdate", "--url", fmt.Sprintf("http://localhost:%d", cong))
	ra, vao := io.Pipe()
	c.Stdout, c.Stderr = vao, vao
	c.WaitDelay = 3 * time.Second
	if err := c.Start(); err != nil {
		return "không chạy được cloudflared: " + err.Error()
	}
	go func() { c.Wait(); vao.Close() }()
	cuoi := ""
	q := bufio.NewScanner(ra)
	for q.Scan() {
		if x := mauHam.FindStringSubmatch(q.Text()); x != nil && x[1] != "api.trycloudflare.com" {
			d.mu.Lock()
			d.mien, d.loi = x[1], ""
			d.mu.Unlock()
		}
		if strings.Contains(q.Text(), "ERR") {
			cuoi = q.Text()
		}
	}
	io.Copy(io.Discard, ra)
	if cuoi == "" {
		cuoi = "đường hầm vừa đứt"
	}
	return "Đang nối lại Internet: " + cuoi
}

func (d *duongHam) tat() {
	d.mu.Lock()
	huy, xong := d.huy, d.xong
	d.huy, d.mien, d.loi = nil, "", ""
	d.mu.Unlock()
	if huy != nil {
		huy()
		<-xong
	}
}
