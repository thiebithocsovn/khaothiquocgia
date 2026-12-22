// Khu làm việc của giáo viên: đăng nhập, danh sách ca thi, trang của từng ca, coi thi hộ.
// Địa chỉ sau dấu # cho biết đang ở đâu, nên nút quay lại của trình duyệt dùng được bình thường.
import { $, h, thay, api, mach, lam, hop, ngayGio, den, chonFile, WEB } from './chung.js';
import { cong } from './cong.js';
import { cacBuocSoan, suaThongTin } from './de-thi.js';
import { veToChuc, veKetQuaCa } from './ca-thi.js';
import { veTaiKhoan, veMayChu, doiMatKhau } from './quan-ly.js';

const goc = $('#goc');
let toi = {}, dungLai = null, luot = 0;
const di = d => { if (location.hash === '#/' + d) veTrang(); else location.hash = '#/' + d; };

// ---------- Đăng nhập, đăng ký ----------

const HUONG_DAN = () => h('section', h('h2', 'Tài khoản giáo viên'), h('ul', h('li', 'Đăng ký một lần, dùng cho mọi ca thi.'), h('li', 'Có mã đăng ký của trường thì dùng được ngay. Không có mã thì chờ quản trị duyệt.'), h('li', 'Quên mật khẩu thì nhờ quản trị của trường đặt lại.')));
const theVao = (...con) => { dungLai?.(); dungLai = null; thay(goc, cong('giao-vien', con, HUONG_DAN())); $('input')?.focus(); };
function bieuMau(ten, o, nut, viec, ...cuoi) {
  const loi = h('p.bao.loi', { hidden: true, role: 'alert' }), n = h('button.nut.chinh.lon', nut);
  return h('form.xep', { onsubmit: async ev => {
    ev.preventDefault(); n.disabled = true; loi.hidden = true;
    try { await viec(ev.target); } catch (e) { loi.textContent = e.message; loi.hidden = false; }
    n.disabled = false;
  } }, h('h1', ten), o, loi, n, cuoi);
}
const o = (ten, n, t = {}, chu) => h('label.o', t.required === false ? ten : h('span.bat-buoc', ten), h('input', { name: n, required: true, ...t }), chu && h('small', chu));

function dangNhap() {
  theVao(bieuMau('Giáo viên đăng nhập', [
    !toi.ma_hoa && h('p.bao.canh', 'Đường truyền này chưa được mã hóa. Chỉ dùng khi thi thử.'),
    o('Tên đăng nhập', 'dn', { autocomplete: 'username', autocapitalize: 'none', spellcheck: 'false' }), o('Mật khẩu', 'mk', { type: 'password', autocomplete: 'current-password' })],
  'Đăng nhập', async f => { await api('/api/gv/dang-nhap', { dang_nhap: f.dn.value, mat_khau: f.mk.value }); await batDau(); },
  h('button.nut.lon', { type: 'button', onclick: dangKy }, 'Đăng ký tài khoản'),
  WEB && h('p.mo', 'Bản chạy trên web có sẵn tài khoản ', h('b', 'quantri'), ', mật khẩu ', h('b', WEB.matKhau), '. Nếu bạn đã đổi thì dùng mật khẩu mới.')));
}

function dangKy() {
  theVao(bieuMau('Đăng ký tài khoản giáo viên', [
    o('Họ và tên', 'ten', { autocomplete: 'name', maxlength: 60 }), o('Tổ chuyên môn hoặc trường', 'dv', { required: false, maxlength: 80 }, 'Không bắt buộc'),
    o('Tên đăng nhập', 'dn', { autocomplete: 'username', autocapitalize: 'none', spellcheck: 'false', maxlength: 60 }, 'Email, số điện thoại, hoặc chữ không dấu viết liền'),
    o('Mật khẩu', 'mk', { type: 'password', minlength: 8, autocomplete: 'new-password' }, 'Ít nhất 8 ký tự'),
    o('Mã đăng ký', 'ma', { required: false, inputmode: 'numeric', autocomplete: 'off' }, 'Quản trị của trường có phát mã này thì nhập vào để dùng được ngay. Không có thì để trống và chờ duyệt.')],
  'Đăng ký', async f => {
    const k = await api('/api/gv/dang-ky', { ho_ten: f.ten.value, don_vi: f.dv.value, dang_nhap: f.dn.value, mat_khau: f.mk.value, ma: f.ma.value });
    if (k.trang_thai === 'hoat_dong') return batDau();
    theVao(h('div.xep', h('h1', 'Đã gửi đăng ký'), h('p', 'Quản trị của trường cần duyệt tài khoản này. Duyệt xong là bạn đăng nhập được bằng tên và mật khẩu vừa đặt.'), h('button.nut.lon', { onclick: dangNhap }, 'Về trang đăng nhập')));
  }, h('button.nut.lon', { type: 'button', onclick: dangNhap }, 'Đã có tài khoản, đăng nhập')));
}

// ---------- Khung trang ----------

function khung(muc, ...con) {
  dungLai?.(); dungLai = null;
  const ds = [['', 'Ca thi'], toi.vai !== 'trung_tam' && ['coi-thi', 'Coi thi hộ'], toi.quan_tri && ['tai-khoan', 'Tài khoản' + (toi.cho_duyet ? ` (${toi.cho_duyet} chờ duyệt)` : '')], toi.quan_tri && ['may-chu', 'Máy chủ']].filter(Boolean);
  thay(goc, h('header.dau', h('nav', ds.map(([d, t]) => h('a', { href: '#/' + d, 'aria-current': d === muc && 'page' }, t))), h('div.day', h('button.nut.gon', { onclick: moTaiKhoan }, toi.ten))), h('main.than', con));
}
function moTaiKhoan() {
  const nut = (chu, viec) => h('button.nut', { type: 'button', onclick: ev => { ev.target.closest('dialog').close(); viec(); } }, chu);
  hop({ ten: toi.ten, nut: null, huy: 'Đóng', noiDung: [h('p.mo', `Tên đăng nhập ${toi.ten_dang_nhap}${toi.quan_tri ? ', quyền quản trị' : ''}`), h('div.hang', nut('Đổi mật khẩu', doiMatKhau), nut('Đăng xuất', async () => { await api('/api/dang-xuat', {}); location.hash = ''; batDau(); }))] });
}

// ---------- Danh sách ca thi ----------

const NHOM = [
  ['Đang thi', x => x.ca?.trang_thai === 'dang_thi' || x.ca?.trang_thai === 'ket_thuc'],
  ['Đã mở, chờ bắt đầu', x => x.ca?.trang_thai === 'cho'],
  ['Đang soạn', x => !x.ca && !(x.soan?.da_nhap > 0)],
  ['Đã xong', () => true],
];
function tinhTrang(x) {
  const c = x.ca, s = x.soan;
  if (!c) return toi.vai === 'trung_tam' && s.da_nhap ? `Đã có kết quả ${s.da_nhap}/${s.so_truong} trường` : s.da_nhap ? 'Đã có kết quả' : s.da_tron ? 'Đã trộn đề' : s.so_cau ? `${s.so_cau} câu hỏi` : 'Chưa có câu hỏi';
  return { cho: `${c.da_vao}/${c.so_em} em đã vào`, dang_thi: `${c.da_nop}/${c.da_vao} em đã nộp`, ket_thuc: 'Chờ chấm bài', da_cham: `Đã chấm, ${c.da_vao} em dự thi` }[c.trang_thai];
}

async function trangDanhSach() {
  const l = luot;
  const soan = ['tat_ca', 'trung_tam'].includes(toi.vai);
  let loc = '';
  const ds = h('div'), tim = h('input', { type: 'search', placeholder: 'Tìm theo tên, môn hoặc mã ca', 'aria-label': 'Tìm ca thi', oninput: ev => { loc = ev.target.value.toLowerCase(); ve(); } });
  const thu = h('button.nut', { onclick: ev => lam(ev.target, async () => di('thi/' + (await api('/api/tt/mau', {})).id), 'Đã tạo ca thi thử với 10 câu hỏi và 30 em mẫu') }, 'Tạo ca thi thử');
  khung('', h('div.tieu', h('h1', toi.quan_tri ? 'Mọi ca thi trên máy chủ' : 'Ca thi của bạn'), h('div.hang', tim, soan && thu, soan && h('button.nut.chinh', { onclick: () => suaThongTin(null, id => di('thi/' + id)) }, 'Tạo ca thi'), toi.vai === 'chinh' && h('button.nut.chinh', { onclick: napGoi }, 'Nạp gói đề'))), ds);
  tim.hidden = true;
  let d = null;
  const ve = () => {
    const co = d.filter(x => !loc || `${x.ten} ${x.mon} ${x.chu_ten || ''} ${x.ca?.ma || ''}`.toLowerCase().includes(loc)), con = new Set(co);
    thay(ds, !d.length ? h('section.to.xep.trong', h('h2', 'Chưa có ca thi nào'), h('p', soan ? 'Tạo ca thi, nhập câu hỏi và danh sách học sinh từ Excel, rồi mở ca để lấy mã cho học sinh vào thi. Muốn xem trước cả quy trình thì tạo một ca thi thử.' : 'Nạp gói đề trung tâm gửi (file .goide) để bắt đầu.'))
      : NHOM.map(([ten, la]) => {
        const g = [...con].filter(la); g.forEach(x => con.delete(x));
        return g.length > 0 && h('section.nhom', h('h2', ten), h('div.to.bang-ca', g.map(x => h('a.dong-ca', { href: '#/thi/' + x.id },
          h('span.ten', h('b', x.ten), h('span.mo.nho', [`Môn ${x.mon}`, ngayGio(x.gio_du_kien), `${x.so_em} em`, x.chu_ten].filter(Boolean).join(', '))),
          h('span.tt', tinhTrang(x)), x.ca && x.ca.trang_thai !== 'da_cham' && h('span.ma-nho', x.ca.ma)))));
      }));
  };
  const tai = async () => { d = (await api('/api/gv/viec')).ds; tim.hidden = d.length < 9; ve(); };
  await tai();
  if (l !== luot) return;
  lap(tai, 5000);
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

async function trangThi(id, chon) {
  const l = luot;
  const [k, c] = await Promise.all([api('/api/tt/ky/' + id).catch(e => { if (e.ma === 404) return null; throw e; }), api('/api/ca/' + id).catch(e => { if (e.ma === 404) return null; throw e; })]);
  if (l !== luot) return;
  if (!k && !c) return khung('', h('p.bao.loi', 'Không có ca thi này. Có thể ca thi đã bị xóa.'), h('p', { style: 'margin-top:14px' }, h('a', { href: '#/' }, 'Về danh sách')));
  const moLai = b => { luot++; trangThi(id, b); };
  const tt = c?.thong_tin || k, trungTam = toi.vai === 'trung_tam';
  const buoc = [
    ...(k ? cacBuocSoan(k, { moLai, khoa: !!c, trungTam }) : []),
    ...(!trungTam ? [{ ten: 'Tổ chức thi', xong: ['ket_thuc', 'da_cham'].includes(c?.trang_thai), ve: noi => veToChuc(noi, { id, k, c, moLai, lap, laLuot: () => l === luot }) },
      { ten: 'Kết quả', xong: c?.trang_thai === 'da_cham', ve: noi => veKetQuaCa(noi, { id, k, c, moLai }) }] : []),
  ];
  let i = chon ?? (c ? buoc.findIndex(b => b.ten === (c.trang_thai === 'da_cham' ? 'Kết quả' : 'Tổ chức thi')) : buoc.findIndex(b => !b.xong));
  if (i < 0) i = buoc.length - 1;
  const xoa = () => hop({ ten: 'Xóa ca thi này?', nut: 'Xóa hẳn', noiDung: [h('p.bao.loi', `Đề, đáp án, danh sách học sinh và mọi bài làm của “${tt.ten}” sẽ bị xóa khỏi máy chủ, không lấy lại được.`), h('label.o', 'Gõ XOA để xác nhận', h('input', { name: 'xn', required: true, pattern: 'XOA|xoa|XÓA|xóa', autocomplete: 'off' }))], luu: async () => { if (k) await api('/api/tt/ky/' + id, undefined, 'DELETE'); else await api(`/api/ca/${id}/lenh`, { lenh: 'xoa' }); di(''); } });
  const noi = h('div', { id: 'noi-dung' });
  khung('', h('div.tieu', h('div', h('a', { href: '#/' }, 'Tất cả ca thi'), h('h1', tt.ten), h('p.mo', `Môn ${tt.mon}, ${tt.thoi_luong / 60} phút, ${ngayGio(tt.gio_du_kien)}`)),
    h('div.hang', k && h('button.nut.gon', { onclick: ev => lam(ev.target, async () => di('thi/' + (await api(`/api/tt/ky/${id}/nhan-ban`, {})).id), 'Đã tạo bản sao: giữ câu hỏi, chưa có danh sách học sinh') }, 'Tạo bản sao'), k && !c && h('button.nut.gon', { onclick: () => suaThongTin(k, () => moLai(i)) }, 'Sửa thông tin'), c?.trang_thai !== 'dang_thi' && h('button.nut.gon.nguy', { onclick: xoa }, 'Xóa'))),
  buoc.length > 1 && h('ol.buoc', buoc.map((b, j) => h(b.xong ? 'li.xong' : 'li', { 'aria-current': j === i && 'step' }, h('button', { onclick: () => moLai(j) }, h('span.tron', j + 1), b.ten)))), noi);
  await buoc[i].ve(noi);
}

// ---------- Coi thi hộ ----------

function trangCoiThi() {
  khung('coi-thi', h('section.to', { style: 'max-width:480px' }, bieuMau('Coi thi hộ một phòng', [h('p', 'Giáo viên phụ trách ca thi đưa cho bạn hai mã dưới đây. Bạn theo dõi được phòng đó, cộng giờ và cho học sinh đổi máy.'),
    o('Mã ca thi', 'ca', { inputmode: 'numeric', autocomplete: 'off', maxlength: 7 }, '6 chữ số, giống mã học sinh dùng'), o('Mã phòng', 'phong', { inputmode: 'numeric', autocomplete: 'off', maxlength: 7 }, '6 chữ số')],
  'Vào phòng', async f => { const k = await api('/api/gt/vao', { ma_ca: f.ca.value, ma_phong: f.phong.value }); location.href = den('/giam-thi?ca=' + k.ky); })));
}

// ---------- Chuyển trang ----------

async function veTrang() {
  const l = ++luot; dungLai?.(); dungLai = null;
  const kh = (...a) => { if (l === luot) khung(...a); }, la = (...a) => { if (l === luot) lap(...a); }; // người dùng đã sang trang khác thì thôi
  const [muc, id, b] = location.hash.replace(/^#\/?/, '').split('/');
  try {
    if (toi.vai === 'du_phong') return toi.quan_tri ? await veMayChu(kh, la) : khung('', h('p.bao.canh', 'Đây là máy dự phòng. Giáo viên làm việc trên máy chính của trường.'));
    if (muc === 'thi' && id) await trangThi(id, b ? +b : undefined);
    else if (muc === 'coi-thi') trangCoiThi();
    else if (muc === 'tai-khoan' && toi.quan_tri) await veTaiKhoan(kh, () => api('/api/toi').then(t => { toi = t; veTrang(); }));
    else if (muc === 'may-chu' && toi.quan_tri) await veMayChu(kh, la);
    else await trangDanhSach();
  } catch (e) {
    if (e.ma === 401) return batDau();
    khung(muc === 'thi' ? '' : muc, h('p.bao.loi', e.message), h('p', { style: 'margin-top:14px' }, h('button.nut', { onclick: veTrang }, 'Thử lại')));
  }
}
addEventListener('hashchange', () => { if (toi.dang_nhap) { scrollTo(0, 0); veTrang(); } });

async function batDau() {
  luot++;
  try { toi = await api('/api/toi'); } catch (e) { thay(goc, h('main.giua', h('div.to.xep', h('h1', 'Chưa liên lạc được máy chủ'), h('p', 'Kiểm tra mạng và cửa sổ chương trình trên máy chủ.'), h('button.nut', { onclick: batDau }, 'Thử lại')))); return; }
  if (toi.vai === '') return location.replace(den('/thiet-lap'));
  if (toi.dang_nhap) await veTrang(); else dangNhap();
}
batDau();
