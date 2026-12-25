// Biên bản tổng hợp kết quả kỳ thi, khổ A4 (Tệp này chỉ trình bày; điểm lấy từ bài đã chấm trên máy chủ).
// ?ca=mã,mã: mỗi kỳ thi một biên bản, các lớp thi chung một đề gộp vào một bản hoặc tách từng lớp. Thêm &gop=1: nhiều môn vào một bảng.
import { $, h, thay, api, diem, gioPhut, ngay } from './chung.js';

const q = new URLSearchParams(location.search), ca = q.get('ca') || '', gop = q.get('gop') === '1';
const soLop = (a, b) => (a || '').localeCompare(b || '', 'vi', { numeric: true });
const tenGon = s => s.trim().replace(/\s+/g, ' ').replace(/^(kỳ|kì|ca) thi /i, '');
const tieuDe = ten => ('BIÊN BẢN TỔNG HỢP KẾT QUẢ KỲ THI ' + tenGon(ten).toLocaleUpperCase('vi')).trim();
const phanTram = (n, t) => t ? diem(Math.round(1000 * n / t) / 10) + '%' : '';

// Một tờ: { truong, ten, dong: các dòng thông tin, cot: tên cột điểm, em: [{…, diem: [], vang: []}], giamThi, thang10 }
function to(b, ten) {
  const em = b.em, mot = b.cot.length === 1, coNgay = em.some(e => e.ngay_sinh), coMa = mot && em.some(e => e.ma_de), nhieuLop = new Set(em.map(e => e.lop)).size > 1;
  const duThi = em.filter(e => e.diem.some((x, i) => x != null && !e.vang[i])), co = duThi.flatMap(e => mot ? [e.diem[0]] : []), cho = em.filter(e => e.cho_cham).length;
  const BAC = [['Từ 8,0 đến 10', x => x >= 8], ['Từ 6,5 đến dưới 8,0', x => x >= 6.5 && x < 8], ['Từ 5,0 đến dưới 6,5', x => x >= 5 && x < 6.5], ['Dưới 5,0', x => x < 5]];
  const ghiChu = e => [mot && e.vang[0] && 'Vắng', e.cho_cham && `Còn ${e.cho_cham} câu chờ chấm`].filter(Boolean).join(', ');
  const tb = ds => ds.length ? diem(Math.round(100 * ds.reduce((s, x) => s + x, 0) / ds.length) / 100) : '';
  return h('article.to-bb',
    h('header', h('div', h('span.truong', b.truong || 'Trường ....................................')), h('div', h('span', 'CỘNG HÒA XÃ HỘI CHỦ NGHĨA VIỆT NAM'), h('span.gach', 'Độc lập - Tự do - Hạnh phúc'))),
    h('h1', tieuDe(ten)),
    h('div.thong-tin', b.dong.filter(d => d[1]).map(([a, c]) => h('p', a + ': ', h('b', c)))),
    h('p', 'Số học sinh trong danh sách: ', h('b', em.length), '. Dự thi: ', h('b', duThi.length), '. Vắng: ', h('b', em.length - duThi.length), '.'),
    cho > 0 && h('p', h('b', `Điểm tạm tính: còn ${cho} em có câu tự luận hoặc thực hành chưa chấm xong.`)),
    h('table', h('thead', h('tr', h('th', 'STT'), h('th', 'SBD'), h('th', 'Họ và tên'), coNgay && h('th', 'Ngày sinh'), nhieuLop && h('th', 'Lớp'), coMa && h('th', 'Mã đề'), b.cot.map(c => h('th', c)), !mot && h('th', 'Tổng điểm'), h('th', 'Ghi chú'))),
      h('tbody', em.map((e, i) => h('tr', h('td.g', i + 1), h('td.g', e.sbd), h('td', e.ho_ten), coNgay && h('td.g', e.ngay_sinh), nhieuLop && h('td.g', e.lop), coMa && h('td.g', e.vang[0] ? '' : e.ma_de), b.cot.map((_, k) => h('td.g.diem', e.vang[k] ? (mot ? '' : 'Vắng') : e.diem[k] == null ? '' : diem(e.diem[k]))), !mot && h('td.g.diem', e.so_bai ? diem(e.tong) : ''), h('td', ghiChu(e)))))),
    h('div.cuoi', mot && co.length > 0 && [h('h2', 'Kết quả chung'), h('p', 'Điểm trung bình: ', h('b', tb(co)), '. Cao nhất: ', h('b', diem(Math.max(...co))), '. Thấp nhất: ', h('b', diem(Math.min(...co))), '.'),
      b.thang10 && h('table.gop-diem', h('thead', h('tr', h('th', 'Mức điểm'), BAC.map(x => h('th', x[0])))), h('tbody', h('tr', h('th', 'Số em'), BAC.map(x => h('td', co.filter(x[1]).length))), h('tr', h('th', 'Tỉ lệ'), BAC.map(x => h('td', phanTram(co.filter(x[1]).length, co.length))))))],
    !mot && [h('h2', 'Điểm trung bình từng môn'), h('p', b.cot.map((c, k) => { const ds = em.filter(e => e.diem[k] != null && !e.vang[k]).map(e => e.diem[k]); return `${c}: ${tb(ds) || 'chưa có'}`; }).join('.  ') + '.')],
    h('p.ngay-lap', '............................., ngày ........ tháng ........ năm ............'),
    h('div.ky-ten', [['Giám thị', b.giamThi], ['Người lập biên bản'], ['Thủ trưởng đơn vị']].map(([v, t]) => h('div', h('b', v), h('i', '(Ký, ghi rõ họ tên)'), h('span', t || ''))))));
}

async function tai() {
  if (gop) {
    const d = await api('/api/gv/tong-hop?ca=' + encodeURIComponent(ca)), truong = [...new Set(d.ca.map(c => c.ten_truong))], ten = new Set(d.ca.map(c => c.ten));
    const trungMon = new Set(d.ca.map(c => c.mon)).size < d.ca.length;
    return { ten: ten.size === 1 ? [...ten][0] : '', nhom: truong.map(t => ({ truong: t, cot: d.ca.map(c => (trungMon ? c.ten : c.mon) || c.ten), dong: [['Môn thi', d.ca.map(c => c.mon).filter((m, i, a) => m && a.indexOf(m) === i).join(', ')]], em: d.em.filter(e => e.ten_truong === t) })) };
  }
  const ds = await api('/api/gv/bien-ban?ca=' + encodeURIComponent(ca)), theo = new Map();
  for (const b of ds) { const k = b.ky_thi + '\n' + b.truong; theo.set(k, [...(theo.get(k) || []), b]); }
  return { ten: ds[0].ten, rieng: new Set(ds.map(b => b.ten)).size > 1, nhom: [...theo.values()].map(n => ({ truong: n[0].truong, ten: n[0].ten, cot: ['Điểm'], giamThi: n[0].giam_thi, thang10: n[0].thang_10,
    dong: [['Môn thi', n[0].mon], ['Ngày thi', [...new Set(n.map(b => ngay(b.bat_dau)))].join(', ')], ['Giờ bắt đầu', n.length === 1 ? gioPhut(n[0].bat_dau) : ''], ['Thời gian làm bài', `${Math.round(n[0].thoi_luong / 60)} phút`]],
    em: n.flatMap(b => b.em.map(e => ({ ...e, diem: [e.vang ? null : e.diem], vang: [!!e.vang] }))) })) };
}

try {
  const d = await tai(), noi = h('main.to-in'), lop = [...new Set(d.nhom.flatMap(b => b.em.map(e => e.lop)))].sort(soLop);
  const oTen = h('input', { value: tenGon(d.ten), maxlength: 120, placeholder: 'Ví dụ: Cuối học kỳ I, năm học 2026 - 2027', oninput: () => ve() });
  const oLop = h('select', { onchange: () => ve() }, h('option', { value: '' }, 'Tất cả vào một bản'), h('option', { value: '*' }, 'Mỗi lớp một bản'), lop.map(l => h('option', { value: '=' + l }, 'Chỉ lớp ' + (l || 'không ghi tên'))));
  function ve() {
    const v = oLop.value, xep = em => [...em].sort((a, b) => soLop(a.lop, b.lop) || soLop(a.sbd, b.sbd)), ra = [];
    for (const b of d.nhom) {
      const cac = v === '*' ? [...new Set(b.em.map(e => e.lop))].sort(soLop) : v ? [v.slice(1)] : [null];
      for (const l of cac) {
        const em = xep(l === null ? b.em : b.em.filter(e => e.lop === l)); if (!em.length) continue;
        const ds = [...new Set(em.map(e => e.lop))].filter(Boolean).sort(soLop);
        ra.push(to({ ...b, em, dong: [...b.dong.slice(0, 1), ['Lớp', ds.join(', ')], ...b.dong.slice(1)] }, d.rieng ? b.ten : oTen.value));
      }
    }
    thay(noi, ra); document.title = tieuDe(d.rieng ? '' : oTen.value).replace(/[\\/:*?"<>|]+/g, ' ');
  }
  thay($('#goc'), h('header.dau', h('h1', 'Biên bản tổng hợp kết quả kỳ thi'), h('div.day', h('button.nut.chinh', { onclick: () => print() }, 'In biên bản'))),
    h('div.tuy-chon', !d.rieng && h('label.o', 'Tên kỳ thi ghi trên biên bản', oTen), lop.length > 1 && h('label.o.hep', 'Lớp', oLop)), noi);
  ve();
} catch (e) { thay($('#goc'), h('main.giua', h('div.to', h('p.bao.loi', e.message)))); }
