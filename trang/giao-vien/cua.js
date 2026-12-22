// Cửa vào của web giáo viên trên GitHub. Mật khẩu không bao giờ gõ ở đây: trang chỉ dẫn sang máy chủ của trường,
// nơi thanh địa chỉ cho thấy rõ đang đăng nhập vào đâu.
const noi = document.getElementById('noi-dung'), KHO = 'ktqg.gv_may_chu';
const TRONG_TRUONG = /^(localhost|(10|127|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2,3})(:\d{2,5})?$/, TEN_MIEN = /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,24}$/;
const gon = s => String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
const e = (the, tt = {}, ...con) => { const x = Object.assign(document.createElement(the), tt); x.append(...con); return x; };
const duong = m => (m.startsWith('localhost') || m.startsWith('127.') ? 'http://' : 'https://') + m + '/giao-vien';
const TAI = 'https://github.com/thiebithocsovn/khaothiquocgia/releases/latest/download/KhaoThi-Windows.zip';
const nut = (chu, href, chinh) => e('a', { className: 'nut lon' + (chinh ? ' chinh' : ''), href }, chu);

let ghi = '', nho = '';
try { ghi = gon((await (await fetch('../may-chu.json?t=' + Date.now(), { cache: 'no-store' })).json()).dia_chi); } catch { /* chưa ghi */ }
try { nho = localStorage.getItem(KHO) || ''; } catch { /* trình duyệt chặn */ }

if (TEN_MIEN.test(ghi)) {
  const them = e('div', { className: 'hai-nut' }, nut('Đăng nhập', duong(ghi), true));
  noi.append(e('h1', {}, 'Vào web giáo viên'), e('p', {}, 'Đăng nhập, đăng ký tài khoản giáo viên đều ở máy chủ ', e('b', {}, ghi), '.'), them, e('p', { className: 'mo' }, 'Muốn xem trước? ', e('a', { href: '../phan-mem/giao-vien.html' }, 'Dùng thử phần mềm')));
  try {
    const t = await (await fetch(`https://${ghi}/api/trang-chu`)).json();
    if (t.ten_truong) { document.getElementById('ten').textContent = t.ten_truong; document.title = 'Web giáo viên, ' + t.ten_truong; }
    if (t.nhieu_truong) them.append(nut('Đăng ký trường mới', duong(ghi) + '#dang-ky-truong'));
  } catch { them.before(e('p', { className: 'bao canh' }, 'Máy chủ chưa trả lời. Có thể máy đang tắt hoặc mất mạng.')); }
} else {
  const o = e('input', { name: 'dc', required: true, autocomplete: 'off', autocapitalize: 'none', spellcheck: false, placeholder: '192.168.1.10', value: nho }), loi = e('p', { className: 'bao loi', hidden: true });
  const mau = e('form', { className: 'xep', onsubmit: ev => {
    ev.preventDefault(); const m = gon(o.value);
    if (!TRONG_TRUONG.test(m) && !TEN_MIEN.test(m)) { loi.textContent = 'Địa chỉ này chưa đúng. Ví dụ đúng: 192.168.1.10 hoặc thi.tentruong.edu.vn.'; loi.hidden = false; return; }
    try { localStorage.setItem(KHO, m); } catch { /* vẫn đi tiếp được */ }
    location.href = duong(m);
  } }, e('label', { className: 'o' }, 'Địa chỉ máy chủ của trường', o, e('small', {}, 'Xem trong cửa sổ chương trình hoặc mục Máy chủ. Đang ngồi ngay tại máy chủ thì gõ localhost.')), loi, e('button', { className: 'nut lon chinh' }, 'Mở để đăng nhập'));
  noi.append(e('h1', {}, 'Vào web giáo viên'), mau, e('p', { className: 'hoac' }, 'trường chưa có máy chủ'),
    e('p', {}, 'Tải phần mềm về một máy Windows và mở lên, máy đó thành máy chủ thi. Giáo viên và học sinh ở máy khác chỉ cần trình duyệt.'),
    e('div', { className: 'hai-nut' }, nut('Tải phần mềm máy chủ', TAI), nut('Dùng thử trên trình duyệt', '../phan-mem/giao-vien.html')));
}
