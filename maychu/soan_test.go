package maychu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/may"
	"github.com/thiebithocsovn/khaothiquocgia/web"
	"github.com/thiebithocsovn/khaothiquocgia/word"
)

func (x *mayThu) tho(pt, duong string, b []byte, tok string, dau ...string) (int, http.Header, []byte) {
	x.t.Helper()
	r, _ := http.NewRequest(pt, fmt.Sprintf("http://localhost:%d%s", x.http, duong), bytes.NewReader(b))
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	if len(dau) == 2 {
		r.Header.Set(dau[0], dau[1])
	}
	p, err := x.c.Do(r)
	if err != nil {
		x.t.Fatal(err)
	}
	defer p.Body.Close()
	raw, _ := io.ReadAll(p.Body)
	return p.StatusCode, p.Header, raw
}

// Trọn một ca thi soạn trên trang: nháp, đề Word, phiếu, mở ca có xác nhận, nộp tệp, trạm in, chấm tay.
func TestTronCaThiSoanTrenTrang(t *testing.T) {
	x := dungTruong(t)
	k, _ := x.ok("POST", "/api/tt/nhap", map[string]any{"gio_du_kien": time.Now()}, "")
	id := k["id"].(string)
	T := "/api/tt/ky/" + id
	k, _ = x.ok("GET", T, nil, "")
	if s := k["san_sang"].([]any); k["ten"] != "Kỳ thi mới" || s[0].(map[string]any)["chu"] != "Kỳ thi chưa có câu hỏi." {
		t.Fatalf("%v", k)
	}
	dau := k["dau"]
	x.ok("PATCH", T, map[string]any{"mon": "Tin học 8"}, "")
	k, _ = x.ok("PATCH", T, map[string]any{"cai_dat": map[string]any{"phieu": map[string]any{"giam_thi": "  Trần Thị   Mẫu "}}}, "")
	cd := k["cai_dat"].(map[string]any)
	if ph := cd["phieu"].(map[string]any); k["mon"] != "Tin học 8" || ph["giam_thi"] != "Trần Thị Mẫu" || ph["tu_in"] != true || cd["loai_hinh"] != "tai_truong" || cd["thang_10"] != true {
		t.Fatalf("sửa một trường làm mất trường khác: %v", k)
	}
	if k2, _ := x.ok("GET", T+"/dau", nil, ""); k2["dau"] == dau || k2["dau"] != k["dau"] {
		t.Error("dấu không đổi sau khi sửa")
	}
	if ma, _, _ := x.goi("PATCH", T, map[string]any{"phut": 0}, ""); ma != 400 {
		t.Error("nhận 0 phút")
	}
	f, loai := tepGui("de.docx", word.Mau(), nil)
	if k, _ = x.ok("POST", T+"/cau-hoi", f, loai); k["so"] != 7.0 {
		t.Fatal(k)
	}
	// Thêm rồi xóa một câu có mã độc.
	k, _ = x.ok("POST", T+"/cau", map[string]any{"viec": "luu", "cau": map[string]any{"loai": "TL", "nd": `<img src=x onerror=alert(1)>Viết`, "dap_an": "", "diem": 1}}, "")
	if k["so_cau"] != 8.0 {
		t.Fatal(k)
	}
	_, raw := x.ok("GET", T+"/cau-hoi", nil, "")
	if bytes.Contains(raw, []byte("onerror")) {
		t.Error("nội dung câu chưa được làm sạch")
	}
	ma := maCauCuoi(string(raw))
	x.ok("POST", T+"/cau", map[string]any{"viec": "xoa", "id": ma}, "")
	if st, k, _ := x.goi("POST", T+"/cau", map[string]any{"viec": "luu", "cau": map[string]any{"id": ma, "lan": 1, "loai": "TL", "nd": "x", "diem": 1}}, ""); st != 409 || k["ly_do"] != "da_xoa" {
		t.Error(st, k)
	}
	f, loai = tepGui("ds.xlsx", excel.DanhSachThu(6), nil)
	x.ok("POST", T+"/thi-sinh", f, loai)
	x.gioChung(strings.TrimPrefix(T, "/api/tt/ky/"))
	x.ok("PATCH", T, map[string]any{"cai_dat": map[string]bool{"thuc_hanh_chung": true}}, "")
	if st, k, _ := x.goi("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, ""); st != 400 {
		t.Error("mở được kỳ thi khi chưa trộn đề", k)
	}
	x.ok("POST", T+"/tron", map[string]any{}, "")
	st, k, _ := x.goi("POST", T+"/mo-ca", map[string]any{}, "")
	if st != 409 || len(k["canh_bao"].([]any)) != 2 { // thực hành, in đáp án
		t.Fatal(st, k)
	}
	k, _ = x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	maCa := k["ma"].(string)

	// Ca đang mở: đề khóa lại, riêng phiếu vẫn sửa được.
	if st, _, _ := x.goi("PATCH", T, map[string]any{"ten": "Đổi"}, ""); st != 400 {
		t.Error("đổi tên được khi kỳ thi đang mở")
	}
	if st, _, _ := x.goi("PATCH", T, map[string]any{"cai_dat": map[string]any{"lam_tron": true}}, ""); st != 400 {
		t.Error("đổi cách chấm được khi kỳ thi đang mở")
	}
	x.ok("PATCH", T, map[string]any{"cai_dat": map[string]any{"phieu": map[string]any{"giam_thi": "Lý Văn B", "truong": "TH & THCS Thử"}}}, "")

	if st, k, _ := x.goi("POST", "/api/ts/dang-nhap", map[string]string{"sbd": "000001", "ma_ca": maCa, "may": "cu", "lop": "9A"}, ""); st != 409 || k["ly_do"] != "giao_dien_cu" {
		t.Error("trang học sinh cũ vào được kỳ thi có câu nó không hiện", st, k)
	}
	// Đề mẫu có câu thực hành kèm các ý: trang học sinh bản 3.6 không hiện được nên cũng bị chặn.
	if st, k, _ := x.goi("POST", "/api/ts/dang-nhap", map[string]any{"sbd": "000001", "ma_ca": maCa, "may": "cu", "lop": "9A", "giao_dien": 360}, ""); st != 409 || k["ly_do"] != "giao_dien_cu" {
		t.Error("trang học sinh 3.6 vào được kỳ thi có câu nó không hiện đủ", st, k)
	}
	vao := func(sbd string) string {
		k, raw := x.ok("POST", "/api/ts/dang-nhap", map[string]any{"sbd": sbd, "ma_ca": maCa, "may": "m" + sbd, "lop": "9A", "giao_dien": 370}, "")
		if bytes.Contains(raw, []byte("huong_dan")) || k["ca"].(map[string]any)["loai_hinh"] != "tai_truong" {
			t.Errorf("%s", raw)
		}
		return k["phien"].(string)
	}
	p1, p2 := vao("000001"), vao("000002")
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]string{"lenh": "mo_de"}, "")
	time.Sleep(10200 * time.Millisecond)

	tep := []byte("PK\x03\x04 bảng tính")
	if st, _, raw := x.tho("POST", "/api/ts/tep?c=7&ten=b%E1%BA%A3ng%20%C4%91i%E1%BB%83m.xlsx", tep, p1); st != 200 {
		t.Fatalf("%d %s", st, raw)
	}
	for _, y := range []struct {
		d  string
		b  []byte
		p  string
		ma int
	}{{"c=1&ten=a.txt", tep, p1, 400}, {"c=7&ten=a.exe", tep, p1, 400}, {"c=7&ten=a.txt", tep, "sai", 401}} {
		if st, _, raw := x.tho("POST", "/api/ts/tep?"+y.d, y.b, y.p); st != y.ma {
			t.Errorf("%s: %d %s", y.d, st, raw)
		}
	}
	// Gửi từng phần: xin chỗ, gửi, hỏi lại chỗ đang dở, gửi nốt. Người chấm tải được từ giữa tệp, và chỉ nd với tiếng mới được mở trong trang.
	nd := bytes.Repeat([]byte("bài thực hành "), 1000)
	if st, k, _ := x.tho("POST", "/api/ts/tep?mo=1&c=7&ten=a.xlsx&co=1073741825", nil, p1); st != 400 {
		t.Error("nhận tệp quá 1 GB", st, k)
	}
	mo := func(duong string, than []byte) (k struct {
		Ma   string
		Da   int64
		Tep  *struct{ ID string }
		LyDo string `json:"ly_do"`
	}) {
		t.Helper()
		_, _, raw := x.tho("POST", "/api/ts/tep?"+duong, than, p2)
		if err := json.Unmarshal(raw, &k); err != nil {
			t.Fatalf("%s: %s", duong, raw)
		}
		return
	}
	g := mo(fmt.Sprintf("mo=1&c=7&ten=a.xlsx&co=%d&dau=x", len(nd)), nil)
	if k := mo("ma="+g.Ma+"&tu=0", nd[:5000]); k.Da != 5000 || k.Tep != nil {
		t.Fatalf("%+v", k)
	}
	if k := mo("ma="+g.Ma+"&tu=-1", nil); k.Da != 5000 {
		t.Fatalf("%+v", k)
	}
	if k := mo("ma=khongco&tu=0", nd); k.LyDo != "gui_lai" {
		t.Fatalf("%+v", k)
	}
	kt := mo("ma="+g.Ma+"&tu=5000", nd[5000:])
	if kt.Tep == nil || kt.Tep.ID != g.Ma {
		t.Fatalf("%+v", kt)
	}
	if st, h, raw := x.tho("GET", "/api/ca/"+id+"/tep/"+g.Ma+"?phat=1", nil, "", "Range", "bytes=6000-6099"); st != 206 || h.Get("Content-Type") != "application/octet-stream" || !bytes.Equal(raw, nd[6000:6100]) {
		t.Error("tải một đoạn", st, h, len(raw))
	}
	if st, h, raw := x.tho("GET", "/api/ca/"+id+"/tep/"+g.Ma, nil, ""); st != 200 || h.Get("Content-Type") != "application/octet-stream" || !strings.HasPrefix(h.Get("Content-Disposition"), "attachment") || !bytes.Equal(raw, nd) {
		t.Error("tải tệp", st, h, len(raw))
	}
	if st, _, _ := x.tho("POST", "/api/ts/tep?xoa="+g.Ma, nil, p2); st != 200 {
		t.Error("không bỏ được tệp", st)
	}
	conTrong = func(string) (int64, error) { return 5 << 30, nil }
	if _, raw := x.ok("GET", T, nil, ""); !bytes.Contains(raw, []byte("chỉ còn 5 GB")) {
		t.Error("không nhắc ổ đĩa sắp đầy")
	}
	conTrong = may.ConTrong
	x.ok("POST", "/api/ts/nhip", map[string]any{"tl": []map[string]any{{"c": 6, "l": 1, "g": strings.Repeat("Gọi x là vận tốc. ", 500)}, {"c": 7, "l": 2, "g": "bảng điểm.xlsx"}}, "nop": "tu_nop"}, p1)

	// Trạm in: chỉ có em 1, có tên giám thị vừa đổi, có điểm phần máy chấm.
	k, _ = x.ok("POST", "/api/ca/"+id+"/phieu-nop", map[string]string{"viec": "nhan"}, "")
	b := k["bai"].([]any)
	if len(b) != 1 || k["giam_thi"] != "Lý Văn B" || k["truong"] != "TH & THCS Thử" {
		t.Fatalf("%v", k)
	}
	if s := fmt.Sprint(b[0]); strings.Contains(s, "tieu_chi") || strings.Contains(s, "huong_dan") || strings.Contains(s, "AVERAGE đúng") {
		t.Error("các em khác còn đang thi mà biên bản in lúc nộp đã có hướng dẫn chấm")
	}
	if e := b[0].(map[string]any); e["sbd"] != "000001" || e["cho_cham"] != 2.0 || e["co_diem"] != true || len(e["cau"].([]any)) != 7 {
		t.Errorf("%v", e)
	}
	if k, _ = x.ok("POST", "/api/ca/"+id+"/phieu-nop", map[string]string{"viec": "nhan"}, ""); len(k["bai"].([]any)) != 0 {
		t.Error("in trùng phiếu")
	}
	if st, _, _ := x.goi("GET", "/api/ca/"+id+"/phieu-nop?sbd=000002", nil, ""); st != 400 {
		t.Error("in được phiếu của em chưa nộp")
	}
	// Đáp án đã mở để chấm, nhưng máy học sinh vẫn không nhận được gì về đáp án.
	if _, raw := x.ok("POST", "/api/ts/nhip", map[string]any{"khoa": true}, p2); bytes.Contains(raw, []byte("dap_an")) || bytes.Contains(raw, []byte("diem")) {
		t.Errorf("%s", raw)
	}

	_, raw = x.ok("GET", "/api/ca/"+id+"/cham-tay", nil, "")
	if !bytes.Contains(raw, []byte("bảng điểm.xlsx")) || !bytes.Contains(raw, []byte("Công thức AVERAGE")) {
		t.Fatalf("%s", raw)
	}
	i := strings.Index(string(raw), `"tep":[{"id":"`) + len(`"tep":[{"id":"`)
	st2, h, got := x.tho("GET", "/api/ca/"+id+"/tep/"+string(raw)[i:i+24], nil, "")
	if st2 != 200 || !bytes.Equal(got, tep) || h.Get("Content-Type") != "application/octet-stream" || !strings.HasPrefix(h.Get("Content-Disposition"), "attachment") {
		t.Errorf("%d %v %s", st2, h, got)
	}
	// Tệp này không phải bảng tính thật: khung xem báo lỗi rõ, không làm hỏng máy chủ.
	if st, _, raw := x.goi("GET", "/api/ca/"+id+"/tep/"+string(raw)[i:i+24]+"/bang", nil, ""); st != 400 || !bytes.Contains(raw, []byte("không phải Excel")) {
		t.Errorf("%d %s", st, raw)
	}
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
	x.ok("POST", "/api/ca/"+id+"/cham-tay", map[string]any{"sbd": "000001", "c": 6, "diem": 2.5, "nhan_xet": "Thiếu thử lại"}, "")
	x.ok("POST", "/api/ca/"+id+"/cham-tay", map[string]any{"sbd": "000001", "c": 7, "diem": 3, "dat": []int{0, 1, 2}}, "")
	if st, _, _ := x.goi("POST", "/api/ca/"+id+"/cham-tay", map[string]any{"sbd": "000001", "c": 7, "diem": 3, "dat": []int{9}}, ""); st != 400 {
		t.Error("nhận tiêu chí không có trong đề")
	}
	if _, raw := x.ok("GET", "/api/ca/"+id+"/cham-tay", nil, ""); !bytes.Contains(raw, []byte(`"dat":[0,1,2]`)) || !bytes.Contains(raw, []byte("Công thức AVERAGE đúng")) {
		t.Errorf("%s", raw)
	}
	if st, _, _ := x.goi("POST", "/api/ca/"+id+"/cham-tay", map[string]any{"sbd": "000001", "c": 7, "diem": 3.5}, ""); st != 400 {
		t.Error("cho điểm vượt mức")
	}
	// Biên bản làm bài của từng em: đủ giờ làm, số phương án, hướng dẫn chấm; mã đối chiếu chỉ đổi khi bài hoặc điểm đổi.
	bienBan := func() map[string]any {
		k, _ := x.ok("GET", "/api/ca/"+id+"/phieu-nop?sbd=000001", nil, "")
		if k["bat_dau"].(float64) == 0 {
			t.Error("kỳ thi tính giờ chung phải có giờ bắt đầu")
		}
		return k["bai"].([]any)[0].(map[string]any)
	}
	e1 := bienBan()
	theoSo := func(e map[string]any, so int) map[string]any { return e["cau"].([]any)[so-1].(map[string]any) }
	if e1["bat_dau"] != nil || e1["ma_bai"] != id+"-000001" || !regexp.MustCompile(`^[0-9A-F]{4}-[0-9A-F]{4}$`).MatchString(e1["ma_doi"].(string)) {
		t.Errorf("%v %v %v", e1["bat_dau"], e1["ma_bai"], e1["ma_doi"])
	}
	for _, c := range e1["cau"].([]any) {
		if c := c.(map[string]any); c["loai"] == "TN" && c["so_pa"] != 4.0 {
			t.Error("thiếu số phương án", c)
		}
	}
	if c := theoSo(e1, 7); len(c["tieu_chi"].([]any)) != 3 || !strings.Contains(fmt.Sprint(c["tieu_chi"]), "AVERAGE") {
		t.Error("biên bản thiếu hướng dẫn chấm", c)
	}
	if e := bienBan(); e["ma_doi"] != e1["ma_doi"] {
		t.Error("in lại mà mã đối chiếu đổi")
	}
	x.ok("POST", "/api/ca/"+id+"/cham-tay", map[string]any{"sbd": "000001", "c": 6, "diem": 2, "nhan_xet": "Thiếu thử lại"}, "")
	if e := bienBan(); e["ma_doi"] == e1["ma_doi"] {
		t.Error("điểm đổi mà mã đối chiếu giữ nguyên")
	}
	x.ok("POST", "/api/ca/"+id+"/cham-tay", map[string]any{"sbd": "000001", "c": 6, "diem": 2.5, "nhan_xet": "Thiếu thử lại"}, "")
	x.ok("PATCH", T, map[string]any{"cai_dat": map[string]any{"phieu": map[string]any{"in_dap_an": false}}}, "")
	if c := theoSo(bienBan(), 7); c["tieu_chi"] != nil || c["huong_dan"] != nil {
		t.Error("đã tắt in đáp án mà hướng dẫn chấm vẫn ra", c)
	}
	x.ok("PATCH", T, map[string]any{"cai_dat": map[string]any{"phieu": map[string]any{"in_dap_an": true}}}, "")
	k, _ = x.ok("GET", "/api/ca/"+id+"/ket-qua", nil, "")
	if e := k["bai"].([]any)[0].(map[string]any); e["diem"] != 5.5 || e["cho_cham"] != nil || k["co_cham_tay"] != true {
		t.Errorf("%v", e)
	}
	// Điểm chấm tay sang tới bảng tổng hợp của phần soạn đề.
	x.cho(8*time.Second, func() bool {
		_, raw := x.ok("GET", T+"/bang-diem", nil, "")
		return bytes.Contains(raw, []byte(`"diem":5.5`))
	})
	if _, h, raw := x.tho("GET", "/api/ca/"+id+"/tram-in.cmd", nil, ""); !bytes.Contains(raw, []byte("--kiosk-printing")) || !strings.Contains(h.Get("Content-Disposition"), "Tram-in.cmd") {
		t.Errorf("%s", raw)
	}
	for _, d := range []string{"/bang-diem.xlsx", "/file-ket-qua"} {
		x.ok("GET", "/api/ca/"+id+d, nil, "")
	}
	x.ok("GET", T+"/file-bang-diem.xlsx", nil, "")
}

func maCauCuoi(s string) string {
	i := strings.LastIndex(s, `"id":"`) + 6
	return s[i : i+strings.Index(s[i:], `"`)]
}

func (x *mayThu) cho(han time.Duration, f func() bool) {
	x.t.Helper()
	for het := time.Now().Add(han); !f(); time.Sleep(200 * time.Millisecond) {
		if time.Now().After(het) {
			x.t.Fatal("chờ quá lâu")
		}
	}
}

func TestLinkGitHubDanVaoDungCa(t *testing.T) {
	x := dungTruong(t)
	k, _ := x.ok("POST", "/api/tt/nhap", map[string]any{}, "")
	id := k["id"].(string)
	link := func() map[string]any {
		k, _ := x.ok("GET", "/api/tt/ky/"+id+"/dau", nil, "")
		return k["git_hub"].(map[string]any)
	}
	if g := link(); g["link"] != "https://khaothiso.vercel.app/giao-vien/#/thi/"+id || g["dia_chi"] != "" {
		t.Error(g)
	}
	x.m.suaChung(func(ch *CauHinh) error { ch.DiaChiNgoai = "thi.truong.edu.vn"; return nil })
	if g := link(); g["link"] != "https://khaothiso.vercel.app/giao-vien/?may=thi.truong.edu.vn#/thi/"+id || g["khop"] != false {
		t.Error(g)
	}
	x.m.gitHub.mu.Lock()
	x.m.gitHub.dia = "thi.truong.edu.vn"
	x.m.gitHub.mu.Unlock()
	if g := link(); g["link"] != "https://khaothiso.vercel.app/giao-vien/#/thi/"+id || g["khop"] != true {
		t.Error(g)
	}
	// Cửa sổ thứ hai vào qua địa chỉ Internet sửa, cửa sổ localhost thấy ngay.
	truoc, _ := x.ok("GET", "/api/tt/ky/"+id+"/dau", nil, "")
	r, _ := http.NewRequest("PATCH", fmt.Sprintf("http://127.0.0.1:%d/api/tt/ky/%s", x.http, id), strings.NewReader(`{"ten":"Sửa từ GitHub"}`))
	r.Host = "thi.truong.edu.vn"
	r.Header.Set("X-Forwarded-For", "113.160.0.9")
	r.Header.Set("Content-Type", "application/json")
	u, _ := http.NewRequest("GET", fmt.Sprintf("http://localhost:%d/", x.http), nil)
	for _, c := range x.c.Jar.Cookies(u.URL) {
		r.AddCookie(c)
	}
	p, err := http.DefaultClient.Do(r)
	if err != nil || p.StatusCode != 200 {
		t.Fatal(p, err)
	}
	p.Body.Close()
	sau, _ := x.ok("GET", "/api/tt/ky/"+id, nil, "")
	if sau["dau"] == truoc["dau"] || sau["ten"] != "Sửa từ GitHub" {
		t.Errorf("%v", sau["ten"])
	}
}

func TestDanCauHoiXemTruocRoiMoiLuu(t *testing.T) {
	x := dungTruong(t)
	k, _ := x.ok("POST", "/api/tt/nhap", map[string]any{}, "")
	T := "/api/tt/ky/" + k["id"].(string)
	khoi := []map[string]any{{"d": []string{"Câu 1 [TH]: Vẽ hình <img src=x onerror=alert(1)>", "a) Vẽ nhà", "Nộp bài: Hình ảnh", "Tiêu chí chấm:", "a) Có mái nhà | 0,5", "Tô màu", "Câu 2: Thủ đô?", "Đáp án: Hà Nội"}}}
	k, raw := x.ok("POST", T+"/dan", map[string]any{"khoi": khoi}, "")
	if len(k["cau"].([]any)) != 2 || bytes.Contains(raw, []byte("onerror")) || fmt.Sprint(k["loi"]) != "map[1:[tiêu chí “Tô màu” chưa có điểm]]" {
		t.Fatalf("%s", raw)
	}
	if k, _ = x.ok("GET", T, nil, ""); k["so_cau"] != 0.0 {
		t.Fatal("xem trước mà đã ghi vào đề")
	}
	if k, _ = x.ok("POST", T+"/dan", map[string]any{"khoi": khoi, "luu": true, "noi": true}, ""); k["so"] != 2.0 {
		t.Fatal(k)
	}
	x.ok("POST", T+"/dan", map[string]any{"khoi": khoi, "luu": true, "noi": true}, "")
	if k, _ = x.ok("GET", T, nil, ""); k["so_cau"] != 4.0 {
		t.Error("không nối vào sau các câu đang có", k["so_cau"])
	}
	x.ok("POST", T+"/dan", map[string]any{"khoi": khoi, "luu": true}, "")
	if k, _ = x.ok("GET", T, nil, ""); k["so_cau"] != 2.0 || !strings.Contains(fmt.Sprint(k["loi_cau_hoi"]), "Tô màu") {
		t.Error("câu còn lỗi phải chặn mở kỳ thi", k)
	}
	if st, _, _ := x.goi("POST", T+"/dan", map[string]any{"khoi": []any{}}, ""); st != 400 {
		t.Error("khung trống mà không báo")
	}
	if st, _, _ := x.trinhDuyetMoi().goi("POST", T+"/dan", map[string]any{"khoi": khoi}, ""); st != 401 {
		t.Error("chưa đăng nhập mà gọi được", st)
	}
	// Tiêu chí thiếu điểm thì không lưu được từ khung soạn.
	if st, _, raw := x.goi("POST", T+"/cau", map[string]any{"viec": "luu", "cau": map[string]any{"loai": "TH", "nd": "x", "nop": "tep", "diem": 1, "tieu_chi": []map[string]any{{"ten": "a", "diem": 0}}}}, ""); st != 400 {
		t.Errorf("%d %s", st, raw)
	}
}

// Khung vẽ tệp học sinh phải nhúng được vào trang chấm, và không được phép gọi ra mạng.
func TestKhungXemTepCachLy(t *testing.T) {
	x := dungTruong(t)
	_, h, b := x.tho("GET", "/xem-tep", nil, "")
	csp := h.Get("Content-Security-Policy")
	if len(h.Values("Content-Security-Policy")) != 1 || !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "frame-ancestors 'self'") || strings.Contains(csp, "connect-src") || !bytes.Contains(b, []byte("xem-khung.js")) {
		t.Error(csp)
	}
	if _, h, _ = x.tho("GET", "/giao-vien", nil, ""); !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Error("trang giáo viên bị nhúng được vào trang khác")
	}
	b, _ = web.Tep.ReadFile("tinh/xem-tep.js")
	if !bytes.Contains(b, []byte("sandbox: 'allow-scripts'")) || bytes.Contains(b, []byte("allow-same-origin")) {
		t.Error("khung xem tệp không còn cách ly")
	}
}
