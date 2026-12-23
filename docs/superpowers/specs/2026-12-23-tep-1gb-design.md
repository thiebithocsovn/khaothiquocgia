# Nộp tệp tới 1 GB (bản 3.8.0)

**Yêu cầu:** mỗi tệp thực hành tối đa 1 GB (trước là 10 MB), mỗi câu tối đa 5 tệp.

**Vì sao không chỉ đổi con số:** bản cũ đọc cả tệp vào bộ nhớ rồi ghi vào SQLite. Sáu em gửi tệp 1 GB là hết bộ nhớ máy giáo viên;
SQLite cũng không giữ được một ô quá 1 tỉ byte; và rớt mạng là phải gửi lại từ đầu.

## Cách làm

- **Gửi từng phần 8 MB** qua `/api/ts/tep`: `mo` xin chỗ, `ma` + `tu` gửi tiếp, `huy` bỏ. Rớt mạng thì hỏi lại đã nhận tới đâu rồi gửi tiếp.
  Phần nhỏ cũng qua được đường hầm Internet, nơi giới hạn mỗi lượt gửi 100 MB.
- **Ghi thẳng xuống đĩa** ở `ca/<mã>.db.tep/`, xong mới ghi tên tệp vào SQLite. Tệp nộp từ bản cũ vẫn nằm trong SQLite và vẫn đọc được.
- **Hết giờ khi đang gửi:** tệp đã bắt đầu gửi trước giờ được nhận nốt trong 15 phút. Không nhận tệp mới.
- **Hết đĩa:** luôn chừa 2 GB cho bài làm và điểm; không đủ chỗ thì từ chối tệp, không ảnh hưởng phần trả lời.
- **Máy dự phòng** chép từng phần, mỗi lượt vài giây, để câu trả lời luôn được chép trước.
- **Xem khi chấm:** video, âm thanh phát ngay từ máy chủ. Word, PowerPoint trên 80 MB, PDF và hình trên 150 MB, Excel trên 40 MB thì tải về.

## Tương thích

- Trang học sinh cũ vẫn gửi một lượt như trước. Trang mới gặp máy chủ cũ thì theo giới hạn 10 MB của máy đó.
- Máy chính và máy dự phòng nên cùng bản 3.8.0. Lệch bản thì tệp nhỏ vẫn chép được, tệp rất lớn thì không.
