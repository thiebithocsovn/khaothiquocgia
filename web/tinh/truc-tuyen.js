// Khung “Quản trị trung tâm” trên trang Máy chủ: nối máy này với trang quản trị trên Vercel bằng mã một lần.
import { h, thay, api, mach, lam, hop, gioGon } from './chung.js';

const D = '/api/qt/truc-tuyen';

export function mucTrungTam() {
  const noi = h('section.to.xep');
  let k = null, dau = '';
  const viec = (o, chu) => api(D, o).then(r => { k = r; ve(); if (chu) mach(chu); return r; });
  const cGui = () => h('ul.ds-gon', h('li', 'Gửi lên: tên trường, tài khoản giáo viên, tên và tình trạng ca thi, số em, điểm trung bình, tên đề.'), h('li', 'Không gửi: tên học sinh, bài làm, điểm từng em, câu hỏi, mật khẩu và mã mở đề.'));
  const ketNoi = () => hop({ ten: 'Kết nối quản trị trung tâm', nut: 'Kết nối', noiDung: [
    h('label.o', 'Mã kết nối', h('input', { name: 'ma', required: true, autocomplete: 'off', autocapitalize: 'characters', spellcheck: 'false', placeholder: 'ABCD-EFGH-JKMN' }), h('small', 'Quản trị trung tâm lấy mã này ở mục Máy chủ, nút “Kết nối máy chủ”')),
    h('p.bao.canh', 'Người quản trị trung tâm sẽ xem được số liệu, thêm, khóa, đổi quyền và đặt lại mật khẩu tài khoản trên máy này. Chỉ nối khi bạn biết người đưa mã.'), cGui(),
    h('details', h('summary', 'Địa chỉ trang trung tâm'), h('label.o', { style: 'margin-top:8px' }, 'Địa chỉ', h('input', { name: 'dia_chi', value: k.mac_dinh, autocapitalize: 'none', spellcheck: 'false' }), h('small', 'Để nguyên nếu dùng trang chung của Khảo Thí Số EDU')))],
  luu: f => viec({ viec: 'noi', ma: f.ma.value, dia_chi: f.dia_chi.value }, 'Đã kết nối trung tâm') });
  const ngat = () => hop({ ten: 'Ngắt kết nối trung tâm?', nut: 'Ngắt kết nối', kieu: 'nguy', noiDung: [h('p', 'Trang trung tâm không còn thấy và không điều khiển được máy này. Ca thi, đề và tài khoản ở đây giữ nguyên. Muốn nối lại thì cần mã mới.')],
    luu: async () => { const r = await viec({ viec: 'ngat' }); mach(r.chua_bao ? 'Đã ngắt. Trung tâm chưa nhận được tin nên có thể còn hiện máy này.' : 'Đã ngắt kết nối'); await tai(); } });
  function ve() {
    const s = JSON.stringify([k.noi, k.loi, k.ten, k.lan_cuoi && gioGon(k.lan_cuoi)]);
    if (s === dau) return;
    dau = s;
    thay(noi, h('h2', 'Quản trị trung tâm'), !k.noi ? [k.loi && h('p.bao.canh', k.loi), h('p', 'Nối máy này với trang quản trị trên mạng để một người theo dõi và quản lý nhiều trường. Máy này tự gọi đi nên không phải mở cổng hay có địa chỉ Internet. Mất Internet thì ca thi vẫn chạy bình thường.'), h('div', h('button.nut', { onclick: ketNoi }, 'Nhập mã kết nối'))]
      : [k.loi ? h('p.bao.canh', `${k.loi}${k.lan_cuoi ? ` Lần gửi gần nhất lúc ${gioGon(k.lan_cuoi)}.` : ''}`) : h('p.bao.duoc', 'Đang nối với trung tâm, tên máy này là ', h('b', k.ten), k.lan_cuoi > 0 && `. Gửi số liệu gần nhất lúc ${gioGon(k.lan_cuoi)}.`),
        h('div.mo.nho', { style: 'overflow-wrap:anywhere' }, k.dia_chi + '/quan-tri/'), cGui(),
        h('div.hang', h('button.nut.gon', { onclick: ev => lam(ev.target, () => viec({ viec: 'dong_bo' }, 'Đã gửi số liệu và nhận lệnh')) }, 'Gửi ngay'), h('button.nut.gon', { onclick: ngat }, 'Ngắt kết nối'))]);
  }
  const tai = async () => { k = await api(D); ve(); };
  tai().catch(e => thay(noi, h('h2', 'Quản trị trung tâm'), h('p.bao.loi', e.message)));
  const t = setInterval(() => { if (!noi.isConnected) return clearInterval(t); if (!document.hidden && !document.querySelector('dialog[open]')) tai().catch(() => {}); }, 15_000);
  return noi;
}
