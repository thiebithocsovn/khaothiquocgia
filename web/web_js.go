//go:build js

// Package web chứa giao diện. Ở bản chạy trong trình duyệt, trang và tệp tĩnh do GitHub Pages phục vụ,
// nên chỉ nhúng phần khung trang mà máy chủ cần khi khởi động.
package web

import "embed"

//go:embed trang
var Tep embed.FS
