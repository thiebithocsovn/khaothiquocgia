package trungtam

import (
	"strings"
	"testing"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/goi"
	. "github.com/thiebithocsovn/khaothiquocgia/noidung"
)

// Đề có cả trắc nghiệm và thực hành thì nộp trắc nghiệm xong mới mở thực hành, trừ khi thầy cô chọn làm chung.
func TestDeCoThucHanhThiChiaHaiPhan(t *testing.T) {
	tt, id := coCauHoi(t)
	if err := tt.ThemLop(id, lopMau("6A", 2), false); err != nil {
		t.Fatal(err)
	}
	dong := func() *goi.Goi {
		t.Helper()
		if k, _ := tt.Ky(id); !k.DaTron {
			if err := tt.Tron(id); err != nil {
				t.Fatal(err)
			}
		}
		k, _ := tt.Ky(id)
		b, err := tt.Goi(id, k.Truong[0].Ma)
		if err != nil {
			t.Fatal(err)
		}
		ma, _ := tt.Ma(id)
		g, err := goi.Mo(b, ma.Nap[k.Truong[0].Ma])
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	if g := dong(); g.HaiPhan || g.GiaoDien != GiaoDienGioRieng {
		t.Fatalf("đề chỉ có trắc nghiệm thì không chia: %+v", g.ThongTin)
	}
	if _, err := tt.LuuCau(id, CauHoi{Loai: ThucHanh, NoiDung: "Vẽ hình", Diem: 2}, false); err != nil {
		t.Fatal(err)
	}
	if g := dong(); !g.HaiPhan || g.GiaoDien != GiaoDienHaiPhan {
		t.Fatalf("%+v", g.ThongTin)
	}
	nhac := func() (r string) {
		k, _ := tt.Ky(id)
		for _, x := range k.SanSang(time.Now(), "Trường") {
			r += x.Chu + "\n"
		}
		return
	}
	if _, err := tt.SuaMot(id, func(k *KyThi) error { k.CaiDat.Thang10 = true; return nil }); err != nil {
		t.Fatal(err)
	}
	if s := nhac(); !strings.Contains(s, "nộp phần trắc nghiệm xong") {
		t.Error(s)
	}
	if _, err := tt.SuaMot(id, func(k *KyThi) error { k.CaiDat.ThucHanhChung = true; return nil }); err != nil {
		t.Fatal(err)
	}
	if s := nhac(); !strings.Contains(s, "không giữ toàn màn hình") || strings.Contains(s, "xong") {
		t.Error(s)
	}
	if g := dong(); g.HaiPhan || g.GiaoDien != GiaoDienGioRieng {
		t.Fatalf("thầy cô chọn làm chung: %+v", g.ThongTin)
	}
}
