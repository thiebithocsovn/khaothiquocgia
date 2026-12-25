// Phần của quản trị: máy chủ. Mật khẩu của chính người đang đăng nhập cũng ở đây.
import { h, thay, api, mach, lam, hop, gioGiay, chep } from './chung.js';
import { mucDuLieuCu } from './du-lieu-cu.js';
import { mucTrungTam } from './truc-tuyen.js';

export function doiMatKhau() {
  hop({ ten: 'Đổi mật khẩu', nut: 'Đổi mật khẩu', noiDung: [h('label.o', 'Mật khẩu hiện tại', h('input', { name: 'cu', type: 'password', required: true, autocomplete: 'current-password' })), h('label.o', 'Mật khẩu mới', h('input', { name: 'moi', type: 'password', required: true, minlength: 8, autocomplete: 'new-password' }), h('small', 'Ít nhất 8 ký tự. Các máy khác đang đăng nhập tài khoản này sẽ phải đăng nhập lại.'))], luu: async f => { await api('/api/gv/doi-mat-khau', { cu: f.cu.value, moi: f.moi.value }); mach('Đã đổi mật khẩu'); } });
}

export async function veMayChu(khung, lap, toi) {
  let d = await api('/api/qt/may-chu'), chuKy = '';
  const cu = d.vai !== 'du_phong' && mucDuLieuCu(toi), trungTam = d.vai !== 'du_phong' && mucTrungTam(toi);
  const noi = h('div');
  const lenh = (l, xong, them = {}) => api('/api/qt/lenh', { lenh: l, ...them }).then(async r => { if (xong) mach(xong); chuKy = ''; await tai(); return r; });
  const tai = async () => { d = await api('/api/qt/may-chu'); ve(); };
  const ve = () => {
    const k = JSON.stringify([d.vai, d.dia_chi, d.cho_http, d.chi_https, d.nhieu_truong, d.internet, d.so_phien, d.so_ca, d.trang_chu, d.du_phong && [d.du_phong.con_thieu > 0, d.du_phong.thay_truoc > 10, d.du_phong.url], d.dong_bo && [d.dong_bo.loi, d.dong_bo.ca]]);
    if (k === chuKy || document.querySelector('dialog[open]')) return;
    chuKy = k;
    thay(noi, d.vai === 'du_phong' ? h('div.cot', h('div', veDuPhong()), h('div', veDiaChi())) : h('div.cot', h('div', veTai(), cu, veInternet(), veTrangChu(), veMayDuPhong()), h('div', veDiaChi(), trungTam, veNhieuTruong())));
  };

  function veTai() {
    return h('section.to.xep', h('h2', 'Đang phục vụ'), h('p.dem-lon', h('b', d.so_phien), ' em trong ', h('b', d.so_ca), ' ca thi'),
      d.ca_hong?.length > 0 && h('p.bao.loi', `Không mở được ${d.ca_hong.length} tệp ca thi trong thư mục dữ liệu: ${d.ca_hong.map(x => x + '.db').join(', ')}. Tệp bị hỏng hoặc chép chưa trọn. Nhập lại từ thư mục cũ ở mục Dữ liệu cũ bên dưới.`),
      h('p.mo', d.vai === 'trung_tam' ? 'Máy này chỉ soạn đề.' : `Mỗi máy học sinh báo có mặt ${Math.round(d.nhip_ms / 1000)} giây một lần; câu vừa làm được gửi sau khoảng 3 giây. Khi đông em, máy chủ tự giãn nhịp báo có mặt để không bị nghẽn.`));
  }
  function veTrangChu() {
    if (d.vai === 'trung_tam') return null;
    const t = d.trang_chu;
    const sua = () => hop({ ten: 'Tên và thông báo', nut: 'Lưu', noiDung: [
      h('label.o', d.nhieu_truong ? 'Tên hệ thống' : 'Tên trường', h('input', { name: 'ten_truong', maxlength: 80, value: t.ten_truong })),
      h('label.o', 'Thông báo', h('textarea', { name: 'thong_bao', rows: 5, maxlength: 1000, value: t.thong_bao }), h('small', 'Lịch thi, những thứ cần mang theo. Học sinh và giáo viên đều thấy. Để trống thì không hiện.')),
      h('label.o', 'Hỗ trợ', h('input', { name: 'ho_tro', maxlength: 100, value: t.ho_tro }), h('small', 'Người cần gọi khi gặp trục trặc, ví dụ: thầy Nam, phòng máy 1, 0900 000 000'))],
      luu: async f => { await api('/api/qt/lenh', { lenh: 'trang_chu', ten_truong: f.ten_truong.value, thong_bao: f.thong_bao.value, ho_tro: f.ho_tro.value }); mach('Đã lưu'); setTimeout(tai, 50); } });
    return h('section.to.xep', h('h2', 'Tên và thông báo'), h('dl.cap', h('dt', d.nhieu_truong ? 'Tên hệ thống' : 'Tên trường'), h('dd', t.ten_truong || 'Chưa đặt'), h('dt', 'Thông báo'), h('dd', { style: 'white-space:pre-line;overflow-wrap:anywhere' }, t.thong_bao || 'Không có'), h('dt', 'Hỗ trợ'), h('dd', t.ho_tro || 'Chưa đặt')),
      h('div.hang', h('button.nut', { onclick: sua }, 'Sửa tên và thông báo')));
  }
  function veDuPhong() {
    const b = d.dong_bo;
    return h('section.to.xep', h('h2', 'Máy dự phòng'),
      !b.loi ? h('p.bao.duoc', `Đang chép liên tục từ máy chính ${b.url || ''}. Giữ ${Object.keys(b.ca || {}).length} ca thi.`) : h('p.bao.canh', `${b.loi}${b.luc ? ` Lần chép gần nhất lúc ${gioGiay(b.luc)}.` : ''}`),
      h('p', 'Máy này chưa nhận bài của học sinh. Khi máy chính hỏng, tắt hẳn máy chính rồi bấm “Tiếp quản”. Máy học sinh sẽ tự chuyển sang đây và gửi lại toàn bộ bài.'),
      h('div', h('button.nut.chinh', { onclick: () => hop({ ten: 'Tiếp quản máy chính?', nut: 'Tiếp quản', noiDung: [h('p', 'Máy chính phải được tắt hẳn (rút điện nếu cần) trước khi bấm. Nếu máy chính còn chạy, chương trình sẽ từ chối.'), h('p', 'Sau đó máy này thành máy chính. Tài khoản, mã kỳ thi và mã phòng giữ nguyên.')], luu: async () => { await api('/api/qt/lenh', { lenh: 'tiep_quan' }); mach('Đã tiếp quản. Máy này là máy chính.'); setTimeout(() => location.reload(), 800); } }) }, 'Tiếp quản')));
  }
  const o1 = (bat, chu, y, viec) => h('label', { style: 'display:flex;gap:10px' }, h('input', { type: 'checkbox', checked: bat, style: 'width:18px;height:18px;flex:none;margin-top:2px', onchange: ev => { const b = ev.target.checked; lam(ev.target, () => viec(b)); } }), h('span', chu, h('span.mo.nho', { style: 'display:block' }, y)));
  function veDiaChi() {
    if (d.vai === 'trung_tam') return null;
    return h('section.to.xep', h('h2', 'Địa chỉ trong trường'), d.dia_chi.length ? h('div', h('div.dia-chi', d.dia_chi[0].replace(/^http:\/\//, '')), d.dia_chi.slice(1).map(x => h('div.mo', 'hoặc ', x.replace(/^http:\/\//, '')))) : h('p.bao.loi', 'Máy này chưa nối mạng nội bộ, nên máy khác chưa vào được.'),
      h('p.nho', d.chi_https ? 'Mỗi máy học sinh phải cài chứng chỉ một lần: mở ' : 'Chép biểu tượng Cong-hoc-sinh.url cạnh KhaoThi.exe sang các máy học sinh một lần. Cập nhật lại nếu máy chủ đổi địa chỉ.', d.chi_https && [h('b', d.dia_chi_cai || ''), ' rồi làm theo hướng dẫn, hoặc chép ', h('a', { href: '/cai-dat/cai-may-thi.bat' }, 'file cài đặt'), ' vào USB.']),
      d.dia_chi_gv && h('p.nho', 'Giáo viên làm việc ở máy khác thì mở ', h('b', { style: 'overflow-wrap:anywhere' }, d.dia_chi_gv), '. Lần đầu trình duyệt cảnh báo vì chứng chỉ do máy này tự cấp: tải ', h('a', { href: '/cai-dat/cai-may-thi.bat' }, 'file cài đặt'), ' chạy một lần trên máy giáo viên là hết.'),
      d.cho_http && h('p.bao.canh', 'Đang cho giáo viên vào bằng http: mật khẩu và đề đi trong mạng không được mã hóa. Chỉ dùng để thử.'),
      d.vai !== 'du_phong' && [o1(d.chi_https, 'Bắt máy học sinh cài chứng chỉ', 'Bài làm đi trong mạng nội bộ được mã hóa. Chỉ cần khi lo có người nghe lén mạng của trường.', b => lenh('chi_https', 'Đã lưu', { bat: b })), o1(d.cho_http, 'Cho giáo viên vào bằng http', 'Để thử nhanh trên máy khác. Tắt khi thi thật.', b => lenh('cho_http', 'Đã lưu', { bat: b }))]);
  }
  function veInternet() { // các trường ở xa và link GitHub
    if (d.vai === 'trung_tam') return null;
    const n = d.internet, g = n.git_hub, t = n.tam;
    const datTen = san => hop({ ten: 'Địa chỉ Internet của máy chủ', nut: 'Lưu', noiDung: [h('label.o', 'Tên miền', h('input', { name: 'dia_chi', value: san ?? n.ten, autocapitalize: 'none', spellcheck: 'false', autocomplete: 'off', placeholder: 'thi.truongcuatoi.edu.vn' }), h('small', 'Tên miền của đường hầm (Tailscale Funnel hoặc Cloudflare Tunnel) đang trỏ về máy này. Để trống là bỏ.'))], luu: async f => { await lenh('dia_chi_ngoai', 'Đã lưu', { dia_chi: f.dia_chi.value }); } });
    return h('section.to.xep', h('h2', 'Vào thi qua Internet bằng link GitHub'),
      n.dia_chi ? h('p.bao.duoc', 'Máy chủ này vào được từ Internet qua ', h('b', { style: 'overflow-wrap:anywhere' }, n.dia_chi)) : h('p', 'Học sinh ở trường khác hoặc ở nhà muốn vào thi thì máy chủ cần một địa chỉ Internet. Học sinh trong trường thì không cần.'),
      n.thay && h('p.bao', `Có người vừa vào qua ${n.thay} mà địa chỉ này chưa được khai. `, h('button.nut-chu', { onclick: () => datTen(n.thay) }, 'Dùng địa chỉ này')),
      n.ten && (g.khop ? h('div.the-ma', h('span.mo', 'Link chung cho mọi học sinh'), h('b', { style: 'letter-spacing:0;font-size:17px;overflow-wrap:anywhere' }, g.link + 'hoc-sinh/'), h('div', h('button.nut.gon', { onclick: () => chep(g.link + 'hoc-sinh/') }, 'Chép link')))
        : h('div.bao.canh', h('p', 'Để kết nối Cổng học sinh trên GitHub với trường, hãy ', h('a', { href: g.sua, target: '_blank', rel: 'noopener' }, 'mở file may-chu.json trên GitHub'), ', ghi như sau rồi bấm Commit changes. Khoảng 3 phút sau là dùng được.'), h('pre.doan', `{\n  "dia_chi": "${n.ten}"\n}`), h('button.nut.gon', { onclick: () => chep(`{\n  "dia_chi": "${n.ten}"\n}`) }, 'Chép đoạn này'))),
      t.bat && !n.ten && h('p.bao.canh', t.ten ? 'Đây là địa chỉ tạm, đổi mỗi lần bật lại và chỉ hợp để thử hoặc thi vài lớp. Hãy bật mã riêng trước khi thử qua Internet.' : t.loi || 'Đang lấy địa chỉ…'),
      h('div.hang', !n.ten && (t.bat ? h('button.nut', { onclick: ev => lam(ev.target, () => lenh('internet_tam', 'Đã tắt', { bat: false })) }, 'Tắt địa chỉ tạm') : h('button.nut.chinh', { onclick: ev => t.co ? lam(ev.target, () => lenh('internet_tam', 'Đang lấy địa chỉ', { bat: true })) : huongDanTam() }, 'Lấy địa chỉ tạm để thử')),
        h('button.nut', { onclick: () => datTen() }, n.ten ? 'Đổi địa chỉ' : 'Khai địa chỉ cố định')));
  }
  function huongDanTam() {
    hop({ ten: 'Cần thêm một file', nut: null, huy: 'Đóng', noiDung: [h('ol', { style: 'padding-left:20px;display:grid;gap:8px' },
      h('li', 'Tải file ', h('a', { href: 'https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.exe' }, 'cloudflared-windows-amd64.exe'), ' của Cloudflare (miễn phí, không cần tài khoản).'), h('li', 'Chép file đó vào cùng thư mục với KhaoThi.exe.'), h('li', 'Quay lại đây bấm “Lấy địa chỉ tạm để thử”.')), h('p.mo', 'Cách này để thử và thi ít người. Thi nhiều trường thì lập địa chỉ cố định theo hướng dẫn trong file HUONG-DAN.txt.')] });
  }
  function veNhieuTruong() {
    if (d.vai !== 'tat_ca' || !toi.quan_tri) return null;
    return h('section.to.xep', h('h2', 'Nhiều trường dùng chung'), o1(d.nhieu_truong, 'Cho nhiều trường đăng ký', 'Mỗi trường một khu riêng, có quản trị và giáo viên của mình. Bạn duyệt từng trường.', async b => { await lenh('nhieu_truong', 'Đã lưu', { bat: b }); location.reload(); }));
  }
  function veMayDuPhong() {
    if (d.vai === 'trung_tam') return null;
    const b = d.du_phong;
    const ghep = async ev => { const k = await lam(ev.target, () => lenh('tao_ma_ghep')); if (k) hop({ ten: 'Ghép máy dự phòng', nut: null, huy: 'Đóng', noiDung: [h('p', 'Trên máy dự phòng, mở chương trình, chọn “Máy dự phòng của trường” rồi nhập:'), h('div.the-ma', h('span.mo', 'Địa chỉ máy chính'), h('b', { style: 'letter-spacing:0' }, (d.dia_chi[0] || '').replace(/^https?:\/\//, '') || 'chưa có mạng')), h('div.the-ma', h('span.mo', 'Mã ghép'), h('b', k.ma)), h('p.mo', `Mã dùng một lần, hết hạn sau ${k.phut} phút.`)] }); };
    return h('section.to.xep', h('h2', 'Máy dự phòng'), !b ? [h('p.bao.canh', 'Chưa có máy dự phòng. Nếu máy chủ hỏng giữa giờ, bài chỉ còn trên máy học sinh.'), h('div', h('button.nut', { onclick: ghep }, 'Tạo mã ghép'))]
      : [!b.da_thay || b.thay_truoc > 10 ? h('p.bao.loi', 'Máy dự phòng không liên lạc. Kiểm tra máy đó còn bật và còn mạng không.') : b.con_thieu > 0 ? h('p.bao', 'Máy dự phòng đang chép nốt phần mới.') : h('p.bao.duoc', 'Máy dự phòng đã chép đủ.'), h('div.mo.nho', b.url), h('div.hang', h('button.nut.gon', { onclick: ghep }, 'Ghép máy khác'), h('button.nut.gon', { onclick: () => hop({ ten: 'Bỏ máy dự phòng?', nut: 'Bỏ', noiDung: [h('p', 'Máy đó sẽ ngừng nhận bản sao.')], luu: () => lenh('bo_du_phong', 'Đã bỏ máy dự phòng') }) }, 'Bỏ'))]);
  }

  khung('may-chu', noi);
  ve();
  lap(tai, 3000);
}
