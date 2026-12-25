// Trang chủ của giáo viên: chọn trường để đăng nhập, hoặc đăng ký. Mật khẩu chỉ nhập trên máy chủ của trường, không nhập ở đây.
import { h, thay, api } from '../tinh/chung.js';
import { hinh } from '../tinh/cong.js';
import { congGv } from '../tinh/cong-gv.js';

const goc = document.getElementById('goc'), KHO = 'ktqg.gv_may_chu';
const dia = d => new URL('../' + d, import.meta.url).href;
const q = new URLSearchParams(location.search);
const TAI = 'https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi-Setup.exe';
const TRONG_TRUONG = /^(localhost|(10|127|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2,3})(:\d{2,5})?$/;
const TEN_MIEN = /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24}$/;
const gon = s => String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
const goc_may = m => (/^(localhost(:|$)|127\.)/.test(m) ? 'http://' : 'https://') + m;
const duong = m => goc_may(m) + '/giao-vien';
// Link sâu như #/thi/… được chuyển nguyên sang máy chủ của trường, nên mở từ GitHub hay từ localhost đều vào đúng ca thi đó.
const sau = () => /^#\/[\w\/-]{1,80}$/.test(location.hash) ? location.hash : '';

let hoi, ghi = '', nho = '', la = ''; // la: địa chỉ trong link mà trang này chưa biết, phải hỏi lại trước khi dẫn đi
// Hỏi máy chủ của trường có đang mở không. Chỉ hỏi được địa chỉ Internet; localhost thì trình duyệt không cho trang này hỏi.
async function tham(m, mau, tiep) {
  const huy = new AbortController(), het = setTimeout(() => huy.abort(), 9000);
  try {
    const r = await fetch(goc_may(m) + '/api/trang-chu', { cache: 'no-store', credentials: 'omit', signal: huy.signal });
    if (!r.ok) throw new Error();
    await r.json();
    if (mau.isConnected) tiep?.();
  } catch {
    if (mau.isConnected) mau.prepend(h('p.bao.loi', { role: 'alert' }, 'Chưa kết nối được với trường. Vui lòng thử lại sau.'));
  } finally { clearTimeout(het); }
}

function hoiMayLa(ky) {
  const mau = h('div.xep', h('p', 'Link này dẫn đến máy chủ ', h('b', la), '. Trang này chưa biết địa chỉ đó.'),
    h('p.bao.canh', 'Chỉ tiếp tục nếu đây đúng là máy chủ của trường. Thầy cô sẽ nhập mật khẩu ở đó.'),
    h('button.nut.chinh.lon', { type: 'button', onclick: () => { ghi = la; la = ''; try { localStorage.setItem(KHO, ghi); } catch { /* không nhớ cũng được */ } ve(ky); } }, 'Đúng, tiếp tục'),
    h('button.nut.lon', { type: 'button', onclick: () => { la = ''; ve(ky); } }, 'Không phải'));
  thay(goc, congGv(mau, [h('p', 'Hỏi quản trị của trường địa chỉ đúng của máy chủ thi.')], () => {}, () => {}, ky, true));
}

// Danh sách trường đang dùng hệ thống, lấy một lần. Chưa lấy được thì trang vẫn đăng nhập được theo cách cũ.
const truongs = () => hoi ||= api('/api/dang-ky/truong/').catch(() => { hoi = null; return null; });
const oTruong = (ds, dau) => {
  const theo = new Map();
  for (const t of ds) theo.set(t.tinh || 'Chưa khai tỉnh', [...(theo.get(t.tinh || 'Chưa khai tỉnh') || []), t]);
  return h('select', { name: 'truong', required: true }, h('option', { value: '' }, dau), [...theo.keys()].sort((a, b) => a.localeCompare(b, 'vi')).map(t => h('optgroup', { label: t }, theo.get(t).map(x => h('option', { value: x.id }, x.ten + (x.noi ? ', ' + x.noi : ''))))));
};
const huongDan = () => [h('p', 'Mở Khảo Thí Số EDU trên máy tổ chức thi. Đăng nhập rồi chọn “Mở ca thi” ở kỳ thi đã chuẩn bị.'),
  h('p', 'Trên máy học sinh, mở biểu tượng Cổng học sinh của trường. Các em nhập số báo danh và mã kỳ thi, kiểm tra họ tên, lớp rồi vào phòng.'),
  h('p', h('a', { href: '../mau-thi-sinh.xlsx', download: 'mau-thi-sinh.xlsx' }, 'Tải file mẫu danh sách học sinh'), ', dùng chung cho mọi trường.'),
  h('p', h('a', { href: TAI }, 'Tải bộ cài Khảo Thí Số EDU'), ' · ',
    h('a', { href: 'https://github.com/thiebithocsovn/khaothiquocgia#readme' }, 'Hướng dẫn cài đặt'))];
const chon = k => { history.replaceState(null, '', k ? '#dang-ky' : location.pathname); ve(k); };
const dung = (mau, ky) => thay(goc, congGv(mau, huongDan(), () => chon(false), () => chon(true), ky, true));

function ve(ky) {
  if (la) return hoiMayLa(ky);
  return ky ? veDangKy(location.hash === '#dang-ky-truong') : veDangNhap();
}

function veDangNhap() {
  const m = ghi || (TRONG_TRUONG.test(nho) || TEN_MIEN.test(nho) ? nho : ''), den = duong(m || 'localhost') + sau();
  const nut = h('a.nut.chinh.lon', { href: den }, sau() ? 'Mở ca thi này' : 'Đăng nhập giáo viên', hinh('dong')), noi = h('div.xep', { hidden: true });
  const mau = h('div.xep', noi, nut, h('p.phu-cong', 'Chưa có tài khoản? ', h('button.nut-chu', { type: 'button', onclick: () => chon(true) }, 'Đăng ký')));
  dung(mau, false);
  if (TEN_MIEN.test(m)) tham(m, mau, sau() ? () => location.replace(den) : null); // máy đang mở thì vào thẳng ca thi
  if (sau()) return;
  truongs().then(k => {
    if (!k?.ds.length || !mau.isConnected) return;
    const nhac = h('p.phu-cong', { role: 'status', hidden: true }), o = oTruong(k.ds, m ? 'Máy đã dùng lần trước' : 'Máy tôi đang ngồi');
    o.required = false;
    o.onchange = () => {
      const t = k.ds.find(x => x.id === o.value), co = !t || TEN_MIEN.test(t.dia_chi);
      nut.href = t && co ? duong(t.dia_chi) : den; nut.hidden = !co; nhac.hidden = co;
      nhac.textContent = 'Máy chủ của trường này chưa có địa chỉ Internet. Hãy mở Khảo Thí Số EDU ngay trên máy tổ chức thi, hoặc dùng địa chỉ trong mạng của trường.';
      if (t && co) try { localStorage.setItem(KHO, t.dia_chi); } catch { /* không nhớ cũng được */ }
    };
    thay(noi, h('label.o.tuy', h('span', 'Trường của thầy cô'), o), nhac); noi.hidden = false;
  });
}

// ---------- Đăng ký. Đơn gửi về trang quản trị, không có mật khẩu trong đơn. ----------

const oChu = (ten, n, t = {}, chu) => h('label.o' + (t.required === false ? '.tuy' : ''), h('span', ten), h('input', { name: n, required: true, ...t }), chu && h('small', chu));
const NGUOI = () => [oChu('Họ và tên', 'ho_ten', { minlength: 2, maxlength: 60, autocomplete: 'name' }), oChu('Điện thoại hoặc email', 'lien_he', { maxlength: 80 }, 'Để quản trị gửi tài khoản khi duyệt'),
  oChu('Tên đăng nhập muốn dùng', 'dang_nhap', { minlength: 3, maxlength: 60, autocomplete: 'off', autocapitalize: 'none', spellcheck: 'false' }, 'Email, số điện thoại, hoặc chữ không dấu viết liền')];
const doc = f => Object.fromEntries([...f.elements].filter(e => e.name).map(e => [e.name, e.value]));

function veDangKy(truong) {
  const than = h('div'), nut = (chu, v) => h('button.nut' + (truong === v ? '.chinh' : ''), { type: 'button', 'aria-pressed': String(truong === v), onclick: () => { history.replaceState(null, '', v ? '#dang-ky-truong' : '#dang-ky'); veDangKy(v); } }, chu);
  const mau = h('div.xep', h('div.hai-nut.chon-ky', nut('Tôi là giáo viên', false), nut('Đăng ký trường', true)), than, h('p.phu-cong', 'Đã có tài khoản? ', h('button.nut-chu', { type: 'button', onclick: () => chon(false) }, 'Đăng nhập')));
  dung(mau, true);
  thay(than, h('p.phu-cong', { role: 'status' }, 'Đang tải danh sách trường…'));
  truongs().then(k => {
    if (!than.isConnected) return;
    if (!k) return thay(than, h('p.bao.loi', { role: 'alert' }, 'Chưa tải được trang đăng ký. Kiểm tra Internet rồi thử lại.'), h('button.nut.lon', { type: 'button', onclick: () => veDangKy(truong) }, 'Thử lại'));
    if (!truong && !k.ds.length) return thay(than, h('div.xep', h('p.bao.canh', 'Chưa có trường nào được duyệt. Hãy đăng ký trường trước.')));
    const loi = h('p.bao.loi', { hidden: true, role: 'alert' }), gui = h('button.nut.chinh.lon', truong ? 'Gửi đăng ký trường' : 'Gửi đăng ký');
    thay(than, h('form.xep', { onsubmit: async ev => {
      ev.preventDefault(); gui.disabled = true; loi.hidden = true;
      try { const y = doc(ev.target); await api(`/api/dang-ky/${truong ? 'truong' : 'giao-vien'}/`, y); return daGui(truong, y); } catch (e) { loi.textContent = e.message; loi.hidden = false; }
      gui.disabled = false;
    } }, truong ? [oChu('Tên trường', 'ten_truong', { minlength: 3, maxlength: 80, autocomplete: 'organization', placeholder: 'Trường THCS Nguyễn Trãi' }),
      h('label.o', h('span', 'Tỉnh, thành phố'), h('select', { name: 'tinh', required: true }, h('option', { value: '' }, 'Chọn tỉnh, thành phố'), k.tinh.map(t => h('option', { value: t }, t)))), oChu('Xã, phường', 'noi', { required: false, maxlength: 120 }), NGUOI()]
      : [h('label.o', h('span', 'Trường'), oTruong(k.ds, 'Chọn trường')), NGUOI(),
        h('label.o.tuy', h('span', 'Cấp học'), h('select', { name: 'cap_hoc' }, [['', 'Chọn cấp học'], ['tieu_hoc', 'Tiểu học'], ['thcs', 'THCS'], ['thpt', 'THPT']].map(([v, c]) => h('option', { value: v }, c)))), oChu('Tổ chuyên môn', 'don_vi', { required: false, maxlength: 80 })],
    loi, gui));
  });
}

function daGui(truong, y) {
  hoi = null;
  dung(h('div.xep', h('p.bao.duoc', { role: 'status' }, h('b', 'Đã gửi đăng ký.'), ' Quản trị hệ thống sẽ liên lạc qua ', y.lien_he, '.'),
    truong ? [h('p', 'Trường có máy tính riêng để tổ chức thi thì cài chương trình trên máy đó, khai đúng tên trường và số liên lạc vừa gửi, rồi bấm “Gửi yêu cầu kết nối”.'), h('a.nut.lon', { href: TAI }, 'Tải bộ cài cho Windows')]
      : h('p', 'Khi được duyệt, thầy cô nhận tên đăng nhập và mật khẩu tạm, rồi tự đặt mật khẩu mới ở lần đăng nhập đầu tiên.'),
    h('button.nut.lon', { type: 'button', onclick: () => chon(false) }, 'Về trang đăng nhập')), true);
}

// ---------- Mở trang ----------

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
