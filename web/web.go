//go:build !js

// Package web chứa toàn bộ giao diện, nhúng sẵn vào chương trình.
package web

import "embed"

//go:embed trang tinh
var Tep embed.FS
