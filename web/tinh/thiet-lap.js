// Trang máy chủ: trang đầu tiên hiện ra khi mở KhaoThi.exe. Địa chỉ cho học sinh luôn nằm trên cùng; lần đầu thì ngay
// bên dưới là chỗ tạo tài khoản quản trị.
import { $, h, thay, api, chep, lam, gioPhut } from './chung.js';
import { dungTiepDuLieuCu } from './du-lieu-cu.js';
const VAI = [
  ['chung', 'Máy của trường hoặc của giáo viên', 'Máy nối vào hệ thống Khảo Thí Số EDU, quản trị hệ thống duyệt qua mạng. Bạn là quản trị của trường trên máy này. Máy cần có Internet lúc đăng ký.'],
  ['nhieu', 'Máy chủ riêng cho nhiều trường, không nối hệ thống', 'Mỗi trường một khu riêng, có quản trị và giáo viên của mình. Bạn là quản trị hệ thống: duyệt trường, ra đề chung, theo dõi tất cả.'],
  ['tat_ca', 'Máy chủ riêng của một trường, không nối hệ thống', 'Giáo viên soạn đề và tổ chức thi ngay trên máy này. Chọn mục này nếu trường tự ra đề, hoặc để dùng thử.'],
  ['chinh', 'Máy chủ của một trường, nhận đề từ trung tâm', 'Đề do trung tâm khảo thí soạn và gửi về dạng gói đã khóa.'],
  ['trung_tam', 'Trung tâm khảo thí', 'Soạn đề, trộn mã đề, gửi gói đề cho các trường và gộp điểm. Không tổ chức thi trên máy này.'],
  ['du_phong', 'Máy dự phòng của trường', 'Luôn giữ bản sao của máy chủ, sẵn sàng thay khi máy chủ hỏng.'],
];
let vai = 'chung', tinh = [], trangTT = '';
const tenVai = () => VAI.find(x => x[0] === vai)[1];

// ---------- Địa chỉ máy chủ ----------

const gon = d => d.replace(/^http:\/\//, '');
const the = h('section.to.xep.the-dia-chi');
let truoc = '';
function veDiaChi(d) {
  const ky = JSON.stringify(d);
  if (ky === truoc) return;
  truoc = ky;
  const mo = $('details', the)?.open, ds = d.dia_chi;
  if (!ds.length) return thay(the, h('h1', 'Máy này chưa nối mạng'), h('p', 'Cắm dây mạng hoặc nối Wi-Fi của trường. Địa chỉ máy chủ sẽ tự hiện ở đây.'));
  thay(the, h('p.dang-chay', 'Máy chủ đang chạy'), h('h1', 'Địa chỉ máy chủ'),
    h('div.dia-chi-to', gon(ds[0])), h('button.nut.chinh.lon', { type: 'button', onclick: () => chep(ds[0]) }, 'Chép địa chỉ'),
    h('p', 'Học sinh mở trình duyệt, gõ địa chỉ này là tới trang vào thi. Máy học sinh không cài gì, chỉ cần dùng chung mạng với máy này.'),
    ds.length > 1 && h('p.nho', 'Máy này nối nhiều mạng. Nếu không vào được thì thử ', ds.slice(1).map((x, i) => [i > 0 && ' hoặc ', h('b', gon(x))]), '.'),
    d.ngoai && h('p.nho', 'Từ ngoài trường: ', h('b', { style: 'overflow-wrap:anywhere' }, d.ngoai)),
    d.dia_chi_gv && d.vai && h('p.nho', 'Giáo viên ngồi máy khác: ', h('b', { style: 'overflow-wrap:anywhere' }, d.dia_chi_gv)),
    d.may_khac ? h('p.bao.duoc', `Máy khác đã vào được, lần gần nhất lúc ${gioPhut(d.may_khac)}.`)
      : h('details', { open: !!mo }, h('summary', 'Chưa có máy nào khác vào thử. Cách kiểm tra'),
        h('ol', h('li', 'Trên một máy học sinh, mở trình duyệt và gõ địa chỉ ở trên. Vào được thì dòng này tự đổi màu xanh.'), h('li', 'Không vào được thì xem hai máy đã chung một mạng chưa.'),
          d.tuong_lua && h('li', 'Vẫn không được thì tường lửa Windows đang chặn: ', h('button.nut.gon', { type: 'button', onclick: ev => lam(ev.target, () => api('/api/may-chu-nay', {}), 'Đã gửi. Thử mở lại trên máy học sinh.') }, 'Cho phép qua tường lửa'), h('span.mo.nho', { style: 'display:block' }, 'Windows sẽ hỏi, bạn chọn “Yes” hoặc “Có”. Chỉ mở cho máy trong mạng nội bộ.')))),
    h('p.mo.nho', 'Giữ cửa sổ đen của chương trình luôn mở. Đóng cửa sổ là tắt máy chủ.'));
}

// ---------- Lần đầu: tài khoản quản trị ----------

const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
const tieuDe = h('h2'), loiDan = h('p.mo'), rieng = h('div.xep'), dangChon = h('b', tenVai());
const o = (ten, n, t = {}, chu) => h('label.o', ten, h('input', { name: n, required: true, ...t }), chu && h('small', chu));
const veChung = () => [
  o('Tên trường', 'ten_truong', { minlength: 3, maxlength: 80, autocomplete: 'organization', placeholder: 'Trường THCS Nguyễn Trãi' }),
  h('div.hai-o', h('label.o', 'Tỉnh, thành phố', h('select', { name: 'tinh' }, h('option', { value: '' }, 'Chọn tỉnh, thành phố'), tinh.map(t => h('option', { value: t }, t)))), o('Xã, phường', 'noi', { required: false, maxlength: 120 })),
  o('Điện thoại hoặc email', 'lien_he', { maxlength: 80 }, 'Quản trị hệ thống gọi để xác minh'),
  o('Họ và tên của bạn', 'ho_ten', { maxlength: 60, autocomplete: 'name' }),
  o('Tên đăng nhập', 'dang_nhap', { maxlength: 60, autocomplete: 'username', autocapitalize: 'none', spellcheck: 'false' }, 'Email, số điện thoại, hoặc chữ không dấu viết liền'),
  h('div.hai-o', o('Mật khẩu', 'mat_khau', { type: 'password', minlength: 8, autocomplete: 'new-password' }, 'Ít nhất 8 ký tự'), o('Gõ lại mật khẩu', 'lai', { type: 'password', autocomplete: 'new-password' })),
  h('p.mo.nho', 'Quản trị hệ thống xem được tên trường, tài khoản giáo viên, tình trạng ca thi, điểm trung bình, và thêm, khóa, đặt lại mật khẩu được. Tên học sinh, bài làm, điểm từng em không gửi lên mạng; quản trị hệ thống chỉ xem được khi vào máy này.'),
  trangTT && h('details', h('summary', 'Địa chỉ trang quản trị'), o('Địa chỉ', 'dia_chi', { required: false, autocapitalize: 'none', spellcheck: 'false', placeholder: trangTT }, 'Để trống nếu dùng trang chung của Khảo Thí Số EDU'))];
function veRieng() {
  thay(tieuDe, vai === 'chung' ? 'Đăng ký máy này' : vai === 'du_phong' ? 'Ghép máy dự phòng' : 'Tạo tài khoản quản trị');
  thay(loiDan, vai === 'chung' ? 'Chỉ làm một lần. Gửi xong, chờ quản trị hệ thống duyệt là dùng được.' : vai === 'du_phong' ? '' : 'Chỉ làm một lần. Tài khoản này dùng để duyệt giáo viên và tổ chức thi.');
  thay(rieng, vai === 'chung' ? veChung() : vai === 'du_phong'
    ? [h('p', 'Trên máy chính, mở trang Máy chủ và bấm “Tạo mã ghép”, rồi nhập vào đây.'), h('label.o', 'Địa chỉ máy chính', h('input', { name: 'dia_chi', required: true, autocomplete: 'off', placeholder: '192.168.1.10' })), h('label.o', 'Mã ghép', h('input', { name: 'ma_ghep', required: true, inputmode: 'numeric', autocomplete: 'off' }), h('small', '12 chữ số, dùng được trong 10 phút'))]
    : [h('label.o', 'Họ và tên người quản trị', h('input', { name: 'ho_ten', required: true, maxlength: 60, autocomplete: 'name' })), h('label.o', 'Tên đăng nhập', h('input', { name: 'dang_nhap', required: true, maxlength: 60, autocomplete: 'username', autocapitalize: 'none', spellcheck: 'false' }), h('small', 'Email, số điện thoại, hoặc chữ không dấu viết liền')), h('label.o', 'Mật khẩu', h('input', { name: 'mat_khau', type: 'password', required: true, minlength: 8, autocomplete: 'new-password' }), h('small', 'Ít nhất 8 ký tự. Ghi lại và cất kỹ: quên thì không lấy lại được.')), h('label.o', 'Gõ lại mật khẩu', h('input', { name: 'lai', type: 'password', required: true, autocomplete: 'new-password' })), vai !== 'trung_tam' && h('label.o', vai === 'nhieu' ? 'Tên hệ thống (không bắt buộc)' : 'Tên trường (không bắt buộc)', h('input', { name: 'ten_truong', maxlength: 80, autocomplete: 'organization' }), h('small', 'Hiện ở web học sinh và web giáo viên. Đặt sau ở mục Máy chủ cũng được.'))]);
}

function bieuMau(chan) {
  const nut = () => vai === 'chung' ? 'Gửi yêu cầu kết nối' : vai === 'du_phong' ? 'Ghép với máy chính' : 'Bắt đầu dùng', n = h('button.nut.chinh.lon', nut());
  const chon = v => { const cu = Object.fromEntries(new FormData(f)); vai = v; dangChon.textContent = tenVai(); n.textContent = nut(); veRieng(); for (const i of rieng.querySelectorAll('input, select')) i.value = cu[i.name] || ''; };
  const f = h('form.to.xep', { onsubmit: async ev => {
    ev.preventDefault(); loi.hidden = true;
    const v = Object.fromEntries(new FormData(f));
    if (vai !== 'du_phong' && v.mat_khau !== v.lai) { loi.textContent = 'Hai lần gõ mật khẩu chưa giống nhau.'; loi.hidden = false; return; }
    n.disabled = true; n.textContent = vai === 'chung' ? 'Đang gửi…' : 'Đang thiết lập…';
    try { location.replace((await api(vai === 'chung' ? '/api/thiet-lap/chung' : '/api/thiet-lap', { ...v, vai: vai === 'nhieu' ? 'tat_ca' : vai, nhieu_truong: vai === 'nhieu' })).trang); }
    catch (e) { loi.textContent = e.message; loi.hidden = false; n.disabled = false; n.textContent = nut(); }
  } }, tieuDe, loiDan, rieng,
    h('details', h('summary', 'Kiểu máy: ', dangChon), h('div', { role: 'radiogroup', 'aria-label': 'Vai trò của máy' }, VAI.map(([v, ten, y]) => h('label.kieu-may', h('input', { type: 'radio', name: 'vai', value: v, checked: v === vai, onchange: () => chon(v) }), h('span', h('b', ten), h('span.mo', y)))))),
    loi, n, chan);
  veRieng();
  return f;
}

const daXong = d => h('section.to.xep', h('h2', d.ten || 'Tổ chức thi'), h('div.hai-nut', h('a.nut.chinh.lon', { href: '/giao-vien' }, 'Đăng nhập giáo viên'), h('a.nut.lon', { href: '/hoc-sinh', target: '_blank' }, 'Xem trang học sinh')));

// ---------- Khởi động ----------

const layMay = () => api('/api/may-chu-nay');
const goc = $('#goc');
try {
  const d = await layMay();
  if (d.vai && location.pathname === '/thiet-lap') location.replace('/giao-vien');
  else {
    veDiaChi(d);
    if (!d.vai) { tinh = (await api('/api/truong-mo').catch(() => ({}))).cac_tinh || []; trangTT = d.trung_tam || ''; }
    const cu = !d.vai && dungTiepDuLieuCu(hien => { mau.hidden = !hien; }), mau = d.vai ? daXong(d) : bieuMau(cu.chan);
    thay(goc, h('main.trang-may-chu', the, cu ? h('div.cot-mc', cu.khung, mau) : mau));
    document.title = d.vai ? 'Máy chủ thi' : 'Thiết lập lần đầu';
    const lap = async () => { try { veDiaChi(await layMay()); } catch { thay(the, h('p.bao.loi', 'Chương trình đã tắt. Mở lại KhaoThi.exe.')); truoc = ''; } setTimeout(lap, 4000); };
    setTimeout(lap, 4000);
  }
} catch (e) {
  thay(goc, h('main.giua', h('div.to.xep', h('h1', 'Trang này nằm trên máy chủ'), h('p', e.message), h('a.nut', { href: '/giao-vien' }, 'Đăng nhập giáo viên'))));
}
