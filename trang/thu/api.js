// Bản làm thử: đóng vai máy chủ ngay trong trình duyệt, không gửi gì ra ngoài.
// Cùng tên hàm và cùng dạng dữ liệu với web/api.js.

const hinh = 'data:image/svg+xml,' + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" width="360" height="300"><path d="M0 240H360M180 0V300" stroke="#666" stroke-width="3"/><path d="M30 0Q180 480 330 0" fill="none" stroke="#1258ab" stroke-width="4"/></svg>');
const DE = [
  { dang: 'tn', noiDung: 'Đạo hàm của hàm số $y = x^3 - 2x$ là', luaChon: ['$3x^2 - 2$', '$3x^2$', '$x^2 - 2$', '$3x - 2$'] },
  { dang: 'tn', noiDung: 'Đường parabol trong hình là đồ thị của hàm số nào?', luaChon: ['$y = -x^2$', '$y = x^2$', '$y = 2x$', '$y = x^3$'], hinh },
  { dang: 'ds', noiDung: 'Cho hàm số $f(x) = x^2 - 4x + 3$. Xét tính đúng sai của các khẳng định sau.', luaChon: ['$f(1) = 0$', 'Hàm số đồng biến trên khoảng $(-\\infty; 2)$', 'Giá trị nhỏ nhất của $f(x)$ là $-1$', 'Phương trình $f(x) = 0$ có ba nghiệm'] },
  { dang: 'tln', noiDung: 'Tính $\\int_0^1 2x \\, dx$.' },
  { dang: 'tln', noiDung: 'Một hộp có 3 bi đỏ và 1 bi xanh. Lấy ngẫu nhiên một bi. Xác suất lấy được bi đỏ là bao nhiêu? (viết dạng số thập phân)' },
];
const PHUT = 15;
const KHO = 'phongthi.lamthu';

const doc = () => JSON.parse(localStorage.getItem(KHO));
const ghi = (s) => localStorage.setItem(KHO, JSON.stringify(s));
const cho = (ms) => new Promise((r) => setTimeout(r, ms));

let ngat = false;
const nut = document.getElementById('ngat-mang');
nut.addEventListener('click', () => {
  ngat = !ngat;
  nut.textContent = ngat ? 'Nối lại mạng' : 'Ngắt mạng thử';
  nut.setAttribute('aria-pressed', ngat);
});
async function quaMang() {
  await cho(150);
  if (ngat) throw { ma: 'mang' };
}

function trang(s) {
  return { gio: Date.now(), trangThai: s.nopLuc ? 'da_nop' : 'dang_thi', moLuc: s.moLuc, hanNop: s.moLuc + PHUT * 60000, nopLuc: s.nopLuc, khoa: s.nopLuc ? undefined : s.khoa };
}

export async function dangNhap() {
  await quaMang();
  let s = doc();
  if (!s || s.nopLuc || Date.now() > s.moLuc + PHUT * 60000) {
    s = { moLuc: Date.now(), khoa: btoa(String.fromCharCode(...crypto.getRandomValues(new Uint8Array(32)))), phien: 0, bai: {}, ma: String(Date.now()) };
  }
  s.phien += 1;
  ghi(s);
  return {
    token: 'lam-thu', phien: s.phien, sbd: 'TS001', hoTen: 'Thí sinh làm thử', phong: 'Phòng 1', maDe: '101', maCa: 'LAMTHU-' + s.ma, kyThi: 'Làm thử môn Toán', phut: PHUT,
    traLoi: Object.entries(s.bai).map(([c, b]) => ({ c: Number(c), ...b })), ...trang(s),
  };
}

export async function trangThai() {
  await quaMang();
  const s = doc();
  if (!s) throw { ma: 'phien_cu', chu: 'Bài làm thử đã bị xóa khỏi trình duyệt. Hãy vào lại.' };
  return trang(s);
}

export async function luu(token, cau, nop) {
  await quaMang();
  const s = doc();
  for (const { c, t, v } of cau) if (t > (s.bai[c]?.t ?? 0)) s.bai[c] = { t, v };
  if (nop) s.nopLuc ??= Date.now();
  ghi(s);
  return { gio: Date.now(), hanNop: s.moLuc + PHUT * 60000, nopLuc: s.nopLuc };
}

export async function de() {
  await quaMang();
  const khoa = await crypto.subtle.importKey('raw', Uint8Array.from(atob(doc().khoa), (c) => c.charCodeAt(0)), 'AES-GCM', false, ['encrypt']);
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const kin = await crypto.subtle.encrypt({ name: 'AES-GCM', iv, additionalData: new TextEncoder().encode('101') }, khoa, new TextEncoder().encode(JSON.stringify(DE)));
  return new Uint8Array([...iv, ...new Uint8Array(kin)]);
}
