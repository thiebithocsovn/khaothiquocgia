// Bộ não đề thi: danh sách bản đồ chương trình, phần Chương trình của một bản đồ, và cài đặt AI.
// Phần ma trận, soạn và duyệt nằm ở bo-nao-soan.js; phần sau khi thi ở bo-nao-ket.js.
import { $, h, thay, api, mach, lam, hop, chonFile } from './chung.js';
import { hinh } from './cong.js';
import { veMaTran, veDuyetCau } from './bo-nao-soan.js';

export const MUC = { B: 'Biết', H: 'Hiểu', V: 'Vận dụng' };
export const chonMuc = (v, doi, nhan = 'Mức độ') => h('select.chon-muc', { 'aria-label': nhan, onchange: ev => doi(ev.target.value) }, Object.entries(MUC).map(([k, t]) => h('option', { value: k, selected: k === v }, t)));
const tuan = x => !x[0] ? '' : x[1] > x[0] ? `${x[0]}–${x[1]}` : String(x[0]);

// ---------- Danh sách ----------

export async function veBoNao(khung, di, id, buoc, lap) {
  if (id) return veBanDo(khung, di, id, +buoc || 0, lap);
  const k = await api('/api/bn');
  const taoMau = ev => lam(ev.currentTarget, async () => di('bo-nao/' + (await api('/api/bn/ban-do', { mau: true })).id));
  khung('bo-nao', h('div.tieu', h('div', h('h1', 'Bộ não đề thi'), h('p.mo', 'Bản đồ chương trình, ma trận và câu hỏi theo yêu cầu cần đạt')),
    h('div.hang', k.quan_tri && h('button.nut', { onclick: caiDatAI }, hinh('khoa'), 'Cài đặt AI'), h('button.nut', { onclick: taoMau }, 'Thử với dữ liệu mẫu'), h('button.nut.chinh', { onclick: () => taoBanDo(di) }, hinh('them'), 'Tạo bản đồ'))),
  h('p.mo-ta', { style: 'max-width:760px;margin-bottom:18px' }, 'Nạp yêu cầu cần đạt và phân phối chương trình một lần cho mỗi môn, mỗi khối. Từ đó lập ma trận, soạn câu hỏi, và sau khi thi thì biết lớp chưa đạt yêu cầu nào.'),
  !k.co_ai && h('p.bao', { style: 'margin-bottom:16px' }, k.quan_tri ? 'Chưa có khóa AI. Bản đồ, ma trận và phân tích vẫn dùng được; phần soạn câu thì chép lời nhắc sang trợ lý AI của thầy cô rồi dán kết quả về. Muốn phần mềm tự soạn, nhập khóa ở nút “Cài đặt AI”.' : 'Máy chủ chưa có khóa AI. Mọi phần vẫn dùng được, riêng soạn câu thì chép lời nhắc sang trợ lý AI của thầy cô rồi dán kết quả về.'),
  !k.ds.length ? h('section.to.xep.trong', hinh('sach'), h('h2', 'Chưa có bản đồ chương trình nào'), h('p.mo', 'Chuẩn bị file Word hoặc Excel có cột “Yêu cầu cần đạt”, như kế hoạch dạy học của tổ (Phụ lục I, Công văn 5512). Hoặc bấm “Thử với dữ liệu mẫu” để làm quen.'))
    : h('div.to.bang-ca', k.ds.map(x => h('div.hang-ca', h('a.dong-ca', { href: '#/bo-nao/' + x.id }, h('i.mon', hinh('sach')),
      h('span.ten', h('b', `${x.mon} ${x.lop}`), h('span.mo.nho', [x.ten, `${x.so_yc} yêu cầu cần đạt`, `${x.so_bai} bài`, x.chu_ten && 'của ' + x.chu_ten, x.chia_se && 'cả trường dùng'].filter(Boolean).join('  ·  '))),
      h('span.tt', x.so_cho > 0 ? `${x.so_cho} câu chờ duyệt` : `${x.so_cau} câu đã duyệt`), hinh('dong'))))));
}

const taoBanDo = di => hop({ ten: 'Tạo bản đồ chương trình', nut: 'Tạo', noiDung: [
  h('div.luoi-o', h('label.o', 'Môn', h('input', { name: 'mon', required: true, maxlength: 60, placeholder: 'Toán' })), h('label.o', 'Lớp', h('input', { name: 'lop', required: true, maxlength: 20, placeholder: '6' })),
    h('label.o.het', 'Ghi chú', h('input', { name: 'ten', maxlength: 120, placeholder: 'Bộ sách, năm học' })))],
luu: async f => di('bo-nao/' + (await api('/api/bn/ban-do', { mon: f.mon.value, lop: f.lop.value, ten: f.ten.value })).id) });

// ---------- Cài đặt AI ----------

async function caiDatAI() {
  const c = await lam(null, () => api('/api/bn/cai-dat')); if (!c) return;
  const kq = h('p.bao', { hidden: true, role: 'status' });
  const bao = (chu, lop) => { kq.className = 'bao ' + lop; kq.textContent = chu; kq.hidden = false; };
  const luu = async f => {
    await api('/api/bn/cai-dat', { khoa: f.khoa.value, soan: f.soan.value, giai: f.giai.value, han_muc: +f.han.value || 0, dia_chi: f.dc.value });
    f.khoa.value = '';
  };
  await hop({ ten: 'Cài đặt AI', nut: 'Lưu', huy: 'Đóng', rong: true, noiDung: [
    h('p', 'Phần mềm gọi thẳng dịch vụ Claude của Anthropic. Khóa nằm trên máy chủ của trường, không gửi xuống trình duyệt và không chép sang máy dự phòng. Tiền AI tính vào tài khoản của người tạo khóa.'),
    h('p', 'Mỗi lần gọi chỉ mang yêu cầu cần đạt, tên bài và câu hỏi. Không gửi tên, số báo danh, bài làm hay điểm của học sinh.'),
    h('label.o', 'Khóa API', h('input', { name: 'khoa', type: 'password', autocomplete: 'off', placeholder: c.co_khoa ? `Đang dùng khóa có 4 ký tự cuối ${c.khoa_cuoi || '…'}` : 'Dán khóa vào đây' }), h('small', 'Tạo khóa ở platform.claude.com, mục API keys. Để trống thì giữ khóa cũ.')),
    h('div.luoi-o', h('label.o', 'Mô hình soạn câu', h('input', { name: 'soan', value: c.soan, required: true, spellcheck: 'false' })), h('label.o', 'Mô hình giải mù', h('input', { name: 'giai', value: c.giai, required: true, spellcheck: 'false' }), h('small', 'Nên khác mô hình soạn')),
      h('label.o', 'Hạn mức mỗi tháng (USD)', h('input', { name: 'han', type: 'number', min: 0, step: 1, value: c.co_khoa ? c.han_muc || 0 : c.han_muc || 10 }), h('small', `Tháng này đã dùng khoảng ${c.da_dung.usd.toLocaleString('vi-VN', { maximumFractionDigits: 2 })} USD, ${c.da_dung.so_lan} lượt gọi. Ghi 0 là không giới hạn.`)),
      h('label.o', 'Cổng AI riêng', h('input', { name: 'dc', value: c.dia_chi || '', placeholder: 'Để trống nếu không có', spellcheck: 'false' }), h('small', 'Chỉ dùng khi nhà trường có máy chủ trung chuyển'))),
    kq, h('div.hang', h('button.nut.gon', { type: 'button', onclick: async ev => {
      const f = ev.target.form, n = ev.target; n.disabled = true; bao('Đang lưu rồi gọi thử hai mô hình…', '');
      try { await luu(f); await api('/api/bn/cai-dat/thu', {}); bao('Gọi được cả hai mô hình.', 'duoc'); } catch (e) { bao(e.message, 'loi'); }
      n.disabled = false;
    } }, 'Lưu và gọi thử'), c.co_khoa && h('button.nut.gon.nguy', { type: 'button', onclick: async () => { await lam(null, () => api('/api/bn/cai-dat', { xoa_khoa: true })); bao('Đã xóa khóa khỏi máy chủ.', 'duoc'); } }, 'Xóa khóa'))],
  luu });
}

// ---------- Một bản đồ ----------

async function veBanDo(khung, di, id, i, lap) {
  const T = d => '/api/bn/ban-do/' + id + d;
  let b = await api(T(''));
  const noi = h('div', { id: 'noi-dung' });
  const moLai = j => di(`bo-nao/${id}/${j ?? i}`);
  const san = b.bai.some(x => x.yc.length);
  const buoc = [['Chương trình', san, veChuongTrinh], ['Ma trận', false, veMaTran], ['Soạn và duyệt', false, veDuyetCau]];
  const tenBD = h('h1', `${b.mon} ${b.lop}`), phu = h('p.mo', b.ten);
  const suaTen = () => hop({ ten: 'Tên bản đồ', nut: 'Lưu', noiDung: [h('div.luoi-o', h('label.o', 'Môn', h('input', { name: 'mon', required: true, maxlength: 60, value: b.mon })), h('label.o', 'Lớp', h('input', { name: 'lop', required: true, maxlength: 20, value: b.lop })), h('label.o.het', 'Ghi chú', h('input', { name: 'ten', maxlength: 120, value: b.ten }))),
    h('label.danh', h('input', { type: 'checkbox', name: 'cs', checked: b.chia_se }), h('span', 'Cho giáo viên cùng trường dùng: lập ma trận, soạn và duyệt câu. Chỉ thầy cô sửa được phần chương trình.'))],
  luu: async f => { await luu({ mon: f.mon.value, lop: f.lop.value, ten: f.ten.value, chia_se: f.cs.checked }); tenBD.textContent = `${b.mon} ${b.lop}`; phu.textContent = b.ten; } });
  const xoa = () => hop({ ten: 'Xóa bản đồ này?', nut: 'Xóa hẳn', kieu: 'chinh', noiDung: [h('p.bao.loi', `Chương trình ${b.mon} ${b.lop} và mọi câu hỏi trong kho của nó sẽ bị xóa, không lấy lại được. Đề thi đã tạo vẫn còn.`), h('label.o', 'Gõ XOA để xác nhận', h('input', { required: true, pattern: 'XOA|xoa|XÓA|xóa', autocomplete: 'off' }))], luu: async () => { await api(T(''), undefined, 'DELETE'); di('bo-nao'); } });
  async function luu(doi) {
    const { sua, co_ai, quan_tri, khung: kh, ...x } = b;
    try { b = { ...b, ...await api(T(''), { ...x, ...doi }, 'PUT') }; }
    catch (e) { if (e.ma === 409) { b = await api(T('')); ve(); } throw e; }
    return b;
  }
  khung('bo-nao', h('div.tieu', h('div', h('a', { href: '#/bo-nao' }, 'Tất cả bản đồ'), tenBD, phu), b.sua && h('div.hang', h('button.nut.gon', { onclick: suaTen }, 'Đổi tên, chia sẻ'), h('button.nut.gon.nguy', { onclick: xoa }, 'Xóa'))),
    h('ol.buoc', buoc.map(([ten, xong], j) => h(xong ? 'li.xong' : 'li', { 'aria-current': j === i && 'step' }, h('button', { onclick: () => moLai(j) }, h('span.tron', j + 1), ten)))), noi);
  const ve = () => (buoc[i] || buoc[0])[2](noi, { lay: () => b, luu, T, di, moLai, lap, ve: () => ve() });
  await ve();
}

// ---------- Phần 1: chương trình ----------

function veChuongTrinh(noi, { lay, luu, T, moLai, ve }) {
  const b = lay(), con = b.yc.filter(y => !y.bo), theo = Object.fromEntries(b.yc.map(y => [y.ma, y]));
  const daNoi = new Set(b.bai.flatMap(x => x.yc)), chua = con.filter(y => !daNoi.has(y.ma)), doan = b.bai.filter(x => x.yc.length && !x.da_nhan);
  const ghi = (doi, xong) => lam(null, async () => { await luu(doi); ve(); }, xong);
  const suaBai = (x, y) => b.bai.map(z => z === x ? { ...z, ...y } : z);

  async function nap() {
    const fs = await chonFile('.docx,.xlsx', true); if (!fs.length) return;
    const gui = q => { const f = new FormData(); fs.forEach(x => f.append('file', x)); return api(T('/tep') + q, f); };
    const doc = q => gui(q).catch(e => { hop({ ten: 'File chưa đọc được', nut: null, huy: 'Đóng', noiDung: [h('p.bao.loi', e.message), h('p', h('a', { href: '/api/bn/mau.xlsx' }, 'Tải file mẫu'), ' để xem cách trình bày bảng.')] }); });
    let k = await doc(''); if (!k) return;
    const them = h('input', { type: 'checkbox', onchange: async () => { k = await doc(them.checked ? '?them=1' : '') || k; veKQ(); } }), kq = h('div.xep');
    const dong = (n, chu, lop) => n > 0 && h('li' + (lop || ''), h('b', n), ' ', chu);
    const veKQ = () => thay(kq, h('ul.ket-nap', dong(k.yc_moi, 'yêu cầu cần đạt mới'), dong(k.yc_giu, 'yêu cầu đã có, giữ nguyên mã và mức đã sửa'), dong(k.so_bai, 'bài trong phân phối chương trình'), dong(k.noi, 'yêu cầu được máy xếp vào bài, chờ thầy cô xác nhận'), dong(k.yc_bo, 'yêu cầu đang có mà file này không nhắc tới, sẽ được ẩn đi', '.canh')),
      k.ghi_chu.length > 0 && h('ul.ds-canh', k.ghi_chu.map(x => h('li', x))),
      k.xem.length > 0 && h('div', h('h3', 'Vài yêu cầu đầu tiên'), h('ul.ds-yc', k.xem.slice(0, 5).map(y => h('li', h('span.ma-yc', y.ma), h('span', y.chu))))),
      (b.yc.length > 0 || b.bai.length > 0) && h('label.danh', them, h('span', 'File này chỉ là một phần (ví dụ một học kỳ). Giữ nguyên phần đang có.')));
    veKQ();
    const xong = await hop({ ten: 'Đọc được từ ' + (fs.length > 1 ? fs.length + ' file' : fs[0].name), nut: 'Lưu vào bản đồ', rong: true, noiDung: [kq], luu: () => gui('?luu=1' + (them.checked ? '&them=1' : '')) });
    if (xong) { mach('Đã nạp chương trình'); moLai(0); }
  }
  const noiTuDong = ai => ev => lam(ev.currentTarget, async () => { const k = await api(T('/noi'), { ai }); mach(k.so ? `Đã xếp ${k.so} yêu cầu vào bài. Thầy cô xem lại rồi xác nhận.` : 'Không xếp thêm được yêu cầu nào.'); if (k.so) moLai(0); });

  if (!con.length && !b.bai.length) {
    return thay(noi, h('section.to.xep.trong', hinh('tai'), h('h2', 'Nạp chương trình từ file của tổ'),
      h('p', 'Tốt nhất là kế hoạch dạy học của tổ (Phụ lục I, Công văn 5512), vì bảng phân phối chương trình ở đó có sẵn cả bài học, số tiết và yêu cầu cần đạt.'),
      h('p', 'Nếu phân phối chương trình của thầy cô không ghi yêu cầu cần đạt, chọn cùng lúc hai file: phân phối chương trình và chương trình môn học của Bộ.'),
      h('p.mo', 'Nhận file Word (.docx) và Excel (.xlsx). File PDF thì mở bằng Word rồi lưu lại dạng .docx.'),
      b.sua && h('div.hang', h('button.nut.chinh', { onclick: nap }, 'Chọn file Word hoặc Excel'), h('a.nut', { href: '/api/bn/mau.xlsx' }, 'Tải file mẫu'))));
  }

  const hopBai = x => {
    const chon = new Set(x.yc), loc = h('input', { type: 'search', placeholder: 'Tìm trong yêu cầu cần đạt', 'aria-label': 'Tìm yêu cầu', oninput: () => veDS() }), ds = h('div.chon-yc');
    const veDS = () => {
      const s = loc.value.toLowerCase(), cung = y => y.chu_de && y.chu_de === x.chu_de;
      thay(ds, [...con].filter(y => !s || (y.chu + ' ' + y.chu_de + ' ' + y.ma).toLowerCase().includes(s)).sort((p, q) => chon.has(q.ma) - chon.has(p.ma) || cung(q) - cung(p)).map(y => h('label.danh', h('input', { type: 'checkbox', checked: chon.has(y.ma), onchange: ev => { ev.target.checked ? chon.add(y.ma) : chon.delete(y.ma); } }), h('span', h('span.ma-yc', y.ma), ' ', y.chu))));
    };
    veDS();
    return hop({ ten: x.ten, nut: 'Lưu', rong: true, noiDung: [
      h('div.luoi-o', h('label.o.het', 'Tên bài', h('input', { name: 'ten', required: true, value: x.ten, maxlength: 300 })), h('label.o', 'Số tiết', h('input', { name: 'tiet', type: 'number', min: 0, max: 200, value: x.so_tiet })),
        h('div.luoi-o', h('label.o', 'Từ tuần', h('input', { name: 't1', type: 'number', min: 0, max: 60, value: x.tuan[0] || '' })), h('label.o', 'Đến tuần', h('input', { name: 't2', type: 'number', min: 0, max: 60, value: x.tuan[1] || '' })))),
      h('h3', 'Bài này dạy các yêu cầu'), loc, ds],
    luu: async f => { await luu({ bai: suaBai(x, { ten: f.ten.value, so_tiet: +f.tiet.value || 0, tuan: [+f.t1.value || 0, +f.t2.value || +f.t1.value || 0], yc: con.filter(y => chon.has(y.ma)).map(y => y.ma), da_nhan: true }) }); ve(); } });
  };
  const suaChu = y => hop({ ten: 'Yêu cầu ' + y.ma, nut: 'Lưu', noiDung: [h('p.mo', 'Giữ đúng nguyên văn trong chương trình. Chỉ sửa khi file gốc có lỗi đánh máy.'), h('label.o', 'Nội dung', h('textarea', { name: 'chu', rows: 4, required: true }, y.chu))], luu: async f => { await luu({ yc: b.yc.map(z => z === y ? { ...z, chu: f.chu.value } : z) }); ve(); } });
  const dongYC = y => h('li', h('span.ma-yc', y.ma), h('span', b.sua ? h('button.chu-yc', { type: 'button', onclick: () => suaChu(y), title: 'Sửa lỗi đánh máy' }, y.chu) : y.chu), b.sua ? chonMuc(y.muc, v => ghi({ yc: b.yc.map(z => z === y ? { ...z, muc: v } : z) }), `Mức cao nhất của ${y.ma}`) : h('span.mo.nho', MUC[y.muc]));

  let cd = null;
  thay(noi, h('div.soan.rong',
    h('div.thanh-luu', h('span', h('b', con.length), ' yêu cầu cần đạt, ', h('b', b.bai.filter(x => !x.phu).length), ' bài'), b.sua && h('div.hang', h('button.nut.gon', { onclick: nap }, hinh('tai'), 'Nạp file'), h('a.nut.gon', { href: '/api/bn/mau.xlsx' }, 'File mẫu'))),
    doan.length > 0 && b.sua && h('p.bao.canh.hang', h('span', { style: 'flex:1;min-width:240px' }, `${doan.length} bài có phần nối do máy đề xuất. Xem lại từng bài rồi xác nhận.`), h('button.nut.gon', { onclick: () => ghi({ bai: b.bai.map(x => ({ ...x, da_nhan: x.da_nhan || x.yc.length > 0 })) }, 'Đã xác nhận mọi bài') }, 'Đã xem, xác nhận tất cả')),
    chua.length > 0 && b.bai.length > 0 && h('section.to.khung-soan', h('div.dau-khung', h('h2', `${chua.length} yêu cầu chưa xếp vào bài nào`), b.sua && h('div.hang', h('button.nut.gon', { onclick: noiTuDong(false) }, 'Xếp theo tên bài'), b.co_ai && h('button.nut.gon', { onclick: noiTuDong(true) }, hinh('sao'), 'Nhờ AI xếp'))),
      h('ul.ds-yc', chua.slice(0, 60).map(y => h('li', h('span.ma-yc', y.ma), h('span', y.chu), b.sua && h('select.chon-bai', { 'aria-label': 'Xếp vào bài', onchange: ev => { const x = b.bai.find(z => z.id === ev.target.value); ghi({ bai: suaBai(x, { yc: [...x.yc, y.ma] }) }); } }, h('option', { value: '' }, 'Chọn bài'), b.bai.filter(x => !x.phu).map(x => h('option', { value: x.id }, x.ten)))))),
      chua.length > 60 && h('p.mo.nho', `Còn ${chua.length - 60} yêu cầu nữa.`)),
    b.bai.length > 0 ? h('section.to.khung-soan.ds-bai', b.bai.map(x => { const dau = x.chu_de && x.chu_de !== cd && (cd = x.chu_de); return [dau && h('h2.chu-de', dau), h('article.bai' + (x.phu ? '.phu' : ''), { 'data-id': x.id },
      h('header', h('b', x.ten), h('span.mo.nho', [x.tuan[0] && 'Tuần ' + tuan(x.tuan), x.so_tiet && x.so_tiet + ' tiết'].filter(Boolean).join('  ·  ')), x.yc.length > 0 && !x.da_nhan && h('span.vien.canh', 'Máy đề xuất'),
        b.sua && h('div.viec', x.yc.length > 0 && !x.da_nhan && h('button.nut-nho.dam', { onclick: () => ghi({ bai: suaBai(x, { da_nhan: true }) }) }, 'Xác nhận'), h('button.nut-nho', { onclick: () => hopBai(x) }, 'Sửa'))),
      x.yc.length ? h('ul.ds-yc', x.yc.map(m => theo[m] && dongYC(theo[m]))) : !x.phu && h('p.mo.nho', 'Chưa có yêu cầu cần đạt.'))]; }))
      : h('section.to.khung-soan', h('p.bao', 'Đã có yêu cầu cần đạt nhưng chưa có phân phối chương trình. Nạp thêm file có cột “Bài học” và “Số tiết” để chia điểm theo số tiết đã dạy.'), h('ul.ds-yc', con.map(dongYC))),
    h('p.chu-nho', 'Mức ghi bên phải là mức cao nhất nên hỏi ở yêu cầu đó, được gợi ý theo động từ mở đầu. Thầy cô sửa theo thống nhất của tổ.'),
    b.bai.some(x => x.yc.length) && h('div.hang.tiep', h('button.nut.chinh', { onclick: () => moLai(1) }, 'Tiếp: lập ma trận'))));
}
