// Hai bước cuối của một ca thi: tổ chức thi (mở ca, bắt đầu, theo dõi, kết thúc, chấm) và kết quả.
import { $, h, thay, api, mach, lam, hop, dongHo, gioGiay, gioPhut, gioO, gioGon, diem, chep } from './chung.js';
import { phoDiem, bangDiem } from './de-thi.js';
import { moCaThi } from './soan.js';
import { veChamTay, dungTramIn, bangPhieu, linkPhieu } from './cham.js';
import { vePhanTich } from './bo-nao-ket.js';

const TT = [['da_nop', 'Đã nộp'], ['dang_lam', 'Đang làm'], ['san_sang', 'Đã vào phòng'], ['roi_man_hinh', 'Rời màn hình'], ['mat_ket_noi', 'Mất kết nối'], ['chua_vao', 'Chưa vào'], ['vang', 'Vắng']];
const maDep = m => m.slice(0, 3) + ' ' + m.slice(3);
const oMa = nhan => h('label.o', nhan, h('input.o-ma', { name: 'ma', required: true, inputmode: 'numeric', autocomplete: 'off', placeholder: '0000 0000 0000 0000 0000' }), h('small', '20 chữ số, chia 5 nhóm'));

// Máy chủ tự lưu ca đã thi xong thành một thư mục theo năm, tháng, ngày, giờ và lớp. Mở thư mục thì phải ngồi tại máy chủ.
const oLuuTru = (id, l) => l && h('div.luu-tru', l.loi && h('p.bao.canh', l.loi),
  l.duong && [h('div', h('b', 'Đã tự lưu vào thư mục trên máy chủ'), l.luc > 0 && h('span.mo', ` lúc ${gioGon(l.luc)}`)), h('div.hang', h('span.link-thi', l.hien),
    l.mo && h('button.nut.gon', { onclick: ev => lam(ev.target, () => api(`/api/ca/${id}/mo-thu-muc`, {})) }, 'Mở thư mục'))]);

// Hộp hỏi trước khi mở đề. Giờ riêng từng em thì hỏi thêm nhận học sinh vào làm đến lúc nào.
// lech: giờ máy chủ trừ giờ máy này, làm tròn tới phút. luu(them) gửi lệnh; them.den là giờ ngừng nhận, tính theo máy chủ.
const tronPhut = ms => Math.round(ms / 6e4) * 6e4;
const oDen = (ten, luc) => h('label.o', ten, h('input', { name: 'den', type: 'datetime-local', required: true, value: gioO(Math.ceil(luc / 6e4) * 6e4) }));
const docDen = (form, lech) => ({ den: Math.round(new Date(form.den.value).getTime() + lech) });
function hoiMoDe({ rieng, phut, noi = '', canh = [], lech, luu }) {
  if (!rieng) return hop({ ten: 'Bắt đầu tính giờ' + noi + '?', nut: 'Bắt đầu', luu: luu && (() => luu({})), noiDung: [h('p', `Đề mở trên mọi máy sau 10 giây. Giờ làm bài ${phut} phút tính chung cho cả kỳ thi và không dừng lại được.`), canh] });
  return hop({ ten: 'Mở đề' + (noi || ' cho học sinh làm bài') + '?', nut: 'Mở đề', luu: f => luu ? luu(docDen(f, lech)) : docDen(f, lech), noiDung: [
    h('p', 'Mở đề rồi thì nút “Làm bài” trên máy học sinh bấm được. ', h('b', `Mỗi em có đủ ${phut} phút, tính từ lúc em đó bấm.`)),
    oDen('Nhận học sinh vào làm đến', Date.now() + phut * 6e4), h('p.mo.nho', 'Quá giờ này, em chưa bấm “Làm bài” thì không vào được. Em đang làm vẫn đủ giờ. Đổi được trong lúc thi.'), canh] });
}

// Chưa mở ca: mở ngay, xin duyệt, hoặc (đề chung) xếp danh sách vào các trường rồi mở cho từng trường.
function veMoCa(noi, { id, k, moLai }) {
  const chuaTron = !k.da_tron && h('div.bao.canh', h('b', 'Chưa mở được kỳ thi.'), h('ul.ds-canh', k.san_sang.filter(x => x.kieu === 'loi').map(x => h('li', x.chu))));
  const mo = chu => h('div', h('button.nut.chinh', { disabled: !k.da_tron || !!k.chua_co, onclick: ev => lam(ev.target, async () => { if (!await moCaThi(id)) return; mach('Đã mở kỳ thi'); moLai(); }) }, chu));
  if (k.de_chung && k.mo_chung) return thay(noi, h('section.to.xep', h('h2', `Mở kỳ thi cho ${k.phan.length} trường`), chuaTron || h('p', 'Mỗi trường nhận một kỳ thi riêng, cùng đề, khác mã kỳ thi. Trường phụ trách học sinh của mình và không xem được đề. Bạn theo dõi tất cả ở một chỗ và nhận kết quả gộp.'),
    k.chua_co && h('p.bao.loi', `Chưa khớp được: ${k.chua_co.join(', ')}. Ghi đúng tên trường hoặc mã trường (ở mục Các trường) vào cột “Tên trường” trong file danh sách, hoặc thêm trường đó vào hệ thống.`),
    h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Trong danh sách'), h('th', 'Trường trên hệ thống'), h('th.p', 'Số em'))), h('tbody', k.phan.map(p => h('tr', h('td', p.ten_ds), h('td' + (p.truong ? '' : '.do'), p.ten_truong || 'Chưa có'), h('td.p', p.so_em)))))), mo(k.phan.length > 1 ? `Mở kỳ thi cho ${k.phan.length} trường` : 'Mở kỳ thi')));
  const nhieu = k.truong.length > 1;
  if (canXin(k)) return thay(noi, xinMoCa({ id, k, moLai, chuaTron }));
  thay(noi, h('section.to.xep', h('h2', 'Mở kỳ thi'), chuaTron || (nhieu ? h('p.bao.canh', 'Danh sách học sinh có nhiều trường. Xem hướng dẫn ở bước Học sinh.') : h('p', 'Mở kỳ thi thì máy chủ cấp một mã kỳ thi 6 chữ số. Học sinh nhập số báo danh và mã đó để vào phòng chờ. Khi đủ học sinh, bạn bấm ', h('b', k.cai_dat.gio_chung ? '“Bắt đầu tính giờ”' : '“Mở đề”'), k.cai_dat.gio_chung ? ' để mở đề.' : '; giờ làm bài của mỗi em tính từ lúc em bấm “Làm bài”.')), mo('Mở kỳ thi')));
}

const canXin = k => k.phai_xin && k.duyet?.trang_thai !== 'duoc';
function xinMoCa({ id, k, moLai, chuaTron }) {
  const p = k.duyet?.trang_thai;
  return h('section.to.xep', h('h2', 'Xin mở kỳ thi'), chuaTron || (p === 'cho' ? h('p', 'Đã gửi. Quản trị trường cho phép xong thì nút “Mở kỳ thi” hiện ở đây.') : h('p', 'Trường yêu cầu quản trị xem đề và danh sách trước khi mở kỳ thi. Gửi duyệt rồi thì đừng sửa đề nữa, sửa là phải gửi lại.')),
    p === 'cho' ? h('div', h('button.nut', { onclick: () => moLai() }, 'Xem đã duyệt chưa')) : h('div', h('button.nut.chinh', { disabled: !k.da_tron, onclick: ev => lam(ev.target, async () => { await api(`/api/tt/ky/${id}/xin-duyet`, {}); moLai(); }, 'Đã gửi duyệt') }, p === 'tra_lai' ? 'Gửi duyệt lại' : 'Gửi duyệt')));
}

export function veToChuc(noi, { id, k, c, moLai, lap, laLuot }) {
  if (!c) return veMoCa(noi, { id, k, moLai });
  const rieng = !!c.thong_tin.gio_rieng, phut = c.thong_tin.thoi_luong / 60;
  let d = c, chuKy = '', lech = c.gio - Date.now();
  const lenh = (l, xong, them = {}) => api(`/api/ca/${id}/lenh`, { lenh: l, ...them }).then(r => { if (xong) mach(xong); return r; });
  const con = h('div');
  const canh = h('p.bao.canh', { role: 'status', hidden: true }, 'Chưa nhận được số liệu mới. Kiểm tra kết nối máy chủ.');
  thay(noi, canh, con);

  const ve = () => {
    const ky = JSON.stringify([d.trang_thai, d.ma, d.can_ma_rieng, d.phong, d.da_vao, d.da_tai_de, d.da_nop, d.con_dang_lam, d.bai_muon, d.xin_doi_may, d.vi_pham, d.tu_ket, d.tu_ket_luc, d.han_vao, rieng && d.gio > d.han_vao, d.dia_chi, d.dia_chi_ngoai, d.quyen, d.phu_trach, d.tu_bat_dau, d.luu_tru]);
    if (ky === chuKy || $('dialog[open]') || document.activeElement?.matches('#noi-dung input:not([type=checkbox])')) return;
    chuKy = ky;
    const cuon = $('.ds-phong .cuon', con), x = cuon?.scrollLeft, y = cuon?.scrollTop;
    thay(con, tienDo(), h('div.cot.dieu-khien', h('div', veViec(), vePhong()), h('div', veCong(), d.trang_thai !== 'da_cham' && dungTramIn(id, (k || d.thong_tin).cai_dat?.phieu?.tu_in), veGiao(), veCaiDat())));
    const moi = $('.ds-phong .cuon', con);
    if (cuon && moi) moi.scrollTo(x, y);
    ve1giay();
  };

  function tienDo() {
    if (!['cho','dang_thi'].includes(d.trang_thai)) return null;
    const cho = d.trang_thai === 'cho', dem = t => d.phong.reduce((n, p) => n + (p.dem[t] || 0), 0);
    const mat = dem('mat_ket_noi');
    const muc = (ten, n, loc) => h('a', { href: '/giam-thi?ca=' + id + '&loc=' + loc }, h('span', ten), h('b', n.toLocaleString('vi-VN')));
    return h('section.tien-ca', { 'aria-label': 'Tiến độ kỳ thi' },
      muc('Chưa vào', d.so_em - d.da_vao, 'chua_vao'),
      cho ? muc('Chờ tải đề', Math.max(0,d.da_vao - d.da_tai_de - mat), 'cho_de') : muc('Đang làm', dem('dang_lam'), 'dang_lam'),
      !cho && dem('san_sang') > 0 && muc('Chưa bấm làm bài', dem('san_sang'), 'san_sang'),
      muc('Mất kết nối', mat, 'mat_ket_noi'),
      cho ? muc('Đã tải đề', d.da_tai_de, 'da_tai_de') : muc('Đã nộp', d.da_nop, 'da_nop'));
  }

  function veCong() {
    if (['ket_thuc', 'da_cham'].includes(d.trang_thai)) return null;
    const lan = d.dia_chi[0] && d.dia_chi[0] + '/hoc-sinh?ca=' + d.ma;
    return h('section.to.xep.the-ca', h('h2', 'Mã kỳ thi'), h('div.ma-to', { 'aria-label': d.ma.split('').join(' ') }, d.ma.split('').map(x => h('span', { 'aria-hidden': 'true' }, x))),
      h('p', 'Học sinh nhập số báo danh và mã này, kiểm tra họ tên rồi bấm “Vào thi”.'),
      d.can_ma_rieng ? h('p', 'Kỳ thi này cần thêm mã riêng trên phiếu dự thi thì họ tên mới hiện.') : !d.vao_bang_sbd && h('p', 'Kỳ thi cũ cần xác nhận thêm lớp.'),
      !d.dia_chi.length && !d.dia_chi_ngoai && h('p.bao.loi', 'Máy tổ chức thi chưa nối mạng. Hãy kiểm tra kết nối của phòng máy.'),
      lan && h('div.lan', h('b.nho', 'Đường dẫn trong mạng trường'), h('p.link-thi', lan),
        h('button.nut.gon.chinh', { onclick: () => chep(lan) }, 'Chép link nội bộ')),
      !lan && d.link && h('p.nho', 'Liên kết đã điền sẵn mã kỳ thi.'),
      h('div.hang', d.link && (!lan || d.dia_chi_ngoai) && h('button.nut.gon', { onclick: () => chep(d.link) }, 'Chép link vào thi'), h('button.nut.gon', { onclick: chieu }, 'Chiếu lên màn hình'), h('a.nut.gon', { href: '/phieu?ca=' + id, target: '_blank' }, 'In phiếu dự thi')));
  }

  function veGiao() { // đề chung: quản trị trường giao ca cho một giáo viên trông coi
    if (!d.de_chung || !d.quyen.giao && !d.phu_trach || ['ket_thuc', 'da_cham'].includes(d.trang_thai)) return null;
    return h('section.to.xep', h('h2', 'Người phụ trách kỳ thi này'), !d.quyen.giao ? h('p', d.phu_trach_ten) : h('label.o', 'Giáo viên phụ trách', h('select', { onchange: ev => { const nguoi = ev.target.value; lam(ev.target, async () => { await lenh('giao', 'Đã giao kỳ thi', { nguoi }); chuKy = ''; await tai(); }); } }, h('option', { value: '' }, 'Chưa giao, quản trị trường tự phụ trách'), (d.giao_vien || []).map(g => h('option', { value: g.id, selected: g.id === d.phu_trach }, g.ten))), h('small', 'Người này thấy kỳ thi trong danh sách của mình và theo dõi được mọi phòng.')));
  }

  function chieu() {
    const diaChi = (d.dia_chi[0] || d.dia_chi_ngoai || '').replace(/^https?:\/\//, '');
    const dem = h('p.dem-chieu'), e = h('div.chieu', { role: 'dialog', 'aria-label': 'Hướng dẫn vào thi' },
      h('div', h('p.ten-chieu', d.thong_tin.ten + (d.cac_lop?.length ? ', lớp ' + d.cac_lop.join(', ') : '')), h('p', 'Mở Cổng học sinh', diaChi && [' hoặc vào địa chỉ ', h('b', diaChi)]),
        h('p', 'Nhập số báo danh và mã kỳ thi'), h('div.ma-chieu', d.ma.split('').map(x => h('span', x))), h('p', 'Đúng họ tên và lớp thì bấm “Vào thi”', rieng && ', có đề thì bấm “Làm bài”'),
        d.can_ma_rieng && h('p', 'Kỳ thi này cần mã riêng trên phiếu.'), dem), h('button.nut', { onclick: () => dong() }, 'Đóng'));
    const t = setInterval(() => {
      if (!laLuot() || !['cho', 'dang_thi'].includes(d.trang_thai)) return dong();
      dem.textContent = d.trang_thai === 'dang_thi' && !rieng ? 'Còn ' + dongHo(hanChung() - Date.now() - lech) : d.da_vao + '/' + d.so_em + ' em đã vào';
    }, 500);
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
      const them = truoc ? await truoc() : {};
      if (!them) return;
      n.disabled = true;
      try { document.activeElement?.blur(); await lenh(l, xong, { ma, ...(them.den && { den: them.den }) }); chuKy = ''; await tai(); } catch (e) { loi.textContent = e.message; loi.hidden = false; n.disabled = false; }
    } }, oMa(nhan), loi, h('button.nut.chinh', nut));
  }

  const hoiBatDau = luu => hoiMoDe({ rieng, phut, lech: tronPhut(lech), luu, canh: !rieng && [d.da_tai_de < d.da_vao && h('p.bao.canh', (d.da_vao - d.da_tai_de) + ' máy đã vào nhưng chưa báo tải xong đề hoặc đã mất kết nối. Nên kiểm tra trước khi bắt đầu.'), d.so_em > d.da_vao && h('p.bao.canh', `Còn ${d.so_em - d.da_vao} em chưa vào phòng thi. Các em vào sau vẫn thi được, nhưng hết giờ cùng lúc với cả kỳ thi.`)] });
  const nutMo = rieng ? 'Mở đề cho học sinh làm' : 'Bắt đầu tính giờ', daMo = rieng ? 'Đã mở đề. Học sinh bấm “Làm bài” được rồi.' : 'Đã bắt đầu. Mọi máy đang đếm ngược 10 giây.';
  const doiHanVao = () => hop({ ten: 'Nhận học sinh vào làm đến lúc nào?', nut: 'Lưu', noiDung: [oDen('Nhận đến', Math.max(d.han_vao - tronPhut(lech), Date.now() + 10 * 6e4)), h('p.mo.nho', `Em nào bấm “Làm bài” trước giờ này thì vẫn đủ ${phut} phút.`)],
    luu: async f => { await lenh('han_vao', 'Đã đổi giờ nhận học sinh', docDen(f, tronPhut(lech))); chuKy = ''; setTimeout(tai, 50); } });
  const veHanVao = () => { const het = d.gio > d.han_vao; return h('p.hang', h('span', het ? 'Đã ngừng nhận học sinh vào làm từ ' : 'Nhận học sinh vào làm đến ', h('b', gioGon(d.han_vao - tronPhut(lech))), '.'), h('button.nut.gon', { type: 'button', onclick: doiHanVao }, het ? 'Nhận thêm' : 'Đổi giờ')); };

  function veViec() {
    if (d.bi_thay_the) return h('section.to.xep', h('h2', 'Máy này đã được thay thế'), h('p.bao.canh', 'Máy dự phòng đã tiếp quản và đang nhận bài. Đăng nhập ở máy đó để điều khiển kỳ thi.'));
    const xin = d.xin_doi_may > 0 && h('p.bao.canh', `${d.xin_doi_may} em đang chờ cho đổi máy. `, h('a', { href: `/giam-thi?ca=${id}` }, 'Mở trang giám sát'));
    const muon = d.bai_muon > 0 && h('p.bao.canh', `${d.bai_muon} em có câu đến sau khi hết hạn, đang chờ quyết định. `, h('a', { href: `/giam-thi?ca=${id}` }, 'Xem ở trang giám sát'));
    const canhBao = d.vi_pham > 0 && h('p.bao.canh', `${d.vi_pham} em đã bị cảnh báo gian lận (rời màn hình, thoát toàn màn hình hoặc bấm chuột phải). `, h('a', { href: `/giam-thi?ca=${id}&loc=vi_pham` }, 'Xem danh sách'));
    if (d.trang_thai === 'cho') return h('section.to.xep', h('h2', 'Đang chờ học sinh vào phòng'), h('p.dem-lon', h('b', d.da_vao.toLocaleString('vi-VN')), ` / ${d.so_em.toLocaleString('vi-VN')} em đã vào`), xin,
      !d.vao_bang_sbd && d.thieu_lop > 0 && !d.can_ma_rieng && h('p.bao.canh', `${d.thieu_lop} em không có lớp trong danh sách. Các em này vào thi chỉ cần số báo danh, gõ gì vào ô Lớp cũng được.`),
      !d.quyen.bat_dau ? [h('p.bao', 'Đề này thi chung nhiều trường. Nơi ra đề sẽ bắt đầu cho mọi trường cùng lúc; đề tự mở trên máy học sinh.'), h('div', giamSat('.chinh'))]
      : d.tu_mo ? h('div.hang', h('button.nut.chinh', { onclick: () => hoiBatDau(async them => { await lenh('mo_de', daMo, them); chuKy = ''; setTimeout(tai, 50); }) }, nutMo), giamSat()) : [h('div', giamSat()), h('div.ngan', bieuMa('Mã mở đề do trung tâm cấp', rieng ? nutMo : 'Mở đề và bắt đầu tính giờ', 'mo_de', daMo, () => hoiBatDau()))]);
    if (d.trang_thai === 'dang_thi') return h('section.to.xep', h('div.tieu', h('h2', 'Đang thi'), !rieng && h('span.lon-so', { id: 'dong-ho', role: 'timer' })), rieng && h('p', `Mỗi em có ${phut} phút, tính từ lúc em bấm “Làm bài”.`), rieng && d.han_vao > 0 && veHanVao(), h('p', `${rieng ? 'Mở đề' : 'Bắt đầu'} lúc ${gioGiay(d.bat_dau)}. ${d.da_vao}/${d.so_em} em ${rieng ? 'đã vào' : 'dự thi'}, ${d.da_nop} em đã nộp, ${d.con_dang_lam} em đang làm.`), xin, muon, canhBao,
      d.tu_ket_luc > 0 && h('p', 'Em nào hết giờ mà chưa nộp thì máy chủ tự thu bài. ', h('b', `Kỳ thi tự kết thúc${d.tu_mo ? ' và chấm điểm' : ''} ${rieng ? 'sau' : 'lúc'} ${gioGon(d.tu_ket_luc - tronPhut(lech))}${rieng ? ', khi em cuối cùng làm xong' : ''}.`), ' Cần bù giờ cho em mất mạng thì cộng giờ trước lúc đó.'),
      h('div.hang', giamSat('.chinh'), h('button.nut.nguy', { onclick: () => hop({ ten: 'Kết thúc kỳ thi?', nut: 'Kết thúc kỳ thi', noiDung: [d.con_dang_lam > 0 ? h('p.bao.loi', `Còn ${d.con_dang_lam} em chưa nộp và chưa hết giờ. Kết thúc bây giờ thì bài của các em bị khóa ngay.`) : h('p', 'Mọi em đã nộp hoặc đã hết giờ.'), h('p', 'Sau khi kết thúc sẽ không mở lại được.')], luu: async () => { await lenh('ket_thuc', 'Đã kết thúc kỳ thi', { ep: d.con_dang_lam > 0 }); chuKy = ''; setTimeout(tai, 50); } }) }, 'Kết thúc kỳ thi')));
    if (d.trang_thai === 'ket_thuc') return h('section.to.xep', h('h2', 'Kỳ thi đã kết thúc'), h('p', `${d.da_vao} em dự thi, ${d.so_em - d.da_vao} em vắng.`), muon, canhBao,
      d.tu_mo ? h('div', h('button.nut.chinh', { onclick: ev => lam(ev.target, async () => { await lenh('mo_dap_an', 'Đã chấm xong'); moLai(); }) }, 'Chấm bài'))
        : [bieuMa('Mã mở đáp án do trung tâm cấp', 'Chấm bài', 'mo_dap_an', 'Đã chấm xong'), h('p.mo', 'Không cần xem điểm ngay thì gửi luôn file kết quả, trung tâm sẽ chấm.'), h('div', h('a.nut', { href: `/api/ca/${id}/file-ket-qua` }, 'Tải file kết quả gửi trung tâm'))], oLuuTru(id, d.luu_tru));
    return h('section.to.xep', h('h2', 'Đã chấm xong'), muon, canhBao, h('p', `${d.da_vao} em dự thi, ${d.so_em - d.da_vao} em vắng. Điểm ở bước Kết quả.`), oLuuTru(id, d.luu_tru));
  }

  function vePhong() {
    const co = TT.filter(([t]) => d.phong.some(p => p.dem[t]));
    return h('section.to.ds-phong', h('div.tieu', h('h2', d.phong.length > 1 ? `${d.phong.length} phòng thi` : 'Phòng thi'), h('span.mo.nho', 'Nhờ đồng nghiệp coi một phòng: đưa mã kỳ thi và mã phòng')),
      h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Phòng'), h('th', 'Mã phòng'), h('th.p', 'Số em'), h('th', { style: 'width:45%' }, 'Tình trạng'), h('th'))),
        h('tbody', d.phong.map(p => h('tr', h('td', h('b', p.ten)), h('td.ma', p.ma), h('td.p', p.so_em), h('td', h('div.thanh-tt', { role: 'img', 'aria-label': TT.filter(([t]) => p.dem[t]).map(([t, x]) => `${p.dem[t]} ${x.toLowerCase()}`).join(', ') }, TT.map(([t, x]) => p.dem[t] && h('i.t-' + t, { style: `width:${100 * p.dem[t] / p.so_em}%`, title: `${x}: ${p.dem[t]}` }))), h('div.nho.mo', TT.filter(([t]) => p.dem[t]).map(([t, x]) => `${p.dem[t]} ${x.toLowerCase()}`).join(', '))), h('td', h('a', { href: `/giam-thi?ca=${id}&phong=${encodeURIComponent(p.ten)}` }, 'Xem'))))))),
      h('div.chu-giai', co.map(([t, x]) => h('span', h('i.t-' + t), x))));
  }

  function veCaiDat() {
    if (['ket_thuc', 'da_cham'].includes(d.trang_thai)) return null;
    return h('section.to.xep', h('h2', 'Tùy chọn kỳ thi'),
      h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: d.tu_ket, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => { const bat = ev.target.checked; lam(ev.target, async () => { await lenh('tu_ket', 'Đã lưu', { bat }); chuKy = ''; await tai(); }); } }), h('span', d.tu_mo ? 'Hết giờ thì tự kết thúc kỳ thi và chấm điểm' : 'Hết giờ thì tự kết thúc kỳ thi', h('span.mo.nho', { style: 'display:block' }, (rieng ? 'Khi em cuối cùng hết giờ và không còn nhận em mới vào làm' : 'Tính theo em có hạn nộp muộn nhất') + ', thêm 1 phút để gửi nốt. Bỏ chọn nếu bạn muốn tự bấm kết thúc; bài của em hết giờ vẫn được tự thu.'))),
      h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: d.can_ma_rieng, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => { const bat = ev.target.checked; lam(ev.target, async () => { await lenh('can_ma_rieng', 'Đã lưu', { bat }); chuKy = ''; await tai(); }); } }), h('span', 'Đòi thêm mã riêng của từng em', h('span.mo.nho', { style: 'display:block' }, 'Dùng cho kỳ thi quan trọng: bạn cùng lớp biết số báo danh cũng không vào thay được. Mã riêng in trên phiếu dự thi.'))),
      d.de_chung && d.quyen.chu && d.trang_thai === 'cho' && h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: d.tu_bat_dau, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => { const bat = ev.target.checked; lam(ev.target, async () => { await lenh('cho_bat_dau', 'Đã lưu', { bat }); chuKy = ''; await tai(); }); } }), h('span', 'Cho trường tự bắt đầu', h('span.mo.nho', { style: 'display:block' }, 'Trường bấm bắt đầu khi học sinh đã vào đủ. Không bật thì chỉ bạn bắt đầu được.'))),
      h('div.hang', h('button.nut.gon', { onclick: () => hop({ ten: 'Đổi mã kỳ thi?', nut: 'Đổi mã', noiDung: [h('p', 'Mã cũ hết dùng ngay. Các em đã vào phòng không bị ảnh hưởng.')], luu: async () => { await lenh('doi_ma', 'Đã đổi mã kỳ thi'); chuKy = ''; setTimeout(tai, 50); } }) }, 'Đổi mã kỳ thi'),
        d.trang_thai === 'cho' && d.cac_lop?.length > 0 && d.quyen.chu && h('button.nut.gon', { onclick: () => hop({ ten: 'Đóng kỳ thi của lớp này?', nut: 'Đóng kỳ thi', noiDung: [d.da_vao > 0 && h('p.bao.canh', `${d.da_vao} em đang ở phòng chờ sẽ bị đưa ra và phải vào lại.`), h('p', 'Danh sách lớp vẫn còn, mở lại lúc nào cũng được.')], luu: async () => { await lenh('dong', 'Đã đóng kỳ thi'); location.hash = '#/thi/' + d.goc; } }) }, 'Đóng kỳ thi của lớp này'),
        d.trang_thai === 'cho' && k && d.quyen.chu && h('button.nut.gon', { onclick: () => hop({ ten: 'Đóng kỳ thi để sửa đề?', nut: 'Đóng kỳ thi', noiDung: [d.da_vao > 0 && h('p.bao.canh', `${d.da_vao} em đang ở phòng chờ sẽ bị đưa ra và phải vào lại.`), h('p', 'Sửa xong thì mở lại, mã kỳ thi giữ nguyên.')], luu: async () => { await lenh('dong', 'Đã đóng kỳ thi'); setTimeout(() => moLai(0), 50); } }) }, 'Đóng kỳ thi để sửa đề')));
  }

  function ve1giay() { const e = $('#dong-ho'); if (!e) return; const x = hanChung() - Date.now() - lech; e.textContent = x > 0 ? dongHo(x) : 'Hết giờ'; }
  const giay = setInterval(() => { if (!laLuot()) return clearInterval(giay); ve1giay(); }, 500);
  const tai = async () => { const m = await api('/api/ca/' + id).catch(e => { canh.hidden = false; throw e; }); if (!laLuot()) return; canh.hidden = true; const vuaCham = d.trang_thai !== 'da_cham' && m.trang_thai === 'da_cham'; d = m; lech = d.gio - Date.now(); if (vuaCham && !$('dialog[open]')) { mach('Kỳ thi đã kết thúc và chấm xong'); return moLai(); } ve(); };
  ve();
  lap(tai, 3000);
}

const VIEC = { dang_nhap: 'Đăng nhập', dang_nhap_lai: 'Đăng nhập lại', noi_lai: 'Có mạng trở lại', chuot_phai: 'Bấm chuột phải', doi_may: 'Đăng nhập ở máy khác', lam_bai: 'Bấm làm bài', doi_han_vao: 'Đổi giờ nhận vào làm', cho_doi_may: 'Cho đổi máy', cong_gio: 'Cộng giờ', nop_bai: 'Nộp bài', thu_bai: 'Thu bài', mo_lai_bai: 'Mở lại bài', nop_phan1: 'Nộp phần đầu, sang thực hành', mo_lai_phan1: 'Cho sửa lại phần đầu', roi_man_hinh: 'Rời màn hình', quay_lai: 'Quay lại màn hình thi', thoat_toan_man_hinh: 'Thoát toàn màn hình', bat_dau: 'Mở đề', ket_thuc: 'Kết thúc kỳ thi', cham_bai: 'Chấm bài', nhan_bai_muon: 'Nhận bài muộn', bo_bai_muon: 'Bỏ bài muộn', chuyen_may_chu: 'Chuyển sang máy dự phòng', khong_mo_duoc_de: 'Máy không mở được đề', nop_tep: 'Nộp tệp', xoa_tep: 'Bỏ tệp', cham_tay: 'Chấm tay' };
const CT = { tu_nop: 'tự nộp', het_gio: 'hết giờ', tu_thu: 'hết giờ, máy chủ tự thu bài' };

export async function veKetQuaCa(noi, { id, k, c, moLai, lap }) {
  let nhan;
  if (!c || c.trang_thai === 'cho') return thay(noi, h('section.to', h('p.bao', !c ? 'Chưa mở kỳ thi.' : 'Có biên bản làm bài khi học sinh nộp, và có điểm sau khi kỳ thi kết thúc và được chấm.')));
  const luu = h('div'), veLuu = x => { const s = JSON.stringify(x.luu_tru); if (s !== luu.dataset.dau) { luu.dataset.dau = s; thay(luu, oLuuTru(id, x.luu_tru)); } };
  veLuu(c);
  const tay = h('div.cach'), than = h('div'), muon = h('div'), docDS = async () => (nhan = await api(`/api/ca/${id}/ket-qua`)).bai.map(x => ({ ...x, vang: x.trang_thai === 'vang' }));
  let ds = await docDS(), lopChon = '', hen, veLai = () => {};
  // Chấm tay xong một bài thì bảng điểm bên dưới tính lại.
  const doi = () => { clearTimeout(hen); hen = setTimeout(async () => { if (!noi.isConnected) return; ds = await docDS().catch(() => ds); veLai(); }, 600); };
  const chamTay = c.quyen.chu ? veChamTay(tay, { id, doi, lap: c.trang_thai === 'dang_thi' ? lap : null }).catch(() => -1) : -1; // gói đề từ nơi khác: chưa mở được đáp án thì chưa chấm tay
  if (c.trang_thai !== 'da_cham') {
    const ve1 = () => thay(than, h('p.bao', c.trang_thai === 'ket_thuc' ? 'Kỳ thi đã kết thúc. Bấm “Chấm bài” ở bước Tổ chức thi để có bảng điểm.' : 'Có bảng điểm sau khi kỳ thi kết thúc và được chấm.'), h('div.cach', bangPhieu(id, ds)));
    veLai = ve1; ve1(); thay(noi, luu, tay, h('div.cach', than));
    if (c.trang_thai === 'ket_thuc') lap(async () => veLuu(await api('/api/ca/' + id)), 5000);
    if (c.trang_thai === 'dang_thi') lap(async () => { ds = await docDS(); if (nhan.trang_thai === 'da_cham' && !$('dialog[open]')) return moLai(); ve1(); }, 5000);
    await chamTay; return;
  }
  // Máy mất mạng có thể nối lại sau khi ca đã tự chấm: bài gửi bù hiện ngay ở đây để giáo viên quyết định.
  const veMuon = n => thay(muon, n > 0 && h('p.bao.canh', { style: 'margin-bottom:16px' }, `${n} em có câu gửi lên sau khi hết hạn, thường do mất mạng. Các câu này chưa tính vào điểm. `, h('a', { href: `/giam-thi?ca=${id}&loc=xu_ly` }, 'Xem và quyết định')));
  veMuon(c.bai_muon);
  const dauDS = x => JSON.stringify(x.map(e => [e.diem, e.cho_cham, e.nop_luc, e.vi_pham]));
  let dau = dauDS(ds);
  lap(async () => {
    const m = await api('/api/ca/' + id), moi = await docDS();
    if (!noi.isConnected) return;
    veMuon(m.bai_muon); veLuu(m);
    if (dauDS(moi) !== dau && !$('dialog[open]')) { dau = dauDS(moi); ds = moi; veLai(); }
  }, 10000);
  const lop = [...new Set(ds.map(x => x.lop))].sort();
  const tongDiem = c.thong_tin.cai_dat?.thang_10 ? 10 : k?.tong_diem;
  const ve = l => { lopChon = l; const x = l ? ds.filter(y => y.lop === l) : ds, cho = ds.filter(y => y.cho_cham > 0).length; thay(than, cho > 0 && h('p.bao.canh', `${cho} em còn câu tự luận hoặc thực hành chờ chấm. Điểm của các em này là điểm tạm tính.`), phoDiem(x, tongDiem), h('section.to', { style: 'margin-top:16px' }, h('h2', { style: 'margin-bottom:10px' }, 'Bảng điểm'), bangDiem(x, false, ['Biên bản', y => linkPhieu(id, y)]))); };
  const nhatKy = async ev => {
    const d = await lam(ev.target, () => api(`/api/ca/${id}/nhat-ky`)); if (!d) return;
    hop({ ten: 'Nhật ký kỳ thi (500 dòng mới nhất)', nut: null, huy: 'Đóng', rong: true, noiDung: [h('div.cuon', h('table.b', h('thead', h('tr', ['Lúc', 'SBD', 'Việc', 'Chi tiết', 'Người làm'].map(x => h('th', x)))), h('tbody', d.map(x => h('tr', h('td.so', gioGiay(x.luc)), h('td.so', x.sbd), h('td', VIEC[x.loai] || x.loai), h('td', CT[x.chi_tiet] || x.chi_tiet), h('td', x.nguoi))))))] });
  };
  thay(noi, muon, h('section.to.xep', h('div.hang', h('a.nut.chinh', { href: '/bien-ban?ca=' + id, target: '_blank' }, 'In biên bản tổng hợp'), h('a.nut', { href: `/phieu-nop?ca=${id}&tat_ca=1`, target: '_blank' }, 'In biên bản từng em'), h('a.nut', { href: k ? `/api/tt/ky/${id}/file-bang-diem.xlsx` : `/api/ca/${id}/bang-diem.xlsx` }, 'Tải bảng điểm Excel'), !k && !c.cac_lop?.length && h('a.nut', { href: `/api/ca/${id}/file-ket-qua` }, 'Tải file kết quả gửi trung tâm'), h('button.nut', { onclick: nhatKy }, 'Nhật ký'),
    lop.length > 1 && h('label.hang', { style: 'margin-left:auto' }, 'Lớp', h('select.chon-lop', { onchange: ev => ve(ev.target.value) }, h('option', { value: '' }, 'Tất cả'), lop.map(l => h('option', { value: l }, l || 'Không có lớp'))))), luu), tay, h('div', { style: 'margin-top:16px' }, than));
  const theoYC = h('div.cach');
  if (k) thay(noi, ...noi.childNodes, theoYC);
  let henYC;
  const vePT = () => k && vePhanTich(theoYC, { id }).catch(e => thay(theoYC, h('p.bao.canh', 'Chưa đọc được phần phân tích. ' + e.message)));
  veLai = () => { ve(lopChon); clearTimeout(henYC); henYC = setTimeout(() => { if (noi.isConnected && !$('dialog[open]')) vePT(); }, 5000); }; // điểm chấm tay được gộp sau vài giây
  ve('');
  await Promise.all([chamTay, vePT()]);
}

// ---------- Một đề, nhiều trường ----------

const TT_CA = { cho: 'Chờ bắt đầu', dang_thi: 'Đang thi', ket_thuc: 'Chờ chấm', da_cham: 'Đã chấm' };
export function veCaChung(noi, { id, k, moLai, lap }) {
  let d = k, chuKy = '';
  const con = h('div'), T = `/api/tt/ky/${id}/lenh`;
  const canh = h('p.bao.canh', { role: 'status', hidden: true }, 'Chưa nhận được số liệu mới. Kiểm tra kết nối máy chủ.');
  thay(noi, canh, con);
  const lenhMoi = async (l, xong, them = {}) => { const r = await api(T, { lenh: l, ...them }); chuKy = ''; setTimeout(tai, 50); if (r.chua.length) mach(r.chua.join('\n'), true); else mach(xong); };
  const dem = t => d.cac_ca.filter(c => c.trang_thai === t).length, rieng = !!k.cac_ca[0]?.gio_rieng, lech = tronPhut(k.gio - Date.now());
  const ve = () => {
    const ky = JSON.stringify(d.cac_ca); if (ky === chuKy || $('dialog[open]')) return; chuKy = ky;
    const cho = dem('cho'), thi = dem('dang_thi'), xong = dem('ket_thuc'), em = d.cac_ca.reduce((s, c) => s + c.so_em, 0), vao = d.cac_ca.reduce((s, c) => s + c.da_vao, 0), nop = d.cac_ca.reduce((s, c) => s + c.da_nop, 0);
    thay(con, h('section.to.xep', h('h2', `${d.cac_ca.length} trường thi chung đề này`), h('p.dem-lon', h('b', vao), ` / ${em} em đã vào`, nop > 0 && [', ', h('b', nop), ' em đã nộp']),
      h('div.hang',
        cho > 0 && h('button.nut.chinh', { onclick: () => hoiMoDe({ rieng, phut: d.thoi_luong / 60, noi: ` cho ${cho} trường`, lech, canh: h('p.bao.canh', 'Gọi các trường hỏi đã sẵn sàng chưa trước khi bấm.'), luu: them => lenhMoi('mo_de', 'Đã mở đề', them) }) }, cho === d.cac_ca.length ? 'Mở đề cho mọi trường' : `Mở đề cho ${cho} trường còn lại`),
        cho > 0 && h('button.nut', { onclick: ev => { const bat = !d.cac_ca.every(c => c.trang_thai !== 'cho' || c.tu_bat_dau); lam(ev.target, () => lenhMoi('cho_bat_dau', bat ? 'Các trường tự bắt đầu được' : 'Chỉ bạn bắt đầu được', { bat })); } }, d.cac_ca.every(c => c.trang_thai !== 'cho' || c.tu_bat_dau) ? 'Thôi cho trường tự bắt đầu' : 'Cho các trường tự bắt đầu'),
        thi > 0 && h('button.nut.nguy', { onclick: () => hop({ ten: `Kết thúc kỳ thi ở ${thi} trường?`, nut: 'Kết thúc', noiDung: [h('p.bao.loi', 'Em nào chưa nộp thì bài bị khóa ngay và không mở lại được.')], luu: () => lenhMoi('ket_thuc', 'Đã kết thúc', { ep: true }) }) }, 'Kết thúc mọi trường'),
        xong > 0 && h('button.nut.chinh', { onclick: ev => lam(ev.target, async () => { await lenhMoi('mo_dap_an', 'Đã chấm xong'); setTimeout(() => moLai(), 100); }) }, `Chấm bài ${xong} trường`),
        cho === d.cac_ca.length && h('button.nut', { onclick: () => hop({ ten: 'Đóng kỳ thi ở mọi trường để sửa đề?', nut: 'Đóng kỳ thi', noiDung: [h('p', 'Em nào đang ở phòng chờ sẽ phải vào lại. Mã kỳ thi của từng trường giữ nguyên khi mở lại.')], luu: async () => { await lenhMoi('dong', 'Đã đóng kỳ thi'); setTimeout(() => moLai(0), 80); } }) }, 'Đóng kỳ thi để sửa đề'))),
    h('section.to.cuon', h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th', 'Mã kỳ thi'), h('th', 'Tình trạng'), h('th.p', 'Đã vào'), h('th.p', 'Đã nộp'), h('th'))),
      h('tbody', d.cac_ca.map(c => h('tr', h('td', h('b', c.ten_truong)), h('td.ma', maDep(c.ma)), h('td', c.trang_thai === 'dang_thi' ? `Đang thi, từ ${gioGiay(c.bat_dau)}` : TT_CA[c.trang_thai], c.trang_thai === 'cho' && c.tu_bat_dau && h('div.mo.nho', 'Trường tự bắt đầu')), h('td.p', `${c.da_vao}/${c.so_em}`), h('td.p', c.da_nop), h('td.p', h('a', { href: '#/thi/' + c.ky }, 'Mở'))))))));
  };
  const tai = async () => {
    const cham = dem('da_cham'), m = await api('/api/tt/ky/' + id);
    d = m;
    if (cham < d.cac_ca.length && dem('da_cham') === d.cac_ca.length && !$('dialog[open]')) return moLai(); // hết giờ, máy chủ vừa chấm xong mọi trường
    ve();
  };
  ve();
  lap(tai, 3000);
}

// ---------- Một đề, nhiều lớp ----------

const gonLop = s => s.toUpperCase().replace(/\s+/g, '');
export const caCuaLop = (k, ten) => k.cac_ca.find(c => c.cac_lop?.some(x => gonLop(x) === gonLop(ten)));
export const lopChuaMo = k => k.lop.filter(l => !caCuaLop(k, l.ten));

// Mỗi lớp một dòng: mở ca lấy mã, tới tiết của lớp nào thì mở đề cho lớp đó.
export function veCaLop(noi, { id, k, moLai, lap }) {
  let d = k, chuKy = '';
  const con = h('div'), T = `/api/tt/ky/${id}`, phut = k.thoi_luong / 60;
  const canh = h('p.bao.canh', { role: 'status', hidden: true }, 'Chưa nhận được số liệu mới. Kiểm tra kết nối máy chủ.');
  thay(noi, canh, con);
  const lenh = async (c, l, xong, them = {}) => { await api(`/api/ca/${c.ky}/lenh`, { lenh: l, ...them }); mach(xong); chuKy = ''; setTimeout(tai, 50); };
  const mo = async (lop, chu) => { if (!await moCaThi(id, lop)) return; mach(chu); chuKy = ''; await tai(); };
  const lechGio = () => tronPhut(d.gio - d.nhanLuc);
  const chiTiet = (c, chu = 'Chi tiết', b = 0) => h('a.nut.gon', { href: `#/ca/${c.ky}${b ? '/' + b : ''}` }, chu);
  const cacLop = c => c.cac_lop.map(l => l || 'Không ghi lớp').join(', '), tenLop = c => 'lớp ' + cacLop(c);
  const viec = c => c.trang_thai === 'cho' ? [h('button.nut.gon.chinh', { onclick: () => hoiMoDe({ rieng: c.gio_rieng, phut, noi: ' cho ' + tenLop(c), lech: lechGio(), luu: them => lenh(c, 'mo_de', 'Đã mở đề cho ' + tenLop(c), them) }) }, 'Mở đề'), chiTiet(c)]
    : c.trang_thai === 'dang_thi' ? [h('a.nut.gon.chinh', { href: '/giam-thi?ca=' + c.ky }, 'Giám sát'), chiTiet(c)]
    : c.trang_thai === 'ket_thuc' ? [h('button.nut.gon.chinh', { onclick: ev => lam(ev.target, () => lenh(c, 'mo_dap_an', 'Đã chấm xong')) }, 'Chấm bài'), chiTiet(c)]
    : [chiTiet(c, 'Xem điểm', 1)];
  const tinh = c => c.trang_thai === 'dang_thi' ? [`Đang thi, mở đề lúc ${gioGon(c.bat_dau - lechGio())}`, c.han_vao > 0 && h('div.mo.nho', (d.gio > c.han_vao ? 'Ngừng nhận vào làm từ ' : 'Nhận vào làm đến ') + gioGon(c.han_vao - lechGio()))] : c.trang_thai === 'cho' && c.gio_rieng ? 'Chờ mở đề' : TT_CA[c.trang_thai];

  const ve = () => {
    const ky = JSON.stringify([d.cac_ca, d.lop, d.da_tron, d.duyet, d.san_sang, d.cac_ca.map(c => d.gio > c.han_vao)]); if (ky === chuKy || $('dialog[open]')) return; chuKy = ky;
    const chua = lopChuaMo(d), xin = chua.length > 0 && canXin(d), duocMo = d.da_tron && !xin;
    const chuaTron = !d.da_tron && h('div.bao.canh', h('b', 'Chưa mở được kỳ thi.'), h('ul.ds-canh', d.san_sang.filter(x => x.kieu === 'loi').map(x => h('li', x.chu))));
    const sapXep = [...d.cac_ca.map(c => ({ ten: cacLop(c), em: c.so_em, c })), ...chua.map(l => ({ ten: l.ten || 'Không ghi lớp', em: l.so_em, l }))];
    const thuTu = d.lop.map(l => gonLop(l.ten)), viTri = x => thuTu.indexOf(gonLop(x.c ? x.c.cac_lop[0] : x.l.ten));
    sapXep.sort((a, b) => viTri(a) - viTri(b));
    thay(con, xin && xinMoCa({ id, k: d, moLai, chuaTron }), h('section.to.xep', h('div.tieu', h('h2', `${d.lop.length} lớp thi đề này`), h('div.hang',
      chua.length > 1 && h('button.nut.chinh', { disabled: !duocMo, onclick: ev => lam(ev.target, () => mo(undefined, `Đã mở kỳ thi cho ${chua.length} lớp`)) }, `Mở kỳ thi cho ${chua.length} lớp`),
      h('button.nut', { onclick: () => moLai(1) }, 'Thêm lớp'))),
    !xin && chuaTron, h('p.mo', 'Mở kỳ thi thì lớp có mã kỳ thi riêng để học sinh vào phòng chờ. Tới giờ của lớp nào thì bấm “Mở đề” cho lớp đó. Lớp nào thi xong, điểm có ngay ở bước Kết quả.'),
    h('div.cuon', h('table.b.bang-lop', h('thead', h('tr', h('th', 'Lớp'), h('th', 'Mã kỳ thi'), h('th', 'Tình trạng'), h('th.p', 'Đã vào'), h('th.p', 'Đã nộp'), h('th'))),
      h('tbody', sapXep.map(({ ten, em, c, l }) => h('tr', h('td', h('b', ten)), h('td.ma', c && ['cho', 'dang_thi'].includes(c.trang_thai) ? [maDep(c.ma), ' ', h('button.nut-chu', { onclick: () => chep(c.ma), 'aria-label': 'Chép mã kỳ thi lớp ' + ten }, 'Chép')] : ''), h('td', c ? tinh(c) : h('span.mo', 'Chưa mở kỳ thi')),
        h('td.p', c ? `${c.da_vao}/${c.so_em}` : em + ' em'), h('td.p', c ? c.da_nop : ''), h('td.p', h('div.hang.viec-lop', c ? viec(c) : h('button.nut.gon.chinh', { disabled: !duocMo, onclick: ev => lam(ev.target, () => mo([l.ten], `Đã mở kỳ thi cho lớp ${ten}`)) }, 'Mở kỳ thi')))))))),
    ));
  };
  const nhan = m => { d = m; d.nhanLuc = Date.now(); };
  const tai = async () => {
    const cham = d.cac_ca.filter(c => c.trang_thai === 'da_cham').length, m = await api(T).catch(e => { canh.hidden = false; throw e; });
    if (!noi.isConnected) return;
    canh.hidden = true; nhan(m);
    if (d.cac_ca.filter(c => c.trang_thai === 'da_cham').length > cham && !lopChuaMo(d).length && d.cac_ca.every(c => c.trang_thai === 'da_cham') && !$('dialog[open]')) { mach('Mọi lớp đã thi và chấm xong'); return moLai(); }
    ve();
  };
  nhan(k); ve();
  lap(tai, 3000);
}

export async function veKetQuaLop(noi, { id, k }) {
  const co = k.cac_ca.filter(c => c.trang_thai === 'da_cham');
  if (!co.length) return thay(noi, h('section.to', h('p.bao', 'Lớp nào thi xong và được chấm thì điểm hiện ở đây.')));
  const daCham = x => { const c = caCuaLop(k, x.lop || ''); return c?.trang_thai === 'da_cham'; };
  const ds = (await api(`/api/tt/ky/${id}/bang-diem`)).filter(daCham), than = h('div'), tongDiem = k.cai_dat.thang_10 ? 10 : k.tong_diem;
  const cua = l => ds.filter(x => gonLop(x.lop || '') === gonLop(l.ten));
  const hang = l => {
    const em = cua(l), c = caCuaLop(k, l.ten), coDiem = em.filter(x => !x.vang && x.diem != null);
    return h('tr', h('td', h('b', l.ten || 'Không ghi lớp')), h('td.p', l.so_em), c?.trang_thai !== 'da_cham' ? h('td.mo', { colspan: 5 }, c ? TT_CA[c.trang_thai] : 'Chưa mở kỳ thi') : [h('td.p', em.length - coDiem.length), h('td.p', h('b', coDiem.length ? diem(coDiem.reduce((s, x) => s + x.diem, 0) / coDiem.length) : '')), h('td.p', coDiem.length ? diem(Math.max(...coDiem.map(x => x.diem))) : ''), h('td.p', coDiem.length ? diem(Math.min(...coDiem.map(x => x.diem))) : ''), h('td.p', h('a', { href: `#/ca/${c.ky}/1` }, 'Mở'))]);
  };
  const ve = l => { const x = l ? cua({ ten: l }) : ds; thay(than, phoDiem(x, tongDiem), h('section.to', { style: 'margin-top:16px' }, h('h2', { style: 'margin-bottom:10px' }, 'Bảng điểm'), bangDiem(x))); };
  const cho = ds.filter(x => x.cho_cham > 0).length, theoYC = h('div.cach');
  thay(noi, cho > 0 && h('p.bao.canh', { style: 'margin-bottom:16px' }, `${cho} em còn câu tự luận hoặc thực hành chờ chấm. Mở từng lớp ở bảng dưới để chấm.`),
    h('section.to.xep', h('div.hang', h('a.nut.chinh', { href: '/bien-ban?ca=' + co.map(c => c.ky), target: '_blank' }, 'In biên bản tổng hợp'), h('a.nut', { href: `/phieu-nop?ca=${co.map(c => c.ky)}&tat_ca=1`, target: '_blank' }, 'In biên bản từng em'), h('a.nut', { href: `/api/tt/ky/${id}/file-bang-diem.xlsx` }, 'Tải bảng điểm Excel'), h('label.hang', { style: 'margin-left:auto' }, 'Lớp', h('select.chon-lop', { onchange: ev => ve(ev.target.value) }, h('option', { value: '' }, 'Tất cả'), k.lop.filter(l => cua(l).length).map(l => h('option', { value: l.ten }, l.ten || 'Không ghi lớp'))))),
      h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Lớp'), h('th.p', 'Số em'), h('th.p', 'Vắng'), h('th.p', 'Trung bình'), h('th.p', 'Cao nhất'), h('th.p', 'Thấp nhất'), h('th.p', 'Chi tiết'))), h('tbody', k.lop.map(hang))))),
    h('div', { style: 'margin-top:16px' }, than), theoYC);
  ve('');
  await vePhanTich(theoYC, { id }).catch(e => thay(theoYC, h('p.bao.canh', 'Chưa đọc được phần phân tích. ' + e.message)));
}

export async function veKetQuaChung(noi, { id, k }) {
  const co = k.cac_ca.filter(c => c.trang_thai === 'da_cham');
  if (!co.length) return thay(noi, h('section.to', h('p.bao', 'Có điểm sau khi kỳ thi kết thúc và được chấm.')));
  const ds = await api(`/api/tt/ky/${id}/bang-diem`), theo = new Map(), than = h('div');
  for (const x of ds) { const t = theo.get(x.truong) || { ten: x.truong, em: 0, co: 0, tong: 0, vang: 0 }; theo.set(x.truong, t); t.em++; if (x.vang) t.vang++; else if (x.diem != null) { t.co++; t.tong += x.diem; } }
  const ve = t => { const x = t ? ds.filter(y => y.truong === t) : ds; thay(than, phoDiem(x, k.tong_diem), h('section.to', { style: 'margin-top:16px' }, h('h2', { style: 'margin-bottom:10px' }, 'Bảng điểm'), bangDiem(x, true))); };
  thay(noi, h('section.to.xep', h('div.hang', h('a.nut.chinh', { href: '/bien-ban?ca=' + co.map(c => c.ky), target: '_blank' }, 'In biên bản tổng hợp'), h('a.nut', { href: `/api/tt/ky/${id}/file-bang-diem.xlsx` }, 'Tải bảng điểm Excel'), h('label.hang', { style: 'margin-left:auto' }, 'Trường', h('select.chon-lop', { onchange: ev => ve(ev.target.value) }, h('option', { value: '' }, 'Tất cả'), [...theo.keys()].map(t => h('option', { value: t }, t))))),
    h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th.p', 'Số em'), h('th.p', 'Vắng'), h('th.p', 'Có điểm'), h('th.p', 'Điểm trung bình'))), h('tbody', [...theo.values()].map(t => h('tr', h('td', h('b', t.ten)), h('td.p', t.em), h('td.p', t.vang), h('td.p', t.co), h('td.p', t.co ? h('b', diem(t.tong / t.co)) : t.vang === t.em ? 'Không em nào thi' : 'Chưa chấm'))))))), h('div', { style: 'margin-top:16px' }, than));
  ve('');
}
