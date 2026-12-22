# Khảo thí

Phần mềm thi trên máy tính trong mạng nội bộ của trường. Mỗi trường dùng một PC làm máy chủ, lúc thi không cần Internet. Trung tâm và trường dùng chung một chương trình, chọn vai trò khi mở lần đầu.

Mã nguồn viết theo tài liệu “Kiến trúc hệ thống thi trên máy tính” ngày 22/12/2026.

## Chạy ngay trên trình duyệt

Mở **https://thiebithocsovn.github.io/khaothiquocgia/phan-mem/** là dùng được, không cần cài. Cùng một chương trình với bản cài ở trường, nhưng máy chủ chạy ngay trong trình duyệt: trung tâm, trường, giám thị và hai máy học sinh là năm thẻ trên một trang.

- Hợp để tập dùng, soạn đề và giới thiệu. Gói đề (`.goide`) tải từ đây nạp được vào `KhaoThi.exe` ở trường.
- **Máy khác không vào chung ca thi được**, vì GitHub Pages chỉ chứa trang tĩnh, không có máy chủ. Thi thật thì dùng `KhaoThi.exe`.
- Đề, bài làm và khóa chỉ nằm trong trình duyệt đang mở. Xóa dữ liệu duyệt web là mất: với đề thật, vào *Thêm*, chọn *Tải bản sao toàn bộ dữ liệu*.

Trang được dựng lại mỗi khi nhánh `main` thay đổi (`.github/workflows/trang-web.yml`). Dựng trên máy mình: `sh trang/dung.sh`, rồi mở thư mục `_trang` bằng một máy chủ web bất kỳ.

## Dùng thử bản cài trong 5 phút

1. Chép `KhaoThi.exe` vào một thư mục riêng rồi bấm đúp. Windows có thể cảnh báo vì chương trình chưa có chữ ký số: chọn **More info**, rồi **Run anyway**. Khi tường lửa hỏi, cho phép cả mạng riêng lẫn mạng công cộng.
2. Trình duyệt tự mở trang thiết lập. Chọn **Dùng thử, hoặc chỉ có một trường** và đặt mật khẩu.
3. Bấm **Tạo kỳ thi thử có sẵn dữ liệu**. Ở bước *Gửi trường*, bấm **Tải gói đề** và **Hiện các mã**.
4. Sang trang **Ca thi**, chọn gói đề vừa tải và nhập **mã nạp gói**.
5. Ở mục *Cài đặt*, bật **Cho thi thử bằng http**. Trên máy khác cùng mạng, mở địa chỉ hiện ở mục *Địa chỉ vào thi*. Lấy số báo danh và mã riêng trong **In phiếu dự thi**.
6. Nhập **mã mở đề** để bắt đầu.

Giữ cửa sổ đen của chương trình luôn mở. Đóng cửa sổ là tắt máy chủ.

## Tổ chức một kỳ thi thật

**Trung tâm** (một máy riêng, vai trò *Trung tâm*)

1. Tạo kỳ thi, tải file Excel mẫu, điền câu hỏi và danh sách thí sinh rồi nhập vào.
2. Trộn đề, soát lại từng mã đề.
3. Gửi gói đề (`.goide`) cho từng trường. Gửi **mã nạp gói** bằng đường khác với file.
4. Giữ kín hai mã còn lại: **mã mở đề** chỉ đọc cho trường đúng giờ thi, **mã mở đáp án** chỉ cấp sau ca thi.
5. Nhập các file kết quả (`.ketqua`) trường gửi về, rồi tải bảng điểm.

**Trường** (hai máy: *Máy chính* và *Máy dự phòng*)

1. Trước ngày thi: ghép máy dự phòng; cài từng máy học sinh một lần bằng file `cai-may-thi.bat`; in phiếu dự thi; đo thử (xem mục dưới).
2. Trước giờ thi 30 phút: nạp gói đề, xem máy dự phòng đã báo “chép đủ” chưa.
3. Trước giờ thi 15 phút: học sinh đăng nhập. Máy các em tải đề về ở dạng còn khóa.
4. Đến giờ: nhập mã mở đề. Mọi máy đếm ngược 10 giây rồi cùng vào đề.
5. Trong giờ: giám thị mở `/giam-thi`, nhập mã phòng để theo dõi, cộng giờ, cho đổi máy.
6. Hết giờ: kết thúc ca thi, gửi file kết quả về trung tâm.

**Máy chính hỏng giữa giờ:** tắt hẳn máy chính, mở trang quản lý trên máy dự phòng, bấm **Tiếp quản**. Máy học sinh tự chuyển sang và gửi lại toàn bộ bài.

## Đo thử mạng và máy của trường

Trên máy chủ (vai trò dùng thử), mở Command Prompt trong thư mục chương trình:

    KhaoThi.exe gia-lap -may-chu http://localhost -mat-khau MATKHAU -so 1000

Muốn đo cả mạng thật thì chạy từ một máy khác, trong lúc máy chủ đang mở một ca thi thử:

    KhaoThi.exe gia-lap -may-chu https://192.168.1.10 -mat-khau MATKHAU -ma-mo-de "0000 0000 0000 0000 0000"

Nếu trang quản lý hiện cổng khác (ví dụ `:8080`), thêm cổng đó vào địa chỉ. Lệnh này bắt đầu ca thi đang mở, nên **chỉ chạy với ca thi thử**.

## Dữ liệu nằm ở đâu

Thư mục `KhaoThi-DuLieu` cạnh file chương trình. Sao lưu thì tắt chương trình rồi chép cả thư mục.

| File | Nội dung |
|---|---|
| `ca/*.db` | Mỗi ca thi một file SQLite: bài làm, nhật ký, điểm |
| `trung-tam.db` | Đề, **đáp án chưa mã hóa**, danh sách, kết quả. Chỉ có trên máy trung tâm |
| `cau-hinh.json`, `chung-chi.pem` | Mật khẩu đã băm, khóa của máy chủ. Không gửi cho ai |

Máy trung tâm giữ đề và đáp án ở dạng đọc được, nên cần đặt mật khẩu Windows và bật mã hóa ổ đĩa (BitLocker).

## Đã kiểm tra và chưa kiểm tra

Đã chạy ngày 22/12/2026, máy chủ và thí sinh giả lập chung một máy 2 nhân:

- Một ca trọn vòng bằng trình duyệt thật, từ Excel đến bảng điểm.
- 1.000 thí sinh giả lập: không lượt lỗi, 99% lượt lưu xong trong khoảng 0,1 giây.
- Tắt ngang máy chủ 10 lần khi 1.000 em đang gửi: 5.527 câu đã báo lưu còn đủ 5.527.
- Máy chính chết hẳn, máy dự phòng tiếp quản: máy học sinh tự chuyển sang sau vài giây, đủ bài.
- Bản Windows chạy thử bằng Wine, **chưa chạy trên máy Windows thật**.

Còn phải làm tại trường trước kỳ thi chính thức:

- Chạy `KhaoThi.exe` và file `cai-may-thi.bat` trên Windows thật.
- Đo mạng phòng máy bằng lệnh `gia-lap`.
- Rút điện máy chủ thật giữa giờ thi thử.
- Thi thử với học sinh thật tại một phòng máy.

## Giới hạn

- Không có câu tự luận, thi ở nhà, giám sát bằng camera.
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
| `maychu` | Máy chủ web, tài khoản, máy dự phòng |
| `web` | Giao diện |
| `gialap` | Thí sinh giả lập |

Thư viện dùng kèm: go-sqlite3 (ncruces), excelize, golang.org/x, KaTeX, noble-ciphers; phông Be Vietnam Pro và Source Serif 4. Giấy phép của phần giao diện nằm trong `web/tinh`.
