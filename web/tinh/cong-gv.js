import { cong } from './cong.js';

// Cùng một khung cho trang chọn máy chủ và biểu mẫu tại trường.
export function congGv(than, huongDan, dangNhap, dangKy, dangMoKy, trenGitHub = false) {
  return cong({
    than, huongDan, dangNhap, dangKy, dangMoKy, trenGitHub, docTen: !trenGitHub,
    tieuDe: dangMoKy ? 'Đăng ký tài khoản' : trenGitHub ? 'Tổ chức thi' : 'Đăng nhập giáo viên',
    moTa: dangMoKy ? 'Dành cho giáo viên và nhà trường' : trenGitHub ? 'Dùng máy giáo viên làm máy chủ kỳ thi' : 'Dùng tài khoản do nhà trường cấp hoặc duyệt',
  });
}
