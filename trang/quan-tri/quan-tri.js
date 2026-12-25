// Quản trị trung tâm: một tài khoản xem và quản lý mọi máy chủ Khảo Thí Số EDU đã kết nối. Chạy trên Vercel nên lúc nào cũng mở được.
// Máy trường tắt thì trang hiện số liệu lần cuối, lệnh giao cho máy đó nằm chờ tới khi máy bật.
import { $, h, thay, api as goi, mach, hop, lam, ngay, ngayGio, gioGon, gioPhut, chep, diem } from '../tinh/chung.js';
import { cong, hinh } from '../tinh/cong.js';
import { anhChu, khongDau, moMenu, NHAC_MK, theMatKhau, vaoLuc } from '../tinh/bang.js';
import { taoExcel } from './excel.js';

const goc = $('#goc'), TRANG_CHINH = 'https://khaothiso.vercel.app/quan-tri/';
const VAI = { quan_tri: 'Quản trị hệ thống', qt_truong: 'Quản trị trường', giao_vien: 'Giáo viên' }, CAP = { tieu_hoc: 'Tiểu học', thcs: 'THCS', thpt: 'THPT' };
const TT_TK = { hoat_dong: 'Hoạt động', cho_duyet: 'Chờ duyệt', khoa: 'Đã khóa' }, TT_CA = { cho: 'Chờ bắt đầu', dang_thi: 'Đang thi', ket_thuc: 'Chờ chấm', da_cham: 'Đã chấm', treo: 'Chưa cập nhật' };
const TT_LENH = { cho: 'Chờ máy bật', da_gui: 'Đang làm', xong: 'Xong', hong: 'Chưa làm được', huy: 'Đã hủy' };
const TINH = ['An Giang', 'Bắc Ninh', 'Cà Mau', 'Cần Thơ', 'Cao Bằng', 'Đà Nẵng', 'Đắk Lắk', 'Điện Biên', 'Đồng Nai', 'Đồng Tháp', 'Gia Lai', 'Hà Nội', 'Hà Tĩnh', 'Hải Phòng', 'Huế', 'Hưng Yên', 'Khánh Hòa', 'Lai Châu', 'Lâm Đồng', 'Lạng Sơn', 'Lào Cai', 'Nghệ An', 'Ninh Bình', 'Phú Thọ', 'Quảng Ngãi', 'Quảng Ninh', 'Quảng Trị', 'Sơn La', 'Tây Ninh', 'Thái Nguyên', 'Thanh Hóa', 'Thành phố Hồ Chí Minh', 'Tuyên Quang', 'Vĩnh Long'];
// Bản vừa phát hành, ghi vào trang lúc dựng. Máy còn bản cũ thì file mẫu và tính năng có thể khác các máy khác.
const BAN = document.documentElement.dataset.ban || '', banCu = m => BAN && m.phien_ban.localeCompare(BAN, 'en', { numeric: true }) < 0;
const so = n => n.toLocaleString('vi-VN');
const api = (d, than) => { const [a, b] = d.split('?'); return goi(`/api/qt/${a}/${b ? '?' + b : ''}`, than); };
const nghi = ms => new Promise(r => setTimeout(r, ms));

let toi = null, K = { may: [], xin: [], don: [], phan: {}, moc: {}, gio: 0, bam: '' }, trang = null, moLuc = Date.now(), nhanLuc = 0, tenTrang = '', daBiet = null;

if (/\.github\.io$/.test(location.hostname)) location.replace(TRANG_CHINH + location.hash); // GitHub Pages không chạy được phần này
else batDau();

// ---------- Vào trang ----------

function theCong(tieuDe, than, moTa) {
  thay(goc, cong({ than, tieuDe, moTa, trenGitHub: true, docTen: false, doiVai: false,
    huongDan: [h('p', 'Trang này dành cho người quản trị toàn bộ các máy chủ Khảo Thí Số EDU đã kết nối. Giáo viên và học sinh đăng nhập ở máy chủ của trường mình.'), h('p', 'Quên mật khẩu thì nhờ một quản trị trung tâm khác đặt lại. Nếu chỉ có một người, chủ tài khoản Vercel đổi mã thiết lập rồi tạo lại tài khoản.')] }));
  document.title = tieuDe + ' · Khảo Thí Số EDU';
}
function bieuMau(o, nut, viec, ...cuoi) {
  const loi = h('p.bao.loi', { hidden: true, role: 'alert' }), n = h('button.nut.chinh.lon', nut);
  return h('form.xep', { onsubmit: async ev => {
    ev.preventDefault(); n.disabled = true; loi.hidden = true;
    try { await viec(ev.target); } catch (e) { loi.textContent = e.message; loi.hidden = false; }
    n.disabled = false;
  } }, o, loi, n, cuoi);
}
const o = (ten, n, t = {}, chu) => h('label.o', h('span', ten), h('input', { name: n, required: true, ...t }), chu && h('small', chu));
const TEN_DN = { autocomplete: 'username', autocapitalize: 'none', spellcheck: 'false', maxlength: 60 };
const haiMK = [() => o('Mật khẩu', 'moi', { type: 'password', minlength: 10, autocomplete: 'new-password' }, 'Ít nhất 10 ký tự. Tài khoản này điều khiển mọi trường nên đừng dùng lại mật khẩu ở nơi khác.'), () => o('Gõ lại mật khẩu', 'lai', { type: 'password', minlength: 10, autocomplete: 'new-password' })];
const docMK = f => { if (f.moi.value !== f.lai.value) throw new Error('Hai ô mật khẩu chưa giống nhau.'); return f.moi.value; };

async function batDau() {
  trang = null; moLuc = Date.now(); tenTrang = ''; daBiet = null;
  let t;
  try { t = await api('tinh-trang'); } catch (e) { return theCong('Quản trị trung tâm', [h('p.bao.loi', e.ma === 404 ? 'Phần quản trị trung tâm chưa chạy ở địa chỉ này.' : e.message), h('button.nut.chinh.lon', { onclick: batDau }, 'Thử lại')]); }
  if (!t.csdl) return theCong('Quản trị trung tâm', h('p.bao.canh', 'Trang này chưa nối cơ sở dữ liệu. Chủ tài khoản Vercel cần nối cơ sở dữ liệu Neon vào dự án rồi triển khai lại.'));
  const tren = new URLSearchParams(location.hash.slice(1)), ma = tren.get('ma'), vao = tren.get('vao');
  if (ma || !t.da_thiet_lap) return veThietLap(ma || '');
  if (!t.dang_nhap) return veDangNhap();
  toi = await api('toi');
  if (toi.phai_doi) return veDatMatKhau();
  if (vao) return veVao(vao);
  K = { may: [], xin: [], don: [], phan: {}, moc: {}, gio: 0, bam: '' };
  moTrang();
}
const veThietLap = ma => theCong('Tạo tài khoản quản trị tổng', bieuMau([
  o('Mã thiết lập', 'ma', { value: ma, autocomplete: 'off', spellcheck: 'false' }, 'Mã dùng một lần, có trong link được gửi cho bạn'), o('Họ và tên', 'ten', { autocomplete: 'name', maxlength: 60, minlength: 2 }), o('Tên đăng nhập', 'dn', TEN_DN, 'Email, số điện thoại, hoặc chữ không dấu viết liền'), haiMK[0](), haiMK[1]()],
'Tạo tài khoản', async f => {
  await api('thiet-lap', { ma: f.ma.value, ho_ten: f.ten.value, dang_nhap: f.dn.value, mat_khau: docMK(f) });
  history.replaceState(null, '', location.pathname); mach('Đã tạo tài khoản quản trị tổng'); await batDau();
}, h('p.phu-cong', 'Đã có tài khoản? ', h('button.nut-chu', { type: 'button', onclick: () => { history.replaceState(null, '', location.pathname); veDangNhap(); } }, 'Đăng nhập'))));
const veDangNhap = () => theCong('Quản trị trung tâm', bieuMau([o('Tên đăng nhập', 'dn', TEN_DN), o('Mật khẩu', 'mk', { type: 'password', autocomplete: 'current-password' })], 'Đăng nhập',
  async f => { await api('dang-nhap', { dang_nhap: f.dn.value, mat_khau: f.mk.value }); await batDau(); }));
const veDatMatKhau = () => theCong('Đặt mật khẩu mới', bieuMau([h('p', `Chào ${toi.ten}. Bạn đang dùng mật khẩu tạm, đặt mật khẩu của riêng bạn để tiếp tục.`), haiMK[0](), haiMK[1]()], 'Lưu và tiếp tục', async f => { await api('doi-mat-khau', { moi: docMK(f) }); mach('Đã đặt mật khẩu mới'); await batDau(); }));
// Một máy trường xin cho quản trị tổng vào. Chỉ đồng ý khi chính mình vừa bấm đăng nhập ở máy đó.
async function veVao(id) {
  const ve = () => { history.replaceState(null, '', location.pathname); batDau(); };
  let v;
  try { v = await api('vao?id=' + encodeURIComponent(id)); } catch (e) { if (hetPhien(e)) return; return theCong('Vào máy trường', [h('p.bao.loi', e.message), h('button.nut.chinh.lon', { onclick: ve }, 'Về trang quản trị')]); }
  theCong('Vào máy trường', [h('p', 'Vào ', h('b', v.ten), ' bằng quyền quản trị hệ thống?'), h('p.mo.nho', { style: 'overflow-wrap:anywhere' }, 'Địa chỉ của máy: ' + v.ve),
    h('p.bao.canh', 'Chỉ bấm Đồng ý nếu chính bạn vừa bấm đăng nhập ở máy đó. Ai gửi link này cho bạn thì đừng bấm.'),
    h('button.nut.chinh.lon', { onclick: ev => lam(ev.target, async () => { location.replace((await api('vao', { id })).den); }) }, 'Đồng ý, vào máy này'), h('button.nut.lon', { onclick: ve }, 'Không vào')]);
}
const hetPhien = e => { if (e.ma === 401 || e.k?.ly_do === 'doi_mat_khau') { trang = null; batDau(); return true; } };

// ---------- Khung trang và số liệu ----------

const MUC = [['Theo dõi', [['', 'Tổng quan', 'may'], ['ca', 'Kỳ thi', 'lich'], ['thong-ke', 'Thống kê', 'bieu'], ['lenh', 'Việc đã giao', 'so']]], ['Quản lý', [['don', 'Đơn đăng ký', 'dung'], ['may', 'Máy chủ', 'chu'], ['truong', 'Trường', 'truong'], ['giao-vien', 'Giáo viên', 'nhom'], ['de', 'Đề thi', 'chia']]], ['Trung tâm', [['quan-tri', 'Người quản trị', 'khien']]]];
const TRANG = { '': veTongQuan, ca: veCa, lenh: veLenh, don: veDon, 'thong-ke': veThongKe, may: veMay, truong: veTruong, 'giao-vien': veGiaoVien, de: veDe, 'quan-tri': veQuanTri };

// Số việc chờ trên menu và trên tên thẻ trình duyệt đổi theo số liệu mới, không đợi chuyển trang. Đơn vừa tới thì nhắc một câu.
const choDuyetCua = ten => moi(ten).filter(x => x.trang_thai === 'cho_duyet');
const donMoi = loai => K.don.filter(d => d.loai === loai && d.tt === 'cho');
function veDem() {
  const tong = K.xin.length + donMoi('truong').length + donMoi('giao_vien').length + choDuyetCua('truong').length + choDuyetCua('tai_khoan').length, dem = { don: tong, lenh: K.may.reduce((s, m) => s + m.lenh_cho, 0) };
  for (const [d, n] of Object.entries(dem)) {
    const a = $(`.ben a[href="#/${d}"]`); if (!a) continue;
    a.querySelector('.so-cho')?.remove();
    if (n) a.append(h('b.so-cho', { 'aria-label': n + ' việc chờ' }, n));
  }
  if (tenTrang) document.title = (tong ? `(${tong}) ` : '') + tenTrang + ' · Quản trị trung tâm';
}
function nhacDon() {
  const ds = [...K.xin.map(x => ['xin/' + x.id, `${x.ten} xin kết nối, đang chờ duyệt.`]), ...K.don.filter(d => d.tt === 'cho').map(d => ['don/' + d.id, `${d.loai === 'truong' ? d.ct.ten_truong : `${d.ct.ho_ten}, ${d.ct.ten_truong}`} vừa đăng ký trên trang chủ.`]), ...choDuyetCua('truong').map(x => [x.khoa_dong, `${x.ten} vừa đăng ký, đang chờ duyệt.`]), ...choDuyetCua('tai_khoan').map(x => [x.khoa_dong, `${x.ten} vừa đăng ký tài khoản, đang chờ duyệt.`])], cu = daBiet;
  daBiet = new Set(ds.map(d => d[0]));
  const vua = cu ? ds.filter(d => !cu.has(d[0])) : [];
  if (vua.length) mach(vua.length === 1 ? vua[0][1] : `Có ${vua.length} đơn đăng ký mới đang chờ duyệt.`);
}
function khung(muc, ten, moTa, nut, ...con) {
  tenTrang = ten;
  thay(goc, h('div.khu', h('header.ben',
    h('a.ten-khu', { href: '#/' }, h('i', hinh('sach')), h('span', h('b', 'Khảo Thí Số EDU'), h('span', 'Quản trị trung tâm'))),
    h('nav', { 'aria-label': 'Các mục' }, MUC.map(([t, ds]) => h('div', h('span', t), ds.map(([d, ten, i]) => h('a', { href: '#/' + d, 'aria-current': d === muc && 'page' }, hinh(i), ten))))),
    h('button.nut.gon.toi', { onclick: moTaiKhoan, title: 'Tài khoản của bạn' }, hinh('nguoi'), toi.ten)),
  h('main.than', h('div.tieu', h('div', h('h1', ten), moTa && h('p.mo', moTa)), nut), con)));
  $('.ben nav').scrollLeft = Math.max(0, ($('.ben [aria-current]')?.offsetLeft || 0) - 60);
  veDem();
}
function moTaiKhoan() {
  const nut = (chu, viec) => h('button.nut', { type: 'button', onclick: ev => { ev.target.closest('dialog').close(); viec(); } }, chu);
  hop({ ten: toi.ten, nut: null, huy: 'Đóng', noiDung: [h('p.mo', `Tên đăng nhập ${toi.dang_nhap}, quản trị trung tâm`), h('div.hang', nut('Đổi mật khẩu', doiMatKhau), nut('Đăng xuất', async () => { await api('dang-xuat', {}); location.hash = ''; batDau(); }))] });
}
const doiMatKhau = () => hop({ ten: 'Đổi mật khẩu', nut: 'Lưu', noiDung: [o('Mật khẩu đang dùng', 'cu', { type: 'password', autocomplete: 'current-password' }), haiMK[0](), haiMK[1]()], luu: async f => { await api('doi-mat-khau', { cu: f.cu.value, moi: docMK(f) }); mach('Đã đổi mật khẩu. Các máy khác phải đăng nhập lại.'); } });

const moi = ten => K.may.flatMap(m => (K.phan[ten]?.[m.id] || []).map(x => ({ ...x, may: m, khoa_dong: m.id + '/' + (x.id || x.ky) })));
const mayCua = id => K.may.find(m => m.id === id);
const bayGio = () => K.gio + Date.now() - nhanLuc;
// Vắng người xem thì máy hỏi thưa (K.nghi giây một lần) và gửi số liệu mười lăm phút một lần. Trang vừa mở thì tin lần gửi gần nhất đó, đợi quá một nhịp mới kết luận là tắt.
const vuaMo = () => Date.now() - moLuc < ((K.nghi || 60) + 45) * 1000, batKhong = m => !m.khoa && bayGio() - m.lan_cuoi < (vuaMo() ? 20 * 60_000 : 210_000);
// Máy trường tắt giữa chừng thì số liệu cuối cùng vẫn ghi “đang thi”. Quá giờ kết thúc mà máy chưa gửi gì thêm thì không tính là đang thi nữa.
const cacCa = () => moi('ca').map(c => c.trang_thai === 'dang_thi' && !batKhong(c.may) && bayGio() > c.bat_dau + c.thoi_luong * 1000 + 900_000 ? { ...c, trang_thai: 'treo' } : c);
function den(m) {
  if (m.khoa) return h('span.den.khoa', 'Tạm khóa');
  if (batKhong(m)) return h('span.den.bat', 'Đang bật');
  if (vuaMo()) return h('span.den.hoi', 'Đang kiểm tra');
  return h('span.den.tat', { title: ngayGio(m.lan_cuoi) }, 'Đang tắt, ' + (vaoLuc({ vao_luc: m.lan_cuoi - (bayGio() - Date.now()) }).toLowerCase()));
}

// Máy chưa lên bản 3.21.0 còn gửi tên mặc định “Ca thi thử”, “Ca thi mới”.
const tenMoi = x => /^Ca thi (thử|mới)/.test(x.ten) ? { ...x, ten: 'Kỳ thi' + x.ten.slice(6) } : x;
async function tai() {
  const t = trang; if (!t) return;
  const ten = [...new Set(['truong', 'tai_khoan', ...t.phan])], phan = ten.join(','), giong = phan === K.ds, kho = K;
  let k, sau = '', doi = false, dau = 0;
  do { // chỉ nhận phần vừa đổi; nhiều máy quá một lượt thì hỏi tiếp cho đủ
    k = await api(`tong?phan=${phan}&moc=${ten.map(p => p + ':' + (kho.moc[p] || 0))}&bam=${giong && !sau ? kho.bam : ''}&sau=${sau}`);
    if (K.moc !== kho.moc) return; // đã đăng xuất hoặc vào lại bằng người khác
    for (const [p, cac] of Object.entries(k.phan || {})) for (const [m, ds] of Object.entries(cac)) { (kho.phan[p] ||= {})[m] = p === 'ca' || p === 'de' ? ds.map(tenMoi) : ds; doi = true; }
    dau ||= k.gio; sau = k.con || '';
  } while (sau);
  // Lần sau xin từ nửa phút trước lượt này, vì các hàm chạy song song trên Vercel có thể ghi xong lệch nhau vài giây.
  for (const p of ten) kho.moc[p] = dau - 30_000;
  const con = new Set(k.may.map(m => m.id));
  for (const cac of Object.values(kho.phan)) for (const m of Object.keys(cac)) if (!con.has(m)) { delete cac[m]; doi = true; } // máy đã gỡ
  if (t !== trang) return;
  K = { may: k.may, xin: k.xin || [], don: k.don || [], phan: kho.phan, moc: kho.moc, gio: k.gio, nghi: k.nghi, bam: k.gio === dau ? k.bam : '', ds: phan }; nhanLuc = Date.now();
  if (!giong || doi) nhacDon();
  if ($('.ben')) veDem();
  if (!$('dialog[open]') && !$('.menu-tha')) t.ve?.();
}
async function moTrang() {
  if (!toi) return;
  const muc = location.hash.replace(/^#\/?/, '').split('?')[0], ve = TRANG[muc] || veTongQuan;
  const t = trang = { phan: ve === veCa || ve === veTongQuan ? ['ca'] : ve === veDe ? ['de'] : [], muc: TRANG[muc] ? muc : '' };
  if (K.ds === undefined) thay(goc, h('p.dang-mo', { role: 'status' }, 'Đang tải số liệu…'));
  try { await tai(); if (t === trang) await ve(t); } catch (e) { if (!hetPhien(e)) thay(goc, h('main.giua', h('div.to.xep', h('p.bao.loi', e.message), h('button.nut.chinh', { onclick: moTrang }, 'Thử lại')))); }
}
addEventListener('hashchange', () => { if (!/^#(ma|vao)=/.test(location.hash)) moTrang(); else batDau(); });

// Trang để đó lâu thì ngừng hỏi, để không dùng hết lượt miễn phí của Vercel và cơ sở dữ liệu.
let dungLuc = Date.now(), daNghi = false;
for (const s of ['pointerdown', 'keydown', 'scroll']) addEventListener(s, () => { dungLuc = Date.now(); if (daNghi) { daNghi = false; $('.nghi')?.remove(); moLuc = Date.now(); tai().catch(hetPhien); } }, { passive: true, capture: true });
document.addEventListener('visibilitychange', () => { if (!document.hidden && trang && Date.now() - nhanLuc > 30_000) { moLuc = Date.now(); tai().catch(hetPhien); } });
(async () => { for (;;) {
  await nghi(12_000);
  if (!trang || document.hidden || daNghi) continue;
  if (Date.now() - dungLuc > 20 * 60_000) { daNghi = true; $('.than')?.append(h('p.bao.canh.nghi', { role: 'status' }, 'Trang tạm ngừng cập nhật vì để lâu. Bấm vào trang để xem tiếp.')); continue; }
  await tai().catch(hetPhien);
} })();

// ---------- Giao lệnh ----------

const tenNhieu = ds => ds.length === 1 ? ds[0].ten : `${ds.length} máy chủ`;
// giao gửi cùng một việc cho nhiều dòng, gom theo từng máy chủ.
async function giao(loai, dong, y, chu) {
  const theo = new Map();
  for (const d of dong) theo.set(d.may.id, [...(theo.get(d.may.id) || []), d.id]);
  const lenh = [];
  for (const [m, ids] of theo) lenh.push(...(await api('lenh', { may: [m], loai, y: { ...y, ...(ids.length > 1 ? { ids } : { id: ids[0] }) } })).lenh);
  const ds = [...theo.keys()].map(mayCua), tat = ds.filter(m => !batKhong(m));
  if (chu) mach(`${chu}. ` + (tat.length ? `${tenNhieu(tat)} đang tắt, lệnh chờ tới khi máy bật.` : 'Máy chủ nhận lệnh trong ít phút.'));
  theoLenh(lenh, chu);
  tai().catch(hetPhien);
  return lenh;
}
// theoLenh chờ kết quả quá một nhịp hỏi của máy rồi thôi, kết quả vẫn nằm ở mục Việc đã giao.
async function theoLenh(ids, bao) {
  for (const het = Date.now() + ((K.nghi || 60) + 75) * 1000; Date.now() < het;) {
    await nghi(4000);
    let ds; try { ds = (await api('lenh')).ds.filter(l => ids.includes(l.id)); } catch { return null; }
    if (ds.every(l => ['xong', 'hong', 'huy'].includes(l.trang_thai))) {
      if (bao) for (const l of ds) { const c = l.ket_qua?.chua || []; if (l.trang_thai === 'hong') mach(`${l.mo_ta}. Chưa làm được: ${l.loi}`, true); else if (c.length) mach(`Còn ${c.length} người chưa làm được: ${c.slice(0, 2).join('; ')}`, true); }
      tai().catch(hetPhien);
      return ds;
    }
  }
  if (bao) mach('Máy chủ chưa nhận lệnh, có thể máy vừa tắt. Lệnh vẫn chờ ở mục Việc đã giao.');
  return null;
}
// choMatKhau hiện hộp chờ máy chủ tạo mật khẩu tạm rồi đưa ra, chỉ một lần.
async function choMatKhau(ids, may, ten) {
  const than = h('div.xep', h('div.dang-doi', h('i.xoay'), h('p', batKhong(may) ? `Đang chờ ${may.ten} tạo mật khẩu, mất từ vài giây tới vài phút.` : `${may.ten} đang tắt. Khi máy bật lên, mật khẩu tạm nằm ở mục Việc đã giao.`)));
  let mo = true;
  hop({ ten, nut: null, huy: 'Đóng', rong: ids.length > 1, noiDung: than }).then(() => { mo = false; });
  const ds = await theoLenh(ids);
  if (!mo) return;
  if (!ds) return thay(than, h('p', 'Máy chủ chưa trả lời. Mật khẩu tạm sẽ nằm ở mục ', h('a', { href: '#/lenh' }, 'Việc đã giao'), '.'));
  await hienMatKhau(than, ds);
}
async function hienMatKhau(than, ds) {
  const mk = [], loi = [];
  for (const l of ds) {
    if (l.trang_thai === 'hong') loi.push(l.loi);
    loi.push(...(l.ket_qua?.chua || []));
    if (l.co_mk) try { mk.push(...(await api('lenh/mat-khau', { id: l.id })).mat_khaus); } catch (e) { loi.push(e.message); }
  }
  thay(than, loi.length > 0 && h('p.bao.canh', { style: 'white-space:pre-line' }, 'Chưa làm được:\n' + loi.slice(0, 8).join('\n')),
    mk.length === 1 ? theMatKhau(mk[0].dang_nhap, mk[0].mat_khau) : mk.length > 1 && h('div.cuon', { style: 'max-height:50vh;overflow:auto' }, h('table.b', h('thead', h('tr', ['Họ và tên', 'Tên đăng nhập', 'Mật khẩu tạm'].map(x => h('th', x)))), h('tbody', mk.map(x => h('tr', h('td', x.ten), h('td', x.dang_nhap), h('td.ma', x.mat_khau)))))),
    mk.length > 0 && [h('p.mo', NHAC_MK), h('div.hang', h('button.nut.gon', { type: 'button', onclick: () => chep(mk.map(x => `${x.ten}\nTên đăng nhập: ${x.dang_nhap}\nMật khẩu tạm: ${x.mat_khau}`).join('\n\n')) }, 'Chép để gửi'))]);
}

// ---------- Bảng dùng chung ----------

// bang vẽ một bảng có tìm không dấu, lọc, sắp xếp, chia trang và chọn nhiều dòng. Trả về phần tử và hàm đổi dữ liệu.
function bang({ lay, cot, tim, loc = [], menu, hangLoat, xep = 0, nguoc = false, trong, ten, moiTrang = 20, cong, dauTim = '', lop = '' }) {
  let q = khongDau(dauTim), chon = new Set(), so1 = 1, theo = xep, ng = nguoc;
  const gt = loc.map(l => l.dau || ''), than = h('div.bang-gv.bang-qt' + lop), dem = h('span.so-tron'), oLoc = h('div.hang-loc'), thanh = h('div');
  const oTim = h('input', { type: 'search', placeholder: tim.nhac, value: dauTim, 'aria-label': 'Tìm', oninput: () => { q = khongDau(oTim.value.trim()); so1 = 1; ve(); } });
  // Bỏ dấu một lần cho mỗi dòng rồi nhớ lại theo mã dòng: mỗi lần gõ phải lọc nhiều lượt, có khi hàng chục nghìn tài khoản.
  const nhoChu = new Map(), chuTim = d => { const s = tim.chu(d); let c = nhoChu.get(d.khoa_dong); if (c?.[0] !== s) nhoChu.set(d.khoa_dong, c = [s, khongDau(s)]); return c[1]; };
  const loccc = (ds, bo) => { const tu = q.split(/\s+/); return ds.filter(d => loc.every((l, i) => i === bo || !gt[i] || l.lay(d) === gt[i]) && (!q || tu.every(t => chuTim(d).includes(t)))); };
  function veLoc(ds) {
    thay(oLoc, loc.map((l, i) => { // mỗi ô lọc chỉ có những giá trị đang có trong bảng
      const co = [...new Set(loccc(ds, i).map(l.lay))].filter(Boolean).sort((a, b) => String(l.nhan?.(a) || a).localeCompare(l.nhan?.(b) || b, 'vi'));
      if (gt[i] && !co.includes(gt[i])) co.unshift(gt[i]);
      return h('label.o-loc', l.ten, h('select', { onchange: ev => { gt[i] = ev.target.value; so1 = 1; ve(); } }, h('option', { value: '' }, 'Tất cả'), co.map(v => h('option', { value: v, selected: v === gt[i] }, l.nhan?.(v) || v))));
    }));
  }
  function ve() {
    const het = lay(), ds = loccc(het), c = cot[theo];
    ds.sort((a, b) => { const x = c.xep(a), y = c.xep(b); return (typeof x === 'string' ? x.localeCompare(y, 'vi') : x - y) * (ng ? -1 : 1); });
    dem.textContent = so(ds.length);
    const co = new Set(ds.map(d => d.khoa_dong)); for (const k of chon) if (!co.has(k)) chon.delete(k);
    const nhieu = Math.max(1, Math.ceil(ds.length / moiTrang)); so1 = Math.min(so1, nhieu);
    const hien = ds.slice((so1 - 1) * moiTrang, so1 * moiTrang), dangChon = ds.filter(d => chon.has(d.khoa_dong));
    veLoc(het);
    thay(thanh, hangLoat && dangChon.length > 0 && h('div.thanh-chon-gv', h('b', `Đã chọn ${dangChon.length}`), hangLoat(dangChon, () => { chon.clear(); ve(); }), dangChon.length < ds.length && h('button.nut-chu', { type: 'button', onclick: () => { for (const d of ds) chon.add(d.khoa_dong); ve(); } }, `Chọn cả ${ds.length}`), h('button.nut-chu', { type: 'button', onclick: () => { chon.clear(); ve(); } }, 'Bỏ chọn')));
    thay(than, h('div.cuon', h('table.b', h('thead', h('tr',
      hangLoat && h('th.o-chon', h('input', { type: 'checkbox', 'aria-label': 'Chọn cả trang', checked: hien.length > 0 && hien.every(d => chon.has(d.khoa_dong)), onchange: ev => { for (const d of hien) ev.target.checked ? chon.add(d.khoa_dong) : chon.delete(d.khoa_dong); ve(); } })),
      cot.map((x, i) => h('th' + (x.lop || ''), i === theo && { 'aria-sort': ng ? 'descending' : 'ascending' }, x.xep ? h('button', { type: 'button', onclick: () => { ng = i === theo ? !ng : !!x.nguoc; theo = i; ve(); } }, x.ten, h('i', { 'aria-hidden': 'true' }, i === theo ? ng ? '↓' : '↑' : '↕')) : x.ten)), menu && h('th.p', 'Thao tác'))),
    h('tbody', !hien.length ? h('tr', h('td.trong-bang', { colspan: 12 }, het.length ? 'Không có dòng nào khớp. Thử bỏ bớt ô lọc.' : trong)) : hien.map(d => h('tr', { 'data-chon': String(chon.has(d.khoa_dong)), 'data-tt': d.trang_thai },
      hangLoat && h('td.o-chon', h('input', { type: 'checkbox', 'aria-label': 'Chọn ' + d.ten, checked: chon.has(d.khoa_dong), onchange: ev => { ev.target.checked ? chon.add(d.khoa_dong) : chon.delete(d.khoa_dong); ve(); } })),
      cot.map((x, i) => { const v = x.o(d); return i ? h('td' + (x.lop || ''), { 'data-ten': x.ten || null, 'data-trong': v === '' }, h('div', v)) : h('td' + (x.lop || ''), v); }), menu && h('td.p.o-nut', h('span', h('button.nut-vuong', { type: 'button', 'aria-label': 'Việc với ' + d.ten, 'aria-haspopup': 'menu', 'aria-expanded': 'false', onclick: ev => moMenu(ev.currentTarget, menu(d)) }, hinh('cham'))))))),
    cong && ds.length > 1 && h('tfoot', h('tr', cong(ds).map((v, i) => h('td' + (cot[i].lop || ''), i ? { 'data-ten': cot[i].ten, 'data-trong': v === '' } : {}, h('div', v))))))),
    ds.length > moiTrang && h('div.chan-bang', h('span.mo.nho', `${(so1 - 1) * moiTrang + 1}–${Math.min(ds.length, so1 * moiTrang)} trong ${so(ds.length)}`), h('div.hang', h('button.nut.gon', { type: 'button', disabled: so1 <= 1, onclick: () => { so1--; ve(); } }, 'Trước'), h('span.nho', `Trang ${so1}/${nhieu}`), h('button.nut.gon', { type: 'button', disabled: so1 >= nhieu, onclick: () => { so1++; ve(); } }, 'Sau'))));
  }
  ve();
  return { loc: () => loccc(lay()), e: h('section.to', h('div.dau-to', h('h2', ten, dem)), h('label.tim-gv', hinh('tim'), oTim), loc.length > 0 ? oLoc : null, thanh, than), ve };
}
const oMay = { ten: 'Máy chủ', xep: d => d.may.ten, o: d => [d.may.ten, !batKhong(d.may) && h('small', den(d.may))] };
const tag = (tt, chu) => h('span.tt-tk.s-' + tt, chu);
const cacViec = ds => ds.map(([chu, viec, kieu]) => h('button.nut.gon' + (kieu || ''), { type: 'button', onclick: ev => lam(ev.target, viec) }, chu));

// ---------- Tổng quan ----------

const HIEN_TQ = 12; // số dòng mỗi danh sách ở Tổng quan, phần còn lại xem ở mục riêng
function veTongQuan(t) {
  const theSo = h('div.the-so'), viec = h('div'), thi = h('section.to'), ds = h('section.to', { style: 'margin-top:16px' });
  const the = (ten, n, phu, i, mau, d) => h('a.the-1' + mau, { href: '#/' + d, style: 'text-decoration:none' }, h('i', hinh(i)), h('span', h('small', ten), h('strong', n), h('small.mo', phu)));
  t.ve = () => {
    const ca = cacCa(), dang = ca.filter(c => c.trang_thai === 'dang_thi'), bat = K.may.filter(batKhong).length, tr = moi('truong'), gv = moi('tai_khoan');
    thay(theSo, the('Máy chủ đang bật', so(bat), `Trên ${so(K.may.length)} máy đã kết nối`, 'chu', '.t-luc', 'may'), the('Trường', so(tr.filter(x => x.trang_thai === 'hoat_dong').length), 'Đang dùng hệ thống', 'truong', '.t-lam', 'truong'), the('Tài khoản', so(gv.length), 'Giáo viên và quản trị', 'nhom', '.t-xanh', 'giao-vien'),
      the('Kỳ thi đang diễn ra', so(dang.length), `${so(dang.reduce((s, c) => s + c.so_em, 0))} học sinh`, 'lich', '.t-vang', 'ca'), the('Đang làm bài', so(dang.reduce((s, c) => s + c.da_vao - c.da_nop, 0)), `${so(dang.reduce((s, c) => s + c.da_nop, 0))} em đã nộp`, 'but', '.t-xam', 'ca'));
    const cTr = tr.filter(x => x.trang_thai === 'cho_duyet').length + donMoi('truong').length, cGV = gv.filter(x => x.trang_thai === 'cho_duyet').length + donMoi('giao_vien').length, cu = K.may.filter(banCu), treo = ca.filter(c => c.trang_thai === 'treo').length;
    thay(viec, [K.xin.length > 0 && [K.xin.length === 1 ? `${K.xin[0].ten} xin kết nối, đang chờ duyệt.` : `${K.xin.length} máy xin kết nối, đang chờ duyệt.`, 'don'], ...K.may.filter(m => m.trung).map(m => [`${m.ten}: ${CHU_TRUNG}`, 'may']), treo && [`${treo} kỳ thi chưa có kết quả mới vì máy chủ của trường đang tắt.`, 'ca'], cTr && [`${cTr} trường xin vào hệ thống.`, 'don'], cGV && [`${cGV} giáo viên chờ duyệt.`, 'don'], cu.length > 0 && [`${cu.length} máy chủ chưa cập nhật lên bản ${BAN}, file mẫu học sinh có thể còn kiểu cũ: ${cu.slice(0, 4).map(m => `${m.ten} (${m.phien_ban})`).join(', ')}${cu.length > 4 ? '…' : ''}.`, 'may']].filter(Boolean).map(([c, d]) => h('p.bao.canh', { style: 'margin-bottom:12px' }, c + ' ', h('a', { href: '#/' + d }, 'Xem'))));
    if (!K.may.length) return thay(thi, h('h2', 'Chưa có máy chủ nào kết nối'), CACH_NOI()), ds.hidden = true;
    ds.hidden = false;
    thay(thi, h('div.dau-to', h('h2', 'Đang thi'), h('span.mo.nho', dang.length ? 'Cập nhật mỗi phút' : '')), !dang.length ? h('p.mo', 'Không có kỳ thi nào đang diễn ra trên các máy chủ đang bật.') : dang.sort((a, b) => a.bat_dau - b.bat_dau).slice(0, HIEN_TQ).map(c => h('div.dong-ca-tt',
      h('div', h('b', c.ten + (c.lop ? ', lớp ' + c.lop : '')), h('div.mo.nho', [tenTruong(c), c.chu, `mở đề lúc ${gioGon(c.bat_dau)}`].filter(Boolean).join(', '))),
      h('div', h('div.thanh-nop', h('i', { style: `width:${100 * c.da_nop / Math.max(1, c.so_em)}%` })), h('span.nho.mo', `${c.da_vao}/${c.so_em} em đã vào, ${c.da_nop} em đã nộp`)), den(c.may))), dang.length > HIEN_TQ && h('p.mo.nho', { style: 'margin-top:12px' }, `Còn ${so(dang.length - HIEN_TQ)} kỳ thi khác. `, h('a', { href: '#/ca' }, 'Xem tất cả')));
    thay(ds, h('div.dau-to', h('h2', 'Các máy chủ'), h('a.nut.gon', { href: '#/may' }, 'Quản lý')), [...K.may].sort((a, b) => b.lan_cuoi - a.lan_cuoi).slice(0, HIEN_TQ).map(m => h('div.ky', h('div', h('b', m.ten), h('div.mo.nho', [m.ten_he_thong !== m.ten && m.ten_he_thong, 'bản ' + m.phien_ban, `${(K.phan.truong?.[m.id] || []).length} trường`, `${(K.phan.tai_khoan?.[m.id] || []).length} tài khoản`].filter(Boolean).join(', '))), m.lenh_cho > 0 && h('a.nho', { href: '#/lenh' }, `${m.lenh_cho} lệnh đang chờ`), den(m))), K.may.length > HIEN_TQ && h('p.mo.nho', { style: 'margin-top:12px' }, `Còn ${so(K.may.length - HIEN_TQ)} máy chủ khác. `, h('a', { href: '#/may' }, 'Xem tất cả')));
  };
  khung('', 'Tổng quan', 'Mọi máy chủ Khảo Thí Số EDU đã kết nối', null, theSo, viec, thi, ds);
  t.ve();
}
const tenTruong = x => (K.phan.truong?.[x.may.id] || []).find(t => t.id === x.truong)?.ten || x.ten_truong || x.may.ten;
const maTruong = x => (K.phan.truong?.[x.may.id] || []).find(t => t.id === x.truong)?.ma_chung || '';
const tinhCua = x => (K.phan.truong?.[x.may.id] || []).find(t => t.id === x.truong)?.tinh || '';

// ---------- Máy chủ ----------

const CACH_NOI = () => h('ol.cac-buoc', h('li', 'Trên máy của trường hoặc của giáo viên, cài Khảo Thí Số EDU bản 3.17.0 trở lên.'), h('li', 'Máy mới: khai tên trường, tài khoản rồi bấm “Gửi yêu cầu kết nối”. Máy đang dùng: vào mục Máy chủ, khung Quản trị trung tâm, bấm “Gửi yêu cầu kết nối”.'), h('li', 'Yêu cầu hiện ở trang này. So mã đối chiếu với mã trên máy đó rồi bấm Duyệt.'));
const duyetMay = x => hop({ ten: 'Duyệt máy này?', nut: 'Duyệt', noiDung: [h('div.doi-chieu', h('span.mo', 'Mã đối chiếu'), h('b', x.doi_chieu)), h('p', 'Gọi cho trường, hỏi mã đang hiện trên máy đó. Hai mã giống nhau thì mới duyệt.'), o('Tên trên trang này', 'ten', { value: x.ten, minlength: 2, maxlength: 80 })],
  luu: f => api('may', { id: x.id, viec: 'duyet', ten: f.ten.value }).then(() => { moLuc = Date.now(); mach('Đã duyệt ' + f.ten.value); return tai(); }) });
const dongXin = x => { const d = K.don.find(d => d.id === x.don); return h('div.ky.xin-noi',
  h('div', h('b', x.ten), h('div.mo.nho', [x.xin.nguoi, x.xin.lien_he, [x.xin.noi, x.xin.tinh].filter(Boolean).join(', '), 'gửi ' + ngayGio(x.noi_luc)].filter(Boolean).join(' · ')), d && h('div.nho', `Khớp với đơn ${d.ct.ho_ten} đã gửi trên trang chủ ngày ${ngay(d.luc)}`)),
  h('div.doi-chieu', h('span.mo', 'Mã đối chiếu'), h('b', x.doi_chieu)), h('div.hang', h('button.nut.gon.chinh', { onclick: () => duyetMay(x) }, 'Duyệt'), h('button.nut.gon', { onclick: () => tuChoiMay(x) }, 'Từ chối'))); };
const tuChoiMay = x => hop({ ten: `Từ chối ${x.ten}?`, nut: 'Từ chối', kieu: 'nguy', noiDung: [h('p', 'Máy đó không được kết nối. Trường muốn thì gửi lại yêu cầu khác.')], luu: () => api('may', { id: x.id, viec: 'tu_choi' }).then(() => { mach('Đã từ chối ' + x.ten); return tai(); }) });
// Quản trị tổng vào thẳng một máy: luôn bắt đầu từ trang đăng nhập của máy đó.
const vaoMay = m => {
  const mo = goc => open(goc + '/giao-vien#trung-tam', '_blank', 'noopener');
  if (m.phien_ban.localeCompare('3.17.0', 'en', { numeric: true }) < 0) return hop({ ten: 'Máy này cần cập nhật', nut: null, huy: 'Đóng', noiDung: [h('p', `${m.ten} đang chạy bản ${m.phien_ban}. Cài bản 3.17.0 trở lên thì mới vào được bằng tài khoản quản trị tổng.`)] });
  if (m.tt.dia_chi) return mo('https://' + m.tt.dia_chi);
  return hop({ ten: 'Vào quản trị ' + m.ten, nut: null, huy: 'Đóng', noiDung: [h('p', 'Máy này chưa có địa chỉ Internet nên chỉ vào được khi bạn ở cùng mạng hoặc ngồi tại máy đó.'), h('ol.cac-buoc', h('li', 'Mở trang đăng nhập giáo viên của máy đó.'), h('li', `Bấm “Đăng nhập qua ${location.host}”, rồi bấm Đồng ý.`)),
    h('button.nut', { type: 'button', onclick: () => mo('http://localhost') }, 'Tôi đang ngồi tại máy đó')] });
};
async function ghepMay() {
  const k = await hop({ ten: 'Kết nối máy chủ', nut: 'Lấy mã kết nối', noiDung: [o('Tên máy chủ', 'ten', { minlength: 2, maxlength: 80, placeholder: 'Ví dụ: Trường THCS Hoa Sen', autocomplete: 'off' }, 'Tên hiện trên trang này, đổi được sau')], luu: f => api('ma-ket-noi', { ten: f.ten.value }) });
  if (!k) return;
  await hop({ ten: 'Mã kết nối', nut: null, huy: 'Đóng', noiDung: [h('b.ma-ghep', k.ma), h('div.hang', h('button.nut.gon', { type: 'button', onclick: () => chep(k.ma) }, 'Chép mã')),
    h('ol.cac-buoc', h('li', 'Trên máy chủ của trường, mở Khảo Thí Số EDU bản 3.16.0 trở lên và đăng nhập bằng tài khoản quản trị hệ thống.'), h('li', 'Vào mục Máy chủ, tìm khung Quản trị trung tâm.'), h('li', 'Nhập mã này rồi bấm Kết nối. Máy đó cần có Internet.')),
    h('p.mo.nho', `Mã dùng một lần, hết hạn lúc ${ngayGio(k.het_luc)}. Ai có mã này thì nối được máy của họ vào đây, nên chỉ gửi cho đúng người.`)] });
  moLuc = Date.now(); tai().catch(hetPhien);
}
const CHU_TRUNG = 'có hai máy tính đang dùng chung một kết nối, thường do chép dữ liệu sang máy mới mà máy cũ còn bật. Trang này chỉ nhận số liệu của máy mở sau. Tắt Khảo Thí Số EDU ở máy cũ, hoặc ngắt kết nối ở đó rồi nhập mã mới.';
function veMay(t) {
  const lenhMay = (m, viec, them, chu) => api('may', { id: m.id, viec, ...them }).then(() => { mach(chu); return tai(); });
  const xin = h('div'), veXin = () => thay(xin, K.xin.length > 0 && h('section.to', { style: 'margin-bottom:16px' }, h('div.dau-to', h('h2', K.xin.length === 1 ? '1 máy xin kết nối' : `${K.xin.length} máy xin kết nối`)), K.xin.map(dongXin)));
  const b = bang({ ten: 'Danh sách máy chủ', lay: () => K.may.map(m => ({ ...m, may: m, khoa_dong: m.id })), trong: 'Chưa có máy chủ nào. Máy trường gửi yêu cầu kết nối thì hiện ở trang này để bạn duyệt.', tim: { nhac: 'Tìm tên máy chủ', chu: m => m.ten + ' ' + m.ten_he_thong },
    cot: [{ ten: 'Máy chủ', xep: m => m.ten, o: m => [h('b', m.ten), m.ten_he_thong && m.ten_he_thong !== m.ten && h('small.mo', m.ten_he_thong)] }, { ten: 'Tình trạng', xep: m => -m.lan_cuoi, o: m => [den(m), m.trung && h('small.mo', 'Hai máy dùng chung kết nối')] }, { ten: 'Phiên bản', xep: m => m.phien_ban, o: m => [m.phien_ban, banCu(m) && h('small.do', 'Cần cập nhật')] },
      { ten: 'Trường', lop: '.p', nguoc: true, xep: m => (K.phan.truong?.[m.id] || []).length, o: m => (K.phan.truong?.[m.id] || []).length }, { ten: 'Tài khoản', lop: '.p', nguoc: true, xep: m => (K.phan.tai_khoan?.[m.id] || []).length, o: m => (K.phan.tai_khoan?.[m.id] || []).length }, { ten: 'Lệnh chờ', lop: '.p', nguoc: true, xep: m => m.lenh_cho, o: m => m.lenh_cho || '' }],
    menu: m => [!m.khoa && { ten: 'Vào quản trị máy này', hinh: 'khien', lam: () => vaoMay(m) }, { ten: 'Đổi tên', hinh: 'but', lam: () => hop({ ten: 'Đổi tên máy chủ', nut: 'Lưu', noiDung: [o('Tên máy chủ', 'ten', { value: m.ten, minlength: 2, maxlength: 80 })], luu: f => lenhMay(m, 'doi_ten', { ten: f.ten.value }, 'Đã đổi tên') }) },
      '-',
      m.khoa ? { ten: 'Mở khóa kết nối', hinh: 'mo-khoa', lam: () => lenhMay(m, 'mo', {}, 'Đã mở khóa ' + m.ten).catch(e => mach(e.message, true)) }
        : { ten: 'Tạm khóa kết nối', hinh: 'khoa', nguy: true, lam: () => hop({ ten: `Tạm khóa kết nối với ${m.ten}?`, nut: 'Tạm khóa', kieu: 'nguy', noiDung: [h('p', 'Trang này ngừng nhận số liệu và ngừng giao lệnh cho máy đó. Trường vẫn thi bình thường trên máy của mình.')], luu: () => lenhMay(m, 'khoa', {}, 'Đã tạm khóa ' + m.ten) }) },
      { ten: 'Gỡ khỏi trung tâm', hinh: 'xoa', nguy: true, lam: () => hop({ ten: `Gỡ ${m.ten}?`, nut: 'Gỡ máy chủ', kieu: 'nguy', noiDung: [h('p', 'Số liệu của máy này trên trang trung tâm bị xóa, các lệnh đang chờ bị hủy. Dữ liệu thi trên máy của trường còn nguyên. Muốn nối lại thì máy đó gửi yêu cầu kết nối, mã trường giữ nguyên.')], luu: () => lenhMay(m, 'go', {}, 'Đã gỡ ' + m.ten) }) }] });
  khung('may', 'Máy chủ', 'Các máy tính đang chạy Khảo Thí Số EDU ở trường', h('button.nut', { onclick: ghepMay }, hinh('them'), 'Lấy mã kết nối'), xin, b.e);
  t.ve = () => { veXin(); b.ve(); };
  veXin();
}

// ---------- Đơn đăng ký: mọi yêu cầu đang chờ, gửi từ máy của trường hay từ trang chủ, nằm chung một chỗ ----------

const TAI_VE = 'https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi-Setup.exe';
const xuLyDon = (d, y, chu) => api('dang-ky', { id: d.id, ...y }).then(k => { if (chu) mach(chu); tai().catch(hetPhien); return k; });
const tuChoiDon = d => hop({ ten: `Từ chối đơn của ${d.ct.ho_ten}?`, nut: 'Từ chối', kieu: 'nguy', noiDung: [h('p', 'Đơn bị bỏ khỏi danh sách. Người đó gửi lại được.')], luu: () => xuLyDon(d, { viec: 'tu_choi' }, 'Đã từ chối') });

// Trường mới: hoặc dùng chung một máy chủ đang có, hoặc tự cài máy riêng rồi xin kết nối.
async function duyetTruong(d) {
  const ds = K.may.filter(m => m.tt.nhieu_truong && !m.khoa), daNhan = d.tt === 'nhan';
  const k = await hop({ ten: 'Duyệt ' + d.ct.ten_truong, nut: 'Duyệt', noiDung: [h('p.mo', [d.ct.ho_ten, d.ct.lien_he, [d.ct.noi, d.ct.tinh].filter(Boolean).join(', ')].filter(Boolean).join(' · ')), h('p', 'Trường này tổ chức thi trên máy nào?'),
    h('div.chon-vai', [!daNhan && ['', 'Trường cài máy riêng', 'Bạn gửi hướng dẫn cài cho trường. Máy của trường xin kết nối thì bạn duyệt một lần nữa.'], ...ds.map(m => [m.id, 'Dùng chung ' + m.ten, 'Tạo trường và tài khoản ngay. Bạn nhận mật khẩu tạm để gửi cho trường.' + (batKhong(m) ? '' : ' Máy này đang tắt, bật lên mới tạo.')])].filter(Boolean)
      .map(([v, ten, y], i) => h('label', h('input', { type: 'radio', name: 'noi', value: v, checked: !i }), h('span', h('b', ten), h('small.mo', y))))), daNhan && !ds.length && h('p.bao.canh', 'Chưa có máy chủ nào cho nhiều trường dùng chung.')],
  luu: async f => { const may = f.noi?.value; if (may === undefined) throw new Error('Chưa có máy chủ nào để chọn.'); return { may, ...await xuLyDon(d, may ? { viec: 'duyet', may } : { viec: 'nhan' }) }; } });
  if (!k) return;
  if (k.lenh) return choMatKhau(k.lenh, mayCua(k.may), 'Tài khoản quản trị trường');
  const chu = `Đơn đăng ký của ${d.ct.ten_truong} đã được nhận.\n1. Trên máy tính Windows dùng để tổ chức thi, tải và cài: ${TAI_VE}\n2. Khai tên trường “${d.ct.ten_truong}”, số liên lạc ${d.ct.lien_he}, rồi bấm “Gửi yêu cầu kết nối”.\n3. Đọc mã đối chiếu trên máy khi quản trị hệ thống gọi.`;
  return hop({ ten: 'Gửi hướng dẫn này cho trường', nut: null, huy: 'Đóng', noiDung: [h('p.khung-chu', { style: 'white-space:pre-line;overflow-wrap:anywhere' }, chu), h('div.hang', h('button.nut.gon.chinh', { type: 'button', onclick: () => chep(chu) }, 'Chép để gửi'))] });
}
// Giáo viên đăng ký ở máy của trường đã tự đặt mật khẩu, nên chỉ cần duyệt. Đăng ký trên trang chủ thì máy tạo mật khẩu tạm.
async function duyetGV(tuMay, tuWeb) {
  if (tuMay.length) await giao('tai_khoan', tuMay, { lenh: 'duyet' }, 'Đã giao lệnh duyệt');
  const lenh = [], loi = []; let may;
  for (const d of tuWeb) try { const k = await api('dang-ky', { id: d.id, viec: 'duyet' }); lenh.push(...k.lenh); may = mayCua(k.may) || may; } catch (e) { loi.push(`${d.ct.ho_ten}: ${e.message}`); }
  tai().catch(hetPhien);
  if (loi.length) mach(loi.slice(0, 2).join('; '), true);
  if (lenh.length) choMatKhau(lenh, may, lenh.length > 1 ? 'Tài khoản của ' + lenh.length + ' giáo viên' : 'Tài khoản mới');
}

function veDon(t) {
  const than = h('div.xep-to');
  const dong = (ten, phu, nut, ...them) => h('div.ky', h('div.o-don', h('b', ten), h('div.mo.nho', phu.filter(Boolean).join(' · ')), them), h('div.hang', nut));
  const muc = (ten, ds, nut) => ds.length > 0 && h('section.to', h('div.dau-to', h('h2', ten, h('span.so-tron', ds.length)), nut), ds);
  const nut = (chu, viec, chinh) => h('button.nut.gon' + (chinh ? '.chinh' : ''), { onclick: ev => lam(ev.target, viec) }, chu);
  const loiDon = d => d.loi && h('div.nho.do', 'Lần trước chưa làm được: ' + d.loi);
  t.ve = () => {
    const trWeb = donMoi('truong'), gvWeb = donMoi('giao_vien'), trMay = choDuyetCua('truong'), gvMay = choDuyetCua('tai_khoan'), lam1 = K.don.filter(d => d.tt === 'dang_lam'), cho = K.don.filter(d => d.tt === 'nhan'), TC = 'trên trang chủ';
    const moMay = (loai, x, chu) => giao(loai, [x], { lenh: chu }, chu === 'duyet' ? 'Đã giao lệnh duyệt' : 'Đã giao lệnh từ chối');
    const boMay = (loai, x) => hop({ ten: `Từ chối ${x.ten}?`, nut: 'Từ chối', kieu: 'nguy', noiDung: [h('p', loai === 'truong' ? 'Yêu cầu của trường và tài khoản người đăng ký bị xóa.' : 'Yêu cầu đăng ký bị xóa. Người này đăng ký lại được.')], luu: () => moMay(loai, x, 'tu_choi') });
    const tongGV = gvWeb.length + gvMay.length;
    thay(than, muc('Máy xin kết nối', K.xin.map(dongXin)),
      muc('Trường đăng ký', [...trWeb.map(d => dong(d.ct.ten_truong, [d.ct.ho_ten, d.ct.lien_he, [d.ct.noi, d.ct.tinh].filter(Boolean).join(', '), `gửi ${TC} ${ngayGio(d.luc)}`], [nut('Duyệt', () => duyetTruong(d), true), nut('Từ chối', () => tuChoiDon(d))], loiDon(d))),
        ...trMay.map(x => dong(x.ten, [x.lien_he, [x.noi, x.tinh].filter(Boolean).join(', '), 'đăng ký ở máy ' + x.may.ten], [nut('Duyệt', () => moMay('truong', x, 'duyet'), true), nut('Từ chối', () => boMay('truong', x))]))]),
      muc('Giáo viên đăng ký', [...gvWeb.map(d => dong(d.ct.ho_ten, [d.ct.dang_nhap, [d.ct.ten_truong, d.ct.ma_truong].filter(Boolean).join(' '), CAP[d.ct.cap_hoc], d.ct.don_vi, d.ct.lien_he, `gửi ${TC} ${ngayGio(d.luc)}`], [nut('Duyệt', () => duyetGV([], [d]), true), nut('Từ chối', () => tuChoiDon(d))], loiDon(d))),
        ...gvMay.map(x => dong(x.ten, [x.dang_nhap, [x.ten_truong, maTruong(x)].filter(Boolean).join(' '), CAP[x.cap_hoc], x.don_vi, 'đăng ký ở máy ' + x.may.ten], [nut('Duyệt', () => duyetGV([x], []), true), nut('Từ chối', () => boMay('tai_khoan', x))]))],
        tongGV > 1 && nut(`Duyệt cả ${tongGV} người`, () => hop({ ten: `Duyệt ${tongGV} giáo viên?`, nut: 'Duyệt tất cả', noiDung: [h('p', 'Chỉ duyệt khi bạn nhận ra tất cả những người trong danh sách.')], luu: async () => ({ ok: true }) }).then(k => k && duyetGV(gvMay, gvWeb)))),
      muc('Đã duyệt, chờ máy chủ tạo tài khoản', lam1.map(d => dong(d.loai === 'truong' ? d.ct.ten_truong : d.ct.ho_ten, [d.ct.dang_nhap, d.ten_may, 'mật khẩu tạm nằm ở mục Việc đã giao'], [h('a.nut.gon', { href: '#/lenh' }, 'Xem')]))),
      muc('Trường đã nhận đơn, chưa cài máy', cho.map(d => dong(d.ct.ten_truong, [d.ct.ho_ten, d.ct.lien_he, [d.ct.noi, d.ct.tinh].filter(Boolean).join(', '), 'gửi ' + ngay(d.luc)], [nut('Dùng chung máy khác', () => duyetTruong(d)), nut('Khép đơn', () => xuLyDon(d, { viec: 'xong' }, 'Đã khép đơn'))]))),
      !K.xin.length && !K.don.length && !trMay.length && !gvMay.length && h('section.to.xep', h('h2', 'Không có đơn nào đang chờ'), h('p', 'Trường và giáo viên đăng ký ở ', h('a', { href: '../giao-vien/#dang-ky', target: '_blank', rel: 'noopener' }, location.host), ', hoặc đăng ký trên máy của trường đã kết nối, đều hiện ở đây.')));
  };
  khung('don', 'Đơn đăng ký', 'Mọi trường, giáo viên và máy đang chờ duyệt', null, than);
  t.ve();
}

// ---------- Thống kê tài khoản theo từng trường ----------

const vua30 = x => x.trang_thai === 'hoat_dong' && x.vao_luc > Date.now() - 30 * 86400_000;
const demTK = ds => { const n = f => ds.filter(f).length; return { tong: ds.length, qt: n(x => x.vai !== 'giao_vien'), gv: n(x => x.vai === 'giao_vien'), dung: n(x => x.trang_thai === 'hoat_dong'), cho: n(x => x.trang_thai === 'cho_duyet'), khoa: n(x => x.trang_thai === 'khoa'), vao: n(vua30), chua: n(x => x.trang_thai === 'hoat_dong' && !x.vao_luc) }; };
const COT_TK = [['tong', 'Tài khoản'], ['qt', 'Quản trị'], ['gv', 'Giáo viên'], ['dung', 'Hoạt động'], ['cho', 'Chờ duyệt'], ['khoa', 'Đã khóa'], ['chua', 'Chưa đăng nhập'], ['vao', 'Vào 30 ngày qua']];
function thongKe() {
  const theo = new Map(), le = [];
  for (const x of moi('tai_khoan')) { const k = x.may.id + '/' + x.truong; if (x.truong) theo.set(k, [...(theo.get(k) || []), x]); else le.push(x); }
  return [...moi('truong').map(t => ({ ...t, tk: demTK(theo.get(t.khoa_dong) || []) })), ...(le.length ? [{ khoa_dong: 'le', le: true, ten: 'Không thuộc trường nào', tinh: '', ma_chung: '', may: { ten: '' }, trang_thai: '', tk: demTK(le) }] : [])];
}
function xuatThongKe(ds) {
  const co = new Set(ds.map(x => x.khoa_dong)), tk = moi('tai_khoan').filter(x => co.has(x.truong ? x.may.id + '/' + x.truong : 'le')).sort((a, b) => !a.truong - !b.truong || (a.ten_truong || '').localeCompare(b.ten_truong || '', 'vi') || a.ten.localeCompare(b.ten, 'vi'));
  const cong = demTK(tk), luc = 'Số liệu lúc ' + ngayGio(bayGio()), don = K.don.filter(d => d.loai === 'truong');
  const f = taoExcel([
    { ten: 'Theo trường', tieuDe: ['Thống kê tài khoản giáo viên theo trường', luc], cot: [['Mã trường', 11], ['Trường', 36], ['Tỉnh, thành phố', 18], ['Máy chủ', 26], ['Trạng thái', 12], ...COT_TK.map(c => [c[1], 12])], dong: ds.map(x => [x.ma_chung || '', x.ten, x.tinh || '', x.may.ten, TT_TK[x.trang_thai] || '', ...COT_TK.map(c => x.tk[c[0]])]), tong: ['', 'Tổng cộng', '', '', '', ...COT_TK.map(c => cong[c[0]])] },
    { ten: 'Danh sách tài khoản', tieuDe: ['Danh sách tài khoản', luc], cot: [['Mã trường', 11], ['Trường', 36], ['Họ và tên', 26], ['Tên đăng nhập', 28], ['Quyền', 18], ['Cấp học', 11], ['Tổ chuyên môn', 20], ['Trạng thái', 12], ['Vào gần nhất', 18]], dong: tk.map(x => [maTruong(x), x.ten_truong || '', x.ten, x.dang_nhap, VAI[x.vai], CAP[x.cap_hoc] || '', x.don_vi || '', TT_TK[x.trang_thai], x.vao_luc ? ngayGio(x.vao_luc) : 'Chưa đăng nhập']) },
    ...(don.length ? [{ ten: 'Trường chưa có máy chủ', tieuDe: ['Trường đã đăng ký, chưa có máy chủ', luc], cot: [['Trường', 36], ['Tỉnh, thành phố', 18], ['Xã, phường', 22], ['Người đăng ký', 24], ['Liên lạc', 22], ['Ngày gửi', 12]], dong: don.map(d => [d.ct.ten_truong, d.ct.tinh, d.ct.noi, d.ct.ho_ten, d.ct.lien_he, ngay(d.luc)]) }] : []),
  ]);
  const a = h('a', { href: URL.createObjectURL(f), download: `thong-ke-tai-khoan-${new Date(bayGio()).toLocaleDateString('sv-SE')}.xlsx` });
  document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(a.href), 60_000);
}
function veThongKe(t) {
  const theSo = h('div.the-so'), chua = h('div');
  const the = (ten, n, phu, i, mau, d) => h('a.the-1' + mau, { href: '#/' + d, style: 'text-decoration:none' }, h('i', hinh(i)), h('span', h('small', ten), h('strong', so(n)), h('small.mo', phu)));
  const b = bang({ ten: 'Tài khoản theo từng trường', lop: '.bang-so', lay: thongKe, trong: 'Chưa có trường nào trên các máy chủ đã kết nối.', tim: { nhac: 'Tìm mã, tên trường, tỉnh', chu: x => [x.ma_chung, x.ten, x.tinh, x.may.ten].join(' ') }, moiTrang: 50,
    loc: [{ ten: 'Tỉnh, thành phố', lay: x => x.le ? '' : x.tinh || 'Chưa khai tỉnh' }, { ten: 'Máy chủ', lay: x => x.may.ten }, { ten: 'Trạng thái', lay: x => x.trang_thai, nhan: v => TT_TK[v] }],
    cot: [{ ten: 'Trường', lop: '.o-ten', xep: x => (x.le ? '\uffff' : '') + x.ten, o: x => [h('b', x.ten), !x.le && h('small.mo', [x.ma_chung, x.tinh || 'Chưa khai tỉnh', x.trang_thai !== 'hoat_dong' && TT_TK[x.trang_thai].toLowerCase()].filter(Boolean).join(' · '))] },
      ...COT_TK.map(([k, ten]) => ({ ten, lop: '.p', nguoc: true, xep: x => x.tk[k], o: x => k === 'tong' && !x.le ? h('a', { href: '#/giao-vien?tim=' + encodeURIComponent(x.ma_chung || x.ten), 'aria-label': `Xem ${x.tk.tong} tài khoản của ${x.ten}` }, h('b', so(x.tk[k]))) : h('span' + (x.tk[k] ? '' : '.mo'), so(x.tk[k])) }))],
    cong: ds => ['Tổng cộng', ...COT_TK.map(([k]) => h('b', so(ds.reduce((s, x) => s + x.tk[k], 0))))] });
  const veThe = () => {
    const tr = moi('truong'), d = demTK(moi('tai_khoan')), don = K.don.filter(x => x.loai === 'truong' && x.tt !== 'dang_lam');
    thay(theSo, the('Trường đang dùng', tr.filter(x => x.trang_thai === 'hoat_dong').length, `trên ${K.may.length} máy chủ`, 'truong', '.t-lam', 'truong'), the('Tài khoản', d.tong, `${d.gv} giáo viên, ${d.qt} quản trị`, 'nhom', '.t-xanh', 'giao-vien'), the('Hoạt động', d.dung, `${d.vao} vào trong 30 ngày qua`, 'dung', '.t-luc', 'giao-vien'),
      the('Chờ duyệt', d.cho + donMoi('giao_vien').length, 'giáo viên', 'gio', '.t-vang', 'don'), the('Đã khóa', d.khoa, `${d.chua} chưa đăng nhập lần nào`, 'khoa', '.t-xam', 'giao-vien'));
    thay(chua, don.length > 0 && h('p.bao.canh', { style: 'margin-bottom:12px' }, `${don.length} trường đã đăng ký mà chưa có máy chủ: ${don.slice(0, 5).map(x => x.ct.ten_truong).join(', ')}${don.length > 5 ? '…' : ''}. `, h('a', { href: '#/don' }, 'Xem đơn')));
  };
  khung('thong-ke', 'Thống kê', 'Tài khoản giáo viên của từng trường, gộp từ mọi máy chủ', h('button.nut.chinh', { onclick: ev => lam(ev.target, async () => xuatThongKe(b.loc()), 'Đã tạo file Excel') }, hinh('tai'), 'Tải Excel'), theSo, chua, b.e);
  t.ve = () => { veThe(); b.ve(); };
  veThe();
}

// ---------- Trường ----------

const oTinh = v => h('label.o', 'Tỉnh, thành phố', h('select', { name: 'tinh' }, h('option', { value: '' }, 'Chọn tỉnh, thành phố'), TINH.map(t => h('option', { value: t, selected: t === v }, t))));
const o0 = (ten, n, t, chu) => h('label.o', ten, h('input', { name: n, ...t }), chu && h('small', chu));
const oChonMay = (ds, chu) => h('label.o', 'Máy chủ', h('select', { name: 'may', required: true }, ds.length > 1 && h('option', { value: '' }, 'Chọn máy chủ'), ds.map(m => h('option', { value: m.id }, m.ten + (batKhong(m) ? '' : ' (đang tắt)')))), chu && h('small', chu));
function themTruong() {
  const ds = K.may.filter(m => m.tt.nhieu_truong && !m.khoa);
  if (!ds.length) return hop({ ten: 'Thêm trường', nut: null, huy: 'Đóng', noiDung: [h('p', 'Chưa có máy chủ nào cho nhiều trường dùng chung. Trên máy chủ đó, vào mục Máy chủ và bật “Cho nhiều trường đăng ký”. Trường có máy chủ riêng thì chỉ cần kết nối máy chủ của trường.')] });
  return hop({ ten: 'Thêm trường', nut: 'Tạo trường', noiDung: [oChonMay(ds, 'Trường mới dùng chung máy chủ này'), o('Tên trường', 'ten', { minlength: 3, maxlength: 80 }), h('div.luoi-o', oTinh(''), o0('Địa chỉ', 'noi', { maxlength: 120 })), o0('Điện thoại hoặc email', 'lh', { maxlength: 80 }), h('div.luoi-o', o('Người quản trị trường', 'ho_ten', { minlength: 2, maxlength: 60 }), o('Tên đăng nhập', 'dn', { ...TEN_DN, autocomplete: 'off' }))],
    luu: async f => ({ may: mayCua(f.may.value), ...(await api('lenh', { may: [f.may.value], loai: 'truong', y: { lenh: 'them', ten: f.ten.value, tinh: f.tinh.value, noi: f.noi.value, lien_he: f.lh.value, ho_ten: f.ho_ten.value, dang_nhap: f.dn.value } })) }) }).then(k => k?.lenh && choMatKhau(k.lenh, k.may, 'Tài khoản quản trị trường'));
}
function veTruong(t) {
  const L = (d, y, chu) => giao('truong', d, y, chu);
  const b = bang({ ten: 'Danh sách trường', lay: () => moi('truong'), trong: 'Chưa có trường nào.', tim: { nhac: 'Tìm mã, tên trường, tỉnh, địa chỉ', chu: x => [x.ma_chung, x.ten, x.tinh, x.noi, x.lien_he].join(' ') },
    loc: [{ ten: 'Tỉnh, thành phố', lay: x => x.tinh || 'Chưa khai tỉnh' }, { ten: 'Máy chủ', lay: x => x.may.ten }, { ten: 'Trạng thái', lay: x => x.trang_thai, nhan: v => TT_TK[v] }],
    cot: [{ ten: 'Trường', lop: '.o-ten', xep: x => x.ten, o: x => [h('b', x.ten), h('small.mo', [x.tinh || 'Chưa khai tỉnh', x.noi, x.lien_he].filter(Boolean).join(' · '))] }, { ten: 'Mã trường', xep: x => x.ma_chung || '~', o: x => x.ma_chung ? h('button.nut-chu.ma', { type: 'button', title: 'Chép mã', 'aria-label': `Chép mã ${x.ma_chung} của ${x.ten}`, onclick: () => chep(x.ma_chung) }, x.ma_chung) : h('small.mo', 'Cấp khi duyệt') }, oMay, { ten: 'Giáo viên', lop: '.p', nguoc: true, xep: x => x.giao_vien, o: x => [x.giao_vien, x.cho_duyet > 0 && h('small', `${x.cho_duyet} chờ duyệt`)] }, { ten: 'Kỳ thi', lop: '.p', nguoc: true, xep: x => x.so_ca, o: x => x.so_ca }, { ten: 'Trạng thái', xep: x => x.trang_thai, o: x => tag(x.trang_thai, TT_TK[x.trang_thai]) }],
    menu: x => x.trang_thai === 'cho_duyet' ? [{ ten: 'Duyệt', hinh: 'dung', lam: () => L([x], { lenh: 'duyet' }, 'Đã giao lệnh duyệt').catch(e => mach(e.message, true)) }, { ten: 'Từ chối', hinh: 'xoa', nguy: true, lam: () => hop({ ten: `Từ chối ${x.ten}?`, nut: 'Từ chối', kieu: 'nguy', noiDung: [h('p', 'Yêu cầu của trường và tài khoản người đăng ký bị xóa.')], luu: () => L([x], { lenh: 'tu_choi' }, 'Đã giao lệnh từ chối') }) }]
      : [{ ten: 'Sửa thông tin', hinh: 'but', lam: () => hop({ ten: 'Sửa trường', nut: 'Lưu', noiDung: [o('Tên trường', 'ten', { value: x.ten, minlength: 3, maxlength: 80 }), h('div.luoi-o', oTinh(x.tinh), o0('Địa chỉ', 'noi', { value: x.noi, maxlength: 120 })), h('div.luoi-o', o0('Điện thoại hoặc email', 'lh', { value: x.lien_he, maxlength: 80 }), o0('Số em thi cùng lúc nhiều nhất', 'td', { type: 'number', min: 0, max: 100000, value: x.toi_da_em }, '0 là không giới hạn'))],
        luu: f => L([x], { lenh: 'sua', ten: f.ten.value, tinh: f.tinh.value, noi: f.noi.value, lien_he: f.lh.value, toi_da_em: Number(f.td.value) || 0 }, 'Đã giao lệnh sửa') }) },
      { ten: x.duyet_ca ? 'Cho giáo viên tự mở kỳ thi' : 'Bắt duyệt từng kỳ thi', hinh: 'khien', lam: () => L([x], { lenh: 'duyet_ca', bat: !x.duyet_ca }, 'Đã giao lệnh').catch(e => mach(e.message, true)) }, '-',
      x.trang_thai === 'khoa' ? { ten: 'Mở khóa trường', hinh: 'mo-khoa', lam: () => L([x], { lenh: 'mo' }, 'Đã giao lệnh mở khóa').catch(e => mach(e.message, true)) }
        : { ten: 'Khóa trường', hinh: 'khoa', nguy: true, lam: () => hop({ ten: `Khóa ${x.ten}?`, nut: 'Khóa trường', kieu: 'nguy', noiDung: [h('p', 'Mọi giáo viên của trường bị đưa ra khỏi hệ thống ngay khi máy chủ nhận lệnh. Đề, bài làm và điểm giữ nguyên.')], luu: () => L([x], { lenh: 'khoa' }, 'Đã giao lệnh khóa') }) }] });
  khung('truong', 'Trường', 'Mọi trường trên các máy chủ đã kết nối', h('button.nut.chinh', { onclick: themTruong }, hinh('them'), 'Thêm trường'), b.e);
  t.ve = b.ve;
}

// ---------- Giáo viên ----------

const oCap = v => h('label.o', 'Cấp học', h('select', { name: 'cap' }, h('option', { value: '' }, 'Chưa khai'), Object.entries(CAP).map(([k, x]) => h('option', { value: k, selected: k === v }, x))));
const chonTruong = (m, v) => { const ds = (K.phan.truong?.[m.id] || []).filter(x => x.trang_thai === 'hoat_dong' || x.id === v); return h('label.o', 'Trường', h('select', { name: 'truong', required: true }, ds.length !== 1 && h('option', { value: '' }, 'Chọn trường'), ds.map(x => h('option', { value: x.id, selected: x.id === v }, x.ten)))); };
function themGV() {
  const ds = K.may.filter(m => !m.khoa);
  if (!ds.length) return hop({ ten: 'Thêm giáo viên', nut: null, huy: 'Đóng', noiDung: [h('p', 'Kết nối ít nhất một máy chủ trước.')] });
  const noi = h('div', chonTruong(ds.length === 1 ? ds[0] : { id: '' })), may = oChonMay(ds);
  may.querySelector('select').addEventListener('change', ev => thay(noi, chonTruong(mayCua(ev.target.value) || { id: '' })));
  return hop({ ten: 'Thêm giáo viên', nut: 'Tạo tài khoản', noiDung: [may, noi, o('Họ và tên', 'ho_ten', { minlength: 2, maxlength: 60, autocomplete: 'off' }), o('Tên đăng nhập', 'dn', { ...TEN_DN, autocomplete: 'off' }, 'Email, số điện thoại, hoặc chữ không dấu viết liền'), h('div.luoi-o', oCap(''), o0('Tổ chuyên môn', 'dv', { maxlength: 80 })), h('label.o', 'Quyền', h('select', { name: 'vai' }, h('option', { value: 'giao_vien' }, VAI.giao_vien), h('option', { value: 'qt_truong' }, VAI.qt_truong)))],
    luu: async f => ({ may: mayCua(f.may.value), ...(await api('lenh', { may: [f.may.value], loai: 'tai_khoan', y: { lenh: 'them', truong: f.truong.value, ho_ten: f.ho_ten.value, dang_nhap: f.dn.value, cap_hoc: f.cap.value, don_vi: f.dv.value, vai_moi: f.vai.value } })) }) }).then(k => k?.lenh && choMatKhau(k.lenh, k.may, 'Tài khoản mới'));
}
function veGiaoVien(t) {
  const L = (d, y, chu) => giao('tai_khoan', d, y, chu), loiMach = e => mach(e.message, true);
  const khoa = (ds, xong) => hop({ ten: ds.length > 1 ? `Khóa ${ds.length} tài khoản?` : `Khóa tài khoản của ${ds[0].ten}?`, nut: 'Khóa tài khoản', kieu: 'nguy', noiDung: [h('p', 'Người bị khóa bị đưa ra khỏi mọi máy ngay khi máy chủ nhận lệnh. Đề, bài làm và điểm giữ nguyên.'), o0('Lý do', 'ly_do', { maxlength: 200, placeholder: 'Ví dụ: chuyển công tác' }, 'Không bắt buộc. Người bị khóa đọc được khi đăng nhập.')], luu: async f => { await L(ds, { lenh: 'khoa', ly_do: f.ly_do.value }, 'Đã giao lệnh khóa'); xong?.(); } });
  const datLai = async (ds, xong) => {
    const nhieuMay = new Set(ds.map(d => d.may.id)).size > 1;
    const k = await hop({ ten: ds.length > 1 ? `Đặt lại mật khẩu cho ${ds.length} người?` : `Đặt lại mật khẩu của ${ds[0].ten}?`, nut: 'Đặt lại mật khẩu', noiDung: [h('p', 'Mật khẩu đang dùng hết hiệu lực khi máy chủ nhận lệnh. Bạn nhận mật khẩu tạm để gửi cho người đó.')], luu: async () => ({ lenh: await giao('tai_khoan', ds, { lenh: 'dat_lai' }) }) });
    if (k?.lenh) { xong?.(); choMatKhau(k.lenh, nhieuMay ? ds.find(d => !batKhong(d.may))?.may || ds[0].may : ds[0].may, 'Mật khẩu tạm'); }
  };
  const quyen = d => hop({ ten: 'Cấp quyền cho ' + d.ten, nut: 'Lưu quyền', noiDung: [h('div.chon-vai', [['giao_vien', 'Soạn đề, mở kỳ thi và chấm bài của mình.'], ['qt_truong', 'Thêm quyền duyệt giáo viên, xem và quản lý mọi kỳ thi của trường.'], ['quan_tri', 'Toàn quyền trên máy chủ này, gồm mọi trường của máy.']].filter(([v]) => v === 'quan_tri' ? !d.may.tt.mot_quan_tri || d.vai === v : d.truong).map(([v, y]) => h('label', h('input', { type: 'radio', name: 'vai', value: v, checked: d.vai === v }), h('span', h('b', VAI[v]), h('small.mo', y))))),
    d.vai === 'giao_vien' && h('fieldset.quyen-rieng', h('legend', 'Quyền riêng của giáo viên'), h('label.danh', h('input', { type: 'checkbox', name: 'tu_mo', checked: d.tu_mo_ca }), h('span', 'Tự mở kỳ thi, không phải chờ duyệt')), h('label.danh', h('input', { type: 'checkbox', name: 'chia', checked: !d.khong_chia }), h('span', 'Chia sẻ đề cho đồng nghiệp')))],
    luu: async f => {
      const ds = [f.vai.value !== d.vai && { lenh: 'vai', vai_moi: f.vai.value }, f.tu_mo && f.tu_mo.checked !== d.tu_mo_ca && { lenh: 'tu_mo_ca', bat: f.tu_mo.checked }, f.chia && f.chia.checked === d.khong_chia && { lenh: 'chia_de', bat: f.chia.checked }].filter(Boolean);
      for (const [i, y] of ds.entries()) await L([d], y, i === ds.length - 1 && 'Đã giao lệnh đổi quyền');
    } });
  const b = bang({ ten: 'Danh sách tài khoản', dauTim: new URLSearchParams(location.hash.split('?')[1]).get('tim') || '', lay: () => moi('tai_khoan'), trong: 'Chưa có tài khoản nào.', tim: { nhac: 'Tìm tên, tên đăng nhập, tổ, trường, mã trường', chu: x => [x.ten, x.dang_nhap, x.don_vi, x.ten_truong, maTruong(x), x.tinh, x.may.ten].join(' ') },
    loc: [{ ten: 'Tỉnh, thành phố', lay: x => x.tinh }, { ten: 'Trường', lay: x => x.ten_truong }, { ten: 'Máy chủ', lay: x => x.may.ten }, { ten: 'Cấp học', lay: x => x.cap_hoc, nhan: v => CAP[v] }, { ten: 'Quyền', lay: x => x.vai, nhan: v => VAI[v] }, { ten: 'Trạng thái', lay: x => x.trang_thai, nhan: v => TT_TK[v] }],
    cot: [{ ten: 'Giáo viên', lop: '.o-ten', xep: x => x.ten.trim().split(/\s+/).at(-1) + ' ' + x.ten, o: x => h('div', anhChu(x), h('span', h('b', x.ten), h('small.mo', [x.dang_nhap, x.don_vi].filter(Boolean).join(' · ')))) }, { ten: 'Đơn vị công tác', lop: '.o-dv', xep: x => x.ten_truong, o: x => [x.ten_truong || 'Không thuộc trường', h('small.mo', [maTruong(x), x.tinh, x.may.ten !== x.ten_truong && x.may.ten].filter(Boolean).join(' · '))] },
      { ten: 'Quyền', xep: x => x.vai, o: x => h('span.vai.v-' + x.vai, VAI[x.vai]) }, { ten: 'Trạng thái', xep: x => x.trang_thai, o: x => [tag(x.trang_thai, TT_TK[x.trang_thai]), x.trang_thai === 'khoa' && x.khoa_ly_do && h('small.mo', x.khoa_ly_do), x.phai_doi && h('small.mo', 'mật khẩu tạm')] }, { ten: 'Vào gần nhất', lop: '.mot-dong', nguoc: true, xep: x => x.vao_luc, o: x => h('span.nho', vaoLuc(x)) }],
    menu: x => x.trang_thai === 'cho_duyet' ? [{ ten: 'Duyệt', hinh: 'dung', lam: () => L([x], { lenh: 'duyet' }, 'Đã giao lệnh duyệt').catch(loiMach) }, { ten: 'Từ chối', hinh: 'xoa', nguy: true, lam: () => hop({ ten: `Từ chối ${x.ten}?`, nut: 'Từ chối', kieu: 'nguy', noiDung: [h('p', 'Yêu cầu đăng ký bị xóa. Người này đăng ký lại được.')], luu: () => L([x], { lenh: 'tu_choi' }, 'Đã giao lệnh từ chối') }) }]
      : [{ ten: 'Sửa hồ sơ', hinh: 'but', lam: () => hop({ ten: 'Sửa hồ sơ', nut: 'Lưu', noiDung: [o('Họ và tên', 'ho_ten', { value: x.ten, minlength: 2, maxlength: 60 }), o('Tên đăng nhập', 'dn', { ...TEN_DN, value: x.dang_nhap, autocomplete: 'off' }), h('div.luoi-o', oCap(x.cap_hoc), o0('Tổ chuyên môn', 'dv', { value: x.don_vi, maxlength: 80 })), x.truong && chonTruong(x.may, x.truong)], luu: f => L([x], { lenh: 'sua', ho_ten: f.ho_ten.value, dang_nhap: f.dn.value, cap_hoc: f.cap.value, don_vi: f.dv.value, truong: f.truong?.value || '' }, 'Đã giao lệnh sửa') }) },
        x.trang_thai !== 'khoa' && { ten: 'Cấp quyền', hinh: 'khien', lam: () => quyen(x) }, { ten: 'Đặt lại mật khẩu', hinh: 'ma-khoa', lam: () => datLai([x]) },
        x.trang_thai !== 'khoa' && { ten: 'Đăng xuất khỏi mọi máy', hinh: 'ra', lam: () => L([x], { lenh: 'dang_xuat' }, 'Đã giao lệnh đăng xuất').catch(loiMach) }, '-',
        x.trang_thai === 'khoa' ? { ten: 'Mở khóa', hinh: 'mo-khoa', lam: () => L([x], { lenh: 'mo' }, 'Đã giao lệnh mở khóa').catch(loiMach) } : { ten: 'Khóa tài khoản', hinh: 'khoa', nguy: true, lam: () => khoa([x]) },
        { ten: 'Xóa tài khoản', hinh: 'xoa', nguy: true, lam: () => hop({ ten: `Xóa tài khoản của ${x.ten}?`, nut: 'Xóa hẳn', kieu: 'nguy', noiDung: [h('p', 'Chỉ xóa được tài khoản không còn đề và kỳ thi nào. Xóa rồi thì không lấy lại được.')], luu: () => L([x], { lenh: 'xoa' }, 'Đã giao lệnh xóa') }) }],
    hangLoat: (ds, xong) => { const co = tt => ds.filter(d => d.trang_thai === tt); return cacViec([co('cho_duyet').length && ['Duyệt', async () => { await L(co('cho_duyet'), { lenh: 'duyet' }, 'Đã giao lệnh duyệt'); xong(); }], co('hoat_dong').length && ['Khóa', () => khoa(co('hoat_dong'), xong)], co('khoa').length && ['Mở khóa', async () => { await L(co('khoa'), { lenh: 'mo' }, 'Đã giao lệnh mở khóa'); xong(); }], ds.length > co('cho_duyet').length && ['Đặt lại mật khẩu', () => datLai(ds.filter(d => d.trang_thai !== 'cho_duyet'), xong)]].filter(Boolean)); } });
  khung('giao-vien', 'Giáo viên', 'Tài khoản và quyền trên mọi máy chủ', h('button.nut.chinh', { onclick: themGV }, hinh('them'), 'Thêm giáo viên'), b.e);
  t.ve = b.ve;
}

// ---------- Ca thi ----------

function veCa(t) {
  const luc = c => c.bat_dau || c.gio_du_kien;
  const b = bang({ ten: 'Các kỳ thi', lay: cacCa, xep: 2, nguoc: true, trong: 'Chưa có kỳ thi nào.', tim: { nhac: 'Tìm tên kỳ thi, môn, lớp, trường, giáo viên', chu: c => [c.ten, c.mon, c.lop, c.chu, tenTruong(c), maTruong(c), c.may.ten].join(' ') },
    loc: [{ ten: 'Tình trạng', lay: c => c.trang_thai, nhan: v => TT_CA[v] }, { ten: 'Tỉnh, thành phố', lay: tinhCua }, { ten: 'Trường', lay: tenTruong }, { ten: 'Môn', lay: c => c.mon }],
    cot: [{ ten: 'Kỳ thi', lop: '.o-ten', xep: c => c.ten, o: c => [h('b', c.ten), h('small.mo', [c.mon, c.lop && 'lớp ' + c.lop, c.chu].filter(Boolean).join(' · '))] }, { ten: 'Trường', lop: '.o-dv', xep: tenTruong, o: c => [tenTruong(c), maTruong(c) && h('small.mo', maTruong(c)), !batKhong(c.may) && ['cho', 'dang_thi', 'treo'].includes(c.trang_thai) && h('small', den(c.may))] }, { ten: 'Thời gian', nguoc: true, xep: luc, lop: '.mot-dong', o: c => [`${gioPhut(luc(c))}, ${ngay(luc(c))}`, !c.bat_dau && h('small.mo', 'dự kiến')] },
      { ten: 'Tình trạng', xep: c => c.trang_thai, o: c => tag(c.trang_thai === 'cho' ? 'cho_thi' : c.trang_thai, TT_CA[c.trang_thai]) }, { ten: 'Đã vào', lop: '.p', nguoc: true, xep: c => c.da_vao, o: c => `${c.da_vao}/${c.so_em}` }, { ten: 'Đã nộp', lop: '.p', nguoc: true, xep: c => c.da_nop, o: c => c.da_nop }, { ten: 'Điểm trung bình', lop: '.p', nguoc: true, xep: c => c.co_diem ? c.diem_tb : -1, o: c => c.co_diem ? [h('b', diem(c.diem_tb)), h('small.mo', `${c.co_diem} em`)] : '' }] });
  khung('ca', 'Kỳ thi', 'Tên học sinh, bài làm và điểm từng em chỉ có trên máy chủ của trường', null, b.e);
  t.ve = b.ve;
}

// ---------- Đề thi ----------

function chiaDe(d) {
  const noi = K.may.filter(m => !m.khoa).map(m => {
    const tr = (K.phan.truong?.[m.id] || []).filter(x => x.trang_thai === 'hoat_dong');
    const ca = h('input', { type: 'checkbox', name: 'noi', value: m.id + '/', onchange: ev => { for (const x of ev.target.closest('fieldset').querySelectorAll('.rieng input')) { x.disabled = ev.target.checked; if (ev.target.checked) x.checked = false; } } });
    return h('fieldset', h('legend', m.ten + (m.id === d.may.id ? ' (máy đang có đề này)' : batKhong(m) ? '' : ' (đang tắt)')), h('label.danh', ca, h('span', 'Mọi giáo viên trên máy chủ này')), tr.length > 1 && tr.map(x => h('label.danh.rieng', h('input', { type: 'checkbox', name: 'noi', value: m.id + '/' + x.id }), h('span', x.ten))));
  });
  return hop({ ten: 'Chia đề “' + d.ten + '”', nut: 'Chia đề', noiDung: [h('p.mo', `${d.so_cau} câu, ${[d.mon, d.chu, tenTruong(d)].filter(Boolean).join(', ')}. Người nhận xem được câu hỏi và đáp án rồi lấy bản riêng để dùng.`), h('div.chon-noi', noi), o0('Lời nhắn', 'nhan', { maxlength: 200 }), h('p.mo.nho', 'Đề đi qua trung tâm ở dạng khóa, chỉ máy chủ nhận mở được.')],
    luu: async f => {
      const nhan = [...f.querySelectorAll('[name=noi]:checked')].map(x => { const [may, truong] = x.value.split('/'); return { may, truong }; });
      if (!nhan.length) throw new Error('Chọn ít nhất một nơi nhận.');
      await api('chia-de', { may: d.may.id, de: d.id, nhan, loi_nhan: f.nhan.value });
      mach(batKhong(d.may) ? 'Đã giao lệnh chia đề. Xem tiến độ ở mục Việc đã giao.' : `${d.may.ten} đang tắt. Đề được gửi đi khi máy đó bật.`); tai().catch(hetPhien);
    } });
}
function veDe(t) {
  const b = bang({ ten: 'Đề đã soạn', lay: () => moi('de'), xep: 3, nguoc: true, trong: 'Chưa có đề nào trên các máy chủ.', tim: { nhac: 'Tìm tên đề, môn, người soạn', chu: d => [d.ten, d.mon, d.chu, tenTruong(d)].join(' ') }, loc: [{ ten: 'Môn', lay: d => d.mon }, { ten: 'Trường', lay: tenTruong }, { ten: 'Máy chủ', lay: d => d.may.ten }],
    cot: [{ ten: 'Đề', lop: '.o-ten', xep: d => d.ten, o: d => [h('b', d.ten), h('small.mo', [d.mon, `${d.so_cau} câu`].join(' · '))] }, { ten: 'Người soạn', xep: d => d.chu, o: d => [d.chu, h('small.mo', tenTruong(d))] }, oMay, { ten: 'Ngày thi', nguoc: true, xep: d => d.luc, o: d => ngay(d.luc) }, { ten: '', lop: '.p', o: d => h('button.nut.gon', { type: 'button', onclick: () => chiaDe(d) }, hinh('chia'), 'Chia đề') }] });
  khung('de', 'Đề thi', 'Chia đề từ một máy chủ sang các trường khác', null, b.e);
  t.ve = b.ve;
}

// ---------- Việc đã giao ----------

async function veLenh(t) {
  let ds = (await api('lenh')).ds, chuKy = '';
  if (t !== trang) return;
  const b = bang({ ten: 'Việc đã giao', lay: () => ds.map(l => ({ ...l, ten: l.mo_ta, khoa_dong: l.id, may: { ten: l.ten_may } })), xep: 0, nguoc: true, trong: 'Chưa giao việc nào cho các máy chủ.', tim: { nhac: 'Tìm việc, người, máy chủ', chu: l => [l.mo_ta, l.nguoi_ten, l.ten_may].join(' ') }, loc: [{ ten: 'Tình trạng', lay: l => l.trang_thai, nhan: v => TT_LENH[v] }, { ten: 'Máy chủ', lay: l => l.ten_may }],
    cot: [{ ten: 'Lúc', lop: '.mot-dong', nguoc: true, xep: l => l.tao_luc, o: l => h('span.nho', gioGon(l.tao_luc)) }, { ten: 'Việc', lop: '.o-viec', xep: l => l.mo_ta, o: l => [l.mo_ta, h('small.mo', l.nguoi_ten)] }, { ten: 'Máy chủ', xep: l => l.ten_may, o: l => l.ten_may },
      { ten: 'Tình trạng', xep: l => l.trang_thai, o: l => [tag(l.trang_thai, TT_LENH[l.trang_thai]), l.loi && h('small.mo', l.loi), l.ket_qua?.chua?.length > 0 && h('small.mo', `Còn ${l.ket_qua.chua.length} người chưa làm được: ${l.ket_qua.chua.slice(0, 3).join('; ')}`)] },
      { ten: '', lop: '.p', o: l => l.co_mk ? h('button.nut.gon.chinh', { type: 'button', onclick: async () => { const than = h('div.xep'); await hienMatKhau(than, [l]).catch(e => mach(e.message, true)); l.co_mk = false; hop({ ten: 'Mật khẩu tạm', nut: null, huy: 'Đóng', rong: true, noiDung: than }).then(() => tai()); } }, 'Xem mật khẩu tạm') : l.trang_thai === 'cho' ? h('button.nut.gon', { type: 'button', onclick: ev => lam(ev.target, async () => { await api('lenh/huy', { id: l.id }); mach('Đã hủy lệnh'); await tai(); }) }, 'Hủy') : '' }] });
  khung('lenh', 'Việc đã giao', 'Máy chủ đang bật nhận lệnh sau vài giây tới vài phút. Máy đang tắt nhận khi bật lên.', null, b.e);
  t.ve = async () => { const m = (await api('lenh')).ds, k = JSON.stringify(m); if (t !== trang || k === chuKy) return; chuKy = k; ds = m; b.ve(); };
}

// ---------- Người quản trị, nhật ký ----------

const VIEC = { dk_truong: 'Trường đăng ký trên trang chủ', dk_giao_vien: 'Giáo viên đăng ký trên trang chủ', dk_duyet: 'Duyệt đơn đăng ký', dk_nhan: 'Nhận đơn đăng ký', dk_xong: 'Khép đơn đăng ký', dk_tu_choi: 'Từ chối đơn đăng ký', thiet_lap: 'Tạo tài khoản quản trị tổng', dang_nhap: 'Đăng nhập', doi_mat_khau: 'Đổi mật khẩu', ma_ghep: 'Lấy mã kết nối', may_xin: 'Máy xin kết nối', may_duyet: 'Duyệt máy kết nối', may_tu_choi: 'Từ chối kết nối', vao_may: 'Vào máy trường', may_noi: 'Máy chủ kết nối', may_ngat: 'Máy chủ tự ngắt', may_doi_ten: 'Đổi tên máy chủ', may_khoa: 'Tạm khóa kết nối', may_mo: 'Mở khóa kết nối', may_go: 'Gỡ máy chủ', lenh: 'Giao việc', lenh_huy: 'Hủy việc', xem_mat_khau: 'Xem mật khẩu tạm', chia_de: 'Chia đề', qt_them: 'Thêm người quản trị', qt_khoa: 'Khóa người quản trị', qt_mo: 'Mở khóa người quản trị', qt_dat_lai: 'Đặt lại mật khẩu quản trị', qt_xoa: 'Xóa người quản trị' };
async function veQuanTri(t) {
  const [q, nk] = await Promise.all([api('quan-tri'), api('nhat-ky')]);
  if (t !== trang) return;
  const lam1 = (viec, x, chu) => async () => { const k = await api('quan-tri', { viec, id: x.id }); if (chu) mach(chu); moTrang(); return k; };
  const hienTK = k => hop({ ten: 'Mật khẩu tạm', nut: null, huy: 'Đóng', noiDung: [theMatKhau(k.dang_nhap, k.mat_khau), h('p.mo', NHAC_MK), h('div.hang', h('button.nut.gon', { type: 'button', onclick: () => chep(`${TRANG_CHINH}\nTên đăng nhập: ${k.dang_nhap}\nMật khẩu tạm: ${k.mat_khau}`) }, 'Chép để gửi'))] });
  const them = async () => { const k = await hop({ ten: 'Thêm người quản trị', nut: 'Tạo tài khoản', noiDung: [h('p.bao.canh', 'Người này điều khiển được mọi trường trên mọi máy chủ, ngang với bạn.'), o('Họ và tên', 'ten', { minlength: 2, maxlength: 60, autocomplete: 'off' }), o('Tên đăng nhập', 'dn', { ...TEN_DN, autocomplete: 'off' })], luu: f => api('quan-tri', { viec: 'them', ho_ten: f.ten.value, dang_nhap: f.dn.value }) }); if (k) { await hienTK(k); moTrang(); } };
  const menu = x => [{ ten: 'Đặt lại mật khẩu', hinh: 'ma-khoa', lam: async () => { const k = await hop({ ten: `Đặt lại mật khẩu của ${x.ho_ten}?`, nut: 'Đặt lại mật khẩu', noiDung: [h('p', 'Mật khẩu đang dùng hết hiệu lực ngay.')], luu: lam1('dat_lai', x) }); if (k) hienTK(k); } }, '-',
    x.khoa ? { ten: 'Mở khóa', hinh: 'mo-khoa', lam: () => lam1('mo', x, 'Đã mở khóa')().catch(e => mach(e.message, true)) } : { ten: 'Khóa', hinh: 'khoa', nguy: true, lam: () => hop({ ten: `Khóa ${x.ho_ten}?`, nut: 'Khóa', kieu: 'nguy', noiDung: [h('p', 'Người này bị đưa ra khỏi trang quản trị trung tâm ngay.')], luu: lam1('khoa', x, 'Đã khóa') }) },
    { ten: 'Xóa', hinh: 'xoa', nguy: true, lam: () => hop({ ten: `Xóa ${x.ho_ten}?`, nut: 'Xóa hẳn', kieu: 'nguy', noiDung: [h('p', 'Nhật ký những việc người này đã làm vẫn giữ lại.')], luu: lam1('xoa', x, 'Đã xóa') }) }];
  khung('quan-tri', 'Người quản trị', 'Những người đăng nhập được trang này', h('button.nut.chinh', { onclick: them }, hinh('them'), 'Thêm người quản trị'),
    h('section.to', q.ds.map(x => h('div.ky', h('div.hang', { style: 'flex-wrap:nowrap' }, anhChu({ ten: x.ho_ten }), h('div', h('b', x.ho_ten, x.id === toi.id && h('span.mo', ' (bạn)')), h('div.mo.nho', [x.dang_nhap, x.vao_luc ? 'vào gần nhất ' + gioGon(x.vao_luc) : 'chưa đăng nhập'].join(', ')))), x.khoa ? tag('khoa', 'Đã khóa') : x.phai_doi && tag('cho_duyet', 'Mật khẩu tạm'), x.id !== toi.id && h('button.nut-vuong', { type: 'button', 'aria-label': 'Việc với ' + x.ho_ten, 'aria-haspopup': 'menu', onclick: ev => moMenu(ev.currentTarget, menu(x)) }, hinh('cham'))))),
    h('section.to', { style: 'margin-top:16px' }, h('h2', { style: 'margin-bottom:10px' }, 'Nhật ký'), h('div.cuon', h('table.b', h('thead', h('tr', ['Lúc', 'Người làm', 'Việc', 'Chi tiết'].map(x => h('th', x)))), h('tbody', nk.ds.map(x => h('tr', h('td.so.nho', ngayGio(x.luc)), h('td', x.nguoi_ten), h('td', VIEC[x.viec] || x.viec), h('td', { style: 'overflow-wrap:anywhere' }, x.ct))))))));
}
