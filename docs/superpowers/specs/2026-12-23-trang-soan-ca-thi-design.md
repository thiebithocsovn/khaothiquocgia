# Trang soạn ca thi và đồng bộ localhost – GitHub (bản 3.6.0)

## Vì sao

Giáo viên muốn tạo ca thi trên một trang duy nhất, bố cục như hai ảnh mẫu, và muốn trang mở ở localhost với trang mở từ
GitHub luôn thấy cùng một dữ liệu, ở mọi trường thông tin.

## Đã chốt với người dùng

- Đồng bộ theo cách 2: localhost và GitHub dùng chung toàn bộ dữ liệu. Máy của trường phải bật và có địa chỉ Internet cố định.
- Bố cục và các quy tắc của trang soạn như đã trình bày; dựng trên bản 3.5.0; chưa đưa gì lên GitHub.

## Các cách đã cân nhắc cho phần đồng bộ

1. **Một bản dữ liệu, hai lối vào (chọn).** SQLite trên máy trường là bản duy nhất. Trang GitHub nối vào đúng máy đó, mở
   đúng ca thi, rồi mọi cửa sổ tự cập nhật theo số phiên bản. Không có bản thứ hai nên không bao giờ lệch.
2. Trang GitHub tự giữ một bản rồi trộn hai chiều. Phải xử lý xung đột, và đề, danh sách nằm trong trình duyệt lạ. Bỏ.
3. Đẩy dữ liệu vào kho GitHub. Kho công khai, lộ đề và thông tin học sinh. Bỏ.

Mật khẩu vẫn chỉ nhập trên địa chỉ của máy trường, không nhập trên trang GitHub.

## Phải làm được

- **Tạo ca thi** mở thẳng trang soạn, bản nháp tự lưu từng trường. Thứ tự khung: Kiểm tra tính sẵn sàng; Loại hình khảo
  thí & cấu trúc đề; Thông tin chung; Phiếu xác nhận nộp bài; Danh sách câu hỏi.
- **Sẵn sàng:** lỗi chặn mở ca; cảnh báo phải xác nhận. Kiểm ở máy chủ, không chỉ ở giao diện.
- **Loại hình:** `tai_truong` hiện từng câu, đi lại tự do (mặc định cho ca mới); trống là giao diện cả đề như cũ.
- **Câu hỏi:** TN, DS, TLN như cũ; thêm GN (ghép nối), TL (tự luận), TH (thực hành, nộp tệp). Soạn ngay trên trang, nhập
  Word hoặc Excel. Điểm đặt theo bước 0,25.
- **Điểm:** ca mới quy về thang 10, có tùy chọn làm tròn về số nguyên. Ca cũ giữ cách chấm cũ.
- **Phiếu A4 Mẫu số 01:** in ở máy giáo viên khi nhận bài, theo thứ tự nộp, không in trùng; in lại ở bước Kết quả.
- **Đồng bộ:** mỗi thay đổi tăng số phiên bản của ca; cửa sổ khác tự cập nhật trong khoảng 3 giây; hai nơi sửa hai trường
  khác nhau thì cả hai cùng được giữ; sửa cùng một câu thì báo và cho chọn.

## Không làm

- Không tự đăng ký địa chỉ Internet cho trường; đó là việc của quản trị.
- Bản dùng thử trên GitHub vẫn giữ dữ liệu riêng trong trình duyệt.
- Không đọc công thức MathType dạng cũ trong Word; câu nào có thì báo để sửa.

## Không được hỏng

- Ca cũ, bài nộp, điểm đã lưu đọc và chấm đúng như trước.
- Đáp án không bao giờ gửi xuống máy học sinh.
- Máy dự phòng nhận đủ bài, tệp nộp và điểm chấm tay.
