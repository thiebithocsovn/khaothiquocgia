// Khung chung của trang chủ, đăng nhập giáo viên và lối vào thi.
// GitHub Pages chỉ kết nối máy chủ. Biểu mẫu có mật khẩu nằm trên máy chủ của trường.
import { h, hop, truongDaNho, docTruong, WEB } from './chung.js';

const net = {
  sach: 'M12 6C9 4 6 4 2 5v14c4-1 7-1 10 1 3-2 6-2 10-1V5c-4-1-7-1-10 1v14',
  mu: 'M2 9l10-5 10 5-10 5z M6 11v5q6 5 12 0v-5 M22 9v7',
  sao: 'M9 4c0 6-2 8-7 9 5 1 7 3 7 8 1-5 3-7 8-8-5-1-7-3-8-9z M18 2v6 M15 5h6 M19 16v4 M17 18h4',
  khien: 'M12 2l9 4v5q0 7-9 11Q3 18 3 11V6z M8 12l3 3 5-6',
  may: 'M4 4h16q2 0 2 2v10q0 2-2 2H4q-2 0-2-2V6q0-2 2-2 M12 18v3 M8 21h8',
  nguoi: 'M16 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0 M4 21v-2q0-4 5-4h6q5 0 5 4v2',
  nhom: 'M13 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0 M2 21v-2q0-4 5-4h4q5 0 5 4v2 M17 4a4 4 0 0 1 0 8 M19 15q3 1 3 5',
  khoa: 'M5 10h14q2 0 2 2v7q0 2-2 2H5q-2 0-2-2v-7q0-2 2-2 M7 10V7a5 5 0 0 1 10 0v3',
  mat: 'M2 12q10-15 20 0-10 15-20 0z M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0',
  ma: 'M10 3L6 21 M18 3l-4 18 M4 9h17 M3 15h17',
  chu: 'M3 3h18v7H3z M3 14h18v7H3z M7 6.5h1 M7 17.5h1',
};
export function hinh(ten) {
  const ns = 'http://www.w3.org/2000/svg', svg = document.createElementNS(ns, 'svg'), path = document.createElementNS(ns, 'path');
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
  'Giáo viên chuẩn bị đề, mở kỳ thi và theo dõi bài làm. Học sinh vào phòng thi bằng số báo danh và mã kỳ thi.',
  'Nhập số báo danh trên phiếu dự thi và mã kỳ thi do thầy cô cung cấp. Đề sẽ tự mở khi đến giờ.',
];

export function cong({ than, tieuDe, moTa, huongDan, hocSinh = false, dangKy, dangNhap, dangMoKy = false,
  trenGitHub = false, docTen = true, doiVai = true }) {
  const ten = h('b', 'Khảo thí'), bao = h('section.tin-truong', { hidden: true }, h('h2', 'Thông báo'), h('p')),
    hoTro = h('p.ho-tro', { hidden: true });
  const dat = t => {
    ten.textContent = t.ten_truong || 'Khảo thí';
    bao.lastChild.textContent = t.thong_bao || ''; bao.hidden = !t.thong_bao;
    hoTro.textContent = t.ho_tro || ''; hoTro.hidden = !t.ho_tro;
    document.title = (hocSinh ? 'Học sinh vào thi' : 'Đăng nhập giáo viên') + ' · ' + ten.textContent;
  };
  const hs = trenGitHub ? new URL('../../hoc-sinh/', import.meta.url).href : '/hoc-sinh';
  const gv = trenGitHub ? new URL('../../', import.meta.url).href : '/giao-vien';
  const troGiup = () => xem('Hướng dẫn', huongDan);
  const gioiThieu = () => xem('Giới thiệu', [h('p', loiDan[0]), h('p', 'Nhà trường quản lý tài khoản, duyệt kỳ thi và tổng hợp điểm. Dữ liệu thi được lưu trên máy chủ của trường.')]);
  const nutVai = (noiDung, lop = '') => h('a' + lop, { href: hocSinh ? gv : hs }, noiDung);
  const doi = doiVai && !WEB;
  const so = hocSinh ? [['01', 'Nhập thông tin'], ['02', 'Vào phòng thi'], ['03', 'Làm và nộp bài']]
    : [['01', 'Soạn đề thi'], ['02', 'Tổ chức thi'], ['03', 'Chấm và trả điểm']];
  const khung = h('div.cong',
    h('header', h('div.gioi-han',
      h('div.hieu', h('i', hinh('sach')), h('span', ten, h('small', 'Hệ thống thi trực tuyến'))),
      h('nav', { 'aria-label': 'Điều hướng chính' },
        trenGitHub ? h('a.gioi-thieu', { href: new URL('../../gioi-thieu.html', import.meta.url).href }, 'Giới thiệu') : bam('Giới thiệu', gioiThieu, '.gioi-thieu'),
        bam('Hướng dẫn', troGiup, '.tro-giup'),
        !hocSinh && doi && nutVai('Học sinh', '.hs'),
        hocSinh ? doi && nutVai('Giáo viên', '.tim') : [bam('Đăng nhập', dangNhap, '.vien'), bam('Đăng ký', dangKy, '.tim')]))),
    h('main', h('div.gioi-han',
      h('div.loi-chao',
        h('span.nhan', hinh('sao'), hocSinh ? 'Cổng dự thi dành cho học sinh' : 'Nền tảng khảo thí trực tuyến'),
        h('h1', hocSinh ? 'Sẵn sàng cho' : 'Một nền tảng.', h('span', hocSinh ? 'kỳ thi của em.' : 'Trọn vẹn một kỳ thi.')),
        h('p', loiDan[+hocSinh]),
        h('ol.ba-buoc', so.map(([n, chu]) => h('li', h('b', { 'aria-hidden': 'true' }, n), chu))),
        h('div.tien-ich', h('span', hinh('khien'), hocSinh ? 'Tự động lưu bài' : 'Phân quyền tài khoản'), h('span', hinh('may'), 'Máy tính và điện thoại'))),
      h('section.than-cong', { 'aria-label': tieuDe },
        h('div.dau-the', h('i', hinh('mu')), h('div', h('h2', tieuDe), h('p', moTa))),
        !hocSinh && h('div.chon-muc', { role: 'group', 'aria-label': 'Tài khoản giáo viên' },
          bam('Đăng nhập', dangNhap, dangMoKy ? '' : '.chon'), bam('Đăng ký', dangKy, dangMoKy ? '.chon' : '')),
        bao, than, hoTro,
        doi && h('div.doi-vai', nutVai([hinh(hocSinh ? 'nguoi' : 'nhom'), hocSinh ? 'Giáo viên đăng nhập' : 'Học sinh vào thi']))))));
  if (docTen) { dat(truongDaNho()); docTruong().then(t => { if (khung.isConnected) dat(t); }); }
  return khung;
}

// Cùng hai ô cho trang chưa biết máy chủ và trang đã kết nối.
export function thongTinThi(sbd, ma) {
  const oSbd = h('input', { name: 'sbd', autocomplete: 'off', autocapitalize: 'characters', spellcheck: 'false', required: true,
    maxlength: 20, value: sbd, placeholder: 'Nhập số báo danh', pattern: '.*\\S.*' });
  const oMa = h('input.o-ma-ca', { name: 'ma_ca', autocomplete: 'off', inputmode: 'numeric', required: true, maxlength: 7,
    pattern: '[0-9]{6}', title: 'Mã kỳ thi gồm 6 chữ số', value: ma, placeholder: 'Nhập 6 chữ số', 'aria-describedby': 'ten-ca' });
  oMa.addEventListener('input', () => { oMa.value = oMa.value.replace(/\D/g, '').slice(0, 6); });
  const tenCa = h('p.ten-ca-thi', { id: 'ten-ca', role: 'status' });
  const cacO = [h('label.o', 'Số báo danh', oSbd), h('div', h('label.o', 'Mã kỳ thi', oMa), tenCa)];
  return { oSbd, oMa, tenCa, cacO };
}

export function congThi(mau, trenGitHub, docTen = true) {
  const huongDan = [h('p', 'Dùng liên kết thầy cô gửi hoặc địa chỉ máy chủ của trường. Mỗi mã kỳ thi gồm 6 chữ số và ứng với một ca thi.'),
    h('p', 'Kiểm tra đúng tên, môn và thời gian làm bài. Nếu được yêu cầu, nhập mã riêng in trên phiếu dự thi.'),
    h('p', 'Sau khi vào phòng, chờ đề tự mở. Nếu mất mạng, em cứ làm tiếp trên máy này. Bài sẽ tự gửi khi có mạng trở lại.')];
  return cong({ hocSinh: true, trenGitHub, docTen, tieuDe: 'Học sinh vào thi', moTa: 'Nhập thông tin trên phiếu dự thi', huongDan,
    than: [mau, h('p.phu-cong', bam('Hướng dẫn vào thi', () => xem('Trước khi vào thi', huongDan), '.nut-chu'),
      trenGitHub && [' · ', h('a', { href: '../thu/' }, 'Làm thử 5 câu')])] });
}
