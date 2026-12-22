// Trang vỏ: giữ máy chủ, dựng các “máy” (mỗi máy một khung trang), và chỉ việc tiếp theo.
import { $, h, thay, mach, hop, lam } from './tinh/chung.js';

const MAY = [
  ['trung-tam', 'Trung tâm', 'trung-tam', 'máy trung tâm'],
  ['truong', 'Trường', 'quan-tri', 'máy của trường'],
  ['giam-thi', 'Giám thị', 'giam-thi', 'máy giám thị'],
  ['hoc-sinh-1', 'Học sinh 1', 'thi', 'máy học sinh 1'],
  ['hoc-sinh-2', 'Học sinh 2', 'thi', 'máy học sinh 2'],
];
const BAN = new URL(import.meta.url).search;
const khung = {}, matMang = new Set();
let may = '', luong = null, soGoi = 0, chet = '';
const cho = new Map();

// ---------- Mở máy chủ ----------

const chuMo = (chu, tien) => { $('#mo-chu').textContent = chu; const t = $('#mo-tien'); if (tien == null) t.removeAttribute('value'); else t.value = tien; };
function hong(tieuDe, ...con) {
  chet = tieuDe;
  for (const x of ['#dau', '#viec', '#may']) $(x).hidden = true;
  $('#mo').hidden = false;
  thay($('#mo .to'), h('h1', tieuDe), con);
}
const nutMoLai = () => h('button.nut.chinh', { onclick: () => location.reload() }, 'Mở lại trang');

async function giuKhoa() { // hai thẻ cùng ghi một chỗ dữ liệu thì hỏng dữ liệu: chỉ cho một thẻ chạy
  if (!navigator.locks) return true;
  for (let i = 0; i < 15; i++) {
    const duoc = await new Promise(r => navigator.locks.request('khaothi-web', { ifAvailable: true }, k => { r(!!k); return k ? new Promise(() => {}) : undefined; }));
    if (duoc) return true;
    await new Promise(r => setTimeout(r, 200));
  }
  return false;
}

function moMayChu() {
  return new Promise((duoc, loi) => {
    luong = new Worker('may-chu.js' + BAN);
    luong.onerror = e => loi(new Error(e.message || 'không chạy được máy chủ'));
    luong.onmessage = ({ data: y }) => {
      if (y.loai === 'tra') { cho.get(y.id)?.(y.k); cho.delete(y.id); }
      else if (y.loai === 'tai') chuMo(`Đang tải phần mềm: ${(y.nhan / 1048576).toFixed(1)}${y.tong ? ' trên ' + (y.tong / 1048576).toFixed(1) : ''} MB`, y.tong ? Math.min(1, y.nhan / y.tong) : null);
      else if (y.loai === 'chay') chuMo('Đang khởi động máy chủ…');
      else if (y.loai === 'san-sang') duoc();
      else if (y.loai === 'dia-loi') mach('Trình duyệt không ghi được dữ liệu, có thể máy đã đầy: ' + y.loi, true);
      else if (y.loai === 'hong') loi(new Error(y.loi));
      else if (y.loai === 'dung' && !chet) hong('Máy chủ đã dừng', h('p', 'Bài và đề đã lưu vẫn còn. Mở lại trang để chạy tiếp.'), nutMoLai());
    };
    luong.postMessage({ loai: 'mo', wasm: new URL('khaothi.wasm.gz' + BAN, location.href).href });
  });
}
const nhoMayChu = y => new Promise(r => { const id = ++soGoi; cho.set(id, r); luong.postMessage({ ...y, id }); });

// ---------- Cho các khung trang gọi ----------

const vo = window.KHAOTHI_VO = {
  usb: [],
  async goi(m, pt, duong, dau = {}, than = null) {
    if (matMang.has(m)) { await new Promise(r => setTimeout(r, 300)); throw new TypeError('mất mạng'); }
    const k = await nhoMayChu({ loai: 'goi', may: m, pt, duong, dau, than });
    if (matMang.has(m)) throw new TypeError('mất mạng');
    if (pt !== 'GET' && !duong.startsWith('/api/ts/nhip')) setTimeout(xem, 150);
    return k;
  },
  async tai(m, duong) {
    let k; try { k = await vo.goi(m, 'GET', duong); } catch { return mach('Máy này đang mất mạng.', true); }
    if (k.ma !== 200) { let l = ''; try { l = JSON.parse(new TextDecoder().decode(k.than)).loi; } catch { /* không phải JSON */ } return mach(l || 'Chưa tải được file.', true); }
    const ten = /filename="([^"]+)"/.exec(k.dau['content-disposition'] || '')?.[1] || duong.split('/').pop();
    luuXuong(ten, k.than, k.dau['content-type']);
    if (/\.(goide|ketqua)$/.test(ten)) vo.usb = [...vo.usb.filter(f => f.name !== ten), new File([k.than], ten)];
    mach('Đã tải ' + ten);
  },
};
function luuXuong(ten, than, loai = 'application/octet-stream') {
  const u = URL.createObjectURL(new Blob([than], { type: loai }));
  h('a', { href: u, download: ten }).click();
  setTimeout(() => URL.revokeObjectURL(u), 60000);
}

class Loi extends Error { constructor(ma, k) { super(k?.loi || 'Máy chủ không trả lời.'); this.ma = ma; } }
async function api(m, duong, than) {
  const dau = {}; let b = null;
  if (than instanceof FormData) { const r = new Response(than); b = new Uint8Array(await r.arrayBuffer()); dau['content-type'] = r.headers.get('content-type'); }
  else if (than) { b = new TextEncoder().encode(JSON.stringify(than)); dau['content-type'] = 'application/json'; }
  const k = await nhoMayChu({ loai: 'goi', may: m, pt: than ? 'POST' : 'GET', duong, dau, than: b });
  if (k.ma === 200 && !k.dau['content-type']?.startsWith('application/json')) return k.than;
  const j = JSON.parse(new TextDecoder().decode(k.than));
  if (k.ma !== 200) throw new Loi(k.ma, j);
  return j;
}

// ---------- Các máy ----------

function sang(id) {
  if (!khung[id]) {
    const f = khung[id] = h('iframe', { name: id, title: MAY.find(x => x[0] === id)[1], src: `m/${MAY.find(x => x[0] === id)[2]}.html` });
    f.addEventListener('load', () => veViec());
    $('#may').append(f);
  }
  may = id;
  for (const [k, f] of Object.entries(khung)) f.hidden = k !== id;
  for (const n of $('#the').children) { const chon = n.dataset.m === id; n.setAttribute('aria-selected', chon); if (chon) n.scrollIntoView({ block: 'nearest', inline: 'center' }); }
  khung[id].contentWindow?.focus();
  veViec();
}
const trong = s => { try { const e = khung[may]?.contentDocument?.querySelector(s); return e && e.getClientRects().length ? e : null; } catch { return null; } };
const dien = (s, v) => { const e = trong(s); if (e) { e.value = v; e.dispatchEvent(new Event('input', { bubbles: true })); } };

// ---------- Việc tiếp theo ----------

let tq = null, ky = [], ma = null, bai = [], phieu = [];

async function xem() {
  try {
    tq = await api('truong', '/api/qt/tong-quan');
    const c = tq.ca.find(x => x.dang_mo);
    ky = c ? [] : (await api('trung-tam', '/api/tt/ky').catch(() => [])).filter(x => x.da_tron);
    if (c) {
      bai = (await api('truong', '/api/qt/ket-qua')).bai;
      if (phieu.ca !== c.ky_thi) {
        phieu = (await api('truong', '/api/qt/phieu')).thi_sinh; phieu.ca = c.ky_thi;
        ma = await api('trung-tam', `/api/tt/ky/${c.ky_thi}/ma`).catch(() => null); // gói từ trung tâm khác thì không có mã ở đây
      }
    }
  } catch (e) { tq = e.ma === 401 ? { ngoai: true } : null; }
  veViec();
}

const emCho = id => { // mỗi máy học sinh một em khác nhau
  const chua = bai.filter(b => b.trang_thai === 'chua_vao').map(b => b.sbd);
  const i = id === 'hoc-sinh-2' && phieu[0]?.sbd === chua[0] ? 1 : 0;
  return phieu.find(p => p.sbd === (chua[i] ?? chua[0]));
};
const doiTen = id => MAY.find(x => x[0] === id)[3];

// Trả về { chu, nut, viec } cho thẻ đang mở.
function viecTiep() {
  if (!tq) return null;
  if (tq.ngoai) return { chu: 'Đăng nhập lại ở máy của trường để tiếp tục.', o: 'truong' };
  const c = tq.ca.find(x => x.dang_mo), dangMo = c && ['cho', 'dang_thi'].includes(c.trang_thai);

  // Thẻ đang mở có ô cần điền thì giúp điền ngay.
  if (dangMo && may.startsWith('hoc-sinh') && trong('input[name=sbd]')) {
    const e = emCho(may);
    if (trong('input[name=sbd]').value && trong('input[name=ma]').value) return { chu: 'Đã điền số báo danh và mã riêng. Bấm “Vào phòng thi”.' };
    if (e) return { chu: `Đăng nhập bằng phiếu dự thi của em ${e.ho_ten}.`, nut: 'Điền giúp', viec: () => { dien('input[name=sbd]', e.sbd); dien('input[name=ma]', e.ma_rieng); } };
  }
  if (dangMo && may === 'giam-thi' && trong('select[name=phong]') && trong('input[name=ma]')) {
    const p = tq.phong?.[0];
    if (trong('input[name=ma]').value) return { chu: 'Đã điền mã phòng. Bấm “Vào phòng”.' };
    if (p) return { chu: `Mã phòng ${p.ten} do máy của trường cấp.`, nut: 'Điền giúp', viec: () => { dien('select[name=phong]', p.ten); dien('input[name=ma]', p.ma); dien('input[name=ten]', 'Giám thị mẫu'); } };
  }
  if (may === 'truong' && trong('dialog .o-ma') && !trong('dialog .o-ma').value) return { chu: 'Mã nạp gói nằm ở máy trung tâm, bước Gửi trường.', nut: 'Điền giúp', viec: dienNap };

  if (!c) return ky.length
    ? { chu: `“${ky[0].ten}” đã trộn đề xong. Nạp vào máy của trường để tổ chức thi.`, nut: 'Nạp giúp', viec: () => napGiup(ky[0].id) }
    : { chu: 'Chưa có ca thi. Dựng sẵn một ca mẫu 30 em, 10 câu Toán để chạy thử, hoặc tự soạn đề ở máy trung tâm.', nut: 'Dựng ca thi mẫu', viec: dungMau };
  const o = c.trang_thai;
  const nhap = (m, chu, xong) => {
    if (may === 'truong' && trong('.o-ma')?.value) return { chu: xong };
    return { chu, o: 'truong', ...(may === 'truong' && m && trong('.o-ma') && { nut: 'Điền giúp', viec: () => dien('.o-ma', m) }) };
  };
  if (o === 'cho') {
    const vao = bai.filter(b => b.trang_thai !== 'chua_vao').length;
    if (!vao) return { chu: 'Cho một học sinh vào phòng thi trước.', o: 'hoc-sinh-1' };
    return nhap(ma?.mo_de, `Đã có ${vao} em vào phòng thi. Nhập mã mở đề ở máy của trường.`, 'Đã điền mã mở đề. Bấm “Mở đề và bắt đầu tính giờ”.');
  }
  if (o === 'dang_thi') {
    const lam = bai.filter(b => !['chua_vao', 'da_nop', 'vang'].includes(b.trang_thai)).length, nop = bai.filter(b => b.trang_thai === 'da_nop').length;
    if (lam || !nop) return may.startsWith('hoc-sinh')
      ? { chu: 'Làm bài rồi bấm “Nộp bài”. Mở máy giám thị để xem tiến độ.', mang: true }
      : { chu: 'Đang thi. Làm bài ở máy học sinh.', o: 'hoc-sinh-1' };
    return { chu: `${nop} em đã nộp bài. Kết thúc ca thi ở máy của trường.`, o: 'truong' };
  }
  if (o === 'ket_thuc') return nhap(ma?.dap_an, 'Nhập mã mở đáp án ở máy của trường để chấm bài.', 'Đã điền mã mở đáp án. Bấm “Chấm bài”.');
  return may === 'truong' ? { chu: 'Đã chấm xong. Bấm “Xem điểm”, hoặc tải file kết quả rồi nạp ở máy trung tâm.', nut: 'Dựng ca mẫu khác', viec: dungMau } : { chu: 'Đã chấm xong. Xem điểm ở máy của trường.', o: 'truong' };
}

let chuKy = '';
function veViec() {
  const v = viecTiep(), e = $('#viec');
  const nut = v && (v.viec ? v.nut : v.o && v.o !== may ? 'Sang ' + doiTen(v.o) : '');
  const mang = v?.mang || matMang.has(may);
  const k = JSON.stringify([may, v?.chu, nut, mang, matMang.has(may)]);
  if (k === chuKy) return;
  chuKy = k; e.hidden = !v;
  if (!v) return;
  thay(e, h('span', matMang.has(may) ? 'Máy này đang mất mạng. Bài vẫn được giữ tại máy và tự gửi khi có mạng lại.' : v.chu),
    mang && h('button.nut.gon', { onclick: doiMang }, matMang.has(may) ? 'Cắm lại mạng' : 'Thử rút dây mạng'),
    nut && !matMang.has(may) && h('button.nut.gon.chinh', { onclick: async ev => { if (v.viec) await lam(ev.target, async () => v.viec()); else sang(v.o); chuKy = ''; veViec(); } }, nut));
}
function doiMang() {
  matMang.has(may) ? matMang.delete(may) : matMang.add(may);
  $(`#the [data-m="${may}"]`).classList.toggle('mat-mang', matMang.has(may));
  veViec();
}

async function dienNap() {
  const ds = (await api('trung-tam', '/api/tt/ky')).filter(x => x.da_tron);
  const ten = khung.truong.contentDocument.querySelector('dialog p')?.textContent || '';
  const k = ds.find(x => ten.includes(x.id)) || ds[0];
  if (!k) throw new Error('Trung tâm trên trang này chưa có gói đề nào.');
  const m = await api('trung-tam', `/api/tt/ky/${k.id}/ma`);
  const t = k.truong.find(x => ten.includes('_' + x.ma + '_')) || k.truong[0];
  dien('dialog .o-ma', m.nap[t.ma]);
}

async function napGiup(id) {
  const k = await api('trung-tam', '/api/tt/ky/' + id), m = await api('trung-tam', `/api/tt/ky/${id}/ma`), t = k.truong[0];
  const goi = await api('trung-tam', `/api/tt/ky/${id}/goi/${encodeURIComponent(t.ma)}`);
  const b = new FormData(); b.append('ma', m.nap[t.ma]); b.append('file', new File([goi], 'goi.goide'));
  await api('truong', '/api/qt/nap-goi', b);
  await api('truong', '/api/qt/lenh', { lenh: 'chon_ca', ca: id });
  for (const x of ['hoc-sinh-1', 'hoc-sinh-2', 'giam-thi', 'trung-tam']) khung[x]?.contentWindow.location.reload();
  mach(`Đã nạp ${t.so_em} em vào máy của trường`);
  await xem();
}
async function dungMau() {
  const c = tq?.ca?.find(x => x.dang_mo);
  if (c?.trang_thai === 'dang_thi') throw new Error('Đang có ca thi diễn ra. Kết thúc ca đó trước.');
  $('#viec span').textContent = 'Đang soạn đề, trộn 4 mã đề và nạp vào máy của trường…';
  await napGiup((await api('trung-tam', '/api/tt/mau', { so_em: 30 })).id);
  sang('hoc-sinh-1');
}

// ---------- Hộp “Thêm” ----------

const viecThem = (chu, viec) => h('button.nut', { type: 'button', onclick: ev => { ev.target.closest('dialog').close(); viec(); } }, chu);
function moThem() {
  hop({ ten: 'Thêm', nut: null, huy: 'Đóng', noiDung: [
    h('div.cot-nut', viecThem('Xem các mã của ca thi', xemMa), viecThem('Dựng thêm một ca thi mẫu', () => lam(null, dungMau)),
      viecThem('Tải bản sao toàn bộ dữ liệu', () => lam(null, saoLuu)), viecThem('Nạp lại từ bản sao', phucHoi),
      viecThem('Xóa hết, làm lại từ đầu', xoaHet), viecThem('Về trang giới thiệu', () => { location.href = '../'; })),
    h('p.mo', 'Dữ liệu chỉ nằm trong trình duyệt này. Xóa dữ liệu duyệt web là mất, nên với đề thật hãy tải bản sao và cất giữ.'),
  ] });
}

async function xemMa() {
  await xem();
  const c = tq?.ca?.find(x => x.dang_mo);
  if (!c) return mach('Chưa có ca thi nào đang mở.', true);
  const hang = (ten, so) => so && h('div.ma-hang', h('span', ten), h('b', so), h('button.nut.gon', { type: 'button', onclick: () => navigator.clipboard.writeText(so).then(() => mach('Đã chép'), () => mach('Trình duyệt không cho chép.', true)) }, 'Chép'));
  hop({ ten: 'Các mã của ca thi', nut: null, huy: 'Đóng', noiDung: [
    h('p.mo', `${c.ten}. Khi thi thật, mã mở đề và mã mở đáp án do trung tâm giữ, chỉ cấp cho trường đúng lúc.`),
    h('div', hang('Mã mở đề', ma?.mo_de), hang('Mã mở đáp án', ma?.dap_an), (tq.phong || []).map(p => hang('Mã phòng ' + p.ten, p.ma)),
      phieu.slice(0, 5).map(p => hang(`${p.ho_ten}, SBD ${p.sbd}, mã riêng`, p.ma_rieng))),
    h('p.mo', 'Các em khác xem ở máy của trường, nút In phiếu dự thi.'),
  ] });
}

const DAU_TEP = 'KHAOTHI-BAN-SAO-1\n';
async function saoLuu() {
  const ds = await nhoMayChu({ loai: 'chup' });
  const muc = JSON.stringify(ds.map(x => ({ duong: x.duong, muc: x.muc, dai: x.b.length })));
  const khoi = new Blob([DAU_TEP, String(new TextEncoder().encode(muc).length), '\n', muc, ...ds.map(x => x.b)]);
  const nen = await new Response(khoi.stream().pipeThrough(new CompressionStream('gzip'))).arrayBuffer();
  const n = new Date(), hai = x => String(x).padStart(2, '0');
  luuXuong(`BanSao_KhaoThi_${n.getFullYear()}-${hai(n.getMonth() + 1)}-${hai(n.getDate())}_${hai(n.getHours())}${hai(n.getMinutes())}.khaothi`, nen);
  hop({ ten: 'Đã tải bản sao', nut: null, huy: 'Đóng', noiDung: [h('p.bao.canh', 'File này đọc được đề và đáp án. Cất kỹ, không gửi cho người khác.')] });
}
async function docBanSao(f) {
  const b = new Uint8Array(await new Response(f.stream().pipeThrough(new DecompressionStream('gzip'))).arrayBuffer());
  const chu = (a, z) => new TextDecoder().decode(b.subarray(a, z));
  if (chu(0, DAU_TEP.length) !== DAU_TEP) throw 0;
  const x = b.indexOf(10, DAU_TEP.length), dai = +chu(DAU_TEP.length, x);
  let o = x + 1 + dai; const ds = JSON.parse(chu(x + 1, o));
  for (const t of ds) { t.b = b.slice(o, o += t.dai); if (t.b.length !== t.dai) throw 0; }
  if (o !== b.length || !ds.some(t => t.duong === '/du-lieu/cau-hinh.json')) throw 0;
  return ds;
}
function phucHoi() {
  const i = h('input', { type: 'file', onchange: async () => {
    const f = i.files[0]; if (!f) return;
    let ds; try { ds = await docBanSao(f); } catch { return mach('File này không phải bản sao của phần mềm, hoặc đã hỏng.', true); }
    hop({ ten: 'Nạp lại từ bản sao?', nut: 'Thay dữ liệu', noiDung: [h('p', f.name), h('p.bao.loi', 'Toàn bộ dữ liệu đang có trên trang này sẽ được thay bằng bản sao, không lấy lại được.')], luu: async () => {
      await xoaKho();
      const d = await moDiaIDB(), K = 65536;
      const tep = ds.map((t, n) => ({ duong: t.duong, so: n + 1, dai: t.dai, muc: t.muc, luc: Date.now() }));
      const khuc = []; ds.forEach((t, n) => { for (let j = 0; j * K < t.dai; j++) khuc.push([n + 1, j, t.b.slice(j * K, (j + 1) * K)]); });
      await d.ghi({ tep, khuc, boTep: [], boKhuc: [] }); d.dong();
      location.reload();
    } });
  } });
  i.click();
}
async function xoaKho() {
  chet = 'xoa'; luong.terminate();
  await new Promise((d, l) => { const r = indexedDB.deleteDatabase(TEN_KHO); r.onsuccess = d; r.onerror = () => l(new Error('Trình duyệt chưa xóa được dữ liệu. Đóng các thẻ khác rồi thử lại.')); });
  for (const f of Object.values(khung)) f.remove(); // trang học sinh còn sống sẽ ghi lại bài vào máy
  for (const k of Object.keys(localStorage)) if (k.startsWith('ktqg.')) localStorage.removeItem(k);
}
function xoaHet() {
  hop({ ten: 'Xóa hết dữ liệu?', nut: 'Xóa hết', noiDung: [h('p.bao.loi', 'Mọi kỳ thi, đề, bài làm và điểm trên trang này sẽ bị xóa khỏi trình duyệt, không lấy lại được.')], luu: async () => { await xoaKho(); location.reload(); } });
}

// ---------- Bắt đầu ----------

async function batDau() {
  if (!window.Worker || !window.WebAssembly || !window.indexedDB || !window.DecompressionStream) return hong('Trình duyệt này chưa chạy được', h('p', 'Mở trang bằng Chrome, Edge, Firefox hoặc Safari bản mới. Nếu bạn mở từ Zalo hay Facebook, chọn “Mở bằng trình duyệt”.'));
  if (!await giuKhoa()) return hong('Phần mềm đang mở ở thẻ khác', h('p', 'Mỗi lúc chỉ chạy được ở một thẻ, để hai thẻ không ghi đè dữ liệu của nhau. Dùng thẻ đang mở, hoặc đóng thẻ đó rồi mở lại trang này.'), nutMoLai());
  try { await moMayChu(); }
  catch (e) { console.error(e); luong?.terminate(); return hong('Chưa mở được phần mềm', h('p.bao.loi', e.message), h('p', 'Kiểm tra mạng rồi mở lại trang. Nếu đang dùng chế độ ẩn danh, thử mở ở cửa sổ thường.'), nutMoLai()); }
  navigator.storage?.persist?.().catch(() => {});
  $('#mo').hidden = true; $('#dau').hidden = false; $('#may').hidden = false;
  thay($('#the'), MAY.map(([id, ten]) => h('button', { type: 'button', role: 'tab', 'data-m': id, onclick: () => sang(id) }, ten)));
  $('#them').onclick = moThem;
  await xem();
  const c = tq?.ca?.find(x => x.dang_mo);
  sang(c ? 'truong' : 'trung-tam');
  if (c && ['cho', 'dang_thi'].includes(c.trang_thai)) for (const id of ['hoc-sinh-1', 'hoc-sinh-2']) if (localStorage.getItem(`ktqg.${id}.bai`)) { const t = may; sang(id); if (may !== t) sang(t); }
  setInterval(() => { if (!document.hidden && !chet) xem(); }, 3000);
  setInterval(veViec, 500);
}
batDau();
