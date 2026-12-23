// GitHub Pages chỉ phục vụ giao diện. Máy chủ đến từ link, cấu hình chung hoặc lần thi gần nhất.
import { h, thay, datMayChu } from '../phan-mem/tinh/chung.js';
import { cong, congThi, thongTinThi } from '../phan-mem/tinh/cong.js';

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
    huongDan: [h('p', 'Chỉ dùng địa chỉ do thầy cô cung cấp. Không rõ địa chỉ máy chủ thì xin lại link của kỳ thi.')] }));
}

function moThi(m, sbd) {
  try { localStorage.setItem(KHO, JSON.stringify({ may: m, luc: Date.now() })); } catch { /* vẫn thi được */ }
  datMayChu('https://' + m);
  globalThis.KT_SBD = sbd; // chỉ giữ trong bộ nhớ đến khi biểu mẫu đã kết nối xuất hiện
  // Địa chỉ nhớ từ lần trước có thể đã đổi: không nối được thì cho nhập địa chỉ khác.
  if (!trongLink && !ghi) globalThis.KT_DOI_MAY = () => {
    try { localStorage.removeItem(KHO); } catch { /* không sao */ }
    location.reload();
  };
  import('../phan-mem/tinh/thi.js');
}

function ketNoi(m, ca, sbd = '') {
  if (TRONG_TRUONG.test(m)) {
    // Trình duyệt không cho trang https gọi sang http, nên chuyển hẳn vào mạng của trường. Không đưa số báo danh lên URL.
    const den = 'http://' + m + '/hoc-sinh' + (ca ? '?ca=' + ca : '');
    khung('Đang vào phòng thi của trường', 'Máy của em phải đang dùng mạng của trường.', h('a.nut.chinh.lon', { href: den }, 'Tiếp tục'));
    location.replace(den);
  } else if (!TEN_MIEN.test(m)) chuaNoi(m ? 'Địa chỉ máy chủ chưa đúng. Em kiểm tra lại link thầy cô gửi.' : '');
  else if (m === ghi || nho?.may === m) moThi(m, sbd);
  else khung('Kết nối máy chủ thi', 'Xác nhận trường tổ chức thi',
    h('p', 'Chỉ tiếp tục nếu thầy cô đã gửi cho em địa chỉ ', h('b', m), '.'),
    h('button.nut.chinh.lon', { onclick: () => moThi(m, sbd) }, 'Tiếp tục'),
    h('button.nut.lon', { onclick: () => chuaNoi('') }, 'Nhập địa chỉ khác'));
}

// Danh sách học sinh nằm ở máy chủ của trường, nên chưa nối máy chủ thì chưa thể hiện họ tên.
function chuaNoi(loi) {
  const { oSbd, oMa, phieu, hien, cacO } = thongTinThi('', ma);
  const o = h('input', { name: 'mc', autocomplete: 'off', autocapitalize: 'none', spellcheck: 'false', placeholder: 'Ví dụ 192.168.1.10' });
  const bao = h('p.bao.loi', { role: 'alert', hidden: !loi }, loi);
  const dia = h('details.chon-may', { open: true }, h('summary', 'Kết nối máy chủ của trường'), h('label.o', 'Địa chỉ máy chủ', o, h('small', 'Hỏi thầy cô, hoặc mở link thầy cô gửi để bỏ qua bước này.')));
  hien('Trang này chưa nối với máy chủ của trường nên chưa tra được họ tên. Nhập địa chỉ máy chủ ở dưới rồi bấm “Kết nối”.');
  phieu.append(h('p', { style: 'margin-top:6px' }, 'Muốn xem thử? ', h('a', { href: '../phan-mem/hoc-sinh.html' }, 'Mở bản dùng thử')));
  const gui = ev => {
    ev.preventDefault();
    const m = gon(o.value);
    if (!TRONG_TRUONG.test(m) && !TEN_MIEN.test(m)) {
      bao.textContent = m ? 'Địa chỉ máy chủ chưa đúng.' : 'Em chưa nhập địa chỉ máy chủ.';
      bao.hidden = false; dia.open = true; o.focus(); return;
    }
    const u = new URL(location.href);
    u.searchParams.set('ca', oMa.value); u.searchParams.delete('mc');
    history.replaceState(null, '', u);
    ketNoi(m, oMa.value, oSbd.value.trim());
  };
  thay(goc, congThi(h('form.xep', { onsubmit: gui }, cacO, phieu, dia, bao, h('button.nut.chinh.lon', 'Kết nối')), true, false));
}

ketNoi(may, ma);
