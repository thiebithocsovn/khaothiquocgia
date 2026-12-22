// Trang vào thi của học sinh: tên trường, một tờ phiếu trắng, thông báo, dòng hỗ trợ.
// Web giáo viên có khung riêng ở cong-gv.js; hai bên không dẫn sang nhau.
import { h, truongDaNho, docTruong } from './chung.js';

// than: nội dung chính. ghiChu: phần bên cạnh, dưới thông báo của trường.
export function cong(than, ghiChu) {
  const ten = h('b'), dong = h('span'), bao = h('section', { hidden: true }, h('h2', 'Thông báo'), h('p.chu-bao')), hoTro = h('footer', { hidden: true });
  const dat = t => {
    ten.textContent = t.ten_truong || 'Thi trên máy tính';
    dong.textContent = t.ten_truong ? 'Thi trên máy tính' : ''; dong.hidden = !t.ten_truong;
    bao.lastChild.textContent = t.thong_bao || ''; bao.hidden = !t.thong_bao;
    hoTro.replaceChildren('Cần hỗ trợ: ', h('b', t.ho_tro || '')); hoTro.hidden = !t.ho_tro;
    document.title = 'Học sinh vào thi' + (t.ten_truong ? ', ' + t.ten_truong : '');
  };
  dat(truongDaNho()); docTruong().then(dat);
  return h('div.cong', h('header', h('span.hieu', h('i', { 'aria-hidden': 'true' }), h('span', ten, dong))),
    h('main', h('div.the-cong', h('div.than-cong', than), h('aside', bao, ghiChu))), hoTro);
}
