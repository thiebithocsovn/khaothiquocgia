// Chấm tự luận và thực hành theo từng câu, phiếu nộp bài, và khung bật trạm in.
import { h, thay, api, diem, congThuc, gioGiay, WEB } from './chung.js';

const co = n => n < 1024 * 1024 ? Math.max(1, Math.round(n / 1024)) + ' KB' : (n / 1048576).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) + ' MB';

/** Vẽ khung chấm tay vào noi. Trả về số bài còn chờ, hoặc -1 khi đề không có câu chấm tay. */
export async function veChamTay(noi, { id, doi }) {
  const ds = await api(`/api/ca/${id}/cham-tay`);
  if (!ds.length) return -1;
  const conCho = x => x.bai.filter(b => b.diem == null).length, tongCho = () => ds.reduce((s, x) => s + conCho(x), 0);
  let chon = Math.max(0, ds.findIndex(conCho)), chiCho = false, anTen = false;
  const dau = h('div.chon-cau', { role: 'tablist', 'aria-label': 'Câu cần chấm' }), than = h('div'), tinh = h('span.mo');

  function veDau() {
    const n = tongCho();
    tinh.textContent = n ? `Còn ${n} bài chờ chấm` : 'Đã chấm hết các bài đã nộp';
    thay(dau, ds.map((x, i) => h('button', { type: 'button', role: 'tab', 'aria-selected': String(i === chon), onclick: () => { chon = i; veDau(); ve(); } }, `Câu ${x.goc}`, h('small', conCho(x) ? `còn ${conCho(x)}/${x.bai.length}` : 'xong'))));
  }

  function theBai(x, b) {
    const oDiem = h('input', { type: 'number', min: 0, max: x.diem, step: .25, value: b.diem ?? '', 'aria-label': `Điểm của ${b.ho_ten}`, inputmode: 'decimal' });
    const oNX = h('input', { value: b.nhan_xet, maxlength: 500, placeholder: 'Nhận xét, in trên phiếu', 'aria-label': `Nhận xét cho ${b.ho_ten}` });
    const tt = h('span.tt-luu', { role: 'status' }, b.diem != null && 'Đã chấm');
    if (b.diem != null) tt.classList.add('duoc');
    let lan = 0;
    const luu = async () => {
      if (!oDiem.checkValidity()) { tt.className = 'tt-luu hong'; tt.textContent = `Điểm từ 0 đến ${diem(x.diem)}, theo bước 0,25`; return; }
      const v = oDiem.value === '' ? null : +oDiem.value;
      if (v === (b.diem ?? null) && oNX.value === b.nhan_xet) return;
      const so = ++lan; tt.className = 'tt-luu'; tt.textContent = 'Đang lưu…';
      try {
        await api(`/api/ca/${id}/cham-tay`, { sbd: b.sbd, c: b.c, diem: v, nhan_xet: oNX.value });
        b.diem = v; b.nhan_xet = oNX.value;
        if (so === lan) { tt.className = 'tt-luu duoc'; tt.textContent = v == null ? 'Đã xóa điểm' : 'Đã lưu'; }
        veDau(); doi?.();
      } catch (e) { tt.className = 'tt-luu hong'; tt.textContent = e.message; }
    };
    oDiem.addEventListener('change', luu); oNX.addEventListener('change', luu);
    const sang = ev => { if (ev.key !== 'Enter') return; ev.preventDefault(); ev.target.blur(); the.nextElementSibling?.querySelector('input[type=number]')?.focus(); };
    oDiem.addEventListener('keydown', sang); oNX.addEventListener('keydown', sang);
    const nhanh = v => h('button.nut-nho', { type: 'button', onclick: () => { oDiem.value = v; luu(); } }, diem(v));
    const giua = Math.round(x.diem * 2) / 4;
    const the = h('article.bai-tay', h('header', h('b', anTen ? 'Bài ' + (x.bai.indexOf(b) + 1) : `${b.sbd} · ${b.ho_ten}`), !anTen && b.lop && h('span.mo', b.lop), tt),
      x.loai === 'TH' ? h('ul.ds-tep', b.tep.map(t => h('li', h('a', { href: `/api/ca/${id}/tep/${t.id}` }, t.ten), h('span.mo.nho', co(t.co))))) : h('div.bai-viet', b.tra_loi),
      h('div.cho-diem', h('label', 'Điểm ', oDiem, ` / ${diem(x.diem)}`), h('span.nhanh', nhanh(0), giua > 0 && giua < x.diem && nhanh(giua), nhanh(x.diem)), oNX));
    return the;
  }
  function ve() {
    const x = ds[chon], bai = chiCho ? x.bai.filter(b => b.diem == null) : x.bai;
    thay(than, congThuc(h('div.de-tay', h('div', { html: x.nd }), x.anh && h('img', { src: x.anh, alt: 'Hình của câu' }), h('p.huong-dan', h('b', 'Hướng dẫn chấm: '), x.huong_dan || 'chưa có'))),
      x.bo_trong > 0 && h('p.mo.nho', `${x.bo_trong} em không làm câu này, tự nhận 0 điểm.`),
      bai.length ? h('div.ds-bai-tay', bai.map(b => theBai(x, b))) : h('p.bao', x.bai.length ? 'Câu này đã chấm hết.' : 'Chưa có bài nào làm câu này.'));
  }
  const hop = (chu, viec) => h('label.danh', h('input', { type: 'checkbox', onchange: ev => { viec(ev.target.checked); ve(); } }), h('span', chu));
  thay(noi, h('section.to.xep', h('div.tieu', h('h2', 'Chấm tự luận, thực hành'), tinh), h('p.mo.nho', 'Số câu theo bước Soạn đề. Mỗi câu gom bài của mọi mã đề, chấm lần lượt từng em.'), dau, h('div.hang', hop('Chỉ hiện bài chưa chấm', v => { chiCho = v; }), hop('Ẩn họ tên khi chấm', v => { anTen = v; })), than));
  veDau(); ve();
  return tongCho();
}

/** Bảng các bài đã nộp khi ca chưa chấm: xem phiếu nào đã in, in lại phiếu nào. */
export function bangPhieu(id, ds) {
  const nop = ds.filter(x => x.nop_luc).sort((a, b) => b.nop_luc - a.nop_luc);
  return h('section.to.xep', h('div.tieu', h('h2', 'Phiếu nộp bài'), nop.length > 0 && h('a.nut', { href: `/phieu-nop?ca=${id}&tat_ca=1`, target: '_blank' }, `In tất cả ${nop.length} phiếu`)),
    nop.length ? h('div.cuon', { style: 'max-height:62vh;overflow:auto' }, h('table.b.dinh', h('thead', h('tr', ['SBD', 'Họ và tên', 'Lớp', 'Nộp lúc', 'Phiếu', ''].map(x => h('th', x)))), h('tbody', nop.map(x => h('tr', h('td.so', x.sbd), h('td', x.ho_ten), h('td', x.lop), h('td.so', gioGiay(x.nop_luc)), h('td', daIn(x)), h('td', linkPhieu(id, x))))))) : h('p', 'Chưa có em nào nộp bài.'));
}
const daIn = x => x.in_luc >= x.nop_luc ? 'Đã in lúc ' + gioGiay(x.in_luc) : 'Chưa in';
export const linkPhieu = (id, x) => x.nop_luc > 0 && h('a', { href: `/phieu-nop?ca=${id}&sbd=${encodeURIComponent(x.sbd)}`, target: '_blank' }, x.in_luc >= x.nop_luc ? 'In lại' : 'In phiếu');

/** Khung bật trạm in ở bước Tổ chức thi. */
export function dungTramIn(id, tuIn) {
  return h('section.to.xep', h('h2', 'Trạm in phiếu nộp bài'),
    h('p', tuIn ? 'Mở trạm in trên máy nối máy in và để cửa sổ đó mở suốt ca thi. Em nào nộp bài thì phiếu của em được in ngay, lần lượt từng phiếu.' : 'Tự động in đang tắt. Bật ở bước Soạn đề, khung Phiếu xác nhận nộp bài. Vẫn in tay được ở bước Kết quả.'),
    tuIn && h('div.hang', h('a.nut.gon.chinh', { href: `/phieu-nop?ca=${id}&tram=1`, target: '_blank' }, 'Mở trạm in'), !WEB && h('a.nut.gon', { href: `/api/ca/${id}/tram-in.cmd` }, 'Tải lệnh in thẳng')),
    tuIn && !WEB && h('p.mo.nho', '“Mở trạm in” sẽ hỏi xác nhận từng phiếu. Muốn in thẳng không hỏi thì tải Tram-in.cmd, bấm đúp để chạy và đăng nhập một lần trong cửa sổ vừa mở.'));
}
