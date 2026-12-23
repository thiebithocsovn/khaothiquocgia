package maychu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// Kiểm tra một ca lớn qua bộ xử lý HTTP và SQLite thật trong thư mục tạm.
// Mỗi thí sinh là một goroutine với địa chỉ mạng nội bộ giả lập. Không gọi
// ra Internet. Kết quả không đo băng thông, trình duyệt hay proxy sản xuất.
func TestMotNghinThiSinhCungCa(t *testing.T) {
	if testing.Short() {
		t.Skip("bỏ qua ca lớn khi kiểm thử nhanh")
	}
	const n = 1000
	x := dungTruong(t)
	k, _ := x.ok("POST", "/api/tt/mau", map[string]int{"so_em": n}, "")
	id := k["id"].(string)
	k, _ = x.ok("POST", "/api/tt/ky/"+id+"/mo-ca", map[string]string{}, "")
	ma := k["ma"].(string)
	c, _, err := x.m.caTen(id)
	if err != nil || c.SoEm() != n {
		t.Fatal("chưa đủ thí sinh", err)
	}
	ds := c.Phieu()
	h := x.m.Handler()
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
	dot := func(ten string, f func(int) error) {
		t.Helper()
		var nhom sync.WaitGroup
		batDau := make(chan struct{})
		loi := make(chan error, n)
		for i := range n {
			nhom.Add(1)
			go func() {
				defer nhom.Done()
				<-batDau
				if err := f(i); err != nil {
					loi <- fmt.Errorf("%s: %w", ds[i].SBD, err)
				}
			}()
		}
		luc := time.Now()
		close(batDau)
		nhom.Wait()
		t.Logf("%s: %d/%d thành công trong %s", ten, n-len(loi), n, time.Since(luc))
		if len(loi) > 0 {
			t.Fatal(<-loi)
		}
	}
	dot("tra họ tên và vào phòng", func(i int) error {
		y := map[string]string{"sbd": ds[i].SBD, "ma_ca": ma}
		var p yeuCauVao
		if err := goi(i, "tra-cuu", y, &p); err != nil {
			return err
		}
		if p.Ca != id || p.HoTen != ds[i].HoTen || p.Lop != ds[i].Lop {
			return fmt.Errorf("sai họ tên, lớp hoặc sai ca")
		}
		p.SBD, p.MaCa, p.May = ds[i].SBD, ma, "may-"+ds[i].SBD
		var k truong.KetQuaDangNhap
		if err := goi(i, "dang-nhap", p, &k); err != nil {
			return err
		}
		if k.Phien == "" || k.ThiSinh.SBD != p.SBD {
			return fmt.Errorf("sai phiên")
		}
		phien[i] = k.Phien
		return nil
	})
	dot("tải đề", func(i int) error { return goi(i, "de", nil, nil) })
	lenh := "/api/ca/" + id + "/lenh"
	x.ok("POST", lenh, map[string]string{"lenh": "mo_de"}, "")
	_, bd := c.TrangThai()
	time.Sleep(time.Duration(bd-x.m.gio()+30) * time.Millisecond)
	dot("mở đề", func(i int) error {
		var r truong.TraNhip
		if err := goi(i, "nhip", truong.YeuCauNhip{CanKhoa: true}, &r); err != nil {
			return err
		}
		if len(r.Khoa) == 0 {
			return fmt.Errorf("chưa nhận được khóa đề")
		}
		return nil
	})
	chon := func(i, cau int) string { return string(rune('A' + (i+cau)%4)) }
	dot("lưu bài", func(i int) error {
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
	})
	dot("nộp bài", func(i int) error {
		var r truong.TraNhip
		if err := goi(i, "nhip", truong.YeuCauNhip{Nop: "tu_nop"}, &r); err != nil {
			return err
		}
		if r.NopLuc == 0 {
			return fmt.Errorf("chưa nhận bài")
		}
		return nil
	})
	x.ok("POST", lenh, map[string]string{"lenh": "ket_thuc"}, "")
	x.tat()
	lai := bat(t, x.dir)
	c, _, err = lai.m.caTen(id)
	if err != nil {
		t.Fatal(err)
	}
	con := map[string]int{}
	for i, em := range ds {
		con[em.SBD] = i
	}
	for _, b := range c.KetQua().Bai {
		i, co := con[b.SBD]
		if !co || b.NopLuc == 0 || len(b.TraLoi) != 10 {
			t.Fatal("bài bị thiếu hoặc trùng sau khi mở lại", b.SBD)
		}
		for j := 1; j <= 10; j++ {
			if b.TraLoi[j] != chon(i, j) {
				t.Fatal("sai câu trả lời", b.SBD, j)
			}
		}
		delete(con, b.SBD)
	}
	if len(con) != 0 {
		t.Fatal("số bài còn thiếu", len(con))
	}
}
