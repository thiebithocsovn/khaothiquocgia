package bonao

import (
	"math"
	"strings"
	"testing"
)

func TestTinhBieuThuc(t *testing.T) {
	for s, muon := range map[string]float64{
		"1+2*3":                     7,
		"2^3^2":                     512,
		"-2^2":                      -4,
		"(1+2)*3/4":                 2.25,
		"sqrt(16)+sqrt(9)":          7,
		"ucln(24,36)":               12,
		"bcnn(4,6)":                 12,
		"17 % 5":                    2,
		"abs(-3.5)":                 3.5,
		"C(5,2)+A(4,2)+giaithua(3)": 28,
		"round(2/3,2)":              0.67,
		"sin(pi/6)*2":               1,
		"log(1000)+ln(e)":           4,
		"max(1,7,3)-min(4,2)":       5,
		"3,5":                       3.5,
		"canbac(27,3)":              3,
	} {
		x, err := TinhSo(s, nil)
		if err != nil || math.Abs(x-muon) > 1e-9 {
			t.Errorf("%s = %v (%v), phải là %v", s, x, err, muon)
		}
	}
}

func TestMenhDe(t *testing.T) {
	for s, muon := range map[string]bool{
		"2*x-6 == 0":                  true,
		"x > 3":                       false,
		"x >= 3 && x < 4":             true,
		"x == 1 || x == 3":            true,
		"!(x == 2)":                   true,
		"nguyento(7) && !nguyento(9)": true,
		"0.1+0.2 == 0.3":              true,
		"x % 2 == 1 and x != 5":       true,
		"1/3 == 0.33":                 false,
	} {
		d, err := TinhDungSai(s, map[string]float64{"x": 3})
		if err != nil || d != muon {
			t.Errorf("%s: %v (%v), phải là %v", s, d, err, muon)
		}
	}
}

func TestBieuThucHongBaoLoiKhongSap(t *testing.T) {
	for _, s := range []string{"", "1+", "(1", "x+1", "la(3)", "1/0", "sqrt(-1)", "giaithua(5000)", "2 3", "ucln(1.5,2)", strings.Repeat("(", 5000), strings.Repeat("1+", 3000) + "1", "1 == 1"} {
		if x, err := TinhSo(s, nil); err == nil {
			t.Errorf("%.20q nhận nhầm ra %v", s, x)
		}
	}
	if _, err := TinhDungSai("1+1", nil); err == nil {
		t.Error("một con số không phải mệnh đề")
	}
}
