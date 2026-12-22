import { $, h, thay, api, mach, lam, hop, ngayGio, hai, diem, chonFile, deCau, phuongAn, congThuc, den, WEB } from './chung.js';

const goc = $('#goc');
let vai = '', k = null, buoc = 0;
const T = d => '/api/tt/ky/' + k.id + d;

function vao() {
  const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
  thay(goc, h('main.giua', h('div.to', h('form.xep', { onsubmit: async ev => {
    ev.preventDefault(); const n = $('button', ev.target); n.disabled = true; loi.hidden = true;
    try { await api('/api/qt/dang-nhap', { mat_khau: ev.target.mk.value }); ds(); } catch (e) { loi.textContent = e.message; loi.hidden = false; n.disabled = false; }
  } }, h('h1', 'Trung tâm khảo thí'), h('label.o', 'Mật khẩu quản trị', h('input', { name: 'mk', type: 'password', required: true, autocomplete: 'current-password' })), loi, h('button.nut.chinh', { style: 'width:100%' }, 'Đăng nhập'), WEB && h('p.mo', 'Bản chạy trên web có sẵn mật khẩu: ', h('b', WEB.matKhau), '. Nếu bạn đã đổi thì dùng mật khẩu mới.')))));
}

function khung(...con) {
  thay(goc, h('header.dau', h('h1', 'Trung tâm khảo thí'), h('nav', vai === 'tat_ca' && !WEB && [h('a', { href: '/trung-tam', 'aria-current': 'page' }, 'Trung tâm'), h('a', { href: '/quan-tri' }, 'Ca thi')]), h('div.day', h('button.nut.gon', { onclick: () => api('/api/dang-xuat', {}).then(vao) }, 'Đăng xuất'))), h('main.than', con));
}

const tinhTrang = x => { const nhap = x.truong.filter(t => t.nhap_luc).length; return nhap ? `Đã có kết quả ${nhap}/${x.truong.length} trường` : x.da_tron ? 'Đã trộn đề' : 'Đang soạn'; };

async function ds() {
  k = null;
  let d; try { d = await api('/api/tt/ky'); } catch (e) { if (e.ma === 401) return vao(); return khung(h('p.bao.loi', e.message)); }
  khung(h('div.tieu', h('h2', 'Các kỳ thi'), h('div.hang', h('button.nut', { onclick: ev => lam(ev.target, async () => { mo((await api('/api/tt/mau', {})).id, 4); }, 'Đã tạo kỳ thi thử với 10 câu hỏi và 30 thí sinh mẫu') }, 'Tạo kỳ thi thử có sẵn dữ liệu'), h('button.nut.chinh', { onclick: () => suaThongTin(null) }, 'Tạo kỳ thi'))),
    h('section.to', d.length ? d.map(x => h('div.ky', h('div', h('b', x.ten), h('div.mo.nho', `Môn ${x.mon}, ${ngayGio(x.gio_du_kien)}, ${x.truong.reduce((s, t) => s + t.so_em, 0)} em`)), h('span', tinhTrang(x)), h('button.nut.gon', { onclick: () => mo(x.id) }, 'Mở'))) : h('p', 'Chưa có kỳ thi nào. Tạo kỳ thi thử để xem trọn quy trình, hoặc tạo kỳ thi thật của bạn.')));
}

function suaThongTin(x) {
  const g = x ? new Date(x.gio_du_kien) : new Date(Date.now() + 7 * 864e5);
  if (!x) g.setHours(7, 30, 0, 0);
  const luc = `${g.getFullYear()}-${hai(g.getMonth() + 1)}-${hai(g.getDate())}T${hai(g.getHours())}:${hai(g.getMinutes())}`;
  const o = (ten, n, v, t = {}, chu) => h('label.o' + (t.het ? '.het' : ''), ten, h('input', { name: n, value: v, required: true, ...t, het: null }), chu && h('small', chu));
  return hop({ ten: x ? 'Sửa thông tin kỳ thi' : 'Tạo kỳ thi', nut: x ? 'Lưu' : 'Tạo kỳ thi', noiDung: [h('div.luoi-o', o('Tên kỳ thi', 'ten', x?.ten || '', { het: true, placeholder: 'Kiểm tra cuối học kỳ I năm học 2026–2027' }), o('Môn', 'mon', x?.mon || ''), o('Thời gian làm bài (phút)', 'phut', x ? x.thoi_luong / 60 : 90, { type: 'number', min: 1, max: 360 }), o('Giờ thi dự kiến', 'gio', luc, { type: 'datetime-local', het: true }), o('Số mã đề', 'so', x?.so_ma_de || 4, { type: 'number', min: 1, max: 48 }), o('Mã đề đầu tiên', 'dau', x?.ma_de_dau || 101, { type: 'number', min: 1, max: 9000 })), x?.da_tron && h('p.bao.canh', 'Đã trộn đề rồi. Đổi tên, giờ hay thời gian thì phải xuất lại gói đề; đổi số mã đề thì phải trộn lại.')],
    luu: async f => {
      const b = { ten: f.ten.value, mon: f.mon.value, phut: +f.phut.value, gio_du_kien: new Date(f.gio.value).toISOString(), so_ma_de: +f.so.value, ma_de_dau: +f.dau.value };
      if (x) { await api('/api/tt/ky/' + x.id, b, 'PUT'); mo(x.id); } else mo((await api('/api/tt/ky', b)).id, 0);
    } });
}

async function mo(id, b) {
  k = await api('/api/tt/ky/' + id);
  const tongEm = k.truong.reduce((s, t) => s + t.so_em, 0);
  k.tongEm = tongEm;
  const xong = [k.so_cau > 0 && !k.loi_cau_hoi.length, tongEm > 0, k.da_tron, k.da_tron, k.truong.some(t => t.nhap_luc)];
  buoc = b ?? (xong[2] ? 3 : xong[1] ? 2 : xong[0] ? 1 : 0);
  if (b === 4) buoc = 3;
  veKy(xong);
}

function veKy(xong) {
  const ten = ['Câu hỏi', 'Thí sinh', 'Trộn đề', 'Gửi trường', 'Kết quả'];
  khung(h('div.tieu', h('div', h('button.nut-chu', { onclick: ds }, 'Tất cả kỳ thi'), h('h1', k.ten), h('p.mo', `Môn ${k.mon}, ${k.thoi_luong / 60} phút, ${ngayGio(k.gio_du_kien)}`)), h('div.hang', h('button.nut.gon', { onclick: () => suaThongTin(k) }, 'Sửa thông tin'), h('button.nut.gon.nguy', { onclick: xoa }, 'Xóa'))),
    h('ol.buoc', ten.map((t, i) => h(xong[i] ? 'li.xong' : 'li', { 'aria-current': i === buoc && 'step' }, h('button', { onclick: () => { buoc = i; veKy(xong); } }, h('span.tron', i + 1), t)))),
    [veCauHoi, veThiSinh, veTron, veGui, veKetQua][buoc]());
}

function xoa() {
  hop({ ten: 'Xóa kỳ thi?', nut: 'Xóa hẳn', noiDung: [h('p.bao.loi', `Đề, đáp án, danh sách ${k.tongEm} em và mọi kết quả của “${k.ten}” sẽ bị xóa khỏi máy này, không lấy lại được.`), h('label.o', 'Gõ XOA để xác nhận', h('input', { name: 'xn', required: true, pattern: 'XOA|xoa|XÓA|xóa', autocomplete: 'off' }))], luu: async () => { await api(T(''), undefined, 'DELETE'); ds(); } });
}

async function nhap(ev, duong, chu) {
  const [f] = await chonFile('.xlsx'); if (!f) return;
  if (k.da_tron && !await hop({ ten: 'Thay file khác?', nut: 'Thay', noiDung: [h('p', 'Đề đã trộn. Thay file này thì phải trộn lại và gửi lại gói đề cho các trường.')] })) return;
  const b = new FormData(); b.append('file', f);
  ev.target.disabled = true;
  try { const r = await api(T(duong), b); mach(`Đã nhập ${r.so} ${chu}`); mo(k.id, buoc); }
  catch (e) { ev.target.disabled = false; hop({ ten: 'File chưa nhập được', nut: null, huy: 'Đóng', noiDung: [h('p.bao.loi', e.message), h('p', 'Sửa trong Excel rồi nhập lại.')] }); }
}

function cauXem(c, truoc, dung) {
  const d = String(dung ?? c.dap_an);
  return h('div.cau', deCau(c, truoc), c.pa && h('ol', c.pa.map((p, i) => c.loai === 'DS'
    ? h('li', { 'data-k': String.fromCharCode(97 + i) + ')' }, h('span', phuongAn(p), h('b', d[i] === 'D' ? '  Đúng' : '  Sai')))
    : h('li' + (d === String.fromCharCode(65 + i) ? '.dung' : ''), { 'data-k': String.fromCharCode(65 + i) + '.' }, h('span', phuongAn(p))))), c.loai === 'TLN' && h('p', 'Đáp án: ', h('b', d)), h('p.mo', { style: 'font:400 13px var(--chu);margin-top:6px' }, `${diem(c.diem)} điểm`));
}

function veCauHoi() {
  const xem = h('div');
  if (k.so_cau) api(T('/cau-hoi')).then(d => thay(xem, congThuc(h('div.xem-de', d.map((c, i) => cauXem(c, d[i - 1])))))).catch(e => thay(xem, h('p.bao.loi', e.message)));
  return h('section.to.xep', h('div.tieu', h('h2', k.so_cau ? `${k.so_cau} câu, tổng ${diem(k.tong_diem)} điểm` : 'Nhập câu hỏi từ Excel'), h('div.hang', h('a.nut', { href: '/api/tt/mau/cau-hoi.xlsx' }, 'Tải file mẫu'), h('button.nut.chinh', { onclick: ev => nhap(ev, '/cau-hoi', 'câu hỏi') }, k.so_cau ? 'Nhập file khác' : 'Chọn file Excel'))),
    !k.so_cau && h('p', 'File mẫu có sẵn ví dụ cho cả ba loại câu: nhiều lựa chọn, đúng sai, trả lời ngắn; có công thức, hình ảnh và nhóm câu dùng chung đoạn dẫn.'),
    k.loi_cau_hoi.length > 0 && h('div.bao.loi', h('b', `${k.loi_cau_hoi.length} chỗ cần sửa trong file Excel`), h('ul', { style: 'padding-left:20px' }, k.loi_cau_hoi.slice(0, 30).map(x => h('li', x)))),
    k.so_cau > 0 && k.tong_diem !== 10 && h('p.bao.canh', `Tổng điểm đang là ${diem(k.tong_diem)}, không phải 10. Nếu đúng ý thì bỏ qua dòng này.`),
    k.so_cau > 0 && h('p.mo', 'Soát lại đề và đáp án dưới đây. Học sinh sẽ thấy câu hỏi đúng như thế này.'), xem);
}

function veThiSinh() {
  return h('section.to.xep', h('div.tieu', h('h2', k.tongEm ? `${k.tongEm} thí sinh, ${k.truong.length} trường` : 'Nhập danh sách thí sinh từ Excel'), h('div.hang', h('a.nut', { href: '/api/tt/mau/thi-sinh.xlsx' }, 'Tải file mẫu'), h('button.nut.chinh', { onclick: ev => nhap(ev, '/thi-sinh', 'thí sinh') }, k.tongEm ? 'Nhập file khác' : 'Chọn file Excel'))),
    k.tongEm ? h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Mã trường'), h('th', 'Tên trường'), h('th.p', 'Số phòng'), h('th.p', 'Số em'), h('th'))), h('tbody', k.truong.map(t => h('tr', h('td', t.ma), h('td', t.ten), h('td.p', t.so_phong), h('td.p', t.so_em), h('td.p', h('a', { href: `/phieu?ky=${k.id}&truong=${encodeURIComponent(t.ma)}`, target: '_blank' }, 'In phiếu dự thi'))))))) : h('p', 'Chỉ bắt buộc có số báo danh và họ tên. Mã riêng để trống thì chương trình tự sinh. Dán được ảnh thẻ vào cột Ảnh.'));
}

function veTron() {
  const san = k.so_cau > 0 && !k.loi_cau_hoi.length && k.tongEm > 0;
  const xem = h('div');
  const xemDe = async ma => { const d = await lam(null, () => api(T('/de/' + ma))); if (d) thay(xem, h('h3', { style: 'margin-bottom:8px' }, `Mã đề ${ma}`), congThuc(h('div.xem-de', d.de.cau.map((c, i) => cauXem(c, d.de.cau[i - 1], d.dap_an.cau[i].dung))))); };
  const ma = Array.from({ length: k.so_ma_de }, (_, i) => String(k.ma_de_dau + i));
  return h('section.to.xep', h('h2', 'Trộn đề'),
    h('p', `Tạo ${k.so_ma_de} mã đề, từ ${ma[0]} đến ${ma.at(-1)}. Câu hỏi đảo trong từng phần, phương án đảo trong từng câu; các em ngồi liền số báo danh nhận mã đề khác nhau.`),
    !san && h('p.bao.canh', !k.so_cau ? 'Chưa có câu hỏi. Quay lại bước 1.' : k.loi_cau_hoi.length ? 'File câu hỏi còn lỗi. Quay lại bước 1.' : 'Chưa có danh sách thí sinh. Quay lại bước 2.'),
    k.da_tron && h('p.bao.duoc', 'Đã trộn xong. Chọn một mã đề để soát lại.'),
    h('div.hang', h('button.nut' + (k.da_tron ? '' : '.chinh'), { disabled: !san, onclick: async ev => { const n = ev.target; if (k.da_tron && !await hop({ ten: 'Trộn lại?', nut: 'Trộn lại', noiDung: [h('p', 'Mọi mã mở sẽ đổi. Gói đề đã gửi cho các trường không dùng được nữa, phải gửi lại.')] })) return; lam(n, async () => { await api(T('/tron'), {}); await mo(k.id, 2); }, 'Đã trộn đề'); } }, k.da_tron ? 'Trộn lại' : 'Trộn đề'), k.da_tron && ma.map(m => h('button.nut.gon', { onclick: () => xemDe(m) }, 'Mã ' + m)), k.da_tron && h('a.nut.gon', { href: T('/file-dap-an.xlsx') }, 'Tải bảng đáp án')), xem);
}

function veGui() {
  if (!k.da_tron) return h('section.to', h('p.bao.canh', 'Chưa trộn đề. Quay lại bước 3.'));
  const noi = h('div.xep');
  const hien = async ev => { const m = await lam(ev?.target, () => api(T('/ma'))); if (!m) return;
    thay(noi, h('div.luoi-o', h('div.the-ma', h('span.mo', 'Mã mở đề, chỉ đọc cho trường đúng giờ thi'), h('b', m.mo_de)), h('div.the-ma', h('span.mo', 'Mã mở đáp án, chỉ cấp sau ca thi'), h('b', m.dap_an))),
      h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th', 'Mã nạp gói'))), h('tbody', k.truong.map(t => h('tr', h('td', t.ten), h('td.ma', m.nap[t.ma]))))), h('div', h('button.nut.gon', { onclick: () => thay(noi, nutHien()) }, 'Ẩn mã'))); };
  const nutHien = () => h('div', h('button.nut', { onclick: hien }, 'Hiện các mã'));
  thay(noi, nutHien());
  return [h('section.to.xep', h('div.tieu', h('h2', 'Gói đề cho từng trường'), k.truong.length > 1 && h('a.nut', { href: T('/moi-goi.zip') }, 'Tải tất cả (.zip)')),
    h('p', 'Gửi file qua Internet hoặc USB. Đề và đáp án trong gói vẫn khóa, trường nạp trước được mà không đọc được đề.'),
    h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th.p', 'Số em'), h('th'))), h('tbody', k.truong.map(t => h('tr', h('td', t.ten), h('td.p', t.so_em), h('td.p', h('a.nut.gon.chinh', { href: T('/goi/' + encodeURIComponent(t.ma)) }, 'Tải gói đề'))))))),
  h('section.to.xep', h('h2', 'Các mã mở'), h('p', 'Ai có mã mở đề là đọc được đề. Gửi mã nạp gói bằng đường khác với file, chẳng hạn nhắn tin riêng.'), noi)];
}

function veKetQua() {
  if (!k.da_tron) return h('section.to', h('p.bao.canh', 'Chưa trộn đề.'));
  const xem = h('div');
  const da = k.truong.some(t => t.nhap_luc);
  if (da) api(T('/bang-diem')).then(d => {
    const co = d.filter(x => x.diem != null && !x.vang), cao = Math.max(10, k.tong_diem);
    const o = Array(10).fill(0); for (const x of co) o[Math.min(9, Math.floor(x.diem / cao * 10))]++;
    const dinh = Math.max(1, ...o), tb = co.reduce((s, x) => s + x.diem, 0) / (co.length || 1);
    thay(xem, h('section.to', h('div.tieu', h('h2', 'Phổ điểm'), h('span', `${co.length} em có điểm, trung bình ${diem(tb)}, vắng ${d.filter(x => x.vang).length}`)),
      h('div.pho', { role: 'img', 'aria-label': 'Số em theo khoảng điểm: ' + o.map((n, i) => `${diem(i * cao / 10)} đến ${diem((i + 1) * cao / 10)}: ${n}`).join('; ') }, o.map((n, i) => h('div', n || '', h('i', { style: `height:${100 * n / dinh}%` }), h('span', `${diem(i * cao / 10)}–${diem((i + 1) * cao / 10)}`))))),
    h('section.to', h('div.tieu', h('h2', 'Bảng điểm'), h('a.nut.chinh', { href: T('/file-bang-diem.xlsx') }, 'Tải bảng điểm Excel')), h('div.cuon', { style: 'max-height:60vh;overflow:auto' }, h('table.b', h('thead', h('tr', ['SBD', 'Họ và tên', 'Lớp', 'Trường', 'Phòng', 'Mã đề'].map(x => h('th', x)), h('th.p', 'Điểm'), h('th.p', 'Rời màn hình'))), h('tbody', d.map(x => h('tr', h('td.so', x.sbd), h('td', x.ho_ten), h('td', x.lop), h('td', x.truong), h('td', x.phong), h('td', x.ma_de), h('td.p', h('b', x.diem == null ? 'Chưa có' : x.vang ? 'Vắng' : diem(x.diem))), h('td.p', x.roi || ''))))))));
  }).catch(e => thay(xem, h('p.bao.loi', e.message)));
  const nhapKQ = async ev => {
    const fs = await chonFile('.ketqua', true); if (!fs.length) return;
    const b = new FormData(); fs.forEach(f => b.append('file', f));
    const r = await lam(ev.target, () => api(T('/ket-qua'), b)); if (!r) return;
    await mo(k.id, undefined); buoc = 4; veKy([true, true, true, true, true]);
    hop({ ten: 'Kết quả nhập file', nut: null, huy: 'Đóng', noiDung: r.map((x, i) => x.loi ? h('p.bao.loi', `${fs[i].name}: ${x.loi}`) : h('p.bao' + (x.lech_diem ? '.canh' : '.duoc'), `${x.truong}: ${x.so_bai} em, vắng ${x.vang}.` + (x.lech_diem ? ` ${x.lech_diem} em có điểm trường chấm khác điểm trung tâm chấm lại (hoặc trường chưa chấm). Bảng điểm dùng điểm của trung tâm.` : ''))) });
  };
  return [h('section.to.xep', h('div.tieu', h('h2', 'File kết quả các trường gửi về'), h('button.nut.chinh', { onclick: nhapKQ }, 'Chọn file kết quả')), h('p', 'Chọn được nhiều file cùng lúc. Chương trình kiểm chữ ký, tự chấm lại từng bài; nạp lại cùng một trường thì thay kết quả cũ.'),
    h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th.p', 'Số em'), h('th', 'Tình trạng'))), h('tbody', k.truong.map(t => h('tr', h('td', t.ten), h('td.p', t.so_em), h('td', t.nhap_luc ? `Đã nhận ${t.so_bai} bài lúc ${ngayGio(t.nhap_luc)}` : 'Chưa có')))))), h('div', { style: 'margin-top:16px' }, xem)];
}

const t = await api('/api/toi').catch(() => ({}));
vai = t.vai;
if (vai === '') location.replace(den('/thiet-lap'));
else t.quan_tri ? ds() : vao();
