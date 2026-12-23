# Bộ não đề thi: từ chương trình đến câu hỏi (bản 3.10.0)

## Vì sao

Giáo viên có trong tay yêu cầu cần đạt (YCCĐ), phân phối chương trình và kế hoạch giáo dục. Phần mềm nối ba thứ đó lại, để mỗi
câu trong đề truy ngược được về một YCCĐ và tuần đã dạy, rồi dùng AI soạn câu mới theo đúng ô của bản đặc tả.

## Đã chốt với người dùng

- Xây theo phương án “Công nghệ lõi AI agent”: bản đồ chương trình, dây chuyền soạn, bộ kiểm định, khép vòng sau thi.
- Chưa chốt môn và khối đầu tiên. Vì vậy không đóng cứng môn nào: mọi môn nạp từ file của giáo viên.

## Các quyết định

1. **AI soạn, code tính, giáo viên quyết.** Ma trận, điểm, tỉ lệ, thống kê đều do code. Không câu nào vào đề khi chưa có người duyệt.
2. **AI không chấm điểm, không xếp hạng, không thấy dữ liệu học sinh.** Lời gọi AI chỉ mang YCCĐ, tên bài và câu hỏi.
3. **Dây chuyền định sẵn, không phải agent tự do.** Soạn → kiểm bằng code → giải mù bằng mô hình thứ hai → sửa tối đa hai vòng.
   Từng ô được ghi xuống đĩa, nên tắt máy giữa chừng thì chạy tiếp được.
4. **Dùng được khi chưa có khóa AI.** Bản đồ, ma trận, duyệt và phân tích không cần AI. Khâu soạn có cách chép lời nhắc sang một
   trợ lý AI bất kỳ rồi dán kết quả về; câu dán về vẫn qua đủ các lớp kiểm bằng code.
5. **Dữ liệu riêng một tệp** `bo-nao.db`, không đụng `trung-tam.db`. Câu hỏi trong đề chỉ thêm trường `gan` (YCCĐ và mức), đề cũ
   đọc như trước, máy học sinh không nhận trường này.
6. **Mã YCCĐ không đổi.** Nạp lại file thì khớp theo nguyên văn: câu chữ còn thì giữ mã và mức đã sửa, câu chữ mới thì cấp mã mới,
   câu chữ không còn thì đánh dấu chứ không xóa.

## Không làm trong bản này

- Đọc PDF. AI vẽ hình. Câu ghép nối, thực hành do AI soạn. AI chấm tự luận. Trợ lý trò chuyện.
- Nối thẳng tới hãng AI khác ngoài Claude; hãng khác dùng được bằng cách chép và dán.

## Không được hỏng

- Mọi ca thi, đề, điểm đang có. Máy không khai khóa AI thì không gọi ra Internet.
- Khóa AI không bao giờ gửi xuống trình duyệt, không vào nhật ký, không sang máy dự phòng.
