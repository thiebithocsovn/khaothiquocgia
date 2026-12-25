# Khảo Thí Số EDU

**Bản 3.21.0.** Máy giáo viên chạy KhaoThi.exe là máy chủ. Đề, danh sách, bài làm và điểm nằm trong SQLite trên máy đó; tệp thực hành học sinh nộp nằm ngay cạnh. Không cần cài thêm hệ quản trị cơ sở dữ liệu hay mua dịch vụ lưu trữ. Máy học sinh dùng trình duyệt. Khi dùng đường dẫn nội bộ, cả kỳ thi có thể chạy trong mạng trường không có Internet.

## Bắt đầu trên máy giáo viên

1. **Máy mới:** tải bộ cài [KhaoThi-Setup.exe](https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi-Setup.exe), mở ra rồi bấm **Tiếp theo**, **Cài đặt**, **Hoàn tất**. Không muốn cài thì tải [KhaoThi.exe](https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi.exe) rồi mở lên chạy ngay. Muốn giữ dữ liệu ngay cạnh chương trình thì dùng bản [KhaoThi-Windows.zip](https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi-Windows.zip), giải nén vào một thư mục riêng.
   **Nâng cấp máy đang dùng:** số bản đang chạy hiện ở góc dưới bên trái trang giáo viên. Đóng chương trình, sao lưu **cả thư mục dữ liệu** `KhaoThi-DuLieu`. Đang dùng bản đã cài, hoặc `KhaoThi.exe` tải thẳng từ bản 3.5 trở lên, thì chạy bộ cài mới đè lên, dữ liệu cũ hiện lại ngay. Đang dùng bản giải nén thì chép `KhaoThi.exe` mới **đè lên file cũ, đúng thư mục cũ**. Lỡ mở file mới ở thư mục khác, hoặc đổi sang máy khác, thì bấm **Dùng tiếp** ở trang đầu tiên để lấy lại dữ liệu cũ, xem mục *Chuyển dữ liệu cũ sang* bên dưới. Dùng cùng phiên bản cho máy dự phòng.
2. Trước buổi diễn tập, bấm đúp **Thu-tai-3000.cmd** (có trong bản .zip) khi máy đang rảnh. Chương trình tạo một kỳ thi tạm, mô phỏng 3.000 học sinh, đóng và mở lại cơ sở dữ liệu, kiểm tra từng câu rồi dọn dữ liệu tạm. Bước này chưa đo Wi-Fi hay máy học sinh.
3. Mở **Khảo Thí Số EDU**. Lần đầu, ở khung **Đăng ký máy này**, khai tên trường và tài khoản của bạn, bấm **Gửi yêu cầu kết nối**, rồi chờ quản trị hệ thống duyệt qua mạng. Không muốn nối hệ thống, hoặc máy không có Internet, thì mở dòng *Kiểu máy* và chọn **Máy chủ riêng**: tự tạo tài khoản quản trị và dùng được ngay. Đăng nhập trên chính máy này để đề và bài được lưu ở đây. Nếu đăng nhập từ xa vào máy chủ khác, dữ liệu nằm trên máy chủ đó.
4. Vào **Kỳ thi**, chọn **Tạo kỳ thi thử** để tập với 30 học sinh mẫu hoặc **Tạo kỳ thi** để mở trang soạn. Trộn đề và mở kỳ thi. Bấm **Chép link nội bộ** và gửi cho học sinh cùng mạng. Đường dẫn này vào thẳng máy giáo viên. Có thể dùng biểu tượng **Cong-hoc-sinh.url** nếu đã chép sang máy học sinh.
5. Chờ các máy tải đề, kiểm tra **Chờ tải đề** và **Mất kết nối** rồi đối chiếu số em có mặt với **Đã tải đề**. Bấm vào một chỉ số để xem danh sách tương ứng. Số đã tải do trình duyệt báo về, có thể chậm vài giây. Cổng học sinh phiên bản cũ có thể chưa gửi thông tin này.
6. Bấm **Mở đề cho học sinh làm**. Nút **Làm bài** trên máy học sinh sáng lên, giờ của mỗi em tính từ lúc em bấm. Giám thị có thể tìm tên không dấu, số báo danh, lớp hoặc phòng. Mỗi trang hiện tối đa 48 em. Các số đếm vẫn tính cho cả phạm vi được coi. Lệnh cho cả phòng áp dụng cả những học sinh ngoài trang đang xem.
7. Hết giờ thì máy chủ tự thu bài, kết thúc kỳ thi và chấm điểm. Xem các bài đến muộn, chấm phần tự luận, thực hành nếu có, rồi in biên bản, tải bảng điểm Excel và sao lưu dữ liệu. Trong **Kỳ thi**, mục **Lưu trên máy này** cho quản trị tại máy chủ biết chính xác thư mục đang dùng.

## Soạn kỳ thi trên một trang

Bấm **Tạo kỳ thi** là mở thẳng trang soạn. Mỗi trường tự lưu khi gõ xong, không có nút Lưu.

| Khung | Việc |
|---|---|
| **Kiểm tra trước khi mở kỳ thi** | Việc ghi *Cần làm* thì phải làm xong mới mở được kỳ thi. Việc ghi *Lưu ý* thì được hỏi lại lúc mở. Bấm vào dòng để đến chỗ cần điền |
| **Giao diện và cấu trúc đề** | *Kiểm tra tại trường*: mỗi lúc một câu, đi lại tự do. *Cả đề trên một trang*: giao diện của các bản trước. Đề có câu thực hành thì chọn thêm cách làm phần thực hành |
| **Thông tin chung** | Tên, thời gian, môn, số mã đề, cách tính giờ làm bài |
| **Biên bản làm bài** | Mẫu số 01, khổ A4, tối đa 2 trang kể cả phần ký: thông tin học sinh, bảng trả lời và đáp án, bài tự luận, thực hành, điểm, chữ ký |
| **Danh sách câu hỏi** | Nhiều lựa chọn, đúng/sai, trả lời ngắn, ghép nối, tự luận, thực hành nộp tệp |

**Dán câu hỏi:** bấm **Nhập từ Word/Excel**, chọn loại câu để xem mẫu, rồi dán câu hỏi chép từ Word, Excel hay gõ tay vào khung. Bấm **Đọc câu hỏi** để xem trước; câu nào thiếu thì báo đỏ. Ở phần xem trước, đặt điểm chung cho mọi câu hoặc cho từng loại câu bằng ô **Điểm mỗi câu**, và sửa điểm riêng ở góc phải từng câu. Chọn cả file Word hay Excel cũng có bước xem trước này. Dán nhiều câu, nhiều loại cùng lúc đều được. Mẫu của câu thực hành:

```
Câu 1 [TH]: Soạn thông báo Hội khỏe Phù Đổng bằng Word.
a) Gõ nội dung thông báo theo mẫu.
b) Định dạng tiêu đề và chèn một hình minh họa.
Nộp bài: Word (.docx)
Tiêu chí chấm:
a) Gõ đúng nội dung yêu cầu | 1
b) Căn giữa tiêu đề | 0,5
b) Có chữ in đậm | 0,5
b) Chèn được hình ảnh | 0,5
```

Dòng *Nộp bài* ghi Word, Excel, PowerPoint, PDF, Hình ảnh, Video, Scratch, Python, Liên kết, hoặc Chấm trực tiếp. Hình trong Word không chép kèm chữ được: dán riêng từng hình, hoặc nhập cả file.

**Nhập từ file Word:** mỗi câu bắt đầu bằng “Câu 1.”; phương án đúng gạch chân, tô màu, hoặc có dòng “Đáp án: B”; bảng đáp án cuối đề cũng đọc được. Công thức gõ bằng Equation của Word được giữ. Công thức MathType và hình vẽ của Word không đọc được, chương trình báo tên câu để chụp lại thành hình. Trang soạn có nút tải file mẫu.

**Điểm:** mỗi câu đặt theo bước 0,25. Kỳ thi mới quy tổng điểm về thang 10, tắt được; có thể làm tròn về số nguyên. Kỳ thi tạo từ bản trước giữ nguyên cách chấm cũ.

**Câu thực hành** gồm nội dung, các ý a, b, c, cách nhận bài và tiêu chí chấm. Có ba cách nhận bài: nộp tệp hoặc liên kết, chỉ nộp liên kết, giáo viên chấm trực tiếp tại lớp. Chọn loại tệp thì học sinh chỉ nộp được đúng loại đó. Có tiêu chí thì điểm của câu bằng tổng các tiêu chí. Học sinh không thấy tiêu chí và gợi ý đáp án.

**Nộp tệp:** mỗi câu tối đa 5 tệp, mỗi tệp tối đa 1 GB. Trang học sinh hiện phần trăm đã gửi và thời gian còn lại, có nút **Hủy**. Rớt mạng thì tệp tự gửi tiếp từ chỗ dở; lỡ tải lại trang thì chọn lại đúng tệp đó là gửi tiếp. Tệp chọn trước giờ nộp mà chưa gửi xong thì được gửi nốt trong 15 phút sau khi hết giờ. Trong lúc đó, bấm kết thúc kỳ thi thì chương trình nhắc còn em đang gửi tệp.

**Câu tự luận** chấm theo từng ý: Ý 1, Ý 2… mỗi ý có điểm riêng, điểm của câu bằng tổng các ý. Trong file Word, ghi dòng *Các ý chấm:* rồi mỗi ý một dòng, điểm đứng sau dấu |. *Hướng dẫn chấm* viết liền như “Lập hệ 1. Giải đúng 0,5.” cũng tự tách thành từng ý, nếu cộng lại khớp điểm của câu.

**Chấm tự luận, thực hành:** ở bước **Kết quả**, chọn câu rồi chọn học sinh. Bài làm mở ngay ở giữa trang, bên phải là các tiêu chí để tích; điểm tự cộng và tự lưu, sửa tay được. Xem trực tiếp được Word (.docx), Excel (.xlsx, có công thức và biểu đồ), PowerPoint (.pptx), PDF, hình, video (.mp4, .webm, .mov), âm thanh và tệp chữ, không cần Internet hay Office. Video phát ngay, không phải chờ tải hết. Word, PowerPoint trên 80 MB, Excel trên 40 MB, PDF và hình trên 150 MB thì tải về để mở. Tệp Scratch, Office kiểu cũ (.doc, .xls, .ppt) thì tải về để mở. Trang Word hiện gần giống trong Word chứ không giống từng nét; cần soi kỹ định dạng thì tải về. Câu chấm trực tiếp tại lớp thì chấm được ngay khi các em đang làm. Chưa chấm xong thì điểm ghi là tạm tính.

### Nộp trắc nghiệm xong mới làm thực hành

Đề có câu thực hành cùng các loại câu khác thì bài thi tự chia hai phần:

1. **Phần đầu** gồm trắc nghiệm, đúng/sai, trả lời ngắn, ghép nối, tự luận. Máy học sinh giữ toàn màn hình và cảnh báo khi rời màn hình. Làm xong, em bấm **Nộp trắc nghiệm** (đề có tự luận thì nút ghi *Nộp phần đầu*).
2. **Phần thực hành** mở ngay khi máy chủ đã nhận phần đầu. Phần đầu không xem lại và không sửa được nữa. Từ lúc này máy học sinh không giữ toàn màn hình và không cảnh báo rời màn hình, vì các em phải mở phần mềm khác. Bấm chuột phải trên đề vẫn bị cảnh báo; trong ô dán liên kết thì không. Làm xong, em bấm **Nộp bài**.

- Giờ làm bài tính chung cho cả hai phần. Hết giờ thì máy chủ thu cả bài, kể cả khi em còn ở phần đầu.
- Đề thực hành được khóa riêng: máy chủ chỉ gửi chìa khóa sau khi em nộp phần đầu, nên không xem trước được.
- Mất mạng đúng lúc nộp phần đầu thì bài giữ trên máy và tự gửi khi có mạng lại, lúc đó phần thực hành mới mở. Tải lại trang hay đổi máy thì em vào lại đúng phần đang làm.
- Trang giám sát có nút lọc *Đang ở phần thực hành*. Em lỡ bấm nộp thì giám thị bấm vào tên em, chọn **Cho sửa phần đầu**. Bài thực hành đã làm vẫn giữ.
- Muốn học sinh làm phần nào trước cũng được, chọn *Làm chung* ở ô **Phần thực hành** trong khung Giao diện và cấu trúc đề, trước khi mở kỳ thi. Khi đó cả bài không giữ toàn màn hình. Kỳ thi đã mở từ bản trước vẫn chạy như cũ.

### In biên bản tổng hợp kết quả kỳ thi

Kỳ thi đã chấm thì bước **Kết quả** có nút **In biên bản tổng hợp**. Trang in khổ A4 mang tên “BIÊN BẢN TỔNG HỢP KẾT QUẢ KỲ THI …”, lấy theo tên kỳ thi và sửa được ngay trên trang trước khi in. Biên bản có môn, lớp, ngày thi, số em dự thi và vắng, bảng điểm từng em, điểm trung bình, cao nhất, thấp nhất, số em theo mức điểm và chỗ ký của giám thị, người lập biên bản, thủ trưởng đơn vị.

- Một đề gán cho nhiều lớp: in chung một bản, mỗi lớp một bản, hoặc chỉ một lớp.
- Thi chung nhiều trường: mỗi trường một biên bản.
- Muốn điểm nhiều môn vào một biên bản: vào **Tổng hợp điểm**, chọn các kỳ thi, bấm *Tổng hợp* rồi **In biên bản tổng hợp**.
- Còn bài tự luận hay thực hành chưa chấm thì biên bản ghi rõ là điểm tạm tính.

### In biên bản làm bài của từng học sinh

Mỗi em một biên bản theo Mẫu số 01: thông tin học sinh, giờ bắt đầu và kết thúc, bảng trả lời kèm đáp án đúng và kết quả từng câu, bài tự luận và thực hành kèm hướng dẫn chấm, ô điểm và nhận xét của giáo viên, tổng điểm, chỗ ký của học sinh và giáo viên. Biên bản luôn nằm trong hai trang A4 kể cả phần ký. Bài dài thì chương trình lần lượt bớt cỡ chữ (không nhỏ hơn 11 với đề thông thường), rút câu hỏi và hướng dẫn chấm, rồi mới rút bài làm; chỗ bị rút có dấu […]. Bảng trả lời, điểm và phần ký không bao giờ bị cắt.

Mã đối chiếu ở cuối biên bản tính từ bài làm và điểm chấm. In lại mà ra mã khác thì bài hoặc điểm trên máy chủ đã đổi so với tờ cũ.

1. Ở bước **Tổ chức thi**, bấm **Tải lệnh in thẳng** trên máy nối máy in rồi chạy `Tram-in.cmd`. Đăng nhập một lần trong cửa sổ vừa mở. Biên bản in ra máy in mặc định, không hỏi từng tờ.
2. Để cửa sổ đó mở suốt kỳ thi. Em nào nộp thì biên bản của em được in, theo thứ tự nộp. Bật hai trạm cũng không in trùng.
3. In lại ở bước **Kết quả**, từng em hoặc mọi em một lượt. Biên bản có câu tự luận in lúc nộp để trống ô điểm; chấm xong thì in lại để có điểm.

Để in kết quả ngay lúc nộp, máy chủ mở đáp án trong bộ nhớ khi có bài đầu tiên cần chấm. Đáp án không bao giờ gửi xuống máy học sinh. Biên bản in kèm đáp án đúng thì em còn đang thi có thể nhìn thấy: bỏ chọn mục đó nếu cả phòng chưa nộp hết. Hướng dẫn chấm câu tự luận, thực hành thì chỉ được in sau khi kỳ thi kết thúc.

## Bộ não đề thi: từ chương trình đến câu hỏi

Mục **Bộ não đề thi** nối yêu cầu cần đạt, phân phối chương trình và câu hỏi. AI chỉ soạn câu; phần mềm tính ma trận và kiểm câu; giáo viên quyết định câu nào vào đề.

1. **Chương trình.** Tạo bản đồ cho một môn, một lớp rồi nạp file Word (.docx) hoặc Excel (.xlsx). Tốt nhất là kế hoạch dạy học của tổ (Phụ lục I, Công văn 5512) có cột “Yêu cầu cần đạt”. Phân phối chương trình không có cột đó thì chọn cùng lúc hai file: phân phối chương trình và chương trình môn học. Phần mềm cho xem trước, cấp mã cho từng yêu cầu và giữ nguyên văn. Nạp lại file thì yêu cầu cũ giữ mã và mức đã sửa.
2. **Ma trận.** Chọn bài hoặc tuần, sửa khung điểm và tỉ lệ mức độ rồi bấm **Lập ma trận**. Điểm chia theo số tiết. Đổi được yêu cầu và mức của từng câu. Tải ma trận và bản đặc tả dạng Word theo mẫu Công văn 7991.
3. **Soạn và duyệt.** Mỗi câu qua các lớp kiểm: hình thức, tính lại đáp số, trùng lặp, và một AI thứ hai giải lại mà không thấy đáp án. Câu không đạt được sửa tối đa hai lần rồi bỏ. Giáo viên bấm **Nhận**, **Sửa** hoặc **Bỏ**; chỉ câu đã nhận mới đưa vào đề được. Bỏ câu nào thì chỗ đó trống lại để soạn câu khác.
4. **Sau khi thi.** Bước *Kết quả* của kỳ thi có bảng mức đạt theo từng yêu cầu cần đạt, theo lớp, và các câu nên xem lại. Đề cũ cũng gắn được yêu cầu cần đạt để có bảng này.

**Hai cách soạn câu.** Quản trị nhập khóa Claude API ở nút **Cài đặt AI** thì phần mềm tự soạn, tắt máy giữa chừng thì lần sau soạn tiếp. Không có khóa thì chép lời nhắc sang một trợ lý AI bất kỳ rồi dán câu trả lời về; câu dán về vẫn qua các lớp kiểm bằng máy.

**Dữ liệu gửi cho AI** chỉ gồm môn, lớp, tên bài, yêu cầu cần đạt và câu hỏi. Tên, số báo danh, bài làm và điểm của học sinh không rời máy chủ. AI không chấm điểm và không xếp hạng. Khóa AI nằm trong `bo-nao.db` trên máy chủ, không gửi xuống trình duyệt và không chép sang máy dự phòng.

## Localhost và trang chủ dùng chung dữ liệu

Chỉ có một bản dữ liệu, nằm trên máy của trường. Trang chủ khaothiso.vercel.app là lối vào thứ hai: nó dẫn thẳng đến đúng kỳ thi trên máy đó, nên mở từ `http://localhost/giao-vien` hay từ trang chủ đều thấy và sửa cùng một kỳ thi. Hai cửa sổ cùng mở thì sửa ở cửa sổ này, cửa sổ kia tự cập nhật sau khoảng 3 giây. Sửa cùng một câu ở hai nơi thì chương trình hỏi giữ bản nào.

Cần làm một lần:

1. Cho máy của trường một địa chỉ Internet cố định (xem mục *Địa chỉ Internet cho học sinh ở xa*), rồi khai ở mục **Máy chủ**.
2. Nối máy với trang quản trị (xem *Quản trị trung tâm trên mạng*). Trang chủ tự biết địa chỉ của trường, giáo viên chỉ cần chọn tên trường.
3. Dùng máy chủ cùng bản với trang chủ. Trang học sinh cũ không hiện được câu ghép nối, tự luận, thực hành và các ý của câu thực hành, nên máy chủ từ chối trang cũ ở những kỳ thi có các câu này.

Máy của trường phải bật và chương trình phải mở thì trang chủ mới mở được dữ liệu của trường. Đề và danh sách học sinh đi qua Internet, có mã hóa. Mật khẩu chỉ nhập trên địa chỉ của máy trường.

## Giờ làm bài của từng em

Mặc định, **giờ của mỗi em tính từ lúc em bấm “Làm bài”**, nên em vào sau vẫn đủ thời gian.

1. Học sinh vào phòng chờ, máy tải sẵn đề còn khóa. Nút **Làm bài** chưa bấm được.
2. Giáo viên bấm **Mở đề cho học sinh làm** và chọn **Nhận học sinh vào làm đến** lúc nào. Mặc định là sau một lượt làm bài, ví dụ đề 45 phút thì nhận trong 45 phút; đặt được tới 30 ngày sau cho bài làm ở nhà.
3. Em bấm **Làm bài** thì đề mới mở và đồng hồ mới chạy. Tải lại trang, đổi máy hay bấm lại không làm giờ tính lại từ đầu.
4. Quá giờ nhận thì em chưa bấm không vào làm được nữa; em đang làm vẫn đủ giờ. Trong lúc thi, bấm **Đổi giờ** hoặc **Nhận thêm** để cho vào tiếp.

Trang giám sát ghi số phút còn lại của từng em. Em vào phòng mà không bấm “Làm bài” thì tính là vắng. Kỳ thi tự kết thúc khi em cuối cùng hết giờ và đã quá giờ nhận.

Muốn cả phòng bắt đầu và hết giờ cùng lúc như trước, chọn *Chung cả kỳ thi* ở ô **Cách tính giờ làm bài** trong khung Thông tin chung, trước khi mở kỳ thi. Kỳ thi đã mở từ bản trước vẫn chạy theo giờ chung.

## Cảnh báo gian lận, mất mạng và hết giờ

**Cảnh báo gian lận.** Trong giờ làm bài, ba việc sau làm hiện khung đỏ **CẢNH BÁO GIAN LẬN** che kín đề trên máy học sinh, kèm số lần:

| Việc | Khi nào tính |
|---|---|
| **Rời màn hình thi** | Chuyển tab, mở cửa sổ hay phần mềm khác, thu nhỏ trình duyệt. Khung ghi cả số giây đã rời |
| **Thoát toàn màn hình** | Bấm Esc hoặc F11 sau khi đã mở toàn màn hình bằng nút trong trang |
| **Bấm chuột phải** | Ở bất kỳ đâu trong trang. Nhấn giữ trên điện thoại thì không tính |

Học sinh phải bấm *Em đã hiểu, quay lại làm bài* mới làm tiếp được. Mỗi lần được ghi vào nhật ký của kỳ thi. Trang giám sát hiện số lần ở từng em và có nút lọc *Có cảnh báo gian lận*; bảng điểm và file Excel có cột cùng tên. Mất mạng thì các lần này được giữ trên máy học sinh và gửi bù, đúng giờ đã xảy ra. Trình duyệt không phân biệt được cố ý hay vô ý (ví dụ một thông báo của Windows bật lên), nên giám thị là người quyết định cách xử lý.

**Mất mạng, đăng nhập lại.** Rớt mạng thì học sinh vẫn làm tiếp, bài giữ trên máy.

- *Cùng máy, còn mở trang:* thanh vàng hiện ở đầu trang. Có mạng thì trang tự nối lại, hoặc bấm **Đăng nhập lại**. Không phải nhập lại gì.
- *Cùng máy, lỡ đóng trình duyệt hoặc máy khởi động lại:* mở lại Cổng học sinh là vào thẳng bài đang làm.
- *Phải sang máy khác:* nhập số báo danh và mã kỳ thi như lúc đầu. Khi máy cũ mất kết nối (từ 16 đến 46 giây, tùy số em) thì máy mới tự vào, bài đã gửi lên máy chủ vẫn còn. Máy cũ còn kết nối thì phải chờ giám thị cho đổi máy, để bạn khác không chiếm chỗ được.

Giờ làm bài không dừng khi mất mạng. Nhật ký ghi em mất kết nối bao lâu; giám thị cộng giờ nếu cần. Kỳ thi quan trọng thì bật **Đòi thêm mã riêng của từng em**, vì người biết số báo danh có thể vào thay đúng lúc máy của em mất mạng.

**Hết giờ.** Máy của từng em tự khóa và tự nộp bài. Em nào mất mạng, tắt máy hay đóng trang thì 1 phút sau hạn nộp, máy chủ tự thu bài theo những câu đã lưu. Khi em cuối cùng hết giờ (kể cả giờ cộng thêm) và không còn nhận em mới vào làm, máy chủ **tự kết thúc kỳ thi, chấm điểm và đưa vào bảng điểm**. Trang của giáo viên ghi sẵn kỳ thi sẽ tự kết thúc lúc nào.

- Tệp thực hành đang gửi dở được chờ tối đa 15 phút.
- Bài gửi bù sau khi hết hạn không mất: bước *Kết quả* báo số em, giáo viên bấm *Nhận vào bài* thì điểm được tính lại.
- Muốn tự bấm kết thúc và chấm thì bỏ chọn *Hết giờ thì tự kết thúc kỳ thi và chấm điểm* ở mục **Tùy chọn kỳ thi**. Kỳ thi đã kết thúc thì không cộng giờ được nữa.
- Kỳ thi cũ còn để *Đang thi* dù đã quá giờ sẽ tự kết thúc khoảng 10 phút sau khi mở bản 3.9.0 lần đầu.
- Máy chủ mất điện giữa kỳ thi thì sau khi bật lại chờ ít nhất 10 phút mới tự thu bài, để giáo viên kịp cộng giờ bù.
- Đề chung nhiều trường chỉ được chấm khi trường cuối cùng thi xong. Gói đề của trung tâm khác thì máy chủ kết thúc kỳ thi, còn chấm phải chờ mã mở đáp án.

## Tự lưu kỳ thi vào thư mục

Kỳ thi kết thúc, dù giáo viên bấm hay hết giờ máy chủ tự kết thúc, thì vài giây sau máy chủ tự lưu kỳ thi đó thành một thư mục trong thư mục dữ liệu, xếp theo năm, tháng, ngày, giờ và lớp:

```
KhaoThi-DuLieu\luu-tru\
  Năm 2026\Tháng 12\Ngày 24\
    07h30 - Lớp 6A - Kiểm tra giữa kỳ I\
      Thông tin kỳ thi.txt     tên kỳ thi, lớp, giờ bắt đầu và kết thúc, số em nộp, số em vắng
      Kết quả.xlsx             bảng điểm, bảng riêng từng lớp nếu có nhiều lớp, và bài làm từng câu
      Đáp án.xlsx              có sau khi chấm, khi đề soạn trên máy này
      Bài thực hành\           tệp học sinh nộp, mỗi em một thư mục
      ca\                      cơ sở dữ liệu của ca, để nhập lại vào chương trình
```

- Giờ và ngày là lúc kỳ thi **bắt đầu**. Một đề thi ở nhiều lớp thì kỳ thi của mỗi lớp có thư mục riêng. Hai kỳ thi trùng cả giờ, lớp và tên thì thư mục sau thêm số `(2)`. Nhiều trường dùng chung máy chủ thì có thêm một lớp thư mục theo tên trường.
- Chấm bài, chấm thêm câu tự luận hay nhận câu gửi muộn thì chính thư mục đó được cập nhật sau vài giây. Đang mở `Kết quả.xlsx` trong Excel thì Windows không cho ghi đè: trang kết quả báo rõ, đóng tệp lại là máy chủ tự ghi tiếp.
- Bước **Kết quả** hiện đường dẫn thư mục. Ngồi tại máy chủ thì có nút **Mở thư mục**.
- Xóa kỳ thi trong chương trình **không** xóa thư mục này. Muốn bỏ hẳn bài làm và điểm của học sinh thì xóa cả thư mục.
- Xem lại kỳ thi đã xóa, hoặc xem trên máy khác: vào **Máy chủ**, mục **Dữ liệu cũ**, bấm **Chọn thư mục khác** rồi chọn đúng thư mục của kỳ thi đó.
- Tệp thực hành trên 20 MB không chép thêm lần nữa mà dùng chung nội dung với bản gốc, để khỏi đầy ổ đĩa. Đừng sửa trực tiếp các tệp này; cần sửa thì chép ra chỗ khác.
- Kỳ thi xong từ bản trước chưa có thư mục. Mở kỳ thi đó ra xem thì máy chủ lưu luôn.
- Thư mục nằm cùng ổ đĩa với dữ liệu gốc nên không thay cho sao lưu. Thỉnh thoảng chép `luu-tru` sang USB hoặc ổ khác.

## Chuẩn bị cho kỳ thi đông

- Cắm nguồn, dùng ổ SSD và nối máy giáo viên bằng dây mạng. Giữ chương trình mở và tránh chế độ ngủ. Kiểm tra địa chỉ máy chủ có thể truy cập từ từng phòng. Chuẩn bị máy dự phòng, nguồn điện dự phòng và người phụ trách xử lý gián đoạn.
- Tổ chức diễn tập với đủ thiết bị, đề có dung lượng hình ảnh tương đương đề thật và nhiều phòng cùng hoạt động. Mở phòng sớm để tải trước đề còn khóa, có thể cho từng phòng vào theo đợt.
- Kiểm tra đường truyền tới máy giáo viên. Ví dụ, 3.000 máy tải mỗi máy 2 MB trong 5 phút cần trung bình 160 Mb/s chỉ cho dữ liệu đề. Phải tính thêm lưu lượng giao diện, các lần tải lại và các thiết bị dùng chung mạng. Một điểm Wi-Fi có thể nghẽn ngay cả khi máy chủ còn rảnh.
- Nên để mỗi máy học sinh kết nối trực tiếp bằng địa chỉ nội bộ riêng. Nếu cả trường đi qua một địa chỉ chung, giới hạn tra cứu có thể chặn lượt vào phòng. Mỗi phút một địa chỉ được tra cứu tối đa 300 lượt nội bộ hoặc 1.200 lượt qua Internet. Bước xác nhận có giới hạn riêng tương tự. Dùng mã riêng có thể cần hai lượt tra cứu.
- Đối chiếu số đã nộp và câu trả lời sau khi mở lại máy. Thử rớt mạng rồi kết nối lại và diễn tập chuyển máy dự phòng. Nếu còn lỗi, thiếu câu, lệch giờ hoặc nghẽn khi phát đề, khắc phục và thi thử lại trước khi dùng chính thức.
- Đề có câu nộp tệp lớn thì tính trước **chỗ trống ổ đĩa** và **thời gian gửi**. 40 em mỗi em nộp 1 GB cần 40 GB, và 40 GB nữa ở máy dự phòng. Qua dây mạng 1 Gb/s dùng chung thì lượt nộp đó mất ít nhất 6 phút, qua mạng 100 Mb/s mất khoảng 1 giờ. Học sinh ở nhà có đường gửi 10 Mb/s cần khoảng 15 phút cho một tệp 1 GB. Chương trình luôn chừa 2 GB cho bài làm và điểm; gần hết chỗ thì ngừng nhận tệp, không ảnh hưởng phần trả lời.

## Ai làm gì

| Vai | Vào bằng | Làm được |
|---|---|---|
| **Học sinh** | Số báo danh và mã kỳ thi trên phiếu dự thi | Làm bài và nộp bài |
| **Giáo viên** | Tài khoản do trường duyệt | Soạn đề, chia đề cho đồng nghiệp trong trường, mở kỳ thi khi được phép, theo dõi, chấm, tổng hợp điểm kỳ thi của mình |
| **Quản trị trường** | Tài khoản khi đăng ký trường | Thêm, duyệt, khóa giáo viên và cấp quyền, chia đề trong trường, cho phép từng kỳ thi được mở, xem mọi kỳ thi và tổng hợp điểm của trường mình |
| **Quản trị hệ thống** | Tài khoản tạo khi thiết lập máy chủ | Duyệt và khóa trường, quản trị mọi tài khoản, chia đề giữa các trường, đặt hạn mức, ra đề chung cho nhiều trường, theo dõi tất cả, xem nhật ký |

Mỗi trường là một khu riêng: trường này không thấy giáo viên, đề, bài làm hay điểm của trường kia, trừ đề được quản trị hệ thống chia sang.

## Vào thi tại trường

1. Quản trị mở **KhaoThi.exe** trên máy tổ chức thi có kết nối mạng trường. Chương trình tạo biểu tượng **Cong-hoc-sinh.url** ngay cạnh tệp chạy. Chép riêng biểu tượng này sang màn hình các máy học sinh một lần. Có thể đổi tên hiển thị thành “Cổng học sinh”. Không chép thư mục dữ liệu hoặc gói quản trị.
2. Giáo viên đăng nhập. Trên danh sách kỳ thi đã trộn đề, đủ danh sách và đã được duyệt nếu cần, bấm **Mở kỳ thi**. Máy chủ cấp một **mã kỳ thi** 6 chữ số: bấm *Chiếu lên màn hình* cho cả phòng thấy, hoặc *Chép link nội bộ* để gửi (link đã điền sẵn mã). Mã cũng in trên phiếu dự thi.
3. Học sinh mở **Cổng học sinh**, nhập số báo danh đầy đủ (gồm cả số 0 ở đầu) và mã kỳ thi. **Họ tên, lớp và kỳ thi tự hiện ngay bên dưới.** Đúng là mình thì bấm **Vào thi**; chưa khớp thì nút chưa bấm được. Giám thị đối chiếu danh sách phòng. Chỉ lúc bấm nút, học sinh mới được ghi nhận vào phòng.
4. Giáo viên bấm **Mở đề cho học sinh làm**. Học sinh bấm **Làm bài** để bắt đầu. Kỳ thi tính giờ chung thì nút của giáo viên là **Bắt đầu tính giờ**, đề tự mở sau khi đếm ngược 10 giây.

**Nếu không thấy họ tên**, kiểm tra máy thi đang cùng mạng với máy tổ chức, kỳ thi đã mở, mã kỳ thi và số báo danh đúng với danh sách. Nhiều trường thi cùng lúc dùng chung số báo danh cũng không sao, vì mã kỳ thi cho biết em thuộc kỳ thi nào. Với kỳ thi cũ có thể cần xác nhận lớp. Nếu giáo viên bật mã riêng thì phải nhập đúng mã trên phiếu mới xem được họ tên.

**Phòng máy** nên giữ cố định địa chỉ nội bộ của máy tổ chức thi. Khi đổi máy, đổi địa chỉ, đổi cổng hoặc bật yêu cầu HTTPS, mở lại chương trình và chép lại biểu tượng mới. Trước kỳ thi, mở thử trên một máy học sinh.

## Trang chủ

**[khaothiso.vercel.app](https://khaothiso.vercel.app/) là trang chủ duy nhất** cho học sinh, giáo viên và quản trị. Địa chỉ GitHub trước đây tự chuyển sang trang này và giữ nguyên phần sau của link, nên link đã gửi vẫn dùng được. Em đang làm bài dở ở địa chỉ cũ thì làm tiếp tại đó. Máy chủ của trường cần bản 3.9.1 trở lên.

**Đăng ký trên trang chủ.** Ở *Đăng nhập giáo viên*, bấm **Đăng ký**: giáo viên chọn trường của mình, hoặc đăng ký trường mới. Đơn không có mật khẩu. Đơn hiện ngay ở trang quản trị, mục **Đơn đăng ký**; duyệt xong thì máy chủ tạo tài khoản với mật khẩu tạm để gửi cho người đăng ký.

Đăng nhập giáo viên trên trang chủ: chọn trường, trang dẫn sang máy chủ của trường đó, mật khẩu nhập trực tiếp trên máy chủ. Trường chưa có địa chỉ Internet thì mở Khảo Thí Số EDU ngay trên máy tổ chức thi. Giữ máy chủ hoạt động suốt kỳ thi.

**Bảo vệ thông tin học sinh.** Người biết cả mã kỳ thi lẫn số báo danh trong kỳ thi đang mở có thể thấy họ tên, lớp và xin vào phòng. Thiếu mã kỳ thi thì máy chủ không trả lời gì về học sinh. Nếu mở cổng ra Internet hoặc thi quan trọng, hãy bật mã riêng và dùng HTTPS. Cổng học sinh không trả danh sách toàn lớp, và chặn khi có máy gõ thử mã liên tục.

## Cài máy chủ

1. Trên một máy Windows 10 trở lên, tải [KhaoThi-Setup.exe](https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi-Setup.exe) rồi mở file đó. Bấm **Tiếp theo**, **Cài đặt**, **Hoàn tất**. Chương trình nằm ở menu Start và trên màn hình chính, không cần quyền quản trị để cài. Tải [KhaoThi.exe](https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi.exe) nếu muốn mở lên chạy ngay, không cài.
   - Windows có thể báo “Windows protected your PC” vì chương trình chưa có chữ ký số: bấm **More info**, rồi **Run anyway**. Chỉ dùng file tải từ kho này.
   - Ở bước cuối, để nguyên ô **Cho máy học sinh kết nối vào** và bấm **Yes** khi Windows hỏi. Tường lửa hỏi thì bấm **Allow access** (Cho phép). Thiếu bước này máy học sinh không vào được.
   - Gỡ cài đặt ở mục **Apps** của Windows. Đề, bài làm và điểm vẫn được giữ lại trên máy.
2. **Địa chỉ máy chủ hiện ngay** trên trang vừa mở và trong cửa sổ chương trình, ví dụ `192.168.1.10`. Đó là địa chỉ học sinh gõ vào trình duyệt. Lần đầu, đăng ký máy ở khung bên cạnh rồi chờ quản trị hệ thống duyệt; máy không nối hệ thống thì đổi ở dòng *Kiểu máy*.
   - Mở địa chỉ đó trên một máy học sinh. Vào được thì trang máy chủ báo “Máy khác đã vào được”. Không vào được thì bấm *Cho phép qua tường lửa*.
   - Lần sau mở lại chương trình, hoặc lỡ mở hai lần, trang địa chỉ này lại hiện ra.
3. Đặt biểu tượng **Cong-hoc-sinh.url** lên màn hình các máy phòng thi như hướng dẫn ở trên.
4. Giáo viên làm việc ở máy khác thì mở `https://192.168.1.10/giao-vien`. Lần đầu trình duyệt cảnh báo vì chứng chỉ do máy chủ tự cấp; chạy file `cai-may-thi.bat` một lần trên máy giáo viên là hết. Vào qua địa chỉ Internet thì không có cảnh báo này.

Giữ cửa sổ đen của chương trình luôn mở. Đóng cửa sổ là tắt máy chủ.

## Cho các trường vào: đăng ký và cấp quyền

1. **Trường:** quản trị hệ thống bấm *Các trường, Thêm trường* rồi gửi tài khoản cho người phụ trách. Hoặc trường tự bấm *Đăng ký trường* ở trang đăng nhập của web giáo viên và chờ duyệt ở mục *Chờ duyệt*.
2. **Giáo viên:** đăng ký tài khoản, chọn trường của mình, quản trị trường duyệt. Trường đông thì quản trị trường tạo **mã đăng ký** ở mục *Giáo viên*; ai đăng ký kèm mã sẽ dùng được ngay.
3. **Kỳ thi:** trường mới mặc định bắt giáo viên xin duyệt. Giáo viên trộn đề xong thì bấm *Gửi duyệt*; quản trị trường xem đề, danh sách rồi *Cho phép mở* hoặc *Trả lại* kèm lý do. Đã duyệt mà sửa đề thì phải duyệt lại. Giáo viên tin cậy có thể được cấp quyền tự mở kỳ thi.
4. **Hạn mức:** quản trị hệ thống đặt số em thi cùng lúc nhiều nhất cho từng trường.

## Mục Giáo viên

Mục **Giáo viên** có các thẻ số liệu, phần chọn theo tỉnh và trường, và bảng danh sách. Tìm không cần gõ dấu; lọc theo tỉnh, trường, cấp học, quyền, trạng thái; bấm tên cột để sắp xếp. Quản trị trường chỉ thấy giáo viên trường mình.

| Việc | Cách làm |
|---|---|
| **Thêm giáo viên** | Bấm *Thêm giáo viên*. Chương trình tạo mật khẩu tạm để bạn gửi cho người đó |
| **Sửa hồ sơ** | Bấm bút chì: họ tên, tên đăng nhập, cấp học, tổ. Quản trị hệ thống chuyển được người sang trường khác |
| **Cấp quyền** | Nút ba chấm, *Cấp quyền*: giáo viên, quản trị trường, quản trị hệ thống. Giáo viên có thêm hai quyền bật tắt được là tự mở kỳ thi và chia sẻ đề |
| **Đặt lại mật khẩu** | Mật khẩu cũ hết hiệu lực ngay. Người đó vào bằng mật khẩu tạm thì phải đặt mật khẩu mới rồi mới dùng tiếp được |
| **Khóa, mở khóa** | Bị đưa ra khỏi mọi máy ngay, ghi được lý do. Đề, bài làm và điểm giữ nguyên, kỳ thi đang diễn ra vẫn chạy |
| **Đăng xuất khỏi mọi máy** | Dùng khi quên đăng xuất ở máy chung |
| **Xem hoạt động** | Người đó đã làm gì, ai đã đổi gì ở tài khoản đó |
| **Xóa** | Chỉ xóa được tài khoản không còn đề và kỳ thi nào |

Tích ô đầu dòng để duyệt, khóa, mở khóa, đặt lại mật khẩu, đặt cấp học hay chia đề cho nhiều người một lần. Tỉnh khai theo trường, ở phần *Quản lý theo tỉnh, trường* hoặc mục *Các trường*. Giáo viên tự sửa họ tên, tổ và cấp học khi bấm vào tên mình ở góc dưới bên trái.

## Chia sẻ đề giữa các giáo viên

1. Mở đề rồi bấm **Chia sẻ**, hoặc vào mục **Chia sẻ đề** và bấm **Chia đề**. Chọn từng người hoặc cả trường, kèm lời nhắn nếu cần.
2. Người nhận thấy số báo ở mục **Chia sẻ đề**, bấm **Xem đề** để đọc câu hỏi và đáp án, bấm **Dùng đề này** để lấy bản riêng. Từ đó thêm lớp, trộn đề và mở kỳ thi như đề của mình.

- Ai chia được cho ai: giáo viên chia đề của mình cho người cùng trường. Quản trị trường chia đề của mọi giáo viên trong trường. Quản trị hệ thống chia đề của bất kỳ ai, cho một người, một trường hay mọi giáo viên.
- Người nhận không thấy danh sách học sinh và điểm. Sửa bản riêng không đổi đề gốc, sửa đề gốc cũng không đổi các bản đã lấy.
- Bấm **Sửa** ở bảng *Đề đang chia* để thu hồi. Bản riêng người khác đã lấy thì vẫn còn.
- Chia đề là đưa cả đáp án. Đề đang có kỳ thi chưa xong thì chương trình nhắc trước khi chia.

## Quản trị trung tâm trên mạng

Trang [khaothiso.vercel.app/quan-tri](https://khaothiso.vercel.app/quan-tri/) cho một người theo dõi và quản lý **mọi máy chủ Khảo Thí Số EDU** đã kết nối, mở được cả khi máy của trường đang tắt. Việc thi vẫn chạy trên máy chủ của trường. Mất Internet thì kỳ thi trong mạng trường không bị ảnh hưởng.

**Cả hệ thống dùng một tài khoản quản trị tổng.** Tài khoản đó nằm ở trang trung tâm. Máy của trường và máy của giáo viên không có quản trị hệ thống riêng: người đăng ký máy là quản trị của trường trên máy đó.

**Nối một máy (bản 3.17.0 trở lên):**

1. Máy mới: khai tên trường, tài khoản ở khung **Đăng ký máy này**, bấm **Gửi yêu cầu kết nối**. Máy đang dùng: đăng nhập quản trị hệ thống, vào *Máy chủ*, khung *Quản trị trung tâm*, bấm **Gửi yêu cầu kết nối**.
2. Máy đó hiện **mã đối chiếu** bốn số. Trang trung tâm hiện yêu cầu trong khoảng 15 giây nếu đang mở, kèm tên người gửi và số điện thoại.
3. Quản trị tổng gọi cho trường, thấy hai mã giống nhau thì bấm **Duyệt**. Máy trường dùng được sau khoảng 15 giây. Yêu cầu không ai duyệt thì hết hạn sau 30 ngày.

Vẫn nối được bằng mã một lần: ở trang trung tâm bấm **Lấy mã kết nối**, ở máy trường bấm **Nhập mã kết nối**. Mã hết hạn sau một ngày.

**Quản trị tổng vào một máy:** mở trang đăng nhập giáo viên của máy đó, bấm **Đăng nhập qua khaothiso.vercel.app**, rồi bấm **Đồng ý**. Mật khẩu chỉ gõ ở trang trung tâm, máy trường không nhận được. Ngồi ngay tại máy thì vào được liền; từ nơi khác thì máy phải có địa chỉ Internet. Khóa hay xóa tài khoản đó ở trang trung tâm thì phiên đang mở ở các máy cũng hết.

**Máy đang có tài khoản quản trị hệ thống riêng:** nối xong, quản trị tổng vào máy đó, mở *Máy chủ*, khung *Quản trị trung tâm*, bấm **Chỉ dùng tài khoản quản trị tổng**. Người đang là quản trị hệ thống về làm quản trị trường; tên đăng nhập, mật khẩu, đề và kỳ thi giữ nguyên. Ngắt kết nối rồi thì quản trị trường ngồi tại máy bấm **Dùng riêng máy này** để nhận lại toàn quyền.

| Việc | Cách chạy |
|---|---|
| Máy xin kết nối | Hiện tên trường, người gửi, số điện thoại, mã đối chiếu; duyệt hoặc từ chối |
| Đơn đăng ký | Trường, giáo viên và máy đang chờ duyệt, gửi từ trang chủ hay từ máy của trường, nằm chung một mục |
| Thống kê | Tài khoản của từng trường: tổng số, quản trị, giáo viên, hoạt động, chờ duyệt, đã khóa, chưa đăng nhập, vào trong 30 ngày qua. Tải được file Excel kèm danh sách từng tài khoản |
| Theo dõi | Máy nào đang bật, bản nào, kỳ thi nào đang thi, bao nhiêu em đã vào và đã nộp, điểm trung bình từng kỳ thi |
| Trường, giáo viên | Thêm, duyệt, sửa, cấp quyền, khóa, đặt lại mật khẩu, đăng xuất, xóa; làm cho nhiều người một lúc |
| Chia đề | Chọn một đề ở máy này, chia cho trường ở máy khác. Đề đi qua mạng ở dạng khóa, chỉ máy nhận mở được |
| Máy đang tắt | Lệnh nằm chờ tối đa 30 ngày, máy bật lên là làm. Chưa giao thì hủy được |
| Nhiều người quản trị | Mỗi người một tài khoản, có nhật ký ai làm gì |

- **Mã trường:** trang trung tâm cấp cho mỗi trường đã duyệt một mã riêng, dạng `KT0001`, không trùng với trường ở máy khác. Mã hiện ở mục *Trường*, *Giáo viên*, *Kỳ thi*, bấm vào để chép, và tìm theo mã được. Máy của trường (bản 3.18.0 trở lên) hiện đúng mã đó. Gỡ máy rồi nối lại thì mã giữ nguyên.
- **Gửi lên mạng:** tên trường, tài khoản giáo viên, tên và tình trạng kỳ thi, số em, điểm trung bình, tên đề. **Không gửi:** tên học sinh, bài làm, điểm từng em, câu hỏi, mật khẩu, mã mở đề.
- Người quản trị trung tâm đặt lại được mật khẩu và đổi quyền trên máy của trường, và khi vào máy đó thì xem được cả bài làm, điểm. Trường chỉ nên nối khi biết người đó là ai. Trường ngắt kết nối lúc nào cũng được. Quản trị hệ thống cuối cùng của một máy chủ thì không khóa hay xóa từ xa được.
- **Đổi máy chủ:** chép dữ liệu sang máy mới thì kết nối đi theo, không cần mã mới. Máy cũ còn bật thì trung tâm chỉ nhận số liệu của máy mở sau, và cả hai nơi đều báo có hai máy dùng chung kết nối.
- Máy trường tắt giữa kỳ thi thì kỳ thi đó hiện *Chưa cập nhật* khi quá giờ kết thúc, tới lúc máy bật lại và gửi kết quả.
- Mật khẩu tạm chỉ xem được một lần và chỉ giữ ba ngày, ở dạng khóa.
- Máy chủ đang bật nhận lệnh sau khoảng 15 giây khi trang trung tâm đang mở, và tối đa một phút khi trang vừa được mở lại (hệ thống trên 15 máy thì ba phút, trên 50 máy thì năm phút). Trang đang mở thì số liệu mới mỗi phút. Trường hay giáo viên vừa đăng ký thì hiện trong khoảng 15 giây, kèm một dòng nhắc và số đơn chờ trên menu. Bình thường máy gửi số liệu 15 phút một lần (ban đêm mỗi giờ một lần) và gửi ngay khi có thay đổi, để không dùng hết lượt miễn phí của Vercel và Neon.
- Từ bản 3.21.0, trang trung tâm chỉ tải phần số liệu vừa đổi và hẹn các máy lúc nào hỏi lại, đông máy thì thưa hơn. Gói Vercel miễn phí có một triệu lượt gọi mỗi tháng, đủ cho khoảng 50 máy bật suốt ngày đêm. Nhiều hơn, hoặc có thu tiền của trường, thì cần gói Pro.

**Dựng riêng một trung tâm khác:** nối kho mã nguồn vào một dự án Vercel, thêm cơ sở dữ liệu Neon trong mục Storage, đặt biến `MA_THIET_LAP` là một chuỗi ngẫu nhiên dài, triển khai, rồi mở `/quan-tri/#ma=<chuỗi đó>` để tạo tài khoản đầu tiên. Mã chỉ dùng được một lần. Quên mật khẩu tổng thì đổi `MA_THIET_LAP` sang chuỗi khác, triển khai lại và tạo lại với cùng tên đăng nhập. Mã nguồn phần này nằm ở `truc-tuyen/`, chạy thử bằng `npm run chay`.

## Một đề cho nhiều lớp

1. Soạn một đề. Ở bước **Học sinh**, nhập danh sách lớp đầu tiên, rồi bấm **Thêm lớp** cho từng lớp sau: chọn lớp đã nhập ở kỳ thi trước, hoặc chọn file Excel. Một file có nhiều lớp (cột *Lớp*) cũng được.
2. Hai lớp cùng đánh số 01, 02, 03 thì chương trình hỏi rồi ghép tên lớp vào số của lớp thêm sau, ví dụ 01 thành 6B01. Học sinh lớp đó vào thi bằng số mới.
3. Chọn **Mỗi lớp một kỳ thi riêng** hoặc **Các lớp thi chung một kỳ thi**. Bấm *Thêm lớp* thì mặc định là kỳ thi riêng.
4. Ở bước **Tổ chức thi**, mỗi lớp một dòng. **Mở kỳ thi** để lấy mã kỳ thi của lớp, tới tiết của lớp nào thì bấm **Mở đề** cho lớp đó.
5. Lớp nào thi xong là có điểm ngay. Bước **Kết quả** gộp mọi lớp vào một bảng, có trung bình từng lớp và một file Excel chung.

**Dùng lại đề cũ cho lớp khác:** ở trang **Kỳ thi**, bấm **Dùng lại đề cũ**, chọn đề, chọn lớp (lớp đã nhập ở kỳ thi trước, hoặc file Excel) và giờ thi, rồi bấm **Mở kỳ thi**. Lớp mới có mã kỳ thi riêng; câu hỏi, mã đề và điểm của lớp trước giữ nguyên. Không phải tạo bản sao. Muốn chính lớp đó thi lại đề cũ thì dùng *Tạo bản sao*, vì mỗi lớp chỉ có một kỳ thi trong một đề.

Thêm lớp được cả khi lớp khác đang thi hoặc đã có điểm. Mọi lớp dùng chung các mã đề đã trộn, nên lớp thi sau có thể nghe lại đề từ lớp thi trước; cần tránh thì *Tạo bản sao* rồi đổi câu hỏi. Sửa đề thì chỉ sửa được trước khi có lớp mở kỳ thi.

## Một file mẫu danh sách học sinh

Mọi máy, mọi tài khoản và mọi chỗ nhập học sinh dùng chung **một file mẫu** gồm sáu cột: STT, SBD, Họ và tên, Ngày sinh, Lớp, Tên trường. Bấm **Tải file mẫu** ở bước Học sinh, ở *Thêm lớp thi đề này*, ở *Chọn lại đề cũ*, hoặc tải ở mục *Hướng dẫn* trên trang chủ: đều là file đó.

- Bắt buộc có SBD và Họ và tên. Nhiều lớp thi một đề thì điền cột Lớp. Thi ở một trường thì để trống Tên trường.
- Các ô SBD, Ngày sinh, Lớp để sẵn kiểu Văn bản, nên Excel không bỏ số 0 đầu của SBD và không tự đổi ngày.
- File đã làm theo mẫu trước đây vẫn nhập được, kể cả các cột Mã trường, Phòng thi, Mã đề, Mã riêng, Ảnh. File mẫu mới không có cột Phòng thi thì mỗi trường là một phòng.
- Máy chưa lên bản 3.20.0 còn đưa ra file mẫu cũ. Trang quản trị trung tâm chỉ ra những máy cần cập nhật.
- Muốn đổi mẫu thì thay file `excel/mau-thi-sinh.xlsx` trong mã nguồn, rồi phát hành bản mới.

## Một đề cho nhiều trường

Quản trị hệ thống tạo kỳ thi, nhập danh sách học sinh có điền cột **Tên trường** (ghi đúng tên trường, hoặc mã trường ở mục *Các trường* dạng KT0001 hay T001), trộn đề rồi mở kỳ thi. Mỗi trường nhận một kỳ thi riêng: cùng đề, khác mã vào thi. Trường phụ trách học sinh của mình, giao kỳ thi cho giáo viên phụ trách, và không xem được đề hay đáp án. Nơi ra đề bắt đầu cho mọi trường cùng lúc, hoặc cấp quyền cho trường tự bắt đầu. Chấm xong thì điểm các trường gộp về một bảng.

## Địa chỉ Internet cho học sinh ở xa

Máy chủ nằm sau bộ phát mạng của trường nên Internet không vào thẳng được. Cần một đường hầm chạy trên chính máy chủ; đường hầm lo luôn phần mã hóa. Chọn một trong ba:

**Thử nhanh, miễn phí, không cần tài khoản.** Tải `cloudflared-windows-amd64.exe` tại https://github.com/cloudflare/cloudflared/releases/latest, để cạnh `KhaoThi.exe`, vào mục **Máy chủ** bấm *Lấy địa chỉ tạm để thử*. Cloudflare ghi rõ loại này chỉ để thử: nhiều nhất 200 yêu cầu cùng lúc, không cam kết hoạt động liên tục, địa chỉ đổi mỗi lần bật. Đừng dùng cho kỳ thi thật.

**Địa chỉ cố định bằng Tailscale Funnel, không cần mua tên miền.** Cài Tailscale lên máy chủ và đăng nhập, mở Command Prompt, gõ:

    tailscale funnel --bg 80

Lần đầu lệnh đưa một đường dẫn để bạn bật Funnel. Xong thì nó in địa chỉ dạng `https://ten-may.ten-mang.ts.net`. Gói miễn phí của Tailscale dành cho dùng cá nhân, không thương mại, và có giới hạn băng thông không công bố con số, nên phải thi thử đủ số em trước.

**Địa chỉ cố định bằng Cloudflare Tunnel, nên dùng khi thi nhiều trường.** Đường hầm miễn phí nhưng cần một tên miền riêng quản lý ở Cloudflare (tên miền phải mua hằng năm). Làm theo https://developers.cloudflare.com/tunnel/setup, phần Service URL ghi `http://localhost:80`.

Có địa chỉ cố định rồi thì vào mục **Máy chủ**, bấm *Khai địa chỉ cố định*, dán tên miền vào. Trang đó chỉ luôn cách ghi vào `may-chu.json` để dùng link chung. Nếu chương trình báo dùng cổng 8080 thay vì 80 thì thay số 80 ở trên bằng 8080.

## Giáo viên tổ chức một kỳ thi

1. Đăng nhập, vào **Kỳ thi**, bấm **Tạo kỳ thi**. Muốn xem trước cả quy trình thì bấm **Tạo kỳ thi thử**.
2. **Soạn đề:** gõ câu hỏi ngay trên trang, hoặc nhập từ Word hay Excel. Soát lại đề và đáp án.
3. **Học sinh:** nhập danh sách từ Excel. Cần có số báo danh, họ tên và lớp. Đề dùng cho nhiều lớp thì bấm **Thêm lớp**.
4. **Trộn đề**, gửi duyệt nếu trường yêu cầu, rồi bấm **Mở kỳ thi**. Có thể bấm **Chiếu lên màn hình** để cả lớp thấy các bước vào phòng.
5. Bấm **Mở đề cho học sinh làm**. Mỗi em bấm **Làm bài** thì giờ của em đó bắt đầu tính.
6. **Giám sát phòng thi** để xem từng em, cộng giờ, cho đổi máy. Nhờ đồng nghiệp coi một phòng thì đưa mã kỳ thi và mã phòng; người đó đăng nhập tài khoản của mình rồi vào **Coi thi hộ**.
7. Hết giờ, máy chủ tự kết thúc kỳ thi và chấm điểm. Bạn chỉ còn in biên bản và tải bảng điểm Excel.
8. Trông nhiều kỳ thi cùng lúc thì mở **Theo dõi**. Thi xong nhiều môn thì mở **Tổng hợp điểm**, chọn các kỳ thi để gộp điểm từng em và trung bình từng lớp vào một bảng.

**Học sinh ngồi nhầm hoặc mượn số báo danh:** những em khác có thể biết số báo danh. Vì vậy khi một em đang ngồi thi, máy khác nhập cùng số báo danh sẽ bị giữ lại chờ giám thị cho phép (trừ khi máy của em đã mất kết nối), và giám thị luôn thấy tên từng em đang ở máy nào. Kỳ thi quan trọng thì bật thêm **Đòi mã riêng của từng em**, in trên phiếu dự thi.

## Kiến trúc

| Phần | Cách làm |
|---|---|
| Máy chủ | Một file chạy duy nhất, viết bằng Go, chạy trên một máy tính Windows |
| Trang học sinh | Nằm trên khaothiso.vercel.app, gọi thẳng tới máy chủ thi; hoặc mở ngay từ máy chủ trong mạng của trường |
| Phân quyền | Ba cấp: hệ thống, trường, giáo viên. Mọi yêu cầu đều kiểm quyền ở máy chủ; khóa một trường là mọi tài khoản của trường đó ra khỏi hệ thống ngay |
| Dữ liệu | SQLite nằm trong chương trình. Mỗi kỳ thi một file riêng, nên các kỳ thi không ảnh hưởng nhau. Kỳ thi đã chấm lâu rồi được cất khỏi bộ nhớ, có người xem thì mở lại |
| Lưu bài | Máy học sinh giữ một bản, máy chủ giữ một bản. Máy chủ gom các câu đến trong 0,1 giây, ghi hẳn xuống đĩa rồi mới báo “Đã lưu” |
| Chịu tải | Câu vừa làm gửi sau khoảng 3 giây; nhịp báo có mặt đặt từ 5 đến 7 giây ở phòng chờ và tới 15 giây khi làm bài; đề tải trước giờ thi ở dạng khóa; giao diện nén sẵn |
| Sự cố | Chương trình tự bật lại khi dừng đột ngột. Máy dự phòng chép liên tục và thay được máy chính giữa giờ |
| Bảo mật | Trang giáo viên và mọi đường Internet đều mã hóa; đề khóa AES-256 cho đến lúc bắt đầu; mật khẩu băm Argon2id; chặn dò mật khẩu và dò mã; nhật ký quản trị và nhật ký kỳ thi chỉ thêm, không sửa |

**Máy dự phòng:** cài chương trình lên máy thứ hai, chọn vai trò *Máy dự phòng của trường*, nhập mã ghép lấy ở mục **Máy chủ** trên máy chính. Khi máy chính hỏng giữa giờ: tắt hẳn máy chính, đăng nhập quản trị trên máy dự phòng, bấm **Tiếp quản**. Máy học sinh tự chuyển sang và gửi lại toàn bộ bài.

**Mã hóa trong mạng của trường:** để máy học sinh không phải cài gì, trang làm bài trong mạng nội bộ mặc định đi bằng http, không mã hóa. Đề vẫn khóa đến giờ thi và không có mật khẩu nào đi qua đó, nhưng người có kỹ thuật ngồi trong cùng mạng có thể xem hoặc sửa bài đang gửi. Kỳ thi quan trọng thì cho học sinh vào bằng địa chỉ Internet (luôn mã hóa), hoặc bật *Bắt máy học sinh cài chứng chỉ* ở mục Máy chủ.

**Các trường không chung máy chủ:** một máy giữ vai trò *Trung tâm khảo thí* soạn đề và gửi gói đề (`.goide`) đã khóa cho từng trường; máy của trường chọn vai trò *nhận đề từ trung tâm*. Mã nạp gói gửi bằng đường khác với file, mã mở đề chỉ đọc đúng giờ thi, mã mở đáp án chỉ cấp sau kỳ thi. Trường gửi lại file `.ketqua` để trung tâm gộp điểm.

## Đo thử mạng và máy của trường

Trong Command Prompt, chạy thử một kỳ thi riêng trên máy giáo viên, không cần tài khoản thật. Có thể thay số học sinh bằng số dự kiến.

    KhaoThi.exe thu-tai -so 3000

Để đo giao tiếp HTTP, chỉ dùng **máy chủ thử** với tài khoản quản trị tạm và không có dữ liệu thật. Lệnh sau tạo kỳ thi thử ngay trên máy chủ đã chỉ định. Công cụ gia-lap dùng đường đăng nhập tương thích cũ, không đo bước tra họ tên và không xác minh chứng chỉ máy chủ. Không nhập mật khẩu của tài khoản thật vào dòng lệnh.

    KhaoThi.exe gia-lap -may-chu http://localhost -mat-khau MATKHAU -so 3000 -so-ca 1

`MATKHAU` là mật khẩu của tài khoản `quantri`; tên đăng nhập khác thì thêm `-tai-khoan TEN`. Máy chủ chung nhiều trường thì phải có ít nhất một trường trước. Muốn đo cả mạng thật thì chạy lệnh này từ một máy khác, đổi địa chỉ thành địa chỉ của máy chủ. Đo xong thì xóa các kỳ thi thử.

## Dữ liệu nằm ở đâu

Cửa sổ chương trình ghi rõ chỗ cất ở dòng *Dữ liệu*. Dùng bộ cài, hoặc tải thẳng `KhaoThi.exe`, thì dữ liệu nằm ở `%LOCALAPPDATA%\KhaoThi\KhaoThi-DuLieu`: tải bản mới về mở là gặp lại dữ liệu cũ, dọn thư mục Tải xuống không mất. Dùng bản giải nén từ [KhaoThi-Windows.zip](https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi-Windows.zip), hoặc đang dùng từ bản 3.4 trở về trước, thì dữ liệu nằm trong thư mục `KhaoThi-DuLieu` cạnh chương trình; nâng cấp bằng cách chép file mới đè lên file cũ. Sao lưu thì tắt chương trình rồi chép **cả thư mục**: mỗi loại dữ liệu nằm ở một file, thiếu file nào mất phần đó. Ổ C sắp đầy thì dùng bản giải nén trên ổ khác.

| File | Nội dung |
|---|---|
| `ca/*.db` | Mỗi kỳ thi một file: bài làm, nhật ký, điểm |
| `ca/*.db.tep/` | Tệp thực hành học sinh đã nộp trong kỳ thi đó. Sao lưu phải chép cả thư mục này |
| `luu-tru/` | Các kỳ thi đã xong xong, tự lưu theo năm, tháng, ngày, giờ và lớp. Có **đáp án, bài làm và điểm** đọc được |
| `lenh-tu-xa.json` | Các lệnh từ quản trị trung tâm đã làm, để không làm lại lần hai |
| `trung-tam.db` | Đề, **đáp án chưa mã hóa**, danh sách, kết quả |
| `bo-nao.db` | Bản đồ chương trình, kho câu hỏi đã duyệt, **khóa AI**. Máy dự phòng không chép file này |
| `nhat-ky-quan-tri.jsonl` | Ai đã duyệt, cấp quyền, mở kỳ thi, chấm bài, lúc nào |
| `cau-hinh.json`, `chung-chi.pem` | Trường, tài khoản, mật khẩu đã băm, mã mở của các kỳ thi, khóa của máy chủ. Không gửi cho ai |

Máy chủ giữ đề và đáp án ở dạng đọc được, nên cần đặt mật khẩu Windows và bật mã hóa ổ đĩa (BitLocker).

## Chuyển dữ liệu cũ sang

Dùng khi tải bản mới về một thư mục khác, đổi máy chủ, hoặc muốn gộp kỳ thi của nhiều máy về một nơi. Nhập xong thì thấy lại mọi kỳ thi cũ: đề, danh sách, bài làm, tệp nộp, điểm, nhật ký, và tài khoản giáo viên.

1. Đóng chương trình KhaoThi cũ. Dữ liệu ở máy khác thì chép **cả thư mục** `KhaoThi-DuLieu` sang USB, hoặc sang thư mục Tải xuống của máy mới.
2. Mở bản mới.
   - **Máy mới, chưa tạo tài khoản:** trang đầu tiên hiện các dữ liệu cũ tìm thấy. Bấm **Dùng tiếp**, rồi đăng nhập bằng tài khoản cũ.
   - **Máy đã dùng, có sẵn tài khoản:** danh sách kỳ thi hiện lời nhắc *Tìm thấy … kỳ thi cũ chưa có ở đây*. Bấm **Nhập vào đây**. Hoặc vào **Máy chủ**, mục **Dữ liệu cũ**.
3. Không thấy trong danh sách thì bấm **Chọn thư mục khác** (trang đầu tiên: **Chọn thư mục dữ liệu cũ**) rồi chọn thư mục `KhaoThi-DuLieu` cũ.

Những điều cần biết:

- Chỉ thêm, không xóa và không sửa gì trong thư mục cũ. Kỳ thi đang có ở máy này được giữ nguyên. Nhập lại lần nữa thì không sinh ra bản trùng.
- Chép dữ liệu sang rồi vẫn thi tiếp ở máy cũ thì nhập thêm lần nữa: kỳ thi đã xong ở máy cũ thay cho bản chưa thi ở máy mới.
- Trùng tên đăng nhập được coi là một người, giữ mật khẩu ở máy mới. Quản trị hệ thống của máy cũ không tự thành quản trị ở máy mới; kỳ thi của họ thuộc về người đang nhập.
- Đang có kỳ thi thì chương trình không nhập, để không làm chậm bài của học sinh.
- Khóa AI của Bộ não đề thi chỉ được mang sang khi bấm **Dùng tiếp** trên máy chưa có tài khoản. Máy dự phòng phải ghép lại.
- Chép tay riêng các file `ca/*.db` vào thư mục `ca` của máy mới cũng được: sau khoảng 2 phút, hoặc khi mở lại chương trình, các kỳ thi đó hiện ra cho quản trị kèm danh sách, bài làm và điểm. Cách này không mang theo ngân hàng câu, đề đang soạn và tài khoản giáo viên.
- File nào không mở được thì trang Máy chủ ghi rõ tên file.

## Đã kiểm tra và chưa kiểm tra

Đo bản 3.5.0 trong môi trường Linux ngày 23/12/2026. Đây là các lần chạy riêng biệt với dữ liệu mẫu, không phải chứng nhận hay cam kết công suất.

| Phép thử | Phạm vi và kết quả |
|---|---|
| Một kỳ thi 5.000 em, mỗi em 10 câu | Gọi trực tiếp bộ xử lý HTTP với các địa chỉ nội bộ giả lập. Tra họ tên, vào phòng, tải đề, nhận khóa, lưu, nộp đồng loạt. Mở lại SQLite, khớp 5.000 bài và 50.000 câu. Không đi qua mạng vật lý. |
| Một kỳ thi 3.000 phiên qua HTTP trên cùng máy | Đăng nhập trong 3 giây, làm bài giả lập 50 giây và nộp cùng lúc. 20.727 lượt lưu hoặc báo có mặt, 0 lượt lỗi. 99% lượt nộp hoàn tất trong 596 ms. Không thiếu câu đã xác nhận. |
| Trình duyệt Chromium | Tạo kỳ thi, tìm và chuyển trang trong danh sách 3.000 em, cho một học sinh làm bài, ngắt mạng, nối lại, tải lại trang, nộp và chấm. Kiểm tra bố cục máy tính và màn hình hẹp. |

**Những lần kiểm tra đã ghi nhận trước bản 3.5** trên máy thử 2 nhân gồm các tình huống sau.

- Trọn vòng bằng trình duyệt thật với ba trường: đăng ký trường, duyệt, đăng ký giáo viên, xin và cấp quyền mở kỳ thi, đề chung, theo dõi, chấm, tổng hợp điểm, khóa trường.
- Học sinh vào bằng trang GitHub, máy chủ nằm sau một đường hầm **giả lập**: làm trọn bài, đứt mạng giữa giờ rồi nối lại, máy chủ đổi địa chỉ giữa giờ; không mất câu nào.
- 1.000 em trong **cùng một kỳ thi**: tra họ tên, vào thi, lưu và nộp bài, 0 lượt lỗi, không mất câu nào, máy chủ dùng khoảng 210 MB bộ nhớ.
- 5.000 em trong 50 kỳ thi cùng lúc trong mạng nội bộ, và 3.000 em trong 30 kỳ thi qua đường hầm giả lập: không lượt lỗi, 99% lượt lưu xong trong khoảng 0,1 giây.
- Tắt ngang máy chủ giữa giờ, máy dự phòng tiếp quản: đủ bài, chấm được trên máy đó.
- Nâng cấp từ dữ liệu của bản 1 và bản 2.

**Bản 3.21.0**, trên máy Linux 2 nhân ngày 25/12/2026, máy giả lập chạy chung với máy chủ nên chưa tính mạng của trường:

- Máy chủ của trường: 3.000 em trong 30 kỳ thi cùng lúc, làm bài 90 giây, nộp trong 20 giây. 40.969 lượt gọi, 0 lượt lỗi, 99% xong trong khoảng 0,1 giây, không mất câu nào trong 10.200 câu đã báo lưu.
- Trang trung tâm: 1.000 máy, 60.000 tài khoản, 20.000 kỳ thi. Mở trang lần đầu tải 8 lượt, mỗi lượt dưới 3 MB. Sau đó mỗi lần cập nhật khoảng 0,3 MB; cách tải của bản trước cần 20,8 MB một lần, quá giới hạn 4,5 MB của Vercel. Tìm một người trong 60.000 tài khoản mất 0,6 giây.

**Đối chiếu số liệu, bản 3.16.1:** một đề, ba lớp, 24 em làm bài ngẫu nhiên, có em mất mạng gửi dồn, gửi trùng, đổi máy giữa chừng, vắng hoặc không bấm nộp. Từng câu trả lời và từng điểm khớp ở tệp kỳ thi, trang kết quả, bảng điểm Excel, bảng điểm gộp, tổng hợp nhiều kỳ thi, thư mục lưu trữ, trang trung tâm, và ở máy mới sau khi chép dữ liệu sang. Điểm được chấm lại độc lập từ đáp án.

**Bản 3.16.0**, bằng kiểm thử tự động (cơ sở dữ liệu PostgreSQL thật) và Chrome trên máy Linux:

- Một trung tâm nối hai máy chủ, 8 trường, 59 tài khoản: thêm giáo viên, đặt lại mật khẩu rồi đăng nhập được ngay ở máy trường, khóa 10 người một lúc, chia đề từ máy này sang máy kia, giao lệnh lúc máy tắt, hủy lệnh, gỡ máy. Bản Windows chạy thử bằng Wine nối được trung tâm và làm được lệnh từ xa. **Chưa chạy trên máy Windows thật.**
- Rớt mạng đúng lúc báo kết quả rồi tắt chương trình: lệnh không bị làm hai lần. Máy này không đọc được lệnh, đề của máy khác. Tên học sinh, mật khẩu và đáp án không rời máy trường.

**Bản 3.15.0**, bằng kiểm thử tự động và Chrome trên máy Linux:

- Hệ thống 7 trường, 56 tài khoản: thêm, sửa, chuyển trường, cấp quyền, khóa, mở khóa, đặt lại mật khẩu từng người và nhiều người, xóa. Quản trị trường không đụng được tới người trường khác và không tự nâng quyền. Mật khẩu tạm chỉ dùng được để đặt mật khẩu mới.
- Chia đề cho một người, một trường, mọi người; xem, lấy bản riêng, thu hồi. Người không được chia thì không đọc được đề; người được chia không vào được danh sách học sinh và điểm của đề gốc.
- Kỳ thi tự lưu thành thư mục khi bấm kết thúc, khi hết giờ, khi tắt chương trình ngay sau đó và khi xóa kỳ thi ngay sau đó; chấm xong thì thư mục được cập nhật; sửa tệp trong thư mục không làm hỏng bài gốc; nhập lại thư mục trên máy khác còn đủ bài và tệp nộp. Không ghi được thư mục thì kỳ thi vẫn kết thúc và chấm bình thường.
- Bản Windows chạy thử bằng Wine: cài đè lên dữ liệu cũ, thi một kỳ thi, thư mục có tên tiếng Việt đúng dấu, nút **Mở thư mục** mở đúng chỗ; `Kết quả.xlsx` bị khóa như khi đang mở trong Excel thì có báo và tự ghi lại sau khi đóng. **Chưa chạy trên máy Windows thật.**

**Bản 3.14.0**, bằng kiểm thử tự động và Chrome trên máy Linux:

- Đề chia hai phần: khóa phần đầu không mở được đề thực hành; chưa nộp phần đầu thì máy chủ không nhận bài thực hành, nộp rồi thì không nhận sửa phần đầu. Nộp lúc mất mạng, tải lại trang, đổi máy, chuyển sang máy dự phòng, hết giờ ở từng phần, giám thị cho sửa lại phần đầu: bài còn đủ và đúng phần.
- Bộ cài chạy thử bằng Wine (phần mềm giả lập Windows trên Linux): cài mới, cài đè lên bản 3.13.0 đang có dữ liệu, chặn khi chương trình đang mở, gỡ mà vẫn giữ dữ liệu. **Chưa chạy trên máy Windows thật.**

**Bản 3.13.0**, bằng kiểm thử tự động và Chrome trên máy Linux:

- Dùng lại đề đã chấm, đề đang chờ chấm, đề có danh sách không ghi lớp, đề chưa có học sinh: lớp mới có mã và giờ thi riêng, điểm lớp trước không đổi. Số báo danh trùng thì hỏi trước khi đổi. Trường đòi duyệt kỳ thi thì lớp mới được thêm và chờ gửi duyệt.

**Bản 3.12.0**, bằng kiểm thử tự động và Chrome trên máy Linux:

- Tạo dữ liệu thật bằng năm bản cũ 3.8.0, 3.9.0, 3.9.1, 3.10.0 và 3.11.0, trong đó có một bản bị tắt ngang, rồi nhập cả năm vào bản mới: đủ 15 kỳ thi, điểm khớp từng em, giáo viên cũ đăng nhập được và chỉ thấy kỳ thi của mình.
- Nhập 123 kỳ thi trong dưới 3 giây. Nhập lại lần nữa không sinh kỳ thi trùng, thư mục cũ không đổi một byte.
- Một file kỳ thi bị hỏng, thiếu file tài khoản, chép tay riêng thư mục `ca`: phần còn lại vẫn nhập được và báo rõ phần hỏng.

**Bản 3.11.0**, bằng kiểm thử tự động và Chrome trên máy Linux:

- Hai em bấm “Làm bài” lệch giờ: mỗi em một hạn nộp riêng, máy chủ thu bài đúng từng em. Tải lại trang, tắt mở máy chủ, chuyển sang máy dự phòng: giờ của em giữ nguyên.
- Bấm “Làm bài” lúc mất mạng: có mạng lại thì tự vào. Quá giờ nhận thì bị chặn, giáo viên gia hạn thì vào được.
- Một đề cho ba lớp, thêm lớp khi lớp khác đang thi và khi đã có điểm: mỗi lớp một mã, điểm gộp đủ.
- Nâng cấp từ 3.10.0 giữa lúc kỳ thi đang diễn ra: hạn nộp và bài làm giữ nguyên.

**Bản 3.10.0**, phần Bộ não đề thi, bằng kiểm thử tự động và Chrome trên máy Linux, với dịch vụ AI **giả lập**:

- Trọn vòng: nạp file mẫu, lập ma trận 10 điểm, soạn 21 câu, duyệt, tạo kỳ thi, 24 em thi, thống kê theo yêu cầu cần đạt. Soát mọi lời gọi AI: không có tên, số báo danh hay lớp của học sinh.
- Câu sai đáp án, hai đáp án cùng đúng, trùng câu cũ: bị trả lại hoặc loại. Khóa sai, hết hạn mức: dừng cả đợt, chạy tiếp được. Tắt máy giữa chừng rồi bật lại: soạn tiếp.
- **Chưa thử với AI thật**, nên chưa biết tỉ lệ câu dùng được và chi phí mỗi câu. Chưa thử với file phân phối chương trình thật của trường nào.

**Bản 3.9.0**, bằng Chrome trên máy Linux, không đi qua mạng vật lý:

- Bấm chuột phải, mở tab khác, thoát toàn màn hình: mỗi việc hiện cảnh báo và tính đúng một lần, số lần khớp giữa máy học sinh, trang giám sát và bảng điểm.
- Ngắt mạng giữa giờ rồi nối lại, tải lại trang, đóng hẳn trình duyệt rồi vào bằng trình duyệt khác: không mất câu đã lưu.
- Hết giờ khi một em còn mạng và một em mất mạng: cả hai được thu bài, kỳ thi tự kết thúc và có điểm khoảng 1 phút sau hạn; bài gửi bù được giữ lại chờ quyết định.

**Bản 3.8.0**, trên máy Linux 2 nhân, không đi qua mạng vật lý:

- Một tệp đúng 1 GB nộp bằng Chrome, giữa chừng rớt mạng, tải lại trang và khởi động lại máy chủ: nội dung khớp từng byte, máy chủ dùng dưới 100 MB bộ nhớ. Phát và tua video đó ngay trong trang chấm.
- 40 em cùng nộp tệp 50 MB trong khi các em khác vẫn lưu bài: không lượt lỗi, lượt lưu lâu nhất 0,4 giây. Máy dự phòng chép đủ 40 tệp, tắt máy chính rồi tiếp quản thì mở được cả 40.
- Hết giờ khi tệp đang gửi: tệp được nhận nốt rồi bài tự nộp.

Chưa kiểm tra, phải làm trước kỳ thi chính thức:

- **Đường hầm Internet thật** (Tailscale, Cloudflare) với đủ số em. Tốc độ và giới hạn của các dịch vụ này không nằm trong tay phần mềm.
- Cài và chạy trên máy Windows thật, mạng và Wi-Fi của trường, điện thoại thật. Phần tự tìm dữ liệu cũ trên các ổ đĩa của Windows cũng chưa chạy thử trên máy thật; nếu không tìm thấy thì dùng nút chọn thư mục.
- Rút điện máy chủ thật giữa giờ thi thử, và thi thử với học sinh thật tại một phòng máy.

## Giới hạn

- Thi qua Internet phụ thuộc vào mạng của máy chủ và của đường hầm; mất mạng giữa giờ thì em vẫn làm tiếp được và bài tự gửi khi có mạng lại. Máy dự phòng chỉ thay được cho học sinh trong mạng của trường.
- Không giám sát bằng camera. Thi ở nhà thì không có gì ngăn được em xem tài liệu.
- Trình duyệt không khóa được máy tính. Rời màn hình thi thì học sinh bị cảnh báo và giám thị được báo, nhưng vẫn cần giám thị trong phòng. iPhone không cho trang web mở toàn màn hình, nên ở đó chỉ nhận ra việc chuyển tab, chuyển ứng dụng.
- Đề Word phải ở dạng .docx. Công thức MathType và hình vẽ của Word phải chụp lại thành hình.
- Bộ não đề thi chưa đọc PDF, chưa soạn câu có hình, câu ghép nối và thực hành. Phần tính lại chỉ kiểm được câu có đáp số tính ra số; câu lý thuyết dựa vào AI giải lại và giáo viên. Các lớp kiểm không thay được giáo viên đọc câu.
- Câu tự luận dài nhất khoảng 6.500 chữ cái. Câu thực hành nhận 5 tệp, mỗi tệp tới 1 GB, không nhận tệp chạy được. Máy chủ tắt giữa lúc gửi thì tệp đang dở phải gửi lại từ đầu.

## Biên dịch từ mã nguồn

Bản Windows đăng ở mục [Releases](https://github.com/thiebithocsovn/khaothiquocgia/releases). Tăng `phienBan` trong `main.go` rồi đẩy lên `main` là GitHub tự kiểm tra, đóng gói và đăng bản mới. Đóng gói tại máy: `sh phat-hanh/dong-goi.sh <thư mục>`, cần thêm `nsis` và `binutils-mingw-w64-x86-64`. Biểu tượng và bộ cài nằm ở thư mục `phat-hanh`.

Cần Go 1.27.5 trở lên.

    go test ./...
    set CGO_ENABLED=0
    go build -trimpath -ldflags="-s -w" -o KhaoThi.exe .

| Thư mục | Việc |
|---|---|
| `noidung` | Câu hỏi, trộn đề, chấm điểm |
| `matma`, `goi` | Mã hóa, gói đề, file kết quả |
| `excel`, `word` | Đọc và ghi đề ở Excel, Word |
| `truong` | Lõi phòng thi: SQLite, lưu bài, phiên, sao chép |
| `trungtam` | Trung tâm: soạn, trộn, đóng gói, gộp điểm |
| `bonao` | Bộ não đề thi: bản đồ chương trình, ma trận, lời nhắc và dây chuyền AI, bộ kiểm định, phân tích sau thi |
| `maychu` | Máy chủ web: trường và phân quyền, kỳ thi, tổng hợp, đường Internet, máy dự phòng |
| `web` | Giao diện. Khung đăng nhập chung ở `cong`. Học sinh làm bài ở `thi`, giáo viên làm việc ở `giao-vien` |
| `trang` | Trang chủ và hai lối vào `hoc-sinh` và `giao-vien`. Địa chỉ máy chủ ở `may-chu.json` |
| `gialap` | Thí sinh giả lập |

Trang học sinh trên trang chủ luôn là bản mới nhất, còn máy chủ của các trường có thể chạy bản cũ hơn: các đường dẫn `/api/ts/*` và `/api/trang-chu` phải giữ tương thích. Máy chính và máy dự phòng phải cùng phiên bản.

Thư viện dùng kèm: go-sqlite3 (ncruces), excelize, golang.org/x, KaTeX, noble-ciphers; phông Be Vietnam Pro và Source Serif 4. Giấy phép của phần giao diện nằm trong `web/tinh`.
