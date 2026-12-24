// Quản trị giáo viên: số liệu, nhóm theo tỉnh và trường, bảng danh sách có tìm, lọc, sắp xếp, và mọi việc với tài khoản:
// thêm, sửa hồ sơ, cấp quyền, khóa, đặt lại mật khẩu, đăng xuất từ xa, xem nhật ký, chia đề, xóa.
import { h, thay, api, mach, lam, hop, ngay, ngayGio, chep } from './chung.js';
import { hinh } from './cong.js';
import { VAI, VIEC } from './he-thong.js';
import { khongDau } from './de-cu.js';
import { chiaChoNguoi } from './chia-de.js';

export const CAP = { tieu_hoc: 'Tiểu học', thcs: 'THCS', thpt: 'THPT' };
const TT = { hoat_dong: 'Hoạt động', cho_duyet: 'Chờ duyệt', khoa: 'Đã khóa' };
const CHUA_TINH = 'Chưa khai tỉnh', MOI_TRANG = 20;
const so = n => n.toLocaleString('vi-VN');

export const oCapHoc = (v = '') => h('label.o', 'Cấp học', h('select', { name: 'cap_hoc' }, h('option', { value: '' }, 'Chưa khai'), Object.entries(CAP).map(([k, t]) => h('option', { value: k, selected: k === v }, t))));
export const oTinh = (cac, v = '') => h('label.o', 'Tỉnh, thành phố', h('select', { name: 'tinh' }, h('option', { value: '' }, 'Chọn tỉnh, thành phố'), cac.map(t => h('option', { value: t, selected: t === v }, t))));

const chuDau = ten => { const t = ten.trim().split(/\s+/); return ((t.length > 1 ? t.at(-2)[0] : '') + t.at(-1)[0]).toUpperCase(); };
const mauTen = ten => [...ten].reduce((s, c) => (s * 31 + c.codePointAt(0)) >>> 0, 7) % 6;
const anhChu = t => h('span.anh-chu.m' + mauTen(t.ten), { 'aria-hidden': 'true' }, chuDau(t.ten));
const vaoLuc = t => { // cách nói gần gũi cho lần đăng nhập gần nhất
  if (!t.vao_luc) return 'Chưa đăng nhập';
  const p = (Date.now() - t.vao_luc) / 6e4;
  return p < 1 ? 'Vừa xong' : p < 60 ? `${Math.floor(p)} phút trước` : p < 1440 ? `${Math.floor(p / 60)} giờ trước` : p < 43200 ? `${Math.floor(p / 1440)} ngày trước` : ngay(t.vao_luc);
};
const theMatKhau = (dn, mk) => h('div.the-mk', h('span.mo', 'Tên đăng nhập'), h('b', dn), h('span.mo', 'Mật khẩu tạm'), h('b.so', mk));
const NHAC_MK = 'Mật khẩu này chỉ hiện một lần. Người nhận đăng nhập xong phải đặt mật khẩu mới rồi mới dùng tiếp được.';

// Danh sách việc thả xuống cạnh nút bấm. Bấm ra ngoài, phím Esc, hoặc cuộn làm nút chạy khỏi chỗ cũ thì đóng.
function moMenu(nut, viec) {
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

export async function veTaiKhoan(khung, toi, truong = '') {
  const doc = () => Promise.all([api('/api/gv/tai-khoan'), api('/api/qt/truong')]);
  let [k, tr] = await doc();
  const nhieu = toi.quan_tri && toi.nhieu_truong;
  const loc = { tim: '', tinh: '', truong, cap: '', vai: '', tt: '', xep: 'ten', nguoc: false }, chon = new Set();
  let trang = 1;
  const truongCo = () => tr.ds.filter(t => t.trang_thai !== 'cho_duyet').sort((a, b) => a.ten.localeCompare(b.ten, 'vi'));
  const tinhCua = t => t.tinh || (t.truong ? CHUA_TINH : 'Không thuộc trường');
  const lenh = o => api('/api/gv/tai-khoan', o);
  const taiLai = async () => { [k, tr] = await doc(); for (const id of chon) if (!k.ds.some(t => t.id === id)) chon.delete(id); ve(); };
  const lamXong = async (o, chu) => { const r = await lenh(o); if (chu) mach(chu); await taiLai(); return r; };

  // ---- Việc với một tài khoản ----
  const hienMK = (ten, dn, mk) => hop({ ten: 'Mật khẩu tạm của ' + ten, nut: null, huy: 'Đóng', noiDung: [theMatKhau(dn, mk), h('p.mo', NHAC_MK), h('div.hang', h('button.nut.gon', { type: 'button', onclick: () => chep(`Tên đăng nhập: ${dn}\nMật khẩu tạm: ${mk}`) }, 'Chép để gửi'))] });
  const chonTruong = (v, batBuoc) => nhieu && h('label.o', 'Trường', h('select', { name: 'truong', required: batBuoc }, h('option', { value: '' }, 'Chọn trường'), truongCo().filter(t => t.trang_thai === 'hoat_dong' || t.id === v).map(t => h('option', { value: t.id, selected: t.id === v }, t.ten))));
  const oHoSo = (t = {}) => [h('label.o', 'Họ và tên', h('input', { name: 'ho_ten', required: true, minlength: 2, maxlength: 60, value: t.ten || '', autocomplete: 'off' })),
    h('label.o', 'Tên đăng nhập', h('input', { name: 'dang_nhap', required: true, maxlength: 60, value: t.dang_nhap || '', autocomplete: 'off', autocapitalize: 'none', spellcheck: 'false' }), h('small', 'Email, số điện thoại, hoặc chữ không dấu viết liền')),
    h('div.luoi-o', oCapHoc(t.cap_hoc), h('label.o', 'Tổ chuyên môn', h('input', { name: 'don_vi', maxlength: 80, value: t.don_vi || '' })))];
  const layHoSo = f => ({ ho_ten: f.ho_ten.value, dang_nhap: f.dang_nhap.value, cap_hoc: f.cap_hoc.value, don_vi: f.don_vi.value, ...(f.truong && { truong: f.truong.value }) });

  async function them() {
    const r = await hop({ ten: 'Thêm giáo viên', nut: 'Tạo tài khoản', noiDung: [...oHoSo(), chonTruong(loc.truong, true),
      h('label.o', 'Quyền', h('select', { name: 'vai' }, h('option', { value: 'giao_vien' }, VAI.giao_vien), h('option', { value: 'qt_truong' }, VAI.qt_truong)))],
    luu: async f => { const y = layHoSo(f); return { ...(await lenh({ lenh: 'them', ...y, vai_moi: f.vai.value })), ten: y.ho_ten }; } });
    if (r) { await hienMK(r.ten, r.dang_nhap, r.mat_khau); await taiLai(); }
  }
  const sua = t => hop({ ten: 'Sửa hồ sơ', nut: 'Lưu', noiDung: [...oHoSo(t), t.truong && t.id !== toi.id && chonTruong(t.truong, true), nhieu && t.truong && t.id !== toi.id && h('p.mo.nho', 'Chuyển trường thì đề và ca thi của người này đi theo, quản trị của trường mới xem được. Quyền quản trị trường cũ không đi theo.')],
    luu: async f => { if (t.id === toi.id) await api('/api/gv/ho-so', layHoSo(f)); else await lenh({ id: t.id, lenh: 'sua', ...layHoSo(f) }); mach('Đã lưu hồ sơ'); await taiLai(); } });
  function capQuyen(t) {
    const cac = [['giao_vien', 'Soạn đề, mở ca thi và chấm bài của mình.'], ['qt_truong', 'Thêm quyền duyệt giáo viên, xem và quản lý mọi ca thi của trường.'], toi.quan_tri && ['quan_tri', 'Toàn quyền trên hệ thống, gồm mọi trường và máy chủ.']].filter(Boolean).filter(([v]) => t.truong || v === 'quan_tri');
    const bat = (ten, dang, chu, y) => h('label.danh', h('input', { type: 'checkbox', name: ten, checked: dang }), h('span', chu, h('small.mo', y)));
    const rieng = h('fieldset.quyen-rieng', h('legend', 'Quyền riêng của giáo viên'), bat('tu_mo_ca', t.tu_mo_ca, 'Tự mở ca thi', 'Không phải chờ duyệt từng ca, khi trường đang bật duyệt ca.'), bat('chia_de', !t.khong_chia, 'Chia sẻ đề', 'Chia đề của mình cho đồng nghiệp trong trường.'));
    const doi = ev => { rieng.hidden = ev.target.value !== 'giao_vien'; };
    rieng.hidden = t.vai !== 'giao_vien';
    return hop({ ten: 'Cấp quyền cho ' + t.ten, nut: 'Lưu quyền', noiDung: [h('div.chon-vai', cac.map(([v, y]) => h('label', h('input', { type: 'radio', name: 'vai', value: v, checked: t.vai === v, onchange: doi }), h('span', h('b', VAI[v]), h('small.mo', y))))), rieng],
      luu: async f => {
        if (f.vai.value !== t.vai) await lenh({ id: t.id, lenh: 'vai', vai_moi: f.vai.value });
        if (f.vai.value === 'giao_vien') {
          if (f.tu_mo_ca.checked !== t.tu_mo_ca) await lenh({ id: t.id, lenh: 'tu_mo_ca', bat: f.tu_mo_ca.checked });
          if (f.chia_de.checked === t.khong_chia) await lenh({ id: t.id, lenh: 'chia_de', bat: f.chia_de.checked });
        }
        mach('Đã lưu quyền'); await taiLai();
      } });
  }
  const khoa = ds => hop({ ten: ds.length > 1 ? `Khóa ${ds.length} tài khoản?` : `Khóa tài khoản của ${ds[0].ten}?`, nut: 'Khóa tài khoản', kieu: 'nguy', noiDung: [
    h('p', 'Bị đưa ra khỏi mọi máy ngay và không đăng nhập được nữa. Đề, bài làm và điểm giữ nguyên. Mở khóa lúc nào cũng được.'),
    ds.some(t => t.ca_dang_mo) && h('p.bao.canh', `Đang có ${ds.reduce((s, t) => s + t.ca_dang_mo, 0)} ca thi chưa kết thúc. Học sinh vẫn làm bài bình thường, quản trị trông coi thay.`),
    h('label.o', 'Lý do', h('input', { name: 'ly_do', maxlength: 200, placeholder: 'Ví dụ: chuyển công tác' }), h('small', 'Không bắt buộc. Người bị khóa đọc được khi đăng nhập.'))],
  luu: f => nhieuNguoi(ds, { lenh: 'khoa', ly_do: f.ly_do.value }, 'Đã khóa') });
  async function datLai(ds) {
    const r = await hop({ ten: ds.length > 1 ? `Đặt lại mật khẩu cho ${ds.length} người?` : `Đặt lại mật khẩu của ${ds[0].ten}?`, nut: 'Đặt lại mật khẩu', noiDung: [h('p', 'Mật khẩu đang dùng hết hiệu lực ngay, mọi máy đang đăng nhập bị đưa ra. Chương trình tạo mật khẩu tạm để bạn gửi cho người đó.')], luu: () => lenh({ ids: ds.map(t => t.id), lenh: 'dat_lai' }) });
    if (!r) return;
    const mk = r.mat_khaus || [];
    if (mk.length === 1 && !r.chua.length) await hienMK(mk[0].ten, mk[0].dang_nhap, mk[0].mat_khau);
    else await hop({ ten: `Mật khẩu tạm của ${mk.length} người`, nut: null, huy: 'Đóng', rong: true, noiDung: [baoChua(r.chua), h('div.cuon', { style: 'max-height:50vh;overflow:auto' }, h('table.b', h('thead', h('tr', ['Họ và tên', 'Tên đăng nhập', 'Mật khẩu tạm'].map(x => h('th', x)))), h('tbody', mk.map(x => h('tr', h('td', x.ten), h('td', x.dang_nhap), h('td.ma', x.mat_khau)))))), h('p.mo', NHAC_MK), h('div.hang', h('button.nut.gon', { type: 'button', onclick: () => chep(mk.map(x => [x.ten, x.dang_nhap, x.mat_khau].join('\t')).join('\n')) }, 'Chép cả bảng'))] });
    chon.clear(); await taiLai();
  }
  const baoChua = chua => chua?.length > 0 && h('p.bao.canh', `${chua.length} người chưa làm được:\n${chua.slice(0, 8).join('\n')}${chua.length > 8 ? '\n…' : ''}`);
  // Làm một việc cho nhiều người: ai chưa làm được thì báo tên, các người khác vẫn xong.
  async function nhieuNguoi(ds, o, chu) {
    const r = await lenh({ ids: ds.map(t => t.id), ...o });
    if (!r.xong) throw new Error(r.chua.join('\n'));
    mach(ds.length > 1 ? `${chu} ${r.xong} tài khoản` : `${chu} ${ds[0].ten}`);
    if (r.chua.length) setTimeout(() => hop({ ten: 'Còn người chưa làm được', nut: null, huy: 'Đóng', noiDung: [baoChua(r.chua)] }), 60);
    chon.clear(); await taiLai();
    return r;
  }
  const xoa = t => hop({ ten: `Xóa tài khoản của ${t.ten}?`, nut: 'Xóa hẳn', kieu: 'nguy', noiDung: [h('p', 'Chỉ xóa được tài khoản không còn đề và ca thi nào. Xóa rồi thì không lấy lại được. Muốn tạm ngừng thì khóa tài khoản.')], luu: () => lamXong({ id: t.id, lenh: 'xoa' }, 'Đã xóa ' + t.ten) });
  async function nhatKy(t) {
    const ds = await api('/api/qt/nhat-ky?tk=' + t.id);
    hop({ ten: 'Hoạt động của ' + t.ten, nut: null, huy: 'Đóng', rong: true, noiDung: [h('p.mo', `Đăng ký ngày ${ngay(t.tao_luc)}. Đang có ${t.so_de} đề và ca thi.`), !ds.length ? h('p', 'Chưa có hoạt động nào.') : h('div.cuon', { style: 'max-height:56vh;overflow:auto' }, h('table.b', h('thead', h('tr', ['Lúc', 'Người làm', 'Việc', 'Chi tiết'].map(x => h('th', x)))), h('tbody', ds.map(x => h('tr', h('td.so.nho', ngayGio(x.luc)), h('td', x.nguoi), h('td', VIEC[x.viec] || x.viec), h('td', { style: 'overflow-wrap:anywhere' }, x.ct || ''))))))] });
  }
  const hoi = (ten, chu, nut, viec) => hop({ ten, nut, noiDung: [h('p', chu)], luu: viec });
  function menu(ev, t) {
    const minh = t.id === toi.id, cam = t.vai === 'quan_tri' && !toi.quan_tri, cho = t.trang_thai === 'cho_duyet', bi = t.trang_thai === 'khoa';
    moMenu(ev.currentTarget, minh ? [{ ten: 'Sửa hồ sơ', hinh: 'but', lam: () => sua(t) }, { ten: 'Xem hoạt động', hinh: 'so', lam: () => nhatKy(t) }] : cam ? [{ ten: 'Bạn không quản lý tài khoản này', hinh: 'khoa', lam() {} }] : cho ? [
      { ten: 'Duyệt', hinh: 'dung', lam: () => nhieuNguoi([t], { lenh: 'duyet' }, 'Đã duyệt').catch(e => mach(e.message, true)) }, { ten: 'Sửa hồ sơ', hinh: 'but', lam: () => sua(t) }, '-',
      { ten: 'Từ chối', hinh: 'xoa', nguy: true, lam: () => hoi(`Từ chối ${t.ten}?`, 'Yêu cầu đăng ký bị xóa. Người này đăng ký lại được.', 'Từ chối', () => lamXong({ id: t.id, lenh: 'tu_choi' }, 'Đã từ chối')) }] : [
      { ten: 'Sửa hồ sơ', hinh: 'but', lam: () => sua(t) },
      !bi && { ten: 'Cấp quyền', hinh: 'khien', lam: () => capQuyen(t) },
      { ten: 'Đặt lại mật khẩu', hinh: 'ma-khoa', lam: () => datLai([t]) },
      !bi && { ten: 'Đăng xuất khỏi mọi máy', hinh: 'ra', lam: () => hoi(`Đăng xuất ${t.ten} khỏi mọi máy?`, 'Người này phải đăng nhập lại. Mật khẩu không đổi.', 'Đăng xuất', () => lamXong({ id: t.id, lenh: 'dang_xuat' }, 'Đã đăng xuất khỏi mọi máy')) },
      !bi && { ten: 'Chia đề cho người này', hinh: 'chia', lam: () => chiaChoNguoi([t]) },
      { ten: 'Xem hoạt động', hinh: 'so', lam: () => nhatKy(t) }, '-',
      bi ? { ten: 'Mở khóa', hinh: 'mo-khoa', lam: () => nhieuNguoi([t], { lenh: 'mo' }, 'Đã mở khóa').catch(e => mach(e.message, true)) } : { ten: 'Khóa tài khoản', hinh: 'khoa', nguy: true, lam: () => khoa([t]) },
      { ten: 'Xóa tài khoản', hinh: 'xoa', nguy: true, lam: () => xoa(t) }]);
  }

  // ---- Số liệu, tỉnh và trường ----
  const theSo = h('div.the-so'), khuTinh = h('section.to.khu-tinh', { hidden: !nhieu }), caiDat = h('section.to.cai-dat-truong');
  function veSo() {
    const dem = tt => k.ds.filter(t => t.trang_thai === tt).length;
    const the = (ten, n, phu, i, tt, mau) => h('button.the-1' + mau, { type: 'button', 'aria-pressed': String(tt !== null && loc.tt === tt), onclick: () => { if (tt === null) { location.hash = '#/truong'; return; } loc.tt = tt; trang = 1; ve(); } }, h('i', hinh(i)), h('span', h('small', ten), h('strong', so(n)), h('small.mo', phu)));
    thay(theSo, the('Tổng tài khoản', k.ds.length, nhieu ? 'Mọi trường' : 'Trong trường', 'nhom', '', '.t-xanh'), the('Đang hoạt động', dem('hoat_dong'), 'Vào được', 'dung', 'hoat_dong', '.t-luc'), the('Chờ duyệt', dem('cho_duyet'), 'Mới đăng ký', 'gio', 'cho_duyet', '.t-vang'), the('Đã khóa', dem('khoa'), 'Không vào được', 'khoa', 'khoa', '.t-xam'),
      nhieu && the('Trường', truongCo().length, 'Xem các trường', 'truong', null, '.t-lam'));
  }
  let gon = false; try { gon = localStorage.getItem('ktqg.gon_tinh') === '1'; } catch { /* không nhớ cũng được */ }
  function veTinh() {
    if (!nhieu) return;
    const ds = truongCo(), nguoi = (t, tt) => k.ds.filter(x => x.truong === t.id && (!tt || x.trang_thai === tt)).length, theo = new Map();
    for (const t of ds) { const x = t.tinh || CHUA_TINH; theo.set(x, [...(theo.get(x) || []), t]); }
    const tinh = [...theo.keys()].sort((a, b) => (a === CHUA_TINH) - (b === CHUA_TINH) || a.localeCompare(b, 'vi')), hien = loc.tinh ? theo.get(loc.tinh) || [] : ds;
    const dong = (ten, v, n) => h('button', { type: 'button', 'aria-pressed': String(loc.tinh === v), onclick: () => { loc.tinh = v; loc.truong = ''; trang = 1; ve(); } }, ten, h('b', so(n)));
    const demTinh = ds => ds.reduce((s, t) => s + nguoi(t), 0), chuaKhai = theo.get(CHUA_TINH)?.length || 0;
    thay(khuTinh, h('div.dau-to', h('div', h('h2', hinh('ghim'), 'Quản lý theo tỉnh, trường'), h('p.mo.nho', [`${tinh.filter(x => x !== CHUA_TINH).length} tỉnh, thành phố`, chuaKhai > 0 && `${chuaKhai} trường chưa khai tỉnh`].filter(Boolean).join(' · '))),
      h('button.nut.gon', { type: 'button', 'aria-expanded': String(!gon), onclick: () => { gon = !gon; try { localStorage.setItem('ktqg.gon_tinh', gon ? '1' : ''); } catch { /* không nhớ cũng được */ } veTinh(); } }, gon ? 'Mở ra' : 'Thu gọn')),
    !gon && h('div.hai-cot-tinh', h('div.ds-tinh', dong('Tất cả', '', demTinh(ds)), tinh.map(x => dong(x, x, demTinh(theo.get(x))))),
      h('div', h('div.dau-truong', h('b', `${loc.tinh || 'Tất cả'} · ${hien.length} trường`), loc.truong && h('button.nut-chu', { type: 'button', onclick: () => { loc.truong = ''; trang = 1; ve(); } }, 'Bỏ chọn trường')),
        h('div.ds-truong', hien.map(t => h('div.the-truong', { 'data-chon': loc.truong === t.id }, h('button', { type: 'button', 'aria-pressed': String(loc.truong === t.id), onclick: () => { loc.truong = loc.truong === t.id ? '' : t.id; trang = 1; ve(); } }, hinh('truong'), h('span', h('b', t.ten), h('small.mo', `${nguoi(t)} giáo viên · ${nguoi(t, 'hoat_dong')} hoạt động${t.trang_thai === 'khoa' ? ' · trường đang khóa' : ''}`))),
          h('button.nut-chu.nho', { type: 'button', onclick: () => khaiTinh(t) }, t.tinh || 'Khai tỉnh'))), !hien.length && h('p.mo', 'Chưa có trường nào.')))),
    !gon && chuaKhai > 0 && h('p.mo.nho.ghi-tinh', 'Trường chưa khai tỉnh nằm riêng một nhóm. Chương trình không tự đoán tỉnh từ tên trường.'));
  }
  const khaiTinh = t => hop({ ten: t.ten, nut: 'Lưu', noiDung: [oTinh(tr.cac_tinh, t.tinh)], luu: async f => { await api('/api/qt/truong', { id: t.id, lenh: 'tinh', tinh: f.tinh.value }); mach('Đã lưu'); await taiLai(); } });

  // Mã đăng ký và cách duyệt ca của trường đang xem.
  function veCaiDat() {
    const t = tr.ds.find(x => x.id === (nhieu ? loc.truong : toi.truong || tr.ds[0]?.id));
    caiDat.hidden = !t; if (!t) return;
    const viec = (o, chu) => ev => lam(ev.currentTarget, async () => { await lenh({ truong: t.id, ...o }); await taiLai(); }, chu);
    thay(caiDat, h('div', h('h2', 'Mã đăng ký', nhieu && h('span.mo', ' ' + t.ten)), t.ma_dang_ky ? h('p', 'Giáo viên nhập mã ', h('b.so.ma-dk', t.ma_dang_ky.slice(0, 4) + ' ' + t.ma_dang_ky.slice(4)), ' khi đăng ký thì dùng được ngay, không phải chờ duyệt.') : h('p.mo', 'Tạo một mã rồi gửi vào nhóm giáo viên. Ai đăng ký kèm mã thì dùng được ngay, không phải chờ duyệt.'),
      h('div.hang', t.ma_dang_ky && h('button.nut.gon', { type: 'button', onclick: () => chep(t.ma_dang_ky) }, 'Chép mã'), h('button.nut.gon', { type: 'button', onclick: viec({ lenh: 'ma_dang_ky' }, 'Đã có mã mới') }, t.ma_dang_ky ? 'Đổi mã' : 'Tạo mã đăng ký'), t.ma_dang_ky && h('button.nut.gon', { type: 'button', onclick: viec({ lenh: 'bo_ma_dang_ky' }, 'Đã bỏ mã') }, 'Bỏ mã'))),
    h('div', h('h2', 'Mở ca thi'), h('label.danh', h('input', { type: 'checkbox', checked: !!t.duyet_ca, onchange: ev => { const bat = ev.target.checked; lam(ev.target, async () => { await api('/api/qt/truong', { id: t.id, lenh: 'duyet_ca', bat }); await taiLai(); }, 'Đã lưu'); } }), h('span', 'Giáo viên phải xin duyệt từng ca thi', h('small.mo', 'Quản trị trường xem đề và danh sách rồi mới cho mở. Người tin cậy thì cho tự mở ở mục Cấp quyền.')))));
  }

  // ---- Bảng danh sách ----
  const SX = { ten: ['Họ và tên (A–Z)', (a, b) => a.ten.localeCompare(b.ten, 'vi')], ten_goi: ['Tên gọi (A–Z)', (a, b) => a.ten.split(' ').at(-1).localeCompare(b.ten.split(' ').at(-1), 'vi') || a.ten.localeCompare(b.ten, 'vi')], truong: ['Trường', (a, b) => (a.ten_truong || '').localeCompare(b.ten_truong || '', 'vi')], cap: ['Cấp học', (a, b) => (Object.keys(CAP).indexOf(a.cap_hoc) + 1 || 9) - (Object.keys(CAP).indexOf(b.cap_hoc) + 1 || 9)], tt: ['Trạng thái', (a, b) => Object.keys(TT).indexOf(a.trang_thai) - Object.keys(TT).indexOf(b.trang_thai)], vao: ['Vào gần đây nhất', (a, b) => b.vao_luc - a.vao_luc], moi: ['Mới đăng ký', (a, b) => b.tao_luc - a.tao_luc] };
  const oLoc = (ten, khoa, cac) => { const s = h('select', { onchange: ev => { loc[khoa] = ev.target.value; if (khoa === 'tinh') loc.truong = ''; if (khoa === 'xep') loc.nguoc = false; trang = 1; ve(); } }); s.cac = cac; s.khoa = khoa; return h('label.o-loc', ten, s); };
  const oL = [nhieu && oLoc('Tỉnh, thành phố', 'tinh', () => [['', 'Tất cả tỉnh'], ...[...new Set(truongCo().map(t => t.tinh || CHUA_TINH))].sort((a, b) => a.localeCompare(b, 'vi')).map(x => [x, x])]),
    nhieu && oLoc('Trường', 'truong', () => [['', 'Tất cả trường'], ...truongCo().filter(t => !loc.tinh || (t.tinh || CHUA_TINH) === loc.tinh).map(t => [t.id, t.ten])]),
    oLoc('Cấp học', 'cap', () => [['', 'Tất cả cấp học'], ...Object.entries(CAP), ['chua', 'Chưa khai']]), oLoc('Quyền', 'vai', () => [['', 'Tất cả quyền'], ...Object.entries(VAI).filter(([v]) => v !== 'quan_tri' || k.ds.some(t => t.vai === v))]),
    oLoc('Trạng thái', 'tt', () => [['', 'Tất cả trạng thái'], ...Object.entries(TT)]), oLoc('Sắp xếp', 'xep', () => Object.entries(SX).filter(([x]) => nhieu || x !== 'truong').map(([x, [t]]) => [x, t]))].filter(Boolean);
  const oTim = h('input', { type: 'search', placeholder: nhieu ? 'Tìm tên, tên đăng nhập, tổ, trường, tỉnh' : 'Tìm tên, tên đăng nhập, tổ', 'aria-label': 'Tìm giáo viên', oninput: ev => { loc.tim = ev.target.value; trang = 1; veBang(); } });
  const dau = h('thead'), than = h('tbody'), demDs = h('span.so-tron'), thanhChon = h('div.thanh-chon-gv', { hidden: true }), chan = h('div.chan-bang');
  const locDs = () => {
    const tu = khongDau(loc.tim.trim()).split(/\s+/).filter(Boolean);
    const ds = k.ds.filter(t => (!loc.tt || t.trang_thai === loc.tt) && (!loc.truong || t.truong === loc.truong) && (!loc.tinh || tinhCua(t) === loc.tinh) && (!loc.cap || (t.cap_hoc || 'chua') === loc.cap) && (!loc.vai || t.vai === loc.vai) && (!tu.length || (x => tu.every(y => x.includes(y)))(khongDau([t.ten, t.dang_nhap, t.don_vi, t.ten_truong, t.tinh].join(' ')))));
    ds.sort((a, b) => SX[loc.xep][1](a, b) || SX.ten[1](a, b));
    return loc.nguoc ? ds.reverse() : ds;
  };
  function veBang() {
    const ds = locDs(); // đổi phần tìm, lọc thì bỏ chọn người không còn trong bảng, để không lỡ làm với người không nhìn thấy
    for (const id of chon) if (!ds.some(t => t.id === id)) chon.delete(id);
    const soTrang = Math.max(1, Math.ceil(ds.length / MOI_TRANG)); trang = Math.min(trang, soTrang);
    const hien = ds.slice((trang - 1) * MOI_TRANG, trang * MOI_TRANG), duoc = t => t.id !== toi.id && (t.vai !== 'quan_tri' || toi.quan_tri);
    demDs.textContent = so(ds.length);
    const cot = (ten, x) => h('th', { 'aria-sort': loc.xep === x ? loc.nguoc ? 'descending' : 'ascending' : null }, h('button', { type: 'button', onclick: () => { loc.nguoc = loc.xep === x && !loc.nguoc; loc.xep = x; ve(); } }, ten, h('i', loc.xep === x ? loc.nguoc ? '↓' : '↑' : '↕')));
    const chonHet = h('input', { type: 'checkbox', 'aria-label': 'Chọn mọi người trên trang này', checked: hien.some(duoc) && hien.filter(duoc).every(t => chon.has(t.id)), onchange: ev => { for (const t of hien.filter(duoc)) ev.target.checked ? chon.add(t.id) : chon.delete(t.id); veBang(); } });
    thay(dau, h('tr', h('th.o-chon', chonHet), cot('Giáo viên', 'ten'), nhieu && cot('Đơn vị công tác', 'truong'), cot('Cấp học', 'cap'), h('th', 'Quyền'), cot('Trạng thái', 'tt'), cot('Vào gần nhất', 'vao'), h('th.p', 'Thao tác')));
    thay(than, hien.map(t => {
      const nut = h('button.nut-vuong', { type: 'button', 'aria-haspopup': 'menu', 'aria-label': `Thao tác khác với ${t.ten}`, title: 'Thao tác khác', onclick: ev => menu(ev, t) }, hinh('cham'));
      return h('tr', { 'data-chon': chon.has(t.id), 'data-tt': t.trang_thai }, h('td.o-chon', duoc(t) && h('input', { type: 'checkbox', 'aria-label': `Chọn ${t.ten}`, checked: chon.has(t.id), onchange: ev => { ev.target.checked ? chon.add(t.id) : chon.delete(t.id); veBang(); } })),
        h('td.o-ten', h('div', anhChu(t), h('span', h('b', t.ten, t.id === toi.id && h('span.mo', ' (bạn)')), h('small.mo', [t.dang_nhap, t.don_vi].filter(Boolean).join(' · '))))),
        nhieu && h('td.o-dv', { 'data-ten': 'Đơn vị' }, h('span', t.ten_truong || 'Không thuộc trường', t.ten_truong && h('small.mo', t.tinh || CHUA_TINH))),
        h('td.mot-dong', { 'data-ten': 'Cấp học' }, CAP[t.cap_hoc] || h('span.mo', 'Chưa khai')),
        h('td', { 'data-ten': 'Quyền' }, h('span', h('span.vai.v-' + t.vai, VAI[t.vai]), t.vai === 'giao_vien' && (t.tu_mo_ca || t.khong_chia) && h('small.mo', [t.tu_mo_ca && 'tự mở ca', t.khong_chia && 'không chia đề'].filter(Boolean).join(', ')))),
        h('td', { 'data-ten': 'Trạng thái' }, h('span', h('span.tt-tk.s-' + t.trang_thai, TT[t.trang_thai]), (t.khoa_ly_do || t.phai_doi) && h('small.mo', t.khoa_ly_do || 'mật khẩu tạm'))),
        h('td.nho.mot-dong', { 'data-ten': 'Vào gần nhất', title: t.vao_luc ? ngayGio(t.vao_luc) : null }, vaoLuc(t)),
        h('td.p.o-nut', h('span', t.trang_thai === 'cho_duyet' ? h('button.nut.gon.chinh', { type: 'button', onclick: ev => lam(ev.currentTarget, () => nhieuNguoi([t], { lenh: 'duyet' }, 'Đã duyệt')) }, 'Duyệt') : (duoc(t) || t.id === toi.id) && h('button.nut-vuong', { type: 'button', 'aria-label': `Sửa hồ sơ ${t.ten}`, title: 'Sửa hồ sơ', onclick: () => sua(t) }, hinh('but')), nut)));
    }), !hien.length && h('tr', h('td.trong-bang', { colspan: 8 }, k.ds.length ? 'Không có giáo viên nào khớp với phần tìm và lọc.' : 'Chưa có giáo viên nào.')));
    const c = k.ds.filter(t => chon.has(t.id)), nutC = (chu, viec, lop = '') => h('button.nut.gon' + lop, { type: 'button', onclick: ev => lam(ev.currentTarget, viec) }, chu);
    thanhChon.hidden = !c.length;
    thay(thanhChon, h('b', `Đã chọn ${c.length} người`), c.some(t => t.trang_thai === 'cho_duyet') && nutC('Duyệt', () => nhieuNguoi(c.filter(t => t.trang_thai === 'cho_duyet'), { lenh: 'duyet' }, 'Đã duyệt'), '.chinh'),
      nutC('Chia đề', () => chiaChoNguoi(c.filter(t => t.trang_thai === 'hoat_dong'))), nutC('Đặt cấp học', () => hop({ ten: `Cấp học của ${c.length} người`, nut: 'Lưu', noiDung: [oCapHoc()], luu: f => nhieuNguoi(c, { lenh: 'cap_hoc', cap_hoc: f.cap_hoc.value }, 'Đã lưu cấp học cho') })),
      nutC('Đặt lại mật khẩu', () => datLai(c)), c.some(t => t.trang_thai === 'khoa') && nutC('Mở khóa', () => nhieuNguoi(c.filter(t => t.trang_thai === 'khoa'), { lenh: 'mo' }, 'Đã mở khóa')), c.some(t => t.trang_thai === 'hoat_dong') && nutC('Khóa', () => khoa(c.filter(t => t.trang_thai === 'hoat_dong')), '.nguy'), h('button.nut-chu', { type: 'button', onclick: () => { chon.clear(); veBang(); } }, 'Bỏ chọn'));
    const dang = loc.tim || loc.tinh || loc.truong || loc.cap || loc.vai || loc.tt;
    thay(chan, h('span.mo.nho', ds.length ? `${(trang - 1) * MOI_TRANG + 1}–${Math.min(ds.length, trang * MOI_TRANG)} trong ${so(ds.length)} tài khoản` : '', dang && [' · ', h('button.nut-chu.nho', { type: 'button', onclick: () => { Object.assign(loc, { tim: '', tinh: '', truong: '', cap: '', vai: '', tt: '' }); oTim.value = ''; trang = 1; ve(); } }, 'Bỏ lọc')]),
      soTrang > 1 && h('span.hang', h('button.nut.gon', { type: 'button', disabled: trang <= 1, onclick: () => { trang--; veBang(); } }, 'Trước'), h('span.nho', `Trang ${trang}/${soTrang}`), h('button.nut.gon', { type: 'button', disabled: trang >= soTrang, onclick: () => { trang++; veBang(); } }, 'Sau')));
  }
  function ve() {
    for (const o of oL) { const s = o.lastChild; thay(s, s.cac().map(([v, t]) => h('option', { value: v }, t))); s.value = loc[s.khoa]; if (s.selectedIndex < 0) { s.value = loc[s.khoa] = ''; } }
    veSo(); veTinh(); veCaiDat(); veBang();
  }
  khung('tai-khoan', h('div.tieu', h('div', h('h1', 'Quản trị giáo viên'), h('p.mo', nhieu ? 'Tài khoản, quyền và đơn vị công tác trên toàn hệ thống' : `Tài khoản và quyền của giáo viên ${toi.ten_truong || 'trong trường'}`)), h('button.nut.chinh', { type: 'button', onclick: them }, hinh('them'), 'Thêm giáo viên')),
    theSo, khuTinh, caiDat, h('section.to.bang-gv', h('div.dau-to', h('h2', 'Danh sách giáo viên ', demDs)), h('label.tim-gv', hinh('tim'), oTim), h('div.hang-loc', oL), thanhChon, h('div.cuon', h('table.b', dau, than)), chan));
  ve();
}
