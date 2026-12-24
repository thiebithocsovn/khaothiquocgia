package maychu

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

// Nhật ký quản trị ghi lại ai đã làm gì với trường, tài khoản và ca thi. File chỉ nối thêm, không sửa dòng cũ;
// việc của từng học sinh nằm trong nhật ký riêng của mỗi ca thi.

type dongQT struct {
	Luc    int64  `json:"luc"`
	ID     string `json:"id"`
	Nguoi  string `json:"nguoi"`
	Truong string `json:"truong,omitempty"`
	Viec   string `json:"viec"`
	CT     string `json:"ct,omitempty"`
}

func (m *MayChu) tepNhatKy() string { return m.tep("nhat-ky-quan-tri.jsonl") }

func (m *MayChu) ghiQT(n nguoiDung, truong, viec, ct string) {
	if m.CauHinh().Vai == VaiDuPhong { // nhật ký trên máy dự phòng là bản chép, không ghi chen vào
		return
	}
	d := dongQT{time.Now().UnixMilli(), n.ID, n.Ten, truong, viec, ct}
	b, _ := json.Marshal(d)
	m.lanVao() // đọc các dòng cũ trước khi nối dòng này
	m.vao.ghi(d)
	m.nhatKyMu.Lock()
	defer m.nhatKyMu.Unlock()
	if err := noiTep(m.tepNhatKy(), append(b, '\n')); err != nil {
		log.Printf("Chưa ghi được nhật ký quản trị: %v", err)
	}
}

func noiTep(ten string, b []byte) error {
	f, err := os.OpenFile(ten, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(b); err != nil {
		return err
	}
	return f.Sync()
}

func daiTep(ten string) int64 {
	s, err := os.Stat(ten)
	if err != nil {
		return 0
	}
	return s.Size()
}

// xemNhatKyQT trả về các dòng mới nhất trước. Quản trị trường chỉ thấy việc của trường mình.
func (m *MayChu) xemNhatKyQT(n nguoiDung, w http.ResponseWriter, r *http.Request) (any, error) {
	if n.Vai != QuanTri && n.Vai != QuanTriTruong {
		return nil, loi(403, "Việc này chỉ quản trị làm được.")
	}
	const toiDa = 400
	// tk: chỉ việc của một người, gồm việc người đó làm và việc quản trị làm với tài khoản đó.
	cua := func(dongQT) bool { return true }
	if id := r.URL.Query().Get("tk"); id != "" {
		ch := m.CauHinh()
		t, err := ch.taiKhoanCua(n, id)
		if err != nil {
			return nil, err
		}
		dn := "(" + t.DangNhap + ")"
		cua = func(d dongQT) bool { return d.ID == id || strings.Contains(d.CT, dn) }
	}
	ds := []dongQT{}
	f, err := os.Open(m.tepNhatKy())
	if err != nil {
		return ds, nil
	}
	defer f.Close()
	if s, _ := f.Stat(); s != nil && s.Size() > 8<<20 { // chỉ đọc phần cuối của file dài
		f.Seek(-8<<20, io.SeekEnd)
	}
	q := bufio.NewScanner(f)
	q.Buffer(nil, 1<<20)
	for q.Scan() {
		var d dongQT
		if json.Unmarshal(q.Bytes(), &d) != nil || !n.quanLyTruong(d.Truong) || !cua(d) {
			continue
		}
		if ds = append(ds, d); len(ds) > 2*toiDa {
			ds = slices.Delete(ds, 0, toiDa)
		}
	}
	slices.Reverse(ds)
	return ds[:min(len(ds), toiDa)], nil
}

// chepNhatKy nối phần nhật ký còn thiếu từ máy chính sang máy dự phòng.
func (m *MayChu) chepNhatKy(tai func(duong string, v any) error, dai int64) error {
	co := daiTep(m.tepNhatKy())
	if co == dai {
		return nil
	}
	if co > dai { // không cùng một file với máy chính: chép lại từ đầu
		os.Rename(m.tepNhatKy(), m.tepNhatKy()+".cu")
		co = 0
	}
	var b bytes.Buffer
	if err := tai(fmt.Sprintf("/api/db/nhat-ky?tu=%d", co), io.Writer(&b)); err != nil {
		return err
	}
	m.nhatKyMu.Lock()
	defer m.nhatKyMu.Unlock()
	return noiTep(m.tepNhatKy(), b.Bytes())
}
