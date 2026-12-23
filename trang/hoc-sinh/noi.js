// GitHub Pages chỉ phục vụ giao diện. Máy chủ đến từ link, cấu hình chung hoặc lần thi gần nhất.
import { h, thay, datMayChu } from '../phan-mem/tinh/chung.js';
import { cong } from '../phan-mem/tinh/cong.js';

const goc = document.getElementById('goc'), q = new URLSearchParams(location.search);
const KHO = 'ktqg.may_chu', TRONG_TRUONG = /^(10|127|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2,3}(:\d{2,5})?$/;
const TEN_MIEN = /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24}$/;
const gon = s => String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
const ma = (q.get('ca') || '').replace(/\D/g, '').slice(0, 6);
let ghi = '', nho = null;
try { ghi = gon((await (await fetch('../may-chu.json', { cache: 'no-store' })).json()).dia_chi); } catch { /* mở hướng dẫn tại trường */ }
try { nho = JSON.parse(localStorage.getItem(KHO)); } catch { /* chưa có */ }
const trongLink = gon(q.get('mc'));
const may = trongLink || ghi || (nho && Date.now() - nho.luc < 864e5 ? nho.may : '');

function khung(tieuDe, moTa, ...than) {
  thay(goc, cong({ hocSinh: true, trenGitHub: true, docTen: false, tieuDe, moTa, than,
    huongDan: [h('p', 'Ở phòng máy, mở biểu tượng Cổng học sinh của trường. Khi giáo viên mở ca thi, nhập đủ số báo danh, kiểm tra tên và bấm “Vào thi”.')] }));
}

function moThi(m) {
  try { localStorage.setItem(KHO, JSON.stringify({ may: m, luc: Date.now() })); } catch { /* vẫn thi được */ }
  datMayChu('https://' + m);
  import('../phan-mem/tinh/thi.js');
}

function chuaKetNoi() {
  khung('Cổng học sinh', 'Trang GitHub chưa kết nối với trường.',
    h('div.xep',
      h('p.tin-truong', 'Để thi tại trường, em mở biểu tượng ', h('b', 'Cong-hoc-sinh'), ' trên màn hình máy tính phòng thi. Nếu chưa thấy, em báo giám thị.'),
      h('a.nut.chinh.lon', { href: '../phan-mem/hoc-sinh.html' }, 'Dùng thử với số báo danh mẫu'),
      h('p.phu-cong', 'Bản dùng thử chỉ lưu trên trình duyệt này.')));
}

// Hỗ trợ đường dẫn của ca cũ, không đưa số báo danh vào URL.
if (TRONG_TRUONG.test(may)) {
  const den = 'http://' + may + '/hoc-sinh' + (ma ? '?ca=' + ma : '');
  khung('Đang vào phòng thi của trường', 'Hãy kết nối với mạng của trường.', h('a.nut.chinh.lon', { href: den }, 'Tiếp tục'));
  location.replace(den);
} else if (!TEN_MIEN.test(may)) chuaKetNoi();
else if (may === ghi || nho?.may === may) moThi(may);
else khung('Cổng học sinh', 'Xác nhận trường tổ chức thi',
  h('p', 'Chỉ tiếp tục nếu thầy cô đã xác nhận trang ', h('b', may), '.'),
  h('button.nut.chinh.lon', { onclick: () => moThi(may) }, 'Tiếp tục'),
  h('button.nut.lon', { onclick: chuaKetNoi }, 'Quay lại'));
