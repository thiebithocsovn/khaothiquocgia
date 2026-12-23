// Trang chủ và /hoc-sinh/ dùng chung một phiếu. Không gửi số báo danh trong URL.
import { h, thay, datMayChu } from '../tinh/chung.js';
import { cong, congThi, thongTinThi } from '../tinh/cong.js';

const goc = document.getElementById('goc'), q = new URLSearchParams(location.search);
const KHO = 'ktqg.may_chu';
const TRONG_TRUONG = /^(localhost|((10|127)\.\d{1,3}|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2})(:\d{1,5})?$/;
// Trang này nằm ở hai nơi. Link thầy cô gửi có thể mang địa chỉ nơi kia, đó không phải máy chủ của trường.
const TRANG = [location.host, 'thiebithocsovn.github.io', 'khaothiso.vercel.app'];
const TEN_MIEN = /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24}$/;
const gon = s => String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
const maCa = s => (s || '').replace(/\D/g, '').slice(0, 6);
const ma = maCa(q.get('ca'));
let ghi = '', nho = '', dangThi = '';
try { ghi = gon((await (await fetch(new URL('../may-chu.json', import.meta.url), { cache: 'no-store' })).json()).dia_chi); } catch { /* nhập tại trường */ }
try {
  const cu = JSON.parse(localStorage.getItem(KHO));
  if (cu && Date.now() - cu.luc < 864e5) nho = gon(cu.may);
  const bai = JSON.parse(localStorage.getItem('ktqg.bai'));
  if (bai?.phien && bai.url?.startsWith('https://') && TEN_MIEN.test(gon(bai.url))) dangThi = gon(bai.url);
} catch { /* chưa có */ }
const trongLink = gon(q.get('mc'));
const may = trongLink || dangThi || ghi || nho;

function khung(tieuDe, moTa, ...than) {
  thay(goc, cong({ hocSinh: true, trenGitHub: true, docTen: false, tieuDe, moTa, than,
    huongDan: [h('p', 'Chỉ dùng địa chỉ do thầy cô cung cấp. Nếu chưa có địa chỉ, hãy hỏi giám thị.')] }));
}

// Mạng nội bộ cần chuyển sang trang của trường trước khi học sinh nhập số báo danh.
function vaoMangTruong(m, ca) {
  const den = 'http://' + m + '/hoc-sinh' + (ca ? '?ca=' + ca : '');
  khung('Đang kết nối với trường', 'Hãy dùng mạng của trường.', h('a.nut.chinh.lon', { href: den }, 'Tiếp tục'));
  location.replace(den);
}

async function moThi(m, phieu) {
  const ca = phieu?.oMa.value || ma;
  const doiMay = () => {
    try { localStorage.removeItem(KHO); } catch { /* không sao */ }
    const u = new URL(location.href);
    u.searchParams.delete('mc');
    u.searchParams.set('doi-may', '1');
    location.replace(u);
  };
  if (q.has('doi-may') || phieu) {
    const u = new URL(location.href);
    u.searchParams.delete('doi-may');
    u.searchParams.delete('mc');
    if (ca) u.searchParams.set('ca', ca);
    history.replaceState(null, '', u);
  }
  datMayChu('https://' + m);
  // Truyền chính các ô vừa nhập trong bộ nhớ, không tạo phiếu đăng nhập thứ hai.
  globalThis.KT_PHIEU = phieu;
  globalThis.KT_DOI_MAY = doiMay;
  globalThis.KT_NHO_MAY = () => {
    try { localStorage.setItem(KHO, JSON.stringify({ may: m, luc: Date.now() })); } catch { /* vẫn thi được */ }
  };
  try {
    await import('../tinh/thi.js');
  } catch {
    khung('Chưa tải được cổng thi', 'Kiểm tra kết nối mạng rồi thử lại.',
      h('button.nut.chinh.lon', { onclick: () => location.reload() }, 'Tải lại'));
  }
}

// Chấp nhận địa chỉ trường hoặc cả đường dẫn ca thi do giáo viên gửi.
function docDiaChi(chu) {
  try {
    if (!chu || /\s/.test(chu)) return {};
    const host = chu.replace(/^https?:\/\//i, '').split(/[/?#]/)[0].toLowerCase();
    const u = new URL(/^https?:\/\//i.test(chu) ? chu : 'https://' + chu);
    if (u.username || u.password || (TRONG_TRUONG.test(u.host) && !TRONG_TRUONG.test(host))) return {};
    const congChung = TRANG.includes(u.host);
    const dia = congChung ? gon(u.searchParams.get('mc')) || ghi : u.host;
    const ca = maCa(u.searchParams.get('ca'));
    if (TEN_MIEN.test(dia)) return { dia, ca };
    if (TRONG_TRUONG.test(dia)) return { dia: new URL('http://' + dia).host, ca };
  } catch { /* nhập chưa đủ */ }
  return {};
}

function chuaNoi(loi = '') {
  const phieu = thongTinThi('', ma);
  const { oSbd, oMa, cacO } = phieu;
  const o = h('input', { name: 'mc', autocomplete: 'off', autocapitalize: 'none', spellcheck: 'false',
    placeholder: 'Dán link thi hoặc nhập địa chỉ trường', required: true });
  const bao = h('p.bao.loi', { role: 'alert', hidden: !loi }, loi);
  const nut = h('button.nut.chinh.lon', { type: 'submit' }, 'Đăng nhập');
  const capNhat = () => {
    const { dia, ca } = docDiaChi(o.value.trim());
    const noiBo = TRONG_TRUONG.test(dia);
    if (ca?.length === 6) oMa.value = ca;
    for (const nhan of cacO) nhan.hidden = noiBo;
    oMa.disabled = oSbd.disabled = !dia || noiBo;
    nut.textContent = noiBo ? 'Kết nối với trường' : 'Đăng nhập';
    mau.classList.toggle('noi-bo', noiBo);
  };
  const gui = ev => {
    ev.preventDefault();
    if (nut.disabled) return;
    const { dia } = docDiaChi(o.value.trim());
    if (!dia) {
      bao.textContent = 'Em kiểm tra lại địa chỉ hoặc đường dẫn thầy cô gửi.';
      bao.hidden = false; o.focus(); return;
    }
    if (TRONG_TRUONG.test(dia)) return vaoMangTruong(dia, oMa.value);
    if (oSbd.disabled || oMa.disabled) { capNhat(); oSbd.focus(); return; }
    nut.disabled = true; nut.textContent = 'Đang kết nối…';
    o.readOnly = oSbd.readOnly = oMa.readOnly = true;
    moThi(dia, phieu);
  };
  const mau = h('form.xep', { onsubmit: gui },
    h('label.o', h('span', 'Máy chủ của trường'), o), bao, cacO, nut);
  o.addEventListener('input', () => { bao.hidden = true; capNhat(); });
  capNhat();
  thay(goc, congThi(mau, true, false));
}

if (!q.has('mc') && !q.has('ca') && (q.has('may') || /^#(dang-ky(-truong)?$|\/)/.test(location.hash))) {
  location.replace(new URL('../giao-vien/', import.meta.url).href + location.search + location.hash);
} else if (dangThi && (!trongLink || trongLink === dangThi)) moThi(dangThi);
else if (q.has('doi-may')) chuaNoi();
else if (TRONG_TRUONG.test(may)) vaoMangTruong(may, ma);
else if (!TEN_MIEN.test(may)) chuaNoi(may ? 'Địa chỉ máy chủ chưa đúng. Em kiểm tra lại link thầy cô gửi.' : '');
else if (may === ghi || may === nho) moThi(may);
else khung('Kết nối với trường', 'Xác nhận địa chỉ trước khi nhập thông tin.',
  h('p', 'Chỉ tiếp tục nếu thầy cô đã gửi cho em địa chỉ ', h('b', may), '.'),
  h('button.nut.chinh.lon', { onclick: () => moThi(may) }, 'Tiếp tục'),
  h('button.nut.lon', { onclick: () => chuaNoi() }, 'Nhập địa chỉ khác'));
