package may

import (
	"net"
	"os/exec"
	"runtime"
	"strings"
)

func hangMang(ten string, ip net.IP) int {
	t := strings.ToLower(ten)
	for _, x := range []string{"virtual", "vmware", "vethernet", "vbox", "docker", "br-", "veth", "wsl", "tailscale", "zerotier", "bluetooth"} {
		if strings.Contains(t, x) {
			return 3
		}
	}
	if ip.IsLinkLocalUnicast() {
		return 2
	}
	if strings.Contains(t, "wi-fi") || strings.Contains(t, "wlan") || strings.Contains(t, "wireless") {
		return 1
	}
	return 0
}

// MoTrinhDuyet mở trang quản lý trên máy đang chạy chương trình.
func MoTrinhDuyet(url string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		exec.Command("open", url).Start()
	default:
		exec.Command("xdg-open", url).Start()
	}
}
