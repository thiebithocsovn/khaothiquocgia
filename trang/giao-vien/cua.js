// Trang tĩnh chỉ chọn máy chủ. Tài khoản và mật khẩu được nhập trực tiếp trên máy chủ đã chọn.
import { h, thay } from '../tinh/chung.js';
import { hinh } from '../tinh/cong.js';
import { congGv } from '../tinh/cong-gv.js';

const goc = document.getElementById('goc'), KHO = 'ktqg.gv_may_chu';
const dia = d => new URL('../' + d, import.meta.url).href;
const q = new URLSearchParams(location.search);
const TAI = 'https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi.exe';
const TRONG_TRUONG = /^(localhost|(10|127|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2,3})(:\d{2,5})?$/;
const TEN_MIEN = /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24}$/;
const gon = s => String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
const goc_may = m => (/^(localhost(:|$)|127\.)/.test(m) ? 'http://' : 'https://') + m;
const duong = m => goc_may(m) + '/giao-vien';
// Link sâu như #/thi/… được chuyển nguyên sang máy chủ của trường, nên mở từ GitHub hay từ localhost đều vào đúng ca thi đó.
const sau = () => /^#\/[\w\/-]{1,80}$/.test(location.hash) ? location.hash : '';

let ghi = '', nho = '', la = ''; // la: địa chỉ trong link mà trang này chưa biết, phải hỏi lại trước khi dẫn đi
if (q.has('ca') || q.has('mc')) {
  // Các liên kết đã gửi trước khi có trang chủ chung.
  location.replace(dia('hoc-sinh/') + location.search + location.hash);
} else {
  try { nho = localStorage.getItem(KHO) || ''; } catch { /* trình duyệt chặn */ }
  try {
    const t = await (await fetch(dia('may-chu.json'), { cache: 'no-store' })).json();
    if (TEN_MIEN.test(gon(t.dia_chi))) ghi = gon(t.dia_chi);
  } catch { /* mở trên máy giáo viên */ }
  const trongLink = gon(q.get('may'));
  if (TEN_MIEN.test(trongLink) && trongLink !== ghi && trongLink !== nho) la = trongLink;
  else if (trongLink && trongLink === nho) ghi = nho;
  ve(location.hash === '#dang-ky' || location.hash === '#dang-ky-truong');
}

// Hỏi máy chủ của trường có đang mở không. Chỉ hỏi được địa chỉ Internet; localhost thì trình duyệt không cho trang này hỏi.
async function tham(m, noi, tiep) {
  const huy = new AbortController(), het = setTimeout(() => huy.abort(), 9000);
  try {
    const r = await fetch(goc_may(m) + '/api/trang-chu', { cache: 'no-store', credentials: 'omit', signal: huy.signal });
    if (!r.ok) throw new Error();
    await r.json();
    if (!noi.isConnected) return;
    tiep?.();
  } catch {
    if (noi.isConnected) noi.hidden = false;
  } finally { clearTimeout(het); }
}

function hoiMayLa(ky) {
  const mau = h('div.xep', h('p', 'Link này dẫn đến máy chủ ', h('b', la), '. Trang GitHub chưa biết địa chỉ này.'),
    h('p.bao.canh', 'Chỉ tiếp tục nếu đây đúng là máy chủ của trường. Thầy cô sẽ nhập mật khẩu ở đó.'),
    h('button.nut.chinh.lon', { type: 'button', onclick: () => { ghi = la; la = ''; try { localStorage.setItem(KHO, ghi); } catch { /* không nhớ cũng được */ } ve(ky); } }, 'Đúng, tiếp tục'),
    h('button.nut.lon', { type: 'button', onclick: () => { la = ''; ve(ky); } }, 'Không phải'));
  thay(goc, congGv(mau, [h('p', 'Hỏi quản trị của trường địa chỉ đúng của máy chủ thi.')], () => {}, () => {}, ky, true));
}

function ve(ky) {
  if (la) return hoiMayLa(ky);
  const m = ghi || (TRONG_TRUONG.test(nho) || TEN_MIEN.test(nho) ? nho : '');
  const chon = k => {
    if (ky !== k) { history.replaceState(null, '', k ? '#dang-ky' : location.pathname); ve(k); }
  };
  const den = duong(m || 'localhost') + (ky ? location.hash === '#dang-ky-truong' ? '#dang-ky-truong' : '#dang-ky' : sau());
  const noi = h('p.bao.loi', { role: 'alert', hidden: true }, 'Chưa kết nối được với trường. Vui lòng thử lại sau.');
  const huongDan = [h('p', 'Mở KhaoThi.exe trên máy tổ chức thi. Đăng nhập rồi chọn “Mở ca thi” ở kỳ thi đã chuẩn bị.'),
    h('p', 'Trên máy học sinh, mở biểu tượng Cổng học sinh của trường. Các em nhập số báo danh và mã kỳ thi, kiểm tra họ tên, lớp rồi vào phòng.'),
    h('p', h('a', { href: TAI }, 'Tải KhaoThi.exe'), ' · ',
      h('a', { href: 'https://github.com/thiebithocsovn/khaothiquocgia#readme' }, 'Hướng dẫn cài đặt'))];
  const mau = h('div.xep',
    TEN_MIEN.test(m) && noi,
    h('a.nut.chinh.lon', { href: den }, ky ? 'Tiếp tục đăng ký' : sau() ? 'Mở ca thi này' : 'Đăng nhập giáo viên', hinh('dong')),
    h('p.phu-cong', ky ? 'Đã có tài khoản? ' : 'Chưa có tài khoản? ', h('button.nut-chu', { type: 'button', onclick: () => chon(!ky) }, ky ? 'Đăng nhập' : 'Đăng ký')));
  thay(goc, congGv(mau, huongDan, () => chon(false), () => chon(true), ky, true));
  if (TEN_MIEN.test(m)) {
    tham(m, noi, sau() && !ky ? () => location.replace(den) : null); // máy đang mở thì vào thẳng ca thi
  }
}
