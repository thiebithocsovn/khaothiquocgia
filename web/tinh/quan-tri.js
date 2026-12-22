import { $, h, thay, api, mach, lam, hop, dongHo, gioGiay, gioPhut, ngayGio, ngay, diem, chonFile, khongMatKhi, den, WEB } from './chung.js';

const goc = $('#goc');
let d = null, lech = 0, dungLai = null, chuKy = '';
const TEN_TT = { cho: 'Chưa thi', dang_thi: 'Đang thi', ket_thuc: 'Đã kết thúc, chưa chấm', da_cham: 'Đã chấm' };
const TT = [['da_nop', 'Đã nộp'], ['dang_lam', 'Đang làm'], ['san_sang', 'Sẵn sàng'], ['roi_man_hinh', 'Rời màn hình'], ['mat_ket_noi', 'Mất kết nối'], ['chua_vao', 'Chưa vào'], ['vang', 'Vắng']];

function vao() {
  dungLai?.();
  const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
  thay(goc, h('main.giua', h('div.to', h('form.xep', { onsubmit: async ev => {
    ev.preventDefault(); const n = $('button', ev.target); n.disabled = true; loi.hidden = true;
    try { await api('/api/qt/dang-nhap', { mat_khau: ev.target.mk.value }); batDau(); } catch (e) { loi.textContent = e.message; loi.hidden = false; n.disabled = false; }
  } }, h('h1', 'Quản lý ca thi'), h('label.o', 'Mật khẩu quản trị', h('input', { name: 'mk', type: 'password', required: true, autocomplete: 'current-password' })), loi, h('button.nut.chinh', { style: 'width:100%' }, 'Đăng nhập'), WEB && h('p.mo', 'Bản chạy trên web có sẵn mật khẩu: ', h('b', WEB.matKhau), '. Nếu bạn đã đổi thì dùng mật khẩu mới.'), !WEB && h('p.mo', 'Giám thị phòng thi vào ', h('a', { href: '/giam-thi' }, 'trang giám thị'), '.')))));
  $('input').focus();
}

async function tai() {
  let k;
  try { k = await api('/api/qt/tong-quan'); }
  catch (e) { if (e.ma === 401) return vao(); const x = $('#noi'); if (x) { x.hidden = false; x.textContent = 'Máy chủ không trả lời. Kiểm tra cửa sổ chương trình còn mở không.'; } return; }
  d = k; lech = d.gio - Date.now(); ve();
}
function batDau() { dungLai?.(); chuKy = ''; dungLai = khongMatKhi(tai, 3000); }
const lenh = (o, xong) => api('/api/qt/lenh', o).then(k => { if (xong) mach(xong); chuKy = ''; tai(); return k; });

const caMo = () => d.ca?.find(c => c.dang_mo);

function ve() {
  const moi = !$('#noi');
  if (moi) thay(goc, h('header.dau', h('h1', 'Quản lý ca thi'), h('nav', h('a', { href: '/quan-tri', 'aria-current': 'page' }, 'Ca thi'), h('a', { href: '/giam-thi' }, 'Giám sát phòng thi'), d.vai === 'tat_ca' && !WEB && h('a', { href: '/trung-tam' }, 'Trung tâm')), h('div.day', h('button.nut.gon', { onclick: () => api('/api/dang-xuat', {}).then(vao) }, 'Đăng xuất'))),
    h('main.than', h('p.bao.loi', { id: 'noi', hidden: true }), h('div', { id: 'noi-dung' })));
  $('#noi').hidden = true;
  // Chỉ vẽ lại khi có gì đổi, để không mất chữ đang gõ.
  const k = JSON.stringify([d.vai, d.dia_chi, d.cho_http, d.bi_thay_the, d.ca, d.phong, d.du_phong && [d.du_phong.con_thieu > 0, d.du_phong.thay_truoc > 10, d.du_phong.url], d.dong_bo && [d.dong_bo.loi, d.dong_bo.ca], d.con_dang_lam, d.bai_muon, d.xin_doi_may]);
  if (k === chuKy || $('dialog[open]') || document.activeElement?.matches('#noi-dung input')) return;
  chuKy = k;
  thay($('#noi-dung'), d.vai === 'du_phong' ? veDuPhong() : veChinh());
}

// ---------- Máy dự phòng ----------

function veDuPhong() {
  const b = d.dong_bo, on = !b.loi;
  return h('div.cot', h('div', h('section.to.xep', h('h2', 'Máy dự phòng'),
    on ? h('p.bao.duoc', `Đang chép liên tục từ máy chính ${b.url || ''}. Giữ ${Object.keys(b.ca || {}).length} ca thi.`) : h('p.bao.canh', `${b.loi}${b.luc ? ` Lần chép gần nhất lúc ${gioGiay(b.luc)}.` : ''}`),
    h('p', 'Máy này chưa nhận bài của học sinh. Khi máy chính hỏng, tắt hẳn máy chính rồi bấm “Tiếp quản”. Máy học sinh sẽ tự chuyển sang đây và gửi lại toàn bộ bài.'),
    h('div', h('button.nut.chinh', { onclick: () => hop({ ten: 'Tiếp quản máy chính?', nut: 'Tiếp quản', noiDung: [h('p', 'Máy chính phải được tắt hẳn (rút điện nếu cần) trước khi bấm. Nếu máy chính còn chạy, chương trình sẽ từ chối.'), h('p', 'Sau đó máy này thành máy chính. Mật khẩu và mã phòng giữ nguyên.')], luu: () => lenh({ lenh: 'tiep_quan' }, 'Đã tiếp quản. Máy này là máy chính.') }) }, 'Tiếp quản'))),
  ), h('div', veDiaChi('Địa chỉ của máy này')));
}

// ---------- Máy chính ----------

function veChinh() {
  if (d.bi_thay_the) return h('section.to.xep', h('h2', 'Máy này đã được thay thế'), h('p.bao.canh', `Máy dự phòng ${d.du_phong?.url || ''} đã tiếp quản và đang nhận bài. Máy này không nhận bài nữa để tránh hai máy cùng ghi.`), h('p', 'Tiếp tục tổ chức thi trên máy dự phòng. Sau ca thi, muốn dùng lại máy này thì chép giữ thư mục dữ liệu, rồi chạy chương trình với thư mục dữ liệu mới.'));
  const c = caMo();
  return [c && veBuoc(c), h('div.cot', h('div', c ? [veViec(c), vePhong(c)] : veNap(true), veDsCa()), h('div', veDiaChi('Địa chỉ vào thi'), veMayDuPhong(), veCaiDat()))];
}

function veBuoc(c) {
  const i = { cho: 1, dang_thi: 2, ket_thuc: 3, da_cham: 4 }[c.trang_thai];
  return h('ol.buoc', ['Nạp gói đề', 'Học sinh vào phòng', 'Thi', 'Chấm bài', 'Gửi kết quả'].map((t, k) => h(k < i ? 'li.xong' : 'li', { 'aria-current': k === i && 'step' }, h('span.tron', k + 1), t)));
}

const oMa = nhan => h('label.o', nhan, h('input.o-ma', { name: 'ma', required: true, inputmode: 'numeric', autocomplete: 'off', placeholder: '0000 0000 0000 0000 0000' }), h('small', '20 chữ số, chia 5 nhóm'));

function bieuMa(nhan, nut, l, xong, truoc) {
  const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
  return h('form.xep', { onsubmit: async ev => {
    ev.preventDefault(); const n = $('button', ev.target), ma = ev.target.ma.value; loi.hidden = true;
    if (truoc && !await truoc()) return;
    n.disabled = true;
    try { document.activeElement?.blur(); await lenh({ lenh: l, ma }, xong); } catch (e) { loi.textContent = e.message; loi.hidden = false; n.disabled = false; }
  } }, oMa(nhan), loi, h('button.nut.chinh', nut));
}

function veViec(c) {
  const dau = [h('div.tieu', h('div', h('h2', c.ten), h('p.mo', `Môn ${c.mon}, ${c.thoi_luong / 60} phút. ${c.ten_truong}, ${c.so_em} em.`)), c.trang_thai === 'dang_thi' && h('span.lon-so', { id: 'dong-ho' }))];
  const chuaVao = (d.phong || []).reduce((s, p) => s + (p.dem.chua_vao || 0), 0);
  if (c.trang_thai === 'cho') return h('section.to.xep', dau, h('p', `Giờ thi dự kiến ${ngayGio(c.gio_du_kien)}. Học sinh đăng nhập được từ bây giờ; máy của các em tải đề về trước ở dạng còn khóa.`),
    h('div.hang', h('a.nut', { href: '/phieu?ca=' + c.ky_thi, target: '_blank' }, 'In phiếu dự thi')),
    h('div', { style: 'border-top:1px solid #e3e8ed;padding-top:14px' }, bieuMa('Mã mở đề do trung tâm cấp', 'Mở đề và bắt đầu tính giờ', 'mo_de', 'Đã mở đề. Mọi máy đang đếm ngược 10 giây.',
      () => hop({ ten: 'Bắt đầu ca thi?', nut: 'Bắt đầu', noiDung: [h('p', `Giờ làm bài ${c.thoi_luong / 60} phút tính từ lúc này, cho tất cả các phòng, và không dừng lại được.`), chuaVao > 0 && h('p.bao.canh', `Còn ${chuaVao} em chưa vào phòng thi. Các em vào sau vẫn thi được, nhưng hết giờ cùng lúc với cả trường.`)] }))));
  if (c.trang_thai === 'dang_thi') return h('section.to.xep', dau, h('p', `Bắt đầu lúc ${gioGiay(c.bat_dau)}. Còn ${d.con_dang_lam} em đang làm bài.`),
    d.xin_doi_may > 0 && h('p.bao.canh', `${d.xin_doi_may} em đang chờ cho đổi máy. `, h('a', { href: '/giam-thi' }, 'Mở trang giám sát')),
    h('div.hang', h('a.nut', { href: '/giam-thi' }, 'Giám sát phòng thi'), h('button.nut.nguy', { onclick: () => hop({ ten: 'Kết thúc ca thi?', nut: 'Kết thúc ca thi', kieu: 'chinh', noiDung: [d.con_dang_lam > 0 ? h('p.bao.loi', `Còn ${d.con_dang_lam} em chưa nộp và chưa hết giờ. Kết thúc bây giờ thì bài của các em bị khóa ngay.`) : h('p', 'Mọi em đã nộp hoặc đã hết giờ.'), h('p', 'Sau khi kết thúc sẽ không mở lại được.')], luu: () => lenh({ lenh: 'ket_thuc', ep: d.con_dang_lam > 0 }, 'Đã kết thúc ca thi') }) }, 'Kết thúc ca thi')));
  const muon = d.bai_muon > 0 && h('p.bao.canh', `${d.bai_muon} em có câu đến sau khi hết hạn, đang chờ quyết định. `, h('a', { href: '/giam-thi' }, 'Xem ở trang giám sát'));
  const file = h('a.nut' + (c.trang_thai === 'da_cham' ? '.chinh' : ''), { href: '/api/qt/file-ket-qua?ca=' + c.ky_thi }, 'Tải file kết quả gửi trung tâm');
  if (c.trang_thai === 'ket_thuc') return h('section.to.xep', dau, muon, bieuMa('Mã mở đáp án do trung tâm cấp', 'Chấm bài', 'mo_dap_an', 'Đã chấm xong'), h('p.mo', 'Trường không cần xem điểm ngay thì gửi luôn file kết quả, trung tâm sẽ chấm.'), h('div', file));
  return h('section.to.xep', dau, muon, h('p.bao.duoc', 'Đã chấm xong.'), h('div.hang', file, h('button.nut', { onclick: () => xemDiem(c) }, 'Xem điểm'), h('a.nut', { href: '/api/qt/bang-diem.xlsx?ca=' + c.ky_thi }, 'Tải bảng điểm Excel'), h('button.nut', { onclick: () => xemNhatKy(c) }, 'Nhật ký')), h('p.mo', 'File kết quả đã ký và mã hóa, chỉ trung tâm mở được. Gửi qua Internet hoặc chép USB đều được; gửi hai lần không bị trùng.'));
}

function vePhong(c) {
  if (!d.phong) return null;
  const co = TT.filter(([k]) => d.phong.some(p => p.dem[k]));
  return h('section.to', h('div.tieu', h('h2', 'Các phòng thi'), h('span.mo.nho', WEB ? 'Giám thị vào ở thẻ “Giám thị”, nhập mã phòng' : 'Giám thị vào địa chỉ thi, thêm /giam-thi, rồi nhập mã phòng')),
    h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Phòng'), h('th', 'Mã phòng'), h('th.p', 'Số em'), h('th', { style: 'width:45%' }, 'Tình trạng'), h('th'))),
      h('tbody', d.phong.map(p => h('tr', h('td', h('b', p.ten)), h('td.ma', p.ma), h('td.p', p.so_em), h('td', h('div.thanh-tt', { role: 'img', 'aria-label': TT.filter(([k]) => p.dem[k]).map(([k, t]) => `${p.dem[k]} ${t.toLowerCase()}`).join(', ') }, TT.map(([k, t]) => p.dem[k] && h('i.t-' + k, { style: `width:${100 * p.dem[k] / p.so_em}%`, title: `${t}: ${p.dem[k]}` }))), h('div.nho.mo', TT.filter(([k]) => p.dem[k]).map(([k, t]) => `${p.dem[k]} ${t.toLowerCase()}`).join(', '))), h('td', h('a', { href: '/giam-thi?phong=' + encodeURIComponent(p.ten) }, 'Xem'))))))),
    h('div.chu-giai', co.map(([k, t]) => h('span', h('i.t-' + k), t))));
}

async function napGoi(ev) {
  const [f] = await chonFile('.goide');
  if (!f) return;
  await hop({ ten: 'Nạp gói đề', nut: 'Nạp gói', noiDung: [h('p', f.name), oMa('Mã nạp gói'), h('p.mo', 'Trung tâm gửi mã này riêng, không gửi chung với file.')], luu: async form => {
    const b = new FormData(); b.append('ma', form.ma.value); b.append('file', f);
    const k = await api('/api/qt/nap-goi', b); mach(`Đã nạp ${k.ten}, ${k.so_em} em`); chuKy = ''; setTimeout(tai, 50);
  } });
}

const veNap = () => h('section.to.xep', h('h2', 'Chưa có ca thi nào đang mở'), h('p', 'Nạp gói đề trung tâm gửi (file .goide) để bắt đầu.'), h('div', h('button.nut.chinh', { onclick: napGoi }, 'Chọn gói đề')));

function veDsCa() {
  if (!d.ca.length) return null;
  return h('section.to', h('div.tieu', h('h2', 'Ca thi trên máy này'), h('button.nut.gon', { onclick: napGoi }, 'Nạp gói đề')), d.ca.map(c => h('div.ky', h('div', h('b', c.ten), h('div.mo.nho', `Môn ${c.mon}, ${ngay(c.gio_du_kien)} ${gioPhut(new Date(c.gio_du_kien))}, ${c.so_em} em`)), h('span', TEN_TT[c.trang_thai]),
    c.dang_mo ? h('span.mo', 'Đang mở') : h('button.nut.gon', { onclick: ev => lam(ev.target, () => lenh({ lenh: 'chon_ca', ca: c.ky_thi }, 'Đã chuyển ca thi')) }, 'Mở ca này'),
    c.trang_thai !== 'dang_thi' && h('button.nut.gon.nguy', { onclick: () => xoaCa(c) }, 'Xóa'))));
}

function xoaCa(c) {
  hop({ ten: 'Xóa ca thi?', nut: 'Xóa hẳn', noiDung: [h('p.bao.loi', `Toàn bộ bài làm, điểm, thông tin và ảnh của ${c.so_em} em trong “${c.ten}” sẽ bị xóa khỏi máy này và máy dự phòng, không lấy lại được.`), h('p', 'Chỉ xóa sau khi trung tâm đã nhận kết quả và hết thời hạn phúc khảo.'), h('label.o', 'Gõ XOA để xác nhận', h('input', { name: 'xn', required: true, pattern: 'XOA|xoa|XÓA|xóa', autocomplete: 'off' }))], luu: () => lenh({ lenh: 'xoa_ca', ca: c.ky_thi }, 'Đã xóa ca thi') });
}

function veDiaChi(ten) {
  if (WEB) return h('section.to.xep', h('h2', 'Bản chạy trên web'), h('p', 'Trung tâm, trường, giám thị và học sinh đều nằm trong trình duyệt này. Chuyển máy bằng các thẻ ở đầu trang.'), h('p.bao.canh', 'Máy tính khác không vào chung ca thi này được. Thi thật thì dùng chương trình KhaoThi.exe trên máy chủ của trường.'));
  return h('section.to.xep', h('h2', ten), d.dia_chi.length ? h('div', h('div.dia-chi', d.dia_chi[0]), d.dia_chi.slice(1).map(x => h('div.mo', 'hoặc ', x))) : h('p.bao.loi', 'Máy này chưa nối mạng nội bộ, nên máy học sinh chưa vào được.'),
    d.cho_http ? h('p.bao.canh', 'Đang cho thi bằng http, dữ liệu đi trong mạng không được mã hóa. Chỉ dùng để thi thử.') : h('p.nho', 'Mỗi máy học sinh cài một lần trước ngày thi: mở ', h('b', d.dia_chi_cai || ''), ' rồi làm theo hướng dẫn, hoặc chép ', h('a', { href: '/cai-dat/cai-may-thi.bat' }, 'file cài đặt'), ' vào USB.'));
}

function veMayDuPhong() {
  if (WEB) return null;
  const b = d.du_phong;
  const ghep = async ev => { const k = await lam(ev.target, () => lenh({ lenh: 'tao_ma_ghep' })); if (k) hop({ ten: 'Ghép máy dự phòng', nut: null, huy: 'Đóng', noiDung: [h('p', 'Trên máy dự phòng, mở chương trình, chọn “Máy dự phòng của trường” rồi nhập:'), h('div.the-ma', h('span.mo', 'Địa chỉ máy chính'), h('b', { style: 'letter-spacing:0' }, (d.dia_chi[0] || '').replace(/^https?:\/\//, '') || 'chưa có mạng')), h('div.the-ma', h('span.mo', 'Mã ghép'), h('b', k.ma)), h('p.mo', `Mã dùng một lần, hết hạn sau ${k.phut} phút.`)] }); };
  return h('section.to.xep', h('h2', 'Máy dự phòng'), !b ? [h('p.bao.canh', 'Chưa có máy dự phòng. Nếu máy này hỏng giữa giờ, bài chỉ còn trên máy học sinh.'), h('div', h('button.nut', { onclick: ghep }, 'Tạo mã ghép'))]
    : [!b.da_thay || b.thay_truoc > 10 ? h('p.bao.loi', 'Máy dự phòng không liên lạc. Kiểm tra máy đó còn bật và còn mạng không.') : b.con_thieu > 0 ? h('p.bao', 'Máy dự phòng đang chép nốt phần mới.') : h('p.bao.duoc', 'Máy dự phòng đã chép đủ.'), h('div.mo.nho', b.url), h('div.hang', h('button.nut.gon', { onclick: ghep }, 'Ghép máy khác'), h('button.nut.gon', { onclick: () => hop({ ten: 'Bỏ máy dự phòng?', nut: 'Bỏ', noiDung: [h('p', 'Máy đó sẽ ngừng nhận bản sao.')], luu: () => lenh({ lenh: 'bo_du_phong' }, 'Đã bỏ máy dự phòng') }) }, 'Bỏ'))]);
}

function veCaiDat() {
  return h('section.to.xep', h('h2', 'Cài đặt'),
    !WEB && h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: d.cho_http, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => lam(ev.target, () => lenh({ lenh: 'cho_http', bat: ev.target.checked }, 'Đã lưu')) }), h('span', 'Cho thi thử bằng http', h('span.mo.nho', { style: 'display:block' }, 'Máy học sinh vào được ngay, không cần cài đặt trước. Tắt khi thi thật.'))),
    h('div', h('button.nut.gon', { onclick: () => hop({ ten: 'Đổi mật khẩu quản trị', nut: 'Đổi mật khẩu', noiDung: [h('label.o', 'Mật khẩu hiện tại', h('input', { name: 'cu', type: 'password', required: true })), h('label.o', 'Mật khẩu mới', h('input', { name: 'moi', type: 'password', required: true, minlength: 8 }))], luu: f => lenh({ lenh: 'doi_mat_khau', mat_khau_cu: f.cu.value, mat_khau: f.moi.value }, 'Đã đổi mật khẩu') }) }, 'Đổi mật khẩu')));
}

async function xemDiem(c) {
  const k = await lam(null, () => api('/api/qt/ket-qua?ca=' + c.ky_thi)); if (!k) return;
  hop({ ten: 'Điểm thi', nut: null, huy: 'Đóng', rong: true, noiDung: [h('div.cuon', h('table.b', h('thead', h('tr', ['SBD', 'Họ và tên', 'Lớp', 'Phòng', 'Mã đề'].map(x => h('th', x)), h('th.p', 'Điểm'))), h('tbody', k.bai.map(x => h('tr', h('td.so', x.sbd), h('td', x.ho_ten), h('td', x.lop), h('td', x.phong), h('td', x.ma_de), h('td.p', h('b', x.trang_thai === 'vang' ? 'Vắng' : diem(x.diem))))))))] });
}

const VIEC = { dang_nhap: 'Đăng nhập', doi_may: 'Đăng nhập ở máy khác', cho_doi_may: 'Cho đổi máy', cong_gio: 'Cộng giờ', nop_bai: 'Nộp bài', thu_bai: 'Thu bài', mo_lai_bai: 'Mở lại bài', roi_man_hinh: 'Rời màn hình', quay_lai: 'Quay lại màn hình thi', thoat_toan_man_hinh: 'Thoát toàn màn hình', bat_dau: 'Bắt đầu ca thi', ket_thuc: 'Kết thúc ca thi', cham_bai: 'Chấm bài', nhan_bai_muon: 'Nhận bài muộn', bo_bai_muon: 'Bỏ bài muộn', chuyen_may_chu: 'Chuyển sang máy dự phòng', khong_mo_duoc_de: 'Máy không mở được đề' };
const CT = { tu_nop: 'tự nộp', het_gio: 'hết giờ' };
async function xemNhatKy(c) {
  const k = await lam(null, () => api('/api/qt/nhat-ky?ca=' + c.ky_thi)); if (!k) return;
  hop({ ten: 'Nhật ký ca thi (500 dòng mới nhất)', nut: null, huy: 'Đóng', rong: true, noiDung: [h('div.cuon', h('table.b', h('thead', h('tr', ['Lúc', 'SBD', 'Việc', 'Chi tiết', 'Người làm'].map(x => h('th', x)))), h('tbody', k.map(x => h('tr', h('td.so', gioGiay(x.luc)), h('td.so', x.sbd), h('td', VIEC[x.loai] || x.loai), h('td', CT[x.chi_tiet] || x.chi_tiet), h('td', x.nguoi))))))] });
}

setInterval(() => { const e = $('#dong-ho'), c = d && caMo(); if (!e || !c) return; const con = c.bat_dau + c.thoi_luong * 1000 - Date.now() - lech; e.textContent = con > 0 ? dongHo(con) : 'Hết giờ'; }, 500);

const t = await api('/api/toi').catch(() => ({}));
if (t.vai === '') location.replace(den('/thiet-lap')); else if (t.vai === 'trung_tam') location.replace(den('/trung-tam'));
else t.quan_tri ? batDau() : vao();
