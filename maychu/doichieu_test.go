package maychu

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Một đề, ba lớp, bài làm ngẫu nhiên, có em mất mạng gửi dồn, gửi trùng, gửi lộn thứ tự, đổi máy giữa chừng, vắng, không nộp.
// Sau đó đối chiếu từng câu trả lời và từng điểm ở mọi nơi lưu: tệp ca thi, trang kết quả, bảng điểm Excel, bảng điểm gộp của
// đề, tổng hợp nhiều ca, thư mục lưu trữ, trang quản trị trung tâm, và máy mới sau khi chép dữ liệu cũ sang.
func TestSoLieuKhopOMoiNoiLuu(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	x.truongMoi("THCS Hoa Sen", "sen")
	may := x.noiTrungTam(g)
	id := x.kyMoi()
	T := "/api/tt/ky/" + id
	x.ok("PATCH", T, map[string]any{"ten": "Đối chiếu", "mon": "Toán"}, "")
	const soEm = 8
	for _, l := range []string{"6A", "6B", "6C"} {
		if ma, s := x.guiTep(T+"/them-lop?doi_sbd=1", dsLop(l, soEm), nil); ma != 200 {
			t.Fatal(ma, s)
		}
	}
	x.ok("POST", T+"/tron", nil, "")
	k, _ := x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	type caLop struct{ ky, ma, lop string }
	cas := []caLop{}
	for _, c := range k["ca"].([]any) {
		c := c.(map[string]any)
		cas = append(cas, caLop{c["ky"].(string), c["ma"].(string), fmt.Sprint(c["lop"].([]any)[0])})
	}
	if len(cas) != 3 {
		t.Fatal(k)
	}

	// Học sinh làm bài. dung giữ câu trả lời cuối cùng mà máy học sinh đã được báo là lưu xong.
	type khoaEm struct{ lop, sbd string }
	dung, vang := map[khoaEm][]string{}, map[khoaEm]bool{}
	var mu sync.Mutex
	var cho sync.WaitGroup
	for i, c := range cas {
		x.ok("POST", "/api/ca/"+c.ky+"/lenh", map[string]any{"lenh": "mo_de"}, "")
		_, ct, _, _ := x.m.caTheoMa(c.ma)
		for j, s := range ct.Phieu() {
			e, ng := khoaEm{c.lop, s.SBD}, rand.New(rand.NewPCG(uint64(i), uint64(j)))
			if j == 7 {
				vang[e] = true
				continue
			}
			cho.Add(1)
			go func() {
				defer cho.Done()
				gui := func(p string, than map[string]any) {
					if n, _, raw := x.goi("POST", "/api/ts/nhip", than, p); n != 200 {
						t.Error(e, n, string(raw))
					}
				}
				vao := func(may string) (int, string) {
					n, k, _ := x.goi("POST", "/api/ts/dang-nhap", map[string]any{"ma_ca": c.ma, "sbd": s.SBD, "may": may + c.lop + s.SBD, "giao_dien": 3140}, "")
					p, _ := k["phien"].(string)
					return n, p
				}
				_, p := vao("may1")
				gui(p, map[string]any{"lam": true})
				bai, l := make([]string, 10), int64(0)
				tl := func(c int, l int64, g string) map[string]any { return map[string]any{"c": c, "l": l, "g": g} }
				doan := func(c int) string {
					switch {
					case c <= 6:
						return string("ABCD"[ng.IntN(4)])
					case c <= 8:
						b := make([]byte, 4)
						for i := range b {
							b[i] = "DS"[ng.IntN(2)]
						}
						return string(b)
					}
					return []string{"2,5", "2", "7"}[ng.IntN(3)]
				}
				lam := func(n int, chiMot bool) { // chiMot: có mạng, mỗi câu gửi một lần; không thì gửi dồn
					don := []any{}
					for range n {
						c := 1 + ng.IntN(10)
						l++
						bai[c-1] = doan(c)
						don = append(don, tl(c, l, bai[c-1]))
						if chiMot {
							gui(p, map[string]any{"tl": don[len(don)-1:]})
						}
					}
					if !chiMot {
						ng.Shuffle(len(don), func(i, j int) { don[i], don[j] = don[j], don[i] })
						gui(p, map[string]any{"tl": don})
						gui(p, map[string]any{"tl": don[:len(don)/2]}) // chưa nhận được trả lời nên gửi lại
					}
				}
				lam(5, true)
				lam(9, false)
				if j%3 == 1 { // hỏng máy, sang máy khác
					if n, _ := vao("may2"); n != 400 {
						t.Error("đổi máy mà không phải xin", n)
					}
					x.ok("POST", "/api/gt/"+c.ky+"/lenh", map[string]any{"lenh": "cho_doi_may", "sbd": []string{s.SBD}}, "")
					cu := p
					n, moi := vao("may2")
					if n != 200 {
						t.Error("không vào được máy mới", n)
					}
					p = moi
					lam(3, true)
					if n, _, _ := x.goi("POST", "/api/ts/nhip", map[string]any{"tl": []any{tl(1, l+50, "D")}}, cu); n == 200 {
						t.Error("máy cũ vẫn sửa được bài")
					}
				}
				if j%4 != 2 { // còn lại không bấm nộp, máy chủ thu
					gui(p, map[string]any{"nop": "tu_nop"})
				}
				mu.Lock()
				dung[e] = bai
				mu.Unlock()
			}()
		}
	}
	cho.Wait()
	if t.Failed() {
		return
	}
	for _, c := range cas {
		x.ok("POST", "/api/ca/"+c.ky+"/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
		x.ok("POST", "/api/ca/"+c.ky+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
	}

	hang := func(s string) (r [][]string) {
		for _, d := range strings.Split(s, "\n") {
			r = append(r, strings.Split(d, "|"))
		}
		return
	}
	so := func(s string) float64 {
		f, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
		if err != nil {
			t.Errorf("điểm %q: %v", s, err)
		}
		return f
	}
	khop := func(noi string, e khoaEm, co, muon float64) {
		if math.Abs(co-muon) > 0.0001 {
			t.Errorf("%s, lớp %s em %s: có %v, muốn %v", noi, e.lop, e.sbd, co, muon)
		}
	}
	diem := map[khoaEm]float64{}
	tongLop := map[string][2]float64{}
	kys := []string{}
	for _, c := range cas {
		kys = append(kys, c.ky)
		d := x.luuXong(c.ky)
		// Đáp án theo mã đề, để tự chấm lại độc lập với chương trình.
		da := hang(docBang(t, filepath.Join(d, "Đáp án.xlsx"), "Đáp án"))
		cot := map[string]int{}
		for i, h := range da[0] {
			cot[strings.TrimPrefix(h, "Mã ")] = i
		}
		cham := func(ma string, bai []string) (s float64) {
			for i, g := range bai {
				dap := strings.ReplaceAll(da[i+1][cot[ma]], "Đ", "D")
				switch {
				case i < 6 && g == dap:
					s += 0.75
				case i == 6 || i == 7:
					n := 0
					for y := range 4 {
						if g != "" && g[y] == dap[y] {
							n++
						}
					}
					s += 1.75 * []float64{0, .1, .25, .5, 1}[n]
				case i > 7 && g == dap:
					s++
				}
			}
			return math.Round(s*100) / 100
		}
		// Trang kết quả.
		kq, _ := x.ok("GET", "/api/ca/"+c.ky+"/ket-qua", nil, "")
		maDe := map[string]string{}
		for _, b := range kq["bai"].([]any) {
			b := b.(map[string]any)
			e := khoaEm{c.lop, b["sbd"].(string)}
			maDe[e.sbd] = b["ma_de"].(string)
			if (b["trang_thai"] == "vang") != vang[e] {
				t.Error("sai em vắng", e, b["trang_thai"])
			}
			if !vang[e] {
				diem[e] = b["diem"].(float64)
				khop("trang kết quả", e, diem[e], cham(maDe[e.sbd], dung[e]))
				v := tongLop[c.lop]
				tongLop[c.lop] = [2]float64{v[0] + diem[e], v[1] + 1}
			}
		}
		if len(maDe) != soEm {
			t.Fatal(c.lop, len(maDe))
		}
		// Tệp ca thi trên ổ đĩa, đọc thẳng.
		db, err := sql.Open("sqlite3", "file:"+filepath.ToSlash(x.m.tepCa(c.ky))+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		trongTep := map[khoaEm]map[int]string{}
		r, err := db.Query("SELECT sbd, cau, gia_tri FROM cau_tra_loi")
		if err != nil {
			t.Fatal(err)
		}
		for r.Next() {
			var s, gt string
			var cau int
			r.Scan(&s, &cau, &gt)
			e := khoaEm{c.lop, s}
			if trongTep[e] == nil {
				trongTep[e] = map[int]string{}
			}
			trongTep[e][cau] = gt
		}
		r.Close()
		db.Close()
		for e, bai := range dung {
			if e.lop != c.lop {
				continue
			}
			for i, g := range bai {
				if trongTep[e][i+1] != g {
					t.Errorf("tệp kỳ thi, em %v câu %d: có %q, muốn %q", e, i+1, trongTep[e][i+1], g)
				}
			}
		}
		// Bảng điểm Excel tải về, và bảng trong thư mục lưu trữ.
		_, _, tai := x.tho("GET", "/api/ca/"+c.ky+"/bang-diem.xlsx", nil, "")
		f := filepath.Join(t.TempDir(), "b.xlsx")
		if err := luuFile(f, tai); err != nil {
			t.Fatal(err)
		}
		for noi, s := range map[string]string{"bảng điểm tải về": docBang(t, f, "Bảng điểm"), "bảng điểm lưu trữ": docBang(t, filepath.Join(d, "Kết quả.xlsx"), "Bảng điểm")} {
			n := 0
			for _, h := range hang(s) {
				e := khoaEm{c.lop, h[0]}
				if _, co := maDe[h[0]]; !co {
					continue
				}
				n++
				if vang[e] {
					if h[6] != "Vắng" {
						t.Error(noi, e, h)
					}
					continue
				}
				khop(noi, e, so(h[6]), diem[e])
			}
			if n != soEm {
				t.Errorf("%s lớp %s có %d em", noi, c.lop, n)
			}
		}
		for _, h := range hang(docBang(t, filepath.Join(d, "Kết quả.xlsx"), "Bài làm")) {
			if bai, co := dung[khoaEm{c.lop, h[0]}]; co {
				for i, g := range bai {
					o := ""
					if i+4 < len(h) {
						o = strings.ReplaceAll(h[i+4], "Đ", "D")
					}
					if o != g {
						t.Errorf("bài làm lưu trữ, em %s câu %d: có %q, muốn %q", h[0], i+1, o, g)
					}
				}
			}
		}
	}

	// Bảng điểm gộp ba lớp của đề, và tổng hợp nhiều ca.
	theoEm := func(noi string, ds []map[string]any, lay func(map[string]any) (float64, bool)) {
		if len(ds) != 3*soEm {
			t.Fatalf("%s có %d em", noi, len(ds))
		}
		for _, d := range ds {
			e := khoaEm{d["lop"].(string), d["sbd"].(string)}
			v, vg := lay(d)
			if vg != vang[e] {
				t.Error(noi, "sai em vắng", e)
			} else if !vg {
				khop(noi, e, v, diem[e])
			}
		}
	}
	var gop []map[string]any
	x.cho(20*time.Second, func() bool {
		_, raw := x.ok("GET", T+"/bang-diem", nil, "")
		json.Unmarshal(raw, &gop)
		n := 0
		for _, d := range gop {
			if d["diem"] != nil {
				n++
			}
		}
		return n == 3*soEm
	})
	theoEm("bảng điểm của đề", gop, func(d map[string]any) (float64, bool) { return d["diem"].(float64), d["vang"].(bool) })
	_, raw := x.ok("GET", "/api/gv/tong-hop?ca="+strings.Join(kys, ","), nil, "")
	var th struct{ Em []map[string]any }
	json.Unmarshal(raw, &th)
	theoEm("tổng hợp nhiều kỳ thi", th.Em, func(d map[string]any) (float64, bool) {
		v, _ := d["diem"].([]any)[0].(float64)
		return v, d["vang"].([]any)[0].(bool)
	})

	// Trang quản trị trung tâm.
	soTrungTam := func(x *mayThu, noi string) {
		x.dongBoNgay()
		var tt []map[string]any
		json.Unmarshal([]byte(g.doc(may, "ca")), &tt)
		if len(tt) != 3 {
			t.Fatal(noi, tt)
		}
		for _, c := range tt {
			v := tongLop[c["lop"].(string)]
			if c["so_em"].(float64) != soEm || c["da_vao"].(float64) != soEm-1 || c["da_nop"].(float64) != soEm-1 || c["co_diem"].(float64) != v[1] || math.Abs(c["diem_tb"].(float64)-v[0]/v[1]) > 0.0051 {
				t.Errorf("%s, lớp %v: %v, muốn trung bình %v", noi, c["lop"], c, v[0]/v[1])
			}
		}
	}
	soTrungTam(x, "trung tâm")

	// Chép dữ liệu sang máy mới và dùng tiếp: điểm từng em và số liệu trên trung tâm vẫn vậy.
	x.tat()
	y := bat(t, t.TempDir())
	y.ok("POST", "/api/qt/du-lieu-cu", map[string]any{"viec": "nhap", "duong": x.dir}, "")
	if _, loi := y.xongNhap(); loi != "" {
		t.Fatal(loi)
	}
	y.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "quantri", "mat_khau": mk}, "")
	_, raw = y.ok("GET", "/api/gv/tong-hop?ca="+strings.Join(kys, ","), nil, "")
	th.Em = nil
	json.Unmarshal(raw, &th)
	theoEm("máy mới", th.Em, func(d map[string]any) (float64, bool) {
		v, _ := d["diem"].([]any)[0].(float64)
		return v, d["vang"].([]any)[0].(bool)
	})
	soTrungTam(y, "trung tâm sau khi đổi máy")
}
