// Khung chung của trang chủ và hai trang đăng nhập: tên trường, một thẻ trắng, thông báo, dòng hỗ trợ.
import { h, api, WEB, MAY_CHU } from './chung.js';

let nho = {};
const KHO = 'ktqg.' + (WEB?.kho || '') + 'truong';
try { nho = JSON.parse(localStorage.getItem(KHO)) || {}; } catch { /* chưa có */ }

// Giữ lại lần đọc trước, để máy chủ chưa kịp trả lời thì trang vẫn hiện đúng tên trường.
export async function docTruong() {
  try { nho = await api('/api/trang-chu'); try { localStorage.setItem(KHO, JSON.stringify(nho)); } catch { /* đầy */ } } catch { /* mất mạng: dùng bản đã nhớ */ }
  return nho;
}

// vai: 'chu' | 'hoc-sinh' | 'giao-vien'. than: nội dung chính. ghiChu: phần bên cạnh, dưới thông báo của trường.
// khiCo(t): gọi khi máy chủ vừa trả lời, t cho biết máy chủ có nhận nhiều trường không.
export function cong(vai, than, ghiChu, khiCo) {
  const ten = h('b'), dong = h('span'), bao = h('section.tin', { hidden: true }, h('h2', 'Thông báo'), h('p.chu-bao')), hoTro = h('footer', { hidden: true });
  const phu = h('aside', bao, ghiChu);
  const dat = t => {
    ten.textContent = t.ten_truong || 'Thi trên máy tính';
    dong.textContent = t.ten_truong ? 'Thi trên máy tính' : ''; dong.hidden = !t.ten_truong;
    bao.lastChild.textContent = t.thong_bao || ''; bao.hidden = !t.thong_bao;
    hoTro.replaceChildren('Cần hỗ trợ: ', h('b', t.ho_tro || '')); hoTro.hidden = !t.ho_tro;
    phu.hidden = bao.hidden && !ghiChu;
    document.title = { chu: 'Trang chủ', 'hoc-sinh': 'Học sinh vào thi', 'giao-vien': 'Giáo viên' }[vai] + (t.ten_truong ? ', ' + t.ten_truong : '');
  };
  dat(nho); docTruong().then(t => { dat(t); khiCo?.(t); });
  return h('div.cong.cong-' + vai,
    h('header', h('span.hieu', h('i', { 'aria-hidden': 'true' }), h('span', ten, dong)), vai !== 'chu' && h('a', { href: MAY_CHU ? '../' : '/', target: WEB && '_top' }, 'Trang chủ')),
    h('main', h('div.the-cong', h('div.than-cong', than), phu)), hoTro);
}
