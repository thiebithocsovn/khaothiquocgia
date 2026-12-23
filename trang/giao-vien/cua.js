// Trang tĩnh chỉ chọn máy chủ. Tài khoản và mật khẩu được nhập trực tiếp trên máy chủ đã chọn.
import { h, thay } from '../phan-mem/tinh/chung.js';
import { hinh } from '../phan-mem/tinh/cong.js';
import { congGv } from '../phan-mem/tinh/cong-gv.js';

const goc = document.getElementById('goc'), KHO = 'ktqg.gv_may_chu';
const dia = d => new URL('../' + d, import.meta.url).href;
const q = new URLSearchParams(location.search);
const TAI = 'https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi-Windows.zip';
const TRONG_TRUONG = /^(localhost|(10|127|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2,3})(:\d{2,5})?$/;
const TEN_MIEN = /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24}$/;
const gon = s => String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
const duong = m => (/^(localhost(:|$)|127\.)/.test(m) ? 'http://' : 'https://') + m + '/giao-vien';

let ghi = '', nho = '';
if (q.has('ca') || q.has('mc')) {
  // Các liên kết đã gửi trước khi có trang chủ chung.
  location.replace(dia('hoc-sinh/') + location.search + location.hash);
} else {
  try { nho = localStorage.getItem(KHO) || ''; } catch { /* trình duyệt chặn */ }
  try {
    const t = await (await fetch(dia('may-chu.json'), { cache: 'no-store' })).json();
    if (TEN_MIEN.test(gon(t.dia_chi))) ghi = gon(t.dia_chi);
  } catch { /* mở trên máy giáo viên */ }
  ve(location.hash === '#dang-ky' || location.hash === '#dang-ky-truong');
}

function ve(ky) {
  const m = ghi || (TRONG_TRUONG.test(nho) || TEN_MIEN.test(nho) ? nho : '');
  const chon = k => {
    if (ky !== k) { history.replaceState(null, '', k ? '#dang-ky' : location.pathname); ve(k); }
  };
  const den = duong(m || 'localhost') + (ky ? location.hash === '#dang-ky-truong' ? '#dang-ky-truong' : '#dang-ky' : '');
  const huongDan = [h('p', 'Mở KhaoThi.exe trên máy tổ chức thi. Đăng nhập rồi chọn “Mở ca thi” ở kỳ thi đã chuẩn bị.'),
    h('p', 'Trên máy học sinh, mở biểu tượng Cổng học sinh của trường. Các em nhập số báo danh và mã kỳ thi, kiểm tra họ tên, lớp rồi vào phòng.'),
    h('a', { href: 'https://github.com/thiebithocsovn/khaothiquocgia#readme' }, 'Hướng dẫn cài đặt')];
  const mau = h('div.xep',
    !m && h('a.nut.chinh.lon', { href: TAI }, hinh('tai'), 'Tải bản Windows'),
    h('p.mo.nho', m ? 'Tiếp tục trên máy chủ của trường tại ' + m + '.' : 'Giải nén và mở KhaoThi.exe trên máy này. Giữ chương trình chạy trong suốt ca thi.'),
    h('a.nut.lon' + (m ? '.chinh' : ''), { href: den }, ky ? 'Tiếp tục đăng ký' : 'Đăng nhập giáo viên', hinh('dong')),
    h('p.phu-cong', h('a', { href: dia('phan-mem/giao-vien.html') }, 'Dùng thử trên một trình duyệt')),
    h('p.phu-cong', ky ? 'Đã có tài khoản? ' : 'Chưa có tài khoản? ', h('button.nut-chu', { type: 'button', onclick: () => chon(!ky) }, ky ? 'Đăng nhập' : 'Đăng ký')));
  thay(goc, congGv(mau, huongDan, () => chon(false), () => chon(true), ky, true));
}
