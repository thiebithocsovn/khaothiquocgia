package may

import (
	"slices"
	"strings"
	"testing"
)

func TestLenhTuongLua(t *testing.T) {
	const tep = `C:\Users\Cô Lan\Downloads\KhaoThi (1).exe`
	ds := lenhTuongLua(tep)
	if len(ds) != 2 || !slices.Contains(ds[0], "delete") || !slices.Contains(ds[1], "add") {
		t.Fatal("phải gỡ luật chặn cũ trước khi cho phép", ds)
	}
	for _, l := range ds {
		if !slices.Contains(l, "program="+tep) {
			t.Fatal("chỉ được đụng tới luật của chính chương trình này", l)
		}
	}
	them := strings.Join(ds[1], " ")
	if !strings.Contains(them, "action=allow") || !strings.Contains(them, "dir=in") || !strings.Contains(them, "remoteip=") || strings.Contains(them, "remoteip=any") {
		t.Fatal("chỉ mở cho máy trong mạng nội bộ", them)
	}
}
