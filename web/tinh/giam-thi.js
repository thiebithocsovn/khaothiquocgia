import { $, h, thay, api, mach, lam, hop, dongHo, gioGiay, khongMatKhi } from './chung.js';

const goc = $('#goc');
const TEN = { chua_vao: 'Chưa vào', san_sang: 'Sẵn sàng', dang_lam: 'Đang làm', mat_ket_noi: 'Mất kết nối', roi_man_hinh: 'Rời màn hình', da_nop: 'Đã nộp', vang: 'Vắng' };
const CACH_NOP = { tu_nop: 'Tự nộp', het_gio: 'Hết giờ', giam_thi: 'Giám thị thu', tu_khoa: 'Khóa khi kết thúc ca' };
let d = null, lech = 0, phong = new URLSearchParams(location.search).get('phong') || '', dungLai = null, coAnh = {};

async function vao() {
  dungLai?.();
  let ca;
  try { ca = await api('/api/gt/ca'); }
  catch (e) { thay(goc, h('main.giua', h('div.to.xep', h('h1', 'Giám thị'), h('p.bao.canh', e.message), h('button.nut', { onclick: vao }, 'Thử lại')))); return; }
  const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
  thay(goc, h('main.giua', h('div.to', h('form.xep', { onsubmit: async ev => {
    ev.preventDefault(); const f = ev.target, n = $('button', f); n.disabled = true; loi.hidden = true;
    try { await api('/api/gt/dang-nhap', { phong: f.phong.value, ma: f.ma.value, ten: f.ten.value }); chay(); }
    catch (e) { loi.textContent = e.message; loi.hidden = false; n.disabled = false; }
  } }, h('h1', 'Giám thị phòng thi'), h('p.mo', ca.ten),
    h('label.o', 'Phòng', h('select', { name: 'phong' }, ca.phong.map(p => h('option', p)))),
    h('label.o', 'Mã phòng', h('input', { name: 'ma', inputmode: 'numeric', autocomplete: 'off', required: true }), h('small', '6 chữ số do quản trị của trường cấp')),
    h('label.o', 'Tên giám thị', h('input', { name: 'ten', required: true, maxlength: 60 }), h('small', 'Ghi vào nhật ký cùng mỗi thao tác')),
    loi, h('button.nut.chinh', { style: 'width:100%' }, 'Vào phòng')))));
}

async function tai() {
  try {
    d = await api('/api/gt/phong?phong=' + encodeURIComponent(phong));
    lech = d.gio - Date.now(); ve();
  } catch (e) {
    if (e.ma === 401) return vao();
    const c = $('#noi'); if (c) { c.hidden = false; c.textContent = e.message + ' Số liệu dưới đây có thể đã cũ.'; } else thay(goc, h('main.giua', h('div.to', h('p.bao.canh', e.message))));
  }
}

function chay() { d = null; dungLai?.(); dungLai = khongMatKhi(tai, 3000); }

const lenh = (o, xong) => api('/api/gt/lenh', { phong, ...o }).then(() => { mach(xong); return tai(); });

function dem() { const m = {}; for (const e of d.em) m[e.trang_thai] = (m[e.trang_thai] || 0) + 1; return m; }

function ve() {
  if (!$('#luoi')) thay(goc,
    h('header.dau', h('div', h('h1', { id: 'ten' }), h('div.mo', { id: 'phu' })), h('div.day', h('span', { id: 'dong-ho', role: 'timer' }), h('span', { id: 'nav' }))),
    h('main.than', h('p.bao.canh', { id: 'noi', hidden: true }), h('div', { id: 'viec' }), h('div.hang', { style: 'justify-content:space-between' }, h('div.dem-tt', { id: 'dem' }), h('div.hang', { id: 'nut' })), h('div.luoi-em', { id: 'luoi' })));
  $('#noi').hidden = true;
  $('#ten').textContent = d.phong ? `Phòng ${d.phong}` : 'Tất cả các phòng';
  $('#phu').textContent = `${d.ten}, môn ${d.mon}`;
  if (!$('#nav').childElementCount) thay($('#nav'),
    d.quan_tri && h('select', { 'aria-label': 'Chọn phòng', onchange: ev => { phong = ev.target.value; $('#luoi').replaceChildren(); tai(); } }, h('option', { value: '' }, 'Tất cả các phòng'), d.cac_phong.map(p => h('option', { value: p, selected: p === phong }, 'Phòng ' + p))),
    ' ', d.quan_tri ? h('a.nut.gon', { href: '/quan-tri' }, 'Về trang quản lý') : h('button.nut.gon', { onclick: () => api('/api/dang-xuat', {}).then(vao) }, 'Đăng xuất'));
  const m = dem();
  thay($('#dem'), Object.keys(TEN).filter(k => m[k]).map(k => h('span', h('b', m[k]), TEN[k].toLowerCase())));
  const dangThi = d.trang_thai === 'dang_thi';
  if ($('#nut').dataset.t !== d.trang_thai) { $('#nut').dataset.t = d.trang_thai; thay($('#nut'), (dangThi || d.trang_thai === 'cho') && [h('button.nut.gon', { onclick: () => congGio(null) }, 'Cộng giờ cả phòng'), h('button.nut.gon', { onclick: choCaPhong }, 'Cho cả phòng đăng nhập lại')]); }
  const xin = d.em.filter(e => e.xin_doi_may), muon = d.em.filter(e => e.cau_muon);
  thay($('#viec'),
    xin.map(e => h('div.bao.canh.hang', { style: 'margin-bottom:10px' }, h('span', { style: 'flex:1' }, h('b', e.ho_ten), ` (${e.sbd}) xin thi tiếp ở máy khác, địa chỉ ${e.xin_doi_may}. Đối chiếu mặt em với ảnh trước khi cho.`), h('button.nut.gon.chinh', { onclick: ev => lam(ev.target, () => lenh({ lenh: 'cho_doi_may', sbd: [e.sbd] }, 'Đã cho đổi máy')) }, 'Cho đổi máy'))),
    muon.map(e => h('div.bao.canh.hang', { style: 'margin-bottom:10px' }, h('span', { style: 'flex:1' }, h('b', e.ho_ten), ` (${e.sbd}) có ${e.cau_muon} câu đến sau khi hết hạn.`), h('button.nut.gon', { onclick: () => moEm(e.sbd) }, 'Xem và quyết định'))));
  const g = $('#luoi'), co = new Map([...g.children].map(x => [x.dataset.s, x]));
  for (const e of d.em) {
    let o = co.get(e.sbd);
    if (!o) { o = h('button.em', { type: 'button', 'data-s': e.sbd, onclick: () => moEm(e.sbd) }, anhEm(e), h('span.ten'), h('span.nho.mo'), h('span.tt')); g.append(o); }
    co.delete(e.sbd);
    o.dataset.t = e.trang_thai;
    const [ten, phu, tt] = [$('.ten', o), $('.nho', o), $('.tt', o)];
    ten.textContent = e.ho_ten;
    phu.textContent = `${e.sbd}${d.phong ? '' : ', phòng ' + e.phong}` + (e.roi ? `, rời ${e.roi} lần` : '') + (e.cong_gio ? `, +${e.cong_gio / 60000} phút` : '');
    tt.textContent = TEN[e.trang_thai] + (['dang_lam', 'mat_ket_noi', 'roi_man_hinh', 'da_nop'].includes(e.trang_thai) && d.trang_thai !== 'cho' ? `, ${e.so_luu} câu` : '');
  }
  co.forEach(x => x.remove());
}

function anhEm(e) {
  const chu = h('span.anh', { 'aria-hidden': 'true' }, e.ho_ten.split(' ').pop()[0]);
  if (coAnh[e.sbd] === 0) return chu;
  const i = h('img.anh', { src: '/api/gt/anh?sbd=' + encodeURIComponent(e.sbd), alt: 'Ảnh ' + e.ho_ten, loading: 'lazy', onerror: () => { coAnh[e.sbd] = 0; i.replaceWith(chu); } });
  return i;
}

function moEm(sbd) {
  const e = d.em.find(x => x.sbd === sbd), thi = d.trang_thai === 'dang_thi';
  const viec = (ten, l, xong, kieu = '') => h('button.nut' + kieu, { type: 'button', onclick: ev => lam(ev.target, async () => { await lenh({ lenh: l, sbd: [sbd] }, xong); ev.target.closest('dialog').close(); }) }, ten);
  const xacNhan = (ten, cau, l, xong, nut) => h('button.nut', { type: 'button', onclick: async ev => { const hd = ev.target.closest('dialog'); if (await hop({ ten, noiDung: [h('p', cau)], nut, luu: () => lenh({ lenh: l, sbd: [sbd] }, xong) })) hd.close(); } }, nut);
  hop({
    ten: e.ho_ten, nut: null, huy: 'Đóng', rong: true, noiDung: [
      h('div.ho-so', anhEm(e), h('dl', [
        ['Số báo danh', e.sbd], ['Ngày sinh', e.ngay_sinh], ['Lớp', e.lop], ['Phòng', e.phong], ['Mã đề', e.ma_de], ['Tình trạng', TEN[e.trang_thai]], ['Địa chỉ máy', e.ip],
        ['Câu đã lưu', String(e.so_luu)], ['Rời màn hình', `${e.roi} lần`], ['Cộng giờ', `${e.cong_gio / 60000} phút`], e.han_nop && ['Hạn nộp', gioGiay(e.han_nop)], e.nop_luc && ['Nộp lúc', `${gioGiay(e.nop_luc)} (${CACH_NOP[e.nop_kieu] || ''})`],
      ].filter(x => x && x[1]).map(([a, v]) => [h('dt', a), h('dd', v)]))),
      e.cau_muon > 0 && h('div.bao.canh.xep', h('p', `${e.cau_muon} câu đến máy chủ sau khi đã hết hạn. Nhận thì các câu này được tính vào bài; bỏ thì vẫn giữ trong file để tra lại.`), h('div.hang', viec('Nhận vào bài', 'nhan_bai_muon', 'Đã nhận bài muộn', '.chinh'), viec('Bỏ', 'bo_bai_muon', 'Đã bỏ bài muộn'))),
      h('div.hang',
        (thi || d.trang_thai === 'cho') && h('button.nut', { type: 'button', onclick: ev => { ev.target.closest('dialog').close(); congGio(e); } }, 'Cộng giờ'),
        thi && !e.nop_luc && e.trang_thai !== 'chua_vao' && viec('Cho đổi máy', 'cho_doi_may', 'Em này đăng nhập được ở máy khác trong 10 phút'),
        thi && !e.nop_luc && e.trang_thai !== 'chua_vao' && xacNhan('Thu bài của em này?', `${e.ho_ten} sẽ không làm tiếp được. Bài tính đến câu đã lưu gần nhất.`, 'thu_bai', 'Đã thu bài', 'Thu bài'),
        thi && e.nop_luc > 0 && xacNhan('Mở lại bài?', `${e.ho_ten} sẽ làm tiếp được cho đến hạn nộp${e.han_nop < Date.now() + lech ? '. Em này đã hết giờ, nên cần cộng giờ nữa' : ''}.`, 'mo_lai_bai', 'Đã mở lại bài', 'Mở lại bài')),
    ],
  });
}

function congGio(e) {
  hop({
    ten: e ? `Cộng giờ cho ${e.ho_ten}` : d.phong ? `Cộng giờ cho cả phòng ${d.phong}` : 'Cộng giờ cho tất cả các phòng', nut: 'Cộng giờ',
    noiDung: [h('label.o', 'Số phút', h('input', { name: 'phut', type: 'number', min: 1, max: d.quan_tri ? 180 : 60, value: 5, required: true })), h('label.o', 'Lý do', h('input', { name: 'ly', maxlength: 200, required: true, placeholder: 'Ví dụ: máy treo, mất điện' }))],
    luu: f => lenh({ lenh: 'cong_gio', phut: +f.phut.value, ly_do: f.ly.value, ...(e ? { sbd: [e.sbd] } : { ca_phong: true }) }, 'Đã cộng giờ'),
  });
}

function choCaPhong() {
  hop({ ten: 'Cho cả phòng đăng nhập lại?', nut: 'Cho đăng nhập lại', noiDung: [h('p', 'Dùng sau khi mất điện. Trong 10 phút, mọi em trong phòng đăng nhập lại được ở bất kỳ máy nào mà không cần xin từng em.')], luu: () => lenh({ lenh: 'cho_doi_may', ca_phong: true }, 'Cả phòng đăng nhập lại được trong 10 phút') });
}

setInterval(() => {
  const e = $('#dong-ho'); if (!e || !d) return;
  const con = d.bat_dau + d.thoi_luong * 1000 - Date.now() - lech;
  e.textContent = d.trang_thai === 'cho' ? 'Chưa mở đề' : d.trang_thai !== 'dang_thi' ? 'Đã kết thúc' : con > 0 ? 'Còn ' + dongHo(con) : 'Hết giờ chung';
}, 500);

const t = await api('/api/toi').catch(() => ({}));
t.dang_nhap ? chay() : vao();
