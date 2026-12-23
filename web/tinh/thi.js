// Trang của học sinh: đăng nhập, chờ giờ, làm bài, nộp bài.
//
// Bài làm luôn nằm ở hai nơi: trong máy này (localStorage) và trên máy chủ (gửi sau vài giây).
// Mỗi lần sửa một câu mang số thứ tự tăng dần `lan`, nên máy chủ biết bản nào mới hơn.
import { $, h, thay, hop, mach, dongHo, gioGiay, deCau, phuongAn, congThuc, MAY_CHU } from './chung.js';
import { congThi, thongTinThi } from './cong.js';

const HE_SO_PHIEN = 1e6;
const goc = $('#goc');
const GOC = MAY_CHU || location.origin; // máy chủ thi; trang này có thể nằm ở nơi khác (GitHub)
const cho = ms => new Promise(r => setTimeout(r, ms));
const ngau = (a, b) => a + Math.random() * (b - a);

const KHO = 'ktqg.' + (globalThis.KT?.kho || '');
const nho = {
  doc(k) { try { return JSON.parse(localStorage.getItem(KHO + k)); } catch { return null; } },
  ghi(k, v) { try { v == null ? localStorage.removeItem(KHO + k) : localStorage.setItem(KHO + k, JSON.stringify(v)); return true; } catch { return false; } },
};
let may = nho.doc('may');
if (!may) { may = [...crypto.getRandomValues(new Uint8Array(12))].map(x => x.toString(16).padStart(2, '0')).join(''); nho.ghi('may', may); }

// Phiên đang làm. tl: { câu: [lan, giá trị, đã lưu chưa] }
let b = nho.doc('bai');
let nhip = null;          // trả lời gần nhất của máy chủ
let deKin = null, de = null;
let lech = null;          // giờ máy chủ trừ đồng hồ đếm của trình duyệt; không dùng giờ của máy tính này
let loiLienTiep = 0, luuLuc = 0, dangGui = false, hen = null, henLuc = 0;
let suKien = [], canNop = '', man = '';
let danhDau = new Set(nho.doc('danh_dau') || []);
let khoaBai = false, dangMo = false, guiNgay = false;

const gioMay = () => lech == null ? Date.now() : performance.now() + lech;
let conBanMay = true;
const luuMay = () => { conBanMay = nho.ghi('bai', b); };
const chuaLuu = () => Object.values(b.tl).filter(t => !t[2]).length;
const giaTri = c => b.tl[c]?.[1] || '';

class Loi extends Error { constructor(ma, k) { super(k?.loi || 'Không liên lạc được máy chủ.'); this.ma = ma; this.k = k || {}; } }

async function goi(url, duong, than, han = 8000, tho) {
  const huy = new AbortController(), t = setTimeout(() => huy.abort(), han);
  try {
    const dau = performance.now();
    const r = await fetch(url + duong, {
      method: than ? 'POST' : 'GET', signal: huy.signal, credentials: 'omit', cache: 'no-store',
      headers: { ...(than && { 'Content-Type': 'application/json' }), ...(b?.phien && { Authorization: 'Bearer ' + b.phien }) },
      body: than ? JSON.stringify(than) : undefined,
    });
    if (r.ok && tho) return new Uint8Array(await r.arrayBuffer());
    const k = await r.json();
    if (!r.ok) throw new Loi(r.status, k);
    const di = performance.now() - dau, gio = k.gio ?? k.nhip?.gio;
    if (gio && (lech == null || di < 1500)) lech = gio + di / 2 - performance.now();
    return k;
  } catch (e) {
    throw e instanceof Loi ? e : new Loi(0);
  } finally { clearTimeout(t); }
}

// ---------- Gửi nhịp: câu mới sửa, sự kiện, lệnh nộp ----------

// Máy báo có mặt theo nhịp máy chủ cho (thưa dần khi đông em). Vừa sửa câu nào thì gửi sớm sau chừng 3 giây.
function henNhip(ms) { clearTimeout(hen); henLuc = performance.now() + ms; hen = setTimeout(guiNhip, ms); }
const guiSom = () => ngau(2500, 3500);

async function guiNhip() {
  if (dangGui) { guiNgay = true; return; }
  if (!b?.phien || man === 'bi_day') return;
  dangGui = true;
  // Sau hai lần hỏng thì thử lần lượt máy chính và máy dự phòng.
  const ds = [b.url, ...b.may_chu.filter(u => u !== b.url)];
  const url = loiLienTiep < 2 ? ds[0] : ds[(loiLienTiep - 1) % ds.length];
  const doiMay = url !== b.url;
  const gui = Object.entries(b.tl).filter(([, t]) => doiMay || canNop || !t[2]).map(([c, t]) => ({ c: +c, l: t[0], g: t[1] }));
  const sk = [...suKien.slice(0, 49), ...(doiMay ? [{ loai: 'chuyen_may_chu', ct: url }] : [])];
  const nopLan = canNop;
  let nghi = 5000;
  try {
    const k = await goi(url, '/api/ts/nhip', { tl: gui, sk, roi: dangRoi(), nop: nopLan, khoa: !de, da_tai_de: !!deKin }, doiMay ? 4000 : 8000);
    if (k.nhiem_ky < b.nhiem_ky) throw new Loi(0); // máy chính cũ vừa bật lại, không nghe theo
    if (doiMay) b.url = url;
    b.nhiem_ky = k.nhiem_ky;
    for (const { c, l } of gui) if (b.tl[c][0] === l) b.tl[c][2] = 1;
    suKien = suKien.slice(sk.length - (doiMay ? 1 : 0));
    if (nopLan && k.nop_luc) canNop = '';
    loiLienTiep = 0;
    if (!chuaLuu()) luuLuc = k.gio;
    nhip = k;
    if (k.muon) b.muon = true;
    luuMay();
    nghi = theoTrangThai(k) ?? (k.nhip_ms || 5000) * ngau(.9, 1.1);
    if (man === 'lam' && chuaLuu()) nghi = Math.min(nghi, guiSom()); // em sửa tiếp trong lúc đang gửi
  } catch (e) {
    loiLienTiep++;
    nghi = Math.min(5000, 1200 + 700 * loiLienTiep) * ngau(.8, 1.2);
    if (e.ma === 401) {
      if (doiMay) { // máy dự phòng chưa kịp chép lượt đăng nhập này: đăng nhập lại, bài trong máy vẫn còn
        b.url = url; b.phien = ''; luuMay(); dangGui = false;
        return manVao('Máy chủ vừa được chuyển sang máy dự phòng. Em đăng nhập lại để làm tiếp, bài đã làm vẫn còn nguyên.');
      }
      dangGui = false;
      return manBiDay();
    }
  }
  dangGui = false;
  veTrangThaiLuu();
  henNhip(guiNgay ? 0 : nghi);
  guiNgay = false;
}

// Chọn màn hình theo trạng thái máy chủ báo về. Trả về số mili giây nên chờ trước nhịp sau.
function theoTrangThai(k) {
  if (k.khoa && !de) moDe(k.khoa);
  if (k.nop_luc) { if (man !== 'xong') manXong(); }
  else if (k.trang_thai === 'ket_thuc' || k.trang_thai === 'da_cham') { if (man !== 'xong') manXong(); }
  else if (k.trang_thai === 'dang_thi') {
    const con = k.bat_dau - gioMay();
    if (con > 0) { if (man !== 'dem') manDem(); return con + ngau(50, 1500); } // các máy lấy khóa lệch nhau một chút
    if (de && man !== 'lam') manLam();
    if (de && khoaBai && canNop !== 'tu_nop' && k.han_nop > gioMay()) moKhoa(); // vừa được cộng giờ
    if (!de) return 700;
  } else if (man !== 'cho') manCho();
  if (man === 'xong' && chuaLuu() === 0 && (k.trang_thai === 'ket_thuc' || k.trang_thai === 'da_cham')) {
    ketThuc(); return 60000;
  }
  return man === 'xong' ? 10000 : null;
}

function ketThuc() { nho.ghi('bai', null); nho.ghi('danh_dau', null); }

// ---------- Đề thi ----------

async function taiDe() {
  const phien = b?.phien;
  await cho(ngau(0, 2500));
  while (!deKin && phien && phien === b?.phien) {
    try {
      const duLieu = await goi(b.url, '/api/ts/de', null, 90000, true);
      if (phien !== b?.phien) return;
      deKin = duLieu;
    }
    catch (e) { if (e.ma === 401) return; await cho(ngau(1500, 4000)); }
  }
  if (phien !== b?.phien) return;
  if (man === 'cho') { manCho(); henNhip(ngau(150, 850)); }
  if (nhip?.trang_thai === 'dang_thi') henNhip(0);
}

async function moDe(khoa) {
  if (!deKin || dangMo) return;
  dangMo = true;
  try {
    const kin = deKin;
    const ro = moNiemPhong(Uint8Array.from(atob(khoa), c => c.charCodeAt(0)), kin, `de:${b.ca.ky_thi}:${b.em.ma_de}`);
    const luong = new Blob([ro]).stream().pipeThrough(new DecompressionStream('gzip'));
    de = JSON.parse(await new Response(luong).text());
    manLam();
  } catch (e) {
    console.error(e);
    suKien.push({ loai: 'khong_mo_duoc_de', ct: String(e).slice(0, 150) });
    deKin = null; de = null; taiDe(); // bản tải về có thể hỏng: tải lại
  } finally { dangMo = false; }
}

// Máy này còn giữ bài của ca trước (tắt máy khi chưa kịp dọn): cất riêng để em ca này đăng nhập.
async function boBaiCaCu() {
  const ca = await goi(b.url, '/api/ts/ca?ma=' + b.ca.ma).catch(e => e.ma === 404 ? {} : null);
  if (!ca || ca.ky_thi === b.ca.ky_thi && ['cho', 'dang_thi'].includes(ca.trang_thai)) return false;
  nho.ghi('bai_cu', b);
  boPhien();
  return true;
}
function boPhien() { clearTimeout(hen); nho.ghi('bai', null); nho.ghi('danh_dau', null); b = null; nhip = null; de = deKin = null; danhDau = new Set(); }

// ---------- Màn hình ----------

function khung(...con) { document.body.classList.remove('lam'); boChe(); return thay(goc, h('main.giua', h('div.to.xep', con))); }

let maTrenDuong = (new URLSearchParams(location.search).get('ca') || '').replace(/\D/g, '').slice(0, 6);

// Nhập đủ số báo danh và mã kỳ thi thì họ tên, lớp tự hiện. Đúng người thì nút “Vào thi” mới bấm được.
function manVao(baoTruoc) {
  man = 'vao';
  const url = b?.url || GOC;
  const { oSbd, oMa, phieu: the, hien, cacO } = thongTinThi(b?.em?.sbd || globalThis.KT_SBD || '', b?.ca?.ma || maTrenDuong);
  delete globalThis.KT_SBD;
  const oLop = h('input', { name: 'lop', autocomplete: 'off', autocapitalize: 'characters', maxlength: 20, value: b?.em?.lop || '' });
  const theLop = h('label.o', { hidden: true }, 'Lớp', oLop, h('small', 'Kỳ thi này cần xác nhận thêm lớp.'));
  const oRieng = h('input', { name: 'ma_rieng', type: 'password', autocomplete: 'off', inputmode: 'numeric', maxlength: 6 });
  const theRieng = h('label.o', { hidden: true }, 'Mã riêng', oRieng, h('small', '6 chữ số in trên phiếu dự thi của em'));
  const bao = h('div', { role: 'alert', hidden: true });
  const nut = h('button.nut.chinh.lon', { disabled: true }, 'Vào thi');
  const cacNhap = [oSbd, oMa, oLop, oRieng];
  let phieu = null, luot = 0, henTra, dangVao = false;
  const duLieu = () => ({ sbd: oSbd.value.trim(), ma_ca: oMa.value,
    ...(!theRieng.hidden && { ma_rieng: oRieng.value.trim() }), ...(!theLop.hidden && { lop: oLop.value.trim() }) });
  const loi = (chu, nutThem) => { thay(bao, h('p.bao.loi', chu, nutThem && [' ', nutThem])); bao.hidden = false; };
  const con = so => so === luot && man === 'vao' && mau.isConnected;

  async function tra(so) {
    if (!con(so)) return;
    const y = duLieu();
    hien('Đang kiểm tra…');
    try {
      const k = await goi(url, '/api/ts/tra-cuu', y);
      if (!con(so)) return;
      bao.hidden = true;
      theRieng.hidden = !k.can_ma_rieng; oRieng.required = !!k.can_ma_rieng;
      theLop.hidden = !k.can_lop; oLop.required = !!k.can_lop;
      if (!k.ho_ten || !k.ca) return hien(k.can_ma_rieng ? 'Nhập thêm mã riêng để xem họ tên.' : 'Nhập thêm lớp để xem họ tên.');
      phieu = { ...y, ca: k.ca, ho_ten: k.ho_ten };
      hien('Đúng là em thì bấm “Vào thi”. Không đúng thì xem lại hai ô ở trên.', k);
      nut.disabled = false;
    } catch (e) {
      if (!con(so)) return;
      hien('Chưa xác nhận được họ tên và lớp.');
      if (e.ma) return loi(e.message);
      // Mất mạng hoặc máy chủ chưa bật: báo cho em biết và tự thử lại.
      const cu = MAY_CHU && await goi(url, '/api/ts/ca').then(() => true, () => false); // máy chủ còn sống mà không có đường tra cứu
      if (!con(so)) return;
      loi(cu ? 'Máy chủ của trường đang dùng bản cũ. Em báo thầy cô tải bản KhaoThi mới.' : MAY_CHU ? 'Chưa liên lạc được máy chủ của trường. Có thể thầy cô chưa bật máy, hoặc mạng đang chậm. Trang sẽ tự thử lại.' : 'Chưa liên lạc được máy chủ. Kiểm tra dây mạng; trang sẽ tự thử lại.',
        globalThis.KT_DOI_MAY && h('button.nut-chu', { type: 'button', style: 'padding:0', onclick: globalThis.KT_DOI_MAY }, 'Đổi máy chủ'));
      henTra = setTimeout(() => tra(so), ngau(3000, 5400));
    }
  }
  function datLich(doiEm, sau = 460) {
    if (dangVao) return;
    const so = ++luot;
    clearTimeout(henTra); phieu = null; nut.disabled = true; bao.hidden = true;
    if (doiEm) {
      oRieng.value = oLop.value = '';
      theRieng.hidden = theLop.hidden = true; oRieng.required = oLop.required = false;
    }
    if (!oSbd.value.trim() || oMa.value.length !== 6) return hien('Nhập đủ số báo danh và mã kỳ thi, họ tên và lớp của em sẽ tự hiện ở đây.');
    if (!theRieng.hidden && oRieng.value.trim().length !== 6) return hien('Nhập đủ 6 chữ số của mã riêng.');
    if (!theLop.hidden && !oLop.value.trim()) return hien('Nhập thêm lớp để xem họ tên.');
    hien('Đang kiểm tra…');
    henTra = setTimeout(() => tra(so), sau);
  }
  for (const o of cacNhap) o.addEventListener('input', () => datLich(o === oSbd || o === oMa));
  const viec = async ev => {
    ev.preventDefault();
    if (dangVao || nut.disabled || !phieu) return;
    if (Object.entries(duLieu()).some(([k, v]) => phieu[k] !== v)) return datLich(true, 0);
    const y = { ...phieu, may };
    dangVao = nut.disabled = true; for (const o of cacNhap) o.disabled = true;
    bao.hidden = true; nut.textContent = 'Đang vào phòng…';
    try { nhanPhien(url, await goi(url, '/api/ts/dang-nhap', y, 12000)); }
    catch (e) {
      if (e.k.ly_do === 'cho_doi_may') return choDoiMay(url, y);
      dangVao = false; for (const o of cacNhap) o.disabled = false;
      nut.textContent = 'Vào thi'; nut.disabled = !!e.ma; // chỉ rớt mạng thì bấm lại được ngay
      if (e.ma) { phieu = null; hien('Em kiểm tra lại thông tin trước khi vào thi.'); }
      loi(e.message, e.ma && e.ma !== 429 && h('button.nut-chu', { type: 'button', style: 'padding:0', onclick: () => datLich(false, 0) }, 'Kiểm tra lại'));
    }
  };
  const mau = h('form.xep', { onsubmit: viec }, baoTruoc && h('p.bao', baoTruoc), cacO, theLop, theRieng, the, bao, nut);
  document.body.classList.remove('lam'); boChe();
  thay(goc, congThi(mau, !!MAY_CHU));
  (!oSbd.value ? oSbd : oMa).focus({ preventScroll: true });
  datLich(false, 0);
}

function nhanPhien(url, k) {
  // Ghép bài đang có trong máy (nếu cùng em, cùng ca) với bài trên máy chủ: lần sửa mới hơn thắng.
  const cu = b && b.ca?.ky_thi === k.ca.ky_thi && b.em?.sbd === k.thi_sinh.sbd ? b.tl : {};
  if (!Object.keys(cu).length) { danhDau = new Set(); nho.ghi('danh_dau', null); }
  const tl = {};
  for (const [c, t] of Object.entries(cu)) tl[c] = [t[0], t[1], 0];
  for (const t of k.tra_loi || []) if (!tl[t.c] || t.l >= tl[t.c][0]) tl[t.c] = [t.l, t.g, 1];
  const lonNhat = Math.max(0, ...Object.values(tl).map(t => t[0]));
  b = { ca: k.ca, em: k.thi_sinh, phien: k.phien, url, may_chu: [...new Set([GOC, ...k.may_chu])], nhiem_ky: k.nhip.nhiem_ky, tl, dem: Math.max(lonNhat, k.phien_so * HE_SO_PHIEN) };
  luuMay();
  loiLienTiep = 0; deKin = de = null; khoaBai = false; canNop = ''; man = '';
  nhip = k.nhip;
  taiDe();
  henNhip(theoTrangThai(k.nhip) ?? 500);
}

async function choDoiMay(url, y) {
  man = 'doi_may';
  khung(h('h1', 'Chờ giám thị cho phép'), h('p', 'Số báo danh này đang được dùng ở máy khác. Em giơ tay báo giám thị để được chuyển sang máy này.'), h('p.mo', 'Trang sẽ tự vào khi giám thị đồng ý.'),
    h('button.nut', { onclick: () => manVao() }, 'Quay lại'));
  while (man === 'doi_may') {
    await cho(3000);
    if (man !== 'doi_may') return;
    try { nhanPhien(url, await goi(url, '/api/ts/dang-nhap', y, 12000)); return; }
    catch (e) { if (e.ma && e.k.ly_do !== 'cho_doi_may') { manVao(e.message); return; } }
  }
}

const theEm = () => h('dl.the-em', [['Họ và tên', b.em.ho_ten], ['Số báo danh', b.em.sbd], ['Ngày sinh', b.em.ngay_sinh], ['Lớp', b.em.lop], ['Phòng thi', b.em.phong], ['Mã đề', b.em.ma_de]]
  .filter(x => x[1]).map(([a, v]) => [h('dt', a), h('dd', v)]));

function manCho() {
  man = 'cho';
  khung(h('div.ten-ca', h('h1', b.ca.ten), h('p', `Môn ${b.ca.mon}, ${Math.round(b.ca.thoi_luong / 60)} phút`)), theEm(),
    deKin ? h('p.bao.duoc', 'Máy này đã sẵn sàng. Đề sẽ tự mở khi đến giờ, em không cần bấm gì.') : h('p.bao', 'Đang tải đề về máy (đề còn khóa)…'),
    h('p.mo', 'Nếu họ tên không phải của em, báo giám thị ngay.'),
    !toanManHinh() && h('button.nut.chinh', { style: 'width:100%', onclick: () => vaoToanManHinh().then(manCho) }, 'Mở toàn màn hình'),
    h('button.nut-chu', { onclick: thoat }, 'Không phải em? Thoát ra'));
}

async function thoat() {
  if (!await hop({ ten: 'Thoát khỏi phòng thi?', noiDung: [h('p', 'Em sẽ phải đăng nhập lại.')], nut: 'Thoát' })) return;
  boPhien(); manVao();
}

function manDem() {
  man = 'dem';
  const so = h('div.dem', '');
  khung(h('h1', { style: 'text-align:center' }, 'Sắp bắt đầu'), so, h('p', { style: 'text-align:center' }, b.ca.ten));
  const t = setInterval(() => {
    if (man !== 'dem') return clearInterval(t);
    const con = Math.ceil((nhip.bat_dau - gioMay()) / 1000);
    so.textContent = con > 0 ? con : 'Đang mở đề';
    if (con <= 0) so.style.fontSize = '30px';
  }, 200);
}

async function manBiDay() {
  man = 'bi_day'; clearTimeout(hen);
  if (await boBaiCaCu()) return manVao();
  khung(h('h1', 'Bài thi đang mở ở máy khác'), h('p', 'Số báo danh này vừa đăng nhập ở một máy khác, nên máy này ngừng nhận bài. Nếu không phải em làm, báo giám thị ngay.'),
    h('button.nut.chinh', { onclick: () => { b.phien = ''; luuMay(); manVao(); } }, 'Đăng nhập lại ở máy này'));
}

function manXong() {
  man = 'xong';
  const da = Object.values(b.tl).filter(t => t[1] && t[1].replace(/-/g, '')).length;
  khung(h('h1', nhip.nop_luc ? 'Đã nộp bài' : 'Ca thi đã kết thúc'),
    b.muon || chuaLuu() ? h('p.bao.canh', 'Có câu trả lời chưa được xác nhận đúng hạn. Em giữ nguyên màn hình và báo giám thị.')
      : h('p.bao.duoc', nhip.nop_luc ? `Máy chủ nhận bài lúc ${gioGiay(nhip.nop_luc)}. Em đã trả lời ${da} câu.` : 'Bài của em nằm trên máy chủ.'),
    theEm(), h('p.mo', 'Em ngồi tại chỗ và chờ giám thị hướng dẫn.'),
    !chuaLuu() && h('button.nut-chu', { onclick: () => { boPhien(); maTrenDuong = ''; manVao(); } }, 'Vào ca thi khác'));
  if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
}

// ---------- Màn hình làm bài ----------

const TEN_PHAN = {
  TN: ['Câu trắc nghiệm nhiều lựa chọn', 'Mỗi câu chọn một phương án.'],
  DS: ['Câu trắc nghiệm đúng sai', 'Ở mỗi ý, chọn đúng hoặc sai.'],
  TLN: ['Câu trả lời ngắn', 'Gõ đáp số vào ô. Số thập phân dùng dấu phẩy hoặc dấu chấm đều được.'],
};
const LA_MA = ['I', 'II', 'III'];
const daLam = c => { const g = giaTri(c.so); return c.loai === 'DS' ? g.length === c.pa.length && !g.includes('-') : g.trim() !== ''; };

function dat(c, g) {
  if (khoaBai || giaTri(c.so) === g) return;
  b.dem++;
  b.tl[c.so] = [b.dem, g, 0];
  luuMay();
  veCau(c); veTrangThaiLuu();
  if (!dangGui && henLuc - performance.now() > 3500) henNhip(guiSom());
}

function manLam() {
  if (!de) return;
  man = 'lam';
  document.body.classList.add('lam');
  const phan = ['TN', 'DS', 'TLN'].map(l => [l, de.cau.filter(c => c.loai === l)]).filter(p => p[1].length);
  const tren = [], duoi = [];
  phan.forEach(([l, ds], i) => {
    const ten = phan.length > 1 ? `Phần ${LA_MA[i]}. ${TEN_PHAN[l][0]}` : TEN_PHAN[l][0];
    tren.push(h('h2', ten), h('p', TEN_PHAN[l][1]), ds.map((c, j) => theCau(c, ds[j - 1])));
    duoi.push(h('h3', phan.length > 1 ? `Phần ${LA_MA[i]}` : 'Bài làm'), oPhieu(l, ds));
  });
  const co = s => () => { const e = document.documentElement; const m = Math.min(1.5, Math.max(.85, (parseFloat(e.style.getPropertyValue('--co')) || 1) + s)); e.style.setProperty('--co', m); nho.ghi('co', m); };
  document.documentElement.style.setProperty('--co', nho.doc('co') || 1);
  thay(goc,
    h('header', { id: 'thanh' },
      h('div.em', h('strong', b.em.ho_ten), h('div.nho.mo', `SBD ${b.em.sbd}, mã đề ${b.em.ma_de}`)),
      h('div.phai',
        h('span', { id: 'luu', role: 'status' }),
        h('div.co-chu', { role: 'group', 'aria-label': 'Cỡ chữ' }, h('button', { onclick: co(-.1), 'aria-label': 'Chữ nhỏ hơn' }, 'A−'), h('button', { onclick: co(.1), 'aria-label': 'Chữ to hơn' }, 'A+')),
        h('span', { id: 'gio', role: 'timer', 'aria-label': 'Thời gian còn lại' }),
        h('button.nut.chinh', { id: 'nop', onclick: hoiNop }, 'Nộp bài'))),
    h('div', { id: 'bai' },
      h('main', { id: 'de', lang: 'vi' },
        h('div.tom-bai', h('div.hang', h('h1', b.ca.ten), h('span', { id: 'tong' })),
          h('progress', { id: 'tien', max: de.cau.length, value: 0, 'aria-label': 'Số câu đã làm' }),
          h('div.hang', h('button.nut.gon', { id: 'bo-trong', onclick: () => denTiep(c => !daLam(c)) }),
            h('button.nut.gon', { id: 'xem-lai', onclick: () => denTiep(c => danhDau.has(c.so)) }))), tren),
      h('aside.phieu', { 'aria-label': 'Phiếu trả lời' }, h('h2', 'Phiếu trả lời'), duoi, h('p.tong', { id: 'tong-phieu' }))));
  congThuc($('#de'));
  chiaCot();
  for (const c of de.cau) veCau(c, false);
  tienDo();
  veTrangThaiLuu();
  if (khoaBai) $('#de').classList.add('khoa');
  kiemToanManHinh();
}

function theCau(c, truoc) {
  let o;
  if (c.loai === 'TN') {
    o = h('div.chon', { role: 'radiogroup', 'aria-label': `Câu ${c.so}` }, c.pa.map((p, i) => {
      const k = String.fromCharCode(65 + i);
      return h('label', h('input', { type: 'radio', name: 'c' + c.so, value: k, onchange: () => dat(c, k) }), h('span.tron', k), h('span', phuongAn(p)));
    }));
  } else if (c.loai === 'DS') {
    const chon = (i, v) => { const g = (giaTri(c.so) || '-'.repeat(c.pa.length)).split(''); g[i] = v; dat(c, g.join('')); };
    o = h('div.y-ds', h('span'), h('span.td', 'Đúng'), h('span.td', 'Sai'), c.pa.map((p, i) => {
      const y = String.fromCharCode(97 + i);
      return [h('div.nd-y', `${y}) `, phuongAn(p)), ...['D', 'S'].map(v => h('label', h('input', { type: 'radio', name: `c${c.so}${y}`, value: v, 'aria-label': `Ý ${y}: ${v === 'D' ? 'đúng' : 'sai'}`, onchange: () => chon(i, v) }), h('span.tron', v === 'D' ? 'Đ' : 'S')))];
    }));
  } else {
    o = h('label.tln', 'Đáp số', h('input', { name: 'c' + c.so, maxlength: 60, autocomplete: 'off', spellcheck: 'false', value: giaTri(c.so), oninput: ev => dat(c, ev.target.value) }));
  }
  return h('section.cau', { id: 'cau' + c.so },
    h('div.dau-cau', h('div.noi', deCau(c, truoc)), h('button.danh-dau', { 'aria-pressed': 'false', onclick: () => { danhDau.has(c.so) ? danhDau.delete(c.so) : danhDau.add(c.so); nho.ghi('danh_dau', [...danhDau]); veCau(c); } }, 'Đánh dấu')), o);
}

// Phương án ngắn thì xếp 4 hoặc 2 cột như trên đề giấy.
function chiaCot() {
  for (const e of document.querySelectorAll('.chon')) {
    if (e.querySelector('img')) { e.classList.add('hai'); continue; }
    const dai = Math.max(...[...e.children].map(x => (x.lastChild.querySelector('.katex-html') || x.lastChild).textContent.length));
    e.classList.toggle('bon', dai <= 11 && e.children.length === 4);
    e.classList.toggle('hai', dai > 11 && dai <= 32);
  }
}

const den = so => { const e = $('#cau' + so); e.scrollIntoView({ block: 'start', behavior: 'smooth' }); e.querySelector('input')?.focus({ preventScroll: true }); };

function oPhieu(l, ds) {
  const so = c => h('button.s', { onclick: () => den(c.so), 'aria-label': `Đến câu ${c.so}` }, c.so);
  if (l === 'TN') {
    const g = h('div.luoi' + (ds.length > 10 ? '.cot2' : ''), ds.map((c, i) => h('div.dong' + (i % 2 ? '.nhat' : ''), { id: 'p' + c.so }, so(c), c.pa.map((_, k) => { const v = String.fromCharCode(65 + k); return h('i', { 'data-v': v, 'aria-hidden': 'true', onclick: () => dat(c, v) }, v); }))));
    if (ds.length > 10) { g.style.gridAutoFlow = 'column'; g.style.gridTemplateRows = `repeat(${Math.ceil(ds.length / 2)}, auto)`; }
    return g;
  }
  if (l === 'DS') return h('div', h('div.ds', { 'aria-hidden': 'true' }, h('span'), 'abcd'.slice(0, Math.max(...ds.map(c => c.pa.length))).split('').map(x => h('span', x))), ds.map(c => h('div.ds', { id: 'p' + c.so }, so(c), c.pa.map((_, i) => h('div.cap', { 'aria-hidden': 'true' }, ['D', 'S'].map(v => h('i', { 'data-v': i + v, onclick: () => { const g = (giaTri(c.so) || '-'.repeat(c.pa.length)).split(''); g[i] = v; dat(c, g.join('')); } }, v === 'D' ? 'Đ' : 'S')))))));
  return h('div.luoi', { style: 'gap:6px' }, ds.map(c => h('div.dong', { id: 'p' + c.so }, so(c), h('div.o-ngan', { 'aria-hidden': 'true', onclick: () => den(c.so) }))));
}

function denTiep(loc) {
  const ds = de.cau.filter(loc);
  if (!ds.length) return;
  const y = $('#thanh').getBoundingClientRect().bottom;
  den((ds.find(c => $('#cau' + c.so).getBoundingClientRect().top > y + 24) || ds[0]).so);
}

function tienDo() {
  const da = de.cau.filter(daLam).length, con = de.cau.length - da;
  $('#tong').textContent = $('#tong-phieu').textContent = `Đã làm ${da}/${de.cau.length} câu`;
  $('#tien').value = da;
  $('#bo-trong').textContent = 'Chưa xong (' + con + ')';
  $('#bo-trong').disabled = !con;
  $('#xem-lai').textContent = 'Đã đánh dấu (' + danhDau.size + ')';
  $('#xem-lai').disabled = !danhDau.size;
}

function veCau(c, dem = true) {
  const g = giaTri(c.so), e = $('#cau' + c.so), p = $('#p' + c.so);
  if (!e) return;
  if (c.loai === 'TN') {
    e.querySelectorAll('.chon input').forEach(i => { i.checked = i.value === g; });
    p.querySelectorAll('i').forEach(i => i.classList.toggle('to-chi', i.dataset.v === g));
  } else if (c.loai === 'DS') {
    e.querySelectorAll('.y-ds input').forEach((i, k) => { i.checked = g[k >> 1] === i.value; });
    p.querySelectorAll('i').forEach(i => i.classList.toggle('to-chi', g[+i.dataset.v[0]] === i.dataset.v[1]));
  } else {
    const o = $('input', e); if (o.value !== g) o.value = g;
    $('.o-ngan', p).textContent = g;
  }
  const xem = danhDau.has(c.so);
  e.classList.toggle('xem', xem); p.classList.toggle('xem', xem);
  $('.danh-dau', e).setAttribute('aria-pressed', xem);
  if (dem) tienDo();
}

function veTrangThaiLuu() {
  const e = $('#luu'); if (!e) return;
  const n = chuaLuu();
  if (!navigator.onLine || loiLienTiep) { e.className = 'hong'; e.textContent = conBanMay ? 'Chưa kết nối · Bài được giữ trên máy' : 'Chưa gửi, không lưu được tại máy. Báo giám thị.'; }
  else if (n && !conBanMay) { e.className = 'hong'; e.textContent = 'Chưa lưu tại máy. Đang gửi bài, đừng đóng trang.'; }
  else if (n) { e.className = ''; e.textContent = 'Đang lưu…'; }
  else if (luuLuc) { e.className = 'duoc'; e.textContent = `Đã lưu lúc ${gioGiay(luuLuc)}`; }
}

setInterval(() => { // đồng hồ theo giờ máy chủ
  const e = $('#gio');
  if (man !== 'lam' || !e || !nhip) return;
  const con = nhip.han_nop - gioMay();
  e.textContent = dongHo(con);
  e.classList.toggle('gan', con < 5 * 60000);
  if (con <= 0 && !khoaBai) hetGio();
}, 250);

function hetGio() {
  khoaBai = true;
  document.querySelectorAll('dialog').forEach(d => d.close());
  $('#de').classList.add('khoa'); $('#nop').disabled = true;
  che(h('h1', 'Hết giờ làm bài'), h('p', 'Bài đã khóa và đang được gửi. Em không tắt máy, không tải lại trang.'));
  if (chuaLuu() || suKien.length) henNhip(0); // tránh cả phòng gửi một nhịp trống cùng lúc
  setTimeout(() => { if (khoaBai && !nhip.nop_luc) { canNop = 'het_gio'; henNhip(0); } }, ngau(1000, 25000));
}

function moKhoa() {
  khoaBai = false; canNop = ''; boChe();
  $('#de')?.classList.remove('khoa'); if ($('#nop')) $('#nop').disabled = false;
  mach('Em được cộng thêm giờ. Làm tiếp nhé.');
  kiemToanManHinh();
}

async function hoiNop() {
  const thieu = de.cau.filter(c => !daLam(c)).map(c => c.so), xem = de.cau.filter(c => danhDau.has(c.so)).map(c => c.so);
  const k = await hop({
    ten: 'Nộp bài?', nut: 'Nộp bài', huy: 'Làm tiếp', noiDung: [
      thieu.length ? h('p.bao.canh', `Còn ${thieu.length} câu chưa làm xong: ${thieu.join(', ')}.`) : h('p.bao.duoc', `Em đã làm đủ ${de.cau.length} câu.`),
      xem.length > 0 && h('p.bao', `Câu em đã đánh dấu: ${xem.join(', ')}.`),
      h('p', 'Nộp rồi thì không sửa được nữa.'),
    ],
  });
  if (!k || khoaBai) return;
  khoaBai = true; canNop = 'tu_nop';
  che(h('h1', 'Đang nộp bài'), h('p', 'Chờ máy chủ báo đã nhận đủ. Nếu mạng chậm, máy sẽ tự gửi lại.'));
  henNhip(0);
}

function che(...con) { boChe(); document.body.append(h('div', { id: 'che', role: 'alertdialog' }, h('div.to', con))); }
function boChe() { $('#che')?.remove(); }

// ---------- Toàn màn hình và rời màn hình ----------

const toanManHinh = () => !!document.fullscreenElement || (innerHeight >= screen.height - 2 && innerWidth >= screen.width - 2) || !document.documentElement.requestFullscreen;
const vaoToanManHinh = () => document.documentElement.requestFullscreen({ navigationUI: 'hide' }).catch(() => { boQuaToanManHinh = true; });
let boQuaToanManHinh = false;

function kiemToanManHinh() {
  if (man !== 'lam' || khoaBai) return;
  if (toanManHinh() || boQuaToanManHinh) return boChe();
  che(h('h1', 'Mở toàn màn hình để làm bài'), h('p', 'Bài đã làm vẫn còn nguyên. Mỗi lần rời màn hình thi đều được báo cho giám thị.'),
    h('button.nut.chinh', { onclick: () => vaoToanManHinh().then(kiemToanManHinh) }, 'Mở toàn màn hình'));
}
document.addEventListener('fullscreenchange', () => {
  if (!document.fullscreenElement && man === 'lam' && !khoaBai) suKien.push({ loai: 'thoat_toan_man_hinh', ct: '' });
  kiemToanManHinh();
  if (phien !== b?.phien) return;
  if (man === 'cho') { manCho(); henNhip(ngau(150, 850)); }
});

const dangRoi = () => document.hidden || !document.hasFocus();
let roiTu = 0, henRoi = null;
function xemRoi() {
  clearTimeout(henRoi);
  henRoi = setTimeout(() => {
    if (man !== 'lam') { roiTu = 0; return; }
    if (dangRoi() && !roiTu) { roiTu = performance.now(); suKien.push({ loai: 'roi_man_hinh', ct: '' }); henNhip(0); }
    else if (!dangRoi() && roiTu) { suKien.push({ loai: 'quay_lai', ct: `sau ${Math.round((performance.now() - roiTu) / 1000)} giây` }); roiTu = 0; henNhip(0); }
  }, 700);
}
for (const s of ['blur', 'focus']) addEventListener(s, xemRoi);
document.addEventListener('visibilitychange', xemRoi);
for (const s of ['contextmenu', 'copy', 'cut', 'dragstart']) document.addEventListener(s, ev => { if (man === 'lam') ev.preventDefault(); });
addEventListener('beforeunload', ev => { if (b?.phien && chuaLuu() && man !== 'bi_day') { ev.preventDefault(); } });
addEventListener('online', () => henNhip(canNop || (b && chuaLuu()) ? ngau(0, 400) : ngau(300, 2200)));
addEventListener('offline', veTrangThaiLuu);

// ---------- Bắt đầu ----------

if (b?.phien) { // tải lại trang giữa chừng: tiếp tục phiên cũ, không cần đăng nhập lại
  khung(h('h1', 'Đang mở lại bài thi…'));
  if (!b.may_chu.includes(GOC)) { b.may_chu = [GOC, ...b.may_chu]; b.url = GOC; } // máy chủ vừa đổi địa chỉ, em mở link mới
  taiDe();
  henNhip(0);
} else manVao();
