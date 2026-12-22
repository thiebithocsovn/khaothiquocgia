// Trang học sinh trên GitHub: tìm máy chủ thi rồi mở phần làm bài. Trang chỉ chứa giao diện, đề và bài làm đi thẳng
// giữa trình duyệt này và máy chủ thi, không qua GitHub.
//
// Máy chủ ở đâu, theo thứ tự: địa chỉ trong link giáo viên gửi (mc=), địa chỉ ghi ở may-chu.json, địa chỉ vừa dùng hôm nay.
const goc = document.getElementById('goc'), q = new URLSearchParams(location.search);
const KHO = 'ktqg.may_chu', TRONG_TRUONG = /^(10|127|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2,3}(:\d{2,5})?$/;
const TEN_MIEN = /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24}$/, QUEN = /\.(trycloudflare\.com|ts\.net)$/;
const gon = s => String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
const e = (the, tt = {}, ...con) => { const x = Object.assign(document.createElement(the), tt); x.append(...con); return x; };
const khung = (...con) => goc.replaceChildren(e('main', { className: 'giua' }, e('div', { className: 'to xep' }, ...con)));

let ghi = '';
try { ghi = gon((await (await fetch('../may-chu.json?t=' + Date.now(), { cache: 'no-store' })).json()).dia_chi); } catch { /* mất mạng hoặc chưa ghi */ }
let nho = null;
try { nho = JSON.parse(localStorage.getItem(KHO)); } catch { /* chưa có */ }
const trongLink = gon(q.get('mc'));
const may = trongLink || ghi || (nho && Date.now() - nho.luc < 864e5 ? nho.may : '');

if (TRONG_TRUONG.test(may)) sangMayTrongTruong(may);
else if (!TEN_MIEN.test(may)) hoiDiaChi(may ? 'Link này ghi sai địa chỉ máy chủ thi. Xin thầy cô gửi lại link.' : '');
else if (may === ghi || QUEN.test(may) || nho?.may === may) moThi(may);
else khung(e('h1', {}, 'Nối tới máy chủ thi?'), e('p', {}, 'Link này mở bài thi từ máy chủ ', e('b', {}, may), '. Chỉ tiếp tục nếu link do thầy cô của em gửi.'), e('button', { className: 'nut chinh lon', onclick: () => moThi(may) }, 'Tiếp tục'));

function moThi(m) {
  try { localStorage.setItem(KHO, JSON.stringify({ may: m, luc: Date.now() })); } catch { /* vẫn thi được */ }
  globalThis.KT_MAY_CHU = 'https://' + m;
  // Địa chỉ nhớ từ lần trước có thể đã đổi: không nối được thì trang vào thi cho nhập địa chỉ khác.
  if (!trongLink && !ghi) globalThis.KT_DOI_MAY = () => { try { localStorage.removeItem(KHO); } catch { /* không sao */ } location.reload(); };
  import('../phan-mem/tinh/thi.js');
}

// Máy chủ chỉ có địa chỉ trong mạng của trường: trình duyệt không cho trang https gọi thẳng sang http, nên chuyển hẳn sang đó.
function sangMayTrongTruong(m) {
  const ca = (q.get('ca') || '').replace(/\D/g, ''), den = `http://${m}/hoc-sinh${ca ? '?ca=' + ca : ''}`;
  khung(e('h1', {}, 'Đang vào phòng thi của trường'), e('p', {}, 'Máy của em phải đang dùng mạng của trường.'), e('a', { className: 'nut chinh lon', href: den }, 'Bấm vào đây nếu trang không tự chuyển'));
  location.replace(den);
}

function hoiDiaChi(loi) {
  const o = e('input', { name: 'mc', required: true, autocomplete: 'off', autocapitalize: 'none', spellcheck: false, placeholder: '192.168.1.10' });
  khung(e('h1', {}, 'Mở bằng link thầy cô gửi'), ...(loi ? [e('p', { className: 'bao loi' }, loi)] : []),
    e('p', {}, 'Mỗi ca thi có một link riêng, giáo viên gửi trước giờ thi. Mở link đó là vào đúng máy chủ thi của trường em.'),
    e('form', { className: 'xep', onsubmit: ev => { ev.preventDefault(); const u = new URL(location.href); u.searchParams.set('mc', gon(o.value)); location.href = u; } },
      e('label', { className: 'o' }, 'Hoặc nhập địa chỉ máy chủ thi', o, e('small', {}, 'Hỏi thầy cô nếu em không có link.')), e('button', { className: 'nut chinh lon' }, 'Tiếp tục')),
    e('p', { className: 'mo' }, 'Chưa quen làm bài trên máy? ', e('a', { href: '../thu/' }, 'Làm thử 5 câu')));
}
