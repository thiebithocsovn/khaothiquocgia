//go:build !windows

package may

import "golang.org/x/sys/unix"

// ConTrong cho biết ổ đĩa chứa thư mục này còn bao nhiêu byte dùng được.
func ConTrong(thuMuc string) (int64, error) {
	var s unix.Statfs_t
	if err := unix.Statfs(thuMuc, &s); err != nil {
		return 0, err
	}
	return int64(s.Bavail) * int64(s.Bsize), nil
}
