package maychu

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// trungTamGia đóng vai trang quản trị trung tâm trên Vercel, giữ đúng cách nói chuyện của truc-tuyen/may.js.
type trungTamGia struct {
	mu      sync.Mutex
	url     string
	ma      string
	phan    map[string]map[string]json.RawMessage // máy → phần → nội dung
	bam     map[string]map[string]string
	lenh    map[string][]map[string]any // lệnh chờ của từng máy
	kq      map[string]map[string]any   // mã lệnh → kết quả
	khoa    map[string]string           // khóa công khai của từng máy
	goi     []map[string]any            // mọi lần đồng bộ, đã giải nén
	tep     map[string][]byte
	so      int
	daGo    bool
	hong    bool                      // giả như mất mạng
	khoaMay bool                      // trung tâm đang tạm khóa máy này
	cho     map[string]map[string]any // yêu cầu kết nối chưa duyệt
	vao     map[string]string         // lượt đăng nhập: mã lượt và nơi quay lại
	quanTri []string
	maTr    map[string]string // mã trường do trung tâm cấp; nil là trung tâm bản cũ
	luot    int               // số lần gọi đồng bộ, kể cả lần bị từ chối
	co      bool
	sau     int // trung tâm hẹn máy bao nhiêu giây nữa mới hỏi lại
	hoi     int // số lần hỏi nhanh
	nghi    int // nhịp hỏi lúc vắng người, trả kèm lần đồng bộ
}

func dungTrungTam(t *testing.T) *trungTamGia {
	g := &trungTamGia{ma: "ABCD-EFGH-JKMN", phan: map[string]map[string]json.RawMessage{}, bam: map[string]map[string]string{}, lenh: map[string][]map[string]any{}, kq: map[string]map[string]any{}, khoa: map[string]string{}, tep: map[string][]byte{}, cho: map[string]map[string]any{}, vao: map[string]string{}, quanTri: []string{"qt1"}}
	s := httptest.NewServer(g)
	t.Cleanup(s.Close)
	g.url = s.URL
	return g
}

func (g *trungTamGia) giao(may, id, loai string, y any) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lenh[may] = append(g.lenh[may], map[string]any{"id": id, "loai": loai, "y": y, "nguoi": "Trần Tổng"})
}

func (g *trungTamGia) ketQua(id string) map[string]any {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.kq[id]
}

func (g *trungTamGia) doc(may, phan string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return string(g.phan[may][phan])
}

func (g *trungTamGia) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	tra := func(ma int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(ma)
		json.NewEncoder(w).Encode(v)
	}
	d := strings.TrimSuffix(r.URL.Path, "/")
	if d == "/api/may/dong-bo" {
		g.luot++
	}
	if g.hong {
		http.Error(w, "bảo trì", 502)
		return
	}
	than := func() (y map[string]any) {
		var b io.Reader = r.Body
		if r.Header.Get("Content-Encoding") == "gzip" {
			b, _ = gzip.NewReader(r.Body)
		}
		json.NewDecoder(b).Decode(&y)
		return
	}
	switch d {
	case "/api/may/ket-noi":
		y := than()
		if y["ma"] != g.ma {
			tra(400, map[string]string{"loi": "Mã kết nối không đúng."})
			return
		}
		g.so++
		id := fmt.Sprintf("may%d-abc", g.so)
		g.khoa[id], g.phan[id], g.bam[id] = y["khoa_cong"].(string), map[string]json.RawMessage{}, map[string]string{}
		tra(200, map[string]string{"id": id, "khoa": "khoa-cua-" + id, "ten": "Trường số " + fmt.Sprint(g.so)})
		return
	case "/api/may/xin-noi":
		if r.Method == "GET" {
			break
		}
		y := than()
		g.so++
		id := fmt.Sprintf("may%d-abc", g.so)
		g.khoa[id], g.phan[id], g.bam[id], g.cho[id] = y["khoa_cong"].(string), map[string]json.RawMessage{}, map[string]string{}, y
		tra(200, map[string]string{"id": id, "khoa": "khoa-cua-" + id, "doi_chieu": "4821"})
		return
	case "/api/may/goi":
		g.hoi++
		tra(200, map[string]any{"co": g.co, "xem": false, "sau": g.sau})
		return
	}
	id, khoa, _ := strings.Cut(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), ".")
	if khoa != "khoa-cua-"+id || g.khoa[id] == "" || g.daGo {
		tra(401, map[string]string{"loi": "Đã gỡ.", "ly_do": "da_go"})
		return
	}
	if d == "/api/may/xin-noi" {
		tra(200, map[string]any{"duyet": g.cho[id] == nil, "ten": "Trường đã duyệt"})
		return
	}
	if g.cho[id] != nil && d != "/api/may/ngat" {
		tra(403, map[string]string{"loi": "Đang chờ duyệt.", "ly_do": "cho_duyet"})
		return
	}
	if g.khoaMay {
		tra(403, map[string]string{"loi": "Quản trị trung tâm đang tạm khóa máy chủ này.", "ly_do": "khoa"})
		return
	}
	if c, co := strings.CutPrefix(d, "/api/may/chuyen/"); co {
		switch {
		case r.Method == "PUT":
			g.tep[c], _ = io.ReadAll(r.Body)
			tra(200, map[string]bool{"ok": true})
		case strings.HasSuffix(c, "/xong"):
			g.tep[c], _ = json.Marshal(than())
			tra(200, map[string]bool{"ok": true})
		default:
			w.Write(g.tep[c])
		}
		return
	}
	switch d {
	case "/api/may/xin-vao":
		g.so++
		luot := fmt.Sprintf("luot%d", g.so)
		g.vao[luot] = than()["ve"].(string)
		tra(200, map[string]string{"id": luot})
	case "/api/may/vao":
		if y := than(); y["ma"] == "ma-dung" && g.vao[y["id"].(string)] != "" {
			delete(g.vao, y["id"].(string))
			tra(200, map[string]string{"id": "qt1", "ten": "Trần Tổng"})
			return
		}
		tra(400, map[string]string{"loi": "Lượt đăng nhập này đã dùng hoặc đã quá hạn."})
	case "/api/may/ngat":
		delete(g.khoa, id)
		delete(g.cho, id)
		tra(200, map[string]bool{"ok": true})
	case "/api/may/dong-bo":
		y := than()
		g.goi = append(g.goi, y)
		nhan := []any{}
		for _, x := range y["ket_qua"].([]any) {
			x := x.(map[string]any)
			g.kq[x["id"].(string)] = x
			nhan = append(nhan, x["id"])
		}
		can := []string{}
		for ten, b := range y["bam"].(map[string]any) {
			if v, co := y["phan"].(map[string]any)[ten]; co {
				g.phan[id][ten], _ = json.Marshal(v)
				g.bam[id][ten] = b.(string)
			}
			if g.bam[id][ten] != b {
				can = append(can, ten)
			}
		}
		lenh := []map[string]any{}
		for _, l := range g.lenh[id] {
			if g.kq[l["id"].(string)] == nil {
				lenh = append(lenh, l)
			}
		}
		k := map[string]any{"nghi": g.nghi, "ten": "Trường số 1", "nhan": nhan, "can": can, "lenh": lenh, "xem": false, "quan_tri": g.quanTri}
		if g.maTr != nil {
			k["ma_truong"] = g.maTr
		}
		tra(200, k)
	default:
		tra(404, map[string]string{"loi": "Không có đường dẫn này."})
	}
}

func (x *mayThu) noiTrungTam(g *trungTamGia) string {
	x.t.Helper()
	x.ok("POST", "/api/qt/truc-tuyen", map[string]any{"viec": "noi", "ma": "ABCD-EFGH-JKMN", "dia_chi": g.url}, "")
	id := x.m.CauHinh().TrucTuyen.ID
	x.cho(10*time.Second, func() bool { return g.doc(id, "tai_khoan") != "" })
	return id
}

func (x *mayThu) dongBoNgay() {
	x.t.Helper()
	x.ok("POST", "/api/qt/truc-tuyen", map[string]any{"viec": "dong_bo"}, "")
}

func TestNoiTrungTamVaGuiSoLieu(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	gv := x.truongMoi("THCS Hoa Sen", "sen")
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	if st, _, _ := gv.goi("POST", "/api/qt/truc-tuyen", map[string]any{"viec": "noi", "ma": g.ma, "dia_chi": g.url}, ""); st != 403 {
		t.Fatal("quản trị trường nối được máy chủ:", st)
	}
	if st, k, _ := x.goi("POST", "/api/qt/truc-tuyen", map[string]any{"viec": "noi", "ma": "SAI", "dia_chi": g.url}, ""); st != 400 || k["loi"] != "Mã kết nối không đúng." {
		t.Fatal(st, k)
	}
	if st, _, _ := x.goi("POST", "/api/qt/truc-tuyen", map[string]any{"viec": "noi", "ma": g.ma, "dia_chi": "http://trang-la.vn"}, ""); st != 400 {
		t.Fatal("nối qua đường không mã hóa")
	}
	may := x.noiTrungTam(g)
	k, raw := x.ok("GET", "/api/qt/truc-tuyen", nil, "")
	if k["noi"] != true || k["ten"] != "Trường số 1" || strings.Contains(string(raw), "khoa-cua") {
		t.Fatal(string(raw))
	}
	if s := g.doc(may, "truong"); !strings.Contains(s, "THCS Hoa Sen") || strings.Contains(s, "ma_dang_ky") {
		t.Fatal(s)
	}
	var ca []map[string]any
	json.Unmarshal([]byte(g.doc(may, "ca")), &ca)
	if len(ca) != 1 || ca[0]["ky"] != id || ca[0]["trang_thai"] != truong.DaCham || ca[0]["da_nop"].(float64) < 1 || ca[0]["co_diem"].(float64) < 1 {
		t.Fatal(ca)
	}
	tong, so := 0.0, 0.0
	kq, _ := x.ok("GET", "/api/ca/"+id+"/ket-qua", nil, "")
	for _, b := range kq["bai"].([]any) {
		if b := b.(map[string]any); b["trang_thai"] != "vang" {
			tong, so = tong+b["diem"].(float64), so+1
		}
	}
	if so != ca[0]["co_diem"] || math.Abs(tong/so-ca[0]["diem_tb"].(float64)) > 0.006 {
		t.Fatal("điểm trung bình sai:", tong/so, ca[0]["diem_tb"])
	}
	if s := g.doc(may, "de"); !strings.Contains(s, id) {
		t.Fatal(s)
	}
	// Những gì không được rời máy trường.
	all, _ := json.Marshal(g.goi)
	for _, s := range []string{"Nguyễn Văn An", "000001", "argon2", "ma_dang_ky", "mo_de", "dap_an"} {
		if strings.Contains(string(all), s) {
			t.Error("gửi lên mạng cả", s)
		}
	}
	// Không đổi gì thì lần sau không gửi lại nội dung.
	n := len(g.goi)
	x.dongBoNgay()
	if y := g.goi[len(g.goi)-1]; len(g.goi) != n+1 || len(y["phan"].(map[string]any)) != 0 {
		t.Fatal("gửi lại phần không đổi", len(g.goi)-n, y["phan"])
	}
}

func TestLenhTuTrungTam(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	x.truongMoi("THCS Hoa Sen", "sen")
	may := x.noiTrungTam(g)
	sen, tr := x.idTK("sen"), x.idTruong("THCS Hoa Sen")
	g.giao(may, "l1", "tai_khoan", map[string]any{"lenh": "them", "ho_ten": "Nông Thị Lam", "dang_nhap": "lam", "truong": tr, "cap_hoc": "thcs"})
	g.giao(may, "l2", "tai_khoan", map[string]any{"lenh": "khoa", "id": sen, "ly_do": "Chuyển công tác"})
	g.giao(may, "l3", "truong", map[string]any{"lenh": "khoa", "id": "khong-co"})
	g.giao(may, "l4", "tai_khoan", map[string]any{"lenh": "khoa", "id": x.idTK("quantri")})
	g.giao(may, "l5", "tai_khoan", map[string]any{"lenh": "ma_dang_ky", "truong": tr})
	g.giao(may, "l6", "format", map[string]any{})
	x.dongBoNgay()
	tam := g.ketQua("l1")["kq"].(map[string]any)["mat_khau"].(string)
	if g.ketQua("l1")["ok"] != true || len(tam) != 8 || g.ketQua("l2")["ok"] != true {
		t.Fatal(g.kq)
	}
	for id, chu := range map[string]string{"l3": "Không có trường này", "l4": "quản trị hệ thống cuối cùng", "l5": "không nhận", "l6": "chưa biết"} {
		if k := g.ketQua(id); k["ok"] != false || !strings.Contains(k["loi"].(string), chu) {
			t.Errorf("%s: %v", id, k)
		}
	}
	y := x.trinhDuyetMoi()
	y.ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "lam", "mat_khau": tam}, "")
	if st, _, raw := y.goi("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "sen", "mat_khau": mk}, ""); st == 200 || !strings.Contains(string(raw), "Chuyển công tác") {
		t.Fatal(st, string(raw))
	}
	if s := g.doc(may, "tai_khoan"); !strings.Contains(s, "Nông Thị Lam") || !strings.Contains(s, "Chuyển công tác") {
		t.Fatal("làm xong lệnh mà số liệu trên trung tâm chưa đổi:", s)
	}
	if _, raw := x.ok("GET", "/api/qt/nhat-ky", nil, ""); !strings.Contains(string(raw), "Trần Tổng (quản trị trung tâm)") {
		t.Fatal("nhật ký không ghi ai ra lệnh từ xa")
	}
	if strings.Contains(tepTrucTuyen(t, x), tam) {
		t.Fatal("báo xong rồi mà còn giữ mật khẩu tạm trên đĩa")
	}
}

func tepTrucTuyen(t *testing.T, x *mayThu) string {
	t.Helper()
	b, err := os.ReadFile(x.m.tep(tepLenhXa))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Mất mạng đúng lúc báo kết quả, rồi tắt chương trình: lệnh không được làm lại lần nữa, kết quả vẫn báo được.
func TestLenhKhongLamHaiLan(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	x.truongMoi("THCS Hoa Sen", "sen")
	may := x.noiTrungTam(g)
	g.giao(may, "l1", "tai_khoan", map[string]any{"lenh": "dat_lai", "id": x.idTK("sen")})
	x.m.trucTuyen.saoLam = func() { g.mu.Lock(); g.hong = true; g.mu.Unlock() } // vừa làm xong thì rớt mạng
	x.goi("POST", "/api/qt/truc-tuyen", map[string]any{"viec": "dong_bo"}, "")
	if g.ketQua("l1") != nil {
		t.Fatal("chưa thử được tình huống mất mạng")
	}
	if k, _ := x.ok("GET", "/api/qt/truc-tuyen", nil, ""); k["loi"] == "" {
		t.Fatal("mất liên lạc mà không báo")
	}
	doi := x.m.CauHinh().TaiKhoan
	x.tat()
	g.mu.Lock()
	g.hong = false
	g.mu.Unlock()
	y := bat(t, x.dir)
	y.cho(15*time.Second, func() bool { return g.ketQua("l1") != nil })
	mkMoi := g.ketQua("l1")["kq"].(map[string]any)["mat_khau"].(string)
	for i, a := range y.m.CauHinh().TaiKhoan {
		if a.MatKhau != doi[i].MatKhau {
			t.Fatal("đặt lại mật khẩu hai lần")
		}
	}
	y.trinhDuyetMoi().ok("POST", "/api/gv/dang-nhap", map[string]string{"dang_nhap": "sen", "mat_khau": mkMoi}, "")
}

func TestChuyenDeQuaTrungTam(t *testing.T) {
	a, b, g := dungHeThong(t), dungHeThong(t), dungTrungTam(t)
	a.truongMoi("THCS Hoa Lan", "lan")
	b.truongMoi("THCS Hoa Mai", "mai")
	gv := b.dangNhap("mai")
	mayA, mayB := a.noiTrungTam(g), b.noiTrungTam(g)
	k, _ := a.ok("POST", "/api/tt/mau", map[string]string{}, "")
	de, tr := k["id"].(string), b.idTruong("THCS Hoa Mai")
	g.giao(mayA, "g1", "gui_de", map[string]any{"chuyen": "c1", "de": de, "nhan": []map[string]string{{"may": mayB, "khoa_cong": g.khoa[mayB]}}})
	a.dongBoNgay()
	if g.ketQua("g1")["ok"] != true {
		t.Fatal(g.ketQua("g1"))
	}
	if s := string(g.tep["c1/0"]); len(s) == 0 || strings.Contains(s, "cau_hoi") || strings.Contains(s, "phương trình") {
		t.Fatal("đề đi qua mạng mà đọc được")
	}
	var xong struct {
		SoPhan int               `json:"so_phan"`
		Khoa   map[string]string `json:"khoa"`
	}
	json.Unmarshal(g.tep["c1/xong"], &xong)
	nhan := func(id string, y map[string]any) map[string]any {
		z := map[string]any{"chuyen": "c1", "so_phan": xong.SoPhan, "khoa": xong.Khoa[mayB], "den": []map[string]string{{"loai": "truong", "id": tr}}, "loi_nhan": "Dùng cho lớp 9", "ten": "Đề", "tu": "Trường A"}
		for k, v := range y {
			z[k] = v
		}
		g.giao(mayB, id, "nhan_de", z)
		b.dongBoNgay()
		return g.ketQua(id)
	}
	if r := nhan("n0", map[string]any{"den": []map[string]string{{"loai": "truong", "id": "la"}}}); r["ok"] != false {
		t.Fatal(r)
	}
	if r := nhan("n1", map[string]any{"khoa": xong.Khoa[mayB][:20] + "AAAA" + xong.Khoa[mayB][24:]}); r["ok"] != false {
		t.Fatal("khóa bị sửa mà vẫn mở được đề")
	}
	if k, _ := b.ok("GET", "/api/gv/viec", nil, ""); len(k["ds"].([]any)) != 0 {
		t.Fatal("nhận hỏng mà để lại đề dở dang")
	}
	if r := nhan("n2", nil); r["ok"] != true {
		t.Fatal(r)
	}
	_, raw := gv.ok("GET", "/api/tt/duoc-chia", nil, "")
	if !strings.Contains(string(raw), "Dùng cho lớp 9") || !strings.Contains(string(raw), "Trường A") {
		t.Fatal("giáo viên trường nhận chưa thấy đề:", string(raw))
	}
}

func TestBiGoVaTuNgat(t *testing.T) {
	x, g := dungTruong(t), dungTrungTam(t)
	x.noiTrungTam(g)
	x.ok("POST", "/api/qt/truc-tuyen", map[string]any{"viec": "ngat"}, "")
	if x.m.CauHinh().TrucTuyen != nil || len(g.khoa) != 0 {
		t.Fatal("ngắt mà còn giữ kết nối")
	}
	x.noiTrungTam(g)
	g.mu.Lock()
	g.daGo = true
	g.mu.Unlock()
	x.goi("POST", "/api/qt/truc-tuyen", map[string]any{"viec": "dong_bo"}, "")
	if k, _ := x.ok("GET", "/api/qt/truc-tuyen", nil, ""); k["noi"] != false || !strings.Contains(k["loi"].(string), "gỡ") {
		t.Fatal(k)
	}
}

// Máy dự phòng giữ kết nối để tiếp quản xong thì trung tâm vẫn thấy, nhưng khi chưa tiếp quản thì không tự gửi gì.
func TestMayDuPhongGiuKetNoi(t *testing.T) {
	x, g := dungTruong(t), dungTrungTam(t)
	x.noiTrungTam(g)
	ch := x.m.CauHinh()
	var y CauHinh
	y.nhanChung(ch.phanChung())
	if y.TrucTuyen == nil || y.TrucTuyen.ID != ch.TrucTuyen.ID || y.TrucTuyen.Khoa != ch.TrucTuyen.Khoa {
		t.Fatal("tiếp quản xong thì mất kết nối trung tâm")
	}
	y.Vai = VaiDuPhong
	if y.trucTuyenDuoc() {
		t.Fatal("máy dự phòng tự gửi số liệu")
	}
}

func TestMocDongBo(t *testing.T) {
	luc := func(g, p int) time.Time { return time.Date(2027, 1, 5, g, p, 30, 0, time.Local) }
	for _, y := range []struct {
		truoc, nay time.Time
		muon       bool
	}{
		{luc(9, 1), luc(9, 14), false}, {luc(9, 14), luc(9, 15), true}, {luc(9, 0), luc(9, 31), true},
		{luc(23, 1), luc(23, 46), false}, {luc(23, 46), luc(23, 59).Add(time.Minute), true}, {luc(2, 0), luc(2, 59), false}, {luc(5, 59), luc(6, 0), true},
		{time.Time{}, luc(3, 20), true},
	} {
		if co := toiMocDeu(y.truoc, y.nay); co != y.muon {
			t.Errorf("%s → %s: %v", y.truoc.Format("15:04"), y.nay.Format("15:04"), co)
		}
	}
}

// Danh sách tỉnh trên trang trung tâm phải khớp với danh sách mà máy chủ nhận.
func TestTinhTrenTrangTrungTam(t *testing.T) {
	b, err := os.ReadFile("../trang/quan-tri/quan-tri.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "const TINH = ['"+strings.Join(cacTinh, "', '")+"'];") {
		t.Fatal("hai danh sách tỉnh khác nhau")
	}
}

// Ca đã cất từ bản trước 3.16.0 không có sẵn điểm trung bình: máy chủ phải tự tính bù rồi gửi lên.
func TestCaCuCatTuBanTruocVanCoDiemTrungBinh(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	x.truongMoi("THCS Hoa Sen", "sen")
	id, ma := x.moCaMau()
	x.thiXong(id, ma, "000001")
	may := x.noiTrungTam(g)
	doc := func() map[string]any {
		var ca []map[string]any
		json.Unmarshal([]byte(g.doc(may, "ca")), &ca)
		return ca[0]
	}
	muon := doc()
	if muon["co_diem"].(float64) < 1 {
		t.Fatal(muon)
	}
	x.m.catCaCu(-100*time.Hour, 0)
	x.m.mu.Lock()
	c := x.m.ch.Ca[id]
	cat := *c.Cat
	cat.CoDiem, cat.DiemTB, cat.TinhDiem = 0, 0, false
	c.Cat = &cat
	x.m.datTheCa(id, c)
	x.m.mu.Unlock()
	x.m.tinhBuDiemCat(time.Minute)
	if x.m.ca[id] != nil {
		t.Fatal("tính bù xong mà không cất lại")
	}
	x.dongBoNgay()
	if co := doc(); co["co_diem"] != muon["co_diem"] || co["diem_tb"] != muon["diem_tb"] {
		t.Fatalf("kỳ thi cũ: có %v, muốn %v", co, muon)
	}
}

// Trung tâm từ chối hay đang hỏng thì không gõ cửa mỗi phút, kẻo cơ sở dữ liệu trên mạng không được nghỉ mà hết lượt miễn phí.
func TestBiTuChoiThiGianNhip(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	x.noiTrungTam(g)
	dem := func(n int) int {
		g.mu.Lock()
		truoc := g.luot
		g.mu.Unlock()
		for range n {
			x.m.luotTrucTuyen()
		}
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.luot - truoc
	}
	quaMoc := func() {
		x.m.trucTuyen.mu.Lock()
		x.m.trucTuyen.lanCuoi = time.Now().Add(-2 * time.Hour)
		x.m.trucTuyen.mu.Unlock()
	}
	datG := func(f func()) { g.mu.Lock(); f(); g.mu.Unlock() }
	datG(func() { g.khoaMay = true })
	quaMoc()
	if n := dem(10); n != 1 {
		t.Fatal("máy đang bị khóa mà gọi đồng bộ", n, "lần")
	}
	if k, _ := x.ok("GET", "/api/qt/truc-tuyen", nil, ""); !strings.Contains(k["loi"].(string), "tạm khóa") {
		t.Fatal("không nói rõ máy đang bị khóa:", k)
	}
	datG(func() { g.khoaMay, g.co = false, true }) // mở khóa thì trung tâm báo có việc
	if n := dem(1); n != 1 {
		t.Fatal("mở khóa rồi mà chưa đồng bộ lại")
	}
	datG(func() { g.co, g.hong = false, true })
	quaMoc()
	if n := dem(10); n != 1 {
		t.Fatal("trung tâm đang hỏng mà gọi", n, "lần")
	}
	datG(func() { g.hong = false })
	x.dongBoNgay() // người dùng bấm thì gửi ngay
	if k, _ := x.ok("GET", "/api/qt/truc-tuyen", nil, ""); k["loi"] != "" {
		t.Fatal(k)
	}
}

// Trung tâm hẹn lúc hỏi lại thì máy theo đúng hẹn, nhưng có việc mới thì vẫn báo ngay.
func TestHoiTheoNhipTrungTamHen(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	sen := x.truongMoi("THCS Hoa Sen", "sen")
	x.noiTrungTam(g)
	dem := func(n int) (hoi, dongBo int) {
		g.mu.Lock()
		h, l := g.hoi, g.luot
		g.mu.Unlock()
		for range n {
			x.m.luotTrucTuyen()
		}
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.hoi - h, g.luot - l
	}
	dem(2) // gửi xong số liệu lần đầu
	if h, _ := dem(5); h != 5 {
		t.Fatal("trung tâm bản cũ không hẹn thì vẫn hỏi mỗi lượt:", h)
	}
	g.mu.Lock()
	g.sau = 180
	g.mu.Unlock()
	if h, _ := dem(5); h != 1 {
		t.Fatal("đã hẹn 180 giây mà vẫn hỏi", h, "lần")
	}
	id, _ := sen.moCaMau() // kỳ thi vừa mở là việc phải báo ngay
	if _, l := dem(1); l == 0 {
		t.Fatal("mở kỳ thi mà không báo trung tâm:", id)
	}
	x.m.trucTuyen.mu.Lock()
	x.m.trucTuyen.hoiLai = time.Now().Add(-time.Second)
	x.m.trucTuyen.mu.Unlock()
	if h, _ := dem(5); h != 1 {
		t.Fatal("tới hẹn mà không hỏi:", h)
	}
	g.mu.Lock()
	g.sau, g.nghi = 0, 300 // vắng người: theo nhịp nghỉ của lần đồng bộ gần nhất
	g.mu.Unlock()
	x.dongBoNgay()
	x.m.trucTuyen.mu.Lock()
	x.m.trucTuyen.hoiLai = time.Time{}
	x.m.trucTuyen.mu.Unlock()
	if h, _ := dem(5); h != 1 {
		t.Fatal("không theo nhịp nghỉ trung tâm đã hẹn:", h)
	}
	g.mu.Lock()
	g.sau = 1_000_000 // trung tâm trả số lạ thì không được nghỉ mãi
	g.mu.Unlock()
	x.m.trucTuyen.mu.Lock()
	x.m.trucTuyen.hoiLai = time.Time{}
	x.m.trucTuyen.mu.Unlock()
	dem(1)
	x.m.trucTuyen.mu.Lock()
	defer x.m.trucTuyen.mu.Unlock()
	if x.m.trucTuyen.hoiLai.After(time.Now().Add(16 * time.Minute)) {
		t.Fatal(x.m.trucTuyen.hoiLai)
	}
}

// Đọc dữ liệu trên máy bị trục trặc thì giữ số liệu cũ trên trung tâm, không gửi danh sách rỗng.
func TestDocHongThiKhongGuiDanhSachRong(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	x.truongMoi("THCS Hoa Sen", "sen")
	x.moCaMau()
	may := x.noiTrungTam(g)
	de, tk, tr := g.doc(may, "de"), g.doc(may, "tai_khoan"), g.doc(may, "truong")
	if de == "[]" {
		t.Fatal("chưa có đề")
	}
	x.m.trungTam().Dong()
	x.m.dongBoXa()
	if g.doc(may, "de") != de || g.doc(may, "tai_khoan") != tk || g.doc(may, "truong") != tr {
		t.Fatal("số liệu trên trung tâm bị thay bằng danh sách rỗng:", g.doc(may, "de"), g.doc(may, "tai_khoan"))
	}
}

// Trung tâm quên mất kết quả (cơ sở dữ liệu khôi phục từ bản cũ) thì báo lại, không làm lại.
func TestTrungTamHoiLaiLenhDaBao(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	x.truongMoi("THCS Hoa Sen", "sen")
	may := x.noiTrungTam(g)
	g.giao(may, "l1", "tai_khoan", map[string]any{"lenh": "khoa", "id": x.idTK("sen")})
	x.dongBoNgay()
	x.lenhTK(map[string]any{"lenh": "mo", "id": x.idTK("sen")})
	g.mu.Lock()
	delete(g.kq, "l1")
	g.mu.Unlock()
	x.dongBoNgay()
	if k := g.ketQua("l1"); k == nil || k["ok"] != true {
		t.Fatal("lệnh nằm chờ mãi:", k)
	}
	if x.tk("sen")["trang_thai"] != HoatDong {
		t.Fatal("lệnh cũ bị làm lại lần nữa")
	}
}

// Trường vừa đăng ký thì trung tâm biết ngay, không đợi tới lượt hỏi kế tiếp.
func TestDangKyTruongBaoTrungTamNgay(t *testing.T) {
	x, g := dungHeThong(t), dungTrungTam(t)
	may := x.noiTrungTam(g)
	time.Sleep(6 * time.Second) // qua lượt đầu tiên sau khi mở chương trình, lượt sau còn cách một phút
	x.trinhDuyetMoi().ok("POST", "/api/truong/dang-ky", map[string]string{"ten_truong": "THCS Vừa Xin", "lien_he": "0900 000 000", "ho_ten": "Cô Xin", "dang_nhap": "vuaxin", "mat_khau": mk}, "")
	x.cho(8*time.Second, func() bool { return strings.Contains(g.doc(may, "truong"), "THCS Vừa Xin") })
	if s := g.doc(may, "truong"); !strings.Contains(s, "THCS Vừa Xin") || !strings.Contains(s, ChoDuyet) {
		t.Fatal("trung tâm chưa biết có trường xin vào")
	}
}
