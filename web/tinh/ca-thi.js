// Hai bước cuối của một ca thi: tổ chức thi (mở ca, bắt đầu, theo dõi, kết thúc, chấm) và kết quả.
import { $, h, thay, api, mach, lam, hop, dongHo, gioGiay, diem, chep, WEB } from './chung.js';
import { phoDiem, bangDiem } from './de-thi.js';

const TT = [['da_nop', 'Đã nộp'], ['dang_lam', 'Đang làm'], ['san_sang', 'Sẵn sàng'], ['roi_man_hinh', 'Rời màn hình'], ['mat_ket_noi', 'Mất kết nối'], ['chua_vao', 'Chưa vào'], ['vang', 'Vắng']];
const maDep = m => m.slice(0, 3) + ' ' + m.slice(3);
const oMa = nhan => h('label.o', nhan, h('input.o-ma', { name: 'ma', required: true, inputmode: 'numeric', autocomplete: 'off', placeholder: '0000 0000 0000 0000 0000' }), h('small', '20 chữ số, chia 5 nhóm'));

// Chưa mở ca: mở ngay, xin duyệt, hoặc (đề chung) xếp danh sách vào các trường rồi mở cho từng trường.
function veMoCa(noi, { id, k, moLai }) {
  const chuaTron = !k.da_tron && h('p.bao.canh', 'Chưa trộn đề. Làm xong ba bước trước rồi quay lại đây.');
  const mo = chu => h('div', h('button.nut.chinh', { disabled: !k.da_tron || !!k.chua_co, onclick: ev => lam(ev.target, async () => { await api(`/api/tt/ky/${id}/mo-ca`, {}); moLai(); }, 'Đã mở ca thi') }, chu));
  if (k.de_chung && k.mo_chung) return thay(noi, h('section.to.xep', h('h2', `Mở ca thi cho ${k.phan.length} trường`), chuaTron || h('p', 'Mỗi trường nhận một ca riêng, cùng đề, khác mã ca thi. Trường trông coi học sinh của mình và không xem được đề. Bạn theo dõi tất cả ở một chỗ và nhận kết quả gộp.'),
    k.chua_co && h('p.bao.loi', `Chưa khớp được: ${k.chua_co.join(', ')}. Ghi đúng mã trường (ở mục Các trường) vào cột “Mã trường” trong file danh sách, hoặc thêm trường đó vào hệ thống.`),
    h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Trong danh sách'), h('th', 'Trường trên hệ thống'), h('th.p', 'Số em'))), h('tbody', k.phan.map(p => h('tr', h('td', p.ten_ds), h('td' + (p.truong ? '' : '.do'), p.ten_truong || 'Chưa có'), h('td.p', p.so_em)))))), mo(k.phan.length > 1 ? `Mở ca thi cho ${k.phan.length} trường` : 'Mở ca thi')));
  const nhieu = k.truong.length > 1, p = k.duyet?.trang_thai;
  if (k.phai_xin && p !== 'duoc') return thay(noi, h('section.to.xep', h('h2', 'Xin mở ca thi'), chuaTron || (p === 'cho' ? h('p', 'Đã gửi. Quản trị trường cho phép xong thì nút “Mở ca thi” hiện ở đây.') : h('p', 'Trường yêu cầu quản trị xem đề và danh sách trước khi mở ca thi. Gửi duyệt rồi thì đừng sửa đề nữa, sửa là phải gửi lại.')),
    p === 'cho' ? h('div', h('button.nut', { onclick: () => moLai() }, 'Xem đã duyệt chưa')) : h('div', h('button.nut.chinh', { disabled: !k.da_tron, onclick: ev => lam(ev.target, async () => { await api(`/api/tt/ky/${id}/xin-duyet`, {}); moLai(); }, 'Đã gửi duyệt') }, p === 'tra_lai' ? 'Gửi duyệt lại' : 'Gửi duyệt'))));
  thay(noi, h('section.to.xep', h('h2', 'Mở ca thi'), chuaTron || (nhieu ? h('p.bao.canh', 'Danh sách học sinh có nhiều trường. Xem hướng dẫn ở bước Học sinh.') : h('p', 'Mở ca thì máy chủ cấp một mã 6 chữ số. Học sinh nhập mã đó cùng số báo danh để vào phòng chờ. Đề vẫn khóa cho đến khi bạn bấm bắt đầu.')), mo('Mở ca thi')));
}

export function veToChuc(noi, { id, k, c, moLai, lap, laLuot }) {
  if (!c) return veMoCa(noi, { id, k, moLai });
  let d = c, chuKy = '', lech = c.gio - Date.now();
  const lenh = (l, xong, them = {}) => api(`/api/ca/${id}/lenh`, { lenh: l, ...them }).then(r => { if (xong) mach(xong); return r; });
  const con = h('div');
  thay(noi, con);

  const ve = () => {
    const ky = JSON.stringify([d.trang_thai, d.ma, d.can_ma_rieng, d.phong, d.da_vao, d.da_nop, d.con_dang_lam, d.bai_muon, d.xin_doi_may, d.dia_chi, d.link, d.quyen, d.phu_trach, d.tu_bat_dau]);
    if (ky === chuKy || $('dialog[open]') || document.activeElement?.matches('#noi-dung input:not([type=checkbox])')) return;
    chuKy = ky;
    thay(con, h('div.cot', h('div', veViec(), vePhong()), h('div', veMa(), veGiao(), veCaiDat())));
    ve1giay();
  };

  function veMa() {
    if (['ket_thuc', 'da_cham'].includes(d.trang_thai)) return null;
    const dc = [d.dia_chi[0]?.replace(/^http:\/\//, ''), d.dia_chi_ngoai].filter(Boolean), link = d.link;
    return h('section.to.xep.the-ca', h('h2', 'Mã ca thi'), h('div.ma-to', { 'aria-label': d.ma.split('').join(' ') }, d.ma.split('').map(x => h('span', { 'aria-hidden': 'true' }, x))),
      WEB ? [h('p', 'Học sinh vào ở web học sinh, một trang riêng. Mở trang đó trong cùng trình duyệt này để làm thử.'), h('div', h('a.nut.gon.chinh', { href: WEB.webHocSinh(d.ma), target: 'web-hoc-sinh' }, 'Mở web học sinh'))]
        : link ? [h('p', 'Gửi link này cho học sinh. Máy các em chỉ cần trình duyệt, không cài gì.'), h('div.link-thi', link), h('div.hang', h('button.nut.gon.chinh', { onclick: () => chep(link) }, 'Chép link'), h('a.nut.gon', { href: link, target: '_blank' }, 'Mở thử'))]
        : !dc.length && h('p.bao.loi', 'Máy chủ chưa nối mạng, nên máy học sinh chưa vào được.'),
      !WEB && dc.length > 0 && h('p.nho', link ? 'Hoặc gõ thẳng địa chỉ ' : 'Học sinh mở ', dc.map((x, i) => [i > 0 && ' hoặc ', h('b.dc', x)]), d.vao_bang_sbd || d.can_ma_rieng ? ', nhập số báo danh và mã kỳ thi.' : ', nhập số báo danh, lớp và mã kỳ thi.'),
      h('div.hang', h('button.nut.gon', { onclick: () => chieu() }, 'Chiếu lên màn hình'), h('a.nut.gon', { href: '/phieu?ca=' + id, target: '_blank' }, 'In phiếu dự thi')));
  }

  function veGiao() { // đề chung: quản trị trường giao ca cho một giáo viên trông coi
    if (!d.de_chung || !d.quyen.giao && !d.phu_trach || ['ket_thuc', 'da_cham'].includes(d.trang_thai)) return null;
    return h('section.to.xep', h('h2', 'Người trông coi ca này'), !d.quyen.giao ? h('p', d.phu_trach_ten) : h('label.o', 'Giáo viên phụ trách', h('select', { onchange: ev => { const nguoi = ev.target.value; lam(ev.target, async () => { await lenh('giao', 'Đã giao ca thi', { nguoi }); chuKy = ''; await tai(); }); } }, h('option', { value: '' }, 'Chưa giao, quản trị trường tự trông coi'), (d.giao_vien || []).map(g => h('option', { value: g.id, selected: g.id === d.phu_trach }, g.ten))), h('small', 'Người này thấy ca thi trong danh sách của mình và theo dõi được mọi phòng.')));
  }

  function chieu() {
    const dem = h('p.dem-chieu'), e = h('div.chieu', { role: 'dialog', 'aria-label': 'Mã ca thi' }, h('div', h('p.ten-chieu', d.thong_tin.ten), !WEB && h('p', 'Mở trình duyệt, vào địa chỉ'), !WEB && h('p.dc-chieu', (d.dia_chi[0] || d.dia_chi_ngoai || '').replace(/^https?:\/\//, '')), h('p', d.vao_bang_sbd || d.can_ma_rieng ? 'Nhập số báo danh và mã kỳ thi' : 'Nhập số báo danh, lớp và mã kỳ thi'), h('div.ma-chieu', d.ma.split('').map(x => h('span', x))), dem), h('button.nut', { onclick: () => dong() }, 'Đóng'));
    const t = setInterval(() => { dem.textContent = d.trang_thai === 'dang_thi' ? 'Còn ' + dongHo(hanChung() - Date.now() - lech) : `${d.da_vao}/${d.so_em} em đã vào`; }, 500);
    const dong = () => { clearInterval(t); e.remove(); removeEventListener('keydown', phim); if (document.fullscreenElement) document.exitFullscreen().catch(() => {}); };
    const phim = ev => { if (ev.key === 'Escape') dong(); };
    addEventListener('keydown', phim);
    document.body.append(e);
    e.requestFullscreen?.().catch(() => {});
    $('button', e).focus();
  }

  const hanChung = () => d.bat_dau + d.thong_tin.thoi_luong * 1000;
  const giamSat = lop => h('a.nut' + (lop || ''), { href: `/giam-thi?ca=${id}` }, 'Giám sát phòng thi');

  function bieuMa(nhan, nut, l, xong, truoc) { // gói đề từ trung tâm khác: giáo viên phải gõ mã mở
    const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
    return h('form.xep', { onsubmit: async ev => {
      ev.preventDefault(); const n = $('button', ev.target), ma = ev.target.ma.value; loi.hidden = true;
      if (truoc && !await truoc()) return;
      n.disabled = true;
      try { document.activeElement?.blur(); await lenh(l, xong, { ma }); chuKy = ''; await tai(); } catch (e) { loi.textContent = e.message; loi.hidden = false; n.disabled = false; }
    } }, oMa(nhan), loi, h('button.nut.chinh', nut));
  }

  const hoiBatDau = luu => hop({ ten: 'Bắt đầu tính giờ?', nut: 'Bắt đầu', luu, noiDung: [h('p', `Đề mở trên mọi máy sau 10 giây. Giờ làm bài ${d.thong_tin.thoi_luong / 60} phút tính chung cho cả ca và không dừng lại được.`), d.so_em > d.da_vao && h('p.bao.canh', `Còn ${d.so_em - d.da_vao} em chưa vào phòng thi. Các em vào sau vẫn thi được, nhưng hết giờ cùng lúc với cả ca.`)] });

  function veViec() {
    if (d.bi_thay_the) return h('section.to.xep', h('h2', 'Máy này đã được thay thế'), h('p.bao.canh', 'Máy dự phòng đã tiếp quản và đang nhận bài. Đăng nhập ở máy đó để điều khiển ca thi.'));
    const xin = d.xin_doi_may > 0 && h('p.bao.canh', `${d.xin_doi_may} em đang chờ cho đổi máy. `, h('a', { href: `/giam-thi?ca=${id}` }, 'Mở trang giám sát'));
    const muon = d.bai_muon > 0 && h('p.bao.canh', `${d.bai_muon} em có câu đến sau khi hết hạn, đang chờ quyết định. `, h('a', { href: `/giam-thi?ca=${id}` }, 'Xem ở trang giám sát'));
    if (d.trang_thai === 'cho') return h('section.to.xep', h('h2', 'Đang chờ học sinh vào phòng'), h('p.dem-lon', h('b', d.da_vao), ` / ${d.so_em} em đã vào`), xin,
      !d.vao_bang_sbd && d.thieu_lop > 0 && !d.can_ma_rieng && h('p.bao.canh', `${d.thieu_lop} em không có lớp trong danh sách. Các em này vào thi chỉ cần số báo danh, gõ gì vào ô Lớp cũng được.`),
      !d.quyen.bat_dau ? [h('p.bao', 'Đề này thi chung nhiều trường. Nơi ra đề sẽ bắt đầu cho mọi trường cùng lúc; đề tự mở trên máy học sinh.'), h('div', giamSat('.chinh'))]
      : d.tu_mo ? h('div.hang', h('button.nut.chinh', { onclick: () => hoiBatDau(async () => { await lenh('mo_de', 'Đã bắt đầu. Mọi máy đang đếm ngược 10 giây.'); chuKy = ''; setTimeout(tai, 50); }) }, 'Bắt đầu tính giờ'), giamSat()) : [h('div', giamSat()), h('div.ngan', bieuMa('Mã mở đề do trung tâm cấp', 'Mở đề và bắt đầu tính giờ', 'mo_de', 'Đã mở đề. Mọi máy đang đếm ngược 10 giây.', () => hoiBatDau()))]);
    if (d.trang_thai === 'dang_thi') return h('section.to.xep', h('div.tieu', h('h2', 'Đang thi'), h('span.lon-so', { id: 'dong-ho', role: 'timer' })), h('p', `Bắt đầu lúc ${gioGiay(d.bat_dau)}. ${d.da_vao}/${d.so_em} em dự thi, ${d.da_nop} em đã nộp, ${d.con_dang_lam} em đang làm.`), xin, muon,
      h('div.hang', giamSat('.chinh'), h('button.nut.nguy', { onclick: () => hop({ ten: 'Kết thúc ca thi?', nut: 'Kết thúc ca thi', noiDung: [d.con_dang_lam > 0 ? h('p.bao.loi', `Còn ${d.con_dang_lam} em chưa nộp và chưa hết giờ. Kết thúc bây giờ thì bài của các em bị khóa ngay.`) : h('p', 'Mọi em đã nộp hoặc đã hết giờ.'), h('p', 'Sau khi kết thúc sẽ không mở lại được.')], luu: async () => { await lenh('ket_thuc', 'Đã kết thúc ca thi', { ep: d.con_dang_lam > 0 }); chuKy = ''; setTimeout(tai, 50); } }) }, 'Kết thúc ca thi')));
    if (d.trang_thai === 'ket_thuc') return h('section.to.xep', h('h2', 'Ca thi đã kết thúc'), h('p', `${d.da_vao} em dự thi, ${d.so_em - d.da_vao} em vắng.`), muon,
      d.tu_mo ? h('div', h('button.nut.chinh', { onclick: ev => lam(ev.target, async () => { await lenh('mo_dap_an', 'Đã chấm xong'); moLai(); }) }, 'Chấm bài'))
        : [bieuMa('Mã mở đáp án do trung tâm cấp', 'Chấm bài', 'mo_dap_an', 'Đã chấm xong'), h('p.mo', 'Không cần xem điểm ngay thì gửi luôn file kết quả, trung tâm sẽ chấm.'), h('div', h('a.nut', { href: `/api/ca/${id}/file-ket-qua` }, 'Tải file kết quả gửi trung tâm'))]);
    return h('section.to.xep', h('h2', 'Đã chấm xong'), muon, h('p', `${d.da_vao} em dự thi, ${d.so_em - d.da_vao} em vắng. Điểm ở bước Kết quả.`));
  }

  function vePhong() {
    const co = TT.filter(([t]) => d.phong.some(p => p.dem[t]));
    return h('section.to', h('div.tieu', h('h2', d.phong.length > 1 ? `${d.phong.length} phòng thi` : 'Phòng thi'), h('span.mo.nho', 'Nhờ đồng nghiệp coi một phòng: đưa mã ca thi và mã phòng')),
      h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Phòng'), h('th', 'Mã phòng'), h('th.p', 'Số em'), h('th', { style: 'width:45%' }, 'Tình trạng'), h('th'))),
        h('tbody', d.phong.map(p => h('tr', h('td', h('b', p.ten)), h('td.ma', p.ma), h('td.p', p.so_em), h('td', h('div.thanh-tt', { role: 'img', 'aria-label': TT.filter(([t]) => p.dem[t]).map(([t, x]) => `${p.dem[t]} ${x.toLowerCase()}`).join(', ') }, TT.map(([t, x]) => p.dem[t] && h('i.t-' + t, { style: `width:${100 * p.dem[t] / p.so_em}%`, title: `${x}: ${p.dem[t]}` }))), h('div.nho.mo', TT.filter(([t]) => p.dem[t]).map(([t, x]) => `${p.dem[t]} ${x.toLowerCase()}`).join(', '))), h('td', h('a', { href: `/giam-thi?ca=${id}&phong=${encodeURIComponent(p.ten)}` }, 'Xem'))))))),
      h('div.chu-giai', co.map(([t, x]) => h('span', h('i.t-' + t), x))));
  }

  function veCaiDat() {
    if (['ket_thuc', 'da_cham'].includes(d.trang_thai)) return null;
    return h('section.to.xep', h('h2', 'Cách vào thi'),
      h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: d.can_ma_rieng, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => { const bat = ev.target.checked; lam(ev.target, async () => { await lenh('can_ma_rieng', 'Đã lưu', { bat }); chuKy = ''; await tai(); }); } }), h('span', 'Đòi thêm mã riêng của từng em', h('span.mo.nho', { style: 'display:block' }, 'Dùng cho kỳ thi quan trọng: bạn cùng lớp biết số báo danh cũng không vào thay được. Mã riêng in trên phiếu dự thi.'))),
      d.de_chung && d.quyen.chu && d.trang_thai === 'cho' && h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: d.tu_bat_dau, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => { const bat = ev.target.checked; lam(ev.target, async () => { await lenh('cho_bat_dau', 'Đã lưu', { bat }); chuKy = ''; await tai(); }); } }), h('span', 'Cho trường tự bắt đầu', h('span.mo.nho', { style: 'display:block' }, 'Trường bấm bắt đầu khi học sinh đã vào đủ. Không bật thì chỉ bạn bắt đầu được.'))),
      h('div.hang', h('button.nut.gon', { onclick: () => hop({ ten: 'Đổi mã ca thi?', nut: 'Đổi mã', noiDung: [h('p', 'Mã cũ hết dùng ngay. Các em đã vào phòng không bị ảnh hưởng.')], luu: async () => { await lenh('doi_ma', 'Đã đổi mã ca thi'); chuKy = ''; setTimeout(tai, 50); } }) }, 'Đổi mã ca thi'),
        d.trang_thai === 'cho' && k && d.quyen.chu && h('button.nut.gon', { onclick: () => hop({ ten: 'Đóng ca thi để sửa đề?', nut: 'Đóng ca thi', noiDung: [d.da_vao > 0 && h('p.bao.canh', `${d.da_vao} em đang ở phòng chờ sẽ bị đưa ra và phải vào lại.`), h('p', 'Sửa xong thì mở lại, mã ca thi giữ nguyên.')], luu: async () => { await lenh('dong', 'Đã đóng ca thi'); setTimeout(() => moLai(0), 50); } }) }, 'Đóng ca để sửa đề')));
  }

  function ve1giay() { const e = $('#dong-ho'); if (!e) return; const x = hanChung() - Date.now() - lech; e.textContent = x > 0 ? dongHo(x) : 'Hết giờ'; }
  const giay = setInterval(() => { if (!laLuot()) return clearInterval(giay); ve1giay(); }, 500);
  const tai = async () => { const m = await api('/api/ca/' + id); if (!laLuot()) return; d = m; lech = d.gio - Date.now(); ve(); };
  ve();
  lap(tai, 3000);
}

const VIEC = { dang_nhap: 'Đăng nhập', doi_may: 'Đăng nhập ở máy khác', cho_doi_may: 'Cho đổi máy', cong_gio: 'Cộng giờ', nop_bai: 'Nộp bài', thu_bai: 'Thu bài', mo_lai_bai: 'Mở lại bài', roi_man_hinh: 'Rời màn hình', quay_lai: 'Quay lại màn hình thi', thoat_toan_man_hinh: 'Thoát toàn màn hình', bat_dau: 'Bắt đầu ca thi', ket_thuc: 'Kết thúc ca thi', cham_bai: 'Chấm bài', nhan_bai_muon: 'Nhận bài muộn', bo_bai_muon: 'Bỏ bài muộn', chuyen_may_chu: 'Chuyển sang máy dự phòng', khong_mo_duoc_de: 'Máy không mở được đề' };
const CT = { tu_nop: 'tự nộp', het_gio: 'hết giờ' };

export async function veKetQuaCa(noi, { id, k, c }) {
  if (c?.trang_thai !== 'da_cham') return thay(noi, h('section.to', h('p.bao', !c ? 'Chưa mở ca thi.' : c.trang_thai === 'ket_thuc' ? 'Ca thi đã kết thúc. Bấm “Chấm bài” ở bước Tổ chức thi để có điểm.' : 'Có điểm sau khi ca thi kết thúc và được chấm.')));
  const ds = (await api(`/api/ca/${id}/ket-qua`)).bai.map(x => ({ ...x, vang: x.trang_thai === 'vang' }));
  const lop = [...new Set(ds.map(x => x.lop))].sort(), than = h('div');
  const ve = l => { const x = l ? ds.filter(y => y.lop === l) : ds; thay(than, phoDiem(x, k?.tong_diem), h('section.to', { style: 'margin-top:16px' }, h('h2', { style: 'margin-bottom:10px' }, 'Bảng điểm'), bangDiem(x))); };
  const nhatKy = async ev => {
    const d = await lam(ev.target, () => api(`/api/ca/${id}/nhat-ky`)); if (!d) return;
    hop({ ten: 'Nhật ký ca thi (500 dòng mới nhất)', nut: null, huy: 'Đóng', rong: true, noiDung: [h('div.cuon', h('table.b', h('thead', h('tr', ['Lúc', 'SBD', 'Việc', 'Chi tiết', 'Người làm'].map(x => h('th', x)))), h('tbody', d.map(x => h('tr', h('td.so', gioGiay(x.luc)), h('td.so', x.sbd), h('td', VIEC[x.loai] || x.loai), h('td', CT[x.chi_tiet] || x.chi_tiet), h('td', x.nguoi))))))] });
  };
  thay(noi, h('section.to.xep', h('div.hang', h('a.nut.chinh', { href: k ? `/api/tt/ky/${id}/file-bang-diem.xlsx` : `/api/ca/${id}/bang-diem.xlsx` }, 'Tải bảng điểm Excel'), !k && h('a.nut', { href: `/api/ca/${id}/file-ket-qua` }, 'Tải file kết quả gửi trung tâm'), h('button.nut', { onclick: nhatKy }, 'Nhật ký'),
    lop.length > 1 && h('label.hang', { style: 'margin-left:auto' }, 'Lớp', h('select.chon-lop', { onchange: ev => ve(ev.target.value) }, h('option', { value: '' }, 'Tất cả'), lop.map(l => h('option', { value: l }, l || 'Không có lớp')))))), h('div', { style: 'margin-top:16px' }, than));
  ve('');
}

// ---------- Một đề, nhiều trường ----------

const TT_CA = { cho: 'Chờ bắt đầu', dang_thi: 'Đang thi', ket_thuc: 'Chờ chấm', da_cham: 'Đã chấm' };
export function veCaChung(noi, { id, k, moLai, lap }) {
  let d = k, chuKy = '';
  const con = h('div'), T = `/api/tt/ky/${id}/lenh`;
  thay(noi, con);
  const lenhMoi = async (l, xong, them = {}) => { const r = await api(T, { lenh: l, ...them }); chuKy = ''; setTimeout(tai, 50); if (r.chua.length) mach(r.chua.join('\n'), true); else mach(xong); };
  const dem = t => d.cac_ca.filter(c => c.trang_thai === t).length;
  const ve = () => {
    const ky = JSON.stringify(d.cac_ca); if (ky === chuKy || $('dialog[open]')) return; chuKy = ky;
    const cho = dem('cho'), thi = dem('dang_thi'), xong = dem('ket_thuc'), em = d.cac_ca.reduce((s, c) => s + c.so_em, 0), vao = d.cac_ca.reduce((s, c) => s + c.da_vao, 0), nop = d.cac_ca.reduce((s, c) => s + c.da_nop, 0);
    thay(con, h('section.to.xep', h('h2', `${d.cac_ca.length} trường thi chung đề này`), h('p.dem-lon', h('b', vao), ` / ${em} em đã vào`, nop > 0 && [', ', h('b', nop), ' em đã nộp']),
      h('div.hang',
        cho > 0 && h('button.nut.chinh', { onclick: () => hop({ ten: `Bắt đầu tính giờ cho ${cho} trường?`, nut: 'Bắt đầu', noiDung: [h('p', `Đề mở trên mọi máy của ${cho} trường sau 10 giây. Giờ làm bài ${d.thoi_luong / 60} phút và không dừng lại được.`), h('p.bao.canh', 'Gọi các trường hỏi đã sẵn sàng chưa trước khi bấm.')], luu: () => lenhMoi('mo_de', 'Đã bắt đầu') }) }, cho === d.cac_ca.length ? 'Bắt đầu mọi trường' : `Bắt đầu ${cho} trường còn lại`),
        cho > 0 && h('button.nut', { onclick: ev => { const bat = !d.cac_ca.every(c => c.trang_thai !== 'cho' || c.tu_bat_dau); lam(ev.target, () => lenhMoi('cho_bat_dau', bat ? 'Các trường tự bắt đầu được' : 'Chỉ bạn bắt đầu được', { bat })); } }, d.cac_ca.every(c => c.trang_thai !== 'cho' || c.tu_bat_dau) ? 'Thôi cho trường tự bắt đầu' : 'Cho các trường tự bắt đầu'),
        thi > 0 && h('button.nut.nguy', { onclick: () => hop({ ten: `Kết thúc ca thi ở ${thi} trường?`, nut: 'Kết thúc', noiDung: [h('p.bao.loi', 'Em nào chưa nộp thì bài bị khóa ngay và không mở lại được.')], luu: () => lenhMoi('ket_thuc', 'Đã kết thúc', { ep: true }) }) }, 'Kết thúc mọi trường'),
        xong > 0 && h('button.nut.chinh', { onclick: ev => lam(ev.target, async () => { await lenhMoi('mo_dap_an', 'Đã chấm xong'); setTimeout(() => moLai(), 100); }) }, `Chấm bài ${xong} trường`),
        cho === d.cac_ca.length && h('button.nut', { onclick: () => hop({ ten: 'Đóng ca thi ở mọi trường để sửa đề?', nut: 'Đóng ca thi', noiDung: [h('p', 'Em nào đang ở phòng chờ sẽ phải vào lại. Mã ca của từng trường giữ nguyên khi mở lại.')], luu: async () => { await lenhMoi('dong', 'Đã đóng ca thi'); setTimeout(() => moLai(0), 80); } }) }, 'Đóng ca để sửa đề'))),
    h('section.to.cuon', h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th', 'Mã ca thi'), h('th', 'Tình trạng'), h('th.p', 'Đã vào'), h('th.p', 'Đã nộp'), h('th'))),
      h('tbody', d.cac_ca.map(c => h('tr', h('td', h('b', c.ten_truong)), h('td.ma', maDep(c.ma)), h('td', c.trang_thai === 'dang_thi' ? `Đang thi, từ ${gioGiay(c.bat_dau)}` : TT_CA[c.trang_thai], c.trang_thai === 'cho' && c.tu_bat_dau && h('div.mo.nho', 'Trường tự bắt đầu')), h('td.p', `${c.da_vao}/${c.so_em}`), h('td.p', c.da_nop), h('td.p', h('a', { href: '#/thi/' + c.ky }, 'Mở'))))))));
  };
  const tai = async () => { d = { ...await api('/api/tt/ky/' + id) }; ve(); };
  ve();
  lap(tai, 3000);
}

export async function veKetQuaChung(noi, { id, k }) {
  if (!k.cac_ca.some(c => c.trang_thai === 'da_cham')) return thay(noi, h('section.to', h('p.bao', 'Có điểm sau khi ca thi kết thúc và được chấm.')));
  const ds = await api(`/api/tt/ky/${id}/bang-diem`), theo = new Map(), than = h('div');
  for (const x of ds) { const t = theo.get(x.truong) || { ten: x.truong, em: 0, co: 0, tong: 0, vang: 0 }; theo.set(x.truong, t); t.em++; if (x.vang) t.vang++; else if (x.diem != null) { t.co++; t.tong += x.diem; } }
  const ve = t => { const x = t ? ds.filter(y => y.truong === t) : ds; thay(than, phoDiem(x, k.tong_diem), h('section.to', { style: 'margin-top:16px' }, h('h2', { style: 'margin-bottom:10px' }, 'Bảng điểm'), bangDiem(x, true))); };
  thay(noi, h('section.to.xep', h('div.hang', h('a.nut.chinh', { href: `/api/tt/ky/${id}/file-bang-diem.xlsx` }, 'Tải bảng điểm Excel'), h('label.hang', { style: 'margin-left:auto' }, 'Trường', h('select.chon-lop', { onchange: ev => ve(ev.target.value) }, h('option', { value: '' }, 'Tất cả'), [...theo.keys()].map(t => h('option', { value: t }, t))))),
    h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th.p', 'Số em'), h('th.p', 'Vắng'), h('th.p', 'Có điểm'), h('th.p', 'Điểm trung bình'))), h('tbody', [...theo.values()].map(t => h('tr', h('td', h('b', t.ten)), h('td.p', t.em), h('td.p', t.vang), h('td.p', t.co), h('td.p', t.co ? h('b', diem(t.tong / t.co)) : t.vang === t.em ? 'Không em nào thi' : 'Chưa chấm'))))))), h('div', { style: 'margin-top:16px' }, than));
  ve('');
}
