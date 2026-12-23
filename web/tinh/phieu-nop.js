// Phiếu xác nhận nộp bài khổ A4 (Mẫu số 01), và trạm in: nhận từng bài vừa nộp rồi gửi lệnh in lần lượt.
import { $, h, thay, api, diem, gioGiay, gioPhut, ngay, congThuc, lam } from './chung.js';

const q = new URLSearchParams(location.search), ca = encodeURIComponent(q.get('ca') || ''), T = `/api/ca/${ca}/phieu-nop`;
const CACH = { tu_nop: 'Học sinh tự nộp', het_gio: 'Tự nộp khi hết giờ', giam_thi: 'Giám thị thu bài', tu_khoa: 'Khóa khi kết thúc ca thi' };
const chu = i => String.fromCharCode(65 + i);
const o = (a, b) => b && h('div', h('dt', a), h('dd', b));

// Bảng trắc nghiệm: đúng số câu của đề, mỗi hàng 10 câu, không kẻ ô thừa.
function bangTN(ds, co, coDung) {
  const khoi = [];
  for (let i = 0; i < ds.length; i += 10) khoi.push(ds.slice(i, i + 10));
  const hang = (ten, k, f) => h('tr', h('th', ten), k.map(c => h('td' + (ten === 'Câu' ? '.cau-so' : ''), f(c))));
  return khoi.map(k => h('table.luoi-tn', { style: `width:${24 + k.length * 15.4}mm` }, hang('Câu', k, c => c.so), hang('Em chọn', k, c => h('b', c.tra_loi || '–')),
    coDung && hang('Đáp án', k, c => c.dung), co && hang('Kết quả', k, c => c.diem >= c.toi && c.toi > 0 ? '✓' : '✗')));
}
const diemO = (c, co) => !co ? '' : c.diem == null ? 'chờ chấm' : `${diem(c.diem)}/${diem(c.toi)}`;
const tungY = (s, n, f) => Array.from({ length: n }, (_, i) => f(s?.[i], i)).join('  ');
const DOC = {
  DS: (s, n) => tungY(s, n, (x, i) => String.fromCharCode(97 + i) + '–' + ({ D: 'Đ', S: 'S' }[x] || '…')),
  GN: (s, n) => tungY(s, n, (x, i) => i + 1 + '–' + (x && x !== '-' ? x : '…')),
  TLN: s => (s || '').split('|').map(x => x.trim()).join(' hoặc '),
};

function bangKhac(ten, ds, co, coDung) {
  const coND = ds.some(c => c.nd), tay = ['TL', 'TH'].includes(ds[0].loai), doc = DOC[ds[0].loai] || (s => s);
  return [h('h3', ten), h('table.b-khac', h('thead', h('tr', h('th.so', 'Câu'), coND && h(tay ? 'th.nd-tay' : 'th', 'Nội dung'), h('th', tay ? (ds[0].loai === 'TH' ? 'Tệp đã nộp' : 'Bài làm') : 'Em trả lời'), coDung && !tay && h('th', 'Đáp án'), co && h('th.d', 'Điểm'))),
    h('tbody', ds.map(c => h('tr', h('td.so', c.so), coND && h('td.toan', { html: c.nd || '' }), h('td.bai', doc(c.tra_loi, c.so_y) || h('i', 'Bỏ trống'), c.nhan_xet && h('div.nx', 'Nhận xét: ' + c.nhan_xet)), coDung && !tay && h('td.toan', doc(c.dung, c.so_y)), co && h('td.d', diemO(c, co))))))];
}

export function toPhieu(d, b) {
  const theo = l => b.cau.filter(c => c.loai === l), tn = theo('TN'), co = b.co_diem, dung = d.in_dap_an && co;
  const daCham = tn.filter(c => c.diem >= c.toi && c.toi > 0).length;
  return h('article.to-a4',
    h('header', h('div.truong', d.truong || ''), h('div.mau-so', 'Mẫu số 01')),
    h('h1', 'PHIẾU XÁC NHẬN NỘP BÀI'), h('p.ky', [d.ten, d.mon && 'Môn: ' + d.mon, d.bat_dau && 'Ngày thi: ' + ngay(d.bat_dau)].filter(Boolean).join('  ·  ')),
    h('dl.tin', o('Họ và tên', b.ho_ten), o('Số báo danh', b.sbd), o('Lớp', b.lop), o('Ngày sinh', b.ngay_sinh), o('Phòng thi', b.phong), o('Mã đề', b.ma_de), o('Nộp bài lúc', gioGiay(b.nop_luc)), o('Cách nộp', CACH[b.nop_kieu])),
    tn.length > 0 && [h('h3', `Bảng đáp án trắc nghiệm (${tn.length} câu)`), bangTN(tn, co, dung)],
    [['DS', 'Đúng sai'], ['TLN', 'Trả lời ngắn'], ['GN', 'Ghép nối'], ['TL', 'Tự luận'], ['TH', 'Thực hành']].map(([l, t]) => theo(l).length > 0 && bangKhac(t, theo(l), co, dung)),
    h('div.ket-qua', co ? [
      h('div', h('span', 'Trắc nghiệm đúng'), h('b', `${daCham}/${tn.length} câu`)),
      h('div', h('span', 'Tổng điểm các câu'), h('b', `${diem(b.tho)}/${diem(b.toi)}`)),
      h('div.diem-cuoi', h('span', b.cho_cham ? 'Điểm tạm tính' : d.thang_10 ? 'Điểm (thang 10)' : 'Điểm'), h('b', diem(b.diem)), b.cho_cham > 0 && h('em', `Còn ${b.cho_cham} câu chờ giáo viên chấm`)),
    ] : h('div', h('span', 'Kết quả'), h('b', 'Chưa công bố'))),
    h('p.cam-ket', 'Em xác nhận các câu trả lời trên phiếu này đúng với bài em đã nộp.'),
    h('div.ky-ten', h('div', h('b', 'Học sinh'), h('i', '(Ký và ghi rõ họ tên)'), h('span', b.ho_ten)), h('div', h('b', 'Giám thị'), h('i', '(Ký và ghi rõ họ tên)'), h('span', d.giam_thi || ''))));
}

const veTo = async (noi, d, ds) => {
  thay(noi, ds.map(b => toPhieu(d, b)));
  noi.querySelectorAll('.toan').forEach(congThuc); // chỉ phần của đề; dấu $ trong bài học sinh giữ nguyên
  await document.fonts.ready;
  await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
};
const inNgay = () => new Promise(r => { const xong = () => { removeEventListener('afterprint', xong); clearTimeout(t); r(); }, t = setTimeout(xong, 120000); addEventListener('afterprint', xong); print(); });

async function inTay() {
  const d = await api(T + (q.get('tat_ca') ? '?tat_ca=1' : '?sbd=' + encodeURIComponent(q.get('sbd') || '')));
  const to = h('main.to-in');
  document.title = d.bai.length === 1 ? `Phiếu nộp bài ${d.bai[0].sbd}` : `Phiếu nộp bài, ${d.bai.length} em`;
  thay($('#goc'), h('header.dau', h('h1', d.bai.length === 1 ? `Phiếu nộp bài của ${d.bai[0].ho_ten}` : `Phiếu nộp bài, ${d.bai.length} em`), h('div.day', h('button.nut.chinh', { onclick: ev => lam(ev.target, async () => { await inNgay(); await api(T, { viec: 'da_in', sbd: d.bai.map(b => b.sbd) }); }) }, 'In'))), to);
  if (!d.bai.length) return thay(to, h('p.bao', 'Chưa có em nào nộp bài.'));
  await veTo(to, d, d.bai);
}

async function tram() {
  const to = h('main.to-in'), tt = h('p.tt-tram', { role: 'status' }), so = h('b', '0'), ds = h('ol.vua-in');
  let dung = false, dem = 0;
  const nut = h('button.nut', { onclick: () => { dung = !dung; nut.textContent = dung ? 'In tiếp' : 'Tạm dừng'; dat(dung ? 'Đang tạm dừng. Bài mới nộp vẫn được giữ lại, chờ in.' : 'Đang chờ bài nộp…'); } }, 'Tạm dừng');
  const dat = (s, loi) => { tt.textContent = s; tt.classList.toggle('loi', !!loi); };
  const ten = h('h1', 'Trạm in phiếu nộp bài');
  thay($('#goc'), h('section.tram', h('div.to.xep', ten, tt, h('p.dem-lon', so, ' phiếu đã gửi lệnh in từ khi mở trạm'), h('div.hang', nut), h('p.mo.nho', 'Để cửa sổ này mở và ở phía trước trong suốt ca thi. Mở thêm trạm in ở máy khác cũng không in trùng.'), ds)), to);
  document.title = 'Trạm in phiếu nộp bài';
  dat('Đang chờ bài nộp…');
  while (true) {
    let nghi = 2000;
    if (!dung) try {
      const d = await api(T, { viec: 'nhan' });
      ten.textContent = 'Trạm in, ' + d.ten;
      if (!d.tu_in) dat('Tự động in đang tắt. Bật ở bước Soạn đề, khung Phiếu xác nhận nộp bài.', true);
      else if (d.bai.length) {
        const b = d.bai[0];
        dat(`Đang in phiếu của ${b.ho_ten}, số báo danh ${b.sbd}` + (d.con ? `. Còn ${d.con} phiếu chờ.` : '.'));
        await veTo(to, d, [b]);
        await inNgay();
        so.textContent = ++dem;
        ds.prepend(h('li', `${gioPhut(Date.now())}  ${b.sbd}  ${b.ho_ten}`));
        while (ds.children.length > 12) ds.lastChild.remove();
        nghi = d.con ? 200 : 1000;
      } else dat(d.trang_thai === 'cho' ? 'Ca thi chưa bắt đầu. Trạm in tự chạy khi có bài nộp.' : 'Đang chờ bài nộp…');
    } catch (e) {
      if (e.ma === 401) return thay($('#goc'), h('main.giua', h('div.to.xep', h('h1', 'Trạm in cần đăng nhập'), h('p', 'Đăng nhập tài khoản giáo viên trong cửa sổ này, rồi mở lại trạm in từ bước Tổ chức thi hoặc chạy lại Tram-in.cmd.'), h('a.nut.chinh', { href: '/giao-vien' }, 'Đăng nhập'))));
      dat(e.message + ' Trạm in tự thử lại.', true); nghi = 4000;
    }
    await new Promise(r => setTimeout(r, nghi));
  }
}

try { await (q.get('tram') ? tram() : inTay()); }
catch (e) { thay($('#goc'), h('main.giua', h('div.to', h('p.bao.loi', e.message)))); }
