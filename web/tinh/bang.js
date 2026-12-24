// Phần chung của các bảng quản trị: ảnh chữ, danh sách việc thả xuống, thẻ mật khẩu tạm, tìm không dấu.
// Dùng ở trang giáo viên của máy chủ và trang quản trị trung tâm trên Vercel.
import { h, ngay } from './chung.js';
import { hinh } from './cong.js';

export const khongDau = s => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/g, 'd').replace(/Đ/g, 'D').toLowerCase();
const chuDau = ten => { const t = ten.trim().split(/\s+/); return ((t.length > 1 ? t.at(-2)[0] : '') + t.at(-1)[0]).toUpperCase(); };
const mauTen = ten => [...ten].reduce((s, c) => (s * 31 + c.codePointAt(0)) >>> 0, 7) % 6;
export const anhChu = t => h('span.anh-chu.m' + mauTen(t.ten), { 'aria-hidden': 'true' }, chuDau(t.ten));
export const vaoLuc = t => { // cách nói gần gũi cho lần đăng nhập gần nhất
  if (!t.vao_luc) return 'Chưa đăng nhập';
  const p = (Date.now() - t.vao_luc) / 6e4;
  return p < 1 ? 'Vừa xong' : p < 60 ? `${Math.floor(p)} phút trước` : p < 1440 ? `${Math.floor(p / 60)} giờ trước` : p < 43200 ? `${Math.floor(p / 1440)} ngày trước` : ngay(t.vao_luc);
};
export const theMatKhau = (dn, mk) => h('div.the-mk', h('span.mo', 'Tên đăng nhập'), h('b', dn), h('span.mo', 'Mật khẩu tạm'), h('b.so', mk));
export const NHAC_MK = 'Mật khẩu này chỉ hiện một lần. Người nhận đăng nhập xong phải đặt mật khẩu mới rồi mới dùng tiếp được.';

// Danh sách việc thả xuống cạnh nút bấm. Bấm ra ngoài, phím Esc, hoặc cuộn làm nút chạy khỏi chỗ cũ thì đóng.
export function moMenu(nut, viec) {
  document.querySelector('.menu-tha')?.dong();
  const m = h('div.menu-tha', { role: 'menu' }, viec.filter(Boolean).map(v => v === '-' ? h('hr') : h('button' + (v.nguy ? '.nguy' : ''), { type: 'button', role: 'menuitem', onclick: () => { m.dong(); v.lam(); } }, hinh(v.hinh), v.ten)));
  const ngoai = ev => { if (!m.contains(ev.target) && !nut.contains(ev.target)) m.dong(); };
  const cuon = () => { if (Math.abs(nut.getBoundingClientRect().top - r.top) > 24) m.dong(); };
  const phim = ev => {
    if (ev.key === 'Escape') { m.dong(); nut.focus(); }
    const d = { ArrowDown: 1, ArrowUp: -1 }[ev.key]; if (!d) return;
    ev.preventDefault();
    const ds = [...m.querySelectorAll('button')], i = ds.indexOf(document.activeElement);
    ds[(i + d + ds.length) % ds.length].focus();
  };
  m.dong = () => { m.remove(); nut.setAttribute('aria-expanded', 'false'); removeEventListener('pointerdown', ngoai, true); removeEventListener('keydown', phim, true); removeEventListener('scroll', cuon, true); removeEventListener('hashchange', m.dong); };
  document.body.append(m);
  const r = nut.getBoundingClientRect(), k = m.getBoundingClientRect();
  m.style.left = Math.max(8, Math.min(innerWidth - k.width - 8, r.right - k.width)) + 'px';
  m.style.top = (r.bottom + 6 + k.height > innerHeight ? Math.max(8, r.top - 6 - k.height) : r.bottom + 6) + 'px';
  nut.setAttribute('aria-expanded', 'true');
  addEventListener('pointerdown', ngoai, true); addEventListener('keydown', phim, true); addEventListener('scroll', cuon, true); addEventListener('hashchange', m.dong);
  m.querySelector('button')?.focus({ preventScroll: true });
}
