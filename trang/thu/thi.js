import * as api from './api.js';
import { DongBo } from './dong-bo.js';
import { vietNoiDung } from './noi-dung.js';

const $ = (id) => document.getElementById(id);
const tao = (the, thuoc = {}, ...con) => {
  const e = Object.assign(document.createElement(the), thuoc);
  e.append(...con);
  return e;
};

const KHO_PHIEN = 'phongthi.phien';
const TEN_DANG = {
  tn: 'Chọn một phương án đúng',
  ds: 'Chọn Đúng hoặc Sai cho từng ý a, b, c, d',
  tln: 'Điền câu trả lời ngắn',
};

let phien; //  thông tin lần đăng nhập này, giữ trong máy để tải lại trang không mất
let baiLam; // DongBo
let cauHoi; // đề đã giải mã
let banMa; //  đề còn mã hóa
let nhip, hoi;

// ---- Giờ thi theo đồng hồ máy chủ. performance.now() không đổi khi ai đó chỉnh
// đồng hồ Windows; Date chỉ dùng lúc vừa tải lại trang mà chưa hỏi được máy chủ.
let lech;
const bayGio = () => performance.now() + lech;
async function dongBoGio() {
  const p = phien;
  const di = performance.now();
  const t = await api.trangThai(p.token);
  if (phien !== p) return; // vừa nộp bài hoặc vừa rời phiên trong lúc chờ trả lời
  const ve = performance.now();
  lech = t.gio + (ve - di) / 2 - ve;
  Object.assign(phien, { trangThai: t.trangThai, moLuc: t.moLuc, hanNop: t.hanNop, nopLuc: t.nopLuc, khoa: t.khoa ?? phien.khoa, lechDate: t.gio - Date.now() });
  giuPhien();
}
const giuPhien = () => localStorage.setItem(KHO_PHIEN, JSON.stringify(phien));
const hai = (n) => String(n).padStart(2, '0');
const gioChu = (ms) => { const d = new Date(ms); return `${hai(d.getHours())}:${hai(d.getMinutes())}:${hai(d.getSeconds())}`; };
const demChu = (ms) => {
  const s = Math.max(0, Math.ceil(ms / 1000));
  return (s >= 3600 ? Math.floor(s / 3600) + ':' : '') + `${hai(Math.floor(s / 60) % 60)}:${hai(s % 60)}`;
};

// ---- Chuyển màn hình
function hien(man) {
  for (const id of ['man-vao', 'man-cho', 'man-lam', 'man-xong']) $(id).hidden = id !== man;
  for (const e of document.querySelectorAll('[data-o]')) e.textContent = phien?.[e.dataset.o] ?? '';
}

function veVao(bao) {
  clearInterval(nhip);
  clearTimeout(hoi);
  hien('man-vao');
  $('vao-bao').hidden = !bao;
  $('vao-bao').textContent = bao ?? '';
  $('sbd').focus();
}

$('form-vao').addEventListener('submit', async (e) => {
  e.preventDefault();
  const nut = e.submitter ?? e.target.querySelector('button');
  nut.disabled = true;
  try {
    const { traLoi, ...p } = await api.dangNhap($('sbd').value.trim(), $('ma-rieng').value.trim());
    phien = p;
    lech = p.gio - performance.now();
    phien.lechDate = p.gio - Date.now();
    moKhoBai();
    baiLam.batDau(p.phien, traLoi);
    giuPhien();
    $('form-vao').reset();
    await vaoPhong();
  } catch (loi) {
    veVao(loi?.ma === 'mang' ? 'Không liên lạc được với máy chủ. Hãy thử lại, hoặc báo giám thị.' : loi?.chu ?? 'Có lỗi khi mở bài thi. Hãy báo giám thị.');
    if (!loi?.ma) console.error(loi);
  }
  nut.disabled = false;
});

function moKhoBai() {
  baiLam?.ngung();
  baiLam = new DongBo({
    kho: localStorage,
    khoaKho: `phongthi.bai.${phien.maCa}.${phien.sbd}`,
    gui: (cau, nop) => api.luu(phien.token, cau, nop),
    bao: baoLuu,
  });
}

// Bấm biểu tượng hai lần thì có hai cửa sổ cùng một phiên. Cửa sổ mở sau được làm
// tiếp; cửa sổ trước dừng lại, để hai bên không ghi chồng số thứ tự của nhau.
const cuaSo = new BroadcastChannel('phongthi');
cuaSo.onmessage = () => {
  if (!phien) return;
  baiLam.ngung();
  phien = cauHoi = banMa = undefined;
  veVao('Bài thi đang mở ở cửa sổ khác trên máy này. Hãy đóng cửa sổ này và làm tiếp ở đó.');
};

// ---- Tải đề (còn mã hóa) và chờ giờ
async function vaoPhong() {
  cuaSo.postMessage(phien.phien);
  if (phien.trangThai === 'da_nop') return daNop({ luc: phien.nopLuc });
  if (!phien.khoa) hien('man-cho');
  while (!banMa) {
    try {
      banMa = await layDe();
    } catch (loi) {
      if (loi.ma !== 'mang') return matPhien(loi);
      $('cho-de').textContent = 'Chưa tải được đề, đang thử lại…';
      await new Promise((r) => setTimeout(r, 3000 + Math.random() * 2000));
    }
  }
  $('cho-de').textContent = 'Đề đã tải xong. Đến giờ, đề sẽ tự mở.';
  if (phien.khoa) return moDe();
  clearInterval(nhip);
  nhip = setInterval(veCho, 500);
  veCho();
  hoiGio();
}

async function layDe() {
  const ten = `/de/${phien.maCa}/${phien.maDe}/${phien.sbd}`;
  const kho = await caches.open('phongthi-de');
  const cu = await kho.match(ten);
  if (cu) return new Uint8Array(await cu.arrayBuffer());
  const d = await api.de(phien.token);
  await kho.put(ten, new Response(d)).catch(() => {});
  return d;
}

function veCho() {
  const con = phien.moLuc - bayGio();
  $('cho-dem').textContent = con > 0 ? `Bắt đầu sau ${demChu(con)}` : 'Đã đến giờ, đang chờ mở đề…';
}

// Hỏi máy chủ 3 giây một lần khi chờ mở đề, 15 giây một lần khi đang làm bài.
function hoiGio() {
  clearTimeout(hoi);
  hoi = setTimeout(async () => {
    try {
      await dongBoGio();
      if (!phien) return;
      if (phien.trangThai === 'da_nop' && !baiLam.muonNop) return daNop({ luc: phien.nopLuc });
      if (!cauHoi && phien.khoa) await moDe();
    } catch (loi) {
      if (loi?.ma && loi.ma !== 'mang') return matPhien(loi);
      if (!loi?.ma) throw loi;
    }
    if (phien && $('man-xong').hidden) hoiGio();
  }, (cauHoi ? 15000 : 3000) * (0.8 + Math.random() * 0.4));
}

const tuB64 = (s) => Uint8Array.from(atob(s), (c) => c.charCodeAt(0));

async function moDe() {
  const khoa = await crypto.subtle.importKey('raw', tuB64(phien.khoa), 'AES-GCM', false, ['decrypt']);
  const ro = await crypto.subtle.decrypt({ name: 'AES-GCM', iv: banMa.slice(0, 12), additionalData: new TextEncoder().encode(phien.maDe) }, khoa, banMa.slice(12));
  cauHoi = JSON.parse(new TextDecoder().decode(ro));
  veDe();
  hien('man-lam');
  baoLuu(baiLam.trangThai);
  clearInterval(nhip);
  nhip = setInterval(veDongHo, 250);
  veDongHo();
  hoiGio();
}

// ---- Làm bài
function veDe() {
  const de = $('de');
  de.replaceChildren();
  let dang;
  cauHoi.forEach((c, i) => {
    const so = i + 1;
    if (c.dang !== dang) de.append(tao('h2', { textContent: TEN_DANG[(dang = c.dang)] }));
    const cau = tao('fieldset', { className: 'cau', id: `cau-${so}` });
    cau.append(vietNoiDung(tao('legend', {}, tao('b', { textContent: `Câu ${so}.` })), c.noiDung));
    if (c.hinh) cau.append(tao('img', { src: c.hinh, alt: `Hình của câu ${so}` }));
    cau.append({ tn: veChon, ds: veDungSai, tln: veNgan }[c.dang](so, c));
    de.append(cau);
  });
  vePhieu();
}

const oTron = (chu) => tao('span', { className: 'o', textContent: chu });
const nutTron = (ten, giaTri, chon, khi) => {
  const r = tao('input', { type: 'radio', name: ten, value: giaTri, checked: chon });
  r.addEventListener('change', khi);
  return r;
};

function dat(so, v) {
  baiLam.dat(so, v);
  vePhieu();
}

function veChon(so, c) {
  return tao('div', { className: 'chon' }, ...c.luaChon.map((lc, i) => {
    const chu = 'ABCD'[i];
    return tao('label', {}, nutTron(`c${so}`, chu, baiLam.giaTri(so) === chu, () => dat(so, chu)), oTron(chu), vietNoiDung(tao('span'), lc));
  }));
}

function veDungSai(so, c) {
  const hang = c.luaChon.map((lc, i) => {
    const y = 'abcd'[i];
    const o = (chu, ten) => {
      const r = nutTron(`c${so}${y}`, chu, baiLam.giaTri(so)[i] === chu, () => {
        const v = [...(baiLam.giaTri(so) || '----')];
        v[i] = chu;
        dat(so, v.join(''));
      });
      r.setAttribute('aria-label', `Ý ${y}: ${ten}`);
      return tao('td', {}, tao('label', {}, r, oTron(chu)));
    };
    return tao('tr', {}, tao('th', { scope: 'row' }, `${y}) `, vietNoiDung(tao('span'), lc)), o('Đ', 'Đúng'), o('S', 'Sai'));
  });
  return tao('table', { className: 'ds' },
    tao('thead', {}, tao('tr', {}, tao('td'), tao('th', { scope: 'col', textContent: 'Đúng' }), tao('th', { scope: 'col', textContent: 'Sai' }))),
    tao('tbody', {}, ...hang));
}

function veNgan(so) {
  const o = tao('input', { maxLength: 40, autocomplete: 'off', spellcheck: false, value: baiLam.giaTri(so) });
  o.addEventListener('input', () => dat(so, o.value.trim()));
  return tao('label', { className: 'ngan' }, 'Trả lời:', o);
}

const daLam = (c, v) => (c.dang === 'ds' ? v !== '' && !v.includes('-') : v !== '');
const soDaLam = () => cauHoi.filter((c, i) => daLam(c, baiLam.giaTri(i + 1))).length;

function vePhieu() {
  const o = (chu, to) => tao('i', { textContent: chu, className: to ? 'to' : '' });
  $('phieu').replaceChildren(
    tao('h2', {}, 'Phiếu trả lời', tao('span', { textContent: `${soDaLam()}/${cauHoi.length} câu` })),
    tao('ol', {}, ...cauHoi.map((c, i) => {
      const v = baiLam.giaTri(i + 1);
      const a = tao('a', { href: `#cau-${i + 1}` }, tao('b', { textContent: i + 1 }));
      a.setAttribute('aria-label', `Câu ${i + 1}, ${daLam(c, v) ? 'đã trả lời' : 'chưa trả lời xong'}`);
      if (c.dang === 'tn') a.append(...c.luaChon.map((_, j) => o('ABCD'[j], v === 'ABCD'[j])));
      if (c.dang === 'ds') a.append(...[0, 1, 2, 3].map((j) => (v[j] && v[j] !== '-' ? o(v[j], true) : o('abcd'[j]))));
      if (c.dang === 'tln') a.append(tao('em', { textContent: v }));
      return tao('li', {}, a);
    })),
  );
}

function veDongHo() {
  const con = phien.hanNop - bayGio();
  $('con-lai').textContent = demChu(con);
  $('con-lai').parentElement.classList.toggle('sap-het', con < 5 * 60000);
  if (con <= 0) hetGio();
}

function baoLuu(t) {
  const o = $('luu');
  o.dataset.loai = t.loai;
  o.textContent = {
    moi: 'Bài tự lưu khi em trả lời', cho: 'Đang lưu…',
    da_luu: `Đã lưu lúc ${gioChu(t.luc)}`, loi: 'Chưa gửi được, bài vẫn giữ tại máy',
  }[t.loai] ?? '';
  if (t.loai === 'da_nop' && t.luc) return daNop(t);
  if (['da_nop', 'phien_cu', 'bai_gui_sai', 'ca_dong'].includes(t.loai)) return matPhien({ ma: t.loai, chu: t.chu });
  if (baiLam?.muonNop) dangNop(t.loai === 'loi');
}

// ---- Nộp bài
$('nut-nop').addEventListener('click', () => {
  const thieu = cauHoi.length - soDaLam();
  $('hoi-nop-chu').textContent = (thieu ? `Còn ${thieu} câu chưa trả lời xong. ` : 'Em đã trả lời tất cả các câu. ') + 'Nộp rồi thì không sửa được nữa.';
  $('hoi-nop').showModal();
});
$('hoi-nop').addEventListener('close', () => {
  if ($('hoi-nop').returnValue === 'nop') nopBai('Đang nộp bài…');
  $('hoi-nop').returnValue = '';
});

function nopBai(tieuDe) {
  if (baiLam.muonNop) return;
  clearInterval(nhip);
  $('xong-tieu-de').textContent = tieuDe;
  baiLam.nop();
  dangNop(false);
}

function dangNop(loi) {
  hien('man-xong');
  $('nut-thoat').hidden = true;
  $('xong-chu').textContent = loi
    ? 'Chưa gửi được, bài vẫn giữ tại máy. Máy đang tự gửi lại. Đừng tắt máy, hãy báo giám thị.'
    : 'Đang gửi phần cuối về máy chủ. Đừng tắt máy.';
}

// Hết giờ thì khóa ngay; gửi phần cuối rải trong vài giây để cả phòng không dồn một lúc.
function hetGio() {
  clearInterval(nhip);
  if ($('hoi-nop').open) $('hoi-nop').close();
  $('xong-tieu-de').textContent = 'Hết giờ làm bài';
  dangNop(false);
  setTimeout(() => baiLam.nop(), Math.random() * 5000);
}

function daNop(t) {
  clearInterval(nhip);
  clearTimeout(hoi);
  hien('man-xong');
  $('xong-tieu-de').textContent = `Đã nộp bài lúc ${gioChu(t.luc)}`;
  $('xong-chu').textContent = t.muon
    ? 'Bài của em đến máy chủ sau khi hết giờ nên được đánh dấu để hội đồng thi xem xét. Hãy báo giám thị.'
    : 'Bài làm của em đã được lưu trên máy chủ. Em có thể rời máy khi giám thị cho phép.';
  $('nut-thoat').hidden = false;
  baiLam.xoa();
  quenPhien();
}

function quenPhien() {
  localStorage.removeItem(KHO_PHIEN);
  caches.delete('phongthi-de');
  phien = cauHoi = banMa = undefined;
}
$('nut-thoat').addEventListener('click', () => veVao());

function matPhien(loi) {
  baiLam.ngung();
  quenPhien();
  veVao(loi.chu ?? 'Phiên làm bài không còn hiệu lực, hãy đăng nhập lại.');
}

// ---- Khởi động
async function khoiDong() {
  if (!crypto.subtle || !globalThis.caches) return veVao(`Trang này phải mở bằng địa chỉ https. Hãy báo giám thị.`);
  navigator.serviceWorker?.register('sw.js').catch(() => {});
  try {
    phien = JSON.parse(localStorage.getItem(KHO_PHIEN));
  } catch { /* dữ liệu hỏng thì đăng nhập lại */ }
  if (!phien) return veVao();
  lech = Date.now() + phien.lechDate - performance.now();
  moKhoBai();
  try {
    await dongBoGio();
  } catch (loi) {
    if (loi.ma !== 'mang') return matPhien(loi);
  }
  if (!baiLam.tiepTuc(phien.phien)) baiLam.batDau(phien.phien, []);
  await vaoPhong();
}
khoiDong();
