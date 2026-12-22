// Trang chủ: chọn trang của giáo viên hay của học sinh.
import { $, h, thay, den } from './chung.js';
import { cong } from './cong.js';

// Máy đang có bài thi dở (tắt nhầm trình duyệt, khởi động lại) thì về thẳng trang học sinh để làm tiếp.
let doDang = false;
try { doDang = !!JSON.parse(localStorage.getItem('ktqg.bai'))?.phien; } catch { /* không có */ }

const loi = (chu, lop, duong, ten, y) => h('a.loi-vao.' + lop, { href: duong }, h('i.o-tron', { 'aria-hidden': 'true' }, chu), h('span', h('b', ten), h('span', y)));

const truongMoi = h('p.dong-phu', { hidden: true }, 'Trường chưa có trong hệ thống? ', h('a', { href: '/giao-vien#dang-ky-truong' }, 'Đăng ký trường'));
if (doDang) location.replace(den('/hoc-sinh'));
else thay($('#goc'), cong('chu', [
  h('h1', 'Bạn là giáo viên hay học sinh?'),
  h('nav.hai-loi', { 'aria-label': 'Chọn trang' },
    loi('A', 'gv', '/giao-vien', 'Giáo viên', 'Đăng nhập để ra đề, mở ca thi, theo dõi và chấm điểm'),
    loi('B', 'hs', '/hoc-sinh', 'Học sinh', 'Vào thi bằng số báo danh, lớp và mã ca thi')), truongMoi,
], null, t => { truongMoi.hidden = !t.nhieu_truong; }));
