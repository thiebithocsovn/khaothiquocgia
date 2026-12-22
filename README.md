# Khảo thí

Phần mềm thi trên máy tính cho trường học. Một máy tính của trường làm máy chủ, học sinh và giáo viên vào bằng trình duyệt. Dữ liệu nằm ngay trên máy chủ đó, nên không phải thuê máy chủ hay mua cơ sở dữ liệu, và lúc thi không cần Internet.

Trang chủ có hai lối vào, mỗi bên một giao diện riêng:

- **Học sinh** (`/hoc-sinh`) nhập số báo danh, lớp và mã ca thi 6 chữ số là vào phòng thi.
- **Giáo viên** (`/giao-vien`) đăng ký tài khoản, đăng nhập rồi tự soạn đề, mở ca thi, theo dõi và chấm điểm. Nhiều giáo viên tổ chức thi cùng lúc, mỗi người chỉ thấy ca của mình.
- **Quản trị** duyệt tài khoản giáo viên và trông coi máy chủ.

## Chạy ngay trên trình duyệt

Mở **https://thiebithocsovn.github.io/khaothiquocgia/**, chọn Giáo viên hoặc Học sinh là dùng được, không cần cài. Đây là cùng một chương trình, nhưng máy chủ chạy ngay trong trình duyệt: giáo viên, giám thị và hai máy học sinh là bốn thẻ trên một trang.

- Hợp để tập dùng, soạn đề và giới thiệu.
- **Máy khác không vào chung ca thi được**, vì GitHub Pages chỉ chứa trang tĩnh, không có máy chủ. Thi thật thì dùng `KhaoThi.exe`.
- Đề, bài làm và khóa chỉ nằm trong trình duyệt đang mở. Xóa dữ liệu duyệt web là mất: với đề thật, vào *Thêm*, chọn *Tải bản sao toàn bộ dữ liệu*.

Trang được dựng lại mỗi khi nhánh `main` thay đổi (`.github/workflows/trang-web.yml`). Dựng trên máy mình: `sh trang/dung.sh`, rồi mở thư mục `_trang` bằng một máy chủ web bất kỳ.

## Cài lên máy chủ của trường

1. Chép `KhaoThi.exe` vào một thư mục riêng rồi bấm đúp. Windows có thể cảnh báo vì chương trình chưa có chữ ký số: chọn **More info**, rồi **Run anyway**. Khi tường lửa hỏi, cho phép cả mạng riêng lẫn mạng công cộng.
2. Trình duyệt tự mở trang thiết lập. Chọn **Máy chủ của trường**, gõ tên trường và tạo tài khoản quản trị đầu tiên.
3. Mở mục **Máy chủ** để xem địa chỉ, ví dụ `https://192.168.1.10`. Học sinh và giáo viên cùng dùng địa chỉ này. Cũng ở đó, bấm **Sửa trang chủ** để đổi tên trường, viết thông báo và số cần gọi khi gặp trục trặc.
4. Chỉ thi thử thì bật **Cho thi thử bằng http** là máy khác vào được ngay. Thi thật thì tắt đi và cài từng máy một lần bằng file `cai-may-thi.bat`, để đường truyền được mã hóa.
5. Mở mục **Tài khoản**, tạo **mã đăng ký** rồi gửi vào nhóm giáo viên. Ai đăng ký kèm mã sẽ dùng được ngay; không có mã thì chờ quản trị duyệt.

Giữ cửa sổ đen của chương trình luôn mở. Đóng cửa sổ là tắt máy chủ.

## Giáo viên tổ chức một ca thi

1. Đăng nhập, bấm **Tạo ca thi**. Muốn xem trước cả quy trình thì bấm **Tạo ca thi thử**.
2. **Câu hỏi:** tải file Excel mẫu, điền vào rồi nhập lên. Soát lại đề và đáp án.
3. **Học sinh:** nhập danh sách từ Excel. Cần có số báo danh, họ tên và lớp.
4. **Trộn đề**, rồi bấm **Mở ca thi** để lấy mã 6 chữ số. Bấm **Chiếu lên màn hình** cho cả lớp thấy địa chỉ và mã.
5. Khi các em đã vào, bấm **Bắt đầu tính giờ**. Mọi máy đếm ngược 10 giây rồi cùng vào đề.
6. **Giám sát phòng thi** để xem từng em, cộng giờ, cho đổi máy. Nhờ đồng nghiệp coi một phòng thì đưa mã ca thi và mã phòng; người đó đăng nhập tài khoản của mình rồi vào **Coi thi hộ**.
7. Hết giờ: **Kết thúc ca thi**, **Chấm bài**, rồi tải bảng điểm Excel.

**Học sinh ngồi nhầm hoặc mượn số báo danh:** số báo danh và lớp là thông tin bạn cùng lớp cũng biết. Vì vậy khi một em đang ngồi thi, máy khác nhập cùng số báo danh sẽ bị giữ lại chờ giám thị cho phép, và giám thị luôn thấy tên từng em đang ở máy nào. Kỳ thi quan trọng thì bật thêm **Đòi mã riêng của từng em**, in trên phiếu dự thi.

## Kiến trúc

| Phần | Cách làm |
|---|---|
| Máy chủ | Một file chạy duy nhất, viết bằng Go, chạy trên máy tính Windows của trường |
| Dữ liệu | SQLite nằm trong chương trình. Mỗi ca thi một file riêng, nên các ca không ảnh hưởng nhau |
| Lưu bài | Máy học sinh giữ một bản, máy chủ giữ một bản. Máy chủ gom các câu đến trong 0,1 giây, ghi hẳn xuống đĩa rồi mới báo “Đã lưu” |
| Chịu tải | Câu vừa làm gửi sau khoảng 3 giây; nhịp báo có mặt tự giãn từ 5 đến 15 giây khi đông em; đề tải trước giờ thi ở dạng khóa; giao diện nén sẵn |
| Sự cố | Chương trình tự bật lại khi dừng đột ngột. Máy dự phòng chép liên tục và thay được máy chính giữa giờ |
| Bảo mật | Đường truyền mã hóa; đề khóa AES-256 cho đến lúc bắt đầu; mật khẩu băm Argon2id; chặn dò mật khẩu và dò mã; nhật ký chỉ thêm, không sửa |

**Máy dự phòng:** cài chương trình lên máy thứ hai, chọn vai trò *Máy dự phòng của trường*, nhập mã ghép lấy ở mục **Máy chủ** trên máy chính. Khi máy chính hỏng giữa giờ: tắt hẳn máy chính, đăng nhập quản trị trên máy dự phòng, bấm **Tiếp quản**. Máy học sinh tự chuyển sang và gửi lại toàn bộ bài.

**Nhiều trường thi chung đề:** một máy giữ vai trò *Trung tâm khảo thí* soạn đề và gửi gói đề (`.goide`) đã khóa cho từng trường; máy của trường chọn vai trò *nhận đề từ trung tâm*. Mã nạp gói gửi bằng đường khác với file, mã mở đề chỉ đọc đúng giờ thi, mã mở đáp án chỉ cấp sau ca thi. Trường gửi lại file `.ketqua` để trung tâm gộp điểm.

## Đo thử mạng và máy của trường

Trên máy chủ, mở Command Prompt trong thư mục chương trình. Lệnh sau tự tạo ca thi thử và cho 3.000 em giả lập thi trong 20 ca cùng lúc:

    KhaoThi.exe gia-lap -may-chu http://localhost -mat-khau MATKHAU -so 3000 -so-ca 20

`MATKHAU` là mật khẩu của tài khoản `quantri`; tên đăng nhập khác thì thêm `-tai-khoan TEN`. Muốn đo cả mạng thật thì chạy lệnh này từ một máy khác, đổi địa chỉ thành địa chỉ của máy chủ. Đo xong thì xóa các ca thi thử.

## Dữ liệu nằm ở đâu

Thư mục `KhaoThi-DuLieu` cạnh file chương trình. Sao lưu thì tắt chương trình rồi chép cả thư mục.

| File | Nội dung |
|---|---|
| `ca/*.db` | Mỗi ca thi một file: bài làm, nhật ký, điểm |
| `trung-tam.db` | Đề, **đáp án chưa mã hóa**, danh sách, kết quả |
| `cau-hinh.json`, `chung-chi.pem` | Tài khoản, mật khẩu đã băm, mã mở của các ca, khóa của máy chủ. Không gửi cho ai |

Máy chủ giữ đề và đáp án ở dạng đọc được, nên cần đặt mật khẩu Windows và bật mã hóa ổ đĩa (BitLocker).

## Đã kiểm tra và chưa kiểm tra

Đã chạy ngày 23/12/2026, máy chủ và học sinh giả lập chung một máy 2 nhân:

- Trọn vòng bằng trình duyệt thật: đăng ký, duyệt, soạn đề từ Excel, học sinh vào bằng điện thoại và máy tính, coi thi hộ, chấm, tải điểm.
- 5.000 em trong 50 ca cùng lúc qua đường mã hóa, và 10.000 em trong 20 ca: không lượt lỗi, 99% lượt lưu xong trong khoảng 0,1 giây.
- Tắt ngang máy chủ 6 lần khi 3.000 em đang thi: 8.251 câu đã báo lưu còn đủ 8.251.
- Máy chính chết hẳn, máy dự phòng tiếp quản: máy học sinh tự chuyển sang, đủ bài, giáo viên kết thúc và chấm được trên máy đó.
- Bản Windows chạy thử bằng Wine, **chưa chạy trên máy Windows thật**.

Còn phải làm tại trường trước kỳ thi chính thức:

- Chạy `KhaoThi.exe` và file `cai-may-thi.bat` trên Windows thật.
- Đo mạng của trường. Mạng và Wi-Fi thường nghẽn trước máy chủ.
- Rút điện máy chủ thật giữa giờ thi thử.
- Thi thử với học sinh thật tại một phòng máy.

## Giới hạn

- Học sinh phải ở trong mạng của trường. Không có câu tự luận, thi ở nhà, giám sát bằng camera.
- Trình duyệt không khóa được máy tính. Rời màn hình thi thì giám thị được báo, nhưng vẫn cần giám thị trong phòng.
- Đề nhập từ Excel. Đề Word phải chuyển sang file Excel mẫu.

## Biên dịch từ mã nguồn

Cần Go 1.27.5 trở lên.

    go test ./...
    set CGO_ENABLED=0
    go build -trimpath -ldflags="-s -w" -o KhaoThi.exe .

| Thư mục | Việc |
|---|---|
| `noidung` | Câu hỏi, trộn đề, chấm điểm |
| `matma`, `goi` | Mã hóa, gói đề, file kết quả |
| `excel` | Đọc và ghi Excel |
| `truong` | Lõi phòng thi: SQLite, lưu bài, phiên, sao chép |
| `trungtam` | Trung tâm: soạn, trộn, đóng gói, gộp điểm |
| `maychu` | Máy chủ web, tài khoản giáo viên, ca thi, máy dự phòng |
| `web` | Giao diện |
| `banweb`, `trang` | Bản chạy trong trình duyệt và trang giới thiệu |
| `gialap` | Thí sinh giả lập |

Thư viện dùng kèm: go-sqlite3 (ncruces), excelize, golang.org/x, KaTeX, noble-ciphers; phông Be Vietnam Pro và Source Serif 4. Giấy phép của phần giao diện nằm trong `web/tinh`.
