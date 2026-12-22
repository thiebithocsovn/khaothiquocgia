// Phần của quản trị: tài khoản giáo viên và máy chủ.
import { h, thay, api, mach, lam, hop, gioGiay, ngay, chep, WEB } from './chung.js';
import { VAI } from './he-thong.js';

export function doiMatKhau() {
  hop({ ten: 'Đổi mật khẩu', nut: 'Đổi mật khẩu', noiDung: [h('label.o', 'Mật khẩu hiện tại', h('input', { name: 'cu', type: 'password', required: true, autocomplete: 'current-password' })), h('label.o', 'Mật khẩu mới', h('input', { name: 'moi', type: 'password', required: true, minlength: 8, autocomplete: 'new-password' }), h('small', 'Ít nhất 8 ký tự. Các máy khác đang đăng nhập tài khoản này sẽ phải đăng nhập lại.'))], luu: async f => { await api('/api/gv/doi-mat-khau', { cu: f.cu.value, moi: f.moi.value }); mach('Đã đổi mật khẩu'); } });
}

export async function veTaiKhoan(khung, taiLai, toi, truong = '') {
  const [k, tr] = await Promise.all([api('/api/gv/tai-khoan' + (truong ? '?truong=' + truong : '')), toi.quan_tri && toi.nhieu_truong ? api('/api/qt/truong') : { ds: [] }]);
  const lenh = (id, l, xong, them = {}) => api('/api/gv/tai-khoan', { id, lenh: l, ...them }).then(r => { if (xong) mach(xong); return r; });
  const cho = k.ds.filter(t => t.trang_thai === 'cho_duyet'), ds = k.ds.filter(t => t.trang_thai !== 'cho_duyet').sort((a, b) => a.ten.localeCompare(b.ten, 'vi')), t0 = k.truong;
  const moTa = t => h('div', h('b', t.ten), h('div.mo.nho', [t.dang_nhap, t.don_vi, tr.ds.length && !truong && t.ten_truong].filter(Boolean).join(', ')));
  const quyen = t => t.trang_thai === 'khoa' ? 'Đã khóa' : VAI[t.vai] + (t.vai === 'giao_vien' && t.tu_mo_ca && t0?.duyet_ca ? ', tự mở ca' : '');
  const sua = t => {
    const nut = (chu, l, xong, kieu = '', them) => h('button.nut' + kieu, { type: 'button', onclick: ev => { const d = ev.target.closest('dialog'); lam(ev.target, async () => { const r = await lenh(t.id, l, xong, them); d.close(); if (l === 'dat_lai') await hop({ ten: 'Mật khẩu mới', nut: null, huy: 'Đóng', noiDung: [h('p', `Đưa mật khẩu này cho ${t.ten}. Nhắc đổi ngay sau khi đăng nhập.`), h('div.the-ma', h('b', r.mat_khau))] }); taiLai(); }); } }, chu);
    const doiVai = (v, chu) => t.vai !== v && nut(chu, 'vai', 'Đã đổi quyền', '', { vai_moi: v });
    hop({ ten: t.ten, nut: null, huy: 'Đóng', noiDung: [h('p.mo', `${t.dang_nhap}. ${VAI[t.vai]}. Đăng ký ngày ${ngay(t.tao_luc)}.`), t.id === toi.id ? h('p', 'Đây là tài khoản của bạn.') : t.vai === 'quan_tri' && !toi.quan_tri ? h('p', 'Tài khoản quản trị hệ thống, bạn không đổi được.') : h('div.cot-nut',
      t.vai === 'giao_vien' && t.trang_thai !== 'khoa' && nut(t.tu_mo_ca ? 'Phải xin duyệt từng ca thi' : 'Cho tự mở ca thi, không cần duyệt', 'tu_mo_ca', 'Đã đổi quyền', '', { bat: !t.tu_mo_ca }),
      t.trang_thai !== 'khoa' && [t.truong && doiVai('qt_truong', 'Cho làm quản trị trường'), t.truong && doiVai('giao_vien', 'Chuyển về giáo viên'), toi.quan_tri && doiVai('quan_tri', 'Cho làm quản trị hệ thống')],
      nut('Đặt lại mật khẩu', 'dat_lai'), t.trang_thai === 'khoa' ? nut('Mở khóa', 'mo', 'Đã mở khóa') : nut('Khóa tài khoản', 'khoa', 'Đã khóa tài khoản', '.nguy'))] });
  };
  const bang = h('div'), tim = h('input', { type: 'search', placeholder: 'Tìm giáo viên', 'aria-label': 'Tìm giáo viên', hidden: ds.length < 9, oninput: () => ve() });
  const ve = () => { const l = tim.value.toLowerCase(); thay(bang, ds.filter(t => !l || `${t.ten} ${t.dang_nhap} ${t.ten_truong || ''}`.toLowerCase().includes(l)).slice(0, 300).map(t => h('div.ky', moTa(t), h('span', quyen(t)), h('button.nut.gon', { onclick: () => sua(t) }, 'Sửa')))); };
  ve();
  khung('tai-khoan', h('div.tieu', h('h1', truong && t0 ? `Giáo viên ${t0.ten}` : 'Giáo viên'), h('div.hang', tim, tr.ds.length > 0 && h('select.chon-lop', { 'aria-label': 'Chọn trường', onchange: ev => { location.hash = '#/tai-khoan' + (ev.target.value ? '/' + ev.target.value : ''); } }, h('option', { value: '' }, 'Mọi trường'), tr.ds.filter(t => t.trang_thai !== 'cho_duyet').map(t => h('option', { value: t.id, selected: t.id === truong }, t.ten))))),
    h('div.cot', h('div',
      cho.length > 0 && h('section.to', h('h2', `${cho.length} giáo viên chờ duyệt`), h('p.mo', { style: 'margin:4px 0 6px' }, 'Chỉ duyệt người bạn biết là giáo viên: tài khoản này tạo và điều khiển được ca thi.'), cho.map(t => h('div.ky', moTa(t), h('button.nut.gon.chinh', { onclick: ev => lam(ev.target, async () => { await lenh(t.id, 'duyet', 'Đã duyệt ' + t.ten); taiLai(); }) }, 'Duyệt'), h('button.nut.gon', { onclick: ev => lam(ev.target, async () => { await lenh(t.id, 'tu_choi', 'Đã từ chối'); taiLai(); }) }, 'Từ chối')))),
      h('section.to', h('h2', `${ds.length} tài khoản`), bang)),
    h('div', !t0 ? h('section.to.xep', h('h2', 'Mã đăng ký và cách duyệt'), h('p', 'Mỗi trường có mã đăng ký và cách duyệt ca thi riêng. Chọn một trường ở trên để xem và đổi.')) : [
      h('section.to.xep', h('h2', 'Mã đăng ký'), t0.ma_dang_ky ? [h('p', 'Giáo viên nhập mã này khi đăng ký thì dùng được ngay, bạn không phải duyệt từng người.'), h('div.the-ma', h('b', t0.ma_dang_ky.slice(0, 4) + ' ' + t0.ma_dang_ky.slice(4))), h('p.mo', 'Chỉ gửi trong nhóm giáo viên. Lộ ra ngoài thì đổi mã.')] : h('p', 'Trường đông giáo viên thì tạo một mã, gửi vào nhóm giáo viên. Ai đăng ký kèm mã sẽ dùng được ngay, không phải chờ duyệt.'),
        h('div.hang', h('button.nut.gon', { onclick: ev => lam(ev.target, async () => { await lenh('', 'ma_dang_ky', '', { truong: t0.id }); taiLai(); }) }, t0.ma_dang_ky ? 'Đổi mã' : 'Tạo mã đăng ký'), t0.ma_dang_ky && h('button.nut.gon', { onclick: ev => lam(ev.target, async () => { await lenh('', 'bo_ma_dang_ky', '', { truong: t0.id }); taiLai(); }) }, 'Bỏ mã'))),
      h('section.to.xep', h('h2', 'Quyền mở ca thi'), h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: !!t0.duyet_ca, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => { const bat = ev.target.checked; lam(ev.target, async () => { await api('/api/qt/truong', { id: t0.id, lenh: 'duyet_ca', bat }); taiLai(); }, 'Đã lưu'); } }), h('span', 'Giáo viên phải xin duyệt từng ca thi', h('span.mo.nho', { style: 'display:block' }, 'Quản trị trường xem đề và danh sách rồi mới cho mở. Người nào tin cậy thì bấm “Sửa” ở tên người đó và cho tự mở.'))))])));
}

export async function veMayChu(khung, lap) {
  let d = await api('/api/qt/may-chu'), chuKy = '';
  const noi = h('div');
  const lenh = (l, xong, them = {}) => api('/api/qt/lenh', { lenh: l, ...them }).then(async r => { if (xong) mach(xong); chuKy = ''; await tai(); return r; });
  const tai = async () => { d = await api('/api/qt/may-chu'); ve(); };
  const ve = () => {
    const k = JSON.stringify([d.vai, d.dia_chi, d.cho_http, d.chi_https, d.nhieu_truong, d.internet, d.so_phien, d.so_ca, d.trang_chu, d.du_phong && [d.du_phong.con_thieu > 0, d.du_phong.thay_truoc > 10, d.du_phong.url], d.dong_bo && [d.dong_bo.loi, d.dong_bo.ca]]);
    if (k === chuKy || document.querySelector('dialog[open]')) return;
    chuKy = k;
    thay(noi, d.vai === 'du_phong' ? h('div.cot', h('div', veDuPhong()), h('div', veDiaChi())) : h('div.cot', h('div', veTai(), veInternet(), veTrangChu(), veMayDuPhong()), h('div', veDiaChi(), veNhieuTruong())));
  };

  function veTai() {
    return h('section.to.xep', h('h2', 'Đang phục vụ'), h('p.dem-lon', h('b', d.so_phien), ' em trong ', h('b', d.so_ca), ' ca thi'),
      h('p.mo', d.vai === 'trung_tam' ? 'Máy này chỉ soạn đề.' : `Mỗi máy học sinh báo có mặt ${Math.round(d.nhip_ms / 1000)} giây một lần; câu vừa làm được gửi sau khoảng 3 giây. Khi đông em, máy chủ tự giãn nhịp báo có mặt để không bị nghẽn.`));
  }
  function veTrangChu() {
    if (d.vai === 'trung_tam') return null;
    const t = d.trang_chu;
    const sua = () => hop({ ten: 'Trang chủ', nut: 'Lưu', noiDung: [
      h('label.o', d.nhieu_truong ? 'Tên hệ thống' : 'Tên trường', h('input', { name: 'ten_truong', maxlength: 80, value: t.ten_truong })),
      h('label.o', 'Thông báo', h('textarea', { name: 'thong_bao', rows: 5, maxlength: 1000, value: t.thong_bao }), h('small', 'Lịch thi, những thứ cần mang theo. Học sinh và giáo viên đều thấy. Để trống thì không hiện.')),
      h('label.o', 'Hỗ trợ', h('input', { name: 'ho_tro', maxlength: 100, value: t.ho_tro }), h('small', 'Người cần gọi khi gặp trục trặc, ví dụ: thầy Nam, phòng máy 1, 0900 000 000'))],
      luu: async f => { await api('/api/qt/lenh', { lenh: 'trang_chu', ten_truong: f.ten_truong.value, thong_bao: f.thong_bao.value, ho_tro: f.ho_tro.value }); mach('Đã lưu trang chủ'); setTimeout(tai, 50); } });
    return h('section.to.xep', h('h2', 'Trang chủ'), h('dl.cap', h('dt', d.nhieu_truong ? 'Tên hệ thống' : 'Tên trường'), h('dd', t.ten_truong || 'Chưa đặt'), h('dt', 'Thông báo'), h('dd', { style: 'white-space:pre-line;overflow-wrap:anywhere' }, t.thong_bao || 'Không có'), h('dt', 'Hỗ trợ'), h('dd', t.ho_tro || 'Chưa đặt')),
      h('div.hang', h('button.nut', { onclick: sua }, 'Sửa trang chủ'), !WEB && h('a.nut', { href: '/', target: '_blank' }, 'Xem trang chủ')));
  }
  function veDuPhong() {
    const b = d.dong_bo;
    return h('section.to.xep', h('h2', 'Máy dự phòng'),
      !b.loi ? h('p.bao.duoc', `Đang chép liên tục từ máy chính ${b.url || ''}. Giữ ${Object.keys(b.ca || {}).length} ca thi.`) : h('p.bao.canh', `${b.loi}${b.luc ? ` Lần chép gần nhất lúc ${gioGiay(b.luc)}.` : ''}`),
      h('p', 'Máy này chưa nhận bài của học sinh. Khi máy chính hỏng, tắt hẳn máy chính rồi bấm “Tiếp quản”. Máy học sinh sẽ tự chuyển sang đây và gửi lại toàn bộ bài.'),
      h('div', h('button.nut.chinh', { onclick: () => hop({ ten: 'Tiếp quản máy chính?', nut: 'Tiếp quản', noiDung: [h('p', 'Máy chính phải được tắt hẳn (rút điện nếu cần) trước khi bấm. Nếu máy chính còn chạy, chương trình sẽ từ chối.'), h('p', 'Sau đó máy này thành máy chính. Tài khoản, mã ca thi và mã phòng giữ nguyên.')], luu: async () => { await api('/api/qt/lenh', { lenh: 'tiep_quan' }); mach('Đã tiếp quản. Máy này là máy chính.'); setTimeout(() => location.reload(), 800); } }) }, 'Tiếp quản')));
  }
  const o1 = (bat, chu, y, viec) => h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: bat, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => { const b = ev.target.checked; lam(ev.target, () => viec(b)); } }), h('span', chu, h('span.mo.nho', { style: 'display:block' }, y)));
  function veDiaChi() {
    if (WEB) return h('section.to.xep', h('h2', 'Bản chạy trên web'), h('p', 'Máy chủ, giáo viên và học sinh đều nằm trong trình duyệt này. Chuyển máy bằng các thẻ ở đầu trang.'), h('p.bao.canh', 'Máy tính khác không vào chung được. Thi thật thì một máy của trường phải chạy KhaoThi.exe.'));
    if (d.vai === 'trung_tam') return null;
    return h('section.to.xep', h('h2', 'Địa chỉ trong trường'), d.dia_chi.length ? h('div', h('div.dia-chi', d.dia_chi[0].replace(/^http:\/\//, '')), d.dia_chi.slice(1).map(x => h('div.mo', 'hoặc ', x.replace(/^http:\/\//, '')))) : h('p.bao.loi', 'Máy này chưa nối mạng nội bộ, nên máy khác chưa vào được.'),
      h('p.nho', d.chi_https ? 'Mỗi máy học sinh phải cài chứng chỉ một lần: mở ' : 'Học sinh gõ địa chỉ này vào trình duyệt là vào thi được, không cài gì.', d.chi_https && [h('b', d.dia_chi_cai || ''), ' rồi làm theo hướng dẫn, hoặc chép ', h('a', { href: '/cai-dat/cai-may-thi.bat' }, 'file cài đặt'), ' vào USB.']),
      d.dia_chi_gv && h('p.nho', 'Giáo viên làm việc ở máy khác thì mở ', h('b', { style: 'overflow-wrap:anywhere' }, d.dia_chi_gv), '. Lần đầu trình duyệt cảnh báo vì chứng chỉ do máy này tự cấp: tải ', h('a', { href: '/cai-dat/cai-may-thi.bat' }, 'file cài đặt'), ' chạy một lần trên máy giáo viên là hết.'),
      d.cho_http && h('p.bao.canh', 'Đang cho giáo viên vào bằng http: mật khẩu và đề đi trong mạng không được mã hóa. Chỉ dùng để thử.'),
      d.vai !== 'du_phong' && [o1(d.chi_https, 'Bắt máy học sinh cài chứng chỉ', 'Bài làm đi trong mạng nội bộ được mã hóa. Chỉ cần khi lo có người nghe lén mạng của trường.', b => lenh('chi_https', 'Đã lưu', { bat: b })), o1(d.cho_http, 'Cho giáo viên vào bằng http', 'Để thử nhanh trên máy khác. Tắt khi thi thật.', b => lenh('cho_http', 'Đã lưu', { bat: b }))]);
  }
  function veInternet() { // các trường ở xa và link GitHub
    if (WEB || d.vai === 'trung_tam') return null;
    const n = d.internet, g = n.git_hub, t = n.tam;
    const datTen = san => hop({ ten: 'Địa chỉ Internet của máy chủ', nut: 'Lưu', noiDung: [h('label.o', 'Tên miền', h('input', { name: 'dia_chi', value: san ?? n.ten, autocapitalize: 'none', spellcheck: 'false', autocomplete: 'off', placeholder: 'thi.truongcuatoi.edu.vn' }), h('small', 'Tên miền của đường hầm (Tailscale Funnel hoặc Cloudflare Tunnel) đang trỏ về máy này. Để trống là bỏ.'))], luu: async f => { await lenh('dia_chi_ngoai', 'Đã lưu', { dia_chi: f.dia_chi.value }); } });
    return h('section.to.xep', h('h2', 'Vào thi qua Internet bằng link GitHub'),
      n.dia_chi ? h('p.bao.duoc', 'Máy chủ này vào được từ Internet qua ', h('b', { style: 'overflow-wrap:anywhere' }, n.dia_chi)) : h('p', 'Học sinh ở trường khác hoặc ở nhà muốn vào thi thì máy chủ cần một địa chỉ Internet. Học sinh trong trường thì không cần.'),
      n.thay && h('p.bao', `Có người vừa vào qua ${n.thay} mà địa chỉ này chưa được khai. `, h('button.nut-chu', { onclick: () => datTen(n.thay) }, 'Dùng địa chỉ này')),
      n.ten && (g.khop ? h('div.the-ma', h('span.mo', 'Link chung cho mọi học sinh'), h('b', { style: 'letter-spacing:0;font-size:17px;overflow-wrap:anywhere' }, g.link), h('div', h('button.nut.gon', { onclick: () => chep(g.link) }, 'Chép link')))
        : h('div.bao.canh', h('p', 'Trang GitHub chưa ghi địa chỉ này, nên học sinh phải dùng link của từng ca thi (ở trang ca thi, nút “Chép link”). Muốn dùng một link chung thì ', h('a', { href: g.sua, target: '_blank', rel: 'noopener' }, 'mở file may-chu.json trên GitHub'), ', ghi như sau rồi bấm Commit changes. Khoảng 3 phút sau là dùng được.'), h('pre.doan', `{\n  "dia_chi": "${n.ten}"\n}`), h('button.nut.gon', { onclick: () => chep(`{\n  "dia_chi": "${n.ten}"\n}`) }, 'Chép đoạn này'))),
      t.bat && !n.ten && h('p.bao.canh', t.ten ? 'Đây là địa chỉ tạm, đổi mỗi lần bật lại và chỉ hợp để thử hoặc thi vài lớp. Học sinh dùng link ở trang ca thi.' : t.loi || 'Đang lấy địa chỉ…'),
      h('div.hang', !n.ten && (t.bat ? h('button.nut', { onclick: ev => lam(ev.target, () => lenh('internet_tam', 'Đã tắt', { bat: false })) }, 'Tắt địa chỉ tạm') : h('button.nut.chinh', { onclick: ev => t.co ? lam(ev.target, () => lenh('internet_tam', 'Đang lấy địa chỉ', { bat: true })) : huongDanTam() }, 'Lấy địa chỉ tạm để thử')),
        h('button.nut', { onclick: () => datTen() }, n.ten ? 'Đổi địa chỉ' : 'Khai địa chỉ cố định')));
  }
  function huongDanTam() {
    hop({ ten: 'Cần thêm một file', nut: null, huy: 'Đóng', noiDung: [h('ol', { style: 'padding-left:20px;display:grid;gap:8px' },
      h('li', 'Tải file ', h('a', { href: 'https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.exe' }, 'cloudflared-windows-amd64.exe'), ' của Cloudflare (miễn phí, không cần tài khoản).'), h('li', 'Chép file đó vào cùng thư mục với KhaoThi.exe.'), h('li', 'Quay lại đây bấm “Lấy địa chỉ tạm để thử”.')), h('p.mo', 'Cách này để thử và thi ít người. Thi nhiều trường thì lập địa chỉ cố định theo hướng dẫn trong file HUONG-DAN.txt.')] });
  }
  function veNhieuTruong() {
    if (d.vai !== 'tat_ca') return null;
    return h('section.to.xep', h('h2', 'Nhiều trường dùng chung'), o1(d.nhieu_truong, 'Cho nhiều trường đăng ký', 'Mỗi trường một khu riêng, có quản trị và giáo viên của mình. Bạn duyệt từng trường.', async b => { await lenh('nhieu_truong', 'Đã lưu', { bat: b }); location.reload(); }));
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
