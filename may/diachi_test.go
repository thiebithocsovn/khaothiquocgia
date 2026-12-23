package may

import (
	"net"
	"testing"
)

// Địa chỉ đứng đầu là địa chỉ hiện to cho học sinh gõ, nên phải là card đang thật sự nối mạng.
func TestXepDiaChi(t *testing.T) {
	ip := func(s string) net.IP { return net.ParseIP(s).To4() }
	card := func(ten, s string) cardMang { return cardMang{ip(s), hangMang(ten, ip(s))} }
	for ten, x := range map[string]struct {
		ds     []cardMang
		raMang string
		muon   string
	}{
		"card ảo mang tên như card thật":            {[]cardMang{card("Ethernet 3", "192.168.56.1"), card("Wi-Fi", "192.168.1.20")}, "192.168.1.20", "192.168.1.20"},
		"dây mạng và Wi-Fi cùng có, đi ra bằng dây": {[]cardMang{card("Wi-Fi", "192.168.1.21"), card("Ethernet", "192.168.1.20")}, "192.168.1.20", "192.168.1.20"},
		"không có đường ra Internet":                {[]cardMang{card("vEthernet (WSL)", "172.20.0.1"), card("Ethernet", "10.0.0.5")}, "", "10.0.0.5"},
		"đường ra là mạng riêng ảo":                 {[]cardMang{card("Ethernet", "10.0.0.5"), card("Tailscale", "100.64.0.3")}, "100.64.0.3", "10.0.0.5"},
		"không liệt kê được card":                   {nil, "192.168.1.20", "192.168.1.20"},
	} {
		if r := xepDiaChi(x.ds, ip(x.raMang)); len(r) == 0 || r[0].String() != x.muon {
			t.Error(ten, r)
		}
	}
	if r := xepDiaChi(nil, ip("8.8.4.4")); len(r) != 0 {
		t.Error("địa chỉ công khai không phải địa chỉ trong trường", r)
	}
}
