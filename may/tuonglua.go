package may

// lenhTuongLua là các lệnh netsh cho phép máy trong mạng nội bộ gọi tới chương trình này. Bấm “Hủy” ở câu hỏi của Windows
// thì Windows đặt luật chặn, và luật chặn luôn thắng luật cho phép, nên phải gỡ luật cũ của chính chương trình trước.
func lenhTuongLua(tep string) [][]string {
	return [][]string{
		{"advfirewall", "firewall", "delete", "rule", "name=all", "dir=in", "program=" + tep},
		{"advfirewall", "firewall", "add", "rule", "name=Khao thi (may chu)", "dir=in", "action=allow", "program=" + tep, "enable=yes", "profile=any",
			"remoteip=localsubnet,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16"},
	}
}
