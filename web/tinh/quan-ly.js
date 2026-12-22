// Phần của quản trị: tài khoản giáo viên và máy chủ.
import { h, thay, api, mach, lam, hop, gioGiay, ngay, WEB } from './chung.js';

export function doiMatKhau() {
  hop({ ten: 'Đổi mật khẩu', nut: 'Đổi mật khẩu', noiDung: [h('label.o', 'Mật khẩu hiện tại', h('input', { name: 'cu', type: 'password', required: true, autocomplete: 'current-password' })), h('label.o', 'Mật khẩu mới', h('input', { name: 'moi', type: 'password', required: true, minlength: 8, autocomplete: 'new-password' }), h('small', 'Ít nhất 8 ký tự. Các máy khác đang đăng nhập tài khoản này sẽ phải đăng nhập lại.'))], luu: async f => { await api('/api/gv/doi-mat-khau', { cu: f.cu.value, moi: f.moi.value }); mach('Đã đổi mật khẩu'); } });
}

export async function veTaiKhoan(khung, taiLai) {
  const k = await api('/api/gv/tai-khoan'), toi = await api('/api/toi');
  const lenh = (id, l, xong) => api('/api/gv/tai-khoan', { id, lenh: l }).then(r => { if (xong) mach(xong); return r; });
  const cho = k.ds.filter(t => t.trang_thai === 'cho_duyet'), ds = k.ds.filter(t => t.trang_thai !== 'cho_duyet').sort((a, b) => a.ten.localeCompare(b.ten, 'vi'));
  const moTa = t => h('div', h('b', t.ten), h('div.mo.nho', [t.dang_nhap, t.don_vi].filter(Boolean).join(', ')));
  const sua = t => {
    const nut = (chu, l, xong, kieu = '') => h('button.nut' + kieu, { type: 'button', onclick: ev => { const d = ev.target.closest('dialog'); lam(ev.target, async () => { const r = await lenh(t.id, l, xong); d.close(); if (l === 'dat_lai') await hop({ ten: 'Mật khẩu mới', nut: null, huy: 'Đóng', noiDung: [h('p', `Đưa mật khẩu này cho ${t.ten}. Nhắc đổi ngay sau khi đăng nhập.`), h('div.the-ma', h('b', r.mat_khau))] }); taiLai(); }); } }, chu);
    hop({ ten: t.ten, nut: null, huy: 'Đóng', noiDung: [h('p.mo', `${t.dang_nhap}. Đăng ký ngày ${ngay(t.tao_luc)}.`), t.id === toi.id ? h('p', 'Đây là tài khoản của bạn.') : h('div.hang',
      nut('Đặt lại mật khẩu', 'dat_lai'), t.vai === 'quan_tri' ? nut('Thôi quyền quản trị', 'thoi_quan_tri', 'Đã đổi quyền') : nut('Cho quyền quản trị', 'len_quan_tri', 'Đã đổi quyền'), t.trang_thai === 'khoa' ? nut('Mở khóa', 'mo', 'Đã mở khóa') : nut('Khóa tài khoản', 'khoa', 'Đã khóa tài khoản', '.nguy'))] });
  };
  khung('tai-khoan', h('div.cot', h('div',
    cho.length > 0 && h('section.to', h('h2', `${cho.length} giáo viên chờ duyệt`), h('p.mo', { style: 'margin:4px 0 6px' }, 'Chỉ duyệt người bạn biết là giáo viên: tài khoản này tạo và điều khiển được ca thi.'), cho.map(t => h('div.ky', moTa(t), h('button.nut.gon.chinh', { onclick: ev => lam(ev.target, async () => { await lenh(t.id, 'duyet', 'Đã duyệt ' + t.ten); taiLai(); }) }, 'Duyệt'), h('button.nut.gon', { onclick: ev => lam(ev.target, async () => { await lenh(t.id, 'tu_choi', 'Đã từ chối'); taiLai(); }) }, 'Từ chối')))),
    h('section.to', h('h2', `${ds.length} tài khoản`), ds.map(t => h('div.ky', moTa(t), h('span', t.trang_thai === 'khoa' ? 'Đã khóa' : t.vai === 'quan_tri' ? 'Quản trị' : 'Giáo viên'), h('button.nut.gon', { onclick: () => sua(t) }, 'Sửa'))))),
  h('div', h('section.to.xep', h('h2', 'Mã đăng ký'), k.ma_dang_ky ? [h('p', 'Giáo viên nhập mã này khi đăng ký thì dùng được ngay, bạn không phải duyệt từng người.'), h('div.the-ma', h('b', k.ma_dang_ky.slice(0, 4) + ' ' + k.ma_dang_ky.slice(4))), h('p.mo', 'Chỉ gửi trong nhóm giáo viên. Lộ ra ngoài thì đổi mã.')] : h('p', 'Trường đông giáo viên thì tạo một mã, gửi vào nhóm giáo viên. Ai đăng ký kèm mã sẽ dùng được ngay, không phải chờ duyệt.'),
    h('div.hang', h('button.nut.gon', { onclick: ev => lam(ev.target, async () => { await lenh('', 'ma_dang_ky'); taiLai(); }) }, k.ma_dang_ky ? 'Đổi mã' : 'Tạo mã đăng ký'), k.ma_dang_ky && h('button.nut.gon', { onclick: ev => lam(ev.target, async () => { await lenh('', 'bo_ma_dang_ky'); taiLai(); }) }, 'Bỏ mã'))))));
}

export async function veMayChu(khung, lap) {
  let d = await api('/api/qt/may-chu'), chuKy = '';
  const noi = h('div');
  const lenh = (l, xong, them = {}) => api('/api/qt/lenh', { lenh: l, ...them }).then(async r => { if (xong) mach(xong); chuKy = ''; await tai(); return r; });
  const tai = async () => { d = await api('/api/qt/may-chu'); ve(); };
  const ve = () => {
    const k = JSON.stringify([d.vai, d.dia_chi, d.cho_http, d.so_phien, d.so_ca, d.trang_chu, d.du_phong && [d.du_phong.con_thieu > 0, d.du_phong.thay_truoc > 10, d.du_phong.url], d.dong_bo && [d.dong_bo.loi, d.dong_bo.ca]]);
    if (k === chuKy || document.querySelector('dialog[open]')) return;
    chuKy = k;
    thay(noi, d.vai === 'du_phong' ? h('div.cot', h('div', veDuPhong()), h('div', veDiaChi())) : h('div.cot', h('div', veTai(), veTrangChu(), veMayDuPhong()), h('div', veDiaChi())));
  };

  function veTai() {
    return h('section.to.xep', h('h2', 'Đang phục vụ'), h('p.dem-lon', h('b', d.so_phien), ' em trong ', h('b', d.so_ca), ' ca thi'),
      h('p.mo', d.vai === 'trung_tam' ? 'Máy này chỉ soạn đề.' : `Mỗi máy học sinh báo có mặt ${Math.round(d.nhip_ms / 1000)} giây một lần; câu vừa làm được gửi sau khoảng 3 giây. Khi đông em, máy chủ tự giãn nhịp báo có mặt để không bị nghẽn.`));
  }
  function veTrangChu() {
    if (d.vai === 'trung_tam') return null;
    const t = d.trang_chu;
    const sua = () => hop({ ten: 'Trang chủ', nut: 'Lưu', noiDung: [
      h('label.o', 'Tên trường', h('input', { name: 'ten_truong', maxlength: 80, value: t.ten_truong })),
      h('label.o', 'Thông báo', h('textarea', { name: 'thong_bao', rows: 5, maxlength: 1000, value: t.thong_bao }), h('small', 'Lịch thi, những thứ cần mang theo. Học sinh và giáo viên đều thấy. Để trống thì không hiện.')),
      h('label.o', 'Hỗ trợ', h('input', { name: 'ho_tro', maxlength: 100, value: t.ho_tro }), h('small', 'Người cần gọi khi gặp trục trặc, ví dụ: thầy Nam, phòng máy 1, 0900 000 000'))],
      luu: async f => { await api('/api/qt/lenh', { lenh: 'trang_chu', ten_truong: f.ten_truong.value, thong_bao: f.thong_bao.value, ho_tro: f.ho_tro.value }); mach('Đã lưu trang chủ'); setTimeout(tai, 50); } });
    return h('section.to.xep', h('h2', 'Trang chủ'), h('dl.cap', h('dt', 'Tên trường'), h('dd', t.ten_truong || 'Chưa đặt'), h('dt', 'Thông báo'), h('dd', { style: 'white-space:pre-line;overflow-wrap:anywhere' }, t.thong_bao || 'Không có'), h('dt', 'Hỗ trợ'), h('dd', t.ho_tro || 'Chưa đặt')),
      h('div.hang', h('button.nut', { onclick: sua }, 'Sửa trang chủ'), !WEB && h('a.nut', { href: '/', target: '_blank' }, 'Xem trang chủ')));
  }
  function veDuPhong() {
    const b = d.dong_bo;
    return h('section.to.xep', h('h2', 'Máy dự phòng'),
      !b.loi ? h('p.bao.duoc', `Đang chép liên tục từ máy chính ${b.url || ''}. Giữ ${Object.keys(b.ca || {}).length} ca thi.`) : h('p.bao.canh', `${b.loi}${b.luc ? ` Lần chép gần nhất lúc ${gioGiay(b.luc)}.` : ''}`),
      h('p', 'Máy này chưa nhận bài của học sinh. Khi máy chính hỏng, tắt hẳn máy chính rồi bấm “Tiếp quản”. Máy học sinh sẽ tự chuyển sang đây và gửi lại toàn bộ bài.'),
      h('div', h('button.nut.chinh', { onclick: () => hop({ ten: 'Tiếp quản máy chính?', nut: 'Tiếp quản', noiDung: [h('p', 'Máy chính phải được tắt hẳn (rút điện nếu cần) trước khi bấm. Nếu máy chính còn chạy, chương trình sẽ từ chối.'), h('p', 'Sau đó máy này thành máy chính. Tài khoản, mã ca thi và mã phòng giữ nguyên.')], luu: async () => { await api('/api/qt/lenh', { lenh: 'tiep_quan' }); mach('Đã tiếp quản. Máy này là máy chính.'); setTimeout(() => location.reload(), 800); } }) }, 'Tiếp quản')));
  }
  function veDiaChi() {
    if (WEB) return h('section.to.xep', h('h2', 'Bản chạy trên web'), h('p', 'Máy chủ, giáo viên và học sinh đều nằm trong trình duyệt này. Chuyển máy bằng các thẻ ở đầu trang.'), h('p.bao.canh', 'Máy tính khác không vào chung được. Thi thật thì cài KhaoThi.exe lên máy chủ của trường.'));
    if (d.vai === 'trung_tam') return null;
    return h('section.to.xep', h('h2', 'Địa chỉ'), d.dia_chi.length ? h('div', h('div.dia-chi', d.dia_chi[0]), d.dia_chi.slice(1).map(x => h('div.mo', 'hoặc ', x))) : h('p.bao.loi', 'Máy này chưa nối mạng nội bộ, nên máy khác chưa vào được.'), h('p.nho.mo', 'Học sinh và giáo viên cùng dùng địa chỉ này.'),
      d.cho_http ? h('p.bao.canh', 'Đang cho vào bằng http, dữ liệu và mật khẩu đi trong mạng không được mã hóa. Chỉ dùng để thi thử.') : h('p.nho', 'Mỗi máy cài một lần trước ngày thi: mở ', h('b', d.dia_chi_cai || ''), ' rồi làm theo hướng dẫn, hoặc chép ', h('a', { href: '/cai-dat/cai-may-thi.bat' }, 'file cài đặt'), ' vào USB.'),
      d.vai !== 'du_phong' && h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: d.cho_http, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => { const bat = ev.target.checked; lam(ev.target, () => lenh('cho_http', 'Đã lưu', { bat })); } }), h('span', 'Cho thi thử bằng http', h('span.mo.nho', { style: 'display:block' }, 'Máy khác vào được ngay, không cần cài đặt trước. Tắt khi thi thật.'))));
  }
  function veMayDuPhong() {
    if (WEB || d.vai === 'trung_tam') return null;
    const b = d.du_phong;
    const ghep = async ev => { const k = await lam(ev.target, () => lenh('tao_ma_ghep')); if (k) hop({ ten: 'Ghép máy dự phòng', nut: null, huy: 'Đóng', noiDung: [h('p', 'Trên máy dự phòng, mở chương trình, chọn “Máy dự phòng của trường” rồi nhập:'), h('div.the-ma', h('span.mo', 'Địa chỉ máy chính'), h('b', { style: 'letter-spacing:0' }, (d.dia_chi[0] || '').replace(/^https?:\/\//, '') || 'chưa có mạng')), h('div.the-ma', h('span.mo', 'Mã ghép'), h('b', k.ma)), h('p.mo', `Mã dùng một lần, hết hạn sau ${k.phut} phút.`)] }); };
    return h('section.to.xep', h('h2', 'Máy dự phòng'), !b ? [h('p.bao.canh', 'Chưa có máy dự phòng. Nếu máy chủ hỏng giữa giờ, bài chỉ còn trên máy học sinh.'), h('div', h('button.nut', { onclick: ghep }, 'Tạo mã ghép'))]
      : [!b.da_thay || b.thay_truoc > 10 ? h('p.bao.loi', 'Máy dự phòng không liên lạc. Kiểm tra máy đó còn bật và còn mạng không.') : b.con_thieu > 0 ? h('p.bao', 'Máy dự phòng đang chép nốt phần mới.') : h('p.bao.duoc', 'Máy dự phòng đã chép đủ.'), h('div.mo.nho', b.url), h('div.hang', h('button.nut.gon', { onclick: ghep }, 'Ghép máy khác'), h('button.nut.gon', { onclick: () => hop({ ten: 'Bỏ máy dự phòng?', nut: 'Bỏ', noiDung: [h('p', 'Máy đó sẽ ngừng nhận bản sao.')], luu: () => lenh('bo_du_phong', 'Đã bỏ máy dự phòng') }) }, 'Bỏ'))]);
  }

  khung('may-chu', noi);
  ve();
  lap(tai, 3000);
}
