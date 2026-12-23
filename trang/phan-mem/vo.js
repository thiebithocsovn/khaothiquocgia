// Trang vỏ của bản dùng thử. Có hai trang riêng: web giáo viên (quản trị, giáo viên, giám thị) và web học sinh.
// Hai trang mở ở hai thẻ trình duyệt nhưng dùng chung một máy chủ: thẻ nào mở trước thì giữ máy chủ, thẻ kia gọi nhờ;
// thẻ giữ máy chủ đóng lại thì thẻ còn lại tự chạy tiếp từ dữ liệu đã lưu.
import { $, h, thay, mach, hop, lam } from './tinh/chung.js';

const GV = document.documentElement.dataset.web === 'giao-vien';
const MAY = GV ? [
  ['quan-tri', 'Quản trị', 'giao-vien', 'máy quản trị hệ thống'],
  ['giao-vien', 'Giáo viên', 'giao-vien', 'máy giáo viên'],
  ['giam-thi', 'Giám thị', 'giam-thi', 'máy giám thị'],
] : [
  ['hoc-sinh-1', 'Học sinh 1', 'thi', 'máy học sinh 1'],
  ['hoc-sinh-2', 'Học sinh 2', 'thi', 'máy học sinh 2'],
];
const MAY_HS = ['hoc-sinh-1', 'hoc-sinh-2'];
const BAN = new URL(import.meta.url).search;
const maTrenDuong = (new URLSearchParams(location.search).get('ca') || '').replace(/\D/g, '').slice(0, 6);
const khung = {}, matMang = new Set();
let may = '', chet = '';

// ---------- Mở máy chủ, hoặc nối vào máy chủ ở thẻ kia ----------

const chuMo = (chu, tien) => { $('#mo-chu').textContent = chu; const t = $('#mo-tien'); if (tien == null) t.removeAttribute('value'); else t.value = tien; };
function hong(tieuDe, ...con) {
  chet = tieuDe;
  for (const x of ['#dau', '#viec', '#may']) $(x).hidden = true;
  $('#mo').hidden = false;
  thay($('#mo .to'), h('h1', tieuDe), con);
}
const nutMoLai = () => h('button.nut.chinh', { onclick: () => location.reload() }, 'Mở lại trang');

const kenh = new BroadcastChannel('khaothi-web'), TOI = Math.random().toString(36).slice(2) + Date.now().toString(36);
let luong = null, soGoi = 0, giuMay = false, daChay = false, nhaKhoa = null, khoaCho = null, coTheKia = null;
let san = null; // xong khi đã có máy chủ để gọi, ở thẻ này hoặc thẻ kia
const cho = new Map(), nhoThe = new Map();

function moMayChu() {
  return new Promise((duoc, loi) => {
    luong = new Worker('may-chu.js' + BAN);
    luong.onerror = e => loi(new Error(e.message || 'không chạy được máy chủ'));
    luong.onmessage = ({ data: y }) => {
      if (y.loai === 'tra') { cho.get(y.id)?.(y.k); cho.delete(y.id); }
      else if (y.loai === 'tai') chuMo(`Đang tải phần mềm: ${(y.nhan / 1048576).toFixed(1)}${y.tong ? ' trên ' + (y.tong / 1048576).toFixed(1) : ''} MB`, y.tong ? Math.min(1, y.nhan / y.tong) : null);
      else if (y.loai === 'chay') chuMo('Đang khởi động máy chủ…');
      else if (y.loai === 'san-sang') { daChay = true; duoc(); }
      else if (y.loai === 'dia-loi') mach('Trình duyệt không ghi được dữ liệu, có thể máy đã đầy: ' + y.loi, true);
      else if (y.loai === 'hong') loi(new Error(y.loi));
      else if (y.loai === 'dung' && !chet) hong('Máy chủ đã dừng', h('p', 'Bài và đề đã lưu vẫn còn. Mở lại trang để chạy tiếp.'), nutMoLai());
    };
    luong.postMessage({ loai: 'mo', wasm: new URL('khaothi.wasm.gz' + BAN, location.href).href });
  });
}
const goiLuong = y => new Promise(r => { const id = ++soGoi; cho.set(id, r); luong.postMessage({ ...y, id }); });
async function nhoMayChu(y) {
  await san;
  if (giuMay) return goiLuong(y);
  return new Promise((duoc, loi) => {
    const id = ++soGoi;
    nhoThe.set(id, { y, duoc, loi });
    kenh.postMessage({ t: 'goi', tu: TOI, id, y });
    setTimeout(() => { if (nhoThe.delete(id)) loi(new TypeError('mất mạng')); }, 12000);
  });
}
kenh.onmessage = async ({ data: m }) => {
  if (m.t === 'dung') { giuMay = false; daChay = false; luong?.terminate(); nhaKhoa?.(); if (!chet) hong('Dữ liệu vừa được thay ở thẻ kia', nutMoLai()); }
  else if (m.t === 'ca-moi' && !GV) lamMoiHocSinh();
  else if (m.t === 'hoi') { if (daChay) kenh.postMessage({ t: 'co', den: m.tu }); }
  else if (m.t === 'goi') { if (daChay) { const k = await goiLuong(m.y); kenh.postMessage({ t: 'tra', den: m.tu, id: m.id, k }); } }
  else if (m.den === TOI && m.t === 'co') coTheKia?.();
  else if (m.den === TOI && m.t === 'tra') { nhoThe.get(m.id)?.duoc(m.k); nhoThe.delete(m.id); }
};

// Hai thẻ cùng ghi một chỗ dữ liệu thì hỏng dữ liệu, nên chỉ thẻ giữ khóa mới chạy máy chủ.
function xinKhoa(them = {}) {
  return new Promise(duoc => {
    let co = false; // trang đã dừng (chet) thì nhả khóa ngay, để không chặn thẻ kia
    navigator.locks.request('khaothi-web', them, () => { duoc(); if (chet) return null; co = true; return new Promise(r => { nhaKhoa = r; }); }) 
      .catch(() => { if (co) matKhoa(); });
  });
}
function matKhoa() {
  if (chet) return;
  giuMay = daChay = false; luong?.terminate();
  hong('Phần mềm đang chạy ở thẻ khác', h('p', 'Thẻ kia vừa nhận chạy tiếp. Dữ liệu vẫn còn nguyên.'), nutMoLai());
}
async function noi() {
  if (!navigator.locks) { giuMay = true; return moMayChu(); }
  khoaCho = xinKhoa();
  let xong;
  const k = await new Promise(chon => {
    coTheKia = () => chon('the-kia'); khoaCho.then(() => chon('khoa'));
    const hoi = () => kenh.postMessage({ t: 'hoi', tu: TOI }), lap = setInterval(hoi, 250);
    const lau = setTimeout(() => { // trình duyệt điện thoại có thể cho thẻ kia ngủ hẳn
      chuMo(`Đang chờ ${GV ? 'web học sinh' : 'web giáo viên'} ở thẻ kia trả lời. Mở lại thẻ đó, hoặc chạy tiếp ở đây.`);
      $('#mo .to').append(h('button.nut', { onclick: () => xinKhoa({ steal: true }).then(() => chon('khoa')) }, 'Chạy tiếp ở thẻ này'));
    }, 9000);
    xong = () => { clearInterval(lap); clearTimeout(lau); };
    hoi();
  });
  xong();
  if (k === 'khoa') { giuMay = true; return moMayChu(); }
  khoaCho.then(() => { if (!chet) { san = tiepQuan(); san.catch(() => {}); } }); // thẻ kia đóng: chạy tiếp ở đây từ dữ liệu đã lưu
}
async function tiepQuan() {
  giuMay = true;
  const dangCho = [...nhoThe.values()]; nhoThe.clear();
  try { await moMayChu(); } catch (e) { hong('Chưa chạy tiếp được', h('p.bao.loi', e.message), nutMoLai()); throw e; }
  // Việc chỉ đọc thì gọi lại; việc có ghi thì báo mất mạng, để không làm hai lần.
  for (const x of dangCho) x.y.pt === 'GET' ? goiLuong(x.y).then(x.duoc) : x.loi(new TypeError('mất mạng'));
}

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
    const q = id === 'giam-thi' ? ca?.id : GV ? '' : maTrenDuong;
    const f = khung[id] = h('iframe', { name: id, title: MAY.find(x => x[0] === id)[1], src: `m/${MAY.find(x => x[0] === id)[2]}.html` + (q ? '?ca=' + q : '') });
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

let ca = null, chiTiet = null, bai = [], ngoai = false;

// Ca đang được chỉ dẫn: ca chưa xong gần nhất, không có thì ca vừa chấm.
async function xem() {
  try {
    const ds = (await api('giao-vien', '/api/gv/viec')).ds, co = ds.filter(x => x.ca), cu = ca?.id;
    ngoai = false;
    const thu = { dang_thi: 0, ket_thuc: 1, cho: 2, da_cham: 3 };
    ca = co.sort((a, b) => thu[a.ca.trang_thai] - thu[b.ca.trang_thai])[0] || null;
    vo.dangSoan = ds.some(x => !x.ca);
    if (ca) { chiTiet = await api('giao-vien', '/api/ca/' + ca.id); bai = (await api('giao-vien', `/api/ca/${ca.id}/ket-qua`)).bai; }
    if (ca && cu !== ca.id && khung['giam-thi']) { khung['giam-thi'].remove(); delete khung['giam-thi']; if (may === 'giam-thi') sang('giam-thi'); }
  } catch (e) { if (e.ma === 401) ngoai = true; }
  veViec();
}

const emCho = id => { // mỗi máy học sinh một em khác nhau
  const chua = bai.filter(b => b.trang_thai === 'chua_vao');
  return chua[id === 'hoc-sinh-2' && bai[0]?.sbd === chua[0]?.sbd ? 1 : 0] || chua[0];
};
const doiTen = id => MAY.find(x => x[0] === id)[3];
const moCa = () => { const w = khung['giao-vien']?.contentWindow; if (w && !w.location.hash.startsWith('#/thi/' + ca.id)) w.location.hash = '#/thi/' + ca.id; };
const moWebHocSinh = () => window.open('hoc-sinh.html' + (ca ? '?ca=' + ca.ca.ma : ''), 'web-hoc-sinh');

// Trả về { chu, nut, viec } cho thẻ đang mở.
function viecTiep() {
  if (may === 'quan-tri') return { chu: 'Quản trị hệ thống: duyệt trường và giáo viên, ra đề chung, theo dõi mọi trường. Đã có sẵn hai trường mẫu.' };
  return GV ? viecGiaoVien() : viecHocSinh();
}
function viecGiaoVien() {
  if (ngoai) return { chu: 'Đăng nhập lại ở máy giáo viên để tiếp tục.', o: 'giao-vien' };
  const tt = ca?.ca.trang_thai;
  if (!ca) return { chu: vo.dangSoan ? 'Soạn xong thì bấm “Mở ca thi” để lấy mã cho học sinh. Muốn xem ngay thì dựng một ca mẫu.' : 'Chưa có ca thi. Dựng sẵn một ca mẫu 30 em, 10 câu Toán để chạy thử, hoặc bấm “Tạo ca thi” ở máy giáo viên để tự soạn.', nut: 'Dựng ca thi mẫu', viec: dungMau };
  const nop = ca.ca.da_nop, vao = ca.ca.da_vao, lam = chiTiet?.con_dang_lam;
  const oGiaoVien = (chu, xong) => may === 'giao-vien' ? { chu: xong || chu, ...(!khung['giao-vien'].contentWindow?.location.hash.startsWith('#/thi/' + ca.id) && { nut: 'Mở ca thi này', viec: moCa }) } : { chu, o: 'giao-vien', truoc: moCa };
  if (tt === 'cho') return !vao ? { chu: 'Mở web học sinh và cho một em vào phòng thi.', nut: 'Mở web học sinh', viec: moWebHocSinh } : oGiaoVien(`Đã có ${vao} em vào phòng. Bắt đầu tính giờ ở máy giáo viên.`, `Đã có ${vao} em vào phòng. Bấm “Bắt đầu tính giờ”.`);
  if (tt === 'dang_thi') {
    if (lam || !nop) return may === 'giam-thi' ? { chu: 'Đang thi. Học sinh làm bài ở web học sinh.', nut: 'Mở web học sinh', viec: moWebHocSinh } : { chu: 'Đang thi. Xem tiến độ từng em ở máy giám thị.', o: 'giam-thi' };
    return oGiaoVien(`${nop} em đã nộp bài. Kết thúc ca thi ở máy giáo viên.`, `${nop} em đã nộp bài. Bấm “Kết thúc ca thi”.`);
  }
  if (tt === 'ket_thuc') return oGiaoVien('Chấm bài ở máy giáo viên.', 'Bấm “Chấm bài”.');
  return may === 'giao-vien' ? { chu: 'Đã chấm xong. Điểm nằm ở bước Kết quả.', nut: 'Dựng ca mẫu khác', viec: dungMau } : { chu: 'Đã chấm xong. Xem điểm ở máy giáo viên.', o: 'giao-vien', truoc: moCa };
}
function viecHocSinh() {
  const tt = ca?.ca.trang_thai;
  if (!ca) return { chu: 'Chưa có ca thi nào đang mở. Dựng sẵn một ca mẫu 10 câu Toán để làm thử.', nut: 'Dựng ca thi mẫu', viec: dungMau };
  if (['cho', 'dang_thi'].includes(tt) && trong('input[name=sbd]')) {
    const e = emCho(may);
    if (trong('input[name=sbd]').value && (!trong('input[name=lop]') || trong('input[name=lop]').value) && trong('input[name=ma_ca]').value) return { chu: 'Đã điền đủ. Bấm “Vào phòng thi”.' };
    if (e) return { chu: `Vào thi bằng em ${e.ho_ten}, số báo danh ${e.sbd}, mã kỳ thi ${ca.ca.ma}.`, nut: 'Điền giúp', viec: () => { dien('input[name=sbd]', e.sbd); if (trong('input[name=lop]')) dien('input[name=lop]', e.lop); dien('input[name=ma_ca]', ca.ca.ma); } };
  }
  if (tt === 'cho') return { chu: 'Đã vào phòng. Đề mở khi giáo viên bấm bắt đầu ở web giáo viên. Làm thử một mình thì bắt đầu luôn.', nut: 'Bắt đầu luôn', viec: () => api('giao-vien', `/api/ca/${ca.id}/lenh`, { lenh: 'mo_de' }).then(xem) };
  if (tt === 'dang_thi' && !trong('#de') && trong('.the-em')) return { chu: 'Đã nộp bài. Giáo viên kết thúc ca thi và chấm ở web giáo viên.' };
  if (tt === 'dang_thi') return { chu: 'Làm bài rồi bấm “Nộp bài”.', mang: true };
  return { chu: 'Ca thi đã kết thúc. Điểm nằm ở web giáo viên.', nut: 'Dựng ca mẫu khác', viec: dungMau };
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
    nut && !matMang.has(may) && h('button.nut.gon.chinh', { onclick: async ev => { if (v.viec) await lam(ev.target, async () => v.viec()); else { sang(v.o); v.truoc?.(); } chuKy = ''; veViec(); } }, nut));
}
function doiMang() {
  matMang.has(may) ? matMang.delete(may) : matMang.add(may);
  $(`#the [data-m="${may}"]`).classList.toggle('mat-mang', matMang.has(may));
  veViec();
}

async function dungMau() {
  if (ca?.ca.trang_thai === 'dang_thi') throw new Error('Đang có ca thi diễn ra. Kết thúc ca đó trước.');
  $('#viec span').textContent = 'Đang soạn đề, trộn 4 mã đề và mở ca thi…';
  const k = await api('giao-vien', '/api/tt/mau', { so_em: 30 });
  const m = await api('giao-vien', `/api/tt/ky/${k.id}/mo-ca`, {});
  mach(`Đã mở ca thi mẫu, mã ${m.ma}`);
  await xem();
  if (GV) { kenh.postMessage({ t: 'ca-moi' }); sang('giao-vien'); moCa(); } else lamMoiHocSinh();
}
function lamMoiHocSinh() { // ca mới: hai máy học sinh về trang vào thi
  for (const x of MAY_HS) { khung[x]?.remove(); delete khung[x]; localStorage.removeItem(`ktqg.${x}.bai`); }
  sang(may); xem();
}

// ---------- Hộp “Thêm” ----------

const viecThem = (chu, viec) => h('button.nut', { type: 'button', onclick: ev => { ev.target.closest('dialog').close(); viec(); } }, chu);
function moThem() {
  hop({ ten: 'Thêm', nut: null, huy: 'Đóng', noiDung: [
    h('div.cot-nut', viecThem('Xem mã ca và số báo danh', xemMa), viecThem('Dựng thêm một ca thi mẫu', () => lam(null, dungMau)),
      GV && [viecThem('Mở web học sinh', moWebHocSinh), viecThem('Tải bản sao toàn bộ dữ liệu', () => lam(null, saoLuu)), viecThem('Nạp lại từ bản sao', phucHoi), viecThem('Xóa hết, làm lại từ đầu', xoaHet)],
      viecThem(GV ? 'Thoát bản dùng thử' : 'Thoát, về trang vào thi', () => { location.href = GV ? '../giao-vien/' : '../hoc-sinh/'; })),
    h('p.mo', 'Dữ liệu chỉ nằm trong trình duyệt này. Xóa dữ liệu duyệt web là mất, nên với đề thật hãy tải bản sao và cất giữ.'),
  ] });
}

async function xemMa() {
  await xem();
  if (!ca) return mach('Chưa có ca thi nào đang mở.', true);
  const hang = (ten, so) => so && h('div.ma-hang', h('span', ten), h('b', so), h('button.nut.gon', { type: 'button', onclick: () => navigator.clipboard.writeText(so).then(() => mach('Đã chép'), () => mach('Trình duyệt không cho chép.', true)) }, 'Chép'));
  hop({ ten: 'Mã và số báo danh', nut: null, huy: 'Đóng', noiDung: [
    h('p.mo', ca.ten), h('div', hang('Mã ca thi', ca.ca.ma), chiTiet.phong.map(p => hang('Mã phòng ' + p.ten, p.ma)), bai.slice(0, 5).map(p => hang(`${p.ho_ten}, lớp ${p.lop}, số báo danh`, p.sbd))),
    h('p.mo', 'Các em khác xem ở máy giáo viên, nút In phiếu dự thi.'),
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
async function xoaKho() { // dừng máy chủ ở cả hai thẻ rồi mới xóa
  chet = 'xoa'; kenh.postMessage({ t: 'dung' });
  if (giuMay) luong.terminate(); else await Promise.race([khoaCho, new Promise(r => setTimeout(r, 3000))]);
  await new Promise((d, l) => { const r = indexedDB.deleteDatabase(TEN_KHO); r.onsuccess = d; r.onerror = () => l(new Error('Trình duyệt chưa xóa được dữ liệu. Đóng các thẻ khác rồi thử lại.')); });
  for (const f of Object.values(khung)) f.remove(); // trang học sinh còn sống sẽ ghi lại bài vào máy
  for (const k of Object.keys(localStorage)) if ([...MAY.map(x => x[0]), ...MAY_HS].some(id => k.startsWith(`ktqg.${id}.`))) localStorage.removeItem(k); // không đụng bài thi thật ở trang học sinh
}
function xoaHet() {
  hop({ ten: 'Xóa hết dữ liệu?', nut: 'Xóa hết', noiDung: [h('p.bao.loi', 'Mọi kỳ thi, đề, bài làm và điểm trên trang này sẽ bị xóa khỏi trình duyệt, không lấy lại được.')], luu: async () => { await xoaKho(); location.reload(); } });
}

// ---------- Bắt đầu ----------

const moCaKhiSan = () => khung['giao-vien'].addEventListener('load', () => { if (ca) moCa(); }, { once: true });
async function batDau() {
  if (!window.Worker || !window.WebAssembly || !window.indexedDB || !window.DecompressionStream) return hong('Trình duyệt này chưa chạy được', h('p', 'Mở trang bằng Chrome, Edge, Firefox hoặc Safari bản mới. Nếu bạn mở từ Zalo hay Facebook, chọn “Mở bằng trình duyệt”.'));
  try { san = noi(); await san; }
  catch (e) { console.error(e); luong?.terminate(); return hong('Chưa mở được phần mềm', h('p.bao.loi', e.message), h('p', 'Kiểm tra mạng rồi mở lại trang. Nếu đang dùng chế độ ẩn danh, thử mở ở cửa sổ thường.'), nutMoLai()); }
  navigator.storage?.persist?.().catch(() => {});
  $('#mo').hidden = true; $('#dau').hidden = false; $('#may').hidden = false;
  thay($('#the'), MAY.map(([id, ten]) => h('button', { type: 'button', role: 'tab', 'data-m': id, onclick: () => sang(id) }, ten)));
  $('#them').onclick = moThem;
  await xem();
  if (GV) { sang('giao-vien'); if (ca) moCaKhiSan(); if (location.hash === '#quan-tri') sang('quan-tri'); }
  else { sang('hoc-sinh-1'); if (localStorage.getItem('ktqg.hoc-sinh-2.bai')) { sang('hoc-sinh-2'); sang('hoc-sinh-1'); } } // đang thi dở thì cả hai máy chạy tiếp ngay
  setInterval(() => { if (!document.hidden && !chet) xem(); }, 3000);
  setInterval(veViec, 500);
}
batDau();
