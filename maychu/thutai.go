package maychu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/matma"
	"github.com/thiebithocsovn/khaothiquocgia/trungtam"
	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// ThuTai chạy riêng từ dòng lệnh, không mở cổng, không đụng tới thư mục kỳ thi thật.
// Dùng đúng bộ xử lý HTTP, kho SQLite và cơ chế xác nhận ghi của máy chủ.
func ThuTai(n int, bao func(string, ...any)) error {
	if n < 1 || n > 10000 {
		return fmt.Errorf("chọn từ 1 đến 10.000 học sinh")
	}
	dir, err := os.MkdirTemp("", "KhaoThi-ThuTai-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	bao("Một kỳ thi thử · %d em giả lập · 10 câu mỗi em. Chỉ đo máy và ổ đĩa tạm, chưa đo mạng hay trình duyệt.", n)
	m, err := Mo(dir)
	if err != nil {
		return err
	}
	defer func() {
		if m != nil {
			m.Dong()
		}
	}()
	h := m.Handler()
	var the *http.Cookie
	gv := func(duong string, y any, k any) error {
		b, err := json.Marshal(y)
		if err != nil {
			return err
		}
		r := httptest.NewRequest("POST", "https://localhost/api/"+duong, bytes.NewReader(b))
		r.RemoteAddr = "127.0.0.1:8400"
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://localhost")
		if the != nil {
			r.AddCookie(the)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			return fmt.Errorf("%s: HTTP %d %s", duong, w.Code, w.Body.String())
		}
		for _, t := range w.Result().Cookies() {
			if t.Name == "khaothi" {
				the = t
			}
		}
		if k != nil {
			return json.Unmarshal(w.Body.Bytes(), k)
		}
		return nil
	}
	if err := gv("thiet-lap", map[string]string{"vai": VaiTatCa, "ho_ten": "Giáo viên thử tải", "dang_nhap": "giaovien", "mat_khau": matma.ChuoiNgauNhien(24)}, nil); err != nil {
		return err
	}
	var tao struct{ ID string }
	if err := gv("tt/mau", map[string]int{"so_em": n}, &tao); err != nil {
		return err
	}
	id := tao.ID
	var mo struct{ Ma string }
	if err := gv("tt/ky/"+id+"/mo-ca", map[string]string{}, &mo); err != nil {
		return err
	}
	ma := mo.Ma
	c, _, err := m.caTen(id)
	if err != nil {
		return err
	}
	if c.SoEm() != n {
		return fmt.Errorf("danh sách có %d em, cần %d", c.SoEm(), n)
	}
	ds := c.Phieu()
	phien := make([]string, n)
	goi := func(i int, duong string, y any, k any) error {
		b, err := json.Marshal(y)
		if err != nil {
			return err
		}
		pt := "POST"
		if y == nil {
			pt = "GET"
		}
		r := httptest.NewRequest(pt, "https://thi.example/api/ts/"+duong, bytes.NewReader(b))
		r.RemoteAddr = fmt.Sprintf("10.0.%d.%d:4000", i/250, 1+i%250)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://thi.example")
		if phien[i] != "" {
			r.Header.Set("Authorization", "Bearer "+phien[i])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Body.Len() == 0 {
			return fmt.Errorf("%s HTTP %d", duong, w.Code)
		}
		if k != nil {
			return json.Unmarshal(w.Body.Bytes(), k)
		}
		return nil
	}
	dot := func(ten string, f func(int) error) error {
		ms := make([]time.Duration, n)
		var nhom sync.WaitGroup
		batDau := make(chan struct{})
		loi := make(chan error, n)
		for i := range n {
			nhom.Add(1)
			go func() {
				defer nhom.Done()
				<-batDau
				t0 := time.Now()
				err := f(i)
				ms[i] = time.Since(t0)
				if err != nil {
					loi <- fmt.Errorf("%s: %w", ds[i].SBD, err)
				}
			}()
		}
		luc := time.Now()
		close(batDau)
		nhom.Wait()
		tong := time.Since(luc)
		slices.Sort(ms)
		bao("%s · %d/%d lượt thành công · toàn đợt %v · 99%% trong %v", ten, n-len(loi), n, tong.Round(time.Millisecond), ms[(n*99-1)/100].Round(time.Millisecond))
		if len(loi) > 0 {
			return <-loi
		}
		return nil
	}
	if err := dot("tra họ tên và vào phòng", func(i int) error {
		y := map[string]any{"sbd": ds[i].SBD, "ma_ca": ma, "giao_dien": trungtam.GiaoDienHaiPhan}
		var p yeuCauVao
		if err := goi(i, "tra-cuu", y, &p); err != nil {
			return err
		}
		if p.Ca != id || p.HoTen != ds[i].HoTen || p.Lop != ds[i].Lop {
			return fmt.Errorf("sai họ tên, lớp hoặc sai kỳ thi")
		}
		p.SBD, p.MaCa, p.May, p.GiaoDien = ds[i].SBD, ma, "may-"+ds[i].SBD, trungtam.GiaoDienHaiPhan
		var k truong.KetQuaDangNhap
		if err := goi(i, "dang-nhap", p, &k); err != nil {
			return err
		}
		if k.Phien == "" || k.ThiSinh.SBD != p.SBD {
			return fmt.Errorf("sai phiên")
		}
		phien[i] = k.Phien
		return nil
	}); err != nil {
		return err
	}
	if err := dot("tải đề", func(i int) error {
		if err := goi(i, "de", nil, nil); err != nil {
			return err
		}
		var r truong.TraNhip
		if err := goi(i, "nhip", truong.YeuCauNhip{DaTaiDe: true, CanKhoa: true}, &r); err != nil {
			return err
		}
		if len(r.Khoa) > 0 || r.NhipMs > 7000 {
			return fmt.Errorf("sai nhịp chờ hoặc mở đề sớm")
		}
		return nil
	}); err != nil {
		return err
	}
	if k := c.TongHop(); k.DaTaiDe != n {
		return fmt.Errorf("chỉ có %d máy đã báo tải đề", k.DaTaiDe)
	}
	lenh := "ca/" + id + "/lenh"
	if err := gv(lenh, map[string]string{"lenh": "mo_de"}, nil); err != nil {
		return err
	}
	if err := dot("bấm làm bài và mở đề", func(i int) error {
		var r truong.TraNhip
		if err := goi(i, "nhip", truong.YeuCauNhip{CanKhoa: true, Lam: true}, &r); err != nil {
			return err
		}
		if len(r.Khoa) == 0 || r.HanNop <= r.LamLuc {
			return fmt.Errorf("chưa nhận được khóa đề")
		}
		return nil
	}); err != nil {
		return err
	}
	chon := func(i, cau int) string { return string(rune('A' + (i+cau)%4)) }
	if err := dot("lưu bài", func(i int) error {
		var y truong.YeuCauNhip
		for j := 1; j <= 10; j++ {
			y.TraLoi = append(y.TraLoi, truong.TraLoiGui{C: j, L: int64(j), G: chon(i, j)})
		}
		var r truong.TraNhip
		if err := goi(i, "nhip", y, &r); err != nil {
			return err
		}
		if r.SoLuu != 10 || r.Muon {
			return fmt.Errorf("thiếu câu")
		}
		return nil
	}); err != nil {
		return err
	}
	if err := dot("nộp bài", func(i int) error {
		var r truong.TraNhip
		if err := goi(i, "nhip", truong.YeuCauNhip{Nop: "tu_nop"}, &r); err != nil {
			return err
		}
		if r.NopLuc == 0 {
			return fmt.Errorf("chưa nhận bài")
		}
		return nil
	}); err != nil {
		return err
	}
	if err := gv(lenh, map[string]string{"lenh": "ket_thuc"}, nil); err != nil {
		return err
	}
	m.Dong()
	m, err = Mo(dir)
	if err != nil {
		return err
	}
	c, _, err = m.caTen(id)
	if err != nil {
		return err
	}
	con := map[string]int{}
	for i, em := range ds {
		con[em.SBD] = i
	}
	for _, b := range c.KetQua().Bai {
		i, co := con[b.SBD]
		if !co || b.NopLuc == 0 || len(b.TraLoi) != 10 {
			return fmt.Errorf("bài bị thiếu hoặc trùng sau khi mở lại %s", b.SBD)
		}
		for j := 1; j <= 10; j++ {
			if b.TraLoi[j] != chon(i, j) {
				return fmt.Errorf("sai câu trả lời %s, câu %d", b.SBD, j)
			}
		}
		delete(con, b.SBD)
	}
	if len(con) != 0 {
		return fmt.Errorf("số bài còn thiếu %d", len(con))
	}
	bao("Đã mở lại SQLite và đối chiếu đúng %d bài, %d câu. Cần thi thử trên mạng trường trước khi thi thật.", n, n*10)
	return nil
}
