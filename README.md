# Khảo thí

Phần mềm thi trên máy tính cho nhiều trường dùng chung. Một máy tính làm máy chủ; học sinh, giáo viên và quản trị đều vào bằng trình duyệt. **Máy học sinh không phải cài gì.** Dữ liệu nằm ngay trên máy chủ đó, nên không phải thuê máy chủ hay mua cơ sở dữ liệu.

## Ai làm gì

| Vai | Vào bằng | Làm được |
|---|---|---|
| **Học sinh** | Số báo danh và mã kỳ thi do giáo viên cấp | Làm bài và nộp bài |
| **Giáo viên** | Tài khoản do trường duyệt | Soạn đề, mở ca thi khi được phép, theo dõi, chấm, tổng hợp điểm ca của mình |
| **Quản trị trường** | Tài khoản khi đăng ký trường | Duyệt giáo viên, cho phép từng ca thi được mở, xem mọi ca và tổng hợp điểm của trường mình |
| **Quản trị hệ thống** | Tài khoản tạo khi thiết lập máy chủ | Duyệt và khóa trường, đặt hạn mức, ra đề chung cho nhiều trường, theo dõi tất cả, xem nhật ký |

Mỗi trường là một khu riêng: trường này không thấy giáo viên, đề, bài làm hay điểm của trường kia.

## Trang chủ

Mở https://thiebithocsovn.github.io/khaothiquocgia/ để đăng nhập hoặc đăng ký giáo viên. Học sinh chọn **Học sinh vào thi**. Liên kết có mã kỳ thi vẫn mở thẳng trang học sinh.

| | Trên GitHub | Trên máy chủ của trường |
|---|---|---|
| **Học sinh** | https://thiebithocsovn.github.io/khaothiquocgia/hoc-sinh/ | `192.168.1.10/hoc-sinh` |
| **Giáo viên** | https://thiebithocsovn.github.io/khaothiquocgia/giao-vien/ | `https://192.168.1.10/giao-vien` |

**Học sinh** nhập số báo danh và mã kỳ thi gồm 6 chữ số (mã ca thi). Các ca đã mở từ phiên bản cũ hoặc máy chủ trước 3.2 có thể yêu cầu thêm lớp. Khi giáo viên bật mã riêng, mỗi em cần nhập thêm mã trên phiếu dự thi. Lớp vẫn có trong danh sách và bảng điểm.

**Web học sinh.** Trang trên GitHub chỉ chứa giao diện. Đề và bài làm đi thẳng giữa trình duyệt của học sinh và máy chủ thi, vì vậy **lúc thi phải có máy chủ đang bật `KhaoThi.exe`**. Trang tìm máy chủ theo một trong hai cách:

- **Link của từng ca thi:** ở trang ca thi, bấm **Chép link** rồi gửi cho học sinh. Link tự mang địa chỉ máy chủ và mã ca, dùng được ngay.
- **Link chung:** ghi địa chỉ Internet cố định của máy chủ vào file `trang/may-chu.json` của kho này. Khoảng 3 phút sau, học sinh chỉ cần mở link chung và nhập mã ca.

Học sinh ngồi trong trường thì link chuyển các em sang địa chỉ nội bộ của máy chủ, không cần thêm gì. Học sinh ở trường khác hoặc ở nhà thì máy chủ phải có địa chỉ Internet, xem phần dưới.

**Web giáo viên.** Trang trên GitHub là cửa vào: nhập địa chỉ máy chủ, chọn ghi nhớ địa chỉ nếu cần, rồi chuyển sang máy chủ để đăng nhập hoặc đăng ký. Chọn **dùng máy này** khi đã mở KhaoThi.exe trên cùng máy. Mật khẩu chỉ gõ ở máy chủ, không gõ trên trang GitHub. Trang này cũng có nút tải phần mềm máy chủ và bản dùng thử.

**Bản dùng thử** chạy ngay trong trình duyệt, cũng tách hai trang: `phan-mem/giao-vien.html` và `phan-mem/hoc-sinh.html`. Mở ở hai thẻ của cùng một trình duyệt thì hai bên nối vào một ca thi. Có sẵn hai trường mẫu và tài khoản cho cả ba cấp. Bản này để tập dùng: máy khác không vào chung được, dữ liệu chỉ nằm trong trình duyệt đó.

## Cài máy chủ

1. Tải [KhaoThi-Windows.zip](https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi-Windows.zip), giải nén vào một thư mục riêng rồi bấm đúp `KhaoThi.exe`. Windows có thể cảnh báo vì chương trình chưa có chữ ký số: chọn **More info**, rồi **Run anyway**. Khi tường lửa hỏi, cho phép cả mạng riêng lẫn mạng công cộng.
2. Trình duyệt tự mở trang thiết lập. Chọn **Máy chủ chung cho nhiều trường** (hoặc **Máy chủ của một trường**) và tạo tài khoản quản trị đầu tiên.
3. Mục **Máy chủ** ghi địa chỉ trong trường, ví dụ `192.168.1.10`. Học sinh gõ địa chỉ đó hoặc mở link là vào thi được.
4. Giáo viên làm việc ở máy khác thì mở `https://192.168.1.10/giao-vien`. Lần đầu trình duyệt cảnh báo vì chứng chỉ do máy chủ tự cấp; chạy file `cai-may-thi.bat` một lần trên máy giáo viên là hết. Vào qua địa chỉ Internet thì không có cảnh báo này.

Giữ cửa sổ đen của chương trình luôn mở. Đóng cửa sổ là tắt máy chủ.

## Cho các trường vào: đăng ký và cấp quyền

1. **Trường:** quản trị hệ thống bấm *Các trường, Thêm trường* rồi gửi tài khoản cho người phụ trách. Hoặc trường tự bấm *Đăng ký trường* ở trang đăng nhập của web giáo viên và chờ duyệt ở mục *Chờ duyệt*.
2. **Giáo viên:** đăng ký tài khoản, chọn trường của mình, quản trị trường duyệt. Trường đông thì quản trị trường tạo **mã đăng ký** ở mục *Giáo viên*; ai đăng ký kèm mã sẽ dùng được ngay.
3. **Ca thi:** trường mới mặc định bắt giáo viên xin duyệt. Giáo viên trộn đề xong thì bấm *Gửi duyệt*; quản trị trường xem đề, danh sách rồi *Cho phép mở* hoặc *Trả lại* kèm lý do. Đã duyệt mà sửa đề thì phải duyệt lại. Giáo viên tin cậy có thể được cấp quyền tự mở ca.
4. **Hạn mức:** quản trị hệ thống đặt số em thi cùng lúc nhiều nhất cho từng trường.

## Một đề cho nhiều trường

Quản trị hệ thống tạo ca thi, nhập danh sách học sinh có cột **Mã trường** (mã ở mục *Các trường*), trộn đề rồi mở ca. Mỗi trường nhận một ca riêng: cùng đề, khác mã vào thi. Trường trông coi học sinh của mình, giao ca cho giáo viên phụ trách, và không xem được đề hay đáp án. Nơi ra đề bắt đầu cho mọi trường cùng lúc, hoặc cấp quyền cho trường tự bắt đầu. Chấm xong thì điểm các trường gộp về một bảng.

## Địa chỉ Internet cho học sinh ở xa

Máy chủ nằm sau bộ phát mạng của trường nên Internet không vào thẳng được. Cần một đường hầm chạy trên chính máy chủ; đường hầm lo luôn phần mã hóa. Chọn một trong ba:

**Thử nhanh, miễn phí, không cần tài khoản.** Tải `cloudflared-windows-amd64.exe` tại https://github.com/cloudflare/cloudflared/releases/latest, để cạnh `KhaoThi.exe`, vào mục **Máy chủ** bấm *Lấy địa chỉ tạm để thử*. Cloudflare ghi rõ loại này chỉ để thử: nhiều nhất 200 yêu cầu cùng lúc, không cam kết hoạt động liên tục, địa chỉ đổi mỗi lần bật. Đừng dùng cho kỳ thi thật.

**Địa chỉ cố định bằng Tailscale Funnel, không cần mua tên miền.** Cài Tailscale lên máy chủ và đăng nhập, mở Command Prompt, gõ:

    tailscale funnel --bg 80

Lần đầu lệnh đưa một đường dẫn để bạn bật Funnel. Xong thì nó in địa chỉ dạng `https://ten-may.ten-mang.ts.net`. Gói miễn phí của Tailscale dành cho dùng cá nhân, không thương mại, và có giới hạn băng thông không công bố con số, nên phải thi thử đủ số em trước.

**Địa chỉ cố định bằng Cloudflare Tunnel, nên dùng khi thi nhiều trường.** Đường hầm miễn phí nhưng cần một tên miền riêng quản lý ở Cloudflare (tên miền phải mua hằng năm). Làm theo https://developers.cloudflare.com/tunnel/setup, phần Service URL ghi `http://localhost:80`.

Có địa chỉ cố định rồi thì vào mục **Máy chủ**, bấm *Khai địa chỉ cố định*, dán tên miền vào. Trang đó chỉ luôn cách ghi vào `may-chu.json` để dùng link chung. Nếu chương trình báo dùng cổng 8080 thay vì 80 thì thay số 80 ở trên bằng 8080.

## Giáo viên tổ chức một ca thi

1. Đăng nhập, vào **Ca thi**, bấm **Tạo ca thi**. Muốn xem trước cả quy trình thì bấm **Tạo ca thi thử**.
2. **Câu hỏi:** tải file Excel mẫu, điền vào rồi nhập lên. Soát lại đề và đáp án.
3. **Học sinh:** nhập danh sách từ Excel. Cần có số báo danh, họ tên và lớp.
4. **Trộn đề**, gửi duyệt nếu trường yêu cầu, rồi bấm **Mở ca thi** để lấy mã 6 chữ số. Bấm **Chép link** gửi cho học sinh, hoặc **Chiếu lên màn hình** cho cả lớp thấy địa chỉ và mã.
5. Khi các em đã vào, bấm **Bắt đầu tính giờ**. Mọi máy đếm ngược 10 giây rồi cùng vào đề.
6. **Giám sát phòng thi** để xem từng em, cộng giờ, cho đổi máy. Nhờ đồng nghiệp coi một phòng thì đưa mã ca thi và mã phòng; người đó đăng nhập tài khoản của mình rồi vào **Coi thi hộ**.
7. Hết giờ: **Kết thúc ca thi**, **Chấm bài**, rồi tải bảng điểm Excel.
8. Trông nhiều ca cùng lúc thì mở **Theo dõi**. Thi xong nhiều môn thì mở **Tổng hợp điểm**, chọn các ca để gộp điểm từng em và trung bình từng lớp vào một bảng.

**Học sinh ngồi nhầm hoặc mượn số báo danh:** những em khác có thể biết số báo danh và mã kỳ thi. Vì vậy khi một em đang ngồi thi, máy khác nhập cùng số báo danh sẽ bị giữ lại chờ giám thị cho phép, và giám thị luôn thấy tên từng em đang ở máy nào. Kỳ thi quan trọng thì bật thêm **Đòi mã riêng của từng em**, in trên phiếu dự thi.

## Kiến trúc

| Phần | Cách làm |
|---|---|
| Máy chủ | Một file chạy duy nhất, viết bằng Go, chạy trên một máy tính Windows |
| Trang học sinh | Nằm trên GitHub Pages, gọi thẳng tới máy chủ thi; hoặc mở ngay từ máy chủ trong mạng của trường |
| Phân quyền | Ba cấp: hệ thống, trường, giáo viên. Mọi yêu cầu đều kiểm quyền ở máy chủ; khóa một trường là mọi tài khoản của trường đó ra khỏi hệ thống ngay |
| Dữ liệu | SQLite nằm trong chương trình. Mỗi ca thi một file riêng, nên các ca không ảnh hưởng nhau. Ca đã chấm lâu rồi được cất khỏi bộ nhớ, có người xem thì mở lại |
| Lưu bài | Máy học sinh giữ một bản, máy chủ giữ một bản. Máy chủ gom các câu đến trong 0,1 giây, ghi hẳn xuống đĩa rồi mới báo “Đã lưu” |
| Chịu tải | Câu vừa làm gửi sau khoảng 3 giây; nhịp báo có mặt tự giãn từ 5 đến 15 giây khi đông em; đề tải trước giờ thi ở dạng khóa; giao diện nén sẵn |
| Sự cố | Chương trình tự bật lại khi dừng đột ngột. Máy dự phòng chép liên tục và thay được máy chính giữa giờ |
| Bảo mật | Trang giáo viên và mọi đường Internet đều mã hóa; đề khóa AES-256 cho đến lúc bắt đầu; mật khẩu băm Argon2id; chặn dò mật khẩu và dò mã; nhật ký quản trị và nhật ký ca thi chỉ thêm, không sửa |

**Máy dự phòng:** cài chương trình lên máy thứ hai, chọn vai trò *Máy dự phòng của trường*, nhập mã ghép lấy ở mục **Máy chủ** trên máy chính. Khi máy chính hỏng giữa giờ: tắt hẳn máy chính, đăng nhập quản trị trên máy dự phòng, bấm **Tiếp quản**. Máy học sinh tự chuyển sang và gửi lại toàn bộ bài.

**Mã hóa trong mạng của trường:** để máy học sinh không phải cài gì, trang làm bài trong mạng nội bộ mặc định đi bằng http, không mã hóa. Đề vẫn khóa đến giờ thi và không có mật khẩu nào đi qua đó, nhưng người có kỹ thuật ngồi trong cùng mạng có thể xem hoặc sửa bài đang gửi. Kỳ thi quan trọng thì cho học sinh vào bằng địa chỉ Internet (luôn mã hóa), hoặc bật *Bắt máy học sinh cài chứng chỉ* ở mục Máy chủ.

**Các trường không chung máy chủ:** một máy giữ vai trò *Trung tâm khảo thí* soạn đề và gửi gói đề (`.goide`) đã khóa cho từng trường; máy của trường chọn vai trò *nhận đề từ trung tâm*. Mã nạp gói gửi bằng đường khác với file, mã mở đề chỉ đọc đúng giờ thi, mã mở đáp án chỉ cấp sau ca thi. Trường gửi lại file `.ketqua` để trung tâm gộp điểm.

## Đo thử mạng và máy của trường

Trên máy chủ, mở Command Prompt trong thư mục chương trình. Lệnh sau tự tạo ca thi thử và cho 3.000 em giả lập thi trong 20 ca cùng lúc:

    KhaoThi.exe gia-lap -may-chu http://localhost -mat-khau MATKHAU -so 3000 -so-ca 20

`MATKHAU` là mật khẩu của tài khoản `quantri`; tên đăng nhập khác thì thêm `-tai-khoan TEN`. Máy chủ chung nhiều trường thì phải có ít nhất một trường trước. Muốn đo cả mạng thật thì chạy lệnh này từ một máy khác, đổi địa chỉ thành địa chỉ của máy chủ. Đo xong thì xóa các ca thi thử.

## Dữ liệu nằm ở đâu

Thư mục `KhaoThi-DuLieu` cạnh file chương trình. Sao lưu thì tắt chương trình rồi chép cả thư mục.

| File | Nội dung |
|---|---|
| `ca/*.db` | Mỗi ca thi một file: bài làm, nhật ký, điểm |
| `trung-tam.db` | Đề, **đáp án chưa mã hóa**, danh sách, kết quả |
| `nhat-ky-quan-tri.jsonl` | Ai đã duyệt, cấp quyền, mở ca, chấm bài, lúc nào |
| `cau-hinh.json`, `chung-chi.pem` | Trường, tài khoản, mật khẩu đã băm, mã mở của các ca, khóa của máy chủ. Không gửi cho ai |

Máy chủ giữ đề và đáp án ở dạng đọc được, nên cần đặt mật khẩu Windows và bật mã hóa ổ đĩa (BitLocker).

## Đã kiểm tra và chưa kiểm tra

Đã chạy ngày 23/12/2026, máy chủ và học sinh giả lập chung một máy 2 nhân:

- Trọn vòng bằng trình duyệt thật với ba trường: đăng ký trường, duyệt, đăng ký giáo viên, xin và cấp quyền mở ca, đề chung, theo dõi, chấm, tổng hợp điểm, khóa trường.
- Học sinh vào bằng trang GitHub, máy chủ nằm sau một đường hầm **giả lập**: làm trọn bài, đứt mạng giữa giờ rồi nối lại, máy chủ đổi địa chỉ giữa giờ; không mất câu nào.
- 5.000 em trong 50 ca cùng lúc trong mạng nội bộ, và 3.000 em trong 30 ca qua đường hầm giả lập: không lượt lỗi, 99% lượt lưu xong trong khoảng 0,1 giây.
- Tắt ngang máy chủ giữa giờ, máy dự phòng tiếp quản: đủ bài, chấm được trên máy đó.
- Nâng cấp từ dữ liệu của bản 1 và bản 2.

Chưa kiểm tra, phải làm trước kỳ thi chính thức:

- **Đường hầm Internet thật** (Tailscale, Cloudflare) với đủ số em. Tốc độ và giới hạn của các dịch vụ này không nằm trong tay phần mềm.
- Chạy `KhaoThi.exe` trên máy Windows thật, mạng và Wi-Fi của trường, điện thoại thật.
- Rút điện máy chủ thật giữa giờ thi thử, và thi thử với học sinh thật tại một phòng máy.

## Giới hạn

- Thi qua Internet phụ thuộc vào mạng của máy chủ và của đường hầm; mất mạng giữa giờ thì em vẫn làm tiếp được và bài tự gửi khi có mạng lại. Máy dự phòng chỉ thay được cho học sinh trong mạng của trường.
- Không có câu tự luận và giám sát bằng camera. Thi ở nhà thì không có gì ngăn được em xem tài liệu.
- Trình duyệt không khóa được máy tính. Rời màn hình thi thì giám thị được báo, nhưng vẫn cần giám thị trong phòng.
- Đề nhập từ Excel. Đề Word phải chuyển sang file Excel mẫu.

## Biên dịch từ mã nguồn

Bản Windows đăng ở mục [Releases](https://github.com/thiebithocsovn/khaothiquocgia/releases). Tăng `phienBan` trong `main.go` rồi đẩy lên `main` là GitHub tự kiểm tra, đóng gói và đăng bản mới. Đóng gói tại máy: `sh phat-hanh/dong-goi.sh <thư mục>`.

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
| `maychu` | Máy chủ web: trường và phân quyền, ca thi, tổng hợp, đường Internet, máy dự phòng |
| `web` | Giao diện. Khung đăng nhập chung ở `cong`. Học sinh làm bài ở `thi`, giáo viên làm việc ở `giao-vien` |
| `trang` | Trang chủ và hai lối vào `hoc-sinh` và `giao-vien`. Địa chỉ máy chủ ở `may-chu.json` |
| `banweb`, `trang/phan-mem` | Bản dùng thử chạy trong trình duyệt |
| `gialap` | Thí sinh giả lập |

Trang học sinh trên GitHub luôn là bản mới nhất, còn máy chủ của các trường có thể chạy bản cũ hơn: các đường dẫn `/api/ts/*` và `/api/trang-chu` phải giữ tương thích. Máy chính và máy dự phòng phải cùng phiên bản.

Thư viện dùng kèm: go-sqlite3 (ncruces), excelize, golang.org/x, KaTeX, noble-ciphers; phông Be Vietnam Pro và Source Serif 4. Giấy phép của phần giao diện nằm trong `web/tinh`.
