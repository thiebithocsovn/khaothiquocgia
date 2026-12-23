// Trang tĩnh chỉ chọn máy chủ. Tài khoản và mật khẩu được nhập trực tiếp trên máy chủ đã chọn.
import { h, thay } from '../phan-mem/tinh/chung.js';
import { oNhap } from '../phan-mem/tinh/cong.js';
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
  } catch { /* cho phép tự nhập địa chỉ */ }
  ve(location.hash === '#dang-ky' || location.hash === '#dang-ky-truong');
}

function ve(ky, dc = ghi || nho) {
  const o = h('input', { name: 'dc', required: true, autocomplete: 'off', autocapitalize: 'none', spellcheck: 'false',
    placeholder: 'Địa chỉ máy chủ của trường', value: dc, 'aria-describedby': 'goi-y' });
  const nhoMay = h('input', { type: 'checkbox', checked: !!nho });
  const loi = h('p.bao.loi', { role: 'alert', hidden: true });
  const chon = k => {
    if (ky !== k) { history.replaceState(null, '', k ? '#dang-ky' : location.pathname); ve(k, o.value); }
    goc.querySelector('input')?.focus();
  };
  const gui = ev => {
    ev.preventDefault();
    const m = gon(o.value);
    if (!TRONG_TRUONG.test(m) && !TEN_MIEN.test(m)) {
      loi.textContent = 'Kiểm tra lại địa chỉ máy chủ, ví dụ 192.168.1.10 hoặc thi.tentruong.edu.vn.';
      loi.hidden = false; o.focus(); return;
    }
    try { if (nhoMay.checked) localStorage.setItem(KHO, m); else localStorage.removeItem(KHO); } catch { /* vẫn đi tiếp được */ }
    location.assign(duong(m) + (ky ? location.hash === '#dang-ky-truong' ? '#dang-ky-truong' : '#dang-ky' : ''));
  };
  const huongDan = [h('p', 'Trên máy mở KhaoThi.exe, nhập localhost. Nếu dùng máy khác, nhập địa chỉ do quản trị trường cung cấp.'),
    h('p', 'Chọn Đăng nhập hoặc Đăng ký để đến máy chủ. Chỉ nhập mật khẩu khi đã kiểm tra đúng địa chỉ trường.'),
    h('a', { href: 'https://github.com/thiebithocsovn/khaothiquocgia#readme' }, 'Hướng dẫn cài đặt')];
  const mau = h('form.xep', { onsubmit: gui },
    oNhap('Địa chỉ máy chủ của trường', 'chu', o),
    h('p.mo.nho', { id: 'goi-y' }, 'Nhập địa chỉ của trường hoặc ', h('button.nut-chu', { type: 'button', onclick: () => { o.value = 'localhost'; o.focus(); } }, 'dùng máy này'), ' nếu đã mở KhaoThi.exe.'),
    h('label.ghi-nho', nhoMay, 'Ghi nhớ địa chỉ máy chủ'), loi,
    h('button.nut.chinh.lon', ky ? 'Tiếp tục đăng ký' : 'Đăng nhập'),
    h('a.nut.lon', { href: dia('phan-mem/giao-vien.html') }, 'Dùng thử trên trình duyệt'),
    h('p.phu-cong', 'Chưa có máy chủ? ', h('a', { href: TAI }, 'Tải bản Windows')),
    h('p.phu-cong', ky ? 'Đã có tài khoản? ' : 'Chưa có tài khoản? ', h('button.nut-chu', { type: 'button', onclick: () => chon(!ky) }, ky ? 'Đăng nhập' : 'Đăng ký')));
  thay(goc, congGv(mau, huongDan, () => chon(false), () => chon(true), ky, true));
}
