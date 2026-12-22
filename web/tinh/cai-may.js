import { $, h, thay } from './chung.js';
// Hiện khi mở bằng http một trang cần mã hóa: trang của giáo viên, hoặc trang học sinh khi trường bắt cài chứng chỉ.
const hs = /^\/(hoc-sinh)?$/.test(location.pathname), https = 'https://' + location.hostname + location.pathname + location.search;
const cai = [h('ol', { style: 'padding-left:22px' },
  h('li', { style: 'padding:6px 0' }, 'Tải file cài đặt về máy. ', h('a.nut.gon' + (hs ? '.chinh' : ''), { href: '/cai-dat/cai-may-thi.bat', download: true }, 'Tải file cài đặt')),
  h('li', { style: 'padding:6px 0' }, 'Bấm đúp vào file vừa tải, chọn Yes (Có) khi Windows hỏi quyền quản trị.'),
  h('li', { style: 'padding:6px 0' }, hs ? 'Mở biểu tượng “Vào phòng thi” vừa hiện trên màn hình.' : 'Mở lại trang giáo viên.')),
h('p.mo', 'Máy dùng phần mềm đóng băng ổ đĩa thì mở băng trước khi cài, cài xong đóng băng lại. Máy không phải Windows: ', h('a', { href: '/cai-dat/chung-chi.crt' }, 'tải chứng chỉ'), ' và thêm vào mục chứng chỉ gốc tin cậy.')];
thay($('#goc'), h('main.giua', h('div.to.vua.xep', hs || location.pathname === '/cai-may'
  ? [h('h1', 'Cài máy này trước ngày thi'), h('p', 'Trường yêu cầu mỗi máy học sinh cài một lần. Sau đó trình duyệt tin cậy máy chủ thi và kết nối được mã hóa.'), cai]
  : [h('h1', 'Trang giáo viên cần đường truyền mã hóa'), h('p', 'Ở đây có mật khẩu và đề thi, nên phải mở bằng địa chỉ https.'), h('a.nut.chinh.lon', { href: https }, 'Mở trang giáo viên'), h('p', 'Nếu trình duyệt cảnh báo kết nối không riêng tư: chứng chỉ do chính máy chủ của trường cấp nên trình duyệt chưa biết. Cài một lần trên máy này là hết cảnh báo.'), cai])));
