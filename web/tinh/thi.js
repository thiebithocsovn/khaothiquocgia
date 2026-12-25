// Trang của học sinh: đăng nhập, chờ giờ, làm bài, nộp bài.
//
// Bài làm luôn nằm ở hai nơi: trong máy này (localStorage) và trên máy chủ (gửi sau vài giây).
// Mỗi lần sửa một câu mang số thứ tự tăng dần `lan`, nên máy chủ biết bản nào mới hơn.
import { $, h, thay, hop, mach, dongHo, gioGiay, deCau, phuongAn, congThuc, coTep, LOAI_TEP, MAY_CHU } from './chung.js';
import { congThi, thongTinThi } from './cong.js';

const HE_SO_PHIEN = 1e6;
const goc = $('#goc');
const GOC = MAY_CHU || location.origin; // máy chủ thi; trang này có thể nằm ở nơi khác (GitHub)
const cho = ms => new Promise(r => setTimeout(r, ms));
const ngau = (a, b) => a + Math.random() * (b - a);

const KHO = 'ktqg.';
const nho = {
  doc(k) { try { return JSON.parse(localStorage.getItem(KHO + k)); } catch { return null; } },
  ghi(k, v) { try { v == null ? localStorage.removeItem(KHO + k) : localStorage.setItem(KHO + k, JSON.stringify(v)); return true; } catch { return false; } },
};
let may = nho.doc('may');
if (!may) { may = [...crypto.getRandomValues(new Uint8Array(12))].map(x => x.toString(16).padStart(2, '0')).join(''); nho.ghi('may', may); }

// Phiên đang làm. tl: { câu: [lan, giá trị, đã lưu chưa] }. nop1: em đã bấm nộp phần đầu, đang chờ máy chủ nhận.
let b = nho.doc('bai');
let nhip = null;          // trả lời gần nhất của máy chủ
let deKin = null, de = null;
let lech = null;          // giờ máy chủ trừ đồng hồ đếm của trình duyệt; không dùng giờ của máy tính này
let loiLienTiep = 0, luuLuc = 0, dangGui = false, hen = null, henLuc = 0;
let canNop = '', man = '';
let danhDau = new Set(nho.doc('danh_dau') || []);
let khoaBai = false, dangMo = false, guiNgay = false;
let muonLam = false; // em đã bấm “Làm bài”, đang chờ máy chủ ghi giờ bắt đầu

const gioMay = () => lech == null ? Date.now() : performance.now() + lech;
let conBanMay = true;
const luuMay = () => { conBanMay = nho.ghi('bai', b); };
const chuaLuu = () => Object.values(b.tl).filter(t => !t[2]).length;
const giaTri = c => b.tl[c]?.[1] || '';
// Sự kiện chờ gửi nằm chung với bài trong máy, nên mất mạng rồi tải lại trang vẫn không mất.
const suKien = () => (b.sk ||= []);
// Máy chủ bản cũ không trả số đếm thì dùng số đếm trong máy.
const demViPham = (k, cu) => k.vi_pham == null ? cu || 0 : k.vi_pham + suKien().filter(s => VI_PHAM[s.loai]).length;
function ghiSuKien(loai, ct = '') { if (suKien().length < 400) suKien().push({ loai, ct, ...(lech != null && { t: Math.round(gioMay()) }) }); luuMay(); }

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
  const skNay = suKien().slice(0, 49), sk = [...skNay, ...(doiMay ? [{ loai: 'chuyen_may_chu', ct: url }] : [])];
  const nopLan = canNop;
  let nghi = 5000;
  try {
    const k = await goi(url, '/api/ts/nhip', { tl: gui, sk, roi: dangRoi(), nop: nopLan, khoa: !de || choPhan2(), da_tai_de: !!deKin, lam: muonLam, ...(b.nop1 && { nop_phan1: true }) }, doiMay ? 4000 : 8000);
    if (k.nhiem_ky < b.nhiem_ky) throw new Loi(0); // máy chính cũ vừa bật lại, không nghe theo
    if (doiMay) b.url = url;
    b.nhiem_ky = k.nhiem_ky;
    for (const { c, l } of gui) if (b.tl[c][0] === l) b.tl[c][2] = 1;
    b.sk = suKien().slice(skNay.length);
    b.vi_pham = demViPham(k, b.vi_pham); // máy chủ giữ số đếm chung cho mọi máy em từng ngồi
    if (nopLan && k.nop_luc) canNop = '';
    if (k.phan1_luc) b.nop1 = false;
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
  if (k.khoa && !de) moDe(k.khoa, k.khoa_th);
  else if (k.khoa_th && choPhan2()) moPhan2(k.khoa_th);
  if (k.nop_luc) { if (man !== 'xong') manXong(); }
  else if (k.trang_thai === 'ket_thuc' || k.trang_thai === 'da_cham') { if (man !== 'xong') manXong(); }
  else if (k.trang_thai === 'dang_thi' && k.gio_rieng && !k.lam_luc) { // đề đã mở, chờ em bấm “Làm bài”
    if (muonLam && !loiLienTiep && k.han_vao && k.gio > k.han_vao) muonLam = false;
    if (man !== 'cho' || veChoLuc !== dauCho()) manCho();
  }
  else if (k.trang_thai === 'dang_thi') {
    muonLam = false;
    const con = k.gio_rieng ? 0 : k.bat_dau - gioMay();
    if (con > 0) { if (man !== 'dem') manDem(); return con + ngau(50, 1500); } // các máy lấy khóa lệch nhau một chút
    if (de && !choPhan2() && (man !== 'lam' || phanVe !== phanNay())) sangPhan();
    if (de && khoaBai && canNop !== 'tu_nop' && !b.nop1 && !choPhan2() && k.han_nop > gioMay()) moKhoa(); // vừa được cộng giờ
    if (!de) { if (!['mo_lai', 'dem', 'lam'].includes(man) && !(man === 'cho' && dangMo)) manMoLai(); return 700; }
    if (choPhan2()) return 700;
  } else if (man !== 'cho') manCho();
  if (man === 'xong' && chuaLuu() === 0 && (k.trang_thai === 'ket_thuc' || k.trang_thai === 'da_cham')) {
    ketThuc(); return 60000;
  }
  return man === 'xong' ? 10000 : null;
}

function ketThuc() { nho.ghi('bai', null); nho.ghi('danh_dau', null); nho.ghi('cau_nay', null); }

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
  if (nhip?.trang_thai === 'dang_thi' && (!nhip.gio_rieng || nhip.lam_luc)) henNhip(0);
}

async function giaiPhan(khoa, kin, duoi = '') {
  const ro = moNiemPhong(tu64(khoa), kin, `de:${b.ca.ky_thi}:${b.em.ma_de}${duoi}`);
  return JSON.parse(await new Response(new Blob([ro]).stream().pipeThrough(new DecompressionStream('gzip'))).text());
}
const tu64 = s => Uint8Array.from(atob(s), c => c.charCodeAt(0));
async function voiDe(viec) {
  if (!deKin || dangMo) return;
  dangMo = true;
  try { await viec(); sangPhan(); }
  catch (e) {
    console.error(e);
    ghiSuKien('khong_mo_duoc_de', String(e).slice(0, 150));
    deKin = null; de = null; taiDe(); // bản tải về có thể hỏng: tải lại
  } finally { dangMo = false; }
}
const moDe = (khoa, khoaTH) => voiDe(async () => {
  const d = await giaiPhan(khoa, deKin);
  if (khoaTH && d.kin_th) await ghepThucHanh(d, khoaTH);
  de = d;
});
const moPhan2 = khoaTH => voiDe(() => ghepThucHanh(de, khoaTH));
async function ghepThucHanh(d, khoaTH) {
  const th = await giaiPhan(khoaTH, tu64(d.kin_th), ':th');
  d.cau = [...d.cau, ...th].sort((x, y) => x.so - y.so); delete d.kin_th;
}

// ---------- Đề chia hai phần: nộp phần đầu xong, máy chủ mới đưa khóa mở phần thực hành ----------

const phanNay = () => !nhip?.hai_phan ? 0 : nhip.phan1_luc ? 2 : 1;
const choPhan2 = () => phanNay() === 2 && !!de?.kin_th; // đã nộp phần đầu mà chưa mở được phần thực hành
const cauPhan = () => { const p = phanNay(); return !de ? [] : p ? de.cau.filter(c => (c.loai === 'TH') === (p === 2)) : de.cau; };
let phanVe = 0; // phần đang hiện trên màn hình
// Tên phần đầu, theo các loại câu có trong đề.
function tenPhan1() {
  const co = l => de.cau.some(c => l(c.loai)), tn = co(l => l !== 'TL' && l !== 'TH');
  return [tn && 'trắc nghiệm', co(l => l === 'TL') && 'tự luận'].filter(Boolean).join(' và ');
}
function sangPhan() {
  const p = phanNay(), truoc = phanVe, dangLam = man === 'lam';
  if (choPhan2()) return;
  if (p === 2) for (const c of cauPhan()) if (b.tl[c.so]) b.tl[c.so][2] = 0; // lúc còn ở phần đầu máy chủ không nhận câu thực hành: gửi lại cho chắc
  if (dangLam && p !== truoc) { khoaBai = false; canNop = ''; boChe(); document.querySelectorAll('dialog:not(#canh-bao)').forEach(d => d.close()); scrollTo({ top: 0 }); }
  manLam();
  if (!dangLam || p === truoc) return;
  mach(p === 2 ? `Máy chủ đã nhận phần ${tenPhan1()}. Em làm tiếp phần thực hành.` : `Thầy cô đã mở lại phần ${tenPhan1()}. Em làm xong thì nộp lại.`);
}

// Máy này còn giữ bài của ca trước (tắt máy khi chưa kịp dọn): cất riêng để em ca này đăng nhập.
async function boBaiCaCu() {
  const ca = await goi(b.url, '/api/ts/ca?ma=' + b.ca.ma).catch(e => e.ma === 404 ? {} : null);
  if (!ca || ca.ky_thi === b.ca.ky_thi && ['cho', 'dang_thi'].includes(ca.trang_thai)) return false;
  nho.ghi('bai_cu', b);
  boPhien();
  return true;
}
function boPhien() { clearTimeout(hen); nho.ghi('bai', null); nho.ghi('danh_dau', null); nho.ghi('cau_nay', null); tepCho.clear(); b = null; nhip = null; de = deKin = null; danhDau = new Set(); }

// ---------- Màn hình ----------

function khung(...con) { document.body.classList.remove('lam'); boChe(); return thay(goc, h('main.giua', h('div.to.xep', con))); }

let maTrenDuong = (new URLSearchParams(location.search).get('ca') || '').replace(/\D/g, '').slice(0, 6);

// Nhập đủ số báo danh và mã kỳ thi thì họ tên, lớp tự hiện. Đúng người thì nút “Vào thi” mới bấm được.
function manVao(baoTruoc) {
  man = 'vao';
  const url = b?.url || GOC;
  const daNhap = globalThis.KT_PHIEU;
  delete globalThis.KT_PHIEU;
  const { oSbd, oMa, phieu: the, hien, cacO } = daNhap || thongTinThi(b?.em?.sbd || '', b?.ca?.ma || maTrenDuong);
  oSbd.readOnly = oMa.readOnly = false;
  const oLop = h('input', { name: 'lop', autocomplete: 'off', autocapitalize: 'characters', maxlength: 20, value: b?.em?.lop || '' });
  const theLop = h('label.o', { hidden: true }, 'Lớp', oLop, h('small', 'Kỳ thi này cần xác nhận thêm lớp.'));
  const oRieng = h('input', { name: 'ma_rieng', type: 'password', autocomplete: 'off', inputmode: 'numeric', maxlength: 6, pattern: '[0-9]{6}', title: 'Mã riêng gồm 6 chữ số' });
  const theRieng = h('label.o', { hidden: true }, 'Mã riêng', oRieng, h('small', '6 chữ số in trên phiếu dự thi của em'));
  const bao = h('div', { role: 'alert', hidden: true });
  const nut = h('button.nut.chinh.lon', { type: 'submit', disabled: true }, 'Vào thi');
  const xem = h('button.nut.chinh.lon', { type: 'submit' }, 'Đăng nhập');
  const cacNhap = [oSbd, oMa, oLop, oRieng];
  let phieu = null, luot = 0, henTra, dangVao = false;
  const sua = h('button.nut-chu.sua-phieu', { type: 'button', hidden: true, onclick: () => {
    if (dangVao) return;
    ++luot;
    clearTimeout(henTra);
    phieu = null; nut.disabled = true; bao.hidden = true;
    oRieng.value = oLop.value = '';
    theLop.hidden = theRieng.hidden = true;
    oLop.required = oRieng.required = false;
    hien(''); hienPhieu('nhap');
    oSbd.select();
  } }, 'Sửa thông tin');
  // Cổng GitHub hiển thị phiếu xác nhận thay cho các ô nhập, không yêu cầu đăng nhập lại.
  function hienPhieu(buoc) {
    if (!MAY_CHU) return;
    const dung = buoc === 'dung', nhap = buoc === 'nhap';
    const them = nhap && (!theRieng.hidden || !theLop.hidden);
    mau.dataset.buoc = buoc;
    for (const o of cacO) o.hidden = !nhap || them;
    const tieuDe = dung ? 'Thông tin thí sinh' : them ? 'Xác nhận thí sinh' : nhap ? 'Đăng nhập thí sinh' : 'Đang kiểm tra thông tin';
    $('.tieu-de-cong h1', goc).textContent = tieuDe;
    $('.than-cong', goc).setAttribute('aria-label', tieuDe);
    nut.hidden = !dung;
    nut.type = dung ? 'submit' : 'button';
    sua.hidden = !dung && !them;
    xem.hidden = !nhap;
    xem.disabled = !nhap;
    xem.textContent = them ? 'Xác nhận' : 'Đăng nhập';
    the.hidden = nhap && !the.textContent;
  }
  const duLieu = () => ({ sbd: oSbd.value.trim(), ma_ca: oMa.value, giao_dien: 3140,
    ...(!theRieng.hidden && { ma_rieng: oRieng.value.trim() }), ...(!theLop.hidden && { lop: oLop.value.trim() }) });
  const loi = (chu, nutThem) => { thay(bao, h('p.bao.loi', chu, nutThem && [' ', nutThem])); bao.hidden = false; };
  const con = so => so === luot && man === 'vao' && mau.isConnected;

  async function tra(so) {
    if (!con(so)) return;
    const y = duLieu();
    xem.disabled = true;
    xem.textContent = 'Đang kiểm tra…';
    hien('Đang kiểm tra…');
    try {
      const k = await goi(url, '/api/ts/tra-cuu', y);
      if (!con(so)) return;
      if ((!k.ho_ten || !k.ca) && !k.can_ma_rieng && !k.can_lop) {
        throw new Loi(409, { loi: 'Máy chủ chưa trả về thông tin thí sinh. Em báo giám thị kiểm tra lại.' });
      }
      globalThis.KT_NHO_MAY?.();
      bao.hidden = true;
      theRieng.hidden = !k.can_ma_rieng; oRieng.required = !!k.can_ma_rieng;
      theLop.hidden = !k.can_lop; oLop.required = !!k.can_lop;
      if (!k.ho_ten || !k.ca) {
        hien(MAY_CHU ? '' : k.can_ma_rieng ? 'Nhập thêm mã riêng để xem họ tên.' : 'Nhập thêm lớp để xem họ tên.');
        hienPhieu('nhap');
        if (MAY_CHU) (k.can_ma_rieng ? oRieng : oLop).focus();
        return;
      }
      phieu = { ...y, ca: k.ca, ho_ten: k.ho_ten };
      hien(MAY_CHU ? '' : 'Đúng là em thì bấm “Vào thi”. Không đúng thì xem lại hai ô ở trên.', k);
      nut.disabled = false;
      hienPhieu('dung');
    } catch (e) {
      if (!con(so)) return;
      hien(MAY_CHU ? '' : 'Chưa xác nhận được họ tên và lớp.');
      hienPhieu('nhap');
      if (e.ma) return loi(e.message);
      // Mất mạng hoặc máy chủ chưa bật: báo cho em biết và tự thử lại.
      const cu = MAY_CHU && await goi(url, '/api/ts/ca').then(() => true, () => false); // máy chủ còn sống mà không có đường tra cứu
      if (!con(so)) return;
      loi(cu ? 'Máy chủ của trường đang dùng bản cũ. Em báo thầy cô tải bản KhaoThi mới.' : MAY_CHU ? 'Chưa kết nối được với trường. Trang sẽ tự thử lại. Em có thể chọn “Đổi máy chủ” bên dưới.' : 'Chưa liên lạc được máy chủ. Kiểm tra dây mạng; trang sẽ tự thử lại.');
      henTra = setTimeout(() => tra(so), ngau(3000, 5400));
    }
  }
  function datLich(doiEm, sau = MAY_CHU ? 700 : 460) {
    if (dangVao) return;
    const so = ++luot;
    clearTimeout(henTra); phieu = null; nut.disabled = true; bao.hidden = true;
    if (doiEm) {
      oRieng.value = oLop.value = '';
      theRieng.hidden = theLop.hidden = true; oRieng.required = oLop.required = false;
    }
    if (MAY_CHU) { hien(''); hienPhieu('nhap'); }
    if (!oSbd.value.trim() || oMa.value.length !== 6) return hien(MAY_CHU ? '' : 'Nhập đủ số báo danh và mã kỳ thi, họ tên và lớp của em sẽ tự hiện ở đây.');
    if (!theRieng.hidden && !/^[0-9]{6}$/.test(oRieng.value)) return hien(MAY_CHU ? '' : 'Nhập đủ 6 chữ số của mã riêng.');
    if (!theLop.hidden && !oLop.value.trim()) return hien(MAY_CHU ? '' : 'Nhập thêm lớp để xem họ tên.');
    if (!MAY_CHU || daNhap && so === 1) { hien('Đang kiểm tra…'); hienPhieu('tra'); }
    henTra = setTimeout(() => tra(so), sau);
  }
  for (const o of cacNhap) o.addEventListener('input', () => datLich(o === oSbd || o === oMa));
  const viec = async ev => {
    ev.preventDefault();
    if (MAY_CHU && !phieu && !xem.disabled) return datLich(false, 0);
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
      if (e.ma) { phieu = null; hien('Em kiểm tra lại thông tin trước khi vào thi.'); hienPhieu('nhap'); }
      loi(e.message, e.ma && e.ma !== 429 && h('button.nut-chu', { type: 'button', style: 'padding:0', onclick: () => datLich(false, 0) }, 'Kiểm tra lại'));
    }
  };
  const mau = h('form.xep', { onsubmit: viec }, baoTruoc && h('p.bao', baoTruoc), cacO, theLop, theRieng, the, bao, nut, MAY_CHU && [xem, sua]);
  document.body.classList.remove('lam'); boChe();
  thay(goc, congThi(mau, !!MAY_CHU, true, globalThis.KT_DOI_MAY));
  if (!daNhap) (!oSbd.value ? oSbd : oMa).focus({ preventScroll: true });
  datLich(false, 0);
}

function nhanPhien(url, k) {
  // Ghép bài đang có trong máy (nếu cùng em, cùng ca) với bài trên máy chủ: lần sửa mới hơn thắng.
  const cung = b && b.ca?.ky_thi === k.ca.ky_thi && b.em?.sbd === k.thi_sinh.sbd, cu = cung ? b.tl : {}, sk = cung ? suKien() : [];
  if (!Object.keys(cu).length) { danhDau = new Set(); nho.ghi('danh_dau', null); nho.ghi('cau_nay', null); }
  const tl = {};
  for (const [c, t] of Object.entries(cu)) tl[c] = [t[0], t[1], 0];
  for (const t of k.tra_loi || []) if (!tl[t.c] || t.l >= tl[t.c][0]) tl[t.c] = [t.l, t.g, 1];
  const lonNhat = Math.max(0, ...Object.values(tl).map(t => t[0]));
  b = { ca: k.ca, em: k.thi_sinh, phien: k.phien, url, may_chu: [...new Set([GOC, ...k.may_chu])], nhiem_ky: k.nhip.nhiem_ky, tl, dem: Math.max(lonNhat, k.phien_so * HE_SO_PHIEN), sk, vi_pham: cung && b.vi_pham || 0, nop1: cung && !!b.nop1,
    tep: (k.tep || []).reduce((a, t) => ((a[t.c] ||= []).push(t), a), {}) };
  b.vi_pham = demViPham(k.nhip, b.vi_pham);
  tepCho.clear();
  luuMay();
  loiLienTiep = 0; deKin = de = null; khoaBai = false; canNop = ''; man = ''; muonLam = false;
  nhip = k.nhip;
  taiDe();
  henNhip(theoTrangThai(k.nhip) ?? 500);
}

async function choDoiMay(url, y) {
  man = 'doi_may';
  khung(h('h1', 'Đang chờ vào lại bài thi'), h('p.bao', 'Số báo danh này vừa được dùng ở máy khác.'),
    h('p', h('b', 'Máy cũ mất mạng, bị tắt hoặc đã đóng trang thi: '), 'em chờ ở đây, trang tự vào sau khoảng một phút. Bài đã lưu vẫn còn.'),
    h('p', h('b', 'Máy cũ vẫn đang mở bài thi: '), 'em giơ tay báo giám thị để được chuyển sang máy này.'),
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

// Phòng chờ chỉ vẽ lại khi có gì đổi, để nút “Làm bài” không bị thay đúng lúc em bấm.
let veChoLuc = '';
const dauCho = () => [nhip?.trang_thai, !!deKin, muonLam, !!nhip?.han_vao && nhip.gio > nhip.han_vao].join();
function manCho() {
  man = 'cho'; veChoLuc = dauCho();
  khung(h('div.ten-ca', h('h1', b.ca.ten), h('p', [b.ca.mon && `Môn ${b.ca.mon}`, `${Math.round(b.ca.thoi_luong / 60)} phút`].filter(Boolean).join(', '))), theEm(),
    nhip?.gio_rieng ? phanLamBai() : deKin ? h('p.bao.duoc', 'Máy này đã sẵn sàng. Đề sẽ tự mở khi đến giờ, em không cần bấm gì.') : h('p.bao', 'Đang tải đề về máy (đề còn khóa)…'),
    nhip?.hai_phan && h('p.bao', `Bài có hai phần. Em làm phần trắc nghiệm trước, nộp xong thì phần thực hành mới mở. ${Math.round(b.ca.thoi_luong / 60)} phút tính chung cho cả hai phần.`),
    h('p.bao.canh', 'Trong giờ làm bài, em không chuyển tab, không bấm chuột phải, không thoát toàn màn hình. Mỗi lần như vậy màn hình hiện cảnh báo gian lận và giám thị được báo.'),
    h('p.mo', 'Nếu họ tên không phải của em, báo giám thị ngay.'),
    !nhip?.gio_rieng && !toanManHinh() && h('button.nut.chinh', { style: 'width:100%', onclick: () => vaoToanManHinh().then(manCho) }, 'Mở toàn màn hình'),
    h('button.nut-chu', { onclick: thoat }, 'Không phải em? Thoát ra'));
}

// Giờ riêng từng em: đồng hồ chỉ chạy khi em bấm nút này và máy chủ đã nhận.
function phanLamBai() {
  const phut = Math.round(b.ca.thoi_luong / 60), mo = nhip.trang_thai === 'dang_thi', het = mo && nhip.han_vao && nhip.gio > nhip.han_vao;
  if (het) return h('p.bao.loi', { role: 'alert' }, 'Đã quá giờ vào làm bài của kỳ thi này. Em báo thầy cô.');
  const duoc = mo && deKin && !muonLam;
  return h('div.xep', h('p.bao' + (duoc ? '.duoc' : ''), { role: 'status' }, muonLam ? 'Đang mở đề…' : !deKin ? 'Đang tải đề về máy (đề còn khóa)…' : mo ? `Đề đã mở. Em có ${phut} phút, tính từ lúc bấm “Làm bài”.` : `Máy này đã sẵn sàng. Khi thầy cô mở đề, em bấm “Làm bài” để bắt đầu. Em có ${phut} phút, tính từ lúc bấm.`),
    h('p.bao.canh', { id: 'che-mang', role: 'alert', hidden: !loiLienTiep }, 'Máy này đang mất kết nối nên chưa mở được đề. Có mạng lại thì trang tự vào tiếp.'),
    h('button.nut.chinh.lon', { type: 'button', style: 'width:100%', disabled: !duoc, onclick: bamLam }, 'Làm bài'));
}
function bamLam() {
  muonLam = true;
  if (!toanManHinh()) vaoToanManHinh(); // trình duyệt chỉ cho mở toàn màn hình ngay lúc em bấm
  manCho();
  henNhip(0);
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
  man = 'bi_day'; clearTimeout(hen); dongCanhBao();
  if (await boBaiCaCu()) return manVao();
  const n = chuaLuu();
  khung(h('h1', 'Bài thi đang mở ở máy khác'), h('p', 'Số báo danh này vừa đăng nhập ở một máy khác, nên máy này ngừng nhận bài. Nếu không phải em làm, báo giám thị ngay.'),
    n > 0 && h('p.bao.canh', `Máy này còn giữ ${n} câu chưa gửi được. Đăng nhập lại ở máy này thì các câu đó được gửi tiếp.`),
    h('button.nut.chinh', { onclick: dangNhapLai }, 'Đăng nhập lại ở máy này'));
}
// Về trang đăng nhập mà vẫn giữ bài trong máy; vào lại đúng ca thì hai phần được ghép với nhau.
function dangNhapLai() { clearTimeout(hen); b.phien = ''; luuMay(); manVao(); }

// Vừa mở lại trang giữa giờ thi (rớt mạng, máy treo, lỡ đóng trình duyệt): nối tiếp phiên cũ, không phải nhập lại.
function manMoLai() {
  man = 'mo_lai';
  khung(h('h1', 'Đang mở bài thi…'), h('p', { id: 'mo-lai', role: 'status' }), theEm(),
    h('div.xep', { id: 'mo-lai-nut', hidden: true }, h('button.nut.chinh', { type: 'button', style: 'width:100%', onclick: ev => noiLai(ev.target) }, 'Thử lại ngay'),
      h('button.nut', { type: 'button', style: 'width:100%', onclick: dangNhapLai }, 'Đăng nhập lại bằng số báo danh')));
  veTrangThaiLuu();
}

// Em bấm sau khi rớt mạng. Còn phiên thì nối tiếp ngay; máy chủ không nhận phiên nữa thì guiNhip đưa ra màn hình đăng nhập.
// Chưa có mạng thì vẫn ở lại bài để em làm tiếp.
async function noiLai(nut) {
  const chu = nut.textContent, truoc = man;
  nut.disabled = true; nut.textContent = 'Đang kết nối…';
  while (dangGui) await cho(100);
  await guiNhip();
  nut.disabled = false; nut.textContent = chu;
  if (loiLienTiep) mach(truoc === 'lam' ? 'Vẫn chưa có mạng. Em cứ làm tiếp, bài được giữ trên máy này.' : 'Vẫn chưa kết nối được máy chủ.', true);
  else if (man === 'lam') mach(chuaLuu() ? 'Đã vào lại. Đang gửi bài…' : 'Đã vào lại. Máy chủ đã nhận đủ bài của em.');
}

function manXong() {
  man = 'xong';
  const da = Object.values(b.tl).filter(t => t[1] && t[1].replace(/-/g, '')).length;
  dongCanhBao();
  const chuaLam = nhip.gio_rieng && !nhip.lam_luc;
  const hetGio1 = nhip.nop_luc && nhip.nop_luc >= nhip.han_nop;
  khung(h('h1', hetGio1 ? 'Hết giờ, bài đã tự nộp' : nhip.nop_luc ? 'Đã nộp bài' : 'Kỳ thi đã kết thúc'),
    chuaLam ? h('p.bao.canh', 'Em chưa bấm “Làm bài” nên chưa có bài trong kỳ thi này. Em báo thầy cô.') : b.muon || chuaLuu() ? h('p.bao.canh', 'Có câu trả lời chưa được xác nhận đúng hạn. Em giữ nguyên màn hình và báo giám thị.')
      : h('p.bao.duoc', nhip.nop_luc ? `Máy chủ nhận bài lúc ${gioGiay(nhip.nop_luc)}. Em đã trả lời ${da} câu.` : 'Bài của em nằm trên máy chủ.'),
    theEm(), h('p.mo', 'Em ngồi tại chỗ và chờ giám thị hướng dẫn.'),
    !chuaLuu() && h('button.nut-chu', { onclick: () => { boPhien(); maTrenDuong = ''; manVao(); } }, 'Vào kỳ thi khác'));
  if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
}

// ---------- Màn hình làm bài ----------

const TEN_PHAN = {
  TN: ['Câu trắc nghiệm nhiều lựa chọn', 'Mỗi câu chọn một phương án.'],
  DS: ['Câu trắc nghiệm đúng sai', 'Ở mỗi ý, chọn đúng hoặc sai.'],
  TLN: ['Câu trả lời ngắn', 'Gõ đáp số vào ô. Số thập phân dùng dấu phẩy hoặc dấu chấm đều được.'],
  GN: ['Câu ghép nối', 'Với mỗi ý bên trái, chọn chữ cái của ý phù hợp ở cột bên phải.'],
  TL: ['Câu tự luận', 'Viết bài làm vào khung. Bài tự lưu trong lúc em viết.'],
  TH: ['Bài thực hành', 'Làm trên máy theo từng yêu cầu, rồi nộp bài ở cuối câu.'],
};
const LOAI = Object.keys(TEN_PHAN), LA_MA = ['I', 'II', 'III', 'IV', 'V', 'VI'];
const nhieuY = c => c.loai === 'DS' || c.loai === 'GN';
const daLam = c => { const g = giaTri(c.so); return nhieuY(c) ? g.length === c.pa.length && !g.includes('-') : g.trim() !== ''; };
const chonY = (c, i, v) => { const g = (giaTri(c.so) || '-'.repeat(c.pa.length)).split(''); g[i] = v; dat(c, g.join('')); };
// Đang làm câu thực hành thì em phải mở phần mềm khác, nên không giữ toàn màn hình và không tính rời màn hình.
const coThucHanh = () => cauPhan().some(c => c.loai === 'TH');
// Loại hình “Kiểm tra tại trường”: mỗi lúc một câu, đi tới lui tự do.
const tungCau = () => b?.ca.loai_hinh === 'tai_truong';
let cauNay = 1;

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
  man = 'lam'; phanVe = phanNay();
  document.body.classList.add('lam');
  if ((nhip?.gio_rieng || phanVe) && coThucHanh() && document.fullscreenElement) document.exitFullscreen().catch(() => {}); // câu thực hành cần mở phần mềm khác
  const phan = LOAI.map(l => [l, de.cau.filter(c => c.loai === l)]).filter(p => p[1].length), nhieu = phan.length > 1 || phanVe;
  const tren = [], duoi = [], cau = cauPhan();
  phan.forEach(([l, ds], i) => {
    if (!cau.includes(ds[0])) return;
    const ten = nhieu ? `Phần ${LA_MA[i]}. ${TEN_PHAN[l][0]}` : TEN_PHAN[l][0];
    tren.push(h('section.phan', h('h2', ten), h('p.loi-dan', TEN_PHAN[l][1]), ds.map((c, j) => theCau(c, ds[j - 1]))));
    duoi.push(h('h3', nhieu ? `Phần ${LA_MA[i]}` : 'Bài làm'), oPhieu(l, ds));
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
        h('button.nut.chinh', { id: 'nop', onclick: hoiNop }, phanVe !== 1 ? 'Nộp bài' : tenPhan1() === 'trắc nghiệm' ? 'Nộp trắc nghiệm' : 'Nộp phần đầu')),
      h('div', { id: 'mat-mang', role: 'alert', hidden: true }, h('span', h('b', 'Mất kết nối với máy chủ. '), 'Em cứ làm tiếp, bài được giữ trên máy này và tự gửi khi có mạng.'),
        h('button.nut.gon', { type: 'button', onclick: ev => noiLai(ev.target) }, 'Đăng nhập lại'))),
    h('div', { id: 'bai' },
      h('main', { id: 'de', lang: 'vi' },
        h('div.tom-bai', h('div.hang', h('h1', b.ca.ten), h('span', { id: 'tong' })),
          h('progress', { id: 'tien', max: cau.length, value: 0, 'aria-label': 'Số câu đã làm' }),
          h('div.hang', h('button.nut.gon', { id: 'bo-trong', onclick: () => denTiep(c => !daLam(c)) }),
            h('button.nut.gon', { id: 'xem-lai', onclick: () => denTiep(c => danhDau.has(c.so)) }))),
        phanVe === 1 && h('p.bao', { id: 'hai-phan' }, `Đây là phần ${tenPhan1()}. Nộp xong phần này, phần thực hành mới mở. Giờ tính chung cho cả hai phần.`),
        phanVe === 2 && h('p.bao.duoc', { id: 'hai-phan' }, `Phần ${tenPhan1()} đã nộp lúc ${gioGiay(nhip.phan1_luc)}, không sửa được nữa. Em làm phần thực hành rồi bấm “Nộp bài”.`), tren,
        tungCau() && h('nav.di-lai', { 'aria-label': 'Chuyển câu' }, h('button.nut', { id: 'cau-truoc', onclick: () => den(cauNay - 1) }, 'Câu trước'), h('span', { id: 'cau-may', role: 'status' }), h('button.nut.chinh', { id: 'cau-sau', onclick: () => den(cauNay + 1) }, 'Câu sau'))),
      h('aside.phieu', { 'aria-label': 'Phiếu trả lời' }, h('h2', 'Phiếu trả lời'), duoi, h('p.tong', { id: 'tong-phieu' }))));
  congThuc($('#de'));
  chiaCot();
  for (const c of cau) veCau(c, false);
  tienDo();
  veTrangThaiLuu();
  if (khoaBai) $('#de').classList.add('khoa');
  if (tungCau()) { $('#bai').classList.add('tung-cau'); hienCau(Math.min(cau.at(-1).so, Math.max(cau[0].so, nho.doc('cau_nay') || 1))); }
  kiemToanManHinh();
}

function hienCau(so) {
  const cau = cauPhan();
  cauNay = so; nho.ghi('cau_nay', so);
  document.querySelectorAll('#de .cau').forEach(e => e.classList.toggle('nay', e.id === 'cau' + so));
  document.querySelectorAll('#de .phan').forEach(e => e.classList.toggle('nay', !!$('.cau.nay', e)));
  document.querySelectorAll('.phieu .s').forEach(e => { const x = e.dataset.so === String(so); e.classList.toggle('nay', x); x ? e.setAttribute('aria-current', 'true') : e.removeAttribute('aria-current'); });
  $('#cau-may').textContent = `Câu ${so}/${cau.at(-1).so}`;
  $('#cau-truoc').disabled = so <= cau[0].so; $('#cau-sau').disabled = so >= cau.at(-1).so;
}

function theCau(c, truoc) {
  let o;
  if (c.loai === 'TN') {
    o = h('div.chon', { role: 'radiogroup', 'aria-label': `Câu ${c.so}` }, c.pa.map((p, i) => {
      const k = String.fromCharCode(65 + i);
      return h('label', h('input', { type: 'radio', name: 'c' + c.so, value: k, onchange: () => dat(c, k) }), h('span.tron', k), h('span', phuongAn(p)));
    }));
  } else if (c.loai === 'GN') {
    const chu = c.phai.map((_, i) => String.fromCharCode(65 + i));
    o = h('div.y-gn', h('ol.cot-phai', { 'aria-label': 'Cột bên phải' }, c.phai.map((p, i) => h('li', h('b', chu[i] + '.'), h('span', phuongAn(p))))),
      h('div.cot-trai', c.pa.map((p, i) => h('div.y-noi', { role: 'radiogroup', 'aria-label': `Ý ${i + 1}` }, h('div.nd-y', h('b', i + 1 + '. '), phuongAn(p)),
        h('div.chu-noi', chu.map(v => h('label', h('input', { type: 'radio', name: `c${c.so}n${i}`, value: v, 'aria-label': `Ý ${i + 1} nối với ${v}`, onchange: () => chonY(c, i, v) }), h('span.tron', v))))))));
  } else if (c.loai === 'TL') {
    const dem = h('small.mo'), t = h('textarea', { name: 'c' + c.so, rows: 8, maxlength: 6500, spellcheck: 'false', 'aria-label': `Bài làm câu ${c.so}`, placeholder: 'Viết bài làm ở đây', value: giaTri(c.so) });
    const cao = () => { t.style.height = 'auto'; t.style.height = Math.max(200, t.scrollHeight + 4) + 'px'; const n = t.value.trim() ? t.value.trim().split(/\s+/).length : 0; dem.textContent = n ? `${n} từ` : ''; };
    t.addEventListener('input', () => { dat(c, t.value); cao(); });
    t.cao = cao; requestAnimationFrame(cao);
    o = h('div.tu-luan', t, dem);
  } else if (c.loai === 'TH') {
    o = h('div.nop-tep', { id: 'tep' + c.so });
    requestAnimationFrame(() => veTep(c));
  } else if (c.loai === 'DS') {
    const chon = (i, v) => chonY(c, i, v);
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

const den = so => {
  const e = $('#cau' + so); if (!e) return;
  if (tungCau()) { hienCau(so); $('textarea', e)?.cao(); if ($('#de').getBoundingClientRect().top < 0) scrollTo({ top: 0 }); }
  else e.scrollIntoView({ block: 'start', behavior: 'smooth' });
  e.querySelector('input:not([type=file]), textarea')?.focus({ preventScroll: true });
};

function oPhieu(l, ds) {
  const so = c => h('button.s', { 'data-so': c.so, onclick: () => den(c.so), 'aria-label': `Đến câu ${c.so}` }, c.so);
  if (l === 'TN') {
    const g = h('div.luoi' + (ds.length > 10 ? '.cot2' : ''), ds.map((c, i) => h('div.dong' + (i % 2 ? '.nhat' : ''), { id: 'p' + c.so }, so(c), c.pa.map((_, k) => { const v = String.fromCharCode(65 + k); return h('i', { 'data-v': v, 'aria-hidden': 'true', onclick: () => dat(c, v) }, v); }))));
    if (ds.length > 10) { g.style.gridAutoFlow = 'column'; g.style.gridTemplateRows = `repeat(${Math.ceil(ds.length / 2)}, auto)`; }
    return g;
  }
  if (l === 'DS') return h('div', h('div.ds', { 'aria-hidden': 'true' }, h('span'), 'abcd'.slice(0, Math.max(...ds.map(c => c.pa.length))).split('').map(x => h('span', x))), ds.map(c => h('div.ds', { id: 'p' + c.so }, so(c), c.pa.map((_, i) => h('div.cap', { 'aria-hidden': 'true' }, ['D', 'S'].map(v => h('i', { 'data-v': i + v, onclick: () => chonY(c, i, v) }, v === 'D' ? 'Đ' : 'S')))))));
  return h('div.luoi', { style: 'gap:6px' }, ds.map(c => h('div.dong', { id: 'p' + c.so }, so(c), h('div.o-ngan', { 'aria-hidden': 'true', onclick: () => den(c.so) }))));
}

function denTiep(loc) {
  const ds = cauPhan().filter(loc);
  if (!ds.length) return;
  if (tungCau()) return den((ds.find(c => c.so > cauNay) || ds[0]).so);
  const y = $('#thanh').getBoundingClientRect().bottom;
  den((ds.find(c => $('#cau' + c.so).getBoundingClientRect().top > y + 24) || ds[0]).so);
}

function tienDo() {
  const cau = cauPhan(), da = cau.filter(daLam).length, con = cau.length - da, xem = cau.filter(c => danhDau.has(c.so)).length;
  $('#tong').textContent = $('#tong-phieu').textContent = `Đã làm ${da}/${cau.length} câu`;
  $('#tien').value = da;
  $('#bo-trong').textContent = 'Chưa xong (' + con + ')';
  $('#bo-trong').disabled = !con;
  $('#xem-lai').textContent = 'Đã đánh dấu (' + xem + ')';
  $('#xem-lai').disabled = !xem;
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
  } else if (c.loai === 'GN') {
    e.querySelectorAll('.y-noi').forEach((y, k) => y.querySelectorAll('input').forEach(i => { i.checked = g[k] === i.value; }));
    $('.o-ngan', p).textContent = g.replace(/-/g, '') ? [...g].map((x, i) => i + 1 + (x === '-' ? '…' : x)).join(' ') : '';
  } else if (c.loai === 'TH') {
    const n = g.trim() ? g.split('\n').length : 0;
    $('.o-ngan', p).textContent = !n ? '' : c.nop === 'truc_tiep' ? 'Đã xong' : g.includes('://') ? `${n} bài nộp` : `${n} tệp`;
  } else {
    const o = $('input, textarea', e); if (o.value !== g) { o.value = g; o.cao?.(); }
    $('.o-ngan', p).textContent = c.loai === 'TL' ? (g.trim() ? 'Đã viết' : '') : g;
  }
  const xem = danhDau.has(c.so);
  e.classList.toggle('xem', xem); p.classList.toggle('xem', xem);
  $('.danh-dau', e).setAttribute('aria-pressed', xem);
  if (dem) tienDo();
}

// ---------- Nộp tệp của câu thực hành ----------

const tepCho = new Map(); // câu -> các tệp đang gửi. Chỉ ở trong bộ nhớ: tải lại trang thì phải chọn lại.
const dangGuiTep = () => [...tepCho.values()].flat().filter(t => !t.hong).length;
const TEP_NHIEU = 5, LK_NHIEU = 5;
// Máy chủ từ bản 3.8 nhận tệp tới 1 GB và nhận từng phần. Máy chủ cũ hơn chỉ nhận một lượt, tới 10 MB.
const tepTo = () => b.ca.tep_to || 10 * 1048576, chuTo = () => tepTo() >= 1073741824 ? '1 GB' : '10 MB';
const GUI_NOT = 14.5 * 60000; // tệp chọn trước giờ nộp được gửi nốt; máy chủ nhận trong 15 phút
const lienKet = c => giaTri(c.so).split('\n').filter(x => /^https?:\/\//.test(x));

// Trả về địa chỉ đầy đủ, hoặc chuỗi rỗng khi không phải liên kết.
function docLienKet(s) {
  s = s.trim();
  if (!/^https?:\/\//i.test(s)) s = 'https://' + s;
  try { const u = new URL(s); return /^[^.\s]+(\.[^.\s]+)+$/.test(u.hostname) && !u.username && u.href.length <= 2000 ? u.href : ''; } catch { return ''; }
}

function veTep(c) {
  const e = $('#tep' + c.so); if (!e) return;
  if (c.nop === 'truc_tiep') {
    const xong = giaTri(c.so) !== '';
    return void thay(e, h('p', 'Câu này thầy cô chấm trực tiếp tại máy của em. Làm xong thì bấm nút dưới đây rồi giơ tay.'),
      h('div.hang', h('button.nut' + (xong ? '' : '.chinh'), { type: 'button', disabled: khoaBai, onclick: () => { dat(c, xong ? '' : 'Đã làm xong'); veTep(c); } }, xong ? 'Chưa xong, làm tiếp' : 'Em đã làm xong'), xong && h('b.xong-tep', { role: 'status' }, 'Đã báo làm xong. Chờ thầy cô đến chấm.')));
  }
  const lk = c.nop ? lienKet(c) : [], loai = LOAI_TEP[c.loai_tep];
  const oLK = h('input', { type: 'text', inputmode: 'url', maxlength: 2000, autocomplete: 'off', spellcheck: 'false', placeholder: 'Dán liên kết vào đây', 'aria-label': `Liên kết bài làm câu ${c.so}`, value: e.dataset.goDo || '', oninput: ev => { e.dataset.goDo = ev.target.value; } });
  const nhanLK = ev => {
    ev.preventDefault();
    const u = docLienKet(oLK.value);
    e.dataset.loi = !oLK.value.trim() ? 'Em chưa dán liên kết.' : !u ? 'Đây chưa phải là một liên kết. Em chép lại cả địa chỉ, bắt đầu bằng https://' : lk.includes(u) ? 'Liên kết này đã nộp rồi.' : '';
    if (e.dataset.loi) return veTep(c);
    e.dataset.goDo = ''; ghiTep(c, [...lk, u]);
  };
  const phanLK = c.nop && [lk.length > 0 && h('ul.ds-tep', lk.map(u => h('li', h('a.ten-tep', { href: u, target: '_blank', rel: 'noopener noreferrer' }, u), h('b.xong-tep', 'Đã nộp'), !khoaBai && h('button.nut-chu', { type: 'button', onclick: () => ghiTep(c, lk.filter(x => x !== u)) }, 'Bỏ')))),
    !khoaBai && lk.length < LK_NHIEU && h('form.nop-lk', { onsubmit: nhanLK }, oLK, h('button.nut', { type: 'submit' }, 'Nộp liên kết'))];
  if (c.nop === 'lien_ket') return void thay(e, e.dataset.loi && h('p.bao.loi', { role: 'alert' }, e.dataset.loi), phanLK, h('p.mo.nho', 'Câu này chỉ nộp liên kết. Nhớ mở quyền xem cho thầy cô.'));
  const da = b.tep?.[c.so] || [], dang = tepCho.get(c.so) || [], oTep = h('input', { type: 'file', multiple: true, hidden: true, accept: loai?.[1], onchange: () => { chonTep(c, [...oTep.files]); oTep.value = ''; } });
  const loi = e.dataset.loi;
  thay(e, h('ul.ds-tep', da.map(t => h('li', h('span.ten-tep', t.ten), h('span.mo', coTep(t.co)), h('b.xong-tep', 'Đã nộp'), !khoaBai && h('button.nut-chu', { type: 'button', onclick: () => boTep(c, t) }, 'Bỏ'))),
    dang.map(t => h('li', h('span.ten-tep', t.tep.name), h('span.mo', coTep(t.tep.size)), t.hong ? [h('span.hong-tep', { role: 'alert' }, t.hong), h('button.nut-chu', { type: 'button', onclick: () => guiTep(c, t) }, 'Gửi lại'), h('button.nut-chu', { type: 'button', onclick: () => huyTep(c, t) }, 'Bỏ')]
      : [t.oChu = h('span.dang-tep', chuTien(t)), h('button.nut-chu', { type: 'button', onclick: () => huyTep(c, t) }, 'Hủy'), t.oThanh = h('progress', { max: 1, value: (t.toi || 0) / t.tep.size, 'aria-label': 'Đã gửi ' + t.tep.name })]))),
  loi && h('p.bao.loi', { role: 'alert' }, loi), oTep,
  h('div.hang', h('button.nut.chinh', { type: 'button', disabled: da.length + dang.length >= TEP_NHIEU, onclick: () => oTep.click() }, da.length ? 'Nộp thêm tệp' : 'Chọn tệp để nộp'), h('span.mo.nho', `${loai ? `Nhận tệp ${loai[0]}. ` : ''}Nhiều nhất ${TEP_NHIEU} tệp, mỗi tệp tới ${chuTo()}. Nộp nhầm thì bấm Bỏ rồi nộp lại.`)),
  phanLK && [h('p.mo.nho.hoac', 'Hoặc nộp liên kết thay cho tệp:'), phanLK]);
}
function chonTep(c, ds) {
  const e = $('#tep' + c.so), con = TEP_NHIEU - (b.tep?.[c.so]?.length || 0) - (tepCho.get(c.so)?.length || 0);
  const loai = LOAI_TEP[c.loai_tep], dung = f => !loai || loai[1].split(',').some(d => f.name.toLowerCase().endsWith(d)), sai = ds.filter(f => !dung(f));
  ds = ds.filter(dung);
  const to = ds.filter(f => f.size > tepTo()), rong = ds.filter(f => !f.size);
  const nhan = ds.filter(f => f.size && f.size <= tepTo());
  e.dataset.loi = sai.length ? `Câu này chỉ nhận tệp ${loai[0]}. Em mở “${sai[0].name}”, lưu lại đúng loại rồi nộp.` : to.length ? `Tệp “${to[0].name}” lớn quá ${chuTo()}.` : rong.length ? `Tệp “${rong[0].name}” trống. Em lưu bài rồi nộp lại.` : nhan.length > con ? `Chỉ nộp thêm được ${con} tệp.` : '';
  for (const tep of nhan.slice(0, con)) guiTep(c, { tep });
  veTep(c);
}
// Chữ báo tiến độ của một tệp. Thời gian còn lại tính theo tốc độ vài giây gần nhất.
function chuTien(t) {
  if (!t.dangGui) return t.matMang ? 'Mất mạng, sẽ tự gửi khi có mạng' : 'Chờ gửi…';
  const phan = Math.min(99, Math.floor((t.toi || 0) / t.tep.size * 100)) + '%';
  if (t.matMang) return `Mất mạng ở ${phan}, sẽ tự gửi tiếp`;
  const giay = t.nhanh ? (t.tep.size - t.toi) / t.nhanh : 0;
  return `Đang gửi ${phan}` + (giay > 8 ? ', còn khoảng ' + (giay < 55 ? Math.ceil(giay / 5) * 5 + ' giây' : Math.ceil(giay / 60) + ' phút') : '');
}
function tienTep(t, toi) {
  const luc = performance.now();
  if (!t.moc || toi < t.moc[1]) t.moc = [luc, toi];
  else if (luc - t.moc[0] > 2000) { const v = (toi - t.moc[1]) / (luc - t.moc[0]) * 1000; t.nhanh = t.nhanh ? t.nhanh * .6 + v * .4 : v; t.moc = [luc, toi]; }
  t.toi = toi;
  veTien(t);
}
function veTien(t) {
  const chu = chuTien(t);
  if (t.oThanh) t.oThanh.value = (t.toi || 0) / t.tep.size;
  if (t.oChu && t.oChu.textContent !== chu) t.oChu.textContent = chu;
  const e = $('#che-tep'); if (e && t.dangGui) e.textContent = `${t.tep.name}: ${chu}.`;
}

// Gửi một phần. Không đặt giờ cho cả lượt, chỉ cắt khi đứng yên quá lâu, vì mạng chậm vẫn là đang gửi.
function guiThan(t, duong, than, tien) {
  return new Promise((duoc, hong) => {
    const x = t.xhr = new XMLHttpRequest(); let het;
    const cho1 = ms => { clearTimeout(het); het = setTimeout(() => x.abort(), ms); };
    x.open('POST', b.url + duong);
    x.setRequestHeader('Content-Type', 'application/octet-stream'); x.setRequestHeader('Authorization', 'Bearer ' + b.phien);
    x.upload.onprogress = ev => { cho1(ev.loaded < ev.total ? 45000 : 120000); tien?.(ev.loaded); };
    x.onload = () => { let k = null; try { k = JSON.parse(x.responseText); } catch { /* trang báo lỗi của đường hầm */ } if (x.status === 200 && k) duoc(k); else hong(new Loi(x.status === 200 ? 0 : x.status, k)); };
    x.onerror = x.onabort = () => hong(new Loi(0));
    x.onloadend = () => clearTimeout(het);
    cho1(45000); x.send(than);
  });
}
const thuLaiDuoc = e => !e.ma || e.ma >= 500 || e.ma === 429 || e.k.ly_do === 'dang_ghi';

// Mạng hỏng thì chờ rồi thử tiếp, không giới hạn số lần; tệp trên máy đã đổi thì dừng hẳn.
async function choThu(t, e, lan) {
  if (!thuLaiDuoc(e)) throw e;
  try { await t.tep.slice(0, 1).arrayBuffer(); } catch { throw new Loi(1, { loi: 'Tệp vừa được sửa, đổi tên hoặc xóa khỏi máy. Em chọn lại tệp.' }); }
  t.matMang = !e.ma; veTien(t);
  await cho(Math.min(8000, 1000 + 1000 * lan) * ngau(.8, 1.2));
}

// Xin gửi ngay khi chọn tệp, nhờ vậy tệp chọn trước giờ nộp vẫn được nhận nốt.
async function xinGui(c, t, con) {
  for (let lan = 0; con(); lan++) {
    try {
      const k = await goi(b.url, `/api/ts/tep?mo=1&c=${c.so}&co=${t.tep.size}&dau=${t.tep.size}-${t.tep.lastModified}&ten=${encodeURIComponent(t.tep.name)}`, {}, 15000);
      t.ma = k.ma; t.toi = t.da = k.da; t.matMang = false;
      if (t.huy) boPhanGui(t); // em vừa bấm Hủy trong lúc chờ trả lời
      return;
    } catch (e) { if (con()) await choThu(t, e, lan); }
  }
}
async function guiTungPhan(c, t, con) {
  let lan = 0, hoi = t.da >= t.tep.size, lamLai = 0;
  while (con()) {
    try {
      const k = await guiThan(t, `/api/ts/tep?ma=${t.ma}&tu=${hoi ? -1 : t.da}`, hoi ? '' : t.tep.slice(t.da, t.da + b.ca.tep_phan), hoi ? null : n => { t.matMang = false; tienTep(t, Math.min(t.tep.size, t.da + n)); });
      if (k.tep) return k.tep;
      if (!hoi && k.da <= t.da) throw new Loi(0);
      if (k.da > t.da) lan = 0;
      t.da = k.da; hoi = false; t.matMang = false; tienTep(t, t.da);
    } catch (e) {
      if (!con()) return;
      if (e.k?.ly_do === 'gui_lai' && lamLai++ < 5) { t.da = 0; await xinGui(c, t, con); hoi = false; continue; } // máy chủ vừa khởi động lại
      await choThu(t, e, lan++);
      hoi = true; // chưa biết máy chủ nhận tới đâu, hỏi lại trước khi gửi tiếp
    }
  }
}
async function guiMotLuot(c, t, con) {
  for (let lan = 0; con(); lan++) {
    try { return await guiThan(t, `/api/ts/tep?c=${c.so}&ten=${encodeURIComponent(t.tep.name)}`, t.tep, n => tienTep(t, n)); }
    catch (e) { if (!con()) return; if (lan >= 3) throw e.ma ? e : new Loi(1, { loi: 'Chưa gửi được. Kiểm tra mạng rồi bấm Gửi lại.' }); await choThu(t, e, lan); }
  }
}

let hangGui = Promise.resolve(); // mỗi lúc chỉ gửi một tệp, để việc lưu bài không bị chậm
async function guiTep(c, t) {
  const ds = tepCho.get(c.so) || [];
  if (!ds.includes(t)) tepCho.set(c.so, [...ds, t]);
  Object.assign(t, { hong: '', ma: '', da: 0, toi: 0, nhanh: 0, moc: null, dangGui: false, matMang: false });
  veTep(c);
  const phien = b.phien, con = () => b?.phien === phien && !t.huy;
  let tha, k;
  try {
    const truoc = hangGui; hangGui = Promise.all([truoc, new Promise(r => { tha = r; })]);
    if (b.ca.tep_phan) await xinGui(c, t, con);
    await truoc;
    if (!con()) return;
    t.dangGui = true; veTien(t);
    k = await (b.ca.tep_phan ? guiTungPhan : guiMotLuot)(c, t, con);
    if (!k || !con()) return;
  } catch (e) {
    if (!con()) return;
    t.hong = e.message; t.dangGui = false;
    boPhanGui(t);
    return veTep(c);
  } finally { tha(); }
  b.tep = { ...b.tep, [c.so]: [...(b.tep?.[c.so] || []).filter(x => x.id !== k.id), k] };
  tepCho.set(c.so, tepCho.get(c.so).filter(x => x !== t));
  ghiTep(c);
}
const boPhanGui = t => { if (t.ma) goi(b.url, '/api/ts/tep?huy=' + t.ma, {}).catch(() => {}); t.ma = ''; };
function huyTep(c, t) {
  t.huy = true; t.xhr?.abort(); boPhanGui(t);
  tepCho.set(c.so, tepCho.get(c.so).filter(x => x !== t)); veTep(c);
}
async function boTep(c, t) {
  if (!await hop({ ten: 'Bỏ tệp này?', nut: 'Bỏ tệp', noiDung: [h('p', t.ten)] })) return;
  try { await goi(b.url, '/api/ts/tep?xoa=' + t.id, {}); b.tep = { ...b.tep, [c.so]: b.tep[c.so].filter(x => x.id !== t.id) }; ghiTep(c); }
  catch (e) { mach(e.message, true); }
}
// Tên các tệp và các liên kết là câu trả lời, nhờ vậy phần đếm câu đã làm và phần lưu bài dùng chung với mọi loại câu.
function ghiTep(c, lk = c.nop ? lienKet(c) : []) { const g = [...(b.tep?.[c.so] || []).map(t => t.ten), ...lk].join('\n'); luuMay(); if (giaTri(c.so) !== g) dat(c, g); veTep(c); }

function veTrangThaiLuu() {
  const mat = !navigator.onLine || loiLienTiep > 0, moLai = $('#mo-lai'), cheMang = $('#che-mang');
  if (moLai) {
    moLai.textContent = loiLienTiep ? 'Chưa kết nối được máy chủ. Bài đã làm vẫn còn trên máy này. Kiểm tra mạng; trang tự thử lại liên tục.' : nhip ? 'Đã kết nối. Đang tải đề về máy…' : 'Đang kết nối với máy chủ…';
    $('#mo-lai-nut').hidden = !loiLienTiep;
  }
  if (cheMang) cheMang.hidden = !mat;
  const e = $('#luu'); if (!e) return;
  $('#mat-mang').hidden = navigator.onLine && loiLienTiep < 2; // rớt một nhịp lẻ thì chưa làm em lo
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
  if (con <= 0 && (!khoaBai || b.nop1)) hetGio();
}, 250);

function hetGio() {
  khoaBai = true; b.nop1 = false; // hết giờ thì nộp luôn cả bài
  dongCanhBao();
  document.querySelectorAll('dialog').forEach(d => d.close());
  $('#de').classList.add('khoa'); $('#nop').disabled = true;
  che(h('h1', 'Hết giờ làm bài'), h('p', 'Bài đã khóa và đang được gửi. Em không tắt máy, không tải lại trang.'), dangGuiTep() > 0 && h('p.bao', { id: 'che-tep', role: 'status' }, 'Tệp đang gửi sẽ được gửi nốt.'),
    h('p.bao.canh', { id: 'che-mang', role: 'alert', hidden: true }, 'Máy này đang mất kết nối. Bài vẫn được giữ và tự gửi khi có mạng lại. Em giữ nguyên màn hình và báo giám thị.'));
  veTrangThaiLuu();
  if (chuaLuu() || suKien().length) henNhip(0); // tránh cả phòng gửi một nhịp trống cùng lúc
  const nopCuoi = lan => setTimeout(() => {
    if (!khoaBai || nhip.nop_luc) return;
    if (dangGuiTep() && gioMay() < nhip.han_nop + (b.ca.tep_phan ? GUI_NOT : 50000)) return nopCuoi(lan + 1); // chờ tệp đang gửi dở
    canNop = 'het_gio'; henNhip(0);
  }, lan ? 2000 : ngau(1000, 25000));
  nopCuoi(0);
}

function moKhoa() {
  khoaBai = false; canNop = ''; boChe();
  $('#de')?.classList.remove('khoa'); if ($('#nop')) $('#nop').disabled = false;
  mach('Em được cộng thêm giờ. Làm tiếp nhé.');
  kiemToanManHinh();
}

async function hoiNop() {
  if (dangGuiTep()) return hop({ ten: 'Tệp đang gửi', nut: null, huy: 'Đã hiểu', noiDung: [h('p', 'Chờ tệp gửi xong rồi nộp bài. Không muốn nộp tệp đó nữa thì bấm Hủy ở cạnh tên tệp.')] });
  const hong = [...tepCho].filter(([, ds]) => ds.length).map(([c]) => c);
  const cau = cauPhan(), phan1 = phanVe === 1, ten = phan1 ? 'phần ' + tenPhan1() : 'bài', lucHoi = phanVe;
  const thieu = cau.filter(c => !daLam(c)).map(c => c.so), xem = cau.filter(c => danhDau.has(c.so)).map(c => c.so);
  const k = await hop({
    ten: `Nộp ${ten}?`, nut: 'Nộp ' + ten, huy: 'Làm tiếp', noiDung: [
      thieu.length ? h('p.bao.canh', `Còn ${thieu.length} câu chưa làm xong: ${thieu.join(', ')}.`) : h('p.bao.duoc', `Em đã làm đủ ${cau.length} câu${phanVe ? ' của phần này' : ''}.`),
      hong.length > 0 && h('p.bao.loi', `Có tệp chưa gửi được ở câu ${hong.join(', ')}. Nộp bây giờ thì tệp đó không được tính.`),
      xem.length > 0 && h('p.bao', `Câu em đã đánh dấu: ${xem.join(', ')}.`),
      h('p', phan1 ? 'Nộp rồi thì không sửa được phần này nữa. Phần thực hành sẽ mở ngay, em làm trong thời gian còn lại.' : 'Nộp rồi thì không sửa được nữa.'),
    ],
  });
  if (!k || khoaBai || lucHoi !== phanVe) return;
  if (phan1) {
    khoaBai = true; b.nop1 = true; luuMay();
    che(h('h1', `Đang nộp ${ten}`), h('p', 'Máy chủ nhận đủ thì phần thực hành tự mở. Nếu mạng chậm, máy sẽ tự gửi lại.'),
      h('p.bao.canh', { id: 'che-mang', role: 'alert', hidden: true }, 'Máy này đang mất kết nối. Bài vẫn được giữ và tự gửi khi có mạng lại. Em giữ nguyên màn hình và báo giám thị.'));
    veTrangThaiLuu();
    return henNhip(0);
  }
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
  if (coThucHanh()) return boChe();
  if (toanManHinh() || boQuaToanManHinh) return boChe();
  che(h('h1', 'Mở toàn màn hình để làm bài'), h('p', 'Bài đã làm vẫn còn nguyên. Mỗi lần rời màn hình thi đều được báo cho giám thị.'),
    h('button.nut.chinh', { onclick: () => vaoToanManHinh().then(kiemToanManHinh) }, 'Mở toàn màn hình'));
}
let henThoat = null;
document.addEventListener('fullscreenchange', () => {
  if (!document.fullscreenElement && dangTinh()) {
    // Mở tab mới vừa làm thoát toàn màn hình vừa rời trang. Chờ một nhịp để chỉ tính một lần, xem xemRoi.
    clearTimeout(henThoat);
    henThoat = setTimeout(() => { henThoat = null; if (dangTinh() && !roiTu) viPham('thoat_toan_man_hinh'); }, 1100);
  }
  kiemToanManHinh();
  if (man === 'cho') manCho();
});

const dangRoi = () => !coThucHanh() && (document.hidden || !document.hasFocus());
let roiTu = 0, henRoi = null;
function xemRoi() {
  clearTimeout(henRoi);
  henRoi = setTimeout(() => {
    if (man !== 'lam' || khoaBai) { roiTu = 0; return; }
    if (dangRoi() && !roiTu) {
      roiTu = performance.now();
      const kem = henThoat ? 'thoát toàn màn hình' : '';
      clearTimeout(henThoat); henThoat = null;
      viPham('roi_man_hinh', kem);
    } else if (!dangRoi() && roiTu) {
      const giay = Math.round((performance.now() - roiTu) / 1000);
      roiTu = 0;
      ghiSuKien('quay_lai', `sau ${giay} giây`); henNhip(0);
      const e = $('#canh-bao-lau'); if (e) e.textContent = `Em đã rời màn hình ${giay < 60 ? giay + ' giây' : Math.floor(giay / 60) + ' phút ' + giay % 60 + ' giây'}.`;
    }
  }, 700);
}
for (const s of ['blur', 'focus']) addEventListener(s, xemRoi);
document.addEventListener('visibilitychange', xemRoi);

// ---------- Cảnh báo gian lận ----------

const VI_PHAM = {
  roi_man_hinh: ['Em vừa rời khỏi màn hình thi', 'Không chuyển tab, không mở cửa sổ hay phần mềm khác trong giờ làm bài.'],
  thoat_toan_man_hinh: ['Em vừa thoát toàn màn hình', 'Bài thi phải mở toàn màn hình cho đến khi nộp bài.'],
  chuot_phai: ['Em vừa bấm chuột phải', 'Không dùng chuột phải trong giờ làm bài.'],
};
const TEN_TRANG = document.title;
const dangTinh = () => man === 'lam' && !khoaBai && !coThucHanh();

function viPham(loai, ct) {
  b.vi_pham = (b.vi_pham || 0) + 1;
  ghiSuKien(loai, ct);
  canhBao(loai);
  henNhip(0);
}

// Hộp cảnh báo nằm trên mọi thứ khác, kể cả hộp nộp bài. Chỉ nút trong hộp mới đóng được, phím Esc thì không.
let dangCanhBao = false;
function canhBao(loai) {
  let d = $('#canh-bao');
  if (!d) {
    d = h('dialog', { id: 'canh-bao', role: 'alertdialog', 'aria-labelledby': 'canh-bao-ten', 'aria-describedby': 'canh-bao-y' });
    d.addEventListener('cancel', ev => ev.preventDefault());
    d.addEventListener('close', () => { if (dangCanhBao && !d.open && d.isConnected) d.showModal(); });
    document.body.append(d);
  }
  const [ten, y] = VI_PHAM[loai];
  thay(d, h('div.nhan', 'Cảnh báo gian lận'), h('div.than', h('h1', { id: 'canh-bao-ten' }, ten), h('p', { id: 'canh-bao-y' }, y),
    h('p.lan', 'Lần cảnh báo thứ ', h('b', String(b.vi_pham))), h('p', { id: 'canh-bao-lau' }),
    h('p.mo', `Đã ghi lại lúc ${gioGiay(gioMay())} để báo giám thị. Nếu không phải do em, em giơ tay báo ngay.`),
    h('button.nut.lon', { type: 'button', onclick: () => { dongCanhBao(); if (!coThucHanh() && !toanManHinh() && !boQuaToanManHinh) vaoToanManHinh().then(kiemToanManHinh); } }, 'Em đã hiểu, quay lại làm bài')));
  document.title = 'CẢNH BÁO: quay lại bài thi';
  dangCanhBao = true;
  if (d.open) d.close(); // đóng rồi mở để hộp luôn nằm trên cùng
  d.showModal();
}
function dongCanhBao() { dangCanhBao = false; document.title = TEN_TRANG; const d = $('#canh-bao'); d?.close(); d?.remove(); }

let kieuTro = '';
addEventListener('pointerdown', ev => { kieuTro = ev.pointerType; }, true);
document.addEventListener('contextmenu', ev => {
  if (man !== 'lam') return;
  const cham = (ev.pointerType || kieuTro) === 'touch', oGo = ev.target.closest?.('textarea, input');
  if (oGo && (cham || coThucHanh())) return; // nhấn giữ trên điện thoại, hoặc dán liên kết bài thực hành
  ev.preventDefault();
  if (!cham && !khoaBai && !dangCanhBao) viPham('chuot_phai');
});
for (const s of ['copy', 'cut', 'dragstart']) document.addEventListener(s, ev => { if (man === 'lam' && !ev.target.closest?.('textarea, input')) ev.preventDefault(); });
addEventListener('beforeunload', ev => { if (b?.phien && (chuaLuu() || dangGuiTep()) && man !== 'bi_day') { ev.preventDefault(); } });
addEventListener('online', () => henNhip(canNop || (b && chuaLuu()) ? ngau(0, 400) : ngau(300, 2200)));
addEventListener('offline', veTrangThaiLuu);

// ---------- Bắt đầu ----------

if (b?.phien) { // tải lại trang giữa chừng: tiếp tục phiên cũ, không cần đăng nhập lại
  manMoLai();
  if (!b.may_chu.includes(GOC)) { b.may_chu = [GOC, ...b.may_chu]; b.url = GOC; } // máy chủ vừa đổi địa chỉ, em mở link mới
  taiDe();
  henNhip(0);
} else manVao();
