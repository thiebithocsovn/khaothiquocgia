package maychu

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

/*
Học sinh vào thi bằng một đường link trên trang chủ khaothiso.vercel.app. Trang đó chỉ chứa giao diện; đề và bài làm vẫn đi thẳng giữa trình
duyệt của học sinh và máy chủ này. Trang biết máy chủ ở đâu theo một trong hai cách:

	trang/may-chu.json trong kho GitHub ghi địa chỉ Internet cố định của máy chủ: học sinh chỉ cần nhớ link gốc
	link giáo viên gửi có kèm địa chỉ (mc=…): dùng được ngay cả khi địa chỉ thay đổi, hoặc khi chỉ có địa chỉ trong trường
*/

const (
	trangChu  = "https://khaothiso.vercel.app/"    // trang chủ duy nhất; mọi link gửi đi đều mang địa chỉ này
	gocGitHub = "https://thiebithocsovn.github.io" // nơi đặt trang của các bản trước, nay chỉ chuyển sang trang chủ
)

// trangChinhThuc cho biết yêu cầu gọi chéo có đến từ trang của phần mềm không. Em đang làm bài dở ở địa chỉ cũ thì vẫn nộp được.
func trangChinhThuc(goc string) bool {
	return goc == gocGitHub || goc+"/" == trangChu
}

type noiGitHub struct {
	mu  sync.Mutex
	goc string // đổi khi kiểm thử
	dia string // tên miền đang ghi trên trang chủ
	luc time.Time
}

func (g *noiGitHub) dangGhi() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.dia
}

// xem đọc lại file trên trang chủ, nhiều nhất một phút một lần.
func (g *noiGitHub) xem() {
	g.mu.Lock()
	if time.Since(g.luc) < time.Minute {
		g.mu.Unlock()
		return
	}
	g.luc = time.Now()
	goc := g.goc
	g.mu.Unlock()
	if goc == "" {
		goc = trangChu
	}
	r, err := (&http.Client{Timeout: 8 * time.Second}).Get(goc + "may-chu.json?" + url.Values{"t": {time.Now().Format("20060102150405")}}.Encode())
	if err != nil {
		return
	}
	defer r.Body.Close()
	var y struct {
		DiaChi string `json:"dia_chi"`
	}
	if r.StatusCode != 200 || json.NewDecoder(io.LimitReader(r.Body, 1<<14)).Decode(&y) != nil {
		return
	}
	g.mu.Lock()
	g.dia = gonTenMien(y.DiaChi)
	g.mu.Unlock()
}

// linkHocSinh là đường link gửi cho học sinh của một ca thi. Trống khi máy chủ chưa có địa chỉ nào để nối.
func (m *MayChu) linkHocSinh(ma string) string {
	link := trangChu + "hoc-sinh/?ca=" + ma
	if d := strings.TrimPrefix(m.diaChiInternet(), "https://"); d != "" {
		if m.gitHub.dangGhi() == d {
			return link
		}
		return link + "&mc=" + d
	}
	if d := m.DiaChiThi(); len(d) > 0 && strings.HasPrefix(d[0], "http://") {
		return link + "&mc=" + strings.TrimPrefix(d[0], "http://")
	}
	return ""
}
