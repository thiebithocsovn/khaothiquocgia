// Các bước soạn đề: câu hỏi, danh sách học sinh, trộn đề. Máy trung tâm có thêm gửi trường và gộp kết quả.
import { $, h, thay, api, mach, lam, hop, ngayGio, diem, chonFile, deCau, phuongAn, congThuc, chuY, LOAI_TEP } from './chung.js';
import { veSoan } from './soan.js';
import { caCuaLop, lopChuaMo } from './ca-thi.js';

const chuCai = i => String.fromCharCode(65 + i);
const cachNop = c => c.nop === 'truc_tiep' ? 'giáo viên chấm trực tiếp tại lớp' : c.nop === 'lien_ket' ? 'chỉ nộp liên kết' : `${c.loai_tep ? 'tệp ' + LOAI_TEP[c.loai_tep][0] : 'mọi loại tệp'} hoặc liên kết`;
const dsTieuChi = (ds, y) => h('ul.ds-tieu-chi', ds.map(t => h('li', h('span', t.y > 0 && y?.length > 0 && h('b', chuY(t.y - 1) + ' '), t.ten || h('i', 'chưa có nội dung')), h('span.d', diem(t.diem) + ' đ'))));
// Một câu kèm đáp án, cho người ra đề soát lại.
export function cauXem(c, truoc, dung) {
  const d = String(dung ?? c.dap_an ?? '');
  const than = c.loai === 'DS' ? h('ol', c.pa?.map((p, i) => h('li', { 'data-k': String.fromCharCode(97 + i) + ')' }, h('span', phuongAn(p), h('b.dap', d[i] === 'D' ? '  Đúng' : '  Sai')))))
    : c.loai === 'GN' ? h('ol.cap-noi', c.pa?.map((p, i) => { const j = d.charCodeAt(i) - 65; return h('li', { 'data-k': i + 1 + '.' }, h('span', phuongAn(p)), h('span.noi', '→'), h('b.dap', dung != null && chuCai(j) + '. ', c.phai?.[j] ? phuongAn(c.phai[j]) : 'chưa nối')); }),
      c.phai?.map((p, j) => !d.includes(chuCai(j)) && h('li.mo', { 'data-k': '•' }, h('span', 'Ý nhiễu: ', phuongAn(p)))))
    : c.pa ? h('ol', c.pa.map((p, i) => h('li' + (d === chuCai(i) ? '.dung' : ''), { 'data-k': chuCai(i) + '.' }, h('span', phuongAn(p)))))
    : c.loai === 'TLN' ? h('p', 'Đáp án: ', h('b', d.split('|').map(x => x.trim()).join(' hoặc ')))
    : [c.nop && h('p.cach-nop', h('b', 'Nhận bài: '), cachNop(c)), c.tieu_chi?.length > 0 && dsTieuChi(c.tieu_chi, c.y),
      (d || !c.tieu_chi?.length) && h('p.huong-dan', h('b', c.tieu_chi?.length ? 'Gợi ý đáp án: ' : 'Hướng dẫn chấm: '), d || 'chưa có')];
  return h('div.cau', deCau(c, truoc), than, dung != null && h('p.mo', { style: 'font:400 13px var(--chu);margin-top:6px' }, `${diem(c.diem)} điểm`));
}

// k: kỳ thi. khoa: ca thi đang mở nên chỉ xem, không sửa.
export function cacBuocSoan(k, { moLai, khoa, trungTam, ...them }) {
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

  // ---- Gán đề cho lớp ----

  // Gửi danh sách lớp; số báo danh trùng với lớp khác thì hỏi rồi mới đổi số.
  async function guiLop(gui) {
    let r;
    try { r = await gui(false); }
    catch (e) {
      if (e.k?.ly_do !== 'trung_sbd') throw e;
      const ten = e.k.lop.join(', ');
      r = await hop({ ten: 'Đổi số báo danh?', nut: 'Đổi số và thêm lớp', noiDung: [h('p', `Lớp ${ten} có số báo danh trùng với lớp khác trong ca thi này.`), h('p', 'Chương trình ghép tên lớp vào trước số, ví dụ ', h('b', e.k.cu), ' thành ', h('b', e.k.moi), `. Học sinh lớp ${ten} vào thi bằng số mới.`)], luu: () => gui(true) });
      if (!r) return false;
    }
    mach(`Đã thêm ${r.so} học sinh`);
    moLai(1);
    return true;
  }
  async function themLop() {
    const cu = (await api(T('/lop-cu'))).filter(x => !k.lop.some(l => l.ten.toUpperCase().replace(/\s+/g, '') === x.lop.toUpperCase().replace(/\s+/g, '')));
    const chonTep = async ev => {
      const d = ev.target.closest('dialog'), [f] = await chonFile('.xlsx'); if (!f) return;
      const bao = $('.bao.loi', d); bao.hidden = true; ev.target.disabled = true;
      try { if (await guiLop(doi => { const b = new FormData(); b.append('file', f); return api(T('/them-lop') + (doi ? '?doi_sbd=1' : ''), b); })) d.close(); }
      catch (e) { bao.textContent = e.message; bao.hidden = false; }
      ev.target.disabled = false;
    };
    hop({ ten: 'Thêm lớp thi đề này', nut: cu.length ? 'Thêm lớp đã chọn' : null, huy: 'Đóng', noiDung: [
      cu.length > 0 && h('fieldset.chon-cac-lop', h('legend', 'Lớp bạn đã nhập ở ca thi trước'), cu.map((x, i) => h('label.danh', h('input', { type: 'checkbox', name: 'lop', value: String(i) }), h('span', h('b', x.lop), ` ${x.so_em} em`, h('small.mo', `, từ “${x.ten_ky}”`))))),
      h('div.xep', h('p', cu.length ? 'Lớp chưa có ở trên thì nhập từ Excel. ' : 'Nhập danh sách lớp từ Excel. ', 'File cần có cột SBD, Họ và tên và Lớp; một file chứa nhiều lớp cũng được.'), h('div.hang', h('button.nut.gon' + (cu.length ? '' : '.chinh'), { type: 'button', onclick: chonTep }, 'Chọn file Excel'), h('a.nut.gon', { href: '/api/tt/mau/thi-sinh.xlsx' }, 'Tải file mẫu')))],
    luu: async f => {
      const tu = [...f.querySelectorAll('[name=lop]:checked')].map(o => ({ ky: cu[+o.value].ky, lop: cu[+o.value].lop }));
      if (!tu.length) throw new Error('Chưa chọn lớp nào.');
      if (!await guiLop(doi => api(T('/gan-lop'), { tu, doi_sbd: doi }))) throw new Error('Chưa thêm lớp nào.');
    } });
  }
  const boLop = l => hop({ ten: `Bỏ lớp ${l.ten || 'không ghi tên'}?`, nut: 'Bỏ lớp', noiDung: [h('p', `${l.so_em} học sinh của lớp ra khỏi danh sách thi đề này. Các lớp khác không bị ảnh hưởng.`)], luu: async () => { await api(T('/bo-lop'), { lop: l.ten }); mach('Đã bỏ lớp'); moLai(1); } });

  function veLop(noi) {
    const nhieu = k.lop.length > 1, tuDau = !khoa && !k.lop.some(l => l.so_bai);
    const cach = (v, ten, chu) => h('label.danh', h('input', { type: 'radio', name: 'cach-lop', checked: !!k.cai_dat.theo_lop === v, disabled: khoa, onchange: ev => lam(ev.target, async () => { await api(T(''), { cai_dat: { theo_lop: v } }, 'PATCH'); moLai(1); }) }), h('span', h('b', ten), h('small.mo', { style: 'display:block' }, chu)));
    const conLop = k.ca_theo_lop && lopChuaMo(k).length > 0;
    thay(noi, h('section.to.xep', h('div.tieu', h('h2', `${tongEm} học sinh` + (nhieu ? `, ${k.lop.length} lớp` : '')), h('div.hang', tuDau && h('button.nut', { onclick: ev => nhap(ev, '/thi-sinh', 'học sinh', 1) }, 'Thay cả danh sách'), h('button.nut.chinh', { onclick: ev => lam(ev.target, themLop) }, 'Thêm lớp'))),
      h('p.mo', 'Một đề gán được cho nhiều lớp. Lớp thêm sau dùng chung các mã đề đã trộn, kể cả khi lớp khác đã thi xong.'),
      h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Lớp'), h('th.p', 'Số em'), h('th', 'Ca thi'), h('th'))), h('tbody', k.lop.map(l => {
        const c = caCuaLop(k, l.ten) || !k.ca_theo_lop && k.cac_ca[0];
        return h('tr', h('td', h('b', l.ten || 'Không ghi lớp')), h('td.p', l.so_em), h('td', l.so_bai ? 'Đã có điểm' : c ? 'Đã mở ca' : h('span.mo', 'Chưa mở ca')), h('td.p', !c && !l.so_bai && h('button.nut-nho.do', { type: 'button', onclick: () => boLop(l) }, 'Bỏ')));
      })))),
      nhieu && h('fieldset.chon-cac-lop', h('legend', 'Cách tổ chức'), cach(true, 'Mỗi lớp một ca riêng', 'Mỗi lớp có mã kỳ thi riêng, mở đề vào giờ của lớp đó.'), cach(false, 'Các lớp thi chung một ca', 'Mọi lớp dùng một mã, mở đề và kết thúc cùng nhau.')),
      khoa && !k.ca_theo_lop && h('p.bao', 'Ca thi đang mở. Lớp thêm bây giờ sẽ có ca riêng, không vào ca đang mở.'),
      h('div', !k.da_tron ? h('button.nut.chinh', { onclick: () => moLai(2) }, 'Tiếp: trộn đề') : (!khoa || conLop) && h('button.nut.chinh', { onclick: () => moLai(3) }, 'Tiếp: mở ca thi'))));
  }

  function veHocSinh(noi) {
    if (!trungTam && tongEm && k.truong.length === 1 && !k.de_chung) return veLop(noi);
    const nhieuTruong = !trungTam && k.truong.length > 1 && !k.mo_chung;
    thay(noi, h('section.to.xep', banKhoa(), h('div.tieu', h('h2', tongEm ? `${tongEm} học sinh` + (trungTam ? `, ${k.truong.length} trường` : '') : 'Nhập danh sách học sinh từ Excel'), !khoa && h('div.hang', h('a.nut', { href: '/api/tt/mau/thi-sinh.xlsx' }, 'Tải file mẫu'), h('button.nut' + (tongEm ? '' : '.chinh'), { onclick: ev => nhap(ev, '/thi-sinh', 'học sinh', 1) }, tongEm ? 'Nhập file khác' : 'Chọn file Excel'), !tongEm && !trungTam && h('button.nut', { onclick: ev => lam(ev.target, themLop) }, 'Lấy lớp đã nhập'))),
      !tongEm && h('p', 'Nhập số báo danh, họ tên và lớp. Học sinh nhập số báo danh và mã kỳ thi, thấy đúng họ tên và lớp thì vào thi. Cột phòng thi dùng để chia giám thị; dán được ảnh thẻ vào cột Ảnh. Một đề dùng cho nhiều lớp thì nhập từng lớp, hoặc một file có cột Lớp.'),
      nhieuTruong && h('p.bao.canh', `Danh sách có ${k.truong.length} trường. Ca thi của giáo viên dành cho một trường: bỏ cột Trường trong file, hoặc tách thành từng file. Thi chung nhiều trường thì quản trị hệ thống tạo ca thi.`),
      k.mo_chung && k.chua_co && h('p.bao.canh', `Chưa có trong hệ thống: ${k.chua_co.join(', ')}. Ghi đúng mã trường (ở mục Các trường) vào cột “Mã trường”, hoặc thêm trường đó.`),
      tongEm > 0 && h('div.cuon', h('table.b', h('thead', h('tr', h('th', 'Trường'), h('th.p', 'Số phòng'), h('th.p', 'Số em'), trungTam && h('th'))), h('tbody', k.truong.map(t => h('tr', h('td', t.ten), h('td.p', t.so_phong), h('td.p', t.so_em), trungTam && h('td.p', h('a', { href: `/phieu?ky=${k.id}&truong=${encodeURIComponent(t.ma)}`, target: '_blank' }, 'In phiếu dự thi'))))))),
      tongEm > 0 && !khoa && h('div', h('button.nut.chinh', { onclick: () => moLai(2) }, 'Tiếp: trộn đề'))));
  }

  function veTron(noi) {
    const san = hoanTat[0] && tongEm > 0, xem = h('div');
    const xemDe = async ma => { const d = await lam(null, () => api(T('/de/' + ma))); if (d) thay(xem, h('h3', { style: 'margin-bottom:8px' }, `Mã đề ${ma}`), congThuc(h('div.xem-de', d.de.cau.map((c, i) => cauXem({ ...c, tieu_chi: d.dap_an.cau[i].tieu_chi }, d.de.cau[i - 1], d.dap_an.cau[i].dung))))); };
    const ma = Array.from({ length: k.so_ma_de }, (_, i) => String(k.ma_de_dau + i));
    thay(noi, h('section.to.xep', banKhoa(), h('h2', 'Trộn đề'),
      h('p', `Tạo ${k.so_ma_de} mã đề, từ ${ma[0]} đến ${ma.at(-1)}. Câu hỏi đảo trong từng phần, phương án đảo trong từng câu; các em ngồi liền số báo danh nhận mã đề khác nhau.`),
      !san && h('p.bao.canh', !k.so_cau ? 'Chưa có câu hỏi. Quay lại bước 1.' : k.loi_cau_hoi.length ? 'Đề còn chỗ cần sửa. Quay lại bước 1.' : 'Chưa có danh sách học sinh. Quay lại bước 2.'),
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
    { ten: 'Soạn đề', xong: hoanTat[0], ve: noi => veSoan(noi, { k, khoa, moLai, cauXem, ...them }) }, { ten: 'Học sinh', xong: hoanTat[1], ve: veHocSinh }, { ten: 'Trộn đề', xong: hoanTat[2], ve: veTron },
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

// them: cột thêm ở cuối, dạng [tiêu đề, hàm vẽ ô].
export function bangDiem(ds, coTruong, them) {
  return h('div.cuon', { style: 'max-height:62vh;overflow:auto' }, h('table.b.dinh', h('thead', h('tr', ['SBD', 'Họ và tên', 'Lớp', coTruong && 'Trường', 'Phòng', 'Mã đề'].filter(Boolean).map(x => h('th', x)), h('th.p', 'Điểm'), h('th.p', 'Cảnh báo gian lận'), them && h('th', them[0]))),
    h('tbody', ds.map(x => h('tr', h('td.so', x.sbd), h('td', x.ho_ten), h('td', x.lop), coTruong && h('td', x.truong), h('td', x.phong), h('td', x.ma_de), h('td.p', h('b', x.diem == null ? 'Chưa có' : x.vang ? 'Vắng' : diem(x.diem)), x.cho_cham > 0 && !x.vang && h('div.mo.nho', `chờ chấm ${x.cho_cham} câu`)), h('td.p' + (x.vi_pham ? '.do' : ''), x.vi_pham || ''), them && h('td', them[1](x)))))));
}
