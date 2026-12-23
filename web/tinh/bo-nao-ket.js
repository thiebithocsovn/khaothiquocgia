// Sau khi thi: lớp đạt tới đâu theo từng yêu cầu cần đạt, và câu nào nên xem lại. Chỉ là thống kê, không dùng AI.
import { h, thay, api, mach, lam, hop, congThuc } from './chung.js';
import { LOAI } from './soan-cau.js';
import { MUC, chonMuc } from './bo-nao.js';

const pt = x => Math.round(x * 100) + '%';
const mau = x => x >= .7 ? '.tot' : x >= .5 ? '.vua' : '.yeu';

export async function vePhanTich(noi, { id }) {
  const k = await api(`/api/bn/ky/${id}/phan-tich`).catch(e => { if ([403, 404].includes(e.ma)) return null; throw e; });
  if (!k || !k.so_bai) return thay(noi);
  const lop = [...new Set(k.yc.flatMap(y => Object.keys(y.theo_lop)))].filter(Boolean).sort((a, b) => a.localeCompare(b, 'vi', { numeric: true }));
  const nhieuLop = lop.length > 1 && lop.length <= 12, xem = k.cau.filter(c => c.nhan_xet.length);
  const yc = [...k.yc].sort((a, b) => a.dat - b.dat);
  thay(noi, h('section.to.xep', h('div.tieu', h('h2', 'Theo yêu cầu cần đạt'), h('button.nut.gon', { onclick: () => ganDe(id, k).then(x => x && vePhanTich(noi, { id })) }, k.yc.length ? 'Sửa phần gắn' : 'Gắn yêu cầu cho các câu')),
    k.chua_gan > 0 && h('p.bao', k.yc.length ? `${k.chua_gan} câu chưa gắn yêu cầu cần đạt nên chưa có trong bảng này.` : 'Các câu trong đề chưa gắn yêu cầu cần đạt. Gắn xong sẽ thấy lớp chưa đạt yêu cầu nào.'),
    k.it_bai && k.yc.length > 0 && h('p.mo', `Mới có ${k.so_bai} bài nên số liệu chỉ để tham khảo.`),
    yc.length > 0 && h('div.cuon', h('table.b.bang-yc', h('thead', h('tr', h('th', 'Yêu cầu cần đạt, thấp nhất ở trên'), h('th', 'Câu'), h('th', 'Mức đạt'), nhieuLop && lop.map(l => h('th.p', l)))),
      h('tbody', yc.map(y => h('tr', h('td', h('span.ma-yc', y.yc), ' ', y.chu || h('i', 'không còn trong bản đồ'), h('span.mo.nho', '  ' + MUC[y.muc])), h('td', y.cau.join(', ')), h('td', h('div.thanh-dat' + mau(y.dat), h('i', { style: `width:${pt(y.dat)}` })), h('b', pt(y.dat))), nhieuLop && lop.map(l => h('td.p', y.theo_lop[l] == null ? '' : pt(y.theo_lop[l])))))))),
    yc.length > 0 && h('p.chu-nho', 'Mức đạt là phần điểm lớp giành được ở các câu và ý thuộc yêu cầu đó. Một yêu cầu chỉ có một, hai câu thì chưa đủ để kết luận.')),
  xem.length > 0 && h('section.to.xep', h('h2', 'Câu nên xem lại'), h('ul.ds-xem-lai', xem.map(c => h('li', h('b', `Câu ${c.cau}, ${LOAI[c.loai][0].toLowerCase()}`), h('span.mo', `  đúng ${pt(c.do_kho)}, độ phân biệt ${c.phan_biet.toLocaleString('vi-VN', { maximumFractionDigits: 2 })}`), h('p', c.nhan_xet.join(' ')),
    c.chon && h('p.mo.nho', 'Số em chọn: ' + ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H'].filter(x => c.chon[x] || x <= 'D').map(x => `${x}${x === c.dung ? ' (đúng)' : ''} ${c.chon[x] || 0}`).join(', ') + (c.chon[''] ? `, bỏ trống ${c.chon['']}` : ''))))),
    h('p.chu-nho', 'Số câu và chữ cái theo đề gốc ở bước Soạn đề, không theo mã đề của từng em.')));
}

// Gắn yêu cầu cần đạt cho đề có sẵn. Không đổi nội dung đề, làm được cả sau khi thi.
export async function ganDe(id, k) {
  const [{ ds, co_ai }, cau] = await Promise.all([api('/api/bn'), api(`/api/tt/ky/${id}/cau-hoi`)]);
  if (!ds.length) { hop({ ten: 'Chưa có bản đồ chương trình', nut: null, huy: 'Đóng', noiDung: [h('p', 'Tạo bản đồ ở mục Bộ não đề thi, nạp yêu cầu cần đạt, rồi quay lại đây.')] }); return null; }
  let bd = null; const gan = Object.fromEntries(cau.map(c => [c.id, c.gan || []]));
  const than = h('div.xep'), chonBD = h('select', { name: 'bd' }, ds.map(x => h('option', { value: x.id, selected: x.id === k.ban_do }, `${x.mon} ${x.lop}${x.ten ? ', ' + x.ten : ''}`)));
  const ve = () => thay(than, cau.map(c => { const g = gan[c.id], nhieu = g.length > 1; return h('div.o-gan', congThuc(h('p', h('b', `Câu ${c.so}. `), h('span', { html: c.nd }))), nhieu ? h('p.mo.nho', `Đã gắn riêng cho ${g.length} ý: ${g.map(x => x.yc).join(', ')}`)
    : h('div.y-dt', h('div', h('select.chon-yc-o', { 'aria-label': `Yêu cầu của câu ${c.so}`, onchange: ev => { gan[c.id] = ev.target.value ? [{ yc: ev.target.value, muc: g[0]?.muc || bd.yc.find(y => y.ma === ev.target.value).muc }] : []; ve(); } }, h('option', { value: '' }, 'Chưa gắn'), bd.yc.filter(y => !y.bo).map(y => h('option', { value: y.ma, selected: g[0]?.yc === y.ma }, `${y.ma}  ${y.chu.slice(0, 110)}`))), g[0] && chonMuc(g[0].muc, v => { g[0].muc = v; })))); }));
  const tai = async () => { bd = await api('/api/bn/ban-do/' + chonBD.value); ve(); };
  chonBD.addEventListener('change', () => lam(null, tai));
  await tai();
  const ai = co_ai && h('button.nut', { type: 'button', onclick: ev => lam(ev.currentTarget, async () => { const r = (await api(`/api/bn/ky/${id}/gan`, { ban_do: chonBD.value, ai: true })).gan; let n = 0; for (const [c, g] of Object.entries(r)) if (!gan[c]?.length) { gan[c] = g; n++; } ve(); mach(n ? `AI đề xuất cho ${n} câu. Thầy cô xem lại rồi lưu.` : 'AI không đề xuất thêm được câu nào.'); }) }, 'Nhờ AI đề xuất');
  return hop({ ten: 'Gắn yêu cầu cần đạt cho từng câu', nut: 'Lưu', rong: true, noiDung: [h('div.hang', h('label.o', { style: 'flex:1' }, 'Theo bản đồ', chonBD), ai), than],
    luu: () => { const con = new Set(bd.yc.map(y => y.ma)); return api(`/api/bn/ky/${id}/gan`, { ban_do: chonBD.value, gan: Object.fromEntries(Object.entries(gan).map(([c, g]) => [c, g.every(x => con.has(x.yc)) ? g : []])) }); } });
}
