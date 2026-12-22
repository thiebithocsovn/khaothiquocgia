package may

import (
	"runtime"
	"syscall"
)

// GiuMayThuc ngăn Windows tự ngủ khi đang làm máy chủ thi.
func GiuMayThuc() {
	go func() {
		runtime.LockOSThread()
		const lienTuc, heThong = 0x80000000, 0x00000001
		syscall.NewLazyDLL("kernel32.dll").NewProc("SetThreadExecutionState").Call(uintptr(lienTuc | heThong))
		select {}
	}()
}

// ChuanBiManHinh bật chữ tiếng Việt cho cửa sổ dòng lệnh.
func ChuanBiManHinh(tieuDe string) {
	k := syscall.NewLazyDLL("kernel32.dll")
	k.NewProc("SetConsoleOutputCP").Call(65001)
	if p, err := syscall.UTF16PtrFromString(tieuDe); err == nil {
		k.NewProc("SetConsoleTitleW").Call(uintptr(ptr(p)))
	}
}
