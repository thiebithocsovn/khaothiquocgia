import { $, h, thay, api, den } from './chung.js';
const VAI = [
  ['tat_ca', 'Dùng thử, hoặc chỉ có một trường', 'Máy này vừa soạn đề vừa tổ chức thi. Chọn mục này để xem thử toàn bộ chương trình.'],
  ['trung_tam', 'Trung tâm', 'Soạn đề, trộn mã đề, gửi gói đề cho các trường và gộp điểm. Không tổ chức thi trên máy này.'],
  ['chinh', 'Máy chính của trường', 'Nhận gói đề từ trung tâm và làm máy chủ cho phòng thi.'],
  ['du_phong', 'Máy dự phòng của trường', 'Luôn giữ bản sao của máy chính, sẵn sàng thay khi máy chính hỏng.'],
];
let vai = 'tat_ca';
const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
const rieng = h('div.xep');
function veRieng() {
  thay(rieng, vai === 'du_phong'
    ? [h('p', 'Trên máy chính, mở mục Máy dự phòng và bấm “Tạo mã ghép”, rồi nhập vào đây.'), h('label.o', 'Địa chỉ máy chính', h('input', { name: 'dia_chi', required: true, autocomplete: 'off', placeholder: '192.168.1.10' })), h('label.o', 'Mã ghép', h('input', { name: 'ma_ghep', required: true, inputmode: 'numeric', autocomplete: 'off' }), h('small', '12 chữ số, dùng được trong 10 phút'))]
    : [h('label.o', 'Mật khẩu quản trị', h('input', { name: 'mat_khau', type: 'password', required: true, minlength: 8, autocomplete: 'new-password' }), h('small', 'Ít nhất 8 ký tự. Ghi lại và cất kỹ: quên thì không lấy lại được.')), h('label.o', 'Gõ lại mật khẩu', h('input', { name: 'lai', type: 'password', required: true, autocomplete: 'new-password' }))]);
}
const t = await api('/api/toi').catch(() => ({}));
if (t.vai) location.replace(den(t.vai === 'trung_tam' ? '/trung-tam' : '/quan-tri'));
thay($('#goc'), h('main.giua', h('div.to.vua', h('form.xep', { onsubmit: async ev => {
  ev.preventDefault(); const f = ev.target, n = $('button.chinh', f); loi.hidden = true;
  const v = Object.fromEntries(new FormData(f));
  if (vai !== 'du_phong' && v.mat_khau !== v.lai) { loi.textContent = 'Hai lần gõ mật khẩu chưa giống nhau.'; loi.hidden = false; return; }
  n.disabled = true; n.textContent = vai === 'du_phong' ? 'Đang ghép với máy chính…' : 'Đang thiết lập…';
  try { location.replace(den((await api('/api/thiet-lap', { ...v, vai })).trang)); }
  catch (e) { loi.textContent = e.message; loi.hidden = false; n.disabled = false; n.textContent = 'Bắt đầu dùng'; }
} }, h('h1', 'Máy này dùng để làm gì?'),
  !t.tai_cho && h('p.bao.canh', 'Chỉ thiết lập được ngay trên máy đang chạy chương trình.'),
  h('div', { role: 'radiogroup', 'aria-label': 'Vai trò của máy' }, VAI.map(([v, ten, y]) => h('label', { style: 'display:flex;gap:12px;padding:10px 0;border-bottom:1px solid #e3e8ed;cursor:pointer' }, h('input', { type: 'radio', name: 'vai', value: v, checked: v === vai, style: 'width:19px;height:19px;margin-top:2px;flex:none', onchange: () => { vai = v; veRieng(); } }), h('span', h('b', ten), h('span.mo', { style: 'display:block' }, y))))),
  rieng, loi, h('button.nut.chinh', { style: 'width:100%' }, 'Bắt đầu dùng')))));
veRieng();
