//go:build js

package maychu

import "errors"

// Bản chạy trong trình duyệt không mở được đường hầm.
type duongHam struct{}

func (d *duongHam) ten() string               { return "" }
func (d *duongHam) trangThai() map[string]any { return map[string]any{"bat": false, "co": false} }
func (d *duongHam) bat(int) error {
	return errors.New("bản chạy trên web không mở ra Internet được")
}
func (d *duongHam) tat() {}
