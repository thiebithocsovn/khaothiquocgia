// Khung “Quản trị trung tâm” trên trang Máy chủ: nối máy này với trang quản trị trên mạng, bằng cách gửi yêu cầu để người quản trị
// duyệt, hoặc bằng mã một lần. Nối rồi thì cả hệ thống có thể chỉ dùng một tài khoản quản trị tổng.
import { h, thay, api, mach, lam, hop, gioGon } from './chung.js';

const D = '/api/qt/truc-tuyen';

export function mucTrungTam(toi) {
  const noi = h('section.to.xep');
  let k = null, dau = '';
  const viec = (o, chu) => api(D, o).then(r => { k = r; ve(); if (chu) mach(chu); return r; });
  const cGui = () => h('ul.ds-gon', h('li', 'Gửi lên: tên trường, tài khoản giáo viên, tên và tình trạng ca thi, số em, điểm trung bình, tên đề.'), h('li', 'Không gửi: tên học sinh, bài làm, điểm từng em, câu hỏi, mật khẩu và mã mở đề.'));
  const nhac = () => h('p.bao.canh', 'Người quản trị trung tâm sẽ xem được số liệu, thêm, khóa, đổi quyền, đặt lại mật khẩu tài khoản. Người đó vào được máy này và khi vào thì xem được cả bài làm, điểm. Chỉ nối khi bạn biết người đó.');
  const oDiaChi = () => toi.quan_tri && h('details', h('summary', 'Địa chỉ trang trung tâm'), h('label.o', { style: 'margin-top:8px' }, 'Địa chỉ', h('input', { name: 'dia_chi', value: k.mac_dinh, autocapitalize: 'none', spellcheck: 'false' }), h('small', 'Để nguyên nếu dùng trang chung của Khảo Thí Số EDU')));
  const xin = () => hop({ ten: 'Gửi yêu cầu kết nối', nut: 'Gửi yêu cầu', noiDung: [h('p', 'Quản trị hệ thống thấy yêu cầu trên trang trung tâm, so mã đối chiếu rồi bấm Duyệt. Bạn không phải nhập mã gì.'), nhac(), cGui(), oDiaChi()],
    luu: f => viec({ viec: 'xin', dia_chi: f.dia_chi?.value || '' }, 'Đã gửi yêu cầu kết nối') });
  const nhapMa = () => hop({ ten: 'Kết nối quản trị trung tâm', nut: 'Kết nối', noiDung: [
    h('label.o', 'Mã kết nối', h('input', { name: 'ma', required: true, autocomplete: 'off', autocapitalize: 'characters', spellcheck: 'false', placeholder: 'ABCD-EFGH-JKMN' }), h('small', 'Quản trị trung tâm lấy mã này ở mục Máy chủ, nút “Kết nối máy chủ”')), nhac(), cGui(), oDiaChi()],
  luu: f => viec({ viec: 'noi', ma: f.ma.value, dia_chi: f.dia_chi?.value || '' }, 'Đã kết nối trung tâm') });
  const ngat = () => hop({ ten: k.cho ? 'Rút yêu cầu kết nối?' : 'Ngắt kết nối trung tâm?', nut: k.cho ? 'Rút yêu cầu' : 'Ngắt kết nối', kieu: 'nguy', noiDung: [h('p', 'Trang trung tâm không còn thấy và không điều khiển được máy này. Ca thi, đề và tài khoản ở đây giữ nguyên.'), k.mot && !k.cho && h('p', 'Máy này đang không có quản trị hệ thống riêng. Ngắt xong, bạn chọn “Dùng riêng máy này” để nhận phần việc đó.')],
    luu: async () => { const r = await viec({ viec: 'ngat' }); mach(r.chua_bao ? 'Đã ngắt. Trung tâm chưa nhận được tin nên có thể còn hiện máy này.' : 'Đã ngắt kết nối'); await tai(); } });
  // Bỏ tài khoản quản trị hệ thống riêng của máy. Chỉ làm khi đã vào bằng tài khoản quản trị tổng, để chắc là vào được.
  const motQuanTri = async () => {
    const [tk, tr] = await Promise.all([api('/api/gv/tai-khoan'), api('/api/qt/truong')]), ds = tk.ds.filter(t => t.vai === 'quan_tri'), can = ds.some(t => !t.truong), truong = tr.ds.filter(t => t.trang_thai === 'hoat_dong');
    if (can && toi.nhieu_truong && !truong.length) return hop({ ten: 'Cần có một trường trước', nut: null, huy: 'Đóng', noiDung: [h('p', 'Thêm hoặc duyệt ít nhất một trường, để người đang là quản trị hệ thống của máy này về làm quản trị trường đó.')] });
    return hop({ ten: 'Chỉ dùng tài khoản quản trị tổng?', nut: 'Chuyển', noiDung: [ds.length ? h('p', ds.map(t => t.ten).join(', '), ds.length > 1 ? ' sẽ là các quản trị trường.' : ' sẽ là quản trị trường.', ' Tên đăng nhập, mật khẩu, đề và ca thi giữ nguyên.') : h('p', 'Máy này không còn quản trị hệ thống riêng nào.'), h('p', 'Từ đó chỉ tài khoản quản trị tổng có toàn quyền trên máy này.'),
      can && toi.nhieu_truong && h('label.o', 'Về trường', h('select', { name: 'truong', required: true }, h('option', { value: '' }, 'Chọn trường'), truong.map(t => h('option', { value: t.id }, t.ten))))],
    luu: async f => { await viec({ viec: 'mot_quan_tri', truong: f.truong?.value || '' }, 'Đã chuyển. Cả hệ thống dùng một tài khoản quản trị tổng.'); toi.tt = { ...toi.tt, mot: true }; } });
  };
  const phanMot = () => k.mot ? h('p.bao.duoc', 'Máy này không có quản trị hệ thống riêng, chỉ dùng tài khoản quản trị tổng.', toi.tong && [' ', h('button.nut-chu', { onclick: ev => lam(ev.target, () => viec({ viec: 'nhieu_quan_tri' }, 'Đã cho phép')) }, 'Cho phép có quản trị riêng')])
    : toi.tong ? h('div.xep', h('p', 'Máy này còn tài khoản quản trị hệ thống riêng.'), h('div', h('button.nut.chinh', { onclick: ev => lam(ev.target, motQuanTri) }, 'Chỉ dùng tài khoản quản trị tổng')))
      : h('p.mo.nho', 'Muốn cả hệ thống chỉ có một tài khoản quản trị: đăng xuất, bấm “Đăng nhập qua ' + k.dia_chi.replace(/^https?:\/\//, '') + '” ở trang đăng nhập, rồi quay lại mục này.');
  function ve() {
    const s = JSON.stringify([k.noi, k.cho, k.mot, k.doi_chieu, k.loi, k.ten, k.ma_truong, k.lan_cuoi && gioGon(k.lan_cuoi)]);
    if (s === dau) return;
    dau = s;
    const nutNgat = chu => h('button.nut.gon', { onclick: ngat }, chu);
    thay(noi, h('h2', 'Quản trị trung tâm'),
      k.cho ? [h('p.bao.canh', 'Đã gửi yêu cầu, đang chờ quản trị hệ thống duyệt.', k.loi && ' ' + k.loi), h('div.the-ma', h('span.mo', 'Mã đối chiếu'), h('b', k.doi_chieu)), h('p.mo.nho', 'Đọc mã này cho quản trị hệ thống. Mã trên trang trung tâm phải giống mã ở đây.'), h('div.hang', h('button.nut.gon', { onclick: nhapMa }, 'Tôi có mã kết nối'), nutNgat('Rút yêu cầu'))]
        : !k.noi ? [k.loi && h('p.bao.canh', k.loi), h('p', 'Nối máy này với trang quản trị trên mạng để một người theo dõi và quản lý nhiều trường. Máy này tự gọi đi nên không phải mở cổng hay có địa chỉ Internet. Mất Internet thì ca thi vẫn chạy bình thường.'),
          h('div.hang', h('button.nut.chinh', { onclick: xin }, 'Gửi yêu cầu kết nối'), h('button.nut', { onclick: nhapMa }, 'Nhập mã kết nối')),
          k.mot && !toi.quan_tri && h('p', 'Máy này đang không có quản trị hệ thống. ', h('button.nut-chu', { onclick: ev => lam(ev.target, async () => { await api(D, { viec: 'dung_rieng' }); location.reload(); }) }, 'Dùng riêng máy này'))]
          : [k.loi ? h('p.bao.canh', `${k.loi}${k.lan_cuoi ? ` Lần gửi gần nhất lúc ${gioGon(k.lan_cuoi)}.` : ''}`) : h('p.bao.duoc', 'Đang nối với trung tâm, tên máy này là ', h('b', k.ten), k.lan_cuoi > 0 && `. Gửi số liệu gần nhất lúc ${gioGon(k.lan_cuoi)}.`),
            k.ma_truong && h('p', 'Mã trường: ', h('b.ma', k.ma_truong)), h('div.mo.nho', { style: 'overflow-wrap:anywhere' }, k.dia_chi + '/quan-tri/'), phanMot(), cGui(),
            h('div.hang', h('button.nut.gon', { onclick: ev => lam(ev.target, () => viec({ viec: 'dong_bo' }, 'Đã gửi số liệu và nhận lệnh')) }, 'Gửi ngay'), nutNgat('Ngắt kết nối'))]);
  }
  const tai = async () => { k = await api(D); ve(); };
  tai().catch(e => thay(noi, h('h2', 'Quản trị trung tâm'), h('p.bao.loi', e.message)));
  const t = setInterval(() => { if (!noi.isConnected) return clearInterval(t); if (!document.hidden && !document.querySelector('dialog[open]')) tai().catch(() => {}); }, 10_000);
  return noi;
}
