// Xem tệp học sinh nộp ngay trong trang chấm. Word và PowerPoint vẽ trong khung cách ly; Excel do máy chủ đọc ra chữ và số;
// PDF, hình, phim và tệp chữ dùng sẵn của trình duyệt. Không gửi bài ra ngoài.
import { h, thay, api, coTep } from './chung.js';

const HINH = { png: 'image/png', jpg: 'image/jpeg', jpeg: 'image/jpeg', gif: 'image/gif', webp: 'image/webp', bmp: 'image/bmp' };
const CHU = new Set(['txt', 'csv', 'md', 'py', 'html', 'htm', 'css', 'json', 'xml', 'c', 'cpp', 'h', 'java', 'pas', 'sql', 'log']);
const PHIM = new Set(['mp4', 'm4v', 'mov', 'webm']), TIENG = new Set(['mp3', 'm4a', 'wav', 'ogg']);
const MB = 1048576, GIOI_HAN = { docx: 80, pptx: 80, xlsx: 40, pdf: 150 }; // MB; lớn hơn thì mở ngay trong trang sẽ làm treo trình duyệt
const CHU_DAU = 400000; // byte đầu của tệp chữ
const quaTo = t => { const d = duoi(t), g = GIOI_HAN[d] || (d in HINH ? 150 : 0); return g && t.co > g * MB ? g : 0; };
const duoi = t => /\.([^.]+)$/.exec(t.ten)?.[1].toLowerCase() || '';
export const xemDuoc = t => { const d = duoi(t); return d in HINH || CHU.has(d) || PHIM.has(d) || TIENG.has(d) || ['docx', 'pptx', 'xlsx', 'pdf'].includes(d); };

const nho = new Map(); // giữ vài tệp vừa mở, để lật qua lật lại giữa các em không phải tải lại
async function lay(ca, t, dau) { // dau: chỉ lấy chừng này byte đầu
  if (!nho.has(t.id)) {
    const p = fetch(`/api/ca/${ca}/tep/${t.id}`, { credentials: 'same-origin', headers: dau && t.co > dau ? { Range: `bytes=0-${dau - 1}` } : {} }).then(async r => { if (!r.ok) throw new Error((await r.json().catch(() => null))?.loi || 'Chưa tải được tệp.'); return r.arrayBuffer(); });
    p.catch(() => nho.delete(t.id));
    nho.set(t.id, p); p.co = Math.min(t.co, dau || t.co);
    for (const k of [...nho.keys()].slice(0, -1)) if (nho.size > 12 || [...nho.values()].reduce((a, x) => a + x.co, 0) > 200 * MB) nho.delete(k);
  }
  return nho.get(t.id);
}

function khungCachLy(loai, b) {
  const f = h('iframe.xem-khung', { sandbox: 'allow-scripts', src: '/xem-tep', title: 'Bài làm của học sinh', referrerpolicy: 'no-referrer' });
  const xong = () => { clearTimeout(het); removeEventListener('message', nghe); };
  const nghe = ev => {
    if (ev.source !== f.contentWindow || !ev.data?.xemTep) return;
    if (ev.data.xemTep === 'san') { const c = b.slice(0); f.contentWindow.postMessage({ loai, tep: c }, '*', [c]); } else xong();
  };
  const het = setTimeout(() => { xong(); if (f.isConnected) f.replaceWith(h('p.bao.loi', { role: 'alert' }, 'Tệp này mở quá lâu. Bấm “Tải về” để mở bằng phần mềm trên máy.')); }, 45000);
  addEventListener('message', nghe);
  return f;
}

// ---- Excel ----

function bang(d) {
  const thanh = h('div.ct-o', { role: 'status' }, 'Bấm vào một ô để xem công thức.'), noi = h('div.cuon-bang'), dau = h('div.trang-tinh', { role: 'tablist', 'aria-label': 'Trang tính' });
  let chon = 0, hienCT = false;
  const coCT = d.trang.some(t => t.hang.some(r => r.some(o => o.f)));
  const cot = i => (i > 25 ? String.fromCharCode(64 + Math.floor(i / 26)) : '') + String.fromCharCode(65 + i % 26);
  const kieu = o => { const k = d.kieu[o.k || 0]; return [k.dam && 'font-weight:700', k.nghieng && 'font-style:italic', k.gach && 'text-decoration:underline', k.mau && 'color:' + k.mau, k.nen && 'background:' + k.nen, k.co && `font-size:${Math.round(k.co * 1.25)}px`, k.vien && 'border-color:#4d5c58', k.xuong && 'white-space:normal', `text-align:${k.canh || (o.s ? 'right' : 'left')}`].filter(Boolean).join(';'); };
  function ve() {
    const t = d.trang[chon];
    thay(dau, d.trang.map((x, i) => h('button', { type: 'button', role: 'tab', 'aria-selected': String(i === chon), onclick: () => { chon = i; ve(); } }, x.ten)));
    if (!t?.hang.length && !t?.hinh?.length) return thay(noi, h('p.bao', 'Trang tính này trống.'));
    const che = new Set(), gop = new Map();
    for (const [r, c, sr, sc] of t.gop || []) { gop.set(r + '.' + c, [sr, sc]); for (let i = r; i < r + sr; i++) for (let j = c; j < c + sc; j++) if (i !== r || j !== c) che.add(i + '.' + j); }
    thay(noi, t.hang.length > 0 && h('table.bang-tinh', h('colgroup', h('col', { style: 'width:38px' }), t.rong.map(w => h('col', { style: `width:${Math.round(w * 7.4 + 8)}px` }))),
      h('thead', h('tr', h('th'), t.rong.map((_, i) => h('th', cot(i))))),
      h('tbody', t.hang.map((r, i) => h('tr', h('th', i + 1), r.map((o, j) => {
        if (che.has(i + '.' + j)) return null;
        const [sr, sc] = gop.get(i + '.' + j) || [];
        return h('td' + (o.f ? '.co-ct' : ''), { style: kieu(o), rowspan: sr > 1 ? sr : null, colspan: sc > 1 ? sc : null, title: o.f || null, onclick: () => { thanh.textContent = `${cot(j)}${i + 1}: ${o.f || o.c || 'ô trống'}`; } }, hienCT && o.f ? o.f : o.c || '');
      }))))),
    t.cat && h('p.bao', 'Bảng lớn, ở đây chỉ hiện phần đầu. Tải về để xem đủ.'), (t.hinh || []).map(s => h('img.hinh-bang', { src: s, alt: 'Hình trong trang tính' })));
  }
  ve();
  return h('div.xem-bang', h('div.hang.dau-bang', dau, coCT && h('label.danh', h('input', { type: 'checkbox', onchange: ev => { hienCT = ev.target.checked; ve(); } }), h('span', 'Hiện công thức'))), coCT && thanh, noi,
    d.bieu_do?.length > 0 && h('div.cac-bieu-do', d.bieu_do.map(bieuDo), h('p.mo.nho', 'Biểu đồ được vẽ lại từ số liệu trong tệp, nên màu và cỡ chữ khác trong Excel.')));
}

const MAU = ['#2f6fb0', '#d9822b', '#3c9a5f', '#b8474b', '#7a5bb0', '#8a6d3b', '#c55a92', '#5d6d7e', '#a5a52a', '#2a9aa5'];
const LOAI_BD = { cot: 'Biểu đồ cột', thanh: 'Biểu đồ thanh ngang', duong: 'Biểu đồ đường', tron: 'Biểu đồ tròn', vung: 'Biểu đồ vùng', diem: 'Biểu đồ phân tán', khac: 'Biểu đồ loại khác' };
const svg = (t, tt, ...con) => { const e = document.createElementNS('http://www.w3.org/2000/svg', t); for (const [k, v] of Object.entries(tt)) e.setAttribute(k, v); e.append(...con.flat().filter(x => x != null)); return e; };
const soGon = x => (Math.abs(x) >= 1e6 ? +(x / 1e6).toFixed(1) + ' tr' : +x.toFixed(2)).toLocaleString('vi-VN');

function bieuDo(b) {
  const W = 520, H = 300, n = Math.max(0, ...b.chuoi.map(c => c.so.length)), chuoi = b.chuoi.filter(c => c.so.length);
  const chuThich = [b.truc_x && 'Trục ngang: ' + b.truc_x, b.truc_y && 'Trục đứng: ' + b.truc_y].filter(Boolean).join(' · ');
  const dau = h('figcaption', h('b', b.tieu_de || 'Biểu đồ không có tiêu đề'), h('span.mo.nho', LOAI_BD[b.loai] + (chuThich ? ' · ' + chuThich : '')));
  if (!n || b.loai === 'khac') return h('figure', dau, h('p.bao', 'Không vẽ lại được biểu đồ này. Tải về để xem.'));
  const nhan = i => b.nhan[i] || String(i + 1), cat = (s, k) => s.length > k ? s.slice(0, k - 1) + '…' : s;
  let ve, ten = chuoi.map((c, i) => [c.ten || (chuoi.length > 1 ? 'Dãy ' + (i + 1) : ''), MAU[i % 10]]);
  if (b.loai === 'tron') {
    const so = chuoi[0].so.map(x => Math.max(0, x)), tong = so.reduce((a, x) => a + x, 0) || 1; let g = -Math.PI / 2;
    ve = so.map((x, i) => {
      const a = g, z = g += x / tong * 2 * Math.PI, p = t => `${W / 2 + 120 * Math.cos(t)},${H / 2 + 120 * Math.sin(t)}`, giua = (a + z) / 2, mau = MAU[i % 10];
      return [x / tong > .9999 ? svg('circle', { cx: W / 2, cy: H / 2, r: 120, fill: mau }) : svg('path', { d: `M${W / 2},${H / 2}L${p(a)}A120,120 0 ${z - a > Math.PI ? 1 : 0} 1 ${p(z)}Z`, fill: mau, stroke: '#fff', 'stroke-width': 1.5 }),
        x / tong > .04 ? svg('text', { x: W / 2 + 78 * Math.cos(giua), y: H / 2 + 78 * Math.sin(giua) + 4, 'text-anchor': 'middle', fill: '#fff', 'font-weight': 600 }, (x / tong * 100).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) + '%') : null];
    });
    ten = so.map((_, i) => [nhan(i), MAU[i % 10]]);
  } else {
    const tat = chuoi.flatMap(c => c.so), cao = Math.max(0, ...tat), thap = Math.min(0, ...tat), buoc = (r => { const m = 10 ** Math.floor(Math.log10(r)); return [1, 2, 2.5, 5, 10].map(x => x * m).find(x => x >= r); })((cao - thap || 1) / 5);
    const max = Math.ceil(cao / buoc) * buoc || buoc, min = Math.floor(thap / buoc) * buoc, ngang = b.loai === 'thanh', L = ngang ? 110 : 48, R = 12, T = 10, D = 40;
    const vt = v => ngang ? L + (v - min) / (max - min) * (W - L - R) : T + (max - v) / (max - min) * (H - T - D), o = ((ngang ? H - T - D : W - L - R) / n), tam = i => (ngang ? T : L) + o * (i + .5);
    const luoi = []; for (let v = min; v <= max + buoc / 1e3; v += buoc) luoi.push(ngang ? [svg('line', { x1: vt(v), x2: vt(v), y1: T, y2: H - D, stroke: '#dfe7e4' }), svg('text', { x: vt(v), y: H - D + 16, 'text-anchor': 'middle' }, soGon(v))] : [svg('line', { x1: L, x2: W - R, y1: vt(v), y2: vt(v), stroke: '#dfe7e4' }), svg('text', { x: L - 6, y: vt(v) + 4, 'text-anchor': 'end' }, soGon(v))]);
    const thua = Math.ceil(n / (ngang ? 14 : 9));
    const nh = Array.from({ length: n }, (_, i) => i % thua ? null : ngang ? svg('text', { x: L - 6, y: tam(i) + 4, 'text-anchor': 'end' }, cat(nhan(i), 16)) : svg('text', { x: tam(i), y: H - D + 16, 'text-anchor': 'middle' }, cat(nhan(i), Math.max(4, Math.floor(o * thua / 6.4)))));
    const rong = Math.min(46, o * .74 / chuoi.length);
    ve = [luoi, nh, chuoi.map((c, k) => {
      const mau = MAU[k % 10];
      if (b.loai === 'cot' || ngang) return c.so.map((v, i) => { const s = tam(i) + (k - chuoi.length / 2) * rong, a = Math.min(vt(v), vt(0)), z = Math.abs(vt(v) - vt(0)); return svg('rect', ngang ? { x: a, y: s, width: z, height: rong - 1.5, fill: mau } : { x: s, y: a, width: rong - 1.5, height: z, fill: mau }, svg('title', {}, `${nhan(i)}: ${soGon(v)}`)); });
      const p = c.so.map((v, i) => `${tam(i)},${vt(v)}`);
      return [b.loai === 'vung' && p.length ? svg('polygon', { points: `${tam(0)},${vt(0)} ${p.join(' ')} ${tam(p.length - 1)},${vt(0)}`, fill: mau, 'fill-opacity': .28 }) : null, b.loai !== 'diem' ? svg('polyline', { points: p.join(' '), fill: 'none', stroke: mau, 'stroke-width': 2.5 }) : null,
        c.so.map((v, i) => svg('circle', { cx: tam(i), cy: vt(v), r: 3.5, fill: mau }, svg('title', {}, `${nhan(i)}: ${soGon(v)}`)))];
    }).flat()];
  }
  return h('figure', dau, svg('svg', { viewBox: `0 0 ${W} ${H}`, role: 'img', 'aria-label': `${LOAI_BD[b.loai]} ${b.tieu_de || ''}`, 'font-size': 11.5, fill: '#40524d' }, ve.flat(4)),
    ten.some(t => t[0]) && h('div.chu-giai-bd', ten.map(([t, m]) => t && h('span', h('i', { style: 'background:' + m }), t))));
}

// ---- Tệp chữ ----

function docChu(b, cat) { // cat: b chỉ là phần đầu của tệp
  const u = new Uint8Array(b);
  if (u[0] === 0xff && u[1] === 0xfe) return new TextDecoder('utf-16le').decode(u);
  try { return new TextDecoder('utf-8', { fatal: true }).decode(cat ? u.subarray(0, u.lastIndexOf(10) + 1 || u.length) : u); } catch { return new TextDecoder('windows-1258').decode(u); }
}

const boURL = []; // địa chỉ tạm của hình và PDF, nhả bớt khi mở nhiều
const taoURL = (b, type) => {
  const u = URL.createObjectURL(new Blob([b], { type })); boURL.push([u, b.byteLength]);
  while (boURL.length > 1 && (boURL.length > 16 || boURL.reduce((a, x) => a + x[1], 0) > 300 * MB)) URL.revokeObjectURL(boURL.shift()[0]);
  return u;
};
const khongXem = (ca, t, chu) => h('div.khong-xem', h('p', h('b', t.ten)), h('p', chu), h('a.nut.chinh', { href: `/api/ca/${ca}/tep/${t.id}` }, `Tải về (${coTep(t.co)})`));

// Phim và tiếng phát thẳng từ máy chủ, tải tới đâu xem tới đó nên tệp 1 GB cũng mở ngay.
function phat(ca, t, loai) {
  const e = h(loai, { controls: true, preload: 'metadata', src: `/api/ca/${ca}/tep/${t.id}?phat=1`, 'aria-label': 'Bài làm: ' + t.ten });
  e.addEventListener('error', () => e.replaceWith(khongXem(ca, t, 'Trình duyệt không phát được tệp này, thường do phim quay theo chuẩn mới (H.265). Tải về để mở bằng phần mềm xem phim.')));
  return e;
}

/** Vẽ một tệp vào noi. conDung(): còn đang xem tệp này không, để tệp tải chậm không đè lên bài của em khác. */
export async function xemTep(noi, ca, t, conDung) {
  const d = duoi(t);
  if (!xemDuoc(t)) return void thay(noi, khongXem(ca, t, d === 'sb3' ? 'Tệp Scratch chưa xem trực tiếp được. Tải về rồi mở bằng Scratch.' : ['doc', 'xls', 'ppt'].includes(d) ? 'Tệp Office kiểu cũ chưa xem trực tiếp được. Tải về để mở bằng Word, Excel hoặc PowerPoint.' : 'Loại tệp này chưa xem trực tiếp được. Tải về để mở.'));
  if (quaTo(t)) return void thay(noi, khongXem(ca, t, `Tệp này lớn quá ${quaTo(t)} MB nên không mở ngay trong trang. Tải về để mở bằng phần mềm trên máy.`));
  if (PHIM.has(d) || TIENG.has(d)) return void thay(noi, phat(ca, t, PHIM.has(d) ? 'video.xem-phim' : 'audio.xem-tieng'));
  thay(noi, h('p.mo.dang-mo', { role: 'status' }, 'Đang mở ' + t.ten + '…'));
  try {
    let e;
    if (d === 'xlsx') e = bang(await api(`/api/ca/${ca}/tep/${t.id}/bang`));
    else {
      const b = await lay(ca, t, CHU.has(d) ? CHU_DAU : 0);
      if (d === 'docx' || d === 'pptx') e = khungCachLy(d, b);
      else if (d === 'pdf') {
        if (new TextDecoder('latin1').decode(b.slice(0, 1024)).indexOf('%PDF-') < 0) throw new Error('Tệp này không phải PDF, hoặc đã hỏng.');
        e = h('iframe.xem-khung', { src: taoURL(b, 'application/pdf') + '#navpanes=0&view=FitH', title: 'Bài làm của học sinh' });
      } else if (d in HINH) { e = h('img.xem-hinh', { src: taoURL(b, HINH[d]), alt: 'Bài làm: ' + t.ten }); e.addEventListener('error', () => e.replaceWith(h('p.bao.loi', 'Hình này hỏng hoặc sai loại. Tải về để kiểm tra.'))); }
      else e = h('div', t.co > CHU_DAU && h('p.bao', 'Tệp dài, ở đây chỉ hiện phần đầu. Tải về để xem đủ.'), h('pre.xem-chu', docChu(b, t.co > b.byteLength)));
    }
    if (conDung()) thay(noi, e);
  } catch (e) { if (conDung()) thay(noi, h('p.bao.loi', { role: 'alert' }, e.message)); }
}
