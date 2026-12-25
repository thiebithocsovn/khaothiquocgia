import { $, h, thay, api, mach, lam, hop, dongHo, gioGiay, gioPhut, khongMatKhi } from './chung.js';

const goc = $('#goc');
const TEN = { chua_vao: 'Chưa vào', san_sang: 'Đã vào phòng', dang_lam: 'Đang làm', mat_ket_noi: 'Mất kết nối', roi_man_hinh: 'Rời màn hình', da_nop: 'Đã nộp', vang: 'Vắng' };
const CACH_NOP = { tu_nop: 'Tự nộp', het_gio: 'Hết giờ', giam_thi: 'Giám thị thu', tu_khoa: 'Khóa khi kết thúc kỳ thi' };
const q = new URLSearchParams(location.search), CA = q.get('ca') || '', G = d => `/api/gt/${CA}/${d}`;
let d = null, lech = 0, phong = q.get('phong') || '', dungLai = null, coAnh = Object.create(null);

const LOC = { tat_ca: 'Tất cả', xu_ly: 'Cần xử lý', vi_pham: 'Có cảnh báo gian lận', mat_ket_noi: 'Mất kết nối', roi_man_hinh: 'Rời màn hình',
  cho_de: 'Chờ tải đề', da_tai_de: 'Đã tải đề', chua_vao: 'Chưa vào', san_sang: 'Chưa bấm làm bài', dang_lam: 'Đang làm', thuc_hanh: 'Đang ở phần thực hành', da_nop: 'Đã nộp', vang: 'Vắng' };
let trang = 1, tim = '', loc = Object.hasOwn(LOC, q.get('loc')) ? q.get('loc') : 'tat_ca', luot = 0, hen;
function doiTrang(so) {
  trang = so;
  tai();
}
function timEm(ev) {
  tim = ev.target.value;
  clearTimeout(hen);
  hen = setTimeout(() => doiTrang(1), 280);
}

const vao = () => location.replace('/giao-vien');

async function tai() {
  const lan = ++luot;
  try {
    const k = await api(G('phong?') + new URLSearchParams({ phong, trang, loc, tim }));
    if (luot !== lan) return;
    if (d && d.trang_thai === 'cho' && k.trang_thai !== 'cho' && ['cho_de','da_tai_de'].includes(loc)) {
      loc = 'tat_ca'; trang = 1; return tai();
    }
    d = k; trang = d.trang; phong = d.phong;
    lech = d.gio - Date.now(); ve();
  } catch (e) {
    if (luot !== lan) return;
    if (e.ma === 401) return vao();
    const c = $('#noi'); if (c) { c.hidden = false; c.textContent = e.message + ' Số liệu dưới đây có thể đã cũ.'; } else thay(goc, h('main.giua', h('div.to.xep', h('p.bao.canh', e.message), h('a.nut', { href: '/giao-vien' }, 'Về trang giáo viên'))));
  }
}

function chay() { d = null; dungLai?.(); dungLai = khongMatKhi(tai, 3000); }

const lenh = (o, xong) => api(G('lenh'), { phong, ...o }).then(() => { mach(xong); return tai(); });

function ve() {
  if (!$('#luoi')) thay(goc,
    h('header.dau', h('div', h('h1', { id: 'ten' }), h('div.mo', { id: 'phu' })), h('div.day', h('span', { id: 'dong-ho', role: 'timer' }), h('span', { id: 'nav' }))),
    h('main.than', h('p.bao.canh', { id: 'noi', hidden: true }), h('section.to.bo-loc',
      h('div.hang.thanh-tim', h('input', { type: 'search', placeholder: 'Tìm theo tên, SBD, lớp hoặc phòng', 'aria-label': 'Tìm học sinh', maxlength: 80, oninput: timEm }),
        h('div.hang', { id: 'nut' })), h('div.dem-tt', { id: 'dem' })),
    h('div', { id: 'viec' }), h('div.hang.chia-trang', h('span.mo.nho', { id: 'dem-khop', role: 'status' }),
      h('button.nut.gon', { id: 'truoc', onclick: () => doiTrang(trang - 1) }, 'Trước'),
      h('span', { id: 'so-trang' }), h('button.nut.gon', { id: 'sau', onclick: () => doiTrang(trang + 1) }, 'Sau')),
    h('div.luoi-em', { id: 'luoi' })));
  $('#noi').hidden = true;
  $('#ten').textContent = d.phong ? `Phòng ${d.phong}` : 'Tất cả các phòng';
  $('#phu').textContent = [d.ten, d.cac_lop?.length && 'lớp ' + d.cac_lop.join(', '), d.mon && 'môn ' + d.mon].filter(Boolean).join(', ');
  if (!$('#nav').childElementCount) thay($('#nav'),
    d.moi_phong && d.cac_phong.length > 1 && h('select', { 'aria-label': 'Chọn phòng', onchange: ev => { phong = ev.target.value; loc = 'tat_ca'; tim = ''; $('.thanh-tim input').value = '';
      $('#luoi').replaceChildren(); $('#viec').replaceChildren(); $('#nut').hidden = true; doiTrang(1); } }, h('option', { value: '' }, 'Tất cả các phòng'), d.cac_phong.map(p => h('option', { value: p, selected: p === phong }, 'Phòng ' + p))),
    ' ', h('a.nut.gon', { href: '/giao-vien' + (d.moi_phong ? (d.cac_lop?.length ? '#/ca/' : '#/thi/') + CA : '') }, 'Về trang kỳ thi'));
  $('#nut').hidden = false;
  const m = d.dem;
  const filters = JSON.stringify([m, loc, d.trang_thai]);
  if ($('#dem').dataset.filters !== filters) {
    $('#dem').dataset.filters = filters;
    thay($('#dem'), Object.entries(LOC).filter(([k]) => k === 'tat_ca' || k === loc || m[k] && (d.trang_thai === 'cho' ? k !== 'san_sang' : !['cho_de', 'da_tai_de'].includes(k))).map(([k, ten]) =>
      h('button', { 'aria-pressed': String(k === loc), 'data-loc': k, onclick: () => {
        loc = k; tim = ''; $('.thanh-tim input').value = ''; doiTrang(1);
      } }, ten, h('b', (m[k] || 0).toLocaleString('vi-VN')))));
  }
  $('#dem-khop').textContent = d.khop ? d.khop.toLocaleString('vi-VN') + ' học sinh' : 'Không có học sinh phù hợp';
  $('#so-trang').textContent = 'Trang ' + trang + ' / ' + d.tong_trang;
  $('#truoc').disabled = trang <= 1;
  $('#sau').disabled = trang >= d.tong_trang;
  const dangThi = d.trang_thai === 'dang_thi';
  const phamVi = d.phong ? 'cả phòng' : 'tất cả phòng';
  if ($('#nut').dataset.t !== d.trang_thai + phamVi) { $('#nut').dataset.t = d.trang_thai + phamVi; thay($('#nut'), (dangThi || d.trang_thai === 'cho') && [h('button.nut.gon', { onclick: () => congGio(null) }, 'Cộng giờ ' + phamVi), h('button.nut.gon', { onclick: choCaPhong }, 'Cho ' + phamVi + ' đăng nhập lại')]); }
  const xin = d.em.filter(e => e.xin_doi_may), muon = d.em.filter(e => e.cau_muon);
  thay($('#viec'),
    m.xu_ly > d.em.filter(e => e.xin_doi_may || e.cau_muon).length && h('p.bao.canh', 'Có yêu cầu ở ngoài danh sách đang xem. Chọn “Cần xử lý” và xem các trang còn lại.'),
    xin.map(e => h('div.bao.canh.hang', { style: 'margin-bottom:10px' }, h('span', { style: 'flex:1' }, h('b', e.ho_ten), ` (${e.sbd}) xin thi tiếp ở máy khác, địa chỉ ${e.xin_doi_may}. Đối chiếu mặt em với ảnh trước khi cho.`), h('button.nut.gon.chinh', { onclick: ev => lam(ev.target, () => lenh({ lenh: 'cho_doi_may', sbd: [e.sbd] }, 'Đã cho đổi máy')) }, 'Cho đổi máy'))),
    muon.map(e => h('div.bao.canh.hang', { style: 'margin-bottom:10px' }, h('span', { style: 'flex:1' }, h('b', e.ho_ten), ` (${e.sbd}) có ${e.cau_muon} câu đến sau khi hết hạn.`), h('button.nut.gon', { onclick: () => moEm(e.sbd) }, 'Xem và quyết định'))));
  const g = $('#luoi'), co = new Map([...g.children].map(x => [x.dataset.s, x]));
  for (const [viTri,e] of d.em.entries()) {
    let o = co.get(e.sbd);
    if (!o) { o = h('button.em', { type: 'button', 'data-s': e.sbd, onclick: () => moEm(e.sbd) }, anhEm(e), h('span.ten'), h('span.nho.mo'), h('span.tt'), h('span.gian-lan', { hidden: true })); g.append(o); }
    if (g.children[viTri] !== o) g.insertBefore(o, g.children[viTri] || null);
    co.delete(e.sbd);
    o.dataset.t = e.trang_thai;
    const [ten, phu, tt] = [$('.ten', o), $('.nho', o), $('.tt', o)];
    ten.textContent = e.ho_ten;
    phu.textContent = `${e.sbd}${d.phong ? '' : ', phòng ' + e.phong}` + (e.cong_gio ? `, +${e.cong_gio / 60000} phút` : '');
    tt.textContent = (e.trang_thai === 'san_sang' ? (d.trang_thai === 'dang_thi' ? 'Chưa bấm làm bài' : e.da_tai_de ? 'Đã tải đề' : 'Chờ tải đề') : TEN[e.trang_thai] + (e.trang_thai === 'dang_lam' && e.phan1_luc ? ' thực hành' : '')) + (['dang_lam', 'mat_ket_noi', 'roi_man_hinh', 'da_nop'].includes(e.trang_thai) && d.trang_thai !== 'cho' && !(d.gio_rieng && !e.lam_luc) ? `, ${e.so_luu} câu` : '') + (d.gio_rieng && d.trang_thai === 'dang_thi' && e.han_nop && !e.nop_luc ? conLai(e) : '');
    const gl = $('.gian-lan', o);
    gl.hidden = !e.vi_pham; gl.textContent = e.vi_pham ? `Cảnh báo gian lận: ${e.vi_pham} lần` : '';
  }
  co.forEach(x => x.remove());
}

// Giờ riêng từng em: số phút còn lại nằm ngay trên thẻ của em.
const conLai = e => { const p = Math.ceil((e.han_nop - d.gio) / 6e4); return p > 0 ? `, còn ${p} phút` : ', hết giờ'; };

function anhEm(e) {
  const chu = h('span.anh', { 'aria-hidden': 'true' }, e.ho_ten.split(' ').pop()[0]);
  if (e.co_anh === false || coAnh[e.sbd] === 0) return chu;
  const i = h('img.anh', { src: G('anh?sbd=') + encodeURIComponent(e.sbd), alt: 'Ảnh ' + e.ho_ten, loading: 'lazy', onerror: () => { coAnh[e.sbd] = 0; i.replaceWith(chu); } });
  return i;
}

function moEm(sbd) {
  const e = d.em.find(x => x.sbd === sbd), thi = d.trang_thai === 'dang_thi';
  const viec = (ten, l, xong, kieu = '') => h('button.nut' + kieu, { type: 'button', onclick: ev => lam(ev.target, async () => { await lenh({ lenh: l, sbd: [sbd] }, xong); ev.target.closest('dialog').close(); }) }, ten);
  const xacNhan = (ten, cau, l, xong, nut) => h('button.nut', { type: 'button', onclick: async ev => { const hd = ev.target.closest('dialog'); if (await hop({ ten, noiDung: [h('p', cau)], nut, luu: () => lenh({ lenh: l, sbd: [sbd] }, xong) })) hd.close(); } }, nut);
  hop({
    ten: e.ho_ten, nut: null, huy: 'Đóng', rong: true, noiDung: [
      h('div.ho-so', anhEm(e), h('dl', [
        ['Số báo danh', e.sbd], ['Ngày sinh', e.ngay_sinh], ['Lớp', e.lop], ['Phòng', e.phong], ['Mã đề', e.ma_de], ['Tình trạng', TEN[e.trang_thai]], ['Nộp phần đầu', e.phan1_luc && `${gioGiay(e.phan1_luc)}, đã sang phần thực hành`], ['Địa chỉ máy', e.ip],
        ['Câu đã lưu', String(e.so_luu)], ['Cảnh báo gian lận', e.vi_pham ? `${e.vi_pham} lần (${[[e.roi, 'rời màn hình'], [e.thoat_man, 'thoát toàn màn hình'], [e.chuot_phai, 'bấm chuột phải']].filter(x => x[0]).map(x => x[1] + ' ' + x[0]).join(', ')})` : 'Không có'], ['Số lần đăng nhập', String(e.lan_vao)], ['Cộng giờ', `${e.cong_gio / 60000} phút`], e.lam_luc && ['Bấm làm bài lúc', gioGiay(e.lam_luc)], e.han_nop && ['Hạn nộp', gioGiay(e.han_nop)], e.nop_luc && ['Nộp lúc', `${gioGiay(e.nop_luc)} (${CACH_NOP[e.nop_kieu] || ''})`],
      ].filter(x => x && x[1]).map(([a, v]) => [h('dt', a), h('dd', v)]))),
      e.cau_muon > 0 && h('div.bao.canh.xep', h('p', `${e.cau_muon} câu đến máy chủ sau khi đã hết hạn. Nhận thì các câu này được tính vào bài; bỏ thì vẫn giữ trong file để tra lại.`), h('div.hang', viec('Nhận vào bài', 'nhan_bai_muon', 'Đã nhận bài muộn', '.chinh'), viec('Bỏ', 'bo_bai_muon', 'Đã bỏ bài muộn'))),
      h('div.hang',
        (thi || d.trang_thai === 'cho') && h('button.nut', { type: 'button', onclick: ev => { ev.target.closest('dialog').close(); congGio(e); } }, 'Cộng giờ'),
        thi && !e.nop_luc && e.trang_thai !== 'chua_vao' && viec('Cho đổi máy', 'cho_doi_may', 'Em này đăng nhập được ở máy khác trong 10 phút'),
        thi && !e.nop_luc && e.trang_thai !== 'chua_vao' && !(d.gio_rieng && !e.lam_luc) && xacNhan('Thu bài của em này?', `${e.ho_ten} sẽ không làm tiếp được. Bài tính đến câu đã lưu gần nhất.`, 'thu_bai', 'Đã thu bài', 'Thu bài'),
        thi && !e.nop_luc && e.phan1_luc > 0 && xacNhan('Cho sửa lại phần đầu?', `${e.ho_ten} quay về phần trắc nghiệm để sửa, dù đã xem đề thực hành. Bài thực hành đã làm vẫn giữ; em nộp lại phần đầu thì làm tiếp.`, 'mo_lai_phan1', 'Đã mở lại phần đầu', 'Cho sửa phần đầu'),
        thi && e.nop_luc > 0 && xacNhan('Mở lại bài?', `${e.ho_ten} sẽ làm tiếp được cho đến hạn nộp${e.han_nop < Date.now() + lech ? '. Em này đã hết giờ, nên cần cộng giờ nữa' : ''}.`, 'mo_lai_bai', 'Đã mở lại bài', 'Mở lại bài')),
    ],
  });
}

function congGio(e) {
  hop({
    ten: e ? `Cộng giờ cho ${e.ho_ten}` : d.phong ? `Cộng giờ cho cả phòng ${d.phong}` : 'Cộng giờ cho tất cả các phòng', nut: 'Cộng giờ',
    noiDung: [!e && h('p.bao.canh', 'Áp dụng cho toàn bộ ' + d.dem.tat_ca + ' học sinh trong phạm vi đã chọn, kể cả ngoài trang này.'), h('label.o', 'Số phút', h('input', { name: 'phut', type: 'number', min: 1, max: d.moi_phong ? 180 : 60, value: 5, required: true })), h('label.o', 'Lý do', h('input', { name: 'ly', maxlength: 200, required: true, placeholder: 'Ví dụ: máy treo, mất điện' }))],
    luu: f => lenh({ lenh: 'cong_gio', phut: +f.phut.value, ly_do: f.ly.value, ...(e ? { sbd: [e.sbd] } : { ca_phong: true }) }, 'Đã cộng giờ'),
  });
}

function choCaPhong() {
  hop({ ten: d.phong ? 'Cho cả phòng đăng nhập lại?' : 'Cho tất cả các phòng đăng nhập lại?', nut: 'Cho đăng nhập lại', noiDung: [h('p.bao.canh', 'Áp dụng cho toàn bộ ' + d.dem.tat_ca + ' học sinh trong phạm vi đã chọn, kể cả ngoài trang này.'), h('p', 'Dùng sau khi mất điện. Trong 10 phút, mọi em trong phòng đăng nhập lại được ở bất kỳ máy nào mà không cần xin từng em.')], luu: () => lenh({ lenh: 'cho_doi_may', ca_phong: true }, 'Cả phòng đăng nhập lại được trong 10 phút') });
}

setInterval(() => {
  const e = $('#dong-ho'); if (!e || !d) return;
  const con = d.bat_dau + d.thoi_luong * 1000 - Date.now() - lech;
  if (d.gio_rieng && d.trang_thai === 'dang_thi') { const v = d.han_vao; e.textContent = !v ? '' : d.gio > v ? 'Đã ngừng nhận vào làm' : 'Nhận vào làm đến ' + gioPhut(v); return; }
  e.textContent = d.trang_thai === 'cho' ? 'Chưa mở đề' : d.trang_thai !== 'dang_thi' ? 'Đã kết thúc' : con > 0 ? 'Còn ' + dongHo(con) : 'Hết giờ chung';
}, 500);

chay();
