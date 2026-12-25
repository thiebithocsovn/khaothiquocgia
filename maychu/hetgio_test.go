package maychu

import (
	"bytes"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

// chinhGio cho phép kiểm thử đẩy giờ máy chủ tới. Gọi trước khi mở ca.
func (x *mayThu) chinhGio() *atomic.Int64 {
	var them atomic.Int64
	goc := x.m.gio
	x.m.gio = func() int64 { return goc() + them.Load() }
	return &them
}

func (x *mayThu) trangThai(id string) string {
	x.t.Helper()
	k, _ := x.ok("GET", "/api/ca/"+id, nil, "")
	return k["trang_thai"].(string)
}

func TestHetGioTuKetThucVaChamDiem(t *testing.T) {
	x := dungTruong(t)
	gio := x.chinhGio()
	id, ma := x.moCaMau()
	idTay, _ := x.moCaMau()
	p := x.vaoThi(ma, "000001")
	lenh, lenhTay := "/api/ca/"+id+"/lenh", "/api/ca/"+idTay+"/lenh"
	x.ok("POST", lenhTay, map[string]any{"lenh": "tu_ket", "bat": false}, "")
	x.ok("POST", lenh, map[string]any{"lenh": "mo_de"}, "")
	x.ok("POST", lenhTay, map[string]any{"lenh": "mo_de"}, "")
	gio.Add(11_000)
	x.ok("POST", "/api/ts/nhip", lam(1, 1, "A"), p)
	k, _ := x.ok("GET", "/api/ca/"+id, nil, "")
	if k["tu_ket"] != true || k["tu_ket_luc"].(float64) != k["bat_dau"].(float64)+45*60_000+60_000 {
		t.Fatal("báo sai giờ tự kết thúc:", k["tu_ket"], k["tu_ket_luc"])
	}
	if k, _ := x.ok("GET", "/api/ca/"+idTay, nil, ""); k["tu_ket"] != false || k["tu_ket_luc"].(float64) != 0 {
		t.Fatal("tắt tự kết thúc mà vẫn báo giờ")
	}
	gio.Add(47 * 60_000)
	cho(t, "kỳ thi tự kết thúc và chấm", func() bool { return x.trangThai(id) == truong.DaCham })
	if s := x.trangThai(idTay); s != truong.DangThi {
		t.Fatal("kỳ thi giáo viên tự kết thúc lại bị máy chủ kết thúc:", s)
	}
	_, raw := x.ok("GET", "/api/ca/"+id+"/ket-qua", nil, "")
	if !bytes.Contains(raw, []byte(`"nop_kieu":"het_gio"`)) {
		t.Fatalf("em chưa nộp phải được thu bài: %s", raw)
	}
	cho(t, "điểm sang bảng tổng hợp", func() bool {
		_, raw := x.ok("GET", "/api/tt/ky/"+id, nil, "")
		return bytes.Contains(raw, []byte(`"so_bai":30`))
	})
	x.ok("GET", "/api/gv/tong-hop?ca="+id, nil, "")
	_, raw = x.ok("GET", "/api/qt/nhat-ky", nil, "")
	if !strings.Contains(string(raw), `"nguoi":"Máy chủ"`) {
		t.Fatal("nhật ký quản trị chưa ghi việc máy chủ tự làm")
	}
	if k, _ := x.ok("POST", "/api/ts/nhip", map[string]any{}, p); k["trang_thai"] != truong.DaCham || k["nop_luc"].(float64) == 0 {
		t.Fatal(k)
	}
}

// Mất điện giữa ca, bật lại máy khi đã quá giờ: giáo viên phải còn thời gian cộng giờ bù.
func TestVuaBatLaiThiChuaThuBai(t *testing.T) {
	x := dungTruong(t)
	gio := x.chinhGio()
	id, ma := x.moCaMau()
	x.vaoThi(ma, "000001")
	x.ok("POST", "/api/ca/"+id+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	gio.Add(50 * 60_000)
	x.m.mu.Lock()
	x.m.batLuc = x.m.gio()
	x.m.mu.Unlock()
	x.m.hetGioCacCa()
	if s := x.trangThai(id); s != truong.DangThi {
		t.Fatal("vừa bật lại máy đã kết thúc kỳ thi:", s)
	}
	x.ok("POST", "/api/gt/"+id+"/lenh", map[string]any{"lenh": "cong_gio", "ca_phong": true, "phut": 30, "ly_do": "mất điện"}, "")
	gio.Add(choSauKhiBat + 1000)
	x.m.hetGioCacCa()
	if s := x.trangThai(id); s != truong.DangThi {
		t.Fatal("còn giờ bù mà đã kết thúc:", s)
	}
	gio.Add(20 * 60_000)
	cho(t, "hết giờ bù thì tự kết thúc", func() bool { return x.trangThai(id) == truong.DaCham })
}

// Một đề nhiều trường: trường thi xong trước chưa được chấm khi trường khác còn đang thi.
func TestDeChungChoTruongCuoiMoiCham(t *testing.T) {
	x := dungHeThong(t)
	gio := x.chinhGio()
	x.truongMoi("THCS Hoa Sen", "sen")
	x.truongMoi("THCS Hoa Mai", "mai")
	k, _ := x.ok("POST", "/api/tt/mau", map[string]int{"so_em": 60}, "")
	id := k["id"].(string)
	k, _ = x.ok("POST", "/api/tt/ky/"+id+"/mo-ca", map[string]string{}, "")
	var ky []string
	for _, c := range k["ca"].([]any) {
		ky = append(ky, c.(map[string]any)["ky"].(string))
	}
	x.ok("POST", "/api/ca/"+ky[0]+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	gio.Add(30 * 60_000)
	x.ok("POST", "/api/ca/"+ky[1]+"/lenh", map[string]any{"lenh": "mo_de"}, "")
	gio.Add(17 * 60_000)
	cho(t, "trường thi trước tự kết thúc", func() bool { return x.trangThai(ky[0]) == truong.KetThuc })
	x.m.hetGioCacCa()
	if s, s1 := x.trangThai(ky[0]), x.trangThai(ky[1]); s != truong.KetThuc || s1 != truong.DangThi {
		t.Fatal("chấm khi trường khác còn thi:", s, s1)
	}
	gio.Add(30 * 60_000)
	cho(t, "trường cuối thi xong thì chấm cả hai", func() bool {
		return x.trangThai(ky[0]) == truong.DaCham && x.trangThai(ky[1]) == truong.DaCham
	})
}
