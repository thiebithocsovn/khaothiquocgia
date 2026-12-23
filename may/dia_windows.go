package may

import "golang.org/x/sys/windows"

// ConTrong cho biết ổ đĩa chứa thư mục này còn bao nhiêu byte dùng được.
func ConTrong(thuMuc string) (int64, error) {
	p, err := windows.UTF16PtrFromString(thuMuc)
	if err != nil {
		return 0, err
	}
	var con uint64
	err = windows.GetDiskFreeSpaceEx(p, &con, nil, nil)
	return int64(min(con, 1<<62)), err
}
