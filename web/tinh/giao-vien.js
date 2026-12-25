// Khu làm việc của giáo viên: đăng nhập, danh sách ca thi, trang của từng ca, coi thi hộ.
// Địa chỉ sau dấu # cho biết đang ở đâu, nên nút quay lại của trình duyệt dùng được bình thường.
import { $, h, thay, api, mach, lam, hop, ngayGio, chonFile } from './chung.js';
import { hinh, oNhap } from './cong.js';
import { congGv } from './cong-gv.js';
import { cacBuocSoan } from './de-thi.js';
import { choLuu, moCaThi, taoNhap } from './soan.js';
import { veToChuc, veKetQuaCa, veCaChung, veKetQuaChung, veCaLop, veKetQuaLop, lopChuaMo } from './ca-thi.js';
import { veMayChu, doiMatKhau } from './quan-ly.js';
import { veTaiKhoan, oCapHoc, oTinh } from './tai-khoan.js';
import { veChiaDe, hopChia } from './chia-de.js';
import { veBoNao } from './bo-nao.js';
import { nhacDuLieuCu } from './du-lieu-cu.js';
import { dungLaiDeCu } from './de-cu.js';
import { VAI, veTheoDoi, veDuyet, daiDuyet, veTruong, veTongHop, veNhatKy } from './he-thong.js';

const goc = $('#goc');
let toi = {}, dungLai = null, luot = 0;
const di = d => { if (location.hash === '#/' + d) veTrang(); else location.hash = '#/' + d; };

// ---------- Đăng nhập, đăng ký ----------

const HUONG_DAN = () => h('section', h('h2', 'Tài khoản giáo viên'), h('ul', h('li', 'Đăng ký một lần, dùng cho mọi kỳ thi.'), h('li', 'Có mã đăng ký của trường thì dùng được ngay. Không có mã thì chờ quản trị trường duyệt.'), h('li', 'Quên mật khẩu thì nhờ quản trị của trường đặt lại.')));
const HUONG_DAN_TRUONG = () => h('section', h('h2', 'Sau khi gửi'), h('ul', h('li', 'Quản trị hệ thống gọi cho trường để xác minh rồi duyệt.'), h('li', 'Bạn đăng nhập, tạo mã đăng ký và gửi cho giáo viên của trường.'), h('li', 'Giáo viên trường nào chỉ thấy kỳ thi của trường đó.')));
let ghiChu = HUONG_DAN;
function theVao(con, ky = true) {
  dungLai?.(); dungLai = null;
  thay(goc, congGv(con, ghiChu(), dangNhap, dangKy, ky));
  ghiChu = HUONG_DAN;
}
function bieuMau(ten, o, nut, viec, ...cuoi) {
  const loi = h('p.bao.loi', { hidden: true, role: 'alert' }), n = h('button.nut.chinh.lon', nut);
  return h('form.xep', { onsubmit: async ev => {
    ev.preventDefault(); n.disabled = true; loi.hidden = true;
    try { await viec(ev.target); } catch (e) { loi.textContent = e.message; loi.hidden = false; }
    n.disabled = false;
  } }, ten && h('h1', ten), o, loi, n, cuoi);
}
const o = (ten, n, t = {}, chu) => h('label.o', t.required === false ? ten : h('span.bat-buoc', ten), h('input', { name: n, required: true, ...t }), chu && h('small', chu));

// Quản trị hệ thống vào máy này qua trang trung tâm, không gõ mật khẩu ở đây.
const LOI_VAO = { 'trinh-duyet': 'Lượt đăng nhập đó không bắt đầu từ trình duyệt này. Bấm đăng nhập lại.', 'chua-noi': 'Máy này chưa nối với quản trị hệ thống.', 'het-han': 'Lượt đăng nhập đã dùng hoặc đã quá hạn. Bấm đăng nhập lại.', mang: 'Chưa liên lạc được trang quản trị trung tâm. Kiểm tra Internet của máy này rồi thử lại.' };
let loiVao = '';
const quaTrungTam = () => api('/api/gv/qua-trung-tam', {}).then(k => { location.href = k.den; });
// Tình trạng nối với quản trị hệ thống, trên trang đăng nhập: đang chờ duyệt, hay chưa nối.
function daiKetNoi(tt) {
  if (tt.cho) return h('div.bao.canh', h('p', h('b', 'Đang chờ quản trị hệ thống duyệt máy này.'), ' Duyệt xong trang này tự báo.'), tt.doi_chieu && h('p', { style: 'margin-top:6px' }, 'Mã đối chiếu: ', h('b', { style: 'font-size:20px;letter-spacing:.12em' }, tt.doi_chieu), '. Đọc mã này khi quản trị hệ thống gọi.'));
  if (tt.mat) return h('div.bao.canh', h('p', tt.loi || 'Máy này chưa nối với quản trị hệ thống.'), h('p', { style: 'margin-top:8px' }, h('button.nut.gon', { type: 'button', onclick: ev => lam(ev.target, async () => { await api('/api/xin-lai', {}); await batDau(); }, 'Đã gửi yêu cầu kết nối') }, 'Gửi yêu cầu kết nối')));
  return null;
}
function choDuyetMay() {
  const l = luot, t = setInterval(async () => {
    if (l !== luot || toi.dang_nhap) return clearInterval(t);
    try {
      const k = await api('/api/toi');
      if (l !== luot || k.tt.cho) return;
      clearInterval(t); toi = k; dangNhap();
      if (k.tt.noi) mach('Máy này đã được duyệt. Bạn đăng nhập được rồi.');
    } catch { /* lần sau */ }
  }, 5000);
}

function dangNhap() {
  const ten = h('input', { name: 'dn', required: true, placeholder: 'Email hoặc tên đăng nhập', autocomplete: 'username', autocapitalize: 'none', spellcheck: 'false' });
  const mk = h('input', { name: 'mk', type: 'password', required: true, placeholder: 'Mật khẩu', autocomplete: 'current-password' });
  const hien = h('button', { type: 'button', 'aria-label': 'Hiện mật khẩu', 'aria-pressed': 'false', onclick: () => {
    mk.type = mk.type === 'password' ? 'text' : 'password';
    hien.setAttribute('aria-pressed', String(mk.type === 'text'));
  } }, hinh('mat'));
  const nho = h('input', { type: 'checkbox' });
  try { ten.value = localStorage.getItem('ktqg.ten_gv') || ''; nho.checked = !!ten.value; } catch { /* máy dùng chung */ }
  const tt = toi.tt || {}, daiLoi = loiVao && h('p.bao.loi', { role: 'alert' }, loiVao);
  loiVao = '';
  theVao(bieuMau(null, [
    daiLoi, daiKetNoi(tt),
    !toi.ma_hoa && h('p.bao.canh', 'Đường truyền này chưa được mã hóa. Chỉ dùng khi thi thử.'),
    oNhap('Email hoặc tên đăng nhập', 'nguoi', ten), oNhap('Mật khẩu', 'khoa', mk, hien),
    h('label.ghi-nho', nho, 'Ghi nhớ tên đăng nhập')],
  'Đăng nhập', async () => {
    await api('/api/gv/dang-nhap', { dang_nhap: ten.value, mat_khau: mk.value });
    try { if (nho.checked) localStorage.setItem('ktqg.ten_gv', ten.value); else localStorage.removeItem('ktqg.ten_gv'); } catch { /* vẫn đăng nhập được */ }
    await batDau();
  },
  h('p.phu-cong', h('button.nut-chu', { type: 'button', onclick: () => hop({ ten: 'Quên mật khẩu?', nut: null, huy: 'Đóng', noiDung: h('p', 'Giáo viên liên hệ quản trị trường để đặt lại mật khẩu. Quản trị trường liên hệ quản trị hệ thống.') }) }, 'Quên mật khẩu?')),
  h('p.phu-cong', 'Chưa có tài khoản? ', h('button.nut-chu', { type: 'button', onclick: dangKy }, 'Đăng ký')),
  toi.nhieu_truong && h('p.phu-cong', 'Trường chưa có trong hệ thống? ', h('button.nut-chu', { type: 'button', onclick: dangKyTruong }, 'Đăng ký trường')),
  tt.noi && h('p.phu-cong', 'Quản trị hệ thống? ', h('button.nut-chu', { type: 'button', onclick: ev => lam(ev.target, quaTrungTam) }, 'Đăng nhập qua ' + tt.trang))), false);
  if (tt.cho) choDuyetMay();
}

async function dangKy() {
  const tr = await api('/api/truong-mo').catch(() => ({ ds: [] }));
  if (tr.nhieu_truong && !tr.ds.length) return theVao(h('div.xep', h('h1', 'Chưa có trường nào trong hệ thống'), h('p', 'Trường của bạn cần đăng ký trước. Quản trị hệ thống duyệt xong thì giáo viên đăng ký tài khoản được.'), h('div.hai-nut', h('button.nut.chinh.lon', { onclick: dangKyTruong }, 'Đăng ký trường'), h('button.nut.lon', { onclick: dangNhap }, 'Về trang đăng nhập'))));
  theVao(bieuMau('Đăng ký tài khoản giáo viên', [
    o('Họ và tên', 'ten', { autocomplete: 'name', maxlength: 60 }),
    tr.nhieu_truong && h('label.o', h('span.bat-buoc', 'Trường'), h('select', { name: 'truong', required: true }, h('option', { value: '' }, 'Chọn trường của bạn'), tr.ds.sort((a, b) => a.ten.localeCompare(b.ten, 'vi')).map(t => h('option', { value: t.id }, t.ten + (t.noi ? `, ${t.noi}` : ''))))),
    tr.nhieu_truong && h('p.mo.nho', { style: 'margin-top:4px' }, 'Không thấy trường mình? ', h('button.nut-chu', { type: 'button', style: 'padding:0', onclick: dangKyTruong }, 'Đăng ký trường')),
    h('div.luoi-o', oCapHoc(), o('Tổ chuyên môn', 'dv', { required: false, maxlength: 80 })),
    o('Tên đăng nhập', 'dn', { autocomplete: 'username', autocapitalize: 'none', spellcheck: 'false', maxlength: 60 }, 'Email, số điện thoại, hoặc chữ không dấu viết liền'),
    o('Mật khẩu', 'mk', { type: 'password', minlength: 8, autocomplete: 'new-password' }, 'Ít nhất 8 ký tự'),
    o('Mã đăng ký', 'ma', { required: false, inputmode: 'numeric', autocomplete: 'off' }, 'Quản trị của trường có phát mã này thì nhập vào để dùng được ngay. Không có thì để trống và chờ duyệt.')],
  'Đăng ký', async f => {
    const k = await api('/api/gv/dang-ky', { ho_ten: f.ten.value, truong: f.truong?.value, don_vi: f.dv.value, cap_hoc: f.cap_hoc.value, dang_nhap: f.dn.value, mat_khau: f.mk.value, ma: f.ma.value });
    if (k.trang_thai === 'hoat_dong') return batDau();
    theVao(h('div.xep', h('h1', 'Đã gửi đăng ký'), h('p', 'Quản trị của trường cần duyệt tài khoản này. Duyệt xong là bạn đăng nhập được bằng tên và mật khẩu vừa đặt.'), h('button.nut.lon', { onclick: dangNhap }, 'Về trang đăng nhập')));
  }, h('button.nut.lon', { type: 'button', onclick: dangNhap }, 'Đã có tài khoản, đăng nhập')));
}

async function dangKyTruong() {
  const cacTinh = (await api('/api/truong-mo').catch(() => ({}))).cac_tinh || [];
  ghiChu = HUONG_DAN_TRUONG;
  theVao(bieuMau('Đăng ký trường', [
    h('p.mo', 'Người đăng ký sẽ là quản trị của trường: duyệt giáo viên, cho phép mở kỳ thi và xem mọi kỳ thi của trường.'),
    o('Tên trường', 'tt', { minlength: 3, maxlength: 80, autocomplete: 'organization', placeholder: 'Trường THCS Nguyễn Trãi' }), o('Địa chỉ', 'noi', { required: false, maxlength: 120, placeholder: 'Xã, phường' }, 'Giúp phân biệt với trường trùng tên'), oTinh(cacTinh),
    o('Điện thoại hoặc email của trường', 'lh', { maxlength: 80 }, 'Quản trị hệ thống gọi số này để xác minh'),
    o('Họ và tên của bạn', 'ten', { autocomplete: 'name', maxlength: 60 }), o('Tên đăng nhập', 'dn', { autocomplete: 'username', autocapitalize: 'none', spellcheck: 'false', maxlength: 60 }, 'Email, số điện thoại, hoặc chữ không dấu viết liền'),
    o('Mật khẩu', 'mk', { type: 'password', minlength: 8, autocomplete: 'new-password' }, 'Ít nhất 8 ký tự')],
  'Gửi đăng ký', async f => {
    await api('/api/truong/dang-ky', { ten_truong: f.tt.value, noi: f.noi.value, tinh: f.tinh.value, lien_he: f.lh.value, ho_ten: f.ten.value, dang_nhap: f.dn.value, mat_khau: f.mk.value });
    theVao(h('div.xep', h('h1', 'Đã gửi đăng ký trường'), h('p', 'Quản trị hệ thống sẽ xác minh rồi duyệt. Duyệt xong, bạn đăng nhập bằng tên và mật khẩu vừa đặt, và giáo viên của trường đăng ký tài khoản được.'), h('button.nut.lon', { onclick: dangNhap }, 'Về trang đăng nhập')));
  }, h('button.nut.lon', { type: 'button', onclick: dangNhap }, 'Đã có tài khoản, đăng nhập')));
}

// ---------- Khung trang ----------

// Các mục bên trái, theo quyền của người đang đăng nhập. Mỗi nhóm một việc: tổ chức thi, và quản trị.
function cacMuc() {
  const qt = toi.vai_tro !== 'giao_vien', cho = toi.cho ? toi.cho.truong + toi.cho.tai_khoan + toi.cho.ca : 0;
  if (toi.vai === 'du_phong') return [['Hệ thống', [['may-chu', 'Máy chủ']]]];
  const thi = toi.vai !== 'trung_tam';
  return [
    ['Thi', [thi && ['theo-doi', 'Theo dõi'], ['', 'Kỳ thi'], thi && ['tong-hop', 'Tổng hợp điểm'], thi && ['coi-thi', 'Coi thi hộ']]],
    ['tat_ca', 'trung_tam'].includes(toi.vai) && ['Soạn đề', [['chia-de', 'Chia sẻ đề', toi.de_moi], ['bo-nao', 'Bộ não đề thi']]],
    qt && ['Quản trị', [['duyet', 'Chờ duyệt', cho], toi.quan_tri && toi.nhieu_truong && ['truong', 'Các trường'], ['tai-khoan', 'Giáo viên'], ['nhat-ky', 'Nhật ký'], (toi.quan_tri || toi.coi_may) && ['may-chu', 'Máy chủ']]],
  ].filter(Boolean).map(([t, ds]) => [t, ds.filter(Boolean)]);
}
// Trang đang mở mà có người vừa đăng ký hay xin mở ca thi: đổi số trên menu và nhắc một câu, không phải chuyển trang mới thấy.
const soCho = c => (c ? c.truong + c.tai_khoan + c.ca : 0);
function nhacViecCho(moi) {
  const cu = toi.cho, n = soCho(moi);
  toi.cho = moi;
  const a = $('.ben a[href="#/duyet"]');
  if (a) { a.querySelector('.so-cho')?.remove(); if (n) a.append(h('b.so-cho', { 'aria-label': `${n} việc` }, n)); }
  if (!cu || !a) return;
  if (moi.truong > cu.truong) mach('Có trường mới đăng ký. Mở mục Chờ duyệt để xem.');
  else if (moi.tai_khoan > cu.tai_khoan) mach('Có giáo viên mới đăng ký. Mở mục Chờ duyệt để xem.');
  else if (moi.ca > cu.ca) mach('Có kỳ thi mới xin mở. Mở mục Chờ duyệt để xem.');
  if (n > soCho(cu) && location.hash === '#/duyet' && !$('dialog[open]')) veTrang();
}
setInterval(async () => {
  if (document.hidden || !toi.dang_nhap || toi.phai_doi || toi.vai_tro === 'giao_vien') return;
  const id = toi.id;
  try { const t = await api('/api/toi'); if (t.dang_nhap && t.id === id && toi.id === id) nhacViecCho(t.cho); } catch { /* lần sau */ }
}, 15000);
const icon = { 'chia-de': 'chia', 'bo-nao': 'sao', 'theo-doi': 'may', '': 'lich', 'tong-hop': 'bieu', 'coi-thi': 'mat', duyet: 'khien', truong: 'truong', 'tai-khoan': 'nhom', 'nhat-ky': 'so', 'may-chu': 'chu' };
function khung(muc, ...con) {
  dungLai?.(); dungLai = null;
  thay(goc, h('div.khu', h('header.ben',
    h('a.ten-khu', { href: '#/' }, h('i', hinh('sach')), h('span', h('b', (toi.quan_tri && toi.nhieu_truong ? toi.ten_he_thong : toi.ten_truong) || 'Hệ thống thi'), h('span', VAI[toi.vai_tro]))),
    h('nav', { 'aria-label': 'Các mục' }, cacMuc().map(([t, ds]) => h('div', h('span', t), ds.map(([d, ten, so]) => h('a', { href: '#/' + d, 'aria-current': d === muc && 'page' }, hinh(icon[d]), ten, so > 0 && h('b.so-cho', { 'aria-label': `${so} việc` }, so)))))),
    h('button.nut.gon.toi', { onclick: moTaiKhoan, title: 'Tài khoản của bạn' }, hinh('nguoi'), toi.ten), toi.phien_ban && h('small.so-ban', 'Khảo Thí Số EDU, bản ' + toi.phien_ban)), h('main.than', con)));
  $('.ben nav').scrollLeft = Math.max(0, ($('.ben [aria-current]')?.offsetLeft || 0) - 60); // trên điện thoại các mục là một hàng ngang
}
function moTaiKhoan() {
  const nut = (chu, viec) => h('button.nut', { type: 'button', onclick: ev => { ev.target.closest('dialog').close(); viec(); } }, chu);
  if (toi.tong) return hop({ ten: toi.ten, nut: null, huy: 'Đóng', noiDung: [h('p.mo', 'Quản trị tổng, vào máy này qua trang trung tâm. Đổi tên hay mật khẩu thì làm ở trang đó.'), h('div.hang', nut('Đăng xuất khỏi máy này', async () => { await api('/api/dang-xuat', {}); location.hash = ''; batDau(); }))] });
  hop({ ten: toi.ten, nut: null, huy: 'Đóng', noiDung: [h('p.mo', [`Tên đăng nhập ${toi.ten_dang_nhap}`, VAI[toi.vai_tro].toLowerCase(), toi.ten_truong, toi.ma_truong && (toi.nhieu_truong || toi.tt?.noi) && 'mã trường ' + toi.ma_truong].filter(Boolean).join(', ')), h('div.hang', nut('Sửa hồ sơ', suaHoSo), nut('Đổi mật khẩu', doiMatKhau), nut('Đăng xuất', async () => { await api('/api/dang-xuat', {}); location.hash = ''; batDau(); }))] });
}

const suaHoSo = () => hop({ ten: 'Hồ sơ của bạn', nut: 'Lưu', noiDung: [o('Họ và tên', 'ho_ten', { maxlength: 60, value: toi.ten }), oCapHoc(toi.cap_hoc), o('Tổ chuyên môn', 'don_vi', { required: false, maxlength: 80, value: toi.don_vi })],
  luu: async f => { await api('/api/gv/ho-so', { ho_ten: f.ho_ten.value, cap_hoc: f.cap_hoc.value, don_vi: f.don_vi.value }); mach('Đã lưu hồ sơ'); setTimeout(batDau, 50); } });

// Vào bằng mật khẩu tạm do quản trị đặt: phải đặt mật khẩu của mình rồi mới làm việc khác.
function datMatKhauMoi() {
  dungLai?.(); dungLai = null;
  thay(goc, h('main.giua', h('div.to', bieuMau('Đặt mật khẩu mới', [h('p', `Chào ${toi.ten}. Bạn đang dùng mật khẩu tạm do quản trị đặt. Đặt mật khẩu của riêng bạn để tiếp tục.`),
    o('Mật khẩu mới', 'moi', { type: 'password', minlength: 8, autocomplete: 'new-password' }, 'Ít nhất 8 ký tự'), o('Gõ lại mật khẩu mới', 'lai', { type: 'password', minlength: 8, autocomplete: 'new-password' })],
  'Lưu và tiếp tục', async f => {
    if (f.moi.value !== f.lai.value) throw new Error('Hai ô mật khẩu chưa giống nhau.');
    await api('/api/gv/doi-mat-khau', { moi: f.moi.value }); mach('Đã đặt mật khẩu mới'); await batDau();
  }, h('button.nut.lon', { type: 'button', onclick: async () => { await api('/api/dang-xuat', {}); batDau(); } }, 'Đăng xuất')))));
}

// ---------- Danh sách ca thi ----------

const NHOM = [
  ['Đang thi', x => x.ca?.trang_thai === 'dang_thi'],
  ['Chờ chấm', x => x.ca?.trang_thai === 'ket_thuc'],
  ['Đã mở, chờ bắt đầu', x => x.ca?.trang_thai === 'cho'],
  ['Còn lớp chưa thi', x => x.ca && x.soan?.so_lop > (x.ca.lop?.length || 0) && x.soan.so_lop > 1],
  ['Đang soạn', x => !x.ca && !(x.soan?.da_nhap > 0)],
  ['Đã xong', () => true],
];
function tinhTrang(x) {
  const c = x.ca, s = x.soan, d = x.duyet?.trang_thai;
  if (!c && d) return { cho: 'Chờ duyệt', duoc: 'Được phép mở', tra_lai: 'Bị trả lại' }[d];
  if (s?.so_lop > 1 && c?.trang_thai === 'da_cham' && c.lop?.length < s.so_lop) return `Đã thi ${c.lop.length}/${s.so_lop} lớp`;
  if (!c) return toi.vai === 'trung_tam' && s.da_nhap ? `Đã có kết quả ${s.da_nhap}/${s.so_truong} trường` : s.da_nhap ? 'Đã có kết quả' : s.da_tron ? 'Đã trộn đề' : s.so_cau ? `${s.so_cau} câu hỏi` : 'Chưa có câu hỏi';
  return { cho: `${c.da_vao.toLocaleString('vi-VN')}/${c.so_em.toLocaleString('vi-VN')} em đã vào`, dang_thi: `${c.da_nop}/${c.da_vao} em đã nộp`, ket_thuc: 'Chờ chấm bài', da_cham: `Đã chấm, ${c.da_vao} em dự thi` }[c.trang_thai];
}

function viTriDuLieu() {
  const ten = toi.tai_cho ? 'Lưu trên máy này' : 'Lưu trên máy chủ trường';
  const xem = () => hop({ ten: 'Dữ liệu và thử tải', nut: null, huy: 'Đóng', noiDung: [
      h('p', 'Chương trình lưu đề, bài làm và điểm bằng SQLite trên máy chạy KhaoThi.exe. Mỗi kỳ thi có một tệp riêng.'),
      toi.thu_muc && h('p.link-thi', toi.thu_muc),
      h('h3', 'Trước kỳ thi đông học sinh'),
      h('p', 'Khi chưa có kỳ thi thật, chạy Thu-tai-3000.cmd trong thư mục chương trình. Phép thử dùng dữ liệu tạm, sau đó mở lại và đối chiếu từng câu.'),
      h('p', 'Thi thử qua mạng trường với đủ thiết bị. Kiểm tra số máy đã tải đề và các máy mất kết nối trước khi tính giờ.'),
      h('h3', 'Sao lưu sau kỳ thi'), h('p', 'Đóng chương trình rồi sao lưu cả thư mục dữ liệu vào nơi chỉ người được phân quyền mới mở được.'),
      toi.quan_tri && [h('h3', 'Đổi máy hoặc chuyển sang bản mới'), h('p', 'Vào mục Máy chủ, phần Dữ liệu cũ, để đưa kỳ thi, đề và điểm từ thư mục cũ vào đây.')]] });
  return h('button.noi-luu', { onclick: xem }, hinh('disk'), ten, hinh('dong'));
}

function thongKe(t) {
  const muc = (i, ten, so) => h('div', h('i', hinh(i)), h('span', ten), h('strong', so.toLocaleString('vi-VN')));
  return h('div.tong-ca', { 'aria-label': 'Các kỳ thi đang mở trong danh sách' },
    muc('lich', 'Kỳ thi đang mở', t.so_ca), muc('nhom', 'Đã vào phòng', t.da_vao),
    muc('gio', 'Chưa vào', t.so_em - t.da_vao), muc('dung', 'Đã nộp bài', t.da_nop));
}

async function trangDanhSach() {
  const l = luot;
  const soan = ['tat_ca', 'trung_tam'].includes(toi.vai);
  let loc = '', truong = '';
  const cacTruong = toi.quan_tri && toi.nhieu_truong ? (await api('/api/qt/truong')).ds : [];
  if (l !== luot) return;
  const locTruong = cacTruong.length > 1 && h('select.chon-lop', { 'aria-label': 'Lọc theo trường', onchange: ev => { truong = ev.target.value; tai(); } }, h('option', { value: '' }, 'Mọi trường'), cacTruong.map(t => h('option', { value: t.id }, t.ten)));
  const ds = h('div'), tim = h('input', { type: 'search', placeholder: 'Tìm theo tên, môn hoặc mã kỳ thi', 'aria-label': 'Tìm kỳ thi', oninput: ev => { loc = ev.target.value.toLowerCase(); ve(); } });
  const thu = h('button.nut', { onclick: ev => lam(ev.target, async () => di('thi/' + (await api('/api/tt/mau', {})).id), 'Đã tạo kỳ thi thử với 10 câu hỏi và 30 em mẫu') }, 'Tạo kỳ thi thử');
  const soLieu = h('div'), nhac = h('div'), bao = h('p.bao.canh', { hidden: true, role: 'status' });
  const muc = h('select.chon-lop', { 'aria-label': 'Trạng thái kỳ thi', onchange: () => ve() },
    h('option', { value: '' }, 'Tất cả trạng thái'), NHOM.map(([ten]) => h('option', { value: ten }, ten)));
  khung('', h('div.tieu', h('div', h('h1', 'Kỳ thi'), h('p.mo', toi.quan_tri ? 'Mọi kỳ thi trên hệ thống' : toi.vai_tro === 'qt_truong' ? 'Kỳ thi của ' + toi.ten_truong : 'Các kỳ thi của bạn')),
    h('div.hang', soan && thu, toi.vai === 'tat_ca' && h('button.nut', { onclick: ev => lam(ev.currentTarget, async () => { const id = await dungLaiDeCu(toi.phai_xin); if (id && l === luot) di('thi/' + id); }) }, hinh('so'), 'Dùng lại đề cũ'), soan && h('button.nut.chinh', { onclick: ev => lam(ev.currentTarget, async () => di('thi/' + await taoNhap())) }, hinh('them'), 'Tạo kỳ thi'), toi.vai === 'chinh' && h('button.nut.chinh', { onclick: napGoi }, 'Nạp gói đề'))),
    nhac, bao, soLieu, h('div.hang.loc-ca', h('label.tim-ca', hinh('tim'), tim), muc, locTruong, viTriDuLieu()), ds);
  let d = [], con1 = 0, dangMo = false, lan = 0, cu = '', het = false;
  const moNhanh = x => {
    if (x.ca || toi.vai !== 'tat_ca' || !x.soan?.da_tron || x.soan.so_truong !== 1 || !x.so_em ||
        x.soan.da_nhap > 0 || toi.phai_xin && x.duyet?.trang_thai !== 'duoc') return null;
    return h('button.nut.gon.chinh.mo-nhanh', { onclick: async ev => {
      if (dangMo) return;
      dangMo = true;
      try {
        await lam(ev.currentTarget, async () => {
          if (!await moCaThi(x.id)) return;
          mach('Đã mở kỳ thi');
          if (l === luot) di('thi/' + x.id);
        });
      } finally { dangMo = false; }
    } }, 'Mở kỳ thi');
  };
  const ve = () => {
    const co = d.filter(x => !loc || [x.ten,x.mon,x.chu_ten,x.ten_truong,x.ca?.ma].join(' ').toLowerCase().includes(loc));
    const con = new Set(co), nhom = [];
    for (const [ten, la] of NHOM) {
      const g = [...con].filter(la);
      g.forEach(x => con.delete(x));
      if (!g.length || (muc.value && muc.value !== ten)) continue;
      nhom.push(h('section.nhom', h('h2', ten, h('small', g.length)), h('div.to.bang-ca', g.map(x => {
        const tt = x.ca?.trang_thai, mo = ['cho','dang_thi'].includes(tt);
        const phu = [x.mon, ngayGio(x.gio_du_kien), x.so_em.toLocaleString('vi-VN') + ' học sinh', x.chu_ten,
          x.soan?.so_lop > 1 && x.soan.so_lop + ' lớp', toi.quan_tri && toi.nhieu_truong && (x.ca?.ky.length > 1 && !x.ca.lop ? x.ca.ky.length + ' trường' : x.ten_truong)];
        return h('div.hang-ca', h('a.dong-ca', { href: '#/thi/' + x.id },
          h('i.mon', hinh(mo ? 'may' : 'so')),
          h('span.ten', h('b', x.ten), h('span.mo.nho', phu.filter(Boolean).join('  ·  '))),
          h('span.tt', { 'data-mo': mo }, tinhTrang(x)),
          mo && x.ca.ma && h('span.ma-nho', x.ca.ma), hinh('dong')), moNhanh(x));
      }))));
    }
    thay(ds, !d.length ? h('section.to.xep.trong', hinh('lich'), h('h2', 'Chưa có kỳ thi nào'),
      h('p.mo', soan ? 'Tạo kỳ thi và nhập đề cùng danh sách học sinh từ Excel. Để làm quen, hãy thử trước với 10 câu và 30 học sinh mẫu.' : 'Nạp gói đề do trung tâm gửi để bắt đầu.'))
      : nhom.length ? nhom : h('p.to', 'Không có kỳ thi phù hợp.'),
      con1 > 0 && h('p.mo.nho', 'Còn ' + con1.toLocaleString('vi-VN') + ' kỳ thi cũ hơn. ', h('button.nut-chu', { onclick: ev => { het = true; lam(ev.target, tai); } }, 'Hiện tất cả')));
  };
  const tai = async () => {
    if (dangMo) return;
    const so = ++lan;
    try {
      const k = await api('/api/gv/viec?' + new URLSearchParams({ ...(truong && { truong }), ...(het && { het: 1 }) }));
      if (dangMo || l !== luot || so !== lan) return;
      bao.hidden = true;
      const dau = JSON.stringify([k.ds, k.con, k.dang_mo]);
      if (cu === dau) return;
      thay(soLieu, toi.vai !== 'trung_tam' && thongKe(k.dang_mo));
      d = k.ds; con1 = k.con; cu = dau; ve();
    } catch (e) {
      if (so !== lan || l !== luot) return;
      if (e.ma === 401) return batDau();
      bao.hidden = false; bao.textContent = 'Chưa cập nhật được danh sách. Đang kết nối lại…';
    }
  };
  await tai();
  if (l !== luot) return;
  lap(tai, 5000);
  nhacDuLieuCu(nhac, toi, tai);
  if (soan && toi.vai === 'tat_ca') $('.than').append(h('p.mo.nho', { style: 'margin-top:22px' }, 'Nhận đề từ nơi khác? ', h('button.nut-chu', { onclick: napGoi }, 'Nạp gói đề (.goide)')));
}

function lap(viec, ms) { // chỉ chạy khi trang đang hiện, tự dừng khi sang trang khác
  let chay = true; const l = luot;
  dungLai = () => { chay = false; };
  (async () => { while (true) { await new Promise(r => setTimeout(r, ms)); if (!chay || l !== luot) return; if (!document.hidden) await viec().catch(e => { if (e.ma === 401) batDau(); }); } })();
}

async function napGoi() {
  const [f] = await chonFile('.goide'); if (!f) return;
  await hop({ ten: 'Nạp gói đề', nut: 'Nạp gói', noiDung: [h('p', f.name), h('label.o', 'Mã nạp gói', h('input.o-ma', { name: 'ma', required: true, inputmode: 'numeric', autocomplete: 'off', placeholder: '0000 0000 0000 0000 0000' }), h('small', '20 chữ số. Trung tâm gửi mã này riêng, không gửi chung với file.'))], luu: async form => {
    const b = new FormData(); b.append('ma', form.ma.value); b.append('file', f);
    const k = await api('/api/ca/nap-goi', b); mach(`Đã nạp ${k.ten}, ${k.so_em} em`); di('thi/' + k.ky_thi);
  } });
}

// ---------- Trang của một ca thi ----------

// chiCa: trang riêng của một ca trong đề gán cho nhiều lớp; phần soạn đề nằm ở trang của kỳ thi gốc.
async function trangThi(id, chon, chiCa) {
  const l = luot;
  let cam = ''; // đề chung: trường trông coi ca của mình mà không xem được phần soạn đề
  const boQua = e => { if (e.ma === 403) cam = e.message; else if (e.ma !== 404) throw e; return null; };
  await choLuu(); // trường vừa sửa phải nằm trên máy chủ rồi mới đọc lại
  let [k, c] = await Promise.all([chiCa ? null : api('/api/tt/ky/' + id).catch(boQua), api('/api/ca/' + id).catch(boQua)]);
  if (l !== luot) return;
  const theoLop = !!k?.ca_theo_lop;
  if (theoLop) c = null;
  if (!k && !c && cam) return khung('', h('p.bao.loi', cam), h('p', { style: 'margin-top:14px' }, h('a', { href: '#/' }, 'Về danh sách')));
  if (!k && !c) return khung('', h('p.bao.loi', 'Không có kỳ thi này. Có thể kỳ thi đã bị xóa.'), h('p', { style: 'margin-top:14px' }, h('a', { href: '#/' }, 'Về danh sách')));
  const moLai = b => { luot++; trangThi(id, b, chiCa).catch(loiTrang); };
  const loiTrang = e => { if (e.ma === 401) batDau(); else mach(e.message, true); };
  const tt = c?.thong_tin || k, trungTam = toi.vai === 'trung_tam', chung = !theoLop && k?.cac_ca.length > 1 && k.cac_ca;
  const ttKy = c ? [c.trang_thai] : (k?.cac_ca || []).map(x => x.trang_thai);
  const khoa = (c || chung || theoLop) && ttKy.length > 0 && (ttKy.every(x => x === 'ket_thuc' || x === 'da_cham') ? 'xong' : ttKy.includes('dang_thi') ? 'dang_thi' : 'cho');
  const lopXong = t => k.cac_ca.length > 0 && !lopChuaMo(k).length && k.cac_ca.every(x => t.includes(x.trang_thai));
  const buoc = [
    ...(k ? cacBuocSoan(k, { moLai, khoa, trungTam, laLuot: () => l === luot, lap, capDau: x => capDau(x), quanTri: toi.quan_tri }) : []),
    ...(theoLop ? [{ ten: 'Tổ chức thi', xong: lopXong(['ket_thuc', 'da_cham']), ve: noi => veCaLop(noi, { id, k, moLai, lap }) }, { ten: 'Kết quả', xong: lopXong(['da_cham']), ve: noi => veKetQuaLop(noi, { id, k }) }]
      : chung ? [{ ten: 'Tổ chức thi', xong: chung.every(x => ['ket_thuc', 'da_cham'].includes(x.trang_thai)), ve: noi => veCaChung(noi, { id, k, moLai, lap }) }, { ten: 'Kết quả', xong: chung.every(x => x.trang_thai === 'da_cham'), ve: noi => veKetQuaChung(noi, { id, k }) }]
      : !trungTam ? [{ ten: 'Tổ chức thi', xong: ['ket_thuc', 'da_cham'].includes(c?.trang_thai), ve: noi => veToChuc(noi, { id, k, c, moLai, lap, laLuot: () => l === luot }) },
      { ten: 'Kết quả', xong: c?.trang_thai === 'da_cham', ve: noi => veKetQuaCa(noi, { id, k, c, moLai, lap }) }] : []),
  ];
  let i = chon ?? (theoLop && k.cac_ca.length ? buoc.findIndex(b => b.ten === (lopXong(['da_cham']) ? 'Kết quả' : 'Tổ chức thi')) : chung ? buoc.findIndex(b => b.ten === (chung.every(x => x.trang_thai === 'da_cham') ? 'Kết quả' : 'Tổ chức thi')) : c ? buoc.findIndex(b => b.ten === (c.trang_thai === 'da_cham' ? 'Kết quả' : 'Tổ chức thi')) : buoc.findIndex(b => !b.xong));
  if (!buoc[i]) i = buoc.length - 1; // địa chỉ ghi số bước không có
  const xoa = () => hop({ ten: 'Xóa kỳ thi này?', nut: 'Xóa hẳn', noiDung: [h('p.bao.loi', `Đề, đáp án, danh sách học sinh và mọi bài làm của “${tt.ten}” sẽ bị xóa khỏi máy chủ, không lấy lại được.`),
    (c?.luu_tru?.duong || (k?.cac_ca || []).some(x => ['ket_thuc', 'da_cham'].includes(x.trang_thai))) && h('p', 'Thư mục mà máy chủ đã tự lưu khi kỳ thi kết thúc thì vẫn còn. Muốn bỏ hẳn thì xóa cả thư mục đó trong ', h('b', 'KhaoThi-DuLieu\\luu-tru'), '.'), h('label.o', 'Gõ XOA để xác nhận', h('input', { name: 'xn', required: true, pattern: 'XOA|xoa|XÓA|xóa', autocomplete: 'off' }))], luu: async () => { if (k) await api('/api/tt/ky/' + id, undefined, 'DELETE'); else await api(`/api/ca/${id}/lenh`, { lenh: 'xoa' }); di(''); } });
  const noi = h('div', { id: 'noi-dung' }), tenCa = h('h1'), motDong = h('p.mo');
  // Trang soạn sửa tên, môn, giờ ngay tại chỗ thì dòng đầu trang đổi theo.
  const capDau = x => { tenCa.textContent = x.ten + (c?.cac_lop?.some(Boolean) ? ', lớp ' + c.cac_lop.filter(Boolean).join(', ') : ''); motDong.textContent = [x.mon && `Môn ${x.mon}`, `${x.thoi_luong / 60} phút`, ngayGio(x.gio_du_kien), k?.chu_ten, toi.nhieu_truong && toi.quan_tri && c?.ten_truong].filter(Boolean).join(', '); };
  capDau(tt);
  khung('', h('div.tieu', h('div', chiCa && c.goc ? h('a', { href: '#/thi/' + c.goc }, 'Các lớp thi đề này') : h('a', { href: '#/' }, 'Tất cả kỳ thi'), tenCa, motDong),
    h('div.hang', k?.chia_duoc && k.so_cau > 0 && h('button.nut.gon', { onclick: ev => lam(ev.currentTarget, () => hopChia(k)) }, hinh('chia'), 'Chia sẻ'), k && h('button.nut.gon', { onclick: ev => lam(ev.target, async () => di('thi/' + (await api(`/api/tt/ky/${id}/nhan-ban`, {})).id), 'Đã tạo bản sao: giữ câu hỏi, chưa có danh sách học sinh') }, 'Tạo bản sao'), (k || c.quyen.chu) && !c?.cac_lop?.length && c?.trang_thai !== 'dang_thi' && !k?.cac_ca.some(x => x.trang_thai === 'dang_thi') && h('button.nut.gon.nguy', { onclick: xoa }, 'Xóa'))),
  k && daiDuyet(k, () => moLai(i)), buoc.length > 1 && h('ol.buoc', buoc.map((b, j) => h(b.xong ? 'li.xong' : 'li', { 'aria-current': j === i && 'step' }, h('button', { onclick: () => moLai(j) }, h('span.tron', j + 1), b.ten)))), noi);
  await buoc[i].ve(noi);
  // Các bước chưa tổ chức thi: cửa sổ khác sửa đề, trộn lại hay mở ca thì trang này đọc lại. Trang soạn tự lo phần của nó.
  if (k && l === luot && i > 0 && (i < 3 || !c && !chung && !theoLop)) lap(async () => {
    const r = await api(`/api/tt/ky/${id}/dau`);
    if (l === luot && r.dau !== k.dau && !document.querySelector('dialog[open]') && !document.activeElement?.matches('#noi-dung input')) moLai(['Tổ chức thi', 'Kết quả'].includes(buoc[i].ten) ? undefined : i);
  }, 3000);
}

// ---------- Coi thi hộ ----------

function trangCoiThi() {
  khung('coi-thi', h('div.tieu', h('div', h('h1', 'Coi thi hộ'), h('p.mo', 'Theo dõi một phòng thi do giáo viên khác phụ trách'))), h('section.to', { style: 'max-width:480px' }, bieuMau('', [h('p', 'Giáo viên phụ trách kỳ thi đưa cho bạn hai mã dưới đây. Bạn theo dõi được phòng đó, cộng giờ và cho học sinh đổi máy.'),
    o('Mã kỳ thi', 'ca', { inputmode: 'numeric', autocomplete: 'off', maxlength: 7 }, '6 chữ số, giống mã học sinh dùng'), o('Mã phòng', 'phong', { inputmode: 'numeric', autocomplete: 'off', maxlength: 7 }, '6 chữ số')],
  'Vào phòng', async f => { const k = await api('/api/gt/vao', { ma_ca: f.ca.value, ma_phong: f.phong.value }); location.href = '/giam-thi?ca=' + k.ky; })));
}

// ---------- Chuyển trang ----------

async function veTrang() {
  const l = ++luot; dungLai?.(); dungLai = null;
  const kh = (...a) => { if (l === luot) khung(...a); }, la = (...a) => { if (l === luot) lap(...a); }; // người dùng đã sang trang khác thì thôi
  const [muc, id, b] = location.hash.replace(/^#\/?/, '').split('/');
  try {
    toi = { ...toi, ...(!['thi', 'ca'].includes(muc) && await api('/api/toi')) }; // số việc chờ duyệt và quyền có thể vừa đổi
    if (l !== luot) return;
    if (!toi.dang_nhap || toi.phai_doi) return batDau();
    const qt = toi.vai_tro !== 'giao_vien';
    if (toi.vai === 'du_phong') return toi.quan_tri ? await veMayChu(kh, la, toi) : khung('', h('p.bao.canh', 'Đây là máy dự phòng. Giáo viên làm việc trên máy chính của trường.'));
    if (['thi', 'ca'].includes(muc) && id) await trangThi(id, b ? +b : undefined, muc === 'ca');
    else if (muc === 'coi-thi') trangCoiThi();
    else if (muc === 'chia-de') await veChiaDe(kh, di, toi);
    else if (muc === 'bo-nao') await veBoNao(kh, di, id, b, la);
    else if (muc === 'theo-doi') { const nhac = h('div'); await veTheoDoi((m, ...c) => kh(m, nhac, ...c), la, toi); nhacDuLieuCu(nhac, toi, veTrang); }
    else if (muc === 'tong-hop') await veTongHop(kh, toi);
    else if (muc === 'duyet' && qt) await veDuyet(kh, veTrang, toi);
    else if (muc === 'truong' && toi.quan_tri) await veTruong(kh, veTrang);
    else if (muc === 'tai-khoan' && qt) await veTaiKhoan(kh, toi, id);
    else if (muc === 'nhat-ky' && qt) await veNhatKy(kh, toi);
    else if (muc === 'may-chu' && (toi.quan_tri || toi.coi_may)) await veMayChu(kh, la, toi);
    else await trangDanhSach();
  } catch (e) {
    if (e.ma === 401) return batDau();
    khung(['thi', 'ca'].includes(muc) ? '' : muc, h('p.bao.loi', e.message), h('p', { style: 'margin-top:14px' }, h('button.nut', { onclick: veTrang }, 'Thử lại')));
  }
}
addEventListener('hashchange', () => { if (toi.dang_nhap) { scrollTo(0, 0); veTrang(); } });

async function batDau() {
  luot++;
  try { toi = await api('/api/toi'); } catch (e) { thay(goc, h('main.giua', h('div.to.xep', h('h1', 'Chưa liên lạc được máy chủ'), h('p', 'Kiểm tra mạng và cửa sổ chương trình trên máy chủ.'), h('button.nut', { onclick: batDau }, 'Thử lại')))); return; }
  if (toi.vai === '') return location.replace('/thiet-lap');
  const ma = /^#loi-vao=([\w-]+)$/.exec(location.hash)?.[1], tuVao = location.hash === '#trung-tam';
  if (ma || tuVao) history.replaceState(null, '', location.pathname);
  if (ma) loiVao = LOI_VAO[ma] || '';
  if (tuVao && !toi.dang_nhap && toi.tt?.noi) { try { return await quaTrungTam(); } catch (e) { loiVao = e.message; } }
  if (toi.dang_nhap && toi.phai_doi) datMatKhauMoi();
  else if (toi.dang_nhap) { if (toi.nhieu_truong && toi.vai_tro !== 'giao_vien' && !location.hash.startsWith('#/')) history.replaceState(null, '', '#/theo-doi'); await veTrang(); }
  else if (location.hash === '#dang-ky-truong' && toi.nhieu_truong) dangKyTruong();
  else if (location.hash === '#dang-ky') dangKy();
  else dangNhap();
}
batDau();
