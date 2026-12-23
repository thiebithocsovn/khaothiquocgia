// Hộp soạn một câu hỏi: đủ sáu loại, có công thức và hình. Nội dung chỉ gồm chữ và sáu thẻ định dạng.
import { h, thay, congThuc } from './chung.js';

export const LOAI = {
  TN: ['Nhiều lựa chọn', 0.25], DS: ['Đúng/Sai', 1], TLN: ['Trả lời ngắn', 0.5],
  GN: ['Ghép nối', 1], TL: ['Tự luận', 1], TH: ['Thực hành', 2],
};
const CHU = 'ABCDEFGHIJKL';

const THE = { B: 'b', STRONG: 'b', I: 'i', EM: 'i', U: 'u', SUP: 'sup', SUB: 'sub' };
const thoat = s => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

// Đọc ô soạn thảo ra HTML gọn. Máy chủ còn làm sạch lại lần nữa.
export function gonHTML(goc) {
  const di = n => {
    let s = '';
    for (const c of n.childNodes) {
      if (c.nodeType === 3) { s += thoat(c.data.replace(/\u00a0/g, ' ')); continue; }
      if (c.nodeType !== 1) continue;
      if (c.tagName === 'BR') { s += '<br>'; continue; }
      const trong = di(c);
      if (/^(DIV|P|LI)$/.test(c.tagName)) s += (s && !s.endsWith('<br>') ? '<br>' : '') + trong;
      else s += THE[c.tagName] && trong ? `<${THE[c.tagName]}>${trong}</${THE[c.tagName]}>` : trong;
    }
    return s;
  };
  return di(goc).replace(/^(<br>|\s)+|(<br>|\s)+$/g, '');
}

// Thu hình về khung vừa đủ nét, để đề không nặng khi cả trường cùng tải.
export async function docHinh(tep, rong = 1400) {
  if (!/^image\/(png|jpeg|gif|webp|bmp)$/.test(tep.type)) throw new Error('Chọn hình PNG hoặc JPG.');
  const url = URL.createObjectURL(tep);
  try {
    const i = new Image(); i.src = url;
    try { await i.decode(); } catch { throw new Error('Hình này không mở được.'); }
    const tl = Math.min(1, rong / Math.max(i.naturalWidth, i.naturalHeight));
    if (tl === 1 && tep.size < 5e5 && /png|jpeg/.test(tep.type)) return await new Promise(r => { const d = new FileReader(); d.onload = () => r(d.result); d.readAsDataURL(tep); });
    const c = document.createElement('canvas');
    c.width = Math.max(1, Math.round(i.naturalWidth * tl)); c.height = Math.max(1, Math.round(i.naturalHeight * tl));
    const v = c.getContext('2d'); v.fillStyle = '#fff'; v.fillRect(0, 0, c.width, c.height); v.drawImage(i, 0, 0, c.width, c.height);
    const png = c.toDataURL('image/png');
    return png.length < 7e5 ? png : c.toDataURL('image/jpeg', .86);
  } finally { URL.revokeObjectURL(url); }
}

// Ô soạn có định dạng. Trả về phần tử kèm doc() và hinh.
function oSoan({ nd = '', anh = '', nhan, to, coHinh = true, doi }) {
  const o = h('div.o-soan' + (to ? '.to-hon' : ''), { contenteditable: 'true', role: 'textbox', 'aria-multiline': 'true', 'aria-label': nhan, spellcheck: 'false', html: nd });
  const xem = h('div.xem-truoc', { hidden: true }), khungHinh = h('div.khung-hinh', { hidden: true });
  const loi = h('p.loi-o', { hidden: true, role: 'alert' });
  let hinh = anh, hen;
  const veHinh = () => { khungHinh.hidden = !hinh; thay(khungHinh, hinh && [h('img', { src: hinh, alt: 'Hình đã chọn' }), h('button.nut.gon', { type: 'button', onclick: () => { hinh = ''; veHinh(); doi?.(); } }, 'Bỏ hình')]); };
  const veXem = () => { clearTimeout(hen); hen = setTimeout(() => { const s = gonHTML(o); xem.hidden = !/\$[^$]+\$/.test(s); if (!xem.hidden) congThuc(thay(xem, h('span.mo.nho', 'Học sinh thấy: '), h('span', { html: s }))); }, 250); };
  const nhanHinh = async t => { loi.hidden = true; try { hinh = await docHinh(t, to ? 1400 : 700); veHinh(); doi?.(); } catch (e) { loi.textContent = e.message; loi.hidden = false; } };
  const lenh = (l, v) => { o.focus(); document.execCommand(l, false, v); };
  o.addEventListener('input', () => { veXem(); doi?.(); });
  o.addEventListener('keydown', ev => { if (ev.key === 'Enter' && !ev.ctrlKey) { ev.preventDefault(); document.execCommand('insertLineBreak'); } });
  o.addEventListener('paste', ev => {
    ev.preventDefault();
    const t = coHinh && [...ev.clipboardData.files].find(f => f.type.startsWith('image/'));
    if (t) nhanHinh(t); else document.execCommand('insertText', false, ev.clipboardData.getData('text/plain'));
  });
  o.addEventListener('drop', ev => ev.preventDefault());
  const nut = (chu, ten, viec, lop = '') => h('button' + lop, { type: 'button', title: ten, 'aria-label': ten, onmousedown: ev => ev.preventDefault(), onclick: viec }, chu);
  const chonHinh = () => { const i = h('input', { type: 'file', accept: 'image/png,image/jpeg,image/gif,image/webp', onchange: () => i.files[0] && nhanHinh(i.files[0]) }); i.click(); };
  const congCu = h('div.cong-cu', { role: 'toolbar', 'aria-label': 'Định dạng ' + nhan.toLowerCase() },
    nut(h('b', 'B'), 'Đậm', () => lenh('bold')), nut(h('i', 'I'), 'Nghiêng', () => lenh('italic')), nut(h('u', 'U'), 'Gạch chân', () => lenh('underline')),
    nut(['x', h('sup', '2')], 'Chỉ số trên', () => lenh('superscript')), nut(['x', h('sub', '2')], 'Chỉ số dưới', () => lenh('subscript')),
    nut('Công thức', 'Chèn công thức LaTeX giữa hai dấu $', () => { const s = String(getSelection()); lenh('insertText', '$' + (s || 'x^2') + '$'); }, '.chu'),
    coHinh && nut('Hình', 'Chèn hình', chonHinh, '.chu'));
  veHinh(); veXem();
  const e = h('div.khoi-soan', congCu, o, loi, khungHinh, xem);
  return Object.assign(e, { doc: () => ({ nd: gonHTML(o), ...(hinh && { anh: hinh }) }), trong: () => !gonHTML(o) && !hinh, nham: () => o.focus() });
}

/**
 * Mở hộp soạn. luu(câu) ném lỗi thì hộp vẫn mở. Trả về khi hộp đóng.
 * cau: câu cần sửa, hoặc null để thêm mới theo loai.
 */
export function moSoanCau({ loai, cau, luu }) {
  return new Promise(tra => {
    let daDoi = false, ep = false, goc = cau;
    const doi = () => { daDoi = true; };
    const ten = LOAI[loai][0], c = cau || {};
    const nd = oSoan({ nd: c.nd, anh: c.anh, nhan: 'Nội dung câu hỏi', to: true, doi });
    const diem = h('input', { type: 'number', min: .25, max: 100, step: .25, required: true, value: c.diem || LOAI[loai][1], oninput: doi });
    const nhom = h('input', { value: c.nhom || '', maxlength: 60, oninput: doi }), dan = oSoan({ nd: c.dan, nhan: 'Đoạn dẫn', coHinh: false, doi });
    const khongDao = h('input', { type: 'checkbox', checked: !!c.khong_dao, onchange: doi });
    const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
    const rieng = h('div.xep');
    let doc = () => ({}); // phần riêng của từng loại câu
    const them = (chu, viec) => h('button.nut.gon', { type: 'button', onclick: () => { doi(); viec(); } }, '+ ' + chu);
    const bo = (viec, ten) => h('button.bo-dong', { type: 'button', title: ten, 'aria-label': ten, onclick: () => { doi(); viec(); } }, '×');

    // Danh sách dòng thêm bớt được, dùng cho phương án, ý đúng sai và cặp ghép nối.
    function dsDong(dau, it, nhieu, tao) {
      const ds = dau.map(tao), khung = h('div.ds-dong');
      const ve = () => thay(khung, ds.map((x, i) => h('div.dong-soan', x.phan(i), ds.length > it && bo(() => { ds.splice(i, 1); ve(); }, 'Bỏ dòng ' + (i + 1)))));
      ve();
      return { ds, khung, ve, them: x => { if (ds.length < nhieu) { ds.push(tao(x)); ve(); ds.at(-1).nham?.(); } } };
    }

    if (loai === 'TN') {
      let dung = c.dap_an ? CHU.indexOf(c.dap_an) : -1;
      const ten = 'dung' + Math.random();
      const g = dsDong(c.pa || [{}, {}, {}, {}], 2, 8, p => { const o = oSoan({ ...p, nhan: 'Phương án', doi }), r = h('input', { type: 'radio', name: ten, 'aria-label': 'Phương án này đúng', onchange: doi }); return { o, r, nham: o.nham, phan: i => [h('label.chon-dung', r, h('b', CHU[i])), o] }; });
      if (dung >= 0 && g.ds[dung]) g.ds[dung].r.checked = true;
      thay(rieng, h('div', h('h3', 'Phương án'), h('p.mo.nho', 'Chọn nút tròn ở phương án đúng.')), g.khung, h('div.hang', them('Thêm phương án', () => g.them({})), h('label.hang', khongDao, 'Giữ nguyên thứ tự phương án khi trộn')));
      doc = () => {
        const i = g.ds.findIndex(x => x.r.checked);
        if (g.ds.some(x => x.o.trong())) throw new Error('Còn phương án để trống. Điền nội dung hoặc bỏ dòng đó.');
        if (i < 0) throw new Error('Chưa chọn phương án đúng.');
        return { pa: g.ds.map(x => x.o.doc()), dap_an: CHU[i], khong_dao: khongDao.checked };
      };
    } else if (loai === 'DS') {
      const g = dsDong((c.pa || [{}, {}, {}, {}]).map((p, i) => ({ ...p, d: c.dap_an?.[i] })), 2, 8, p => {
        const o = oSoan({ ...p, nhan: 'Ý', doi }), s = h('select', { 'aria-label': 'Đúng hay sai', onchange: doi }, h('option', { value: '' }, 'Chọn'), h('option', { value: 'D', selected: p.d === 'D' }, 'Đúng'), h('option', { value: 'S', selected: p.d === 'S' }, 'Sai'));
        return { o, s, nham: o.nham, phan: i => [h('b.chu-y', String.fromCharCode(97 + i) + ')'), o, s] };
      });
      thay(rieng, h('h3', 'Các ý đúng sai'), g.khung, h('div.hang', them('Thêm ý', () => g.them({})), h('label.hang', khongDao, 'Giữ nguyên thứ tự các ý khi trộn')), h('p.mo.nho', 'Câu bốn ý: đúng 1 ý được 10% điểm của câu, 2 ý 25%, 3 ý 50%, 4 ý 100%.'));
      doc = () => {
        if (g.ds.some(x => x.o.trong())) throw new Error('Còn ý để trống. Điền nội dung hoặc bỏ dòng đó.');
        if (g.ds.some(x => !x.s.value)) throw new Error('Chọn Đúng hoặc Sai cho từng ý.');
        return { pa: g.ds.map(x => x.o.doc()), dap_an: g.ds.map(x => x.s.value).join(''), khong_dao: khongDao.checked };
      };
    } else if (loai === 'TLN') {
      const da = h('input', { value: c.dap_an || '', maxlength: 300, required: true, autocomplete: 'off', oninput: doi });
      thay(rieng, h('label.o', 'Đáp án', da, h('small', 'Chấp nhận nhiều cách viết thì ngăn bằng dấu |, ví dụ: Hà Nội | Thủ đô Hà Nội. Số thập phân viết 2,5 hay 2.5 đều được.')));
      doc = () => ({ dap_an: da.value });
    } else if (loai === 'GN') {
      const p = c.phai || [], vt = [...(c.dap_an || '')].map(x => CHU.indexOf(x));
      const cap = c.pa ? c.pa.map((t, i) => ({ t, p: p[vt[i]] || {} })) : [{}, {}, {}];
      const g = dsDong(cap, 2, 10, x => { const t = oSoan({ ...x.t, nhan: 'Cột trái', doi }), q = oSoan({ ...x.p, nhan: 'Cột phải', doi }); return { t, q, nham: t.nham, phan: i => [h('b.chu-y', i + 1), t, h('span.noi', { 'aria-hidden': 'true' }, '→'), q] }; });
      const nhieu = dsDong(p.filter((_, i) => !vt.includes(i)), 0, 6, x => { const o = oSoan({ ...x, nhan: 'Ý nhiễu', doi }); return { o, nham: o.nham, phan: () => [h('b.chu-y', '•'), o] }; });
      thay(rieng, h('div', h('h3', 'Các cặp đúng'), h('p.mo.nho', 'Mỗi dòng là một cặp đúng. Khi thi, cả hai cột được đảo. Điểm chia đều cho từng cặp.')), g.khung, h('div', them('Thêm cặp', () => g.them({}))),
        h('h3', 'Ý nhiễu ở cột phải'), nhieu.khung, h('div', them('Thêm ý nhiễu', () => nhieu.them({}))));
      doc = () => {
        if (g.ds.some(x => x.t.trong() || x.q.trong())) throw new Error('Còn cặp thiếu một vế. Điền đủ hai vế hoặc bỏ dòng đó.');
        if (g.ds.length + nhieu.ds.length > 12) throw new Error('Cột phải có nhiều nhất 12 ý, tính cả ý nhiễu.');
        return { pa: g.ds.map(x => x.t.doc()), phai: [...g.ds.map(x => x.q.doc()), ...nhieu.ds.filter(x => !x.o.trong()).map(x => x.o.doc())], dap_an: CHU.slice(0, g.ds.length) };
      };
    } else {
      const da = h('textarea', { rows: 4, maxlength: 4000, value: c.dap_an || '', oninput: doi });
      thay(rieng, h('label.o', 'Hướng dẫn chấm', da, h('small', 'Học sinh không thấy phần này. Giáo viên chấm ở bước Kết quả, theo bước 0,25 điểm.')),
        loai === 'TH' && h('p.bao', 'Học sinh làm trên máy rồi nộp tệp ngay trong bài thi: nhiều nhất 5 tệp mỗi câu, mỗi tệp tới 10 MB. Vì phải mở phần mềm khác, ca thi có câu thực hành không giữ toàn màn hình và không báo rời màn hình.'));
      doc = () => ({ dap_an: da.value });
    }

    const nutLuu = h('button.nut.chinh', { type: 'submit', value: 'luu' }, 'Lưu câu hỏi');
    const nutTiep = !cau && h('button.nut', { type: 'submit', value: 'tiep' }, 'Lưu và thêm câu nữa');
    const dong = k => { d.close(); tra(k); };
    const thoi = () => { if (!daDoi) return dong(null); hoi.hidden = false; hoi.querySelector('button').focus(); };
    const hoi = h('div.bao.canh.hang', { hidden: true, role: 'alert' }, 'Câu này chưa lưu.', h('button.nut.gon', { type: 'button', onclick: () => dong(null) }, 'Bỏ, không lưu'), h('button.nut.gon', { type: 'button', onclick: () => { hoi.hidden = true; } }, 'Soạn tiếp'));
    const d = h('dialog.rong.hop-soan', { 'aria-label': cau ? `Sửa câu ${cau.so}` : 'Thêm câu ' + ten.toLowerCase() },
      h('form', { onsubmit: async ev => {
        ev.preventDefault();
        const tiep = ev.submitter?.value === 'tiep';
        loi.hidden = true;
        try {
          if (nd.trong()) throw new Error('Chưa có nội dung câu hỏi.');
          const x = { ...(goc && { id: goc.id, lan: goc.lan }), loai, nhom: nhom.value, dan: dan.doc().nd, ...nd.doc(), ...doc(), diem: +diem.value };
          nutLuu.disabled = true; if (nutTiep) nutTiep.disabled = true;
          await luu(x, ep);
          dong({ tiep });
        } catch (e) {
          loi.textContent = e.message;
          // Cửa sổ khác vừa đổi câu này: để người soạn quyết định, không ghi đè im lặng.
          if (e.k?.ly_do === 'da_sua') { ep = true; loi.textContent = 'Câu này vừa được sửa ở cửa sổ khác. Bấm “Lưu câu hỏi” lần nữa để dùng bản đang mở ở đây, hoặc bấm “Thôi” để giữ bản kia.'; }
          if (e.k?.ly_do === 'da_xoa') { goc = null; loi.textContent = 'Câu này vừa bị xóa ở cửa sổ khác. Bấm “Lưu câu hỏi” lần nữa để thêm lại vào cuối đề.'; }
          loi.hidden = false; loi.scrollIntoView({ block: 'nearest' });
        }
        nutLuu.disabled = false; if (nutTiep) nutTiep.disabled = false;
      } },
      h('div.tieu', h('h2', cau ? `Sửa câu ${cau.so}, ${ten.toLowerCase()}` : 'Thêm câu ' + ten.toLowerCase()), h('label.o.o-diem', 'Điểm', diem)),
      h('div', h('h3', 'Nội dung'), nd), rieng,
      h('details', { open: !!(c.nhom || c.dan) }, h('summary', 'Đoạn dẫn dùng chung cho nhiều câu'), h('div.xep', h('label.o', 'Tên nhóm', nhom, h('small', 'Các câu cùng tên nhóm luôn đi liền nhau khi trộn đề.')), h('div', h('h3', 'Đoạn dẫn'), dan))),
      loi, hoi, h('div.cuoi', h('button.nut', { type: 'button', onclick: thoi }, 'Thôi'), nutTiep, nutLuu)));
    d.addEventListener('cancel', ev => { ev.preventDefault(); thoi(); });
    d.addEventListener('close', () => d.remove());
    document.body.append(d);
    d.showModal();
    nd.nham();
  });
}
