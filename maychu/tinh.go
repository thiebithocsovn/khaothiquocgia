package maychu

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"

	"github.com/thiebithocsovn/khaothiquocgia/web"
)

// khoTinh giữ sẵn trong bộ nhớ các file giao diện đã nén. Hàng nghìn máy cùng mở trang trong vài phút
// thì mỗi máy chỉ tải phần đã nén một lần, lần sau chỉ hỏi lại xem có đổi không.
type khoTinh struct {
	mu sync.Mutex
	m  map[string]*tepTinh
}

type tepTinh struct {
	goc, nen   []byte
	loai, nhan string
}

func (k *khoTinh) lay(ten string) *tepTinh {
	k.mu.Lock()
	defer k.mu.Unlock()
	if t, co := k.m[ten]; co {
		return t
	}
	b, err := web.Tep.ReadFile("tinh/" + ten)
	if err != nil {
		return nil
	}
	h := sha256.Sum256(b)
	t := &tepTinh{goc: b, loai: mime.TypeByExtension(path.Ext(ten)), nhan: `"` + base64.RawURLEncoding.EncodeToString(h[:12]) + `"`}
	switch path.Ext(ten) { // máy Windows có thể khai sai kiểu trong registry
	case ".js":
		t.loai = "text/javascript; charset=utf-8"
	case ".css":
		t.loai = "text/css; charset=utf-8"
	case ".svg":
		t.loai = "image/svg+xml"
	case ".woff2":
		t.loai = "font/woff2"
	}
	if path.Ext(ten) != ".woff2" {
		var n bytes.Buffer
		w, _ := gzip.NewWriterLevel(&n, gzip.BestCompression)
		w.Write(b)
		w.Close()
		if n.Len() < len(b) {
			t.nen = n.Bytes()
		}
	}
	if k.m == nil {
		k.m = map[string]*tepTinh{}
	}
	k.m[ten] = t
	return t
}

func (k *khoTinh) phucVu(w http.ResponseWriter, r *http.Request) {
	ten := strings.TrimPrefix(path.Clean(r.URL.Path), "/tinh/")
	t := k.lay(ten)
	if t == nil {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Cache-Control", "no-cache")
	if strings.HasPrefix(ten, "thu-vien/") || strings.HasPrefix(ten, "chu/") {
		h.Set("Cache-Control", "max-age=604800")
	}
	h.Set("ETag", t.nhan)
	h.Set("Vary", "Accept-Encoding")
	if r.Header.Get("If-None-Match") == t.nhan {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Type", t.loai)
	b := t.goc
	if t.nen != nil && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		b = t.nen
	}
	w.Write(b)
}
