// Khu quản trị nhiều trường: theo dõi trực tiếp, việc chờ duyệt, các trường, tổng hợp điểm, nhật ký.
import { h, thay, api, mach, lam, hop, dongHo, gioGiay, ngay, ngayGio, diem } from './chung.js';
import { oTinh } from './tai-khoan.js';

export const VAI = { quan_tri: 'Quản trị hệ thống', qt_truong: 'Quản trị trường', giao_vien: 'Giáo viên' };
const TT = [['da_nop', 'đã nộp'], ['dang_lam', 'đang làm'], ['san_sang', 'sẵn sàng'], ['roi_man_hinh', 'rời màn hình'], ['mat_ket_noi', 'mất kết nối'], ['chua_vao', 'chưa vào']];
export const thanh = (dem, tong) => h('div.thanh-tt', { 'aria-hidden': 'true' }, TT.map(([t]) => dem[t] && h('i.t-' + t, { style: `width:${100 * dem[t] / Math.max(1, tong)}%` })));
export const chuDem = dem => TT.filter(([t]) => dem[t]).map(([t, x]) => `${dem[t]} ${x}`).join(', ');

// ---------- Theo dõi ----------

export async function veTheoDoi(khung, lap, toi) {
  let d = await api('/api/gv/theo-doi'), lech = d.gio - Date.now(), chuKy = '';
  const noi = h('div');
  const ve = () => {
    const k = JSON.stringify([d.ca, d.truong, d.cho]); if (k === chuKy) return; chuKy = k;
    const thi = d.ca.filter(c => c.trang_thai === 'dang_thi'), cho = d.ca.filter(c => c.trang_thai === 'cho'), xong = d.ca.filter(c => c.trang_thai === 'ket_thuc');
    const tong = (ds, f) => ds.reduce((s, c) => s + f(c), 0), viec = d.cho.truong + d.cho.tai_khoan + d.cho.ca;
    const lam = tong(thi, c => c.da_vao - c.da_nop), mat = tong(thi, c => c.dem.mat_ket_noi || 0), xin = tong(d.ca, c => c.xin_doi_may);
    thay(noi,
      viec > 0 && h('p.bao.canh', { style: 'margin-bottom:16px' }, `${viec} việc đang chờ bạn duyệt. `, h('a', { href: '#/duyet' }, 'Mở danh sách')),
      h('section.to.tong-so', h('p.dem-lon', thi.length ? [h('b', lam), ' em đang làm bài trong ', h('b', thi.length), ' kỳ thi', d.truong.length > 1 && [' của ', h('b', new Set(thi.map(c => c.truong)).size), ' trường']] : 'Không có kỳ thi nào đang diễn ra.'),
        h('p.mo', [cho.length && `${cho.length} kỳ thi đang chờ học sinh vào phòng`, tong(thi, c => c.da_nop) && `${tong(thi, c => c.da_nop)} em đã nộp`, mat && `${mat} em mất kết nối`, xin && `${xin} em xin đổi máy`, xong.length && `${xong.length} kỳ thi chờ chấm`].filter(Boolean).join('. ') || (d.ca.length ? 'Số liệu tự cập nhật vài giây một lần.' : 'Kỳ thi vừa mở sẽ hiện ở đây.'))),
      d.truong.length > 1 && h('section.to', h('h2', { style: 'margin-bottom:8px' }, 'Theo trường'), h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th.p', 'Kỳ thi đang diễn ra'), h('th.p', 'Kỳ thi đang chờ'), h('th.p', 'Đã vào'), h('th.p', 'Đã nộp'), h('th.p', 'Mất kết nối'), h('th.p', 'Rời màn hình'))),
        h('tbody', d.truong.map(t => h('tr', h('td', h('b', t.ten || 'Không thuộc trường nào')), h('td.p', t.ca_thi), h('td.p', t.ca_cho), h('td.p', `${t.da_vao}/${t.em}`), h('td.p', t.da_nop), h('td.p' + (t.mat_ket_noi ? '.do' : ''), t.mat_ket_noi), h('td.p', t.roi_man_hinh))))))),
      d.ca.length > 0 && h('section.to.bang-ca', d.ca.map(c => h('div.dong-td',
        h('div.ten', h('a', { href: (c.lop ? '#/ca/' : '#/thi/') + c.id }, c.ten + (c.lop ? ', ' + c.lop : '')), h('span.mo.nho', [c.mon && `Môn ${c.mon}`, c.ten_truong, c.chu_ten].filter(Boolean).join(', '))),
        h('div.tien', thanh(c.dem, c.so_em), h('span.nho.mo', chuDem(c.dem))),
        h('div.gio', c.trang_thai === 'dang_thi' && c.gio_rieng ? h('b.nho', 'Đang thi') : c.trang_thai === 'dang_thi' ? h('b.dem-gio', { 'data-het': c.bat_dau + c.thoi_luong * 1000 }) : h('b.nho', c.trang_thai === 'cho' ? 'Chờ bắt đầu' : 'Chờ chấm'), h('span.ma-nho', c.ma)),
        h('a.nut.gon', { href: '/giam-thi?ca=' + c.id }, 'Giám sát')))));
    giay();
  };
  const giay = () => { for (const e of noi.querySelectorAll('.dem-gio')) { const con = +e.dataset.het - Date.now() - lech; e.textContent = con > 0 ? 'còn ' + dongHo(con) : 'Hết giờ'; } };
  khung('theo-doi', h('div.tieu', h('div', h('h1', 'Theo dõi'), h('p.mo', toi.quan_tri ? 'Các kỳ thi đang diễn ra trên hệ thống' : toi.vai_tro === 'qt_truong' ? 'Các kỳ thi đang diễn ra của ' + toi.ten_truong : 'Các kỳ thi đang diễn ra bạn phụ trách'))), noi);
  ve();
  const t = setInterval(() => { if (!noi.isConnected) return clearInterval(t); giay(); }, 1000);
  lap(async () => { d = await api('/api/gv/theo-doi'); lech = d.gio - Date.now(); ve(); }, 4000);
}

// ---------- Chờ duyệt ----------

export async function veDuyet(khung, taiLai, toi) {
  const [v, tk, tr] = await Promise.all([api('/api/gv/viec'), api('/api/gv/tai-khoan'), toi.quan_tri ? api('/api/qt/truong') : { ds: [] }]);
  const ca = v.ds.filter(x => x.duyet?.trang_thai === 'cho'), nguoi = tk.ds.filter(t => t.trang_thai === 'cho_duyet'), truong = tr.ds.filter(t => t.trang_thai === 'cho_duyet');
  const nut = (chu, viec, xong, chinh) => h('button.nut.gon' + (chinh ? '.chinh' : ''), { onclick: ev => lam(ev.target, async () => { await viec(); mach(xong); taiLai(); }) }, chu);
  const lenhT = (id, lenh) => api('/api/qt/truong', { id, lenh }), lenhN = (id, lenh) => api('/api/gv/tai-khoan', { id, lenh });
  khung('duyet', h('div.tieu', h('div', h('h1', 'Chờ duyệt'), h('p.mo', 'Trường mới, giáo viên mới và kỳ thi xin mở'))),
    !ca.length && !nguoi.length && !truong.length && h('section.to.trong', h('h2', 'Không có việc nào chờ'), h('p', 'Trường mới đăng ký, giáo viên mới và kỳ thi xin mở sẽ hiện ở đây.')),
    truong.length > 0 && h('section.to', h('h2', `${truong.length} trường xin vào hệ thống`), h('p.mo', 'Gọi theo số liên hệ để chắc đúng là trường đó rồi mới duyệt. Duyệt xong, người đăng ký thành quản trị của trường.'),
      truong.map(t => h('div.ky', h('div', h('b', t.ten), h('div.mo.nho', [t.noi, `liên hệ ${t.lien_he}`, t.nguoi_qt, ngayGio(t.tao_luc)].filter(Boolean).join('. '))), nut('Duyệt', () => lenhT(t.id, 'duyet'), 'Đã duyệt ' + t.ten, true), nut('Từ chối', () => lenhT(t.id, 'tu_choi'), 'Đã từ chối')))),
    ca.length > 0 && h('section.to', h('h2', `${ca.length} kỳ thi xin mở`), h('p.mo', 'Mở kỳ thi để xem đề, danh sách học sinh, rồi cho phép hoặc trả lại.'),
      ca.map(x => h('div.ky', h('div', h('a', { href: '#/thi/' + x.id }, h('b', x.ten)), h('div.mo.nho', [x.mon && `Môn ${x.mon}`, `${x.so_em} em`, `thi lúc ${ngayGio(x.gio_du_kien)}`, x.chu_ten, toi.quan_tri && x.ten_truong].filter(Boolean).join(', '))), h('a.nut.gon', { href: '#/thi/' + x.id }, 'Xem đề'), nut('Cho phép mở', () => api(`/api/tt/ky/${x.id}/duyet`, { duoc: true }), 'Đã cho phép mở ' + x.ten, true)))),
    nguoi.length > 0 && h('section.to', h('h2', `${nguoi.length} giáo viên xin tài khoản`), h('p.mo', 'Chỉ duyệt người bạn biết là giáo viên của trường: tài khoản này soạn đề và tổ chức thi được.'),
      nguoi.map(t => h('div.ky', h('div', h('b', t.ten), h('div.mo.nho', [t.dang_nhap, t.don_vi, toi.quan_tri && t.ten_truong].filter(Boolean).join(', '))), nut('Duyệt', () => lenhN(t.id, 'duyet'), 'Đã duyệt ' + t.ten, true), nut('Từ chối', () => lenhN(t.id, 'tu_choi'), 'Đã từ chối')))));
}

// Dải trên trang của một ca thi: quản trị trường cho phép hoặc trả lại.
export function daiDuyet(k, moLai) {
  const p = k.duyet;
  if (!p || k.cac_ca.length) return null;
  const T = `/api/tt/ky/${k.id}/duyet`;
  if (p.trang_thai === 'cho' && k.duyet_duoc) return h('div.bao.canh.dai', h('span', `${k.chu_ten || 'Giáo viên'} xin mở kỳ thi này lúc ${ngayGio(p.xin)}. Xem câu hỏi, danh sách và đề đã trộn ở các bước dưới đây.`), h('div.hang',
    h('button.nut.gon.chinh', { onclick: ev => lam(ev.target, async () => { await api(T, { duoc: true }); moLai(); }, 'Đã cho phép mở kỳ thi') }, 'Cho phép mở'),
    h('button.nut.gon', { onclick: () => hop({ ten: 'Trả lại cho giáo viên', nut: 'Trả lại', noiDung: [h('label.o', 'Cần sửa gì', h('textarea', { name: 'ly_do', rows: 3, maxlength: 300, required: true }), h('small', 'Giáo viên sẽ đọc được dòng này.'))], luu: async f => { await api(T, { duoc: false, ly_do: f.ly_do.value }); setTimeout(moLai, 50); } }) }, 'Trả lại')));
  if (p.trang_thai === 'cho') return h('p.bao', 'Đã gửi duyệt, đang chờ quản trị trường cho phép mở kỳ thi.');
  if (p.trang_thai === 'tra_lai') return h('p.bao.canh', `${p.nguoi} trả lại lúc ${ngayGio(p.luc)}: ${p.ly_do || 'không ghi lý do'}. Sửa xong thì gửi duyệt lại ở bước Tổ chức thi.`);
  return h('p.bao.duoc', `${p.nguoi} đã cho phép mở kỳ thi. Sửa đề hay danh sách thì phải gửi duyệt lại.`);
}

// ---------- Các trường ----------

const TT_TRUONG = { hoat_dong: 'Đang dùng', khoa: 'Đã khóa', cho_duyet: 'Chờ duyệt' };
export async function veTruong(khung, taiLai) {
  const d = await api('/api/qt/truong'), ds = d.ds.filter(t => t.trang_thai !== 'cho_duyet').sort((a, b) => a.ten.localeCompare(b.ten, 'vi')), cho = d.ds.length - ds.length;
  const lenh = o => api('/api/qt/truong', o);
  const oT = (t = {}) => [h('label.o', 'Tên trường', h('input', { name: 'ten', required: true, minlength: 3, maxlength: 80, value: t.ten || '', placeholder: 'Trường THCS Nguyễn Trãi' })), h('label.o', 'Địa chỉ', h('input', { name: 'noi', maxlength: 120, value: t.noi || '', placeholder: 'Xã, phường' })), oTinh(d.cac_tinh, t.tinh), h('label.o', 'Điện thoại hoặc email', h('input', { name: 'lien_he', maxlength: 80, value: t.lien_he || '' }))];
  const them = () => hop({ ten: 'Thêm trường', nut: 'Thêm trường', noiDung: [...oT(), h('h3', 'Quản trị của trường'), h('label.o', 'Họ và tên', h('input', { name: 'ho_ten', required: true, maxlength: 60 })), h('label.o', 'Tên đăng nhập', h('input', { name: 'dang_nhap', required: true, maxlength: 60, autocapitalize: 'none', spellcheck: 'false', autocomplete: 'off' }), h('small', 'Email, số điện thoại, hoặc chữ không dấu viết liền'))],
    luu: async f => { const v = { ten: f.ten.value, ho_ten: f.ho_ten.value, dn: f.dang_nhap.value }, r = await lenh({ lenh: 'them', ten: v.ten, noi: f.noi.value, tinh: f.tinh.value, lien_he: f.lien_he.value, ho_ten: v.ho_ten, dang_nhap: v.dn });
      setTimeout(async () => { await hop({ ten: 'Đã thêm trường', nut: null, huy: 'Đóng', noiDung: [h('p', `Gửi cho ${v.ho_ten} hai dòng dưới đây, người này đặt mật khẩu mới khi đăng nhập lần đầu.`), h('div.the-ma', h('span.mo', 'Tên đăng nhập'), h('b', { style: 'letter-spacing:0;overflow-wrap:anywhere' }, v.dn)), h('div.the-ma', h('span.mo', 'Mật khẩu'), h('b', r.mat_khau))] }); taiLai(); }, 50); } });
  const sua = t => hop({ ten: t.ten, nut: 'Lưu', noiDung: [...oT(t), h('label.o', 'Số em thi cùng lúc nhiều nhất', h('input', { name: 'toi_da_em', type: 'number', min: 0, max: 100000, value: t.toi_da_em || 0 }), h('small', 'Tính trên các kỳ thi đang mở của trường. Để 0 là không giới hạn.')),
    h('div.hang.ngan', t.trang_thai === 'khoa' ? h('button.nut.gon', { type: 'button', onclick: ev => { const o = ev.target.closest('dialog'); lam(ev.target, async () => { await lenh({ id: t.id, lenh: 'mo' }); o.close(); taiLai(); }, 'Đã mở khóa'); } }, 'Mở khóa trường')
      : h('button.nut.gon.nguy', { type: 'button', onclick: async ev => { ev.target.closest('dialog').close(); if (await hop({ ten: `Khóa ${t.ten}?`, nut: 'Khóa trường', noiDung: [h('p', 'Mọi giáo viên của trường bị đưa ra ngay và không đăng nhập được. Học sinh đang làm bài vẫn làm tiếp, nhưng chỉ bạn điều khiển được các kỳ thi đó. Dữ liệu giữ nguyên.')], luu: () => lenh({ id: t.id, lenh: 'khoa' }) })) { mach('Đã khóa ' + t.ten); taiLai(); } } }, 'Khóa trường'))],
    luu: async f => { await lenh({ id: t.id, lenh: 'sua', ten: f.ten.value, noi: f.noi.value, tinh: f.tinh.value, lien_he: f.lien_he.value, toi_da_em: +f.toi_da_em.value || 0 }); mach('Đã lưu'); setTimeout(taiLai, 50); } });
  const bang = h('div'), tim = h('input', { type: 'search', placeholder: 'Tìm trường', 'aria-label': 'Tìm trường', hidden: ds.length < 9, oninput: () => ve() });
  const ve = () => { const l = tim.value.toLowerCase(), co = ds.filter(t => !l || `${t.ten} ${t.noi || ''} ${t.ma} ${t.ma_chung || ''}`.toLowerCase().includes(l));
    thay(bang, !ds.length ? h('section.to.trong.xep', h('h2', 'Chưa có trường nào'), h('p', 'Thêm trường và gửi tài khoản cho người phụ trách, hoặc gửi địa chỉ web giáo viên cho các trường tự bấm “Đăng ký trường”.'))
      : h('section.to.cuon', h('table.b', { style: 'min-width:820px' }, h('thead', h('tr', h('th', 'Mã'), h('th', 'Trường'), h('th', 'Quản trị'), h('th.p', 'Giáo viên'), h('th.p', 'Kỳ thi'), h('th.p', 'Hạn mức'), h('th', 'Tình trạng'), h('th'))),
        h('tbody', co.map(t => h('tr', h('td.ma', t.ma_chung || t.ma), h('td', h('b', t.ten), (t.noi || t.tinh) && h('div.mo.nho', [t.noi, t.tinh].filter(Boolean).join(', '))), h('td.nho', t.nguoi_qt || 'Chưa có'), h('td.p', h('a', { href: '#/tai-khoan/' + t.id }, t.giao_vien)), h('td.p', t.so_ca), h('td.p', t.toi_da_em ? t.toi_da_em + ' em' : 'Không'), h('td' + (t.trang_thai === 'khoa' ? '.do' : ''), TT_TRUONG[t.trang_thai]), h('td.p', h('button.nut.gon', { onclick: () => sua(t) }, 'Sửa')))))))); };
  khung('truong', h('div.tieu', h('div', h('h1', 'Các trường'), h('p.mo', `${ds.length} trường dùng chung máy chủ này`)), h('div.hang', tim, h('button.nut.chinh', { onclick: them }, 'Thêm trường'))), cho > 0 && h('p.bao.canh', { style: 'margin-bottom:16px' }, `${cho} trường đang chờ duyệt. `, h('a', { href: '#/duyet' }, 'Mở danh sách')), bang,
    ds.length > 0 && h('p.mo.nho', { style: 'margin-top:14px' }, 'Thi chung một đề: ghi tên trường hoặc mã trường vào cột “Tên trường” trong danh sách học sinh, rồi mở kỳ thi. Mỗi trường nhận một mã kỳ thi riêng.', ds.some(t => t.ma_chung) && ' Danh sách cũ ghi mã dạng T001 vẫn dùng được.'));
  ve();
}

// ---------- Tổng hợp điểm ----------

export async function veTongHop(khung, toi) {
  const v = (await api('/api/gv/viec')).ds.filter(x => x.ca?.trang_thai === 'da_cham'), chon = new Set(), kq = h('div');
  const kys = () => v.filter(x => chon.has(x.id)).flatMap(x => x.ca.ky);
  const nut = h('button.nut.chinh', { disabled: true, onclick: ev => lam(ev.target, xem) }, 'Tổng hợp');
  const nhan = () => { nut.disabled = !chon.size; nut.textContent = chon.size ? `Tổng hợp ${chon.size} kỳ thi` : 'Tổng hợp'; };
  async function xem() {
    const q = kys().join(','), d = await api('/api/gv/tong-hop?ca=' + q), nhieu = new Set(d.ca.map(c => c.ten_truong)).size > 1;
    const ten = c => h('th.p', { title: c.ten }, c.mon || c.ten, (nhieu || d.ca.filter(x => x.mon === c.mon).length > 1) && h('div.mo', { style: 'font-weight:400' }, nhieu ? c.ten_truong : c.ten));
    const o = (x, vang) => h('td.p', x != null ? diem(x) : vang ? 'Vắng' : '');
    thay(kq, h('section.to', h('div.tieu', h('h2', 'Trung bình theo lớp'), h('div.hang', h('a.nut.chinh', { href: `/bien-ban?gop=1&ca=${q}`, target: '_blank' }, 'In biên bản tổng hợp'), h('a.nut', { href: '/api/gv/tong-hop.xlsx?ca=' + q }, 'Tải Excel'))), h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Lớp'), nhieu && h('th', 'Trường'), h('th.p', 'Số em'), d.ca.map(ten))), h('tbody', d.lop.map(l => h('tr', h('td', h('b', l.lop || 'Không ghi lớp')), nhieu && h('td', l.ten_truong), h('td.p', l.so_em), l.tb.map(x => o(x)))))))),
      h('section.to', h('h2', { style: 'margin-bottom:8px' }, `${d.em.length} học sinh`), h('div.cuon', { style: 'max-height:62vh;overflow:auto' }, h('table.b.dinh', h('thead', h('tr', h('th', 'SBD'), h('th', 'Họ và tên'), h('th', 'Lớp'), nhieu && h('th', 'Trường'), d.ca.map(ten), h('th.p', 'Tổng'))), h('tbody', d.em.map(e => h('tr', h('td.so', e.sbd), h('td', e.ho_ten), h('td', e.lop), nhieu && h('td', e.ten_truong), e.diem.map((x, i) => o(x, e.vang[i])), h('td.p', h('b', e.so_bai ? diem(e.tong) : ''))))))),
        h('p.mo.nho', { style: 'margin-top:10px' }, 'Cùng trường, cùng số báo danh và cùng họ tên thì tính là một em.')));
    kq.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }
  khung('tong-hop', h('div.tieu', h('div', h('h1', 'Tổng hợp điểm'), h('p.mo', 'Chọn các kỳ thi để ghép điểm nhiều môn vào một bảng')), v.length > 0 && nut),
    !v.length ? h('section.to.trong', h('h2', 'Chưa có kỳ thi nào đã chấm'), h('p', 'Chấm xong từ một kỳ thi trở lên thì gộp được điểm các môn của từng em vào một bảng ở đây.'))
      : h('section.to.bang-ca', v.map(x => h('label.dong-ca', h('input', { type: 'checkbox', onchange: ev => { ev.target.checked ? chon.add(x.id) : chon.delete(x.id); nhan(); } }), h('span.ten', h('b', x.ten), h('span.mo.nho', [x.mon && `Môn ${x.mon}`, ngay(x.gio_du_kien), `${x.ca.da_vao} em dự thi`, x.chu_ten, x.ca.lop?.length > 0 && 'lớp ' + x.ca.lop.join(', '), toi.quan_tri && (x.ca.ky.length > 1 && !x.ca.lop ? `${x.ca.ky.length} trường` : x.ten_truong)].filter(Boolean).join(', ')))))), h('div', { style: 'margin-top:16px' }, kq));
}

// ---------- Nhật ký ----------

export const VIEC = {
  thiet_lap: 'Thiết lập máy chủ', dang_nhap: 'Đăng nhập', dang_ky: 'Đăng ký tài khoản', doi_mat_khau: 'Đổi mật khẩu', ma_dang_ky: 'Tạo mã đăng ký', bo_ma_dang_ky: 'Bỏ mã đăng ký',
  truong_dang_ky: 'Trường xin vào hệ thống', truong_duyet: 'Duyệt trường', truong_tu_choi: 'Từ chối trường', truong_khoa: 'Khóa trường', truong_mo: 'Mở khóa trường', truong_sua: 'Sửa thông tin trường', truong_them: 'Thêm trường', truong_duyet_ca: 'Yêu cầu duyệt kỳ thi',
  tk_duyet: 'Duyệt tài khoản', tk_tu_choi: 'Từ chối tài khoản', tk_khoa: 'Khóa tài khoản', tk_mo: 'Mở khóa tài khoản', tk_vai: 'Đổi quyền', tk_tu_mo_ca: 'Quyền tự mở kỳ thi', tk_dat_lai: 'Đặt lại mật khẩu', tk_them: 'Thêm tài khoản', tk_sua: 'Sửa hồ sơ giáo viên', tk_xoa: 'Xóa tài khoản', tk_dang_xuat: 'Đăng xuất từ xa', tk_cap_hoc: 'Đặt cấp học', tk_chia_de: 'Quyền chia sẻ đề', sua_ho_so: 'Tự sửa hồ sơ', truong_tinh: 'Khai tỉnh của trường',
  de_chia: 'Chia sẻ đề', de_thu_hoi: 'Thu hồi đề đã chia', de_lay_ban: 'Lấy bản đề được chia',
  ca_xin_duyet: 'Xin mở kỳ thi', ca_duyet: 'Cho phép mở kỳ thi', ca_tra_lai: 'Trả lại kỳ thi', ca_mo: 'Mở kỳ thi', ca_nap_goi: 'Nạp gói đề', ca_mo_de: 'Mở đề', ca_han_vao: 'Đổi giờ nhận học sinh vào làm', ca_ket_thuc: 'Kết thúc kỳ thi', ca_mo_dap_an: 'Chấm bài', ca_dong: 'Đóng kỳ thi để sửa', ca_xoa: 'Xóa kỳ thi', ca_doi_ma: 'Đổi mã kỳ thi', ca_can_ma_rieng: 'Đổi cách vào thi', ca_tu_ket: 'Đổi cách kết thúc kỳ thi', ca_cho_bat_dau: 'Quyền tự bắt đầu', ca_giao: 'Giao người phụ trách',
  tt_xin: 'Gửi yêu cầu kết nối', mot_quan_tri: 'Chuyển sang một quản trị tổng', nhieu_quan_tri: 'Cho phép quản trị hệ thống riêng', dung_rieng: 'Dùng riêng máy này', tt_noi: 'Nối với quản trị trung tâm', tt_ngat: 'Ngắt quản trị trung tâm', de_gui: 'Gửi đề sang máy chủ khác', nhap_cu: 'Nhập dữ liệu cũ', mc_trang_chu: 'Sửa tên và thông báo', mc_cho_http: 'Cho giáo viên vào bằng http', mc_chi_https: 'Bắt máy học sinh cài chứng chỉ', mc_nhieu_truong: 'Nhiều trường dùng chung', mc_dia_chi_ngoai: 'Đổi địa chỉ Internet', mc_internet_tam: 'Địa chỉ Internet tạm', mc_tao_ma_ghep: 'Tạo mã ghép máy dự phòng', mc_bo_du_phong: 'Bỏ máy dự phòng', mc_tiep_quan: 'Tiếp quản máy chính',
};
export async function veNhatKy(khung, toi) {
  const [ds, tr] = await Promise.all([api('/api/qt/nhat-ky'), toi.nhieu_truong && toi.quan_tri ? api('/api/qt/truong') : { ds: [] }]);
  const ten = Object.fromEntries(tr.ds.map(t => [t.id, t.ten])), bang = h('tbody'), MOI_LAN = 60;
  let hien = MOI_LAN;
  const tim = h('input', { type: 'search', placeholder: 'Tìm người, việc, kỳ thi', 'aria-label': 'Tìm trong nhật ký', oninput: () => { hien = MOI_LAN; ve(); } }), them = h('button.nut', { type: 'button', onclick: () => { hien += 2 * MOI_LAN; ve(); } });
  const ve = () => { const l = tim.value.toLowerCase(); let truoc = '';
    const khop = ds.filter(x => !l || `${x.nguoi} ${VIEC[x.viec] || x.viec} ${x.ct || ''} ${ten[x.truong] || ''}`.toLowerCase().includes(l)), con = khop.length - hien;
    them.hidden = con <= 0; them.textContent = `Xem thêm (còn ${con} dòng)`;
    thay(bang, khop.slice(0, hien).map(x => { const n = ngay(x.luc), moi = n !== truoc; truoc = n;
      return [moi && h('tr.ngay', h('td', { colspan: 5 }, h('b', n))), h('tr', h('td.so', gioGiay(x.luc)), h('td', x.nguoi || 'Không rõ'), h('td', VIEC[x.viec] || x.viec), h('td', { style: 'overflow-wrap:anywhere' }, x.ct || ''), tr.ds.length > 0 && h('td.nho', ten[x.truong] || ''))]; })); };
  khung('nhat-ky', h('div.tieu', h('div', h('h1', 'Nhật ký'), h('p.mo', 'Ai đã làm việc gì, lúc nào')), tim), h('section.to.cuon', h('table.b', h('thead', h('tr', ['Lúc', 'Người làm', 'Việc', 'Chi tiết', tr.ds.length > 0 && 'Trường'].filter(Boolean).map(x => h('th', x)))), bang)),
    h('div', { style: 'margin-top:14px' }, them), h('p.mo.nho', { style: 'margin-top:12px' }, 'Trang này đọc được 400 việc mới nhất. Nhật ký chỉ ghi thêm, không ai sửa được từ trang này. Việc của từng học sinh nằm trong nhật ký của kỳ thi, ở bước Kết quả.'));
  ve();
}
