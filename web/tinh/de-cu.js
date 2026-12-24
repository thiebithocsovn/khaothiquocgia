// Dùng lại đề cũ: chọn một đề đã soạn hay đã thi, chọn lớp khác, mở ca ngay. Câu hỏi và mã đề giữ nguyên, lớp mới có
// mã kỳ thi riêng, điểm của các lớp gộp về một đề. Không phải tạo bản sao.
import { $, h, thay, api, mach, hop, ngay, gioO, chonFile } from './chung.js';
import { moCaThi, guiLop } from './soan.js';
import { lopChuaMo } from './ca-thi.js';
import { hinh } from './cong.js';

const gon = s => s.toUpperCase().replace(/\s+/g, '');
export const khongDau = s => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/g, 'd').replace(/Đ/g, 'D').toLowerCase();
const daThi = x => x.soan.da_nhap > 0 || x.ca?.da_nop > 0 || ['dang_thi', 'ket_thuc', 'da_cham'].includes(x.ca?.trang_thai);

// chonDe trả về đề người dùng bấm, hoặc null. moi: lấy cả đề thi chung nhiều trường.
export async function chonDe({ ten = 'Dùng lại đề cũ', moTa = 'Chọn đề, sau đó chọn lớp sẽ thi tiếp. Câu hỏi và mã đề giữ nguyên, điểm lớp trước không đổi.', moi: caChung } = {}) {
  const moi = (await api('/api/gv/viec?het=1')).ds.filter(x => x.soan?.so_cau > 0);
  const ds = moi.filter(x => caChung || x.soan.so_truong <= 1), nhieuTruong = moi.length - ds.length;
  let chon = null;
  const bang = h('div.ds-de-cu');
  const dong = x => h('button.de-cu', { type: 'button', onclick: ev => { chon = x; ev.currentTarget.closest('dialog').querySelector('form').requestSubmit(); } },
    h('span', h('b', x.ten), h('small.mo', [x.mon, ngay(x.gio_du_kien), `${x.soan.so_cau} câu`, x.ca?.lop?.length ? 'lớp ' + x.ca.lop.filter(Boolean).join(', ') : x.so_em > 0 && `${x.so_em} học sinh`, x.chu_ten].filter(Boolean).join('  ·  '))), hinh('dong'));
  const ve = loc => {
    const tu = khongDau(loc).split(/\s+/), co = ds.filter(x => { const c = khongDau([x.ten, x.mon, x.chu_ten, x.ca?.lop?.join(' ')].join(' ')); return tu.every(y => c.includes(y)); });
    const nhom = (ten, g) => g.length > 0 && [h('h3', ten), g.slice(0, 100).map(dong), g.length > 100 && h('p.mo.nho', `Còn ${g.length - 100} đề. Gõ tên để tìm.`)];
    thay(bang, nhom('Đề đã thi', co.filter(daThi)), nhom('Đề đã soạn, chưa thi', co.filter(x => !daThi(x))), !co.length && h('p.mo', ds.length ? 'Không có đề nào khớp.' : 'Chưa có đề nào có câu hỏi. Bấm “Tạo ca thi” để soạn đề đầu tiên.'));
  };
  ve('');
  const ok = await hop({ ten, nut: null, huy: 'Đóng', noiDung: [h('p.mo', moTa),
    ds.length > 5 && h('input.tim-de', { type: 'search', placeholder: 'Tìm theo tên đề, môn hoặc lớp', 'aria-label': 'Tìm đề cũ', oninput: ev => ve(ev.target.value.trim()), onkeydown: ev => { if (ev.key === 'Enter') ev.preventDefault(); } }), bang,
    nhieuTruong > 0 && h('p.mo.nho', `${nhieuTruong} đề thi chung nhiều trường không có ở đây. Mở đề đó rồi bấm “Tạo bản sao”.`)], luu: () => { if (!chon) throw new Error('Chưa chọn đề.'); } });
  return ok && chon;
}

// chonLop hỏi lớp và giờ thi, thêm lớp vào đề rồi mở ca. Trả về true khi đã có lớp mới, null khi quay lại.
async function chonLop(x, phaiXin) {
  const T = d => `/api/tt/ky/${x.id}${d}`;
  const [k, lopCu] = await Promise.all([api(T('')), api(T('/lop-cu'))]);
  // Lớp đã có trong danh sách mà chưa mở ca. Các lớp chọn thi chung một ca thì là một mục.
  const chuaMo = k.ca_theo_lop ? lopChuaMo(k) : k.cac_ca.length || k.lop.some(l => l.so_bai) ? [] : k.lop;
  const san = chuaMo.length > 1 && !k.ca_theo_lop ? [{ ten: chuaMo.map(l => l.ten).join(', '), so_em: chuaMo.reduce((s, l) => s + l.so_em, 0), cac: chuaMo }] : chuaMo;
  const co = new Set(k.lop.map(l => gon(l.ten))), cu = lopCu.filter(l => !co.has(gon(l.lop)));
  const thiRoi = k.lop.filter(l => !chuaMo.includes(l)).map(l => l.ten || 'không ghi tên lớp');
  let tep = null, daThem = false;
  const tenTep = h('span.mo.nho'), dich = new Date(Math.ceil((Date.now() + 10 * 60_000) / 300_000) * 300_000);
  const oLop = (ten, i, l, phu, chon) => h('label.danh', h('input', { type: 'checkbox', name: ten, value: String(i), checked: chon }), h('span', h('b', l.ten ?? l.lop ?? ''), ` ${l.so_em} em`, phu && h('small.mo', ', ' + phu)));
  const layTep = async () => { const [f] = await chonFile('.xlsx'); if (f) { tep = f; tenTep.textContent = f.name; } };
  const xong = await hop({ ten: 'Lớp nào thi đề này?', nut: phaiXin ? 'Thêm lớp' : 'Mở ca thi', huy: 'Chọn đề khác', noiDung: [
    h('div.de-dang-chon', h('b', k.ten), h('span.mo.nho', [`${k.so_cau} câu`, `${k.thoi_luong / 60} phút`, thiRoi.length > 0 && `Đã mở cho: ${thiRoi.join(', ')}`].filter(Boolean).join('  ·  '))),
    san.length + cu.length > 0 && h('fieldset.chon-cac-lop', h('legend', 'Chọn lớp'),
      san.map((l, i) => oLop('san', i, { ...l, ten: l.ten || 'Không ghi lớp' }, 'đã có trong danh sách, chưa thi', true)), cu.map((l, i) => oLop('cu', i, l, `từ “${l.ten_ky}”`))),
    h('div.xep', h('p', san.length + cu.length ? 'Lớp chưa có ở trên thì nhập từ Excel. ' : 'Nhập danh sách lớp từ Excel. ', 'File cần có cột SBD, Họ và tên và Lớp.'),
      h('div.hang', h('button.nut.gon', { type: 'button', onclick: layTep }, 'Chọn file Excel'), h('a.nut.gon', { href: '/api/tt/mau/thi-sinh.xlsx' }, 'Tải file mẫu'), tenTep)),
    !phaiXin && h('label.o', 'Giờ thi của lớp', h('input', { name: 'gio', type: 'datetime-local', required: true, value: gioO(dich) }), h('small', 'Giờ dự kiến, in trên phiếu dự thi. Đề chỉ mở khi thầy cô bấm “Mở đề”.')),
  ], luu: async f => {
    const lay = (ten, ds) => [...f.querySelectorAll(`[name=${ten}]:checked`)].filter(o => !o.disabled).map(o => ds[+o.value]);
    const tu = lay('cu', cu).map(l => ({ ky: l.ky, lop: l.lop })), lop = lay('san', san).flatMap(l => (l.cac || [l]).map(y => y.ten));
    if (!tu.length && !lop.length && !tep && !daThem) throw new Error('Chưa chọn lớp nào.');
    const gio = f.gio && new Date(f.gio.value).toISOString();
    if (tu.length) {
      if (!await guiLop(doi => api(T('/gan-lop'), { tu, doi_sbd: doi }))) throw new Error('Chưa thêm lớp nào.');
      daThem = true; // file Excel bên dưới còn lỗi thì lần bấm sau không gửi lại các lớp này
      for (const o of f.querySelectorAll('[name=cu]:checked')) o.disabled = true;
    }
    if (tep) {
      const b = new FormData(); b.append('file', tep);
      if (!await guiLop(doi => api(T('/them-lop') + (doi ? '?doi_sbd=1' : ''), b))) throw new Error('Chưa thêm lớp trong file Excel.');
      tep = null; tenTep.textContent = ''; daThem = true;
    }
    return { gio, lop };
  } });
  if (!xong) return daThem || null;
  // Từ đây lớp đã nằm trong đề: vướng chỗ nào thì sang trang của đề để làm tiếp, không mất gì.
  try {
    const nay = await api(T(''));
    const lop = [...xong.lop, ...nay.lop.filter(l => !co.has(gon(l.ten))).map(l => l.ten)];
    if (!nay.da_tron) await api(T('/tron'), {});
    if (phaiXin) mach('Đã thêm lớp. Bấm “Gửi duyệt” để xin mở ca thi');
    else if (await moCaThi(x.id, lop, xong.gio)) mach(`Đã mở ca cho lớp ${lop.map(l => l || 'không ghi tên').join(', ')}`);
  } catch (e) { mach(e.message, true); }
  return true;
}

/** Chọn đề cũ cho lớp khác thi. Trả về mã kỳ thi để sang trang của đề, hoặc null khi người dùng thôi. */
export async function dungLaiDeCu(phaiXin) {
  for (;;) {
    const x = await chonDe();
    if (!x) return null;
    if (await chonLop(x, phaiXin)) return x.id;
  }
}
