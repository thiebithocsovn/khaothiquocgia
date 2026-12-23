package bonao

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/thiebithocsovn/khaothiquocgia/excel"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

type aiMot func(y YeuCauAI) string

func (f aiMot) Goi(_ context.Context, y YeuCauAI) (TraLoiAI, error) {
	return TraLoiAI{Chu: f(y), Vao: 1, Ra: 1}, nil
}

func TestNoiAIChiDeXuatVaBoMaBia(t *testing.T) {
	n, b := moThu(t, aiMot(func(y YeuCauAI) string {
		if !strings.Contains(y.Nguoi, "Bài 1") {
			t.Error(y.Nguoi)
		}
		return `{"noi":[{"yc":"TOAN6.1.01","bai":"b1"},{"yc":"TOAN6.1.02","bai":"b77"},{"yc":"BIA.1.01","bai":"b1"},{"yc":"TOAN6.2.01","bai":"b9"}]}`
	}))
	b.Bai[0].YC, b.Bai[0].DaNhan, b.Bai[2].YC = nil, false, nil
	so, err := n.NoiAI(context.Background(), "gv1", b)
	if err != nil || so != 1 {
		t.Fatal(so, err)
	}
	if x := b.Bai[0]; !slices.Equal(x.YC, []string{"TOAN6.1.01"}) || x.DaNhan {
		t.Errorf("%+v", x)
	}
	if len(b.Bai[3].YC) != 0 {
		t.Error("nối vào tiết ôn tập")
	}
}

func TestGanAI(t *testing.T) {
	n, b := moThu(t, aiMot(func(YeuCauAI) string {
		return `{"gan":[{"so":1,"yc":"TOAN6.1.01","muc":"B"},{"so":2,"yc":"KHONGCO","muc":"H"},{"so":9,"yc":"TOAN6.1.01","muc":"B"}]}`
	}))
	c1, c2 := thaoTN().ThanhCau(oTN), thaoTN().ThanhCau(oTN)
	c1.ID, c1.So, c2.ID, c2.So = "a", 1, "b", 2
	g, err := n.GanAI(context.Background(), "gv1", b, []CauHoi{c1, c2})
	if err != nil || len(g) != 1 || g["a"][0].YC != "TOAN6.1.01" {
		t.Fatalf("%+v %v", g, err)
	}
}

func TestFileMauNapDuoc(t *testing.T) {
	bs, err := excel.DocMoiBang(bytes.NewReader(MauExcel()))
	if err != nil {
		t.Fatal(err)
	}
	b := &BanDo{Mon: "Toán", Lop: "6"}
	k, err := b.Nap(bs)
	if err != nil || k.YCMoi < 15 || k.SoBai < 8 {
		t.Fatalf("%+v %v", k, err)
	}
	for _, x := range b.Bai {
		if !x.Phu && (len(x.YC) == 0 || x.SoTiet == 0 || x.Tuan[0] == 0 || x.ChuDe == "") {
			t.Errorf("%+v", x)
		}
	}
	m, err := BanDoMau().LapMaTran(nil, KhungChuan())
	if err != nil || len(m.CanhBao) > 0 {
		t.Error(err, m.CanhBao)
	}
}
