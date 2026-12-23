# Trang soạn ca thi 3.6.0 – kế hoạch

**Goal:** Trang soạn ca thi một trang, thêm ba loại câu, phiếu nộp bài, và một nguồn dữ liệu chung cho localhost và GitHub.
**Architecture:** `noidung` giữ kiểu dữ liệu và cách chấm; `trungtam` lưu bản nháp có số phiên bản; `truong` giữ bài làm, tệp nộp, điểm tay; `maychu` nối các phần; `web/tinh/soan-*.js` là giao diện.
**Tech Stack:** Go 1.27.5, SQLite (ncruces), JavaScript thuần, không thêm thư viện.
**Spec:** docs/superpowers/specs/2026-12-23-trang-soan-ca-thi-design.md

## Global Constraints
- Mọi trường mới trong JSON đều `omitempty`/`omitzero`; dữ liệu cũ thiếu trường thì chạy như 3.5.0.
- Đường `/api/ts/*` và `/api/trang-chu` giữ tương thích ngược.
- Một câu trả lời tối đa 20.000 byte; một tệp nộp tối đa 10 MB, một câu tối đa 5 tệp.

## Review Focus
- Mở dữ liệu 3.5.0 bằng bản mới: ca cũ vẫn chấm ra đúng điểm cũ → kiểm ở việc 1, 3.
- Hai cửa sổ sửa cùng lúc: không mất trường nào → việc 2.
- Học sinh nộp tệp khi mạng chập chờn: không có tệp thì không báo đã làm → việc 3, 6.
- Dán HTML lạ vào đề: không chạy được mã → việc 1.
- Hai trạm in cùng bật: mỗi em một phiếu → việc 4.

## Việc
- [ ] 1. `noidung`: `CaiDat`, `PhieuNop`, loại GN/TL/TH, `LamSach(html) string`, `ChamDu(da, traLoi, tay, cd) KetQuaCham`; `ChamBai` giữ nguyên. Test: `noidung_test.go`.
- [ ] 2. `trungtam`: cột `cai_dat`, `ban`; `SuaMot`, `LuuCau`, `XoaCau`, `ChuyenCau`, `ThemCauHoi`; `SanSang(k)`. Test: sửa song song, xung đột câu, nâng cấp dữ liệu cũ.
- [ ] 3. `truong`: bảng `tep_nop`, `diem_tay`, `phieu_in`; `NopTep`, `ChamTay`, `BaiCham`, `NhanIn`, `MoDapAnDeIn`; chép sang máy dự phòng. Test: tệp, điểm tay, in không trùng, bản sao.
- [ ] 4. `maychu`: đường mới, chặn mở ca khi còn lỗi, xác nhận cảnh báo, link sâu GitHub. Test: `soan_test.go`.
- [ ] 5. `excel`, `word`: đọc và viết file mẫu cho sáu loại câu. Test: vòng đọc – viết, công thức, đánh số tự động.
- [ ] 6. Giao diện: trang soạn, trang học sinh, chấm tay, phiếu A4, trạm in, trang GitHub.
- [ ] 7. Chạy trọn bằng trình duyệt thật; dựng trang GitHub; đóng gói bản Windows.
