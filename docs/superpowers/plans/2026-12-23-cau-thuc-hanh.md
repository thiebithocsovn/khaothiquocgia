# Câu thực hành 3.7.0 – kế hoạch

**Goal:** Soạn, dán, làm và chấm câu thực hành theo tiêu chí, xem bài ngay khi chấm.
**Architecture:** `noidung` giữ kiểu dữ liệu và cách đọc chữ; `word`, `excel` dùng chung các hàm đó; `truong` giữ tiêu chí đã tích; giao diện tách theo việc.
**Tech Stack:** Go 1.27.5, SQLite, JavaScript thuần; thêm docx-preview 0.4.1, jszip 3.10.2, @aiden0z/pptx-renderer 1.4.0 (đóng gói sẵn, không cần mạng).
**Spec:** docs/superpowers/specs/2026-12-23-cau-thuc-hanh-design.md
**Cách làm:** một người làm lần lượt trong một phiên; người dùng đã duyệt thiết kế và yêu cầu làm đến lúc xuất bản.

## Global Constraints
- Trường mới trong JSON đều `omitempty`. Cột mới của SQLite thêm bằng ALTER TABLE khi mở.
- Nhiều nhất 10 ý, 20 tiêu chí mỗi câu, 5 liên kết mỗi bài; điểm tiêu chí theo bước 0,25.
- Khung xem tệp: `sandbox="allow-scripts"`, CSP `connect-src 'none'`.

## Review Focus
- Tệp Word có liên kết `javascript:` hoặc kèm HTML: không chạy được trong trang giáo viên → việc 5.
- Mở ca 3.6.0 đang chấm dở: điểm cũ còn nguyên, tích thêm được → việc 2.
- Dán cả câu trên một dòng, hoặc tiêu chí quên điểm: nhận đúng hoặc báo đỏ, không im lặng → việc 3.
- Trang học sinh 3.6.0 còn trong bộ nhớ trình duyệt: bị chặn từ lúc vào phòng, không thi thiếu ý → việc 2.
- Tệp hỏng, tệp nén quá lớn, tệp sai đuôi: báo lỗi trong khung xem, vẫn chấm được → việc 5.

## Việc
- [x] 1. `noidung/thuchanh.go`: `TieuChi`, `NopTep/NopLienKet/NopTrucTiep`, `CacLoaiTep`, `DocTieuChi(s) (TieuChi, bool)`, `DocNopBai(s) (nop, loaiTep string, ok bool)`, `CacLienKet(s) []string`; `GonCau`, `KiemTra`, `TronDe`, `ChamDu`.
- [x] 2. `truong`, `trungtam`, `maychu`: cột `dat`; `ChamTieuChi(sbd, cau, diem, dat, nhanXet, nguoi)`; chấm trực tiếp trước khi nộp; chặn trang học sinh cũ (giao diện 370).
- [x] 3. `word.DocDan([]KhoiDan)`, `excel` cột Nộp bài và Tiêu chí, `POST /api/tt/ky/{id}/dan`; mẫu Word, Excel.
- [x] 4. Giao diện soạn (`soan-tay.js`), dán (`dan-cau.js`), trang học sinh.
- [x] 5. `excel.XemBang`, `/xem-tep`, `xem-tep.js`, khung chấm `cham.js`.
- [x] 6. Chạy trọn bằng trình duyệt thật, cả bản cài và bản dùng thử; README; bản 3.7.0.
