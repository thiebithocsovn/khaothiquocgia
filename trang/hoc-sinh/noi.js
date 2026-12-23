// GitHub Pages chỉ phục vụ giao diện. Máy chủ đến từ link, cấu hình chung hoặc lần thi gần nhất.
import { h, thay, hop, datMayChu } from '../tinh/chung.js';
import { cong, congThi, thongTinThi } from '../tinh/cong.js';

const goc = document.getElementById('goc'), q = new URLSearchParams(location.search);
const KHO = 'ktqg.may_chu', TRONG_TRUONG = /^(10|127|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2,3}(:\d{2,5})?$/;
const TEN_MIEN = /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24}$/;
const gon = s => String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
const ma = (q.get('ca') || '').replace(/\D/g, '').slice(0, 6);
let ghi = '', nho = null;
try { ghi = gon((await (await fetch(new URL('../may-chu.json', import.meta.url), { cache: 'no-store' })).json()).dia_chi); } catch { /* mở hướng dẫn tại trường */ }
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
  import('../tinh/thi.js');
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
    h('button.nut.lon', { onclick: () => chuaNoi('', ca, sbd, true) }, 'Nhập địa chỉ khác'));
}

// Khi chưa có máy chủ mặc định, cho chọn máy trước hoặc sau khi điền phiếu.
// Chỉ đưa mã kỳ thi lên URL. Giữ số báo danh ở bộ nhớ của trang.
function chuaNoi(loi, ca = ma, sbd = '', moNgay = false) {
  const { oSbd, oMa, cacO } = thongTinThi(sbd, ca);
  const chonMay = async () => {
    const o = h('input', { name: 'mc', autocomplete: 'off', autocapitalize: 'none', spellcheck: 'false',
      placeholder: 'Ví dụ 192.168.1.10', required: true, autofocus: true });
    const m = await hop({
      ten: 'Kết nối máy chủ của trường', nut: 'Kết nối', huy: 'Quay lại',
      noiDung: [
        h('p', 'Cổng thi chưa kết nối với trường. Hãy nhập địa chỉ do thầy cô cung cấp hoặc mở đường dẫn thầy cô gửi.'),
        h('label.o', 'Địa chỉ máy chủ', o),
      ],
      luu: () => {
        const dia = gon(o.value);
        if (!TRONG_TRUONG.test(dia) && !TEN_MIEN.test(dia)) {
          o.focus();
          throw new Error('Địa chỉ máy chủ chưa đúng. Em kiểm tra lại địa chỉ thầy cô gửi.');
        }
        return dia;
      },
    });
    if (!m) return;
    const u = new URL(location.href);
    if (oMa.value) u.searchParams.set('ca', oMa.value);
    else u.searchParams.delete('ca');
    u.searchParams.delete('mc');
    history.replaceState(null, '', u);
    ketNoi(m, oMa.value, oSbd.value.trim());
  };
  const mau = h('form.xep', { onsubmit: ev => { ev.preventDefault(); chonMay(); } },
    cacO, loi && h('p.bao.loi', { role: 'alert' }, loi), h('button.nut.chinh.lon', { type: 'submit' }, 'Vào thi'));
  thay(goc, congThi(mau, true, false, chonMay));
  if (moNgay) chonMay();
}

// Giữ các đường dẫn giáo viên đã phát trước khi trang chủ chuyển sang cổng thí sinh.
if (!q.has('mc') && !q.has('ca') && (q.has('may') || /^#(dang-ky(-truong)?$|\/)/.test(location.hash))) {
  location.replace(new URL('../giao-vien/', import.meta.url).href + location.search + location.hash);
} else ketNoi(may, ma);
