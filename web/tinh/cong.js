// Khung chung của trang chủ, đăng nhập giáo viên và lối vào thi.
// GitHub Pages chỉ kết nối máy chủ. Biểu mẫu có mật khẩu nằm trên máy chủ của trường.
import { h, thay, hop, truongDaNho, docTruong } from './chung.js';

const net = {
  lich: 'M4 5h16v16H4z M8 3v4 M16 3v4 M4 10h16 M8 14h2 M14 14h2 M8 17h2',
  bieu: 'M4 20h16 M6 16v-5 M12 16V4 M18 16V8',
  dung: 'M4 12l5 5L20 6',
  truong: 'M2 9l10-6 10 6M4 10v10m16-10v10M2 21h20M9 21V12h6v9',
  so: 'M5 3h14v18H5z M9 8h6 M9 12h6 M9 16h3',
  tai: 'M12 3v12m-5-5 5 5 5-5M4 15v5h16v-5',
  them: 'M5 12h14M12 5v14',
  dong: 'M4 12h16m-6-6 6 6-6 6',
  gio: 'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0M12 7v5l3 2',
  tim: 'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0m-2 5 6 6',
  disk: 'M4 6a8 3 0 0 1 16 0 8 3 0 0 1-16 0v12a8 3 0 0 0 16 0V6M4 12a8 3 0 0 0 16 0',
  sach: 'M12 6C9 4 6 4 2 5v14c4-1 7-1 10 1 3-2 6-2 10-1V5c-4-1-7-1-10 1v14',
  mu: 'M2 9l10-5 10 5-10 5z M6 11v5q6 5 12 0v-5 M22 9v7',
  sao: 'M9 4c0 6-2 8-7 9 5 1 7 3 7 8 1-5 3-7 8-8-5-1-7-3-8-9z M18 2v6 M15 5h6 M19 16v4 M17 18h4',
  khien: 'M12 2l9 4v5q0 7-9 11Q3 18 3 11V6z M8 12l3 3 5-6',
  may: 'M4 4h16q2 0 2 2v10q0 2-2 2H4q-2 0-2-2V6q0-2 2-2 M12 18v3 M8 21h8',
  nguoi: 'M16 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0 M4 21v-2q0-4 5-4h6q5 0 5 4v2',
  thay: 'M16.5 6.5a4.5 4.5 0 1 1-9 0 4.5 4.5 0 1 1 9 0 M3 21q0-9 9-9t9 9z M11 13l1 2 1-2m-1 2-1.2 2.5L12 19l1.2-1.5L12 15',
  nhac: 'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0 M12 7v.5 M11 11h1v6h1',
  nhom: 'M13 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0 M2 21v-2q0-4 5-4h4q5 0 5 4v2 M17 4a4 4 0 0 1 0 8 M19 15q3 1 3 5',
  khoa: 'M5 10h14q2 0 2 2v7q0 2-2 2H5q-2 0-2-2v-7q0-2 2-2 M7 10V7a5 5 0 0 1 10 0v3',
  mat: 'M2 12q10-15 20 0-10 15-20 0z M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0',
  ma: 'M10 3L6 21 M18 3l-4 18 M4 9h17 M3 15h17',
  xoa: 'M4 7h16 M9 7V4h6v3 M6 7l1 14h10l1-14 M10 11v6 M14 11v6',
  in: 'M6 9V3h12v6 M6 18H4q-1 0-1-1v-6q0-2 2-2h14q2 0 2 2v6q0 1-1 1h-2 M7 14h10v7H7z',
  but: 'M4 20l1-4L16 5l3 3L8 19z M14 7l3 3',
  cham: 'M5 11v2h.6v-2z M11.7 11v2h.6v-2z M18.4 11v2h.6v-2z',
  ghim: 'M12 21q-7-7-7-11a7 7 0 0 1 14 0q0 4-7 11 M14.5 10a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0',
  chia: 'M8.5 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0 M21.5 5a3 3 0 1 1-6 0 3 3 0 0 1 6 0 M21.5 19a3 3 0 1 1-6 0 3 3 0 0 1 6 0 M8.2 10.6l7.6-4.2 M8.2 13.4l7.6 4.2',
  'ma-khoa': 'M11 15a4.5 4.5 0 1 1-9 0 4.5 4.5 0 0 1 9 0 M10 12L20 3 M16 6.5l3 3',
  'mo-khoa': 'M5 10h14q2 0 2 2v7q0 2-2 2H5q-2 0-2-2v-7q0-2 2-2 M7 10V7a5 5 0 0 1 9.6-2',
  ra: 'M10 4H5q-1 0-1 1v14q0 1 1 1h5 M9 12h11 M16 8l4 4-4 4',
  chu: 'M3 3h18v7H3z M3 14h18v7H3z M7 6.5h1 M7 17.5h1',
};
export function hinh(ten) {
  const ns = 'http://www.w3.org/2000/svg', svg = document.createElementNS(ns, 'svg'), path = document.createElementNS(ns, 'path');
  svg.setAttribute('class', 'net');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('aria-hidden', 'true');
  path.setAttribute('d', net[ten]);
  svg.append(path);
  return svg;
}

export function oNhap(ten, bieuTuong, o, nut) {
  return h('div.o-cong', h('label', h('span.an-nhin', ten), hinh(bieuTuong), o), nut);
}

const bam = (ten, onclick, lop = '') => h('button' + lop, { type: 'button', onclick }, ten);
const xem = (ten, noiDung) => hop({ ten, noiDung, nut: null, huy: 'Đóng' });
const loiDan = [
  'Giáo viên chuẩn bị đề, mở kỳ thi và theo dõi bài làm. Học sinh nhập số báo danh và mã kỳ thi, kiểm tra họ tên rồi vào thi.',
  'Nhập số báo danh và mã kỳ thi. Khi thấy đúng họ tên và lớp của mình, em bấm “Vào thi”.',
];

export function cong({ than, tieuDe, moTa, huongDan, hocSinh = false, dangKy, dangNhap, dangMoKy = false,
  trenGitHub = false, docTen = true, doiVai = true, chonMay, themMuc }) {
  const ten = h('b', 'Khảo Thí Số EDU'), bao = h('section.tin-truong', { hidden: true }, h('h2', 'Thông báo'), h('p')),
    hoTro = h('p.ho-tro', { hidden: true });
  const dat = t => {
    ten.textContent = t.ten_truong || 'Khảo Thí Số EDU';
    if (trenGitHub) ten.hidden = !t.ten_truong;
    bao.lastChild.textContent = t.thong_bao || ''; bao.hidden = !t.thong_bao;
    hoTro.textContent = t.ho_tro || ''; hoTro.hidden = !t.ho_tro;
    document.title = (hocSinh ? 'Học sinh vào thi' : 'Đăng nhập giáo viên') + ' · ' + ten.textContent;
  };
  const troGiup = () => xem('Hướng dẫn', huongDan);
  const docThongTin = khung => {
    if (docTen) { dat(truongDaNho()); docTruong().then(t => { if (khung.isConnected) dat(t); }); }
    return khung;
  };
  if (trenGitHub) {
    const dia = d => new URL('../' + d, import.meta.url).href;
    ten.hidden = true;
    return docThongTin(h('main.cong.cong-do',
      h('div.nhan-hieu', h('img', { src: dia('sach.svg'), alt: '' }),
        h('div', h('b', 'KHẢO THÍ SỐ EDU'), h('span', 'Hệ thống thi trực tuyến'))),
      h('section.than-cong', { 'aria-label': tieuDe },
        h('div.tieu-de-cong', h('h1', tieuDe), ten, moTa && h('p', moTa)),
        bao, than, hoTro),
      doiVai && h('a.doi-cong', { href: dia(hocSinh ? 'giao-vien/' : 'hoc-sinh/') },
        hinh(hocSinh ? 'thay' : 'mu'), hocSinh ? 'Đăng nhập giáo viên' : 'Học sinh vào thi'),
      h('nav', { 'aria-label': 'Trợ giúp' },
        chonMay && bam('Đổi máy chủ', chonMay),
        bam('Hướng dẫn', troGiup),
        h('a', { href: dia('gioi-thieu.html') }, 'Giới thiệu'),
        themMuc)));
  }
  const gioiThieu = () => xem('Giới thiệu', [h('p', loiDan[0]), h('p', 'Nhà trường quản lý tài khoản, duyệt kỳ thi và tổng hợp điểm. Dữ liệu thi được lưu trên máy chủ của trường.')]);
  const nutHocSinh = (noiDung, lop = '') => h('a' + lop, { href: '/hoc-sinh' }, noiDung);
  const hienLoiVaoThi = !hocSinh && doiVai;
  const khung = h('div.cong',
    h('header', h('div.gioi-han',
      h('div.hieu', h('i', hinh('sach')), h('span', ten, h('small', 'Hệ thống khảo thí'))),
      h('nav', { 'aria-label': 'Điều hướng chính' },
        bam('Giới thiệu', gioiThieu, '.gioi-thieu'),
        bam('Hướng dẫn', troGiup, '.tro-giup'),
        hienLoiVaoThi && nutHocSinh([hinh('mu'), 'Học sinh', hinh('dong')], '.tim')))),
    h('main', h('div.gioi-han',
      h('div.loi-chao',
        h('span.nhan', hinh(hocSinh ? 'mu' : 'truong'), hocSinh ? 'Cổng học sinh' : 'Cổng giáo viên'),
        h('h1', hocSinh ? 'Sẵn sàng cho' : 'Tổ chức kỳ thi', h('span', hocSinh ? 'giờ làm bài' : 'ngay tại trường')),
        h('p', hocSinh ? 'Đối chiếu họ tên và lớp trước khi vào phòng. Khi thầy cô mở đề, em bấm “Làm bài” để bắt đầu.'
          : 'Giáo viên tạo đề, mở phòng và chấm bài trên một máy tính. Học sinh dùng trình duyệt để thi qua mạng trường.'),
        h('div.tien-ich', hinh(hocSinh ? 'khien' : 'disk'), hocSinh ? 'Bài làm tự lưu và gửi lại khi có mạng' : 'Lưu trên máy chủ của trường, không mất phí cơ sở dữ liệu')),
      h('section.than-cong', { 'aria-label': tieuDe },
        h('div.dau-the', h('div', h('h2', tieuDe), h('p', moTa))),
        !hocSinh && h('div.chon-muc', { role: 'group', 'aria-label': 'Tài khoản giáo viên' },
          bam('Đăng nhập', dangNhap, dangMoKy ? '' : '.chon'), bam('Đăng ký', dangKy, dangMoKy ? '.chon' : '')),
        bao, than, hoTro,
        hienLoiVaoThi && h('div.doi-vai', nutHocSinh([hinh('nhom'), 'Học sinh vào thi']))))));
  return docThongTin(khung);
}

// Hai ô và tờ xác nhận, dùng cho cả trang chưa biết máy chủ lẫn trang đã kết nối.
export function thongTinThi(sbd = '', ma = '') {
  const oSbd = h('input', { name: 'sbd', autocomplete: 'off', autocapitalize: 'characters', spellcheck: 'false', required: true,
    maxlength: 20, value: sbd, placeholder: 'Nhập số báo danh', pattern: '.*\\S.*' });
  const oMa = h('input.o-ma-ca', { name: 'ma_ca', autocomplete: 'off', inputmode: 'numeric', required: true, maxlength: 7,
    pattern: '[0-9]{6}', title: 'Mã kỳ thi gồm 6 chữ số', value: ma, placeholder: 'Nhập 6 chữ số' });
  oMa.addEventListener('input', () => { oMa.value = oMa.value.replace(/\D/g, '').slice(0, 6); });
  const phieu = h('div.xac-nhan-em', { role: 'status', 'aria-live': 'polite', 'aria-atomic': 'true' });
  // k: thông tin máy chủ trả về. Không có k thì chỉ hiện một dòng nhắc.
  const hien = (chu, k) => {
    phieu.className = 'xac-nhan-em' + (k ? ' dung' : '');
    const dong = k && [['Họ và tên', k.ho_ten], ['Số báo danh', oSbd.value.trim().toUpperCase()], ['Lớp', k.lop],
      ['Kỳ thi', k.ten], ['Môn thi', k.mon], ['Thời gian', k.thoi_luong && Math.round(k.thoi_luong / 60) + ' phút']];
    thay(phieu, k && h('dl', dong.filter(x => x[1]).map(([a, v]) => h('div', h('dt', a), h('dd', v)))), chu && h('p', chu));
  };
  return { oSbd, oMa, phieu, hien, cacO: [h('label.o', h('span', 'Số báo danh'), oSbd), h('label.o', h('span', 'Mã kỳ thi'), oMa)] };
}

export function congThi(mau, trenGitHub, docTen = true, chonMay) {
  const huongDan = [h('p', 'Nhập đầy đủ số báo danh, gồm cả các số 0 ở đầu, và mã kỳ thi 6 chữ số do thầy cô đưa. Họ tên, lớp và kỳ thi của em sẽ tự hiện.'),
    h('p', 'Đúng là em thì bấm “Vào thi”. Không đúng thì xem lại hai ô vừa nhập hoặc báo giám thị. Nếu được yêu cầu, nhập thêm mã riêng in trên phiếu dự thi.'),
    h('p', 'Sau khi vào phòng, chờ thầy cô mở đề rồi bấm “Làm bài”. Giờ làm bài tính từ lúc em bấm. Kỳ thi tính giờ chung cả phòng thì không có nút này, đề tự mở khi đến giờ. Nếu mất mạng, em cứ làm tiếp trên máy này. Bài sẽ tự gửi khi có mạng trở lại. Máy tắt hoặc phải đổi máy thì mở lại Cổng học sinh và nhập lại số báo danh, bài đã lưu vẫn còn.'),
    h('p', 'Trong giờ làm bài, chuyển tab, bấm chuột phải hoặc thoát toàn màn hình đều hiện cảnh báo gian lận và được báo cho giám thị.')];
  if (trenGitHub) {
    if (!docTen) huongDan.unshift(h('p', 'Dán đường dẫn kỳ thi hoặc nhập địa chỉ máy chủ do thầy cô cung cấp. Với mạng nội bộ, hãy kết nối trước khi nhập số báo danh.'));
    mau.elements.ma_ca.placeholder = 'Nhập mã kỳ thi gồm 6 chữ số';
    return cong({ hocSinh: true, trenGitHub, docTen, tieuDe: 'Đăng nhập thí sinh', huongDan, chonMay,
      than: [mau, h('p.nhac-sbd', hinh('nhac'), 'Giữ nguyên số 0 ở đầu số báo danh.')] });
  }
  return cong({ hocSinh: true, trenGitHub, docTen, tieuDe: 'Học sinh vào thi', moTa: 'Nhập thông tin trên phiếu dự thi', huongDan,
    than: [mau, h('p.phu-cong', bam('Hướng dẫn vào thi', () => xem('Trước khi vào thi', huongDan), '.nut-chu'))] });
}
