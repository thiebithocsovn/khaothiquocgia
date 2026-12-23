# Câu thực hành theo tiêu chí, dán câu hỏi, xem bài khi chấm (bản 3.7.0)

## Vì sao

Giáo viên muốn soạn câu thực hành theo đúng cấu trúc ba ảnh mẫu, chép câu hỏi rồi dán vào một lượt, và khi chấm thì thấy
ngay bài học sinh thay vì tải từng tệp về mở.

## Đã chốt với người dùng

- Khung soạn như ảnh mẫu: các ý a, b, c; ba cách nhận bài; loại tệp; tiêu chí chấm có điểm riêng; 9 nút thêm nhanh.
- **Cách B:** nút thêm nhanh chỉ điền sẵn tên tiêu chí. Máy không tự chấm tệp; giáo viên tích, điểm tự cộng.
- Xem bài làm trực tiếp ngay ở phần chấm.
- Làm xong thì xuất bản lên GitHub.

## Các cách đã cân nhắc

**Chấm:** (A) máy mở tệp Word tích sẵn tiêu chí; (B) giáo viên tự tích. Người dùng chọn B.

**Xem bài:**
1. **Vẽ ngay trong trang (chọn).** Word và PowerPoint vẽ trong khung cách ly, Excel đọc ở máy chủ, PDF và hình dùng sẵn
   của trình duyệt. Chạy được khi trường không có Internet.
2. Nhờ Google/Microsoft xem hộ. Phải đưa bài học sinh ra Internet. Bỏ.
3. Đòi máy giáo viên cài Office rồi tự đổi sang PDF. Nhiều máy không có. Bỏ.

## Phải làm được

- **Soạn TH:** nội dung; các ý; cách nhận bài `tep` (tệp hoặc liên kết), `lien_ket`, `truc_tiep`; loại tệp; tiêu chí.
  **Soạn TL:** gợi ý đáp án; các ý chấm. Có tiêu chí thì điểm câu bằng tổng tiêu chí.
- **Dán:** ô soạn trong hộp Nhập từ Word/Excel, mẫu có nút chép. Xem trước từng câu, câu lỗi báo đỏ, rồi mới nhập.
  Nhận chữ thường, chữ chép từ Word (giữ đậm, nghiêng, gạch chân, chỉ số), và các cột chép từ Excel.
- **Học sinh:** thấy các ý; nộp tệp đúng loại; dán liên kết; câu chấm trực tiếp thì báo đã làm xong.
- **Chấm:** danh sách học sinh bên trái, bài làm ở giữa, tiêu chí bên phải. Mở em nào thấy bài em đó. Xem được .docx, .xlsx,
  .pptx, .pdf, hình, tệp chữ. Loại khác thì có nút tải về.
- Câu chấm trực tiếp chấm được cả khi em chưa nộp bài, và không tự nhận 0 điểm.

## Không làm

- Máy không tự đoán tiêu chí đạt hay không.
- Không xem trực tiếp .sb3, .doc, .xls, .ppt; không hiện hiệu ứng PowerPoint.
- Biểu đồ Excel vẽ lại từ số liệu trong tệp, không giống Excel từng nét.

## Không được hỏng

- Câu thực hành cũ (không có `nop`, không có tiêu chí) soạn, thi, chấm như 3.6.0.
- Tiêu chí và gợi ý đáp án không bao giờ gửi xuống máy học sinh.
- Tệp học sinh là dữ liệu lạ: không được chạy mã trong phiên của giáo viên, không được gọi ra mạng.
- Máy dự phòng nhận đủ tiêu chí đã tích. Dữ liệu 3.6.0 mở bằng bản mới không mất gì.
