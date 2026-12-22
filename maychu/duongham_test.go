//go:build !js

package maychu

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestDuongHamTam(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("cần sh")
	}
	x := dungTruong(t)
	x.m.ham.timTa = func() string { return "" }
	x.cam(400, "POST", "/api/qt/lenh", map[string]any{"lenh": "internet_tam", "bat": true})
	gia := filepath.Join(t.TempDir(), "cloudflared")
	os.WriteFile(gia, []byte("#!/bin/sh\necho 'INF |  https://bon-chu-ngau-nhien.trycloudflare.com  |' >&2\nexec sleep 60\n"), 0o755)
	x.m.ham.timTa = func() string { return gia }
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "internet_tam", "bat": true}, "")
	cho(t, "địa chỉ tạm", func() bool { return x.m.diaChiInternet() == "https://bon-chu-ngau-nhien.trycloudflare.com" })
	if w := x.goiTu("127.0.0.1", "bon-chu-ngau-nhien.trycloudflare.com", "POST", "/api/gv/dang-nhap", map[string]string{"X-Forwarded-For": "203.0.113.9"}, map[string]string{"dang_nhap": "quantri", "mat_khau": mk}); w.Code != 200 {
		t.Error(w.Code, w.Body)
	}
	d := time.Now()
	x.ok("POST", "/api/qt/lenh", map[string]any{"lenh": "internet_tam", "bat": false}, "")
	if x.m.diaChiInternet() != "" || time.Since(d) > 5*time.Second {
		t.Error("tắt đường hầm chậm hoặc không tắt")
	}
}
