// Biên bản làm bài của từng học sinh (Mẫu số 01), khổ A4, không quá hai trang kể cả phần ký.
// Trang được chia sẵn ở đây chứ không để trình duyệt tự ngắt: có vậy mới biết chắc số trang và đánh được “Trang 1/2”.
import { h, diem, gioGiay, ngay, congThuc } from './chung.js';

const SO_TRANG = 2, RONG = 175; // mm, bề rộng phần chữ
const CACH = { tu_nop: 'ĐÃ NỘP BÀI', het_gio: 'ĐÃ NỘP BÀI (TỰ NỘP KHI HẾT GIỜ)', giam_thi: 'ĐÃ NỘP BÀI (GIÁM THỊ THU)', tu_khoa: 'ĐÃ NỘP BÀI (THU KHI KẾT THÚC KỲ THI)' };
const LOAI = { TL: 'Tự luận', TH: 'Thực hành' };
const chu = i => String.fromCharCode(65 + i), chuY = i => String.fromCharCode(97 + i), hoa = s => s.toLocaleUpperCase('vi');
const chia = (ds, n) => { const k = []; for (let i = 0; i < ds.length; i += n) k.push(ds.slice(i, i + n)); return k; };
const dungSai = x => ({ D: 'Đ', S: 'S' }[x] || '');

// ---------- Các mức thu gọn ----------
// Vừa hai trang thì in đủ. Không vừa thì lần lượt: bớt cỡ chữ và khoảng cách (chữ không nhỏ hơn 11), rút câu hỏi và hướng dẫn chấm
// (đã có trong đề), rồi mới rút bài làm. Bảng trắc nghiệm, điểm và phần ký luôn in đủ.
// co: cỡ chữ; g: độ thưa; cot: số câu mỗi hàng; de, hd, bai: số dòng tối đa; tim: tự tìm số dòng bài làm nhiều nhất còn vừa; gon: câu tự luận xếp thành bảng.
const MUC = [
  { co: 12, g: 1, cot: 14 }, { co: 11.5, g: .7, cot: 14 }, { co: 11, g: .5, cot: 14 },
  { co: 11, g: .5, cot: 14, de: 5, hd: 5 }, { co: 11, g: .5, cot: 20, de: 2, hd: 2 },
  { co: 11, g: .5, cot: 20, de: 2, hd: 2, tim: true }, { co: 11, g: .4, cot: 20, gon: true, tim: true },
  ...[10, 9, 8, 7, 6].map(co => ({ co, g: .3, cot: 20, gon: true, tim: true })),
];

// ---------- Từng phần của biên bản ----------

const nho = new Map(); // nội dung câu hỏi giống nhau ở nhiều em: vẽ công thức một lần
function doanDe(html) {
  if (!nho.has(html)) nho.set(html, congThuc(h('div.nd', { html })));
  return nho.get(html).cloneNode(true);
}
const ketQua = (c, dung) => c === null ? h('td', '—') : dung ? h('td.kq', 'Đúng') : h('td.kq.sai', 'Sai');
const diemCau = c => c.diem == null ? 'chờ chấm' : `${diem(c.diem)} / ${diem(c.toi)}`;

function luoiTN(ds, m, co, coDung) {
  const w = (RONG - 25) / m.cot, soPA = Math.max(4, ...ds.map(c => c.so_pa || 0));
  return chia(ds, m.cot).map(k => h('table.luoi', { style: `width:${25 + k.length * w}mm` }, h('colgroup', h('col', { style: 'width:12mm' }), h('col', { style: 'width:13mm' }), k.map(() => h('col'))),
    h('tbody', h('tr.dau-luoi', h('th', { colspan: 2 }, 'Câu hỏi'), k.map(c => h('th', c.so))),
      Array.from({ length: soPA }, (_, i) => h('tr', i === 0 && h('th', { rowspan: soPA }, 'Trả', h('br'), 'lời'), h('th.pa', i + 1, h('small', ` (${chu(i)})`)), k.map(c => h('td.x', c.tra_loi === chu(i) ? '×' : '')))),
      coDung && h('tr.vach', h('th', { colspan: 2 }, 'Đáp án đúng'), k.map(c => h('td', h('b', c.dung)))),
      co && h('tr.vach', h('th', { colspan: 2 }, 'Kết quả'), k.map(c => ketQua(c.tra_loi || null, c.diem >= c.toi && c.toi > 0))))));
}
// Câu có nhiều ý (đúng sai, ghép nối): mỗi ý một cột, mỗi câu một nhóm cột.
function luoiY(ds, m, co, coDung, ghep) {
  const khoi = []; let so = 99;
  for (const c of ds) { const n = c.so_y || 4; if (so + n > (m.cot > 14 ? 20 : 16)) { khoi.push([]); so = 0; } khoi.at(-1).push(c); so += n; }
  const rong = (RONG - 25) / (m.cot > 14 ? 20 : 16), y = (k, f) => k.flatMap(c => Array.from({ length: c.so_y || 4 }, (_, i) => { const o = f(c, i); if (!i) o.classList.add('moi-cau'); return o; }));
  const cua = (s, i) => { const x = s?.[i]; return x && x !== '-' ? x : ''; };
  return khoi.map(k => { const n = k.reduce((s, c) => s + (c.so_y || 4), 0);
    return h('table.luoi', { style: `width:${25 + n * rong}mm` }, h('colgroup', h('col', { style: 'width:12mm' }), h('col', { style: 'width:13mm' }), Array.from({ length: n }, () => h('col'))),
      h('tbody', h('tr.dau-luoi', h('th', { colspan: 2 }, 'Câu hỏi'), k.map(c => h('th.moi-cau', { colspan: c.so_y || 4 }, c.so))), h('tr.dau-luoi', h('th', { colspan: 2 }, 'Ý'), y(k, (c, i) => h('th', ghep ? i + 1 : chuY(i)))),
        ghep ? h('tr', h('th', { colspan: 2 }, 'Nối với'), y(k, (c, i) => h('td', cua(c.tra_loi, i) || '—')))
          : [['Đúng', 'D'], ['Sai', 'S']].map(([t, v], r) => h('tr', !r && h('th', { rowspan: 2 }, 'Trả', h('br'), 'lời'), h('th.pa', t), y(k, (c, i) => h('td.x', c.tra_loi?.[i] === v ? '×' : '')))),
        coDung && h('tr.vach', h('th', { colspan: 2 }, 'Đáp án đúng'), y(k, (c, i) => h('td', h('b', ghep ? cua(c.dung, i) : dungSai(c.dung?.[i]))))),
        coDung && h('tr.vach', h('th', { colspan: 2 }, 'Kết quả'), y(k, (c, i) => ketQua((ghep ? cua(c.tra_loi, i) : dungSai(c.tra_loi?.[i])) || null, c.tra_loi?.[i] === c.dung?.[i]))),
        co && h('tr.vach', h('th', { colspan: 2 }, 'Điểm'), k.map(c => h('td.moi-cau', { colspan: c.so_y || 4 }, diemCau(c)))))); });
}
function bangNgan(ds, m, co, coDung) {
  const coDe = !m.gon && ds.some(c => c.nd), hoac = s => (s || '').split('|').map(x => x.trim()).filter(Boolean).join(' hoặc ');
  return h('table.luoi.ngan', h('thead', h('tr.dau-luoi', h('th.so', 'Câu'), coDe && h('th', 'Câu hỏi trả lời ngắn'), h('th' + (coDe ? '.dap-ngan' : ''), 'Trả lời'), coDung && h('th' + (coDe ? '.dap-ngan' : ''), 'Đáp án đúng'), co && h('th.kq-ngan', 'Kết quả'), co && h('th.kq-ngan', 'Điểm'))),
    h('tbody', ds.map(c => h('tr', h('td', h('b', c.so)), coDe && h('td.trai', h('div', { 'data-rut': 'de' }, c.nd && doanDe(c.nd))), h('td', c.tra_loi || '—'), coDung && h('td', h('b', hoac(c.dung))), co && ketQua(c.tra_loi || null, c.diem >= c.toi && c.toi > 0), co && h('td', diemCau(c))))));
}
function baiLam(c) {
  const s = (c.tra_loi || '').trim(); if (!s) return c.loai === 'TH' ? 'Chưa nộp bài' : 'Chưa làm';
  if (c.loai !== 'TH' || /^Chấm trực tiếp/.test(s)) return s;
  const ds = s.split('\n'), lk = ds.filter(x => /^https?:/.test(x)), tep = ds.filter(x => !lk.includes(x));
  return [tep.length && 'Tệp: ' + tep.join('; '), lk.length && 'Liên kết: ' + lk.join('; ')].filter(Boolean).join('\n');
}
const cham = () => h('span.cham-cham');
function huongDan(c) {
  if (!c.tieu_chi?.length && !c.huong_dan) return null;
  const e = c.tieu_chi?.length ? h('div.hd', h('b', 'Đáp án đúng / Hướng dẫn chấm: '), c.tieu_chi.map(t => (t.y ? `Ý ${chuY(t.y - 1)}) — ` : '') + `${t.ten.replace(/[.;\s]+$/, '')}. (${diem(t.diem)}đ)`).join('; ')) : h('div.hd', h('b', 'Đáp án đúng / Hướng dẫn chấm: '), h('span', { html: c.huong_dan }));
  return congThuc(e);
}

// phan trả về các phần theo thứ tự. dinh: không để cuối trang mà tách khỏi phần sau; cat: dài thì được ngắt sang trang sau.
function phan(d, b, m) {
  const theo = l => b.cau.filter(c => c.loai === l), co = b.co_diem, dung = d.in_dap_an && co, ra = [], them = (e, x) => { if (e) ra.push({ e, ...x }); };
  const tn = theo('TN'), ds = theo('DS'), gn = theo('GN'), ngan = theo('TLN'), tay = b.cau.filter(c => LOAI[c.loai]);
  const mon = (d.mon || '').trim(), ten = (d.ten || '').trim(), coMon = mon && ten.toLocaleLowerCase('vi').includes(mon.toLocaleLowerCase('vi'));
  const luc = x => x ? `${gioGiay(x)} ${ngay(x)}` : null, dong = (a, c) => h('p', a + ': ', c || cham());
  them(h('header', h('div', h('span', d.truong || '................................'), h('b.gach', 'HỘI ĐỒNG KIỂM TRA')), h('div', h('b', 'CỘNG HÒA XÃ HỘI CHỦ NGHĨA VIỆT NAM'), h('b.gach.dai', 'Độc lập – Tự do – Hạnh phúc'), h('i', 'Mẫu số 01'))));
  them(h('div.ten-bb', h('h1', 'BIÊN BẢN LÀM BÀI KIỂM TRA'), h('h2', hoa(ten + (mon && !coMon ? ' MÔN ' + mon : '')))));
  them(h('div.tin', dong('Họ và tên', h('b', b.ho_ten)), dong('Mã đề', h('b', b.ma_de)), dong('Lớp', b.lop && h('b', b.lop)), dong('Thời gian làm bài', `${Math.round(d.thoi_luong / 60)} phút`),
    dong('Mã học sinh / SBD', b.sbd), dong('Bắt đầu', luc(b.bat_dau || d.bat_dau)), dong('Môn', mon), dong('Kết thúc', luc(b.nop_luc))));
  const khoi = (nhan, so, bang) => { them(h('p.phan-bb', nhan + ': ', h('b', so + ' câu')), { dinh: true }); for (const t of bang) them(t); };
  if (tn.length) khoi('Phần trắc nghiệm', tn.length, luoiTN(tn, m, co, dung));
  if (ds.length) khoi('Phần đúng sai', ds.length, luoiY(ds, m, co, dung));
  if (gn.length) khoi('Phần ghép nối', gn.length, luoiY(gn, m, co, dung, true));
  if (ngan.length || tay.length) them(h('h3', 'BÀI LÀM TỰ LUẬN / TRẢ LỜI NGẮN / THỰC HÀNH'), { dinh: true });
  if (ngan.length) them(bangNgan(ngan, m, co, dung), { hang: true });
  if (m.gon && tay.length) them(h('table.luoi.ngan', h('thead', h('tr.dau-luoi', h('th.so', 'Câu'), h('th', 'Bài làm học sinh'), h('th.kq-ngan.rong', 'Điểm giáo viên'), h('th.nx-ngan', 'Nhận xét'))),
    h('tbody', tay.map(c => h('tr', h('td', h('b', c.so)), h('td.trai', h('div.bai', { 'data-rut': 'bai' }, baiLam(c))), h('td', co && c.diem != null ? diemCau(c) : `...... / ${diem(c.toi)}`), h('td.trai', h('div', { 'data-rut': 'bai' }, c.nhan_xet || '')))))), { hang: true });
  else tay.forEach((c, i) => {
    them(h('p.dau-cau' + (i || ngan.length ? '.ke' : ''), h('b', `Câu ${c.so}. ${LOAI[c.loai]} (${diem(c.toi)} điểm)`)), { dinh: true });
    if (c.nd) { const e = doanDe(c.nd); e.dataset.rut = 'de'; them(e, { cat: true }); }
    them(h('p.nhan-bb', h('b', 'Bài làm học sinh:')), { dinh: true });
    them(h('div.bai', { 'data-rut': 'bai' }, baiLam(c)), { cat: true });
    if (dung) { const e = huongDan(c); if (e) { e.dataset.rut = 'hd'; them(e, { cat: true }); } }
    them(h('div.o-diem', h('p', h('b', 'Điểm giáo viên: ', co && c.diem != null ? `${diem(c.diem)} / ${diem(c.toi)}` : `.......... / ${diem(c.toi)}`)), h('p.nx', 'Nhận xét: ', c.nhan_xet || cham())));
  });
  const may = b.cau.filter(c => !LOAI[c.loai]), cong = (ds, k) => ds.reduce((s, c) => s + (c[k] || 0), 0), cho = b.cho_cham > 0;
  them(h('p.chu-giai', 'Dấu ×: phương án học sinh đã chọn. Ô trống / dấu —: chưa trả lời. Câu đúng được tính theo cách chấm của kỳ thi.'), { dinh: true });
  them(h('div.tong', co ? [may.length > 0 && h('b', `Trắc nghiệm: ${diem(cong(may, 'diem'))}/${diem(cong(may, 'toi'))} điểm`), tay.length > 0 && h('b', 'Tự luận / thực hành: ' + (tay.every(c => c.diem == null) ? 'chờ chấm' : `${diem(cong(tay, 'diem'))}/${diem(cong(tay, 'toi'))} điểm`)),
    h('b', `${cho ? 'Điểm tạm tính' : 'Điểm'}: ${diem(b.diem)} / ${d.thang_10 ? 10 : diem(b.toi)}`)] : h('b', 'Điểm: chưa công bố')), { dinh: true });
  them(h('div.cuoi-bb', h('p.cam-ket', 'Tôi xác nhận các câu trả lời trên là bài làm của tôi và đã nộp bài.'),
    h('div.ky-ten', h('div', h('b', 'HỌC SINH'), h('i', '(Ký và ghi rõ họ tên)'), h('span', b.ho_ten)), h('div', h('b', 'GIÁO VIÊN / GIÁM THỊ'), h('i', '(Ký và ghi rõ họ tên)'), h('span', d.giam_thi || ''))),
    h('p.ma-bb', `Mã bài nộp: ${b.ma_bai} · Trạng thái: ${CACH[b.nop_kieu] || 'ĐÃ NỘP BÀI'} · Thời gian trên phiếu: giờ Việt Nam.`),
    h('p.ma-bb', 'Mã đối chiếu: ', h('b', b.ma_doi), co && !cho ? '. Phiếu có điểm cuối cùng; học sinh ký một lần.' : cho ? '. Điểm tạm tính, in lại khi chấm xong.' : '. In lại khi có điểm.'),
    h('p.ma-bb.rut-gon', { hidden: true }, 'Dấu […] là chỗ in rút gọn cho vừa hai trang. Bài làm đầy đủ lưu trên máy chủ của trường.')));
  return ra;
}

// ---------- Đo và chia trang ----------

// Các chỗ được phép ngắt trong một đoạn: khoảng trắng và đầu dòng, không ngắt giữa công thức.
function choNgat(e) {
  const ds = [], di = document.createTreeWalker(e, NodeFilter.SHOW_TEXT, n => n.parentElement.closest('.katex') ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT);
  for (let n; (n = di.nextNode());) for (const k of n.data.matchAll(/\s+/g)) ds.push([n, k.index + k[0].length]);
  return ds;
}
// diem1 tìm chỗ ngắt xa nhất mà phần phía trước chưa vượt quá day (tính theo màn hình); trả về -1 nếu không có.
function choXa(e, ds, day) {
  const r = document.createRange(); let a = 0, c = ds.length - 1, kq = -1;
  while (a <= c) { const g = (a + c) >> 1; r.setStart(e, 0); r.setEnd(...ds[g]); if (r.getBoundingClientRect().bottom <= day) { kq = g; a = g + 1; } else c = g - 1; }
  return kq;
}
const caoDong = e => parseFloat(getComputedStyle(e).lineHeight) || 18;
function layPhanSau(e, [n, i]) { const r = document.createRange(); r.setStart(n, i); r.setEnd(e, e.childNodes.length); return r.extractContents(); }

// rut cắt một đoạn còn tối đa so dòng, thêm dấu […]. Trả về true nếu có cắt.
function rut(e, so) {
  const o = e.getBoundingClientRect(), dong = caoDong(e);
  if (!so) { const co = e.textContent.trim() !== ''; e.remove(); return co; }
  if (o.height <= so * dong + 2) return false;
  const ds = choNgat(e), k = choXa(e, ds, o.top + so * dong - 1);
  if (k >= 0) layPhanSau(e, ds[k]); else if (e.dataset.rut === 'bai') e.textContent = e.textContent.slice(0, 40 * so);
  e.append(' […]');
  while (k > 0 && e.getBoundingClientRect().height > so * dong + 2) { e.lastChild.remove(); const t = choNgat(e); if (t.length < 2) break; layPhanSau(e, t.at(-2)); e.append(' […]'); }
  return true;
}
function catDoan(e, day) {
  if (day - e.getBoundingClientRect().top < 2 * caoDong(e)) return null;
  const ds = choNgat(e), k = choXa(e, ds, day); if (k < 0 || k >= ds.length - 1) return null;
  const sau = e.cloneNode(false); sau.append(layPhanSau(e, ds[k])); return sau.textContent.trim() ? sau : null;
}
function catBang(e, day) {
  const ds = [...e.tBodies[0].rows], n = ds.findIndex(r => r.getBoundingClientRect().bottom > day); if (n < 1) return null;
  const sau = e.cloneNode(false); sau.append(e.tHead.cloneNode(true), h('tbody', ds.slice(n))); return sau;
}

// xep chia các phần vào từng trang; quá số trang cho phép thì thôi ngay và trả về 99.
function xep(bb, d, b, m, bai) {
  const ds = phan(d, b, m); let than;
  bb.style.setProperty('--co', m.co + 'pt'); bb.style.setProperty('--g', m.g);
  const moi = () => bb.append(h('section.trang', than = h('div.than-bb'), h('footer', h('span', [b.ho_ten, b.lop && 'Lớp ' + b.lop, 'Mã đề ' + b.ma_de].filter(Boolean).join(' · ')), h('span.so-trang'))));
  bb.replaceChildren(); moi();
  const han = { de: m.de, hd: m.hd, bai }; let coRut = false;
  if (Object.values(han).some(x => x !== undefined)) { // cắt trước cho gọn, đo ngay trên trang giấy
    than.append(...ds.map(x => x.e));
    for (const x of ds) for (const e of x.e.dataset.rut ? [x.e] : x.e.querySelectorAll('[data-rut]')) if (han[e.dataset.rut] !== undefined) coRut = rut(e, han[e.dataset.rut]) || coRut;
  }
  if (coRut || m.gon) ds.at(-1).e.querySelector('.rut-gon').hidden = false;
  than.replaceChildren();
  for (let i = 0; i < ds.length; i++) {
    const x = ds[i], day = than.getBoundingClientRect().bottom; than.append(x.e);
    if (x.e.getBoundingClientRect().bottom <= day + .5) continue;
    const sau = x.cat ? catDoan(x.e, day) : x.hang ? catBang(x.e, day) : null;
    let j = i;
    if (sau) ds.splice(j = i + 1, 0, { ...x, e: sau });
    else { while (j > 0 && ds[j - 1].dinh && ds[j - 1].e.parentNode === than) j--; if (than.firstChild === ds[j].e) return 99; }
    if (bb.children.length === SO_TRANG) return 99;
    moi(); i = j - 1; // các phần từ j trở đi được đưa sang trang mới ở những vòng sau
  }
  const n = bb.children.length;
  bb.querySelectorAll('.so-trang').forEach((e, i) => { e.textContent = `Trang ${i + 1}/${n}`; });
  return n;
}
const phanDung = bb => { const t = bb.lastChild.firstChild, o = t.getBoundingClientRect(); return (t.lastChild.getBoundingClientRect().bottom - o.top) / o.height; };

function veEm(bb, d, b) {
  const thu = (m, bai) => xep(bb, d, b, m, bai) <= SO_TRANG;
  if (thu(MUC[0])) { // chỉ lấn sang trang hai một ít thì thử gói vào một tờ
    if (bb.children.length === 2 && phanDung(bb) < .3) { for (const m of MUC.slice(1, 3)) if (xep(bb, d, b, m) === 1) return; xep(bb, d, b, MUC[0]); }
    return;
  }
  for (const m of MUC.slice(1)) {
    if (!m.tim) { if (thu(m)) return; continue; }
    let a = 1, c = 90, tot = 0; // số dòng bài làm nhiều nhất còn vừa
    while (a <= c) { const g = (a + c) >> 1; if (thu(m, g)) { tot = g; a = g + 1; } else c = g - 1; }
    if (tot) { thu(m, tot); return; }
  }
}

/** Vẽ biên bản của các em, nối vào cuối noi. bao(i) được gọi sau mỗi em để hiện tiến độ. */
export async function veBienBan(noi, d, ds, bao) {
  const nhap = h('div.nhap-bb', { 'aria-hidden': 'true' }); document.body.append(nhap); // nạp đủ phông chữ, kể cả phông công thức, rồi mới đo
  for (const b of ds) for (const c of b.cau) if (c.nd && !nho.has(c.nd)) { doanDe(c.nd); nhap.append(nho.get(c.nd).cloneNode(true)); }
  await document.fonts.ready; await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r))); await document.fonts.ready;
  nhap.remove();
  let luc = performance.now();
  for (const [i, b] of ds.entries()) {
    const bb = h('article.bb-em'); noi.append(bb); veEm(bb, d, b);
    if (performance.now() - luc > 120) { bao?.(i + 1); await new Promise(r => setTimeout(r)); luc = performance.now(); }
  }
}
