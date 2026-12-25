package maychu

import (
	"net/url"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/truong"
)

func TestGiamSatCaDong(t *testing.T) {
	x := dungTruong(t)
	k, _ := x.ok("POST", "/api/tt/mau", map[string]int{"so_em": 125}, "")
	id := k["id"].(string)
	x.ok("POST", "/api/tt/ky/"+id+"/mo-ca", map[string]string{}, "")
	c, _, err := x.m.caTen(id)
	if err != nil {
		t.Fatal(err)
	}
	viec, _ := x.ok("GET", "/api/gv/viec", nil, "")
	if dem := viec["dang_mo"].(map[string]any); dem["so_em"] != float64(125) || dem["so_ca"] != float64(1) {
		t.Fatal("đếm sai số kỳ thi hoặc học sinh", dem)
	}
	path := "/api/gt/" + id + "/phong?"
	lay := func(q string) map[string]any { k, _ := x.ok("GET", path+q, nil, ""); return k }
	seen := map[string]bool{}
	for _, n := range []string{"1", "2", "3"} {
		page := lay("trang=" + n)
		rows := page["em"].([]any)
		if len(rows) > truong.SoTheMoiTrang || page["khop"] != float64(125) || page["tong_trang"] != float64(3) {
			t.Fatal("sai phân trang", n)
		}
		for _, v := range rows {
			sbd := v.(map[string]any)["sbd"].(string)
			if seen[sbd] {
				t.Fatal("trùng", sbd)
			}
			seen[sbd] = true
		}
	}
	if len(seen) != 125 || len(lay("")["em"].([]any)) != 125 {
		t.Fatal("thiếu học sinh")
	}
	if code, _, _ := x.goi("GET", path+"trang=-1", nil, ""); code != 400 {
		t.Fatal("trang âm")
	}
	ts := c.Phieu()[119]
	if k := lay("trang=999&tim=" + url.QueryEscape(ts.SBD)); k["khop"] != float64(1) || k["trang"] != float64(1) {
		t.Fatal("tìm sai", k)
	}
	c.DatNhip(15000)
	vao := func() *truong.KetQuaDangNhap {
		r, err := c.Vao(truong.VaoThi{SBD: ts.SBD, May: "may", Lop: ts.Lop, VaoBangSBD: true})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := vao()
	if r.TraNhip.NhipMs > 7000 || lay("trang=1&loc=cho_de")["khop"] != float64(1) {
		t.Fatal("chưa báo sẵn sàng")
	}
	if _, err := c.Nhip(r.Phien, truong.YeuCauNhip{DaTaiDe: true}); err != nil {
		t.Fatal(err)
	}
	if c.TongHop().DaTaiDe != 1 || lay("trang=1&loc=da_tai_de")["khop"] != float64(1) {
		t.Fatal("thiếu xác nhận tải đề")
	}
	vao()
	if c.TongHop().DaTaiDe != 0 {
		t.Fatal("phiên mới dùng cờ sẵn sàng của phiên trước")
	}
}
