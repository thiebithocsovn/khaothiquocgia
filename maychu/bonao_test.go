package maychu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/bonao"
	"github.com/thiebithocsovn/khaothiquocgia/excel"
	"github.com/thiebithocsovn/khaothiquocgia/word"
)

// aiGia đóng vai dịch vụ AI: soạn câu đúng khuôn cho cả bốn dạng, và giải đúng câu do chính nó soạn.
func aiGia(t testing.TB, nhan func(than string)) *httptest.Server {
	var dem atomic.Int64
	var khoa sync.Mutex
	tinh := []string{"trồng cây", "xếp sách", "chia kẹo", "đếm xe", "mua vở", "gấp hạc", "nuôi cá", "vẽ tranh", "đọc truyện", "chạy bộ", "bơi lội", "thả diều", "nấu ăn", "đan len", "chơi cờ", "hái cam", "ghép hình", "tưới rau", "đá bóng", "học đàn", "làm đèn", "nhảy dây", "thổi sáo", "nặn đất"}
	sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if nhan != nil {
			khoa.Lock()
			nhan(string(b))
			khoa.Unlock()
		}
		var y struct {
			System   []struct{ Text string }
			Messages []struct{ Content string }
		}
		json.Unmarshal(b, &y)
		de, he := y.Messages[0].Content, ""
		if len(y.System) > 0 {
			he = y.System[0].Text
		}
		var ra any
		switch {
		case strings.Contains(he, "phản biện"): // đáp án luôn là 12, hoặc Đ S Đ S
			k := map[string]any{"dap_an": "12", "chac": true, "van_de": ""}
			for _, d := range strings.Split(de, "\n") {
				if len(d) > 2 && d[1] == '.' && strings.Contains(d, "$12$") {
					k["dap_an"] = d[:1]
				}
			}
			if strings.Contains(de, "đúng sai") {
				k["dap_an"] = "D,S,D,S"
			}
			ra = k
		case he == "":
			ra = map[string]any{"dap_an": "5", "chac": true, "van_de": ""}
		default:
			i := int(dem.Add(1))
			x := fmt.Sprintf("Bạn %c%d đi %s rồi %s, có %d món và thêm %d món nữa.", 'A'+i%26, i, tinh[i%len(tinh)], tinh[(i*7+3)%len(tinh)], 12-i%11, i%11)
			kiem := map[string]any{"cach": "tinh", "bieu_thuc": fmt.Sprintf("%d+%d", 12-i%11, i%11), "gia_tri": []string{}}
			k := map[string]any{"noi_dung": x + " Hỏi có tất cả bao nhiêu món?", "loi_giai": "Cộng hai số được 12."}
			switch {
			case strings.Contains(de, "nhiều lựa chọn"):
				kiem["gia_tri"] = []string{"10", "11", "12", "13"}
				k["phuong_an"], k["dap_an"], k["kiem_tinh"] = []string{"$10$", "$11$", "$12$", "$13$"}, "C", kiem
			case strings.Contains(de, "đúng sai"):
				k["noi_dung"] = x
				ý := func(s string, d bool, m string) map[string]any {
					return map[string]any{"noi_dung": s, "dung": d, "kiem": m}
				}
				k["y"] = []any{ý("Có tất cả 12 món.", true, "12 == 12"), ý("Tổng là số nguyên tố.", false, "nguyento(12)"), ý("Tổng chia hết cho 3.", true, "12 % 3 == 0"), ý("Tổng lớn hơn 20.", false, "12 > 20")}
			case strings.Contains(de, "trả lời ngắn"):
				k["dap_an"], k["kiem_tinh"] = "12", kiem
			default:
				k["dap_an"], k["dap_so"], k["kiem_tinh"] = "Lấy hai số cộng lại, được 12 món.", "12", kiem
				k["tieu_chi"] = []any{map[string]any{"ten": "Viết đúng phép cộng", "diem": 0.5}, map[string]any{"ten": "Tính đúng 12", "diem": 0.5}}
			}
			ra = k
		}
		j, _ := json.Marshal(ra)
		json.NewEncoder(w).Encode(map[string]any{"stop_reason": "end_turn", "content": []any{map[string]any{"type": "text", "text": string(j)}}, "usage": map[string]any{"input_tokens": 1000, "output_tokens": 800}})
	}))
	t.Cleanup(sv.Close)
	return sv
}

func doi[T any](t *testing.T, v any) (k T) {
	t.Helper()
	b, _ := json.Marshal(v)
	if err := json.Unmarshal(b, &k); err != nil {
		t.Fatal(err)
	}
	return
}

// Trọn vòng: nạp file, lập ma trận, soạn, duyệt, vào đề, thi, rồi phân tích theo yêu cầu cần đạt.
func TestBoNaoTronVong(t *testing.T) {
	x := dungTruong(t)
	var goi []string
	ai := aiGia(t, func(s string) { goi = append(goi, s) })
	x.ok("POST", "/api/bn/cai-dat", map[string]any{"khoa": "sk-thu-nghiem-0123456789", "dia_chi": ai.URL, "han_muc": 5}, "")
	k, raw := x.ok("GET", "/api/bn/cai-dat", nil, "")
	if bytes.Contains(raw, []byte("nghiem")) || k["co_khoa"] != true || k["khoa_cuoi"] != "6789" {
		t.Fatalf("khóa AI lộ ra trang: %s", raw)
	}
	x.ok("POST", "/api/bn/cai-dat/thu", map[string]any{}, "")
	goi = nil

	k, _ = x.ok("POST", "/api/bn/ban-do", map[string]any{"mon": "Toán", "lop": "6"}, "")
	B := "/api/bn/ban-do/" + k["id"].(string)
	f, loai := tepGui("chuong-trinh.xlsx", bonao.MauExcel(), nil)
	k, _ = x.ok("POST", B+"/tep", f, loai)
	if k["yc_moi"].(float64) < 15 || k["da_luu"] != false {
		t.Fatal(k)
	}
	if k, _ = x.ok("GET", B, nil, ""); len(k["yc"].([]any)) != 0 {
		t.Error("mới xem trước mà đã lưu")
	}
	f, loai = tepGui("chuong-trinh.xlsx", bonao.MauExcel(), nil)
	x.ok("POST", B+"/tep?luu=1", f, loai)
	k, _ = x.ok("GET", B, nil, "")
	bai := k["bai"].([]any)
	if len(bai) != 9 {
		t.Fatal(k)
	}
	f, loai = tepGui("de.pdf", []byte("%PDF-1.7 abc"), nil)
	if ma, k, _ := x.goi("POST", B+"/tep", f, loai); ma != 400 || !strings.Contains(k["loi"].(string), "PDF") {
		t.Error(ma, k)
	}

	k, _ = x.ok("POST", B+"/ma-tran", map[string]any{"khung": bonao.KhungChuan()}, "")
	mt := k["ma_tran"]
	if o := doi[bonao.MaTran](t, mt); len(o.O) != 21 || k["tong"].(map[string]any)["diem"] != 10.0 {
		t.Fatalf("%v", k)
	}
	ma, _, tep := x.tho("POST", B+"/xuat", []byte(fmt.Sprintf(`{"ten":"Kiểm tra giữa kì","o":%s}`, must(json.Marshal(doi[bonao.MaTran](t, mt).O)))), "", "Content-Type", "application/json")
	if ma != 200 || !word.LaWord(tep) {
		t.Fatal(ma, string(tep[:min(200, len(tep))]))
	}

	k, _ = x.ok("POST", B+"/dot", map[string]any{"o": doi[bonao.MaTran](t, mt).O, "tu_chay": true}, "")
	dot := k["id"].(string)
	cho(t, "soạn xong đợt", func() bool {
		k, _ = x.ok("GET", "/api/bn/dot/"+dot, nil, "")
		return k["trang_thai"] != "chay"
	})
	if k["trang_thai"] != "xong" {
		t.Fatal(k)
	}
	for _, o := range k["o"].([]any) {
		if o := o.(map[string]any); o["tt"] != "xong" {
			t.Errorf("%v", o)
		}
	}
	k, _ = x.ok("GET", B+"/kho?tt=cho", nil, "")
	ds := k["ds"].([]any)
	if len(ds) != 21 {
		t.Fatal(len(ds))
	}
	var id []string
	for _, c := range ds {
		id = append(id, c.(map[string]any)["id"].(string))
	}
	if ma, _, _ := x.goi("POST", B+"/vao-de", map[string]any{"cau": id}, ""); ma != 400 {
		t.Error("câu chưa duyệt vào được đề")
	}
	for _, i := range id {
		x.ok("POST", B+"/cau", map[string]any{"viec": "nhan", "id": i}, "")
	}
	k, _ = x.ok("POST", B+"/vao-de", map[string]any{"cau": id}, "")
	ky := k["ky"].(string)
	T := "/api/tt/ky/" + ky
	k, _ = x.ok("GET", T, nil, "")
	if k["so_cau"] != 21.0 || k["tong_diem"] != 10.0 || k["mon"] != "Toán 6" || len(k["loi_cau_hoi"].([]any)) != 0 {
		t.Fatalf("%v", k)
	}

	// Thi thật với 30 em, rồi phân tích.
	f, loai = tepGui("ds.xlsx", excel.DanhSachThu(24), nil)
	x.ok("POST", T+"/thi-sinh", f, loai)
	x.ok("POST", T+"/tron", map[string]any{}, "")
	x.gioChung(ky)
	k, _ = x.ok("POST", T+"/mo-ca", map[string]any{"xac_nhan": true}, "")
	maCa := k["ma"].(string)
	p := map[int]string{}
	for i := 1; i <= 24; i++ {
		s := fmt.Sprintf("%06d", i)
		k, raw := x.ok("POST", "/api/ts/dang-nhap", map[string]any{"sbd": s, "ma_ca": maCa, "may": "m" + s, "lop": x.lop(maCa, s), "giao_dien": 370}, "")
		if bytes.Contains(raw, []byte("TOAN6")) {
			t.Fatal("mã yêu cầu cần đạt tới máy học sinh")
		}
		p[i] = k["phien"].(string)
	}
	x.ok("POST", "/api/ca/"+ky+"/lenh", map[string]string{"lenh": "mo_de"}, "")
	time.Sleep(10200 * time.Millisecond)
	for i := 1; i <= 24; i++ {
		var tl []any
		for c := 1; c <= 21; c++ {
			g := "A"
			if c > 12 && c <= 14 {
				g = "DSDS"
			} else if c > 14 {
				g = "12"
			}
			tl = append(tl, map[string]any{"c": c, "l": 1, "g": g})
		}
		x.ok("POST", "/api/ts/nhip", map[string]any{"tl": tl, "nop": "tu_nop"}, p[i])
	}
	x.ok("POST", "/api/ca/"+ky+"/lenh", map[string]any{"lenh": "ket_thuc", "ep": true}, "")
	x.ok("POST", "/api/ca/"+ky+"/lenh", map[string]any{"lenh": "mo_dap_an"}, "")
	cho(t, "gộp kết quả", func() bool {
		k, _ = x.ok("GET", "/api/bn/ky/"+ky+"/phan-tich", nil, "")
		return k["so_bai"] == 24.0
	})
	yc := k["yc"].([]any)
	if len(yc) == 0 || yc[0].(map[string]any)["chu"] == "" || k["chua_gan"] != 0.0 {
		t.Fatalf("%v", k)
	}
	k, _ = x.ok("GET", B+"/kho?tt=duyet", nil, "")
	coSo := 0
	for _, c := range k["ds"].([]any) {
		if c.(map[string]any)["chi_so"] != nil {
			coSo++
		}
	}
	if coSo != 18 { // ba câu tự luận chưa chấm tay nên chưa có số liệu
		t.Error("số liệu sau thi về kho sai:", coSo)
	}

	// Không lời gọi AI nào mang dữ liệu học sinh.
	for _, s := range goi {
		for _, cam := range []string{"Nguyễn Văn An", "000001", "Trường THCS Mẫu", "9A"} {
			if strings.Contains(s, cam) {
				t.Fatalf("dữ liệu học sinh “%s” gửi ra ngoài", cam)
			}
		}
	}
	if len(goi) < 42 {
		t.Errorf("mỗi câu phải qua hai lượt AI, mới có %d", len(goi))
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func TestBoNaoPhanQuyen(t *testing.T) {
	x := dungTruong(t)
	lan, nam := x.giaoVien("lan"), x.giaoVien("nam")
	k, _ := lan.ok("POST", "/api/bn/ban-do", map[string]any{"mau": true}, "")
	id := k["id"].(string)
	B := "/api/bn/ban-do/" + id
	bd, _ := lan.ok("GET", B, nil, "")
	soBanDo := func(y *mayThu) int { k, _ := y.ok("GET", "/api/bn", nil, ""); return len(k["ds"].([]any)) }
	if soBanDo(lan) != 1 || soBanDo(nam) != 0 || soBanDo(x) != 1 {
		t.Error("thấy sai bản đồ", soBanDo(lan), soBanDo(nam), soBanDo(x))
	}
	nam.cam(403, "GET", B, nil)
	nam.cam(403, "DELETE", B, nil)
	x.trinhDuyetMoi().cam(401, "GET", "/api/bn", nil)

	// Chia sẻ trong trường: dùng được, không sửa được chương trình.
	bd["chia_se"] = true
	lan.ok("PUT", B, bd, "")
	if soBanDo(nam) != 1 {
		t.Error("chia sẻ rồi mà đồng nghiệp không thấy")
	}
	nam.ok("GET", B, nil, "")
	nam.ok("POST", B+"/ma-tran", map[string]any{"khung": bonao.KhungChuan()}, "")
	nam.cam(403, "PUT", B, bd)
	nam.cam(403, "DELETE", B, nil)
	lan.cam(409, "PUT", B, bd) // bản cũ

	// Khóa AI chỉ quản trị đụng tới.
	nam.cam(403, "POST", "/api/bn/cai-dat", map[string]any{"khoa": "x"})
	nam.cam(403, "GET", "/api/bn/cai-dat", nil)
	x.cam(400, "POST", "/api/bn/cai-dat", map[string]any{"khoa": "sk-0123456789012345", "dia_chi": "http://may-la.example"})
	x.cam(400, "POST", "/api/bn/cai-dat", map[string]any{"khoa": "ngắn"})

	// Chưa có khóa: tự chạy thì báo, cách chép dán vẫn dùng được.
	k, _ = lan.ok("POST", B+"/ma-tran", map[string]any{"khung": bonao.KhungChuan()}, "")
	o := doi[bonao.MaTran](t, k["ma_tran"]).O[:2]
	lan.cam(400, "POST", B+"/dot", map[string]any{"o": o, "tu_chay": true})
	k, _ = lan.ok("POST", B+"/dot", map[string]any{"o": o}, "")
	D := "/api/bn/dot/" + k["id"].(string)
	if k, _ = lan.ok("GET", D+"/loi-nhac?buoc=soan", nil, ""); !strings.Contains(k["chu"].(string), "Ô 2") {
		t.Error(k)
	}
	lan.cam(400, "POST", D+"/dan", map[string]any{"buoc": "soan", "chu": "không có gì"})
	// Thôi chia sẻ thì đồng nghiệp hết đường vào, kể cả qua đợt soạn.
	nam.ok("GET", D, nil, "")
	bd, _ = lan.ok("GET", B, nil, "")
	bd["chia_se"] = false
	lan.ok("PUT", B, bd, "")
	nam.cam(403, "GET", D, nil)
	nam.cam(403, "POST", D+"/lenh", map[string]any{"lenh": "dung"})
	nam.cam(403, "GET", B+"/kho", nil)
}

func TestKhoaAIKhongNamTrongCauHinhChung(t *testing.T) {
	x := dungTruong(t)
	x.ok("POST", "/api/bn/cai-dat", map[string]any{"khoa": "sk-bi-mat-0123456789"}, "")
	b, err := os.ReadFile(filepath.Join(x.dir, "cau-hinh.json")) // file này được chép sang máy dự phòng
	if err != nil || bytes.Contains(b, []byte("sk-bi-mat")) {
		t.Error("khóa AI nằm trong cấu hình chung", err)
	}
	// Lưu lại mà không gõ khóa thì giữ khóa cũ; xóa thì mất hẳn.
	x.ok("POST", "/api/bn/cai-dat", map[string]any{"han_muc": 3}, "")
	if k, _ := x.ok("GET", "/api/bn/cai-dat", nil, ""); k["co_khoa"] != true || k["han_muc"] != 3.0 {
		t.Error(k)
	}
	x.ok("POST", "/api/bn/cai-dat", map[string]any{"xoa_khoa": true}, "")
	if k, _ := x.ok("GET", "/api/bn/cai-dat", nil, ""); k["co_khoa"] != false {
		t.Error(k)
	}
}
