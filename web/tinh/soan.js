// Trang soạn ca thi: năm khung trên một trang, tự lưu từng trường, và tự cập nhật khi cửa sổ khác
// (ở localhost hay mở từ trang chủ) sửa cùng ca thi. Mọi cửa sổ đọc ghi chung một máy chủ.
import { $, h, thay, api, mach, lam, hop, gioPhut, gioO, diem, chep, congThuc } from './chung.js';
import { hinh } from './cong.js';
import { LOAI, moSoanCau } from './soan-cau.js';
import { moDanCau } from './dan-cau.js';

const LOAI_HINH = [
  ['tai_truong', 'Kiểm tra tại trường', 'Mỗi màn hình một câu. Học sinh chuyển câu tự do và thấy câu nào chưa làm.'],
  ['', 'Cả đề trên một trang', 'Đề chia theo từng phần, phiếu trả lời nằm bên cạnh như bài thi giấy.'],
];
// Vì sao đề chỉ xem, theo tình trạng của kỳ thi.
export const VI_SAO_KHOA = {
  cho: 'Kỳ thi đang mở nên phần này chỉ xem. Muốn sửa thì đóng kỳ thi ở bước Tổ chức thi trước.',
  dang_thi: 'Kỳ thi đang diễn ra nên phần này chỉ xem.',
  xong: 'Kỳ thi đã xong nên phần này chỉ xem. Muốn dùng đề này cho kỳ thi khác thì bấm “Tạo bản sao” ở đầu trang.',
};
const PHAN = ['TN', 'DS', 'TLN', 'GN', 'TL', 'TH'];

// Việc lưu đang chạy dở. Trang khác chờ xong rồi mới đọc, để không thấy số liệu cũ.
let dangLuu = Promise.resolve();
export const choLuu = () => dangLuu;

/** Mở ca thi; còn cảnh báo thì hỏi lại. lop: chỉ mở cho các lớp này. gio: giờ thi của các ca sắp mở. Trả về true khi đã mở. */
export async function moCaThi(id, lop, gio) {
  const T = `/api/tt/ky/${id}/mo-ca`;
  try { await api(T, { lop, gio_du_kien: gio }); return true; }
  catch (e) {
    if (!e.k?.canh_bao) throw e;
    const k = await hop({ ten: 'Mở kỳ thi khi còn cảnh báo?', nut: 'Vẫn mở kỳ thi', huy: 'Quay lại sửa', noiDung: [h('p', 'Đọc kỹ các điểm sau trước khi mở:'), h('ul.ds-canh', e.k.canh_bao.map(x => h('li', x)))], luu: () => api(T, { lop, gio_du_kien: gio, xac_nhan: true }) });
    return !!k;
  }
}

// File mẫu danh sách học sinh: một file duy nhất, mọi chỗ nhập học sinh đều dùng nút và câu này.
export const CHU_MAU_HS = 'Dùng file mẫu chung gồm STT, SBD, Họ và tên, Ngày sinh, Lớp, Tên trường.';
export const nutMauHS = (lop = '') => h('a.nut' + lop, { href: '/api/tt/mau/thi-sinh.xlsx', download: 'mau-thi-sinh.xlsx' }, 'Tải file mẫu');

/** Gửi danh sách lớp vào một đề; số báo danh trùng với lớp khác thì hỏi rồi mới đổi số. Trả về true khi đã thêm. */
export async function guiLop(gui) {
  let r;
  try { r = await gui(false); }
  catch (e) {
    if (e.k?.ly_do !== 'trung_sbd') throw e;
    const ten = e.k.lop.join(', ');
    r = await hop({ ten: 'Đổi số báo danh?', nut: 'Đổi số và thêm lớp', noiDung: [h('p', `Lớp ${ten} có số báo danh trùng với lớp khác trong kỳ thi này.`), h('p', 'Chương trình ghép tên lớp vào trước số, ví dụ ', h('b', e.k.cu), ' thành ', h('b', e.k.moi), `. Học sinh lớp ${ten} vào thi bằng số mới.`)], luu: () => gui(true) });
    if (!r) return false;
  }
  mach(`Đã thêm ${r.so} học sinh`);
  return true;
}

/** Tạo bản nháp mới rồi trả về mã. */
export async function taoNhap() {
  const g = new Date(Date.now() + 864e5); g.setHours(7, 30, 0, 0);
  return (await api('/api/tt/nhap', { gio_du_kien: g.toISOString() })).id;
}

const nhanLoai = l => h('span.nhan-loai.l-' + l.toLowerCase(), LOAI[l][0]);

// cauXem: hàm vẽ một câu kèm đáp án, dùng chung với bước trộn đề.
export function veSoan(noi, { k, khoa, moLai, laLuot, lap, capDau, cauXem, quanTri }) {
  const T = d => '/api/tt/ky/' + k.id + d;
  let d = k, cau = null, vanDe = '';
  const o = []; // các ô gắn với một trường. ban: vừa gõ, chưa lưu xong; xep: đã xếp vào lượt gửi

  // ---- Lưu ----
  const tt = h('span.tt-luu', { role: 'status' });
  const datTT = (chu, lop = '') => { tt.className = 'tt-luu ' + lop; tt.textContent = chu; };
  let cho = null, chay = false, luuLuc = 0;
  const tron = (a, b) => { for (const [x, y] of Object.entries(b)) a[x] = y && typeof y === 'object' && a[x] ? tron(a[x], y) : y; return a; };
  function luu(phan) {
    cho = tron(cho || {}, phan);
    if (!chay) dangLuu = gui();
  }
  async function gui() {
    chay = true;
    while (cho) {
      const x = cho, ban = o.filter(y => y.xep); cho = null;
      ban.forEach(y => { y.ban = y.xep = false; });
      datTT('Đang lưu…');
      try { nhan(await api(T(''), x, 'PATCH')); luuLuc = Date.now(); datTT('Đã lưu lúc ' + gioPhut(luuLuc), 'duoc'); }
      catch (e) {
        if (e.ma) { mach(e.message, true); datTT('Chưa lưu được phần vừa sửa', 'hong'); await tai(true).catch(() => {}); break; }
        ban.forEach(y => { y.ban = y.xep = true; });
        cho = tron(x, cho || {}); // mất mạng: giữ lại, tự gửi khi có mạng
        datTT('Mất kết nối, sẽ tự lưu lại', 'hong');
        await new Promise(r => setTimeout(r, 2500));
        if (!laLuot()) break;
      }
    }
    chay = false;
  }
  addEventListener('beforeunload', function f(ev) { if (!laLuot()) return removeEventListener('beforeunload', f); if (cho || chay) ev.preventDefault(); });

  // ---- Ô nhập gắn với trường ----
  const goi = (duong, v) => duong.split('.').reverse().reduce((a, x) => ({ [x]: a }), v);
  function gan(e, duong, doc, ra) {
    const x = { e, doc, ban: false }; o.push(x);
    let hen;
    const loi = h('small.loi-o', { hidden: true });
    const gui = () => {
      clearTimeout(hen);
      if (!x.ban) return;
      if (!e.checkValidity()) { loi.textContent = e.validationMessage; loi.hidden = false; return; }
      loi.hidden = true; x.xep = true;
      luu(goi(duong, ra ? ra(e) : e.type === 'checkbox' ? e.checked : e.value));
    };
    e.addEventListener('input', () => { x.ban = true; clearTimeout(hen); hen = setTimeout(gui, e.type === 'checkbox' || e.tagName === 'SELECT' ? 0 : 700); dongDoi(x); });
    e.addEventListener('change', gui);
    x.loi = loi;
    dat(x);
    return e;
  }
  const dat = x => { const v = x.doc(d); if (x.e.type === 'checkbox') x.e.checked = !!v; else if (x.e.value !== String(v ?? '')) x.e.value = v ?? ''; };
  // Hai ô cùng một trường (môn thi ở hai khung) thì gõ ở ô này, ô kia đổi theo ngay.
  const dongDoi = x => o.filter(y => y !== x && y.cung && y.cung === x.cung).forEach(y => { y.e.value = x.e.value; });
  const nhap = (ten, duong, doc, t = {}, chu, ra, cung) => {
    const e = h(t.type === 'select' ? 'select' : 'input', { autocomplete: 'off', ...t, type: t.type === 'select' ? null : t.type || 'text' });
    gan(e, duong, doc, ra); o.at(-1).cung = cung;
    return h('label.o' + (t.het ? '.het' : ''), ten, e, o.at(-1).loi, chu && h('small', chu));
  };
  const danhDau = (chu, duong, doc) => h('label.danh', gan(h('input', { type: 'checkbox' }), duong, doc), h('span', chu));

  // Nhận số liệu mới của máy chủ: ô nào người dùng đang gõ dở thì không đụng vào.
  function nhan(m) {
    d = { ...d, ...m };
    o.filter(x => !x.ban && !(x.cung && o.some(y => y.ban && y.cung === x.cung))).forEach(dat);
    veTrangThai();
    capDau(d);
    if (d.van_de !== vanDe) taiCau();
  }

  // ---- Đồng bộ với cửa sổ khác ----
  async function tai(ep) {
    const m = await api(T(''));
    if (!laLuot()) return;
    const doiKhoa = m.cac_ca.length !== d.cac_ca.length || JSON.stringify(m.duyet) !== JSON.stringify(d.duyet);
    if (doiKhoa && !$('dialog[open]')) return moLai(0);
    if (ep) o.forEach(x => { x.ban = x.xep = false; });
    nhan(m);
  }
  lap(async () => {
    if (chay || cho) return;
    const r = await api(T('/dau'));
    if (!laLuot() || chay || cho) return;
    if (JSON.stringify(r.git_hub) !== JSON.stringify(d.git_hub)) { d.git_hub = r.git_hub; veNoi(); }
    if (r.dau !== d.dau) { await tai(); if (laLuot()) datTT('Vừa cập nhật từ cửa sổ khác lúc ' + gioPhut(Date.now()), 'duoc'); }
  }, 3000);

  // ---- Khung 0: đang lưu ở đâu, mở được từ trang chủ chưa ----
  const noiGH = h('div.noi-gh');
  function veNoi() {
    const g = d.git_hub;
    thay(noiGH, h('i.cham' + (g.dia_chi ? '.xanh' : ''), { 'aria-hidden': 'true' }),
      g.dia_chi ? h('span', 'Mở được từ khaothiso.vercel.app, dùng chung dữ liệu với máy này', g.tam && ' (địa chỉ tạm, đổi mỗi lần bật)') : h('span', 'Chưa mở được từ khaothiso.vercel.app vì máy này chưa có địa chỉ Internet.'),
      g.dia_chi ? h('button.nut.gon', { type: 'button', onclick: () => chep(g.link) }, 'Chép link của kỳ thi này') : quanTri ? h('a', { href: '#/may-chu' }, 'Khai địa chỉ') : h('span.mo', 'Nhờ quản trị khai ở mục Máy chủ.'));
  }

  // ---- Khung 1: sẵn sàng ----
  const dsSS = h('div.ds-ss', { role: 'status' }), soSS = h('span.vien');
  const toi = { 'cau-hoi': () => $('#k-cau').scrollIntoView({ behavior: 'smooth' }), phieu: () => $('#k-phieu').scrollIntoView({ behavior: 'smooth' }), 'thong-tin': () => $('#k-tt').scrollIntoView({ behavior: 'smooth' }), 'hoc-sinh': () => moLai(1), tron: () => moLai(2) };
  function veTrangThai() {
    const s = d.san_sang;
    const can = s.filter(x => x.kieu === 'loi').length, y = s.length - can;
    thay(dsSS, s.map(x => h('button.ss.' + x.kieu, { type: 'button', onclick: toi[x.den] }, h('b', x.kieu === 'loi' ? 'Cần làm' : 'Lưu ý'), h('span', x.chu))));
    soSS.className = 'vien ' + (can ? 'can' : y ? 'y' : ''); soSS.textContent = can ? `Còn ${can} việc cần làm` : y ? `Mở được, có ${y} lưu ý` : 'Đủ điều kiện mở';
    const n = l => d.so_loai[l] || 0, p = l => d.diem_loai[l] || 0, tn = n('TN'), tay = p('TL') + p('TH');
    thay(cauTruc, d.so_cau ? PHAN.filter(n).map((l, i) => h('span', h('b', `Phần ${['I', 'II', 'III', 'IV', 'V', 'VI'][i]}`), ` ${n(l)} câu ${LOAI[l][0].toLowerCase()}, ${diem(p(l))} điểm`)) : h('span.mo', 'Các phần của đề hiện ở đây khi có câu hỏi.'));
    thay(soPhieu, `Biên bản có đúng ${tn} câu trắc nghiệm và ${d.so_cau - tn} câu thuộc các phần khác, tự cập nhật theo đề.`);
    moTaLoai.textContent = LOAI_HINH.find(x => x[0] === (d.cai_dat.loai_hinh || ''))[2];
    thay(tong, h('p', h('b', 'Tổng điểm đề: ', diem(d.tong_diem)), h('span', 'Trắc nghiệm ', diem(d.tong_diem - tay)), h('span.tl', 'Tự luận ', diem(p('TL'))), h('span.th', 'Thực hành ', diem(p('TH'))), d.cai_dat.thang_10 && h('span.mo', '→ quy về thang 10')));
    soCau.textContent = d.so_cau;
    oTH.hidden = !n('TH') || n('TH') === d.so_cau;
  }

  // ---- Khung 2 đến 4 ----
  const cauTruc = h('div.cau-truc'), moTaLoai = h('p.mo-ta'), soPhieu = h('p.bao'), tong = h('div.tong-diem'), soCau = h('span');
  const chonLoai = h('select', { 'aria-label': 'Giao diện làm bài của học sinh' }, LOAI_HINH.map(([v, t]) => h('option', { value: v }, t)));
  gan(chonLoai, 'cai_dat.loai_hinh', x => x.cai_dat.loai_hinh || '');
  const chonGio = h('select', { 'aria-label': 'Cách tính giờ làm bài' }, h('option', { value: 'rieng' }, 'Riêng từng em, tính từ lúc em bấm “Làm bài”'), h('option', { value: 'chung' }, 'Chung cả kỳ thi, bắt đầu và hết giờ cùng lúc'));
  gan(chonGio, 'cai_dat.gio_chung', x => x.cai_dat.gio_chung ? 'chung' : 'rieng', e => e.value === 'chung');
  const chonTH = h('select', { 'aria-label': 'Cách làm phần thực hành' }, h('option', { value: 'sau' }, 'Nộp phần trắc nghiệm xong mới mở phần thực hành'), h('option', { value: 'chung' }, 'Làm chung, lúc nào làm thực hành cũng được'));
  gan(chonTH, 'cai_dat.thuc_hanh_chung', x => x.cai_dat.thuc_hanh_chung ? 'chung' : 'sau', e => e.value === 'chung');
  const oTH = h('label.o', 'Phần thực hành', chonTH, h('small', 'Nộp xong mới mở: học sinh không xem trước được đề thực hành và không sửa lại phần đã nộp. Giờ làm bài tính chung cho cả hai phần.'));
  const khung = (id, ten, phu, ...con) => h('section.to.khung-soan', { id }, h('div.dau-khung', h('h2', ten), phu), con);
  const so = e => +e.value;

  const kSS = khoa ? null : khung('k-ss', 'Kiểm tra trước khi mở kỳ thi', soSS, dsSS, h('p.chu-nho', 'Bấm vào từng dòng để tới chỗ cần điền. Đủ các việc “Cần làm” thì mở được kỳ thi; các mục “Lưu ý” sẽ được hỏi lại lúc mở.'));
  const kLoai = khung('k-loai', 'Giao diện và cấu trúc đề', null, h('label.o', 'Giao diện làm bài của học sinh', chonLoai), moTaLoai, cauTruc, oTH);
  const kTT = khung('k-tt', 'Thông tin chung', null, h('div.luoi-o',
    nhap('Tên kỳ thi', 'ten', x => x.ten, { required: true, maxlength: 200 }), nhap('Thời gian làm bài (phút)', 'phut', x => x.thoi_luong / 60, { type: 'number', min: 1, max: 360, required: true }, null, so),
    nhap('Thời gian mở thi', 'gio_du_kien', x => gioO(x.gio_du_kien), { type: 'datetime-local', required: true, het: true }, 'Giờ dự kiến, in trên phiếu dự thi. Đề chỉ mở khi thầy cô bấm mở ở bước Tổ chức thi.', e => new Date(e.value).toISOString()),
    h('label.o.het', 'Cách tính giờ làm bài', chonGio, h('small', 'Riêng từng em: em vào sau vẫn đủ thời gian làm bài. Chung cả kỳ thi: em vào sau hết giờ cùng lúc với cả kỳ thi.')),
    nhap('Môn thi', 'mon', x => x.mon, { maxlength: 100, placeholder: 'Ví dụ: Toán 8' }, null, null, 'mon'),
    h('div.luoi-o.hep', nhap('Số mã đề', 'so_ma_de', x => x.so_ma_de, { type: 'number', min: 1, max: 48, required: true }, null, so), nhap('Mã đề đầu tiên', 'ma_de_dau', x => x.ma_de_dau, { type: 'number', min: 1, max: 9000, required: true }, null, so))));
  const kPhieu = khung('k-phieu', [hinh('in'), 'Biên bản làm bài'], null,
    h('p.mo-ta', 'Mỗi học sinh một biên bản khổ A4 theo Mẫu số 01, không quá 2 trang kể cả phần ký: thông tin học sinh, bảng trả lời, đáp án, bài tự luận và thực hành, điểm, chữ ký. Bài làm quá dài thì được in rút gọn, bản đầy đủ vẫn lưu trên máy chủ.'), soPhieu,
    h('div.luoi-o', nhap('Tên trường', 'cai_dat.phieu.truong', x => x.cai_dat.phieu?.truong, { maxlength: 120, placeholder: k.truong_in || 'Tên trường in trên biên bản' }),
      nhap('Môn kiểm tra', 'mon', x => x.mon, { maxlength: 100, placeholder: 'Ví dụ: Toán 8' }, null, null, 'mon'),
      nhap('Họ và tên giám thị', 'cai_dat.phieu.giam_thi', x => x.cai_dat.phieu?.giam_thi, { maxlength: 120, het: true, placeholder: 'Nhập họ và tên giám thị để in trên biên bản' })),
    danhDau('Tự động in tại máy giáo viên khi nhận bài nộp', 'cai_dat.phieu.tu_in', x => x.cai_dat.phieu?.tu_in),
    danhDau('In đáp án đúng, kết quả từng câu và hướng dẫn chấm', 'cai_dat.phieu.in_dap_an', x => x.cai_dat.phieu?.in_dap_an),
    danhDau('In nội dung câu hỏi tự luận, thực hành và trả lời ngắn', 'cai_dat.phieu.in_cau_hoi', x => x.cai_dat.phieu?.in_cau_hoi),
    h('p.chu-nho', 'Bật trạm in trên máy giáo viên trước giờ thi, ở bước Tổ chức thi. Máy học sinh chỉ nộp bài; giáo viên có thể in lại ở bước Kết quả. Nếu các học sinh khác còn thi, thầy cô có thể bỏ chọn in đáp án đúng. Câu tự luận, thực hành để trống ô điểm cho đến khi chấm xong. Hướng dẫn chấm chỉ được in sau khi kỳ thi kết thúc.'));

  // ---- Khung 5: câu hỏi ----
  const dsCau = h('div.ds-cau'), veRoi = new Map();
  async function taiCau() {
    const v = d.van_de; vanDe = v;
    try { const x = await api(T('/cau-hoi')) || []; if (!laLuot() || v !== vanDe) return; cau = x; veCau(); }
    catch (e) { vanDe = ''; thay(dsCau, h('p.bao.loi', e.message)); }
  }
  const viecCau = async (than, xong) => { const m = await api(T('/cau'), than); if (xong) mach(xong); nhan(m); };
  function theCau(c, truoc) {
    const nut = (chu, viec, lop = '') => h('button.nut-nho' + lop, { type: 'button', onclick: viec }, chu);
    return h('article.the-cau', { 'data-id': c.id }, h('header', h('b', 'Câu ' + c.so), nhanLoai(c.loai), h('span.mo', diem(c.diem) + ' điểm'),
      !khoa && h('div.viec', c.so > 1 && nut('Lên', ev => lam(ev.target, () => viecCau({ viec: 'chuyen', id: c.id, buoc: -1 }))), c.so < cau.length && nut('Xuống', ev => lam(ev.target, () => viecCau({ viec: 'chuyen', id: c.id, buoc: 1 }))),
        nut('Nhân đôi', ev => lam(ev.target, () => viecCau({ viec: 'chep', id: c.id }, 'Đã nhân đôi câu ' + c.so))), nut('Sửa', () => soan(c.loai, c), '.dam'),
        nut('Xóa', () => hop({ ten: `Xóa câu ${c.so}?`, nut: 'Xóa', noiDung: [h('p', 'Câu bị xóa khỏi đề và không lấy lại được.')], luu: () => viecCau({ viec: 'xoa', id: c.id }, 'Đã xóa câu') }), '.do'))), congThuc(cauXem(c, truoc)));
  }
  function veCau() {
    const con = new Set();
    const ds = cau.map((c, i) => {
      const khoaVe = `${c.id}.${c.lan}.${c.so}.${c.so === cau.length}.${c.dan === cau[i - 1]?.dan}`; con.add(khoaVe);
      if (!veRoi.has(khoaVe)) veRoi.set(khoaVe, theCau(c, cau[i - 1]));
      return veRoi.get(khoaVe);
    });
    for (const x of veRoi.keys()) if (!con.has(x)) veRoi.delete(x);
    thay(dsCau, ds.length ? ds : h('div.trong-cau', khoa ? 'Đề không có câu hỏi nào.' : 'Chưa có câu hỏi nào. Nhấn “Thêm câu hỏi” để bắt đầu.'));
  }
  async function soan(loai, c) {
    const k = await moSoanCau({ loai, cau: c, luu: (x, ep) => viecCau({ viec: 'luu', cau: x, ep }, c ? 'Đã lưu câu ' + c.so : 'Đã thêm câu hỏi') });
    if (k?.tiep) return soan(loai);
    if (k && !c) requestAnimationFrame(() => setTimeout(() => dsCau.lastElementChild?.scrollIntoView({ block: 'nearest', behavior: 'smooth' }), 300));
  }
  async function nhapDan() {
    const n = await moDanCau({ T, soCau: d.so_cau, cauXem, thang10: d.cai_dat.thang_10 });
    if (n) { await tai(); datTT('Đã lưu lúc ' + gioPhut(Date.now()), 'duoc'); mach(`Đã nhập ${n} câu hỏi`); }
  }
  const them = (chu, loai, lop = '') => h('button.nut.gon' + lop, { type: 'button', onclick: () => soan(loai) }, h('span', { 'aria-hidden': 'true' }, '+'), chu);
  const kCau = h('section.khung-cau', { id: 'k-cau' }, h('div.dau-cau', h('div', h('h2', 'Danh sách câu hỏi (', soCau, ')'), tong,
    h('p.xanh', 'Điểm mỗi câu/ý chấm từ 0,25đ, tăng theo bước 0,25đ'),
    danhDau('Quy tổng điểm về thang 10', 'cai_dat.thang_10', x => x.cai_dat.thang_10), danhDau('Làm tròn điểm tổng về số nguyên', 'cai_dat.lam_tron', x => x.cai_dat.lam_tron)),
  !khoa && h('div.nut-cau', them('Thêm câu Tự luận', 'TL', '.tim-nhat'), them('Thêm bài Thực hành', 'TH', '.xanh-nhat'), h('button.nut.gon', { type: 'button', onclick: nhapDan }, hinh('tai'), 'Nhập từ Word/Excel'),
    them('Thêm câu hỏi Ghép nối', 'GN'), them('Thêm câu hỏi Trả lời ngắn', 'TLN'), them('Thêm câu hỏi Đúng/Sai', 'DS'), them('Thêm câu hỏi', 'TN'))), dsCau);

  thay(noi, h('div.soan',
    khoa && h('p.bao', VI_SAO_KHOA[khoa], ' Riêng khung Biên bản làm bài vẫn sửa được.'),
    h('div.thanh-luu', noiGH, tt), kSS, kLoai, kTT, kPhieu, kCau,
    h('div.hang.tiep', d.so_cau > 0 && !khoa && h('button.nut.gon.nguy', { type: 'button', onclick: () => hop({ ten: 'Xóa mọi câu hỏi?', nut: 'Xóa hết', noiDung: [h('p', `${d.so_cau} câu trong đề sẽ bị xóa và không lấy lại được.`)], luu: () => viecCau({ viec: 'xoa_het' }, 'Đã xóa mọi câu hỏi') }) }, 'Xóa mọi câu'),
      h('button.nut.chinh', { type: 'button', onclick: () => moLai(1) }, 'Tiếp: danh sách học sinh'))));
  if (khoa) for (const x of o) if (!kPhieu.contains(x.e) || x.cung === 'mon') x.e.disabled = true;
  veNoi(); veTrangThai(); taiCau();
}
