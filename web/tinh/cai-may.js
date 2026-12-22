import { $, h, thay } from './chung.js';
const https = 'https://' + location.hostname;
thay($('#goc'), h('main.giua', h('div.to.vua.xep', h('h1', 'Cài máy này trước ngày thi'), h('p', 'Mỗi máy học sinh cài một lần. Sau đó trình duyệt sẽ tin cậy máy chủ thi của trường và kết nối được mã hóa.'),
  h('ol', { style: 'padding-left:22px' },
    h('li', { style: 'padding:6px 0' }, 'Tải file cài đặt về máy. ', h('a.nut.chinh.gon', { href: '/cai-dat/cai-may-thi.bat', download: true }, 'Tải file cài đặt')),
    h('li', { style: 'padding:6px 0' }, 'Bấm đúp vào file vừa tải, chọn Yes (Có) khi Windows hỏi quyền quản trị.'),
    h('li', { style: 'padding:6px 0' }, 'Mở biểu tượng “Vào phòng thi” vừa hiện trên màn hình.')),
  h('p.mo', 'Máy dùng phần mềm đóng băng ổ đĩa thì mở băng trước khi cài, cài xong đóng băng lại.'),
  h('p.mo', 'Máy không phải Windows: ', h('a', { href: '/cai-dat/chung-chi.crt' }, 'tải chứng chỉ'), ' và thêm vào mục chứng chỉ gốc tin cậy.'))));
