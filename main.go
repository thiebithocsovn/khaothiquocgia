// Khảo Thí Số EDU: phần mềm thi trên máy tính trong mạng nội bộ của trường.
//
// Một file chạy duy nhất, dùng cho cả trung tâm lẫn trường; vai trò được chọn khi mở lần đầu.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/thiebithocsovn/khaothiquocgia/gialap"
	"github.com/thiebithocsovn/khaothiquocgia/may"
	"github.com/thiebithocsovn/khaothiquocgia/maychu"
)

var phienBan = "3.21.0"

const bienCon = "KHAOTHI_CON"

// tepDiaChi nằm trong thư mục dữ liệu, ghi địa chỉ của chương trình đang chạy. Lỡ bấm mở lần nữa thì mở lại đúng trang đó.
const tepDiaChi = "dang-chay.txt"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-mo-tuong-lua" { // bản chạy bằng quyền quản trị, xem may.XinMoTuongLua
		if may.MoTuongLua() != nil {
			os.Exit(1)
		}
		return
	}
	may.ChuanBiManHinh("Khảo Thí Số EDU")
	if len(os.Args) > 1 && os.Args[1] == "thu-tai" {
		fs := flag.NewFlagSet("thu-tai", flag.ExitOnError)
		so := fs.Int("so", 3000, "số học sinh giả lập trong một kỳ thi")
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
	if err := chay(*thuMuc, *cs, *ct, *im || os.Getenv(bienCon) != "1"); errors.Is(err, errDangChay) {
		os.Exit(4)
	} else if err != nil {
		log.Print(err)
		os.Exit(3) // lỗi khởi động: chạy lại cũng không hết
	}
}

// trongChung chạy chương trình thật trong một tiến trình con và bật lại ngay nếu nó dừng đột ngột.
func trongChung() int {
	fmt.Printf("Khảo Thí Số EDU %s\n", phienBan)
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
			switch c.ProcessState.ExitCode() {
			case 3:
				return cho(3)
			case 4: // đã có bản đang chạy và trang của nó vừa được mở lại
				time.Sleep(3 * time.Second)
				return 0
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
		cucBo := ""
		if runtime.GOOS == "windows" {
			cucBo, _ = os.UserCacheDir() // C:\Users\<tên>\AppData\Local
		}
		thuMuc = noiDuLieu(filepath.Dir(tep), cucBo)
	}
	if err := os.MkdirAll(thuMuc, 0o700); err != nil {
		nha, e := os.UserHomeDir()
		if e != nil {
			return err
		}
		thuMuc = filepath.Join(nha, "KhaoThi-DuLieu")
	}
	khoa, trang, err := giuThuMuc(thuMuc, 12*time.Second)
	if err != nil {
		return err
	}
	if trang != "" {
		fmt.Println("Chương trình đang chạy sẵn. Đã mở lại trang máy chủ:", trang)
		if !im {
			may.MoTrinhDuyet(trang)
		}
		return errDangChay
	}
	defer khoa.Close()
	maychu.PhienBan = phienBan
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
		trang := url + "/may-chu"
		vai := m.CauHinh().Vai
		if vai == maychu.VaiTrungTam {
			trang = url + "/giao-vien"
		} else {
			ds := m.DiaChiThi()
			inDiaChi(ds)
			if len(ds) > 0 && vai != maychu.VaiDuPhong {
				if tep, err := bieuTuongHocSinh(ds[0]); err != nil {
					fmt.Println("Chưa lưu được biểu tượng cho học sinh:", err)
				} else {
					fmt.Println("Biểu tượng để chép sang máy học sinh:", tep)
				}
			}
		}
		fmt.Println("Dữ liệu:", thuMuc)
		fmt.Println("Trang máy chủ trên máy này:", trang)
		if err := os.WriteFile(filepath.Join(thuMuc, tepDiaChi), []byte(trang), 0o600); err != nil {
			log.Print(err)
		}
		if !im {
			may.MoTrinhDuyet(trang)
		}
	})
}

// giuThuMuc giành quyền dùng thư mục dữ liệu. Có bản khác đang chạy tốt thì trả về trang của bản đó. Bản khác đang tắt dở
// (vừa đóng cửa sổ rồi mở lại ngay) thì chờ nó tắt xong.
func giuThuMuc(d string, toiDa time.Duration) (khoa *os.File, dangChay string, err error) {
	c := http.Client{Timeout: time.Second}
	for han := time.Now().Add(toiDa); ; time.Sleep(200 * time.Millisecond) {
		if khoa, err = may.KhoaThuMuc(d); err == nil {
			return khoa, "", nil
		}
		b, _ := os.ReadFile(filepath.Join(d, tepDiaChi))
		if trang := string(b); strings.HasPrefix(trang, "http://localhost") {
			goc := strings.TrimSuffix(strings.TrimSuffix(trang, "/may-chu"), "/giao-vien")
			if r, e := c.Get(strings.Replace(goc, "localhost", "127.0.0.1", 1) + "/api/toi"); e == nil {
				r.Body.Close()
				if r.StatusCode == 200 {
					return nil, trang, nil
				}
			}
		}
		if time.Now().After(han) {
			return nil, "", err
		}
	}
}

var errDangChay = errors.New("chương trình đang chạy sẵn")

// inDiaChi in địa chỉ thật to trong cửa sổ chương trình, phòng khi trình duyệt không tự mở.
func inDiaChi(ds []string) {
	ke := strings.Repeat("=", 60)
	fmt.Println("\n" + ke)
	if len(ds) == 0 {
		fmt.Println("  Máy này chưa nối mạng nên chưa có địa chỉ cho học sinh.")
	} else {
		fmt.Println("  ĐỊA CHỈ MÁY CHỦ:  " + strings.TrimPrefix(ds[0], "http://"))
		for _, d := range ds[1:] {
			fmt.Println("             hoặc:  " + strings.TrimPrefix(d, "http://"))
		}
		fmt.Println("  Học sinh mở trình duyệt, gõ địa chỉ này là vào thi.")
	}
	fmt.Println(ke + "\n")
}

// noiDuLieu chọn chỗ cất dữ liệu. Bản đang dùng từ trước và bản giải nén từ .zip giữ dữ liệu cạnh chương trình. Tải thẳng
// file .exe về mở thì dữ liệu nằm một chỗ cố định của người dùng: mở từ thư mục Tải xuống, đổi tên file hay tải bản mới
// đều gặp lại đúng dữ liệu đó, và dọn thư mục Tải xuống không làm mất.
func noiDuLieu(canh, cucBo string) string {
	const ten = "KhaoThi-DuLieu"
	d := filepath.Join(canh, ten)
	for _, x := range []string{d, filepath.Join(canh, "HUONG-DAN.txt")} {
		if _, err := os.Stat(x); err == nil {
			return d
		}
	}
	if cucBo == "" {
		return d
	}
	return filepath.Join(cucBo, "KhaoThi", ten)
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
