import { cong } from './cong.js';

// Cùng một khung cho trang chọn máy chủ và biểu mẫu tại trường.
export function congGv(than, huongDan, dangNhap, dangKy, dangMoKy, trenGitHub = false) {
  return cong({
    than, huongDan, dangNhap, dangKy, dangMoKy, trenGitHub, docTen: !trenGitHub,
    tieuDe: dangMoKy ? 'Đăng ký tài khoản' : 'Chào mừng trở lại',
    moTa: dangMoKy ? 'Dành cho giáo viên và nhà trường' : 'Không gian dành cho giáo viên và quản trị viên',
  });
}
