// Trang đăng nhập, đăng ký của web giáo viên: bên trái là tên hệ thống và thông báo, bên phải là biểu mẫu.
import { h, truongDaNho, docTruong } from './chung.js';

export function congGv(than, ghiChu) {
  const ten = h('b'), bao = h('section', { hidden: true }, h('h2', 'Thông báo'), h('p.chu-bao')), hoTro = h('p', { hidden: true });
  const dat = t => {
    ten.textContent = t.ten_truong || 'Hệ thống thi';
    bao.lastChild.textContent = t.thong_bao || ''; bao.hidden = !t.thong_bao;
    hoTro.replaceChildren('Cần hỗ trợ: ', h('b', t.ho_tro || '')); hoTro.hidden = !t.ho_tro;
    document.title = 'Web giáo viên' + (t.ten_truong ? ', ' + t.ten_truong : '');
  };
  dat(truongDaNho()); docTruong().then(dat);
  return h('div.vao-gv', h('header', h('i', { 'aria-hidden': 'true' }), h('span', ten, h('span', 'Web giáo viên'))), h('main', h('div', than)), h('aside', bao, ghiChu, hoTro));
}
