// Các bước soạn đề: câu hỏi, danh sách học sinh, trộn đề. Máy trung tâm có thêm gửi trường và gộp kết quả.
import { h, thay, api, mach, lam, hop, ngayGio, hai, diem, chonFile, deCau, phuongAn, congThuc } from './chung.js';

export function suaThongTin(x, xong) {
  const g = x ? new Date(x.gio_du_kien) : new Date(Date.now() + 864e5);
  if (!x) g.setHours(7, 30, 0, 0);
  const luc = `${g.getFullYear()}-${hai(g.getMonth() + 1)}-${hai(g.getDate())}T${hai(g.getHours())}:${hai(g.getMinutes())}`;
  const o = (ten, n, v, t = {}, chu) => h('label.o' + (t.het ? '.het' : ''), ten, h('input', { name: n, value: v, required: true, ...t, het: null }), chu && h('small', chu));
  return hop({ ten: x ? 'Sửa thông tin ca thi' : 'Tạo ca thi', nut: x ? 'Lưu' : 'Tạo ca thi', noiDung: [h('div.luoi-o', o('Tên ca thi', 'ten', x?.ten || '', { het: true, placeholder: 'Kiểm tra giữa học kỳ II, khối 9' }), o('Môn', 'mon', x?.mon || ''), o('Thời gian làm bài (phút)', 'phut', x ? x.thoi_luong / 60 : 45, { type: 'number', min: 1, max: 360 }), o('Giờ thi dự kiến', 'gio', luc, { type: 'datetime-local', het: true }), o('Số mã đề', 'so', x?.so_ma_de || 4, { type: 'number', min: 1, max: 48 }), o('Mã đề đầu tiên', 'dau', x?.ma_de_dau || 101, { type: 'number', min: 1, max: 9000 })), x?.da_tron && h('p.bao.canh', 'Đề đã trộn. Đổi số mã đề thì phải trộn lại.')],
    luu: async f => {
      const b = { ten: f.ten.value, mon: f.mon.value, phut: +f.phut.value, gio_du_kien: new Date(f.gio.value).toISOString(), so_ma_de: +f.so.value, ma_de_dau: +f.dau.value };
      xong(x ? (await api('/api/tt/ky/' + x.id, b, 'PUT'), x.id) : (await api('/api/tt/ky', b)).id);
    } });
}

function cauXem(c, truoc, dung) {
  const d = String(dung ?? c.dap_an);
  return h('div.cau', deCau(c, truoc), c.pa && h('ol', c.pa.map((p, i) => c.loai === 'DS'
    ? h('li', { 'data-k': String.fromCharCode(97 + i) + ')' }, h('span', phuongAn(p), h('b', d[i] === 'D' ? '  Đúng' : '  Sai')))
    : h('li' + (d === String.fromCharCode(65 + i) ? '.dung' : ''), { 'data-k': String.fromCharCode(65 + i) + '.' }, h('span', phuongAn(p))))), c.loai === 'TLN' && h('p', 'Đáp án: ', h('b', d)), h('p.mo', { style: 'font:400 13px var(--chu);margin-top:6px' }, `${diem(c.diem)} điểm`));
}

// k: kỳ thi. khoa: ca thi đang mở nên chỉ xem, không sửa.
export function cacBuocSoan(k, { moLai, khoa, trungTam }) {
  const T = d => '/api/tt/ky/' + k.id + d;
  const tongEm = k.truong.reduce((s, t) => s + t.so_em, 0);
  const banKhoa = () => khoa && h('p.bao', 'Ca thi đang mở nên phần này chỉ xem. Muốn sửa thì đóng ca thi ở bước Tổ chức thi trước.');
  const hoanTat = [k.so_cau > 0 && !k.loi_cau_hoi.length, tongEm > 0, k.da_tron];

  async function nhap(ev, duong, chu, buoc) {
    const [f] = await chonFile('.xlsx'); if (!f) return;
    if (k.da_tron && !await hop({ ten: 'Thay file khác?', nut: 'Thay', noiDung: [h('p', 'Đề đã trộn. Thay file này thì phải trộn lại.')] })) return;
    const b = new FormData(); b.append('file', f);
    ev.target.disabled = true;
    try { const r = await api(T(duong), b); mach(`Đã nhập ${r.so} ${chu}`); moLai(buoc); }
    catch (e) { ev.target.disabled = false; hop({ ten: 'File chưa nhập được', nut: null, huy: 'Đóng', noiDung: [h('p.bao.loi', e.message), h('p', 'Sửa trong Excel rồi nhập lại.')] }); }
  }

  function veCauHoi(noi) {
    const xem = h('div');
    if (k.so_cau) api(T('/cau-hoi')).then(d => thay(xem, congThuc(h('div.xem-de', d.map((c, i) => cauXem(c, d[i - 1])))))).catch(e => thay(xem, h('p.bao.loi', e.message)));
    thay(noi, h('section.to.xep', banKhoa(), h('div.tieu', h('h2', k.so_cau ? `${k.so_cau} câu, tổng ${diem(k.tong_diem)} điểm` : 'Nhập câu hỏi từ Excel'), !khoa && h('div.hang', h('a.nut', { href: '/api/tt/mau/cau-hoi.xlsx' }, 'Tải file mẫu'), h('button.nut' + (k.so_cau ? '' : '.chinh'), { onclick: ev => nhap(ev, '/cau-hoi', 'câu hỏi', 0) }, k.so_cau ? 'Nhập file khác' : 'Chọn file Excel'))),
      !k.so_cau && h('p', 'File mẫu có sẵn ví dụ cho cả ba loại câu: nhiều lựa chọn, đúng sai, trả lời ngắn; có công thức, hình ảnh và nhóm câu dùng chung đoạn dẫn.'),
      k.loi_cau_hoi.length > 0 && h('div.bao.loi', h('b', `${k.loi_cau_hoi.length} chỗ cần sửa trong file Excel`), h('ul', { style: 'padding-left:20px' }, k.loi_cau_hoi.slice(0, 30).map(x => h('li', x)))),
      k.so_cau > 0 && k.tong_diem !== 10 && h('p.bao.canh', `Tổng điểm đang là ${diem(k.tong_diem)}, không phải 10. Nếu đúng ý thì bỏ qua dòng này.`),
      k.so_cau > 0 && h('p.mo', 'Soát lại đề và đáp án dưới đây. Học sinh sẽ thấy câu hỏi đúng như thế này.'), xem,
      hoanTat[0] && !khoa && h('div', h('button.nut.chinh', { onclick: () => moLai(1) }, 'Tiếp: danh sách học sinh'))));
  }

  function veHocSinh(noi) {
    const nhieuTruong = !trungTam && k.truong.length > 1 && !k.mo_chung;
    thay(noi, h('section.to.xep', banKhoa(), h('div.tieu', h('h2', tongEm ? `${tongEm} học sinh` + (trungTam ? `, ${k.truong.length} trường` : '') : 'Nhập danh sách học sinh từ Excel'), !khoa && h('div.hang', h('a.nut', { href: '/api/tt/mau/thi-sinh.xlsx' }, 'Tải file mẫu'), h('button.nut' + (tongEm ? '' : '.chinh'), { onclick: ev => nhap(ev, '/thi-sinh', 'học sinh', 1) }, tongEm ? 'Nhập file khác' : 'Chọn file Excel'))),
      !tongEm && h('p', 'Nhập số báo danh, họ tên và lớp. Học sinh nhập số báo danh và mã kỳ thi, thấy đúng họ tên và lớp thì vào thi. Cột phòng thi dùng để chia giám thị; dán được ảnh thẻ vào cột Ảnh.'),
      nhieuTruong && h('p.bao.canh', `Danh sách có ${k.truong.length} trường. Ca thi của giáo viên dành cho một trường: bỏ cột Trường trong file, hoặc tách thành từng file. Thi chung nhiều trường thì quản trị hệ thống tạo ca thi.`),
      k.mo_chung && k.chua_co && h('p.bao.canh', `Chưa có trong hệ thống: ${k.chua_co.join(', ')}. Ghi đúng mã trường (ở mục Các trường) vào cột “Mã trường”, hoặc thêm trường đó.`),
      tongEm > 0 && h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th.p', 'Số phòng'), h('th.p', 'Số em'), trungTam && h('th'))), h('tbody', k.truong.map(t => h('tr', h('td', t.ten), h('td.p', t.so_phong), h('td.p', t.so_em), trungTam && h('td.p', h('a', { href: `/phieu?ky=${k.id}&truong=${encodeURIComponent(t.ma)}`, target: '_blank' }, 'In phiếu dự thi'))))))),
      tongEm > 0 && !khoa && h('div', h('button.nut.chinh', { onclick: () => moLai(2) }, 'Tiếp: trộn đề'))));
  }

  function veTron(noi) {
    const san = hoanTat[0] && tongEm > 0, xem = h('div');
    const xemDe = async ma => { const d = await lam(null, () => api(T('/de/' + ma))); if (d) thay(xem, h('h3', { style: 'margin-bottom:8px' }, `Mã đề ${ma}`), congThuc(h('div.xem-de', d.de.cau.map((c, i) => cauXem(c, d.de.cau[i - 1], d.dap_an.cau[i].dung))))); };
    const ma = Array.from({ length: k.so_ma_de }, (_, i) => String(k.ma_de_dau + i));
    thay(noi, h('section.to.xep', banKhoa(), h('h2', 'Trộn đề'),
      h('p', `Tạo ${k.so_ma_de} mã đề, từ ${ma[0]} đến ${ma.at(-1)}. Câu hỏi đảo trong từng phần, phương án đảo trong từng câu; các em ngồi liền số báo danh nhận mã đề khác nhau.`),
      !san && h('p.bao.canh', !k.so_cau ? 'Chưa có câu hỏi. Quay lại bước 1.' : k.loi_cau_hoi.length ? 'File câu hỏi còn lỗi. Quay lại bước 1.' : 'Chưa có danh sách học sinh. Quay lại bước 2.'),
      k.da_tron && h('p.bao.duoc', 'Đã trộn xong. Chọn một mã đề để soát lại.'),
      h('div.hang', !khoa && h('button.nut' + (k.da_tron ? '' : '.chinh'), { disabled: !san, onclick: async ev => { const n = ev.target; if (k.da_tron && !await hop({ ten: 'Trộn lại?', nut: 'Trộn lại', noiDung: [h('p', trungTam ? 'Mọi mã mở sẽ đổi. Gói đề đã gửi cho các trường không dùng được nữa, phải gửi lại.' : 'Các mã đề sẽ được sinh lại từ đầu.')] })) return; lam(n, async () => { await api(T('/tron'), {}); moLai(2); }, 'Đã trộn đề'); } }, k.da_tron ? 'Trộn lại' : 'Trộn đề'), k.da_tron && ma.map(m => h('button.nut.gon', { onclick: () => xemDe(m) }, 'Mã ' + m)), k.da_tron && h('a.nut.gon', { href: T('/file-dap-an.xlsx') }, 'Tải bảng đáp án')), xem,
      k.da_tron && !khoa && h('div', h('button.nut.chinh', { onclick: () => moLai(3) }, trungTam ? 'Tiếp: gửi cho trường' : 'Tiếp: mở ca thi'))));
  }

  // ---- Chỉ có trên máy trung tâm ----

  function veGui(noi) {
    if (!k.da_tron) return thay(noi, h('section.to', h('p.bao.canh', 'Chưa trộn đề. Quay lại bước 3.')));
    const cho = h('div.xep');
    const hien = async ev => { const m = await lam(ev?.target, () => api(T('/ma'))); if (!m) return;
      thay(cho, h('div.luoi-o', h('div.the-ma', h('span.mo', 'Mã mở đề, chỉ đọc cho trường đúng giờ thi'), h('b', m.mo_de)), h('div.the-ma', h('span.mo', 'Mã mở đáp án, chỉ cấp sau ca thi'), h('b', m.dap_an))),
        h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th', 'Mã nạp gói'))), h('tbody', k.truong.map(t => h('tr', h('td', t.ten), h('td.ma', m.nap[t.ma]))))), h('div', h('button.nut.gon', { onclick: () => thay(cho, nutHien()) }, 'Ẩn mã'))); };
    const nutHien = () => h('div', h('button.nut', { onclick: hien }, 'Hiện các mã'));
    thay(cho, nutHien());
    thay(noi, h('section.to.xep', h('div.tieu', h('h2', 'Gói đề cho từng trường'), k.truong.length > 1 && h('a.nut', { href: T('/moi-goi.zip') }, 'Tải tất cả (.zip)')),
      h('p', 'Gửi file qua Internet hoặc USB. Đề và đáp án trong gói vẫn khóa, trường nạp trước được mà không đọc được đề.'),
      h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th.p', 'Số em'), h('th'))), h('tbody', k.truong.map(t => h('tr', h('td', t.ten), h('td.p', t.so_em), h('td.p', h('a.nut.gon.chinh', { href: T('/goi/' + encodeURIComponent(t.ma)) }, 'Tải gói đề'))))))),
    h('section.to.xep', h('h2', 'Các mã mở'), h('p', 'Ai có mã mở đề là đọc được đề. Gửi mã nạp gói bằng đường khác với file, chẳng hạn nhắn tin riêng.'), cho));
  }

  function veKetQua(noi) {
    if (!k.da_tron) return thay(noi, h('section.to', h('p.bao.canh', 'Chưa trộn đề.')));
    const xem = h('div', { style: 'margin-top:16px' });
    if (k.truong.some(t => t.nhap_luc)) api(T('/bang-diem')).then(d => thay(xem, phoDiem(d.map(x => ({ diem: x.diem, vang: x.vang })), k.tong_diem),
      h('section.to', h('div.tieu', h('h2', 'Bảng điểm'), h('a.nut.chinh', { href: T('/file-bang-diem.xlsx') }, 'Tải bảng điểm Excel')), bangDiem(d.map(x => ({ ...x, vang: x.vang })), true)))).catch(e => thay(xem, h('p.bao.loi', e.message)));
    const nhapKQ = async ev => {
      const fs = await chonFile('.ketqua', true); if (!fs.length) return;
      const b = new FormData(); fs.forEach(f => b.append('file', f));
      const r = await lam(ev.target, () => api(T('/ket-qua'), b)); if (!r) return;
      moLai(4);
      hop({ ten: 'Kết quả nhập file', nut: null, huy: 'Đóng', noiDung: r.map((x, i) => x.loi ? h('p.bao.loi', `${fs[i].name}: ${x.loi}`) : h('p.bao' + (x.lech_diem ? '.canh' : '.duoc'), `${x.truong}: ${x.so_bai} em, vắng ${x.vang}.` + (x.lech_diem ? ` ${x.lech_diem} em có điểm trường chấm khác điểm trung tâm chấm lại (hoặc trường chưa chấm). Bảng điểm dùng điểm của trung tâm.` : ''))) });
    };
    thay(noi, h('section.to.xep', h('div.tieu', h('h2', 'File kết quả các trường gửi về'), h('button.nut.chinh', { onclick: nhapKQ }, 'Chọn file kết quả')), h('p', 'Chọn được nhiều file cùng lúc. Chương trình kiểm chữ ký, tự chấm lại từng bài; nạp lại cùng một trường thì thay kết quả cũ.'),
      h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th.p', 'Số em'), h('th', 'Tình trạng'))), h('tbody', k.truong.map(t => h('tr', h('td', t.ten), h('td.p', t.so_em), h('td', t.nhap_luc ? `Đã nhận ${t.so_bai} bài lúc ${ngayGio(t.nhap_luc)}` : 'Chưa có')))))), xem);
  }

  return [
    { ten: 'Câu hỏi', xong: hoanTat[0], ve: veCauHoi }, { ten: 'Học sinh', xong: hoanTat[1], ve: veHocSinh }, { ten: 'Trộn đề', xong: hoanTat[2], ve: veTron },
    ...(trungTam ? [{ ten: 'Gửi trường', xong: k.da_tron, ve: veGui }, { ten: 'Kết quả', xong: k.truong.some(t => t.nhap_luc), ve: veKetQua }] : []),
  ];
}

// ---------- Phổ điểm và bảng điểm, dùng chung ----------

export function phoDiem(ds, tong) {
  const co = ds.filter(x => x.diem != null && !x.vang), cao = Math.max(10, tong || 0);
  const o = Array(10).fill(0); for (const x of co) o[Math.min(9, Math.floor(x.diem / cao * 10))]++;
  const dinh = Math.max(1, ...o), tb = co.reduce((s, x) => s + x.diem, 0) / (co.length || 1);
  return h('section.to', h('div.tieu', h('h2', 'Phổ điểm'), h('span', `${co.length} em có điểm, trung bình ${diem(tb)}, vắng ${ds.filter(x => x.vang).length}`)),
    h('div.pho', { role: 'img', 'aria-label': 'Số em theo khoảng điểm: ' + o.map((n, i) => `${diem(i * cao / 10)} đến ${diem((i + 1) * cao / 10)}: ${n}`).join('; ') }, o.map((n, i) => h('div', n || '', h('i', { style: `height:${100 * n / dinh}%` }), h('span', `${diem(i * cao / 10)}–${diem((i + 1) * cao / 10)}`)))));
}

export function bangDiem(ds, coTruong) {
  return h('div.cuon', { style: 'max-height:62vh;overflow:auto' }, h('table.b.dinh', h('thead', h('tr', ['SBD', 'Họ và tên', 'Lớp', coTruong && 'Trường', 'Phòng', 'Mã đề'].filter(Boolean).map(x => h('th', x)), h('th.p', 'Điểm'), h('th.p', 'Rời màn hình'))),
    h('tbody', ds.map(x => h('tr', h('td.so', x.sbd), h('td', x.ho_ten), h('td', x.lop), coTruong && h('td', x.truong), h('td', x.phong), h('td', x.ma_de), h('td.p', h('b', x.diem == null ? 'Chưa có' : x.vang ? 'Vắng' : diem(x.diem))), h('td.p', x.roi || ''))))));
}
