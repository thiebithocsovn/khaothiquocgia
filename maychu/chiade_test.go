package maychu

import (
	"bytes"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
)

func (x *mayThu) deMoi(ten string) string {
	x.t.Helper()
	id := x.kyMoi()
	x.ok("PATCH", "/api/tt/ky/"+id, map[string]any{"ten": ten, "mon": "Tin học 6"}, "")
	f, loai := tepGui("de.xlsx", excel.MauCauHoi(), nil)
	x.ok("POST", "/api/tt/ky/"+id+"/cau-hoi", f, loai)
	return id
}

func (x *mayThu) deDuocChia() []any {
	x.t.Helper()
	k, _ := x.ok("GET", "/api/tt/duoc-chia", nil, "")
	return k["ds"].([]any)
}

func TestChiaSeDeGiuaGiaoVien(t *testing.T) {
	x := dungHeThong(t)
	sen, mai := x.truongMoi("THCS Hoa Sen", "sen"), x.truongMoi("THCS Hoa Mai", "mai")
	lan, nam := sen.gvCua("THCS Hoa Sen", "lan"), sen.gvCua("THCS Hoa Sen", "nam")
	cuc := mai.gvCua("THCS Hoa Mai", "cuc")
	nguoi := func(dn string) map[string]string { return map[string]string{"loai": "nguoi", "id": x.idTK(dn)} }
	de := lan.deMoi("Kiểm tra giữa kì")
	T := "/api/tt/ky/" + de + "/chia"

	// Giáo viên chỉ chia trong trường mình.
	lan.cam(403, "POST", T, map[string]any{"den": []any{nguoi("cuc")}})
	lan.cam(403, "POST", T, map[string]any{"den": []any{map[string]string{"loai": "tat_ca"}}})
	lan.cam(403, "POST", T, map[string]any{"den": []any{map[string]string{"loai": "truong", "id": x.idTruong("THCS Hoa Mai")}}})
	nam.cam(403, "POST", T, map[string]any{"den": []any{nguoi("nam")}})
	lan.cam(400, "POST", T, map[string]any{"den": []any{}})
	lan.ok("POST", T, map[string]any{"den": []any{nguoi("nam")}, "loi_nhan": "Dùng cho 6B nhé"}, "")
	if len(cuc.deDuocChia()) != 0 || len(sen.deDuocChia()) != 0 {
		t.Error("người không được chia vẫn thấy")
	}
	if k, _ := nam.ok("GET", "/api/toi", nil, ""); k["de_moi"] != 1.0 {
		t.Error("không báo có đề mới", k["de_moi"])
	}
	d := nam.deDuocChia()[0].(map[string]any)
	if d["ky"] != de || d["ten"] != "Kiểm tra giữa kì" || d["nguoi_ten"] != "Thầy lan" || d["loi_nhan"] != "Dùng cho 6B nhé" || d["moi"] != true {
		t.Fatal(d)
	}
	nam.ok("POST", "/api/tt/duoc-chia/da-xem", nil, "")
	if k, _ := nam.ok("GET", "/api/toi", nil, ""); k["de_moi"] != 0.0 {
		t.Error("xem rồi vẫn báo mới", k["de_moi"])
	}
	// Xem được câu hỏi, không vào được chính đề đó: không thấy học sinh, điểm, không sửa được.
	if _, raw := nam.ok("GET", "/api/tt/duoc-chia/"+de+"/cau-hoi", nil, ""); !bytes.Contains(raw, []byte("dap_an")) {
		t.Errorf("%s", raw)
	}
	cuc.cam(403, "GET", "/api/tt/duoc-chia/"+de+"/cau-hoi", nil)
	cuc.cam(403, "POST", "/api/tt/duoc-chia/"+de+"/dung", nil)
	nam.cam(403, "GET", "/api/tt/ky/"+de, nil)
	nam.cam(403, "POST", "/api/tt/ky/"+de+"/cau", map[string]any{"viec": "xoa_het"})
	k, _ := nam.ok("POST", "/api/tt/duoc-chia/"+de+"/dung", nil, "")
	ban := k["id"].(string)
	if k, _ := nam.ok("GET", "/api/tt/ky/"+ban, nil, ""); k["so_cau"] != 10.0 || k["ten"] != "Kiểm tra giữa kì" {
		t.Fatal(k)
	}
	nam.ok("POST", "/api/tt/ky/"+ban+"/cau", map[string]any{"viec": "xoa_het"}, "")
	if k, _ := lan.ok("GET", "/api/tt/ky/"+de, nil, ""); k["so_cau"] != 10.0 || k["chia_duoc"] != true {
		t.Error("sửa bản riêng làm đổi đề gốc", k["so_cau"])
	}

	// Quản trị hệ thống chia đề của bất kỳ ai cho bất kỳ ai.
	x.ok("POST", T, map[string]any{"den": []any{nguoi("cuc"), map[string]string{"loai": "truong", "id": x.idTruong("THCS Hoa Mai")}}}, "")
	if len(cuc.deDuocChia()) != 1 || len(mai.deDuocChia()) != 1 {
		t.Error("quản trị chia cho trường khác chưa tới")
	}
	k, _ = lan.ok("GET", T, nil, "")
	if len(k["den"].([]any)) != 3 || len(k["da_dung"].([]any)) != 1 {
		t.Fatal(k)
	}
	if k, _ := x.ok("GET", "/api/tt/da-chia", nil, ""); len(k["ds"].([]any)) != 1 {
		t.Error(k)
	}
	if k, _ := mai.ok("GET", "/api/tt/da-chia", nil, ""); len(k["ds"].([]any)) != 0 {
		t.Error("quản trị trường thấy đề trường khác đã chia", k)
	}
	// Người nhận: giáo viên chỉ thấy đồng nghiệp trong trường, quản trị hệ thống thấy tất cả. Không lộ tên đăng nhập.
	if k, raw := lan.ok("GET", "/api/tt/nguoi-nhan", nil, ""); len(k["ds"].([]any)) != 2 || bytes.Contains(raw, []byte("dang_nhap")) {
		t.Errorf("%s", raw)
	}
	if k, _ := x.ok("GET", "/api/tt/nguoi-nhan", nil, ""); len(k["ds"].([]any)) != 5 {
		t.Error(k)
	}

	// Thu hồi: mất khỏi danh sách, bản riêng đã lấy vẫn còn.
	lan.ok("POST", T, map[string]any{"bo": true, "den": []any{nguoi("nam")}}, "")
	if len(nam.deDuocChia()) != 0 {
		t.Error("thu hồi rồi vẫn thấy")
	}
	nam.ok("GET", "/api/tt/ky/"+ban, nil, "")
	// Bị rút quyền chia đề thì không chia được nữa.
	sen.lenhTK(map[string]any{"id": x.idTK("lan"), "lenh": "chia_de", "bat": false})
	lan.cam(403, "POST", T, map[string]any{"den": []any{nguoi("nam")}})
	if k, _ := lan.ok("GET", "/api/tt/ky/"+de, nil, ""); k["chia_duoc"] == true {
		t.Error("nút chia sẻ vẫn hiện")
	}
}
