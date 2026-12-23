// GitHub Pages chỉ phục vụ giao diện. Máy chủ đến từ link, cấu hình chung hoặc lần thi gần nhất.
import { h, thay, datMayChu } from '../phan-mem/tinh/chung.js';
import { cong, congThi, thongTinThi } from '../phan-mem/tinh/cong.js';

const goc = document.getElementById('goc'), q = new URLSearchParams(location.search);
const KHO = 'ktqg.may_chu', TRONG_TRUONG = /^(10|127|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2,3}(:\d{2,5})?$/;
const TEN_MIEN = /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24}$/, QUEN = /\.(trycloudflare\.com|ts\.net)$/;
const gon = s => String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
const ma = (q.get('ca') || '').replace(/\D/g, '').slice(0, 6);
let ghi = '', nho = null;
try { ghi = gon((await (await fetch('../may-chu.json', { cache: 'no-store' })).json()).dia_chi); } catch { /* cho phép nhập địa chỉ */ }
try { nho = JSON.parse(localStorage.getItem(KHO)); } catch { /* chưa có */ }
const trongLink = gon(q.get('mc'));
const may = trongLink || ghi || (nho && Date.now() - nho.luc < 864e5 ? nho.may : '');

function khung(tieuDe, moTa, ...than) {
  thay(goc, cong({ hocSinh: true, trenGitHub: true, docTen: false, tieuDe, moTa, than,
    huongDan: [h('p', 'Chỉ dùng địa chỉ do giáo viên cung cấp. Nếu không rõ địa chỉ máy chủ, hãy xin lại liên kết của kỳ thi.')] }));
}

function moThi(m, sbd) {
  try { localStorage.setItem(KHO, JSON.stringify({ may: m, luc: Date.now() })); } catch { /* vẫn thi được */ }
  datMayChu('https://' + m);
  globalThis.KT_SBD = sbd; // chỉ giữ trong bộ nhớ đến khi biểu mẫu đã kết nối xuất hiện
  if (!trongLink && !ghi) globalThis.KT_DOI_MAY = () => {
    try { localStorage.removeItem(KHO); } catch { /* không sao */ }
    location.reload();
  };
  import('../phan-mem/tinh/thi.js');
}

function ketNoi(m, ca, sbd = '') {
  if (TRONG_TRUONG.test(m)) {
    // Không đưa số báo danh lên URL khi chuyển hẳn sang mạng của trường.
    const den = 'http://' + m + '/hoc-sinh' + (ca ? '?ca=' + ca : '');
    khung('Đang vào phòng thi của trường', 'Hãy kết nối với mạng của trường.', h('a.nut.chinh.lon', { href: den }, 'Tiếp tục'));
    location.replace(den);
  } else if (!TEN_MIEN.test(m)) hoiDiaChi(m ? 'Địa chỉ máy chủ chưa đúng. Em kiểm tra lại liên kết thầy cô gửi.' : '');
  else if (m === ghi || QUEN.test(m) || nho?.may === m) moThi(m, sbd);
  else khung('Kết nối máy chủ thi', 'Xác nhận địa chỉ do giáo viên cung cấp.',
    h('p', 'Chỉ tiếp tục nếu thầy cô đã gửi cho em địa chỉ ', h('b', m), '.'),
    h('button.nut.chinh.lon', { onclick: () => moThi(m, sbd) }, 'Tiếp tục'),
    h('button.nut.lon', { onclick: () => hoiDiaChi('') }, 'Nhập địa chỉ khác'));
}

function hoiDiaChi(loi) {
  const { oSbd, oMa, cacO } = thongTinThi('', ma);
  const o = h('input', { name: 'mc', autocomplete: 'off', autocapitalize: 'none', spellcheck: 'false', placeholder: 'Ví dụ 192.168.1.10' });
  const bao = h('p.bao.loi', { role: 'alert', hidden: !loi }, loi);
  const dia = h('details.chon-may', { open: !!loi }, h('summary', 'Kết nối máy chủ của trường'),
    h('label.o', 'Địa chỉ máy chủ', o, h('small', 'Em có thể mở trực tiếp liên kết thầy cô gửi để bỏ qua bước này.')));
  const gui = ev => {
    ev.preventDefault();
    const m = gon(o.value);
    if (!TRONG_TRUONG.test(m) && !TEN_MIEN.test(m)) {
      bao.textContent = m ? 'Địa chỉ máy chủ chưa đúng.' : 'Chưa kết nối máy chủ. Hãy mở liên kết của thầy cô hoặc nhập địa chỉ máy chủ bên dưới.';
      bao.hidden = false; dia.open = true; o.focus(); return;
    }
    const u = new URL(location.href);
    u.searchParams.set('ca', oMa.value); u.searchParams.delete('mc');
    history.replaceState(null, '', u);
    ketNoi(m, oMa.value, oSbd.value.trim());
  };
  thay(goc, congThi(h('form.xep', { onsubmit: gui }, cacO, bao, dia, h('button.nut.chinh.lon', 'Vào phòng thi')), true, false));
}

ketNoi(may, ma);
