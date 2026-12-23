// Khảo thí: phần mềm thi trên máy tính trong mạng nội bộ của trường.
//
// Một file chạy duy nhất, dùng cho cả trung tâm lẫn trường; vai trò được chọn khi mở lần đầu.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/gialap"
	"github.com/thiebithocsovn/khaothiquocgia/may"
	"github.com/thiebithocsovn/khaothiquocgia/maychu"
)

var phienBan = "3.6.0"

const bienCon = "KHAOTHI_CON"

func main() {
	may.ChuanBiManHinh("Khảo thí")
	if len(os.Args) > 1 && os.Args[1] == "thu-tai" {
		fs := flag.NewFlagSet("thu-tai", flag.ExitOnError)
		so := fs.Int("so", 3000, "số học sinh giả lập trong một ca")
		fs.Parse(os.Args[2:])
		if err := maychu.ThuTai(*so, func(s string, a ...any) { fmt.Printf(s+"\n", a...) }); err != nil {
			fmt.Fprintln(os.Stderr, "Thử tải chưa đạt.", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "gia-lap" {
		if err := gialap.Chay(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "\n"+err.Error())
			os.Exit(1)
		}
		return
	}
	thuMuc := flag.String("du-lieu", "", "thư mục dữ liệu (mặc định: KhaoThi-DuLieu cạnh file chương trình)")
	cs := flag.Int("cong-https", 0, "cổng https (mặc định 443, bận thì 8443)")
	ct := flag.Int("cong-http", 0, "cổng http (mặc định 80, bận thì 8080)")
	dc := flag.String("dia-chi", "", "địa chỉ mạng của máy này, khi máy có nhiều card mạng và chương trình chọn chưa đúng, ví dụ 192.168.1.10")
	im := flag.Bool("khong-mo-trinh-duyet", false, "không tự mở trang quản lý")
	xemPB := flag.Bool("phien-ban", false, "in số phiên bản")
	flag.Parse()
	if *xemPB {
		fmt.Println(phienBan)
		return
	}
	if *dc != "" {
		ip := net.ParseIP(*dc).To4()
		if ip == nil || !ip.IsPrivate() {
			fmt.Fprintln(os.Stderr, "-dia-chi cần một địa chỉ trong mạng nội bộ, ví dụ 192.168.1.10")
			os.Exit(2)
		}
		may.ChiDinh = ip
	}
	if os.Getenv(bienCon) == "" {
		os.Exit(trongChung())
	}
	if err := chay(*thuMuc, *cs, *ct, *im || os.Getenv(bienCon) != "1"); err != nil {
		log.Print(err)
		os.Exit(3) // lỗi khởi động: chạy lại cũng không hết
	}
}

// trongChung chạy chương trình thật trong một tiến trình con và bật lại ngay nếu nó dừng đột ngột.
func trongChung() int {
	fmt.Printf("Khảo thí %s\n", phienBan)
	fmt.Println("Giữ cửa sổ này mở trong suốt thời gian dùng. Đóng cửa sổ là tắt máy chủ.")
	tep, err := os.Executable()
	if err != nil {
		tep = os.Args[0]
	}
	dung := make(chan os.Signal, 2)
	signal.Notify(dung, os.Interrupt, syscall.SIGTERM)
	for lan := 1; ; lan++ {
		c := exec.Command(tep, os.Args[1:]...)
		c.Env = append(os.Environ(), fmt.Sprintf("%s=%d", bienCon, lan))
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		// Giữ một đầu ống: tiến trình mẹ mất thì tiến trình con tự tắt, không chạy ngầm.
		ong, _ := c.StdinPipe()
		batDau := time.Now()
		if err := c.Start(); err != nil {
			fmt.Println("Không chạy được:", err)
			return cho(1)
		}
		xong := make(chan error, 1)
		go func() { xong <- c.Wait() }()
		select {
		case <-dung:
			ong.Close()
			select {
			case <-xong:
			case <-time.After(8 * time.Second):
				c.Process.Kill()
			}
			return 0
		case err := <-xong:
			// Ctrl+C đến cả hai tiến trình, con có thể tắt trước khi mẹ kịp nhận.
			select {
			case <-dung:
				return 0
			case <-time.After(300 * time.Millisecond):
			}
			if c.ProcessState.ExitCode() == 3 {
				return cho(3)
			}
			// Không ai yêu cầu tắt thì mọi lần dừng, kể cả mã thoát 0, đều là sự cố.
			fmt.Printf("%s Máy chủ dừng đột ngột (%v). Đang bật lại…\n", time.Now().Format("15:04:05"), err)
			if time.Since(batDau) < 5*time.Second {
				time.Sleep(2 * time.Second)
			}
		}
	}
}

func cho(ma int) int {
	fmt.Println("\nBấm Enter để đóng.")
	fmt.Scanln()
	return ma
}

func chay(thuMuc string, cs, ct int, im bool) error {
	if thuMuc == "" {
		tep, err := os.Executable()
		if err != nil {
			return err
		}
		thuMuc = filepath.Join(filepath.Dir(tep), "KhaoThi-DuLieu")
	}
	if err := os.MkdirAll(thuMuc, 0o700); err != nil {
		nha, e := os.UserHomeDir()
		if e != nil {
			return err
		}
		thuMuc = filepath.Join(nha, "KhaoThi-DuLieu")
	}
	khoa, err := khoaThuMuc(thuMuc)
	if err != nil {
		return err
	}
	defer khoa.Close()
	m, err := maychu.Mo(thuMuc)
	if err != nil {
		return fmt.Errorf("không mở được dữ liệu ở %s: %w", thuMuc, err)
	}
	defer m.Dong()
	may.GiuMayThuc()

	nc, dung := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer dung()
	nc, tat := context.WithCancel(nc)
	defer tat()
	go func() { // tiến trình mẹ mất
		b := make([]byte, 1)
		for {
			if _, err := os.Stdin.Read(b); err != nil {
				tat()
				return
			}
		}
	}()
	cong := func(chon int, macDinh ...int) []int {
		if chon != 0 {
			return []int{chon}
		}
		return macDinh
	}
	return m.PhucVu(nc, cong(cs, 443, 8443), cong(ct, 80, 8080), func(url string) {
		fmt.Println("Dữ liệu:", thuMuc)
		trang := url + "/giao-vien"
		vai := m.CauHinh().Vai
		if vai == "" || vai == maychu.VaiChinh || vai == maychu.VaiTatCa {
			if ds := m.DiaChiThi(); len(ds) > 0 {
				if tep, err := bieuTuongHocSinh(ds[0]); err != nil {
					fmt.Println("Chưa lưu được biểu tượng cho học sinh:", err)
				} else {
					fmt.Println("Chép một lần sang màn hình máy học sinh:", tep)
				}
			}
		}
		switch vai {
		case "":
			trang = url + "/thiet-lap"
		case maychu.VaiTrungTam:
		default:
			if d := m.DiaChiThi(); len(d) > 0 {
				fmt.Println("Mạng trường:", strings.Join(d, "  hoặc  "))
			}
		}
		fmt.Println("Trang giáo viên trên máy này:", trang)
		if !im {
			may.MoTrinhDuyet(trang)
		}
	})
}

// Một biểu tượng cố định cho mọi ca, không mang tài khoản hoặc dữ liệu thí sinh.
func bieuTuongHocSinh(goc string) (string, error) {
	tep, err := os.Executable()
	if err != nil {
		return "", err
	}
	ten := filepath.Join(filepath.Dir(tep), "Cong-hoc-sinh.url")
	b := []byte("[InternetShortcut]\r\nURL=" + goc + "/hoc-sinh\r\n")
	return ten, os.WriteFile(ten, b, 0o644)
}
