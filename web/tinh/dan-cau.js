// Hộp “Nhập câu hỏi từ Word/Excel”: dán câu hỏi chép từ Word, Excel, gõ tay hoặc chọn file; xem trước, đặt điểm rồi mới nhập.
import { h, thay, api, mach, chep, congThuc, chonFile, diem as soDiem } from './chung.js';
import { docHinh, LOAI } from './soan-cau.js';

const MAU = [
  ['Thực hành', `Câu 1 [TH]: Soạn thông báo Hội khỏe Phù Đổng bằng Word.
a) Gõ nội dung thông báo theo mẫu.
b) Định dạng tiêu đề và chèn một hình minh họa.
Nộp bài: Word (.docx)
Tiêu chí chấm:
a) Gõ đúng nội dung yêu cầu | 1
b) Căn giữa tiêu đề | 0,5
b) Có chữ in đậm | 0,5
b) Chèn được hình ảnh | 0,5`, 'Dòng “Nộp bài” ghi: Word, Excel, PowerPoint, PDF, Hình ảnh, Scratch, Python, Liên kết, hoặc Chấm trực tiếp. Mỗi tiêu chí một dòng, điểm đứng sau dấu |. Câu chỉ có một nhiệm vụ thì bỏ các dòng a), b).'],
  ['Tự luận', `Câu 1 [TL]: Nêu hai cách giữ an toàn mật khẩu.
Các ý chấm:
Ý 1: Không chia sẻ mật khẩu cho người khác | 0,5
Ý 2: Đặt mật khẩu dài, khó đoán | 0,5
Gợi ý đáp án: Chấp nhận cách diễn đạt khác nếu đúng ý.`, 'Mỗi ý một dòng, điểm đứng sau dấu |. Điểm của câu bằng tổng các ý. Hướng dẫn chấm viết liền như “Lập hệ 1. Giải đúng 0,5.” cũng tự tách thành từng ý, nếu cộng lại khớp điểm của câu.'],
  ['4 đáp án', `Câu 1: Thiết bị nào sau đây là thiết bị vào?
A. Màn hình
B. Bàn phím
C. Loa
D. Máy in
Đáp án: B`, 'Không ghi dòng “Đáp án” cũng được, nếu phương án đúng đã gạch chân hoặc tô màu trong Word.'],
  ['Đúng/Sai', `Câu 1: Máy tính cần hệ điều hành để hoạt động.
A. Đúng
B. Sai
Đáp án: A

Câu 2: Cho các phát biểu về mật khẩu.
a) Nên dùng ngày sinh làm mật khẩu.
b) Nên đổi mật khẩu khi nghi bị lộ.
Đáp án: S, Đ`, 'Câu 1 là một phát biểu. Câu 2 có nhiều ý, chấm từng ý.'],
  ['Trả lời ngắn', `Câu 1: Thủ đô của Việt Nam là gì?
Đáp án: Hà Nội`, 'Chấp nhận nhiều cách viết thì ngăn bằng dấu |, ví dụ: Hà Nội | Thủ đô Hà Nội.'],
  ['Excel', `1 + 1 bằng mấy?\t1\t2\t3\t4\tB
Nước sôi ở 100°C\tĐúng\tSai\tA
Thủ đô của Việt Nam là gì?\tHà Nội`, 'Chép các cột liên tiếp: câu hỏi, các đáp án, đáp án đúng. Câu thực hành thì dùng file mẫu Excel và chép cả dòng tiêu đề.'],
];

const thoat = s => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
const KHOI = /^(P|DIV|LI|H[1-6]|UL|OL|SECTION|ARTICLE|BLOCKQUOTE|PRE|DT|DD|DL|FIGURE|HEADER|FOOTER|MAIN|TR|TBODY|THEAD)$/;
const HINH = /^data:image\/(png|jpeg|gif);base64,[A-Za-z0-9+/=]+$/;

// Màu chữ dạng rrggbb; chữ đen, xám và màu mặc định thì trả về rỗng.
function mauChu(s) {
  const o = document.createElement('i'); o.style.color = s;
  const m = /^rgba?\((\d+), (\d+), (\d+)/.exec(o.style.color) || (() => { document.body.append(o); const k = /^rgba?\((\d+), (\d+), (\d+)/.exec(getComputedStyle(o).color); o.remove(); return k; })();
  if (!m) return '';
  const [r, g, b] = m.slice(1).map(Number);
  return Math.max(r, g, b) - Math.min(r, g, b) < 60 ? '' : [r, g, b].map(x => x.toString(16).padStart(2, '0')).join('');
}

function kieuCua(e, k) {
  const s = e.style || {}, r = { ...k }, t = e.tagName;
  if (t === 'B' || t === 'STRONG') r.b = 1; if (t === 'I' || t === 'EM') r.i = 1; if (t === 'U' || t === 'INS') r.u = 1;
  if (t === 'SUP') { r.sup = 1; r.sub = 0; } if (t === 'SUB') { r.sub = 1; r.sup = 0; } if (t === 'MARK') r.mark = 1;
  if (s.fontWeight) r.b = s.fontWeight === 'bold' || +s.fontWeight >= 600 ? 1 : 0;
  if (s.fontStyle) r.i = s.fontStyle === 'italic' ? 1 : 0;
  const d = s.textDecorationLine || s.textDecoration || '';
  if (/underline/.test(d)) r.u = 1; else if (/none/.test(d)) r.u = 0;
  if (s.verticalAlign === 'super') r.sup = 1; else if (s.verticalAlign === 'sub') r.sub = 1; else if (s.verticalAlign === 'baseline') r.sup = r.sub = 0;
  const nen = s.backgroundColor || (/^(yellow|lime|aqua|cyan|fuchsia|red)/.exec(s.background) || [])[0];
  if (nen && mauChu(nen)) r.mark = 1;
  const mau = s.color || (t === 'FONT' && e.getAttribute('color'));
  if (mau) r.mau = mauChu(mau);
  return r;
}
const boc = (s, k) => {
  if (!s.trim()) return s;
  for (const t of ['b', 'i', 'u', 'sup', 'sub', 'mark']) if (k[t]) s = `<${t}>${s}</${t}>`;
  return k.mau ? `<c ${k.mau}>${s}</c>` : s;
};

// Đọc nội dung thành các khối: { d: [dòng, …] } hoặc { b: [[ô, …], …] }. trongO: đang đọc bên trong một ô bảng.
function docKhoi(goc, trongO) {
  const ra = [];
  let mo = false;
  const them = s => { if (!mo) { if (!ra.at(-1)?.d) ra.push({ d: [] }); ra.at(-1).d.push(''); mo = true; } const d = ra.at(-1).d; d[d.length - 1] += s; };
  const dong = () => { mo = false; };
  const di = (n, k) => {
    for (const c of n.childNodes) {
      if (c.nodeType === 3) { const s = c.data.replace(/[\r\n]+/g, ' ').replace(/\u00a0/g, ' '); if (s && (mo || s.trim())) them(boc(thoat(s), k)); continue; }
      if (c.nodeType !== 1 || /^(STYLE|SCRIPT|META|LINK|TITLE|TEMPLATE|HEAD)$/.test(c.tagName) || c.hidden) continue;
      if (c.tagName === 'BR') { if (!mo) them(''); dong(); continue; }
      if (c.tagName === 'IMG') { if (HINH.test(c.src)) them(`<img src="${c.src}">`); else thieuHinh = true; continue; }
      if (c.tagName === 'TABLE' && !trongO) {
        dong();
        ra.push({ b: [...c.rows].map(r => [...r.cells].flatMap(o => [docKhoi(o, true).flatMap(x => x.d).join('<br>'), ...Array(Math.min(19, Math.max(0, o.colSpan - 1))).fill('')])) });
        continue;
      }
      if (KHOI.test(c.tagName)) {
        dong();
        if (c.tagName === 'LI') { const s = soDauDong(c); if (s) them(s + ' '); }
        di(c, kieuCua(c, k)); dong();
      } else { if (c.tagName === 'TD' || c.tagName === 'TH') dong(); di(c, kieuCua(c, k)); }
    }
  };
  di(goc, {});
  return ra;
}
let thieuHinh = false; // trình duyệt không cho đọc hình chép kèm chữ từ Word

function soDauDong(li) {
  const ds = li.parentElement; if (ds?.tagName !== 'OL') return '';
  const i = (ds.start || 1) + [...ds.children].filter(x => x.tagName === 'LI').indexOf(li), kieu = li.style.listStyleType || ds.style.listStyleType || { a: 'lower-alpha', A: 'upper-alpha' }[ds.type] || '';
  return /lower-(alpha|latin)/.test(kieu) ? String.fromCharCode(96 + i) + ')' : /upper-(alpha|latin)/.test(kieu) ? String.fromCharCode(64 + i) + '.' : i + '.';
}

const veKhoi = ds => ds.map(k => k.b ? `<table><tbody>${k.b.map(r => `<tr>${r.map(o => `<td>${hienMau(o)}</td>`).join('')}</tr>`).join('')}</tbody></table>` : k.d.map(d => `<div>${hienMau(d) || '<br>'}</div>`).join('')).join('');
const hienMau = s => s.replace(/<c ([0-9a-f]{6})>/g, '<span style="color:#$1">').replace(/<\/c>/g, '</span>');

function tuChuThuong(s) {
  const d = s.replace(/\r\n?/g, '\n').replace(/\n+$/, '').split('\n'), co = d.filter(x => x.trim());
  if (co.length && co.every(x => x.includes('\t')) && !co.some(x => /^\s*(câu|bài)\s*\d/i.test(x))) return [{ b: co.map(x => x.split('\t').map(thoat)) }];
  return [{ d: d.map(thoat) }];
}

function khungDan() {
  const o = h('div.o-soan.o-dan', { contenteditable: 'true', role: 'textbox', 'aria-multiline': 'true', 'aria-label': 'Khung dán câu hỏi', spellcheck: 'false', 'data-goi-y': 'Dán câu hỏi vào đây (Ctrl + V)' });
  const luuY = h('p.bao.canh', { hidden: true, role: 'status' });
  const lenh = (l, v) => { o.focus(); document.execCommand(l, false, v); trong(); };
  const trong = () => { o.classList.toggle('chua-co', !o.textContent.trim() && !o.querySelector('img, table')); };
  const nhanHinh = async t => { try { lenh('insertHTML', `<img src="${await docHinh(t)}">`); } catch (e) { mach(e.message, true); } };
  o.addEventListener('input', trong);
  o.addEventListener('drop', ev => ev.preventDefault());
  o.addEventListener('paste', ev => {
    ev.preventDefault();
    const cb = ev.clipboardData, web = cb.getData('text/html'), chu = cb.getData('text/plain'), tep = [...cb.files].find(f => f.type.startsWith('image/'));
    if (tep && !chu.trim()) return nhanHinh(tep);
    thieuHinh = false;
    let ds = web ? docKhoi(new DOMParser().parseFromString(web, 'text/html').body) : [];
    if (!ds.length) ds = tuChuThuong(chu);
    luuY.hidden = !thieuHinh;
    luuY.textContent = 'Hình trong Word không chép kèm chữ được. Chép riêng từng hình rồi dán vào đúng chỗ, hoặc bấm “Chọn file” để nhập cả file Word.';
    lenh('insertHTML', veKhoi(ds));
  });
  const nut = (chu, ten, viec, lop = '') => h('button' + lop, { type: 'button', title: ten, 'aria-label': ten, onmousedown: ev => ev.preventDefault(), onclick: viec }, chu);
  const chonHinh = async () => { const [f] = await chonFile('image/png,image/jpeg,image/gif,image/webp'); if (f) nhanHinh(f); };
  const e = h('div.khoi-soan', h('div.cong-cu', { role: 'toolbar', 'aria-label': 'Định dạng' },
    nut(h('b', 'B'), 'Đậm', () => lenh('bold')), nut(h('i', 'I'), 'Nghiêng', () => lenh('italic')), nut(h('u', 'U'), 'Gạch chân', () => lenh('underline')),
    nut(['x', h('sup', '2')], 'Chỉ số trên', () => lenh('superscript')), nut(['x', h('sub', '2')], 'Chỉ số dưới', () => lenh('subscript')),
    nut('Hình', 'Chèn hình', chonHinh, '.chu'), nut('Xóa hết', 'Xóa nội dung trong khung', () => { o.focus(); document.execCommand('selectAll'); document.execCommand('delete'); luuY.hidden = true; trong(); }, '.chu')), o);
  trong();
  return Object.assign(e, { luuY, doc: () => docKhoi(o), dat: s => { o.innerHTML = veKhoi(tuChuThuong(s)); trong(); }, nham: () => o.focus(), trong: () => o.classList.contains('chua-co') });
}

// Phần đặt điểm lúc xem trước: một ô chung cho nhiều câu và một ô riêng ở góc mỗi câu.
// cu: điểm đã đặt ở lần đọc trước, giữ lại khi giáo viên quay ra sửa chữ rồi đọc lại.
function khungDiem(ds, cu, thang10) {
  const dung = x => x >= .25 && x <= 100 && Number.isInteger(x * 4);
  const o = ds.map((c, i) => c.tieu_chi?.length ? null : h('input', { type: 'number', min: .25, max: 100, step: .25, inputmode: 'decimal', 'aria-label': `Điểm câu ${c.so}`, value: cu[i]?.nd === c.nd ? cu[i].diem : c.diem, oninput: () => tinh() }));
  const nhac = o.map(e => e && h('small.con-loi', { hidden: true }, 'Từ 0,25, theo bước 0,25'));
  const diemCau = i => o[i] ? +o[i].value : ds[i].diem;
  const hop1 = i => !o[i] || diemCau(i) === ds[i].diem || dung(diemCau(i));
  const tong = h('b'), loai = [...new Set(ds.filter((_, i) => o[i]).map(c => c.loai))];
  const tinh = () => { o.forEach((e, i) => { if (e) { e.classList.toggle('sai', !hop1(i)); if (nhac[i]) nhac[i].hidden = hop1(i); } }); tong.textContent = soDiem(ds.reduce((s, _, i) => s + diemCau(i), 0)); };
  const chon = loai.length > 1 && h('select.chon-lop', { 'aria-label': 'Đặt điểm cho loại câu' }, h('option', { value: '' }, 'Mọi câu'), loai.map(l => h('option', { value: l }, LOAI[l]?.[0] || l)));
  const chung = h('input', { type: 'number', min: .25, max: 100, step: .25, inputmode: 'decimal', 'aria-label': 'Điểm mỗi câu', value: ds.find((_, i) => o[i])?.diem || .25, onkeydown: ev => { if (ev.key === 'Enter') { ev.preventDefault(); apDung(); } } });
  const bao = h('small.con-loi', { role: 'alert', hidden: true }, 'Điểm từ 0,25, tăng theo bước 0,25.');
  function apDung() {
    const x = +chung.value;
    bao.hidden = dung(x);
    if (!bao.hidden) return chung.focus();
    o.forEach((e, i) => { if (e && (!chon || !chon.value || chon.value === ds[i].loai)) e.value = x; });
    tinh();
  }
  tinh();
  return {
    thanh: h('div.thanh-diem', loai.length > 0 && h('div.hang', h('label.hang', 'Điểm mỗi câu', chung), chon, h('button.nut.gon', { type: 'button', onclick: apDung }, 'Áp dụng')), h('span.tong', 'Tổng ', tong, ' điểm', thang10 && h('span.mo', ', quy về thang 10')), bao),
    o: i => o[i] ? h('label.o-diem-cau', nhac[i], o[i], 'điểm') : h('span.o-diem-cau.mo', soDiem(ds[i].diem) + ' điểm, cộng từ các ý chấm'),
    doc: () => ds.map((c, i) => ({ nd: c.nd, diem: diemCau(i) })),
    sai: () => o.find((_, i) => !hop1(i)),
  };
}

/**
 * T: hàm ghép đường dẫn của ca. soCau: số câu đang có. cauXem: hàm vẽ một câu. thang10: đề quy điểm về thang 10.
 * Trả về số câu đã nhập, hoặc null khi đóng hộp.
 */
export function moDanCau({ T, soCau, cauXem, thang10 }) {
  return new Promise(tra => {
    let mau = MAU[0], khoi = null, tep = null, so = 0, oDiem = null, diemCu = [];
    const dan = khungDan();
    const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
    const chonMau = h('div.chon-mau', { role: 'tablist', 'aria-label': 'Loại câu' }), khungMau = h('div.khung-mau');
    const veMau = () => {
      thay(chonMau, MAU.map(m => h('button', { type: 'button', role: 'tab', 'aria-selected': String(m === mau), onclick: () => { mau = m; veMau(); } }, m[0])));
      thay(khungMau, h('pre', mau[1]), h('p.mo.nho', mau[2]), h('div.hang', h('button.nut.gon', { type: 'button', onclick: () => chep(mau[1]) }, 'Chép mẫu'), h('button.nut.gon', { type: 'button', onclick: () => { if (dan.trong()) { dan.dat(mau[1]); dan.nham(); } else chep(mau[1]); } }, 'Điền mẫu vào khung')));
    };
    veMau();
    const cach = soCau > 0 && h('div.hang.cach-nhap', h('label.danh', h('input', { type: 'radio', name: 'cach', value: '1', checked: true }), h('span', `Nối vào sau ${soCau} câu đang có`)), h('label.danh', h('input', { type: 'radio', name: 'cach', value: '0' }), h('span', 'Thay cả đề')));
    const noi = () => !cach || cach.querySelector('input').checked;
    const ketQua = h('div.ket-qua-dan'), buoc1 = h('div.xep'), buoc2 = h('div.xep', { hidden: true }), cuoi = h('div.cuoi');
    const dong = k => { d.close(); tra(k); };
    const thoi = () => { if (dan.trong() && buoc2.hidden) return dong(null); hoi.hidden = false; hoi.querySelector('button').focus(); };
    const hoi = h('div.bao.canh.hang', { hidden: true, role: 'alert' }, 'Các câu hỏi này chưa nhập vào đề.', h('button.nut.gon', { type: 'button', onclick: () => dong(null) }, 'Bỏ, không nhập'), h('button.nut.gon', { type: 'button', onclick: () => { hoi.hidden = true; } }, 'Làm tiếp'));
    const lam = async (nut, viec) => { nut.disabled = true; loi.hidden = true; try { await viec(); } catch (e) { loi.textContent = e.message; loi.hidden = false; loi.scrollIntoView({ block: 'nearest' }); } nut.disabled = false; };

    const sangBuoc = n => {
      buoc1.hidden = n !== 1; buoc2.hidden = n !== 2; loi.hidden = true;
      thay(cuoi, n === 1 ? [h('button.nut', { type: 'button', onclick: thoi }, 'Hủy'), h('button.nut.chinh', { type: 'button', onclick: ev => lam(ev.currentTarget, doc) }, 'Đọc câu hỏi')]
        : [h('button.nut', { type: 'button', onclick: () => { diemCu = oDiem.doc(); sangBuoc(1); if (!tep) dan.nham(); } }, tep ? 'Quay lại' : 'Quay lại sửa'), h('button.nut.chinh', { type: 'button', onclick: ev => lam(ev.currentTarget, nhap) }, `Nhập ${so} câu vào đề`)]);
    };
    async function doc() {
      khoi = dan.doc(); tep = null;
      xemTruoc(await api(T('/dan'), { khoi }));
    }
    async function docTep() {
      const [f] = await chonFile('.docx,.xlsx'); if (!f) return;
      if (/\.(doc|xls)$/i.test(f.name)) throw new Error(`Mở “${f.name}” bằng Word hoặc Excel, chọn Lưu thành (Save As) và lưu dạng .docx hoặc .xlsx rồi nhập lại.`);
      const r = await api(T('/cau-hoi?xem=1'), bieu(f));
      tep = f; xemTruoc(r);
    }
    const bieu = (f, diem) => { const b = new FormData(); if (diem) b.append('diem', JSON.stringify(diem)); b.append('file', f); return b; };
    function xemTruoc(r) {
      const saiCau = Object.keys(r.loi).length;
      so = r.cau.length;
      oDiem = khungDiem(r.cau, diemCu, thang10);
      thay(ketQua, h('p', { role: 'status' }, h('b', `Đọc được ${so} câu.`), saiCau ? h('span.con-loi', ` ${saiCau} câu cần sửa, ghi màu đỏ bên dưới.`) : ' Không câu nào có lỗi.'), oDiem.thanh,
        r.ghi_chu.length > 0 && h('div.bao.canh', h('b', 'Cần xem lại'), h('ul.ds-canh', r.ghi_chu.slice(0, 30).map(x => h('li', x)))),
        h('div.ds-cau', r.cau.map((c, i) => h('article.the-cau' + (r.loi[c.so] ? '.sai' : ''), h('header', h('b', 'Câu ' + c.so), h('span.nhan-loai.l-' + c.loai.toLowerCase(), LOAI[c.loai]?.[0] || c.loai), oDiem.o(i)),
          r.loi[c.so] && h('ul.loi-cau', r.loi[c.so].map(x => h('li', x[0].toUpperCase() + x.slice(1)))), congThuc(cauXem(c, r.cau[i - 1]))))),
        saiCau > 0 && h('p.mo.nho', tep ? 'Sửa trong file rồi chọn lại,' : 'Sửa trong khung rồi đọc lại,', ' hoặc cứ nhập rồi sửa từng câu trong đề. Còn câu lỗi thì chưa mở kỳ thi được.'));
      sangBuoc(2); d.scrollTop = 0;
    }
    async function nhap() {
      const sai = oDiem.sai();
      if (sai) { sai.scrollIntoView({ block: 'center' }); return sai.select(); }
      const diem = oDiem.doc().map(x => x.diem);
      const r = tep ? await api(T('/cau-hoi') + (noi() ? '?noi=1' : ''), bieu(tep, diem)) : await api(T('/dan'), { khoi, luu: true, noi: noi(), diem });
      dong(r.so);
    }

    thay(buoc1, h('section.dinh-dang', h('div.dau-khung', h('h3', 'Định dạng hỗ trợ'), h('span.hang', h('a.nut.gon', { href: '/api/tt/mau/cau-hoi.docx' }, 'Tải mẫu Word'), h('a.nut.gon', { href: '/api/tt/mau/cau-hoi.xlsx' }, 'Tải mẫu Excel'))), chonMau, khungMau,
      h('p.mo.nho', 'Dán nhiều câu, nhiều loại cùng lúc đều được. Câu ghép nối thì nhập bằng file mẫu hoặc nút “Thêm câu hỏi Ghép nối”.')),
    dan, dan.luuY, h('p.mo.nho.hang', 'Có sẵn file .docx hoặc .xlsx?', h('button.nut.gon', { type: 'button', onclick: ev => lam(ev.currentTarget, docTep) }, 'Chọn file')), cach);
    thay(buoc2, ketQua);
    const d = h('dialog.rong.hop-soan.hop-dan', { 'aria-label': 'Nhập câu hỏi từ Word/Excel' }, h('form', { onsubmit: ev => ev.preventDefault() }, h('div.tieu', h('h2', 'Nhập câu hỏi từ Word/Excel')), buoc1, buoc2, loi, hoi, cuoi));
    d.addEventListener('cancel', ev => { ev.preventDefault(); thoi(); });
    d.addEventListener('close', () => d.remove());
    sangBuoc(1);
    document.body.append(d);
    d.showModal();
    dan.nham();
  });
}
