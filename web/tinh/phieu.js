import { $, h, thay, api, ngayGio } from './chung.js';
const q = new URLSearchParams(location.search);
const url = q.get('ky') ? `/api/tt/ky/${encodeURIComponent(q.get('ky'))}/phieu?truong=${encodeURIComponent(q.get('truong') || '')}` : `/api/ca/${encodeURIComponent(q.get('ca') || '')}/phieu`;
try {
  const d = await api(url), con = [];
  let phong = null;
  for (const s of d.thi_sinh) {
    if (s.phong !== phong) con.push(h('h2.phong-in', `Phòng ${phong = s.phong}`));
    con.push(h('div.phieu-em', h('h2', 'Phiếu dự thi'), h('div', d.mon ? `${d.ten}, môn ${d.mon}` : d.ten), h('div.mo', d.truong || ''), h('dl',
      [['Họ và tên', s.ho_ten], ['Ngày sinh', s.ngay_sinh], ['Lớp', s.lop], ['Giờ thi', ngayGio(d.gio_du_kien)], ['Phòng', s.phong]].filter(x => x[1]).map(([a, b]) => [h('dt', a), h('dd', b)]),
      h('dt', 'Số báo danh'), h('dd.lon', s.sbd), d.ma_ca && [h('dt', 'Mã kỳ thi'), h('dd.lon', d.ma_ca)], s.ma_rieng && [h('dt', 'Mã riêng'), h('dd.lon', s.ma_rieng)])));
  }
  thay($('#goc'), h('header.dau', h('h1', `Phiếu dự thi, ${d.thi_sinh.length} em`), h('div.day', d.thi_sinh[0]?.ma_rieng && h('span.mo', 'Mã riêng là mật khẩu của từng em. Phát tận tay, không dán lên bảng.'), h('button.nut.chinh', { onclick: () => print() }, 'In'))), h('main.to-in', con));
} catch (e) { thay($('#goc'), h('main.giua', h('div.to', h('p.bao.loi', e.message)))); }
