package bonao

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// aiGia trả lời theo kịch bản, và nhớ mọi thứ đã được gửi đi.
type aiGia struct {
	mu   sync.Mutex
	goi  []YeuCauAI
	soan func(lan int, y YeuCauAI) (BanThao, error)
	giai func(lan int, y YeuCauAI) (GiaiMu, error)
	lan  [2]int
}

func (a *aiGia) Goi(_ context.Context, y YeuCauAI) (TraLoiAI, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.goi = append(a.goi, y)
	var v any
	var err error
	if y.Viec == "soan" {
		a.lan[0]++
		v, err = a.soan(a.lan[0], y)
	} else {
		a.lan[1]++
		v, err = a.giai(a.lan[1], y)
	}
	b, _ := json.Marshal(v)
	return TraLoiAI{Chu: string(b), Vao: 1000, Ra: 500}, err
}

// giaiDung đọc đề đã đảo phương án và chọn phương án có số 12.
func giaiDung(_ int, y YeuCauAI) (GiaiMu, error) {
	for _, d := range strings.Split(y.Nguoi, "\n") {
		if strings.Contains(d, "$12$") && len(d) > 2 && d[1] == '.' {
			return GiaiMu{DapAn: d[:1], Chac: true}, nil
		}
	}
	return GiaiMu{DapAn: "khong", Chac: true}, nil
}

func moThu(t *testing.T, ai MoHinhAI) (*BoNao, *BanDo) {
	t.Helper()
	n, err := Mo(filepath.Join(t.TempDir(), "bo-nao.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Dong)
	n.taoAI = func(CaiDatAI) MoHinhAI { return ai }
	if err := n.LuuCaiDat(CaiDatAI{Khoa: "khoa-thu", HanMuc: 5}); err != nil {
		t.Fatal(err)
	}
	b := banDoThu()
	b.Chu = "gv1"
	if err := n.LuuBanDo(b); err != nil {
		t.Fatal(err)
	}
	return n, b
}

func cho(t *testing.T, n *BoNao, id string) *Dot {
	t.Helper()
	for range 500 {
		d, err := n.DocDot(id)
		if err != nil {
			t.Fatal(err)
		}
		if d.TrangThai != "chay" {
			return d
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("đợt soạn không kết thúc")
	return nil
}

func TestDayChuyenSuaRoiMoiDat(t *testing.T) {
	ai := &aiGia{giai: giaiDung}
	ai.soan = func(lan int, y YeuCauAI) (BanThao, error) {
		b := thaoTN()
		if lan == 1 {
			b.DapAn = "A" // tính lại bắt được
		} else if !strings.Contains(y.Nguoi, "phương án đúng là B") {
			t.Error("lần sửa không được báo lỗi của lần trước:", y.Nguoi)
		}
		return b, nil
	}
	n, b := moThu(t, ai)
	o := oTN
	o.YC, o.Bai = b.YC[0].Ma, "b1"
	id, err := n.TaoDot(b, "gv1", []O{o}, true)
	if err != nil {
		t.Fatal(err)
	}
	d := cho(t, n, id)
	if d.TrangThai != "xong" || d.O[0].TT != "xong" || d.O[0].Vong != 2 {
		t.Fatalf("%+v", d)
	}
	ds, _ := n.CacCau(b.ID, ChoDuyet)
	if len(ds) != 1 || ds[0].Cau.DapAn != "B" || ds[0].YC != o.YC || len(ds[0].Kiem) != 4 {
		t.Fatalf("%+v", ds)
	}
	for _, l := range ds[0].Kiem {
		if l.KQ != Dat {
			t.Errorf("%+v", l)
		}
	}
	// Người giải không được thấy đáp án, lời giải hay cách kiểm.
	for _, y := range ai.goi {
		if y.Viec == "giai" && (strings.Contains(y.Nguoi, "8 + 4") || strings.Contains(y.Nguoi, "2^3+4") || strings.Contains(y.Nguoi, b.YC[0].Chu)) {
			t.Error("lộ đáp án cho người giải:", y.Nguoi)
		}
	}
	if dung, _ := n.DaDung(); dung.SoLan != 3 || dung.USD <= 0 {
		t.Errorf("%+v", dung)
	}
}

func TestDayChuyenBoCauKhongSuaNoi(t *testing.T) {
	ai := &aiGia{soan: func(int, YeuCauAI) (BanThao, error) { return thaoTN(), nil }, giai: func(int, YeuCauAI) (GiaiMu, error) { return GiaiMu{DapAn: "nhieu"}, nil }}
	n, b := moThu(t, ai)
	o := oTN
	o.YC = b.YC[0].Ma
	id, _ := n.TaoDot(b, "gv1", []O{o}, true)
	d := cho(t, n, id)
	if d.O[0].TT != "hong" || d.O[0].Vong != 3 || len(d.O[0].LyDo) == 0 {
		t.Fatalf("%+v", d.O[0])
	}
	if ds, _ := n.CacCau(b.ID, ChoDuyet); len(ds) != 0 {
		t.Error("câu hỏng vẫn tới tay giáo viên")
	}
	if ai.lan != [2]int{3, 3} {
		t.Error("sai số lượt gọi:", ai.lan)
	}
}

func TestKhoaSaiThiDungCaDot(t *testing.T) {
	ai := &aiGia{soan: func(int, YeuCauAI) (BanThao, error) { return BanThao{}, ErrKhoa }}
	n, b := moThu(t, ai)
	var os []O
	for i := range 20 {
		o := oTN
		o.ID, o.YC = i+1, b.YC[0].Ma
		os = append(os, o)
	}
	id, _ := n.TaoDot(b, "gv1", os, true)
	d := cho(t, n, id)
	if d.TrangThai != "dung" || !strings.Contains(d.Loi, "hóa AI") || ai.lan[0] > 6 {
		t.Fatalf("%s %s, đã gọi %d lần", d.TrangThai, d.Loi, ai.lan[0])
	}
	for _, o := range d.O {
		if o.TT != "cho" {
			t.Errorf("ô phải quay về chờ để chạy tiếp được: %+v", o)
		}
	}
}

func TestHetHanMucThiKhongGoi(t *testing.T) {
	ai := &aiGia{soan: func(int, YeuCauAI) (BanThao, error) { return thaoTN(), nil }, giai: giaiDung}
	n, b := moThu(t, ai)
	n.LuuCaiDat(CaiDatAI{Khoa: "k", HanMuc: 0.000001})
	n.ghiDung("gv1", "soan", MoHinhSoan, TraLoiAI{Vao: 1e6})
	o := oTN
	o.YC = b.YC[0].Ma
	id, _ := n.TaoDot(b, "gv1", []O{o}, true)
	if d := cho(t, n, id); d.TrangThai != "dung" || len(ai.goi) != 0 || !strings.Contains(d.Loi, "hạn mức") {
		t.Fatalf("%+v %d", d, len(ai.goi))
	}
}

func TestTatMayGiuaChungRoiChayTiep(t *testing.T) {
	tep := filepath.Join(t.TempDir(), "bo-nao.db")
	vao, tha := make(chan bool, 10), make(chan bool)
	ai := &aiCham{vao: vao, tha: tha}
	n, _ := Mo(tep)
	n.taoAI = func(CaiDatAI) MoHinhAI { return ai }
	n.LuuCaiDat(CaiDatAI{Khoa: "k", HanMuc: 5})
	b := banDoThu()
	n.LuuBanDo(b)
	o := oTN
	o.YC = b.YC[0].Ma
	id, _ := n.TaoDot(b, "gv1", []O{o}, true)
	<-vao
	n.Dong()

	n2, err := Mo(tep)
	if err != nil {
		t.Fatal(err)
	}
	defer n2.Dong()
	n2.taoAI = func(CaiDatAI) MoHinhAI {
		return &aiGia{soan: func(int, YeuCauAI) (BanThao, error) { return thaoTN(), nil }, giai: giaiDung}
	}
	n2.ChayTiep()
	if d := cho(t, n2, id); d.TrangThai != "xong" || d.O[0].TT != "xong" {
		t.Fatalf("%+v", d)
	}
}

type aiCham struct{ vao, tha chan bool }

func (a *aiCham) Goi(nc context.Context, _ YeuCauAI) (TraLoiAI, error) {
	a.vao <- true
	select {
	case <-a.tha:
	case <-nc.Done():
	}
	return TraLoiAI{}, nc.Err()
}

func TestCachChepDanKhongCanKhoa(t *testing.T) {
	n, b := moThu(t, nil)
	n.LuuCaiDat(CaiDatAI{})
	o1, o2 := oTN, oTLN
	o1.ID, o1.YC, o2.ID, o2.YC = 1, b.YC[0].Ma, 2, b.YC[1].Ma
	id, err := n.TaoDot(b, "gv1", []O{o1, o2}, false)
	if err != nil {
		t.Fatal(err)
	}
	s, err := n.LoiNhac(id, "soan")
	if err != nil || !strings.Contains(s, b.YC[0].Chu) || !strings.Contains(s, "Ô 2") {
		t.Fatal(err, s)
	}
	// Trợ lý AI hay bọc kết quả trong ``` và viết LaTeX với một dấu \.
	dan := "Đây là kết quả:\n```json\n[{\"o\":1,\"noi_dung\":\"Giá trị của $\\frac{24}{2}$ là\",\"phuong_an\":[\"$10$\",\"$12$\",\"$9$\",\"$24$\"],\"dap_an\":\"B\",\"loi_giai\":\"$24 \\times \\dfrac{1}{2} = 12$\",\"kiem_tinh\":{\"cach\":\"tinh\",\"bieu_thuc\":\"24/2\",\"gia_tri\":[\"10\",\"12\",\"9\",\"24\"]}}," +
		"{\"o\":2,\"noi_dung\":\"Tính $1,5 + 1$. \",\"dap_an\":\"3\",\"loi_giai\":\"\",\"kiem_tinh\":{\"cach\":\"tinh\",\"bieu_thuc\":\"1.5+1\",\"gia_tri\":[]}}]\n```\nChúc thầy cô dạy tốt!"
	d, err := n.NhanDan(id, "soan", dan)
	if err != nil {
		t.Fatal(err)
	}
	if d.O[0].TT != "xong" || d.O[1].TT != "hong" || !strings.Contains(strings.Join(d.O[1].LyDo, " "), "2,5") {
		t.Fatalf("%+v", d.O)
	}
	ds, _ := n.CacCau(b.ID, ChoDuyet)
	if len(ds) != 1 || !strings.Contains(ds[0].Cau.NoiDung, `\frac{24}{2}`) || !strings.Contains(ds[0].LoiGiai, `\times \dfrac`) || ds[0].lop("giai_mu").KQ != Canh {
		t.Fatalf("%+v", ds)
	}
	if s, _ = n.LoiNhac(id, "soan"); strings.Contains(s, "Ô 1") || !strings.Contains(s, "2,5") {
		t.Error("lời nhắc lần hai chỉ gồm ô chưa đạt, kèm lỗi cần sửa")
	}
	if s, err = n.LoiNhac(id, "giai"); err != nil || strings.Contains(s, "times") {
		t.Fatal("lời nhắc giải mù lộ lời giải", err)
	}
	if _, err = n.NhanDan(id, "giai", `[{"o":1,"dap_an":"C","chac":true,"van_de":""}]`); err != nil {
		t.Fatal(err)
	}
	if ds, _ := n.CacCau(b.ID, ChoDuyet); len(ds) != 0 {
		t.Error("giải mù ra đáp án khác mà câu vẫn chờ duyệt")
	}
	if _, err = n.NhanDan(id, "soan", "Xin lỗi, tôi không làm được."); err == nil {
		t.Error("dán chữ thường mà không báo")
	}
}

func TestDuyetCauGiuNguoiVaGio(t *testing.T) {
	n, b := moThu(t, nil)
	c := CauKho{BanDo: b.ID, Cau: thaoTN().ThanhCau(oTN), YC: b.YC[0].Ma, Muc: Biet, Nguon: "ai", TrangThai: ChoDuyet}
	if err := n.themCau(&c); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Duyet(b.ID, c.ID, "nhan", "Cô Lan", nil); err != nil {
		t.Fatal(err)
	}
	ds, _ := n.CacCau(b.ID, DaDuyet)
	if len(ds) != 1 || ds[0].NguoiDuyet != "Cô Lan" || ds[0].DuyetLuc == 0 {
		t.Fatalf("%+v", ds)
	}
	sua := ds[0].Cau
	sua.NoiDung, sua.Gan = "Tính $2^3+4$.", nil
	x, err := n.Duyet(b.ID, c.ID, "sua", "Thầy Nam", &sua)
	if err != nil || !x.DaSua || len(x.Cau.Gan) != 1 || x.lop("sua") == nil {
		t.Fatalf("%+v %v", x, err)
	}
	sua.DapAn = "Z"
	if _, err := n.Duyet(b.ID, c.ID, "sua", "Thầy Nam", &sua); err == nil {
		t.Error("nhận câu có đáp án hỏng")
	}
	if _, err := n.Duyet("banDoKhac", c.ID, "nhan", "x", nil); err == nil {
		t.Error("duyệt được câu của bản đồ khác")
	}
}

func TestHaiCuaSoSuaBanDo(t *testing.T) {
	n, b := moThu(t, nil)
	a, _ := n.DocBanDo(b.ID)
	c, _ := n.DocBanDo(b.ID)
	a.Ten = "Sách mới"
	if err := n.LuuBanDo(a); err != nil {
		t.Fatal(err)
	}
	c.Ten = "Ghi đè"
	if err := n.LuuBanDo(c); !errors.Is(err, ErrBanCu) {
		t.Error("cửa sổ cũ ghi đè lên bản mới:", err)
	}
}

func TestClaudeGuiDungDang(t *testing.T) {
	var nhan map[string]any
	var dau http.Header
	lan := 0
	sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		nhan = nil
		json.Unmarshal(b, &nhan)
		dau = r.Header
		if lan++; lan == 1 {
			w.WriteHeader(529)
			w.Write([]byte(`{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`))
			return
		}
		w.Write([]byte(`{"stop_reason":"end_turn","content":[{"type":"thinking","thinking":""},{"type":"text","text":"{\"dap_an\":\"A\"}"}],"usage":{"input_tokens":12,"cache_read_input_tokens":900,"cache_creation_input_tokens":3,"output_tokens":40}}`))
	}))
	defer sv.Close()
	c := &Claude{Khoa: "sk-thu", DiaChi: sv.URL, cho: func(time.Duration) {}}
	k, err := c.Goi(context.Background(), YeuCauAI{MoHinh: MoHinhSoan, HeThong: "Luật", Nguoi: "Liên hệ 0912 345 678, co.lan@truong.vn nhé", Khuon: map[string]any{"type": "object"}, ToiDa: 8000})
	if err != nil || k.Chu != `{"dap_an":"A"}` || k.NhoDoc != 900 || k.Ra != 40 || lan != 2 {
		t.Fatalf("%+v %v lần %d", k, err, lan)
	}
	if dau.Get("Authorization") != "Bearer sk-thu" || dau.Get("Anthropic-Version") == "" {
		t.Error(dau)
	}
	for _, x := range []string{"temperature", "top_p", "output_format"} {
		if _, co := nhan[x]; co {
			t.Error("gửi tham số đã bị bỏ:", x)
		}
	}
	if f := nhan["output_config"].(map[string]any)["format"].(map[string]any); f["type"] != "json_schema" {
		t.Error(f)
	}
	b, _ := json.Marshal(nhan["messages"])
	if strings.Contains(string(b), "345 678") || strings.Contains(string(b), "co.lan@") {
		t.Error("số điện thoại, email lọt ra ngoài:", string(b))
	}
}

func TestClaudeBaoLoiDeHieu(t *testing.T) {
	tra := func(ma int, than string) error {
		sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(ma); w.Write([]byte(than)) }))
		defer sv.Close()
		_, err := (&Claude{Khoa: "k", DiaChi: sv.URL, cho: func(time.Duration) {}}).Goi(context.Background(), YeuCauAI{MoHinh: "m", ToiDa: 100})
		return err
	}
	if err := tra(401, `{"error":{"message":"invalid x-api-key"}}`); !errors.Is(err, ErrKhoa) {
		t.Error(err)
	}
	if err := tra(200, `{"stop_reason":"refusal","content":[]}`); !errors.Is(err, ErrTuChoi) {
		t.Error(err)
	}
	if err := tra(200, `{"stop_reason":"max_tokens","content":[{"type":"text","text":"{\"a\""}]}`); !errors.Is(err, ErrDoDang) {
		t.Error(err)
	}
	if err := tra(200, `{"stop_reason":"schema_enforcement_failed","content":[]}`); !errors.Is(err, ErrDoDang) {
		t.Error(err)
	}
	if err := tra(529, `{}`); err == nil || !errors.Is(err, ErrBan) {
		t.Error(err)
	}
	if err := tra(400, `{"error":{"message":"Your credit balance is too low"}}`); err == nil || !errors.Is(err, ErrDungHan) {
		t.Error(err)
	}
}

// Giáo viên bỏ một câu thì ô đó trống lại, soạn tiếp ra câu khác chứ không lặp câu vừa bỏ.
func TestBoCauThiOTrongLai(t *testing.T) {
	ai := &aiGia{giai: giaiDung}
	ai.soan = func(lan int, y YeuCauAI) (BanThao, error) {
		b := thaoTN()
		if strings.Contains(y.Nguoi, "Kết quả của phép tính $2^3 + 4$") {
			b.NoiDung = "Mẹ có 8 quả cam, mua thêm 4 quả. Mẹ có tất cả bao nhiêu quả?"
		}
		return b, nil
	}
	n, b := moThu(t, ai)
	o := oTN
	o.YC = b.YC[0].Ma
	id, _ := n.TaoDot(b, "gv1", []O{o}, true)
	d := cho(t, n, id)
	if _, err := n.Duyet(b.ID, d.O[0].Cau, "bo", "Cô Lan", nil); err != nil {
		t.Fatal(err)
	}
	d, _ = n.DocDot(id)
	if d.TrangThai != "dung" || d.O[0].TT != "cho" || d.O[0].Cau != "" {
		t.Fatalf("%+v", d)
	}
	n.LenhDot(id, "tiep")
	if d = cho(t, n, id); d.O[0].TT != "xong" {
		t.Fatalf("%+v", d.O)
	}
	if ds, _ := n.CacCau(b.ID, ChoDuyet); len(ds) != 1 || !strings.Contains(ds[0].Cau.NoiDung, "quả cam") {
		t.Errorf("%+v", ds)
	}
}
