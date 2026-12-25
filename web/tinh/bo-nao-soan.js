// Ma trận, bản đặc tả; soạn câu bằng AI hoặc bằng cách chép và dán; duyệt câu và đưa vào đề.
import { $, h, thay, api, mach, lam, hop, diem, chep, congThuc, LoiAPI } from './chung.js';
import { hinh } from './cong.js';
import { LOAI, moSoanCau } from './soan-cau.js';
import { cauXem } from './de-thi.js';
import { MUC, chonMuc } from './bo-nao.js';

const DANG = [['tn', 'TN', 'Nhiều lựa chọn'], ['ds', 'DS', 'Đúng – Sai'], ['tln', 'TLN', 'Trả lời ngắn'], ['tl', 'TL', 'Tự luận']];
const CAC_MUC = ['B', 'H', 'V'];
const phanTram = x => (x * 100).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) + '%';

// Ma trận đang làm dở giữ trong trang, và trong trình duyệt để tải lại trang không mất.
const nho = {
  doc(id) { try { return JSON.parse(localStorage.getItem('ktqg.mt.' + id)); } catch { return null; } },
  ghi(id, v) { try { localStorage.setItem('ktqg.mt.' + id, JSON.stringify(v)); } catch { /* đầy hoặc bị chặn */ } },
};

// ---------- Phần 2: ma trận ----------

export function veMaTran(noi, { lay, T, moLai }) {
  const b = lay(), bai = b.bai.filter(x => x.yc.length);
  if (!bai.length) return thay(noi, h('section.to', h('p.bao.canh', 'Chưa có bài nào nối với yêu cầu cần đạt. Làm phần Chương trình trước.'), h('p', { style: 'margin-top:14px' }, h('button.nut', { onclick: () => moLai(0) }, 'Về phần Chương trình'))));
  const cu = nho.doc(b.id) || {};
  const con = new Set(b.yc.filter(y => !y.bo).map(y => y.ma));
  let khung = cu.khung || b.khung, ten = cu.ten || '', mt = cu.o?.every(o => [o, ...(o.y || [])].every(x => con.has(x.yc))) ? { o: cu.o } : null;
  const chon = new Set(cu.bai?.filter(id => bai.some(x => x.id === id)) || bai.map(x => x.id));
  const giu = () => nho.ghi(b.id, { khung, ten, bai: [...chon], o: mt?.o });
  const theo = Object.fromEntries(b.yc.map(y => [y.ma, y]));

  // Phạm vi
  const dem = h('span.mo.nho'), dsBai = h('div.chon-bai-mt');
  const veBai = () => { let cd = null; dem.textContent = `${chon.size}/${bai.length} bài, ${bai.filter(x => chon.has(x.id)).reduce((s, x) => s + (x.so_tiet || 1), 0)} tiết`;
    thay(dsBai, bai.map(x => { const dau = x.chu_de && x.chu_de !== cd && (cd = x.chu_de); return [dau && h('h3', dau), h('label.danh', h('input', { type: 'checkbox', checked: chon.has(x.id), onchange: ev => { ev.target.checked ? chon.add(x.id) : chon.delete(x.id); veBai(); giu(); } }), h('span', x.ten, h('span.mo.nho', '  ' + [x.tuan[0] && 'tuần ' + x.tuan[0] + (x.tuan[1] > x.tuan[0] ? '–' + x.tuan[1] : ''), x.so_tiet && x.so_tiet + ' tiết'].filter(Boolean).join(', '))))]; })); };
  const coTuan = bai.some(x => x.tuan[0]), lon = Math.max(...bai.map(x => x.tuan[1] || 0));
  const t1 = h('input', { type: 'number', min: 1, max: 60, value: 1, 'aria-label': 'Từ tuần' }), t2 = h('input', { type: 'number', min: 1, max: 60, value: lon || 1, 'aria-label': 'Đến tuần' });
  const theoTuan = () => { chon.clear(); bai.filter(x => x.tuan[0] && x.tuan[0] <= +t2.value && x.tuan[1] >= +t1.value).forEach(x => chon.add(x.id)); veBai(); giu(); };
  veBai();

  // Khung điểm
  const tong = h('b'), tongTL = h('b');
  const oSo = (v, doi, t) => h('input', { type: 'number', min: 0, value: v, ...t, oninput: ev => { doi(+ev.target.value || 0); cong(); giu(); } });
  const cong = () => { const s = DANG.reduce((x, [k]) => x + khung[k].diem, 0), p = khung.ti_le.reduce((x, y) => x + y, 0); tong.textContent = diem(s); tong.className = Math.abs(s - 10) < 1e-9 ? '' : 'sai'; tongTL.textContent = p + '%'; tongTL.className = p === 100 ? '' : 'sai'; };
  khung = structuredClone(khung);
  const bangKhung = h('table.b.khung-diem', h('thead', h('tr', h('th', 'Dạng câu'), h('th', 'Số câu'), h('th', 'Điểm'))), h('tbody', DANG.map(([k, , t]) => h('tr', h('td', t), h('td', oSo(khung[k].so, v => { khung[k].so = v; }, { 'aria-label': 'Số câu ' + t })), h('td', oSo(khung[k].diem, v => { khung[k].diem = v; }, { step: .25, 'aria-label': 'Điểm ' + t })))), h('tr', h('td', 'Tổng'), h('td'), h('td', tong))));
  const tiLe = h('div.ti-le', CAC_MUC.map((m, i) => h('label', MUC[m], h('span', oSo(khung.ti_le[i], v => { khung.ti_le[i] = v; }, { max: 100, step: 5 }), '%'))), h('span', 'Tổng ', tongTL));
  cong();

  const ket = h('div.xep');
  const lap = async than => { const k = await api(T('/ma-tran'), than); mt = k.ma_tran; giu(); veKet(k); };
  const tinhLai = (doi, luiLai) => lap({ o: mt.o }).catch(e => { mach(e.message, true); luiLai?.(); });

  function veKet(k) {
    const l = k.tong.loai, tieu = h('input', { value: ten, maxlength: 150, placeholder: 'Kiểm tra giữa học kỳ I', oninput: ev => { ten = ev.target.value; giu(); } });
    const o = n => h('td.p', n || '');
    let cd = null;
    const bang = h('div.cuon', h('table.b.ma-tran', h('thead',
      h('tr', h('th', { rowspan: 2 }, 'Nội dung'), DANG.map(([, , t], i) => h('th.g', { colspan: 3 }, t + (i === 1 ? ' (ý)' : ''))), h('th', { rowspan: 2 }, 'Điểm')), h('tr', DANG.map(() => ['Biết', 'Hiểu', 'VD'].map((x, i) => h('th.p' + (i ? '' : '.g'), x))))),
    h('tbody', k.bang.map(d => { const dau = d.chu_de !== cd && (cd = d.chu_de); return [dau && h('tr.cd', h('td', { colspan: 14 }, dau)), h('tr', h('td', d.ten), d.so.map(x => x.map((n, i) => h('td.p' + (i ? '' : '.g'), n || ''))), h('td.p', diem(d.diem)))]; }),
      h('tr.tong', h('td', 'Số câu, điểm'), DANG.map(([, L]) => h('td.g', { colspan: 3 }, l[L] ? `${l[L].so} câu, ${diem(l[L].diem)} điểm` : '')), o(diem(k.tong.diem))))));
    const tuyChon = v => b.yc.filter(y => !y.bo).map(y => h('option', { value: y.ma, selected: y.ma === v }, `${y.ma}  ${y.chu.length > 110 ? y.chu.slice(0, 110) + '…' : y.chu}`));
    const chonYC = (x, i) => h('select.chon-yc-o', { 'aria-label': 'Yêu cầu cần đạt', title: theo[x.yc]?.chu, onchange: ev => { const cu = x.yc; x.yc = ev.target.value; tinhLai(null, () => { x.yc = cu; }); } }, tuyChon(x.yc));
    const doiMuc = x => chonMuc(x.muc, v => { x.muc = v; tinhLai(); });
    const cacO = h('details.cac-o', h('summary', `Từng câu trong bản đặc tả (${mt.o.length} câu)`), h('div', mt.o.map((x, i) => h('div.o-dt', h('span.stt', x.id), h('span.nhan-loai.l-' + x.loai.toLowerCase(), LOAI[x.loai][0]), h('span.mo.nho', diem(x.diem) + ' đ'),
      x.y?.length ? h('div.y-dt', x.y.map((y, j) => h('div', h('b', String.fromCharCode(97 + j) + ')'), chonYC(y), doiMuc(y)))) : h('div.y-dt', h('div', chonYC(x), doiMuc(x))),
      h('button.bo-dong', { type: 'button', title: 'Bỏ câu này', 'aria-label': 'Bỏ câu ' + x.id, onclick: () => { if (mt.o.length > 1) { mt.o.splice(i, 1); tinhLai(); } } }, '×')))));
    const moi = $('details.cac-o', ket)?.open; cacO.open = !!moi;
    const taiWord = ev => lam(ev.currentTarget, async () => {
      const r = await fetch(T('/xuat'), { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ten, o: mt.o }) });
      if (!r.ok) throw new LoiAPI(r.status, await r.json().catch(() => null));
      const a = h('a', { href: URL.createObjectURL(await r.blob()), download: `Ma-tran-dac-ta-${b.mon}-${b.lop}.docx`.replace(/[^\p{L}\d.\-]+/gu, '-') }); a.click(); setTimeout(() => URL.revokeObjectURL(a.href), 5000);
    });
    const soanCau = tuChay => ev => lam(ev.currentTarget, async () => { await api(T('/dot'), { o: mt.o, tu_chay: tuChay }); moLai(2); });
    thay(ket, h('section.to.khung-soan', h('div.dau-khung', h('h2', 'Ma trận'), h('span.vien', `Biết ${phanTram((k.tong.muc.B || 0) / k.tong.diem)}  ·  Hiểu ${phanTram((k.tong.muc.H || 0) / k.tong.diem)}  ·  Vận dụng ${phanTram((k.tong.muc.V || 0) / k.tong.diem)}`)),
      k.ma_tran.canh_bao.map(x => h('p.bao.canh', x)), Math.abs(k.tong.diem - 10) > 1e-9 && h('p.bao.canh', `Tổng điểm đang là ${diem(k.tong.diem)}, không phải 10.`), bang, cacO,
      h('div.hang', h('label.o', { style: 'flex:1;min-width:240px' }, 'Tên bài kiểm tra', tieu), h('button.nut', { style: 'align-self:end', onclick: taiWord }, hinh('tai'), 'Tải ma trận, đặc tả (Word)'))),
    h('section.to.khung-soan', h('h2', 'Soạn câu hỏi cho bản đặc tả này'),
      b.co_ai ? h('p', `AI soạn ${mt.o.length} câu, mỗi câu qua ba lớp kiểm bằng máy và một AI thứ hai giải lại mà không thấy đáp án. Thầy cô duyệt rồi câu mới vào đề.`) : h('p', 'Máy chủ chưa có khóa AI. Thầy cô chép lời nhắc sang trợ lý AI của mình, rồi dán kết quả về để phần mềm kiểm.'),
      h('div.hang', b.co_ai && h('button.nut.chinh', { onclick: soanCau(true) }, hinh('sao'), 'Soạn bằng AI'), h('button.nut' + (b.co_ai ? '' : '.chinh'), { onclick: soanCau(false) }, 'Soạn bằng cách chép và dán'))));
  }

  thay(noi, h('div.soan.rong', h('div.hai-cot-mt',
    h('section.to.khung-soan', h('div.dau-khung', h('h2', 'Phạm vi kiểm tra'), dem), coTuan && h('div.hang.theo-tuan', 'Từ tuần', t1, 'đến', t2, h('button.nut.gon', { type: 'button', onclick: theoTuan }, 'Chọn theo tuần')), h('div.hang', h('button.nut-chu', { type: 'button', onclick: () => { bai.forEach(x => chon.add(x.id)); veBai(); giu(); } }, 'Chọn hết'), h('button.nut-chu', { type: 'button', onclick: () => { chon.clear(); veBai(); giu(); } }, 'Bỏ hết')), dsBai),
    h('section.to.khung-soan', h('h2', 'Khung điểm'), bangKhung, h('h3', 'Tỉ lệ mức độ'), tiLe, h('p.chu-nho', 'Điểm từng phần điền sẵn theo khung tham khảo của Công văn 7991; số câu và tỉ lệ mức độ thì sửa theo thống nhất của tổ. Điểm chia cho các bài theo số tiết. Môn Ngữ văn theo hướng dẫn riêng.'),
      h('div', h('button.nut.chinh', { onclick: ev => lam(ev.currentTarget, () => { if (!chon.size) throw new Error('Chưa chọn bài nào.'); return lap({ bai: [...chon], khung }); }) }, mt ? 'Lập lại ma trận' : 'Lập ma trận')))), ket));
  if (mt) lap({ o: mt.o }).catch(() => { mt = null; });
}

// ---------- Phần 3: soạn và duyệt ----------

const LOP = { hinh_thuc: 'Hình thức', tinh_lai: 'Tính lại', trung_lap: 'Trùng lặp', giai_mu: 'Giải mù', sua: 'Đã sửa' };
const KQ = { dat: 'đạt', canh: 'nên xem', bo_qua: 'không áp dụng', hong: 'không đạt' };

export async function veDuyetCau(noi, { lay, T, di, moLai, lap }) {
  const b = lay(), theo = Object.fromEntries(b.yc.map(y => [y.ma, y]));
  const kDot = h('div'), kKho = h('div.xep');
  let dot = (await api(T('/dot'))).dot, loc = 'cho', ds = [], chon = new Set(), cu = '';
  thay(noi, h('div.soan.rong', kDot, kKho));

  // ---- Tiến độ của đợt soạn ----
  const lenh = l => ev => lam(ev.currentTarget, async () => { await api(`/api/bn/dot/${dot.id}/lenh`, { lenh: l }); await taiDot(); });
  function veDot() {
    if (!dot) return thay(kDot, !ds.length && h('section.to.khung-soan', h('p', 'Chưa có đợt soạn nào. Lập ma trận rồi bấm soạn câu hỏi.'), h('div', h('button.nut.chinh', { onclick: () => moLai(1) }, 'Lập ma trận'))));
    const n = dot.o.length, xong = dot.o.filter(o => o.tt === 'xong').length, hong = dot.o.filter(o => o.tt === 'hong'), chay = dot.trang_thai === 'chay', con = dot.o.filter(o => o.tt === 'cho' || o.tt === 'lam').length;
    if (dot.trang_thai === 'xong' && !hong.length) return thay(kDot, h('p.bao.duoc', `Đợt soạn gần nhất đã xong ${n} câu. Duyệt ở dưới.`));
    const dan = dot.trang_thai === 'dan' || !chay && !b.co_ai;
    thay(kDot, h('section.to.khung-soan', h('div.dau-khung', h('h2', chay ? 'AI đang soạn' : dan ? 'Soạn bằng cách chép và dán' : dot.trang_thai === 'dung' ? `Còn ${con + hong.length} câu chưa có` : 'Đợt soạn đã xong'), h('span.vien', `${xong}/${n} câu đạt`)),
      h('div.tien-do', { role: 'progressbar', 'aria-valuemin': 0, 'aria-valuemax': n, 'aria-valuenow': xong }, h('i', { style: `width:${100 * xong / n}%` }), h('i.hong', { style: `width:${100 * hong.length / n}%` })),
      dot.loi && h('p.bao.loi', dot.loi),
      chay && h('p.mo', 'Đóng trang hay tắt máy cũng không mất: lần mở sau phần mềm soạn tiếp các câu còn lại.'),
      dan && phanDan(xong, con + hong.length),
      hong.length > 0 && h('details', { open: !chay }, h('summary', `${hong.length} câu chưa đạt`), h('ul.ds-hong', hong.map(o => h('li', h('b', `Câu ${o.id}, ${LOAI[o.loai][0].toLowerCase()}, mức ${MUC[o.muc]}: `), (o.ly_do || []).join('; '))))),
      h('div.hang', chay && h('button.nut', { onclick: lenh('dung') }, 'Dừng'), !chay && b.co_ai && con > 0 && h('button.nut.chinh', { onclick: lenh('tiep') }, dan ? 'Để AI tự soạn phần còn lại' : `Soạn tiếp ${con} câu`), !chay && b.co_ai && hong.length > 0 && h('button.nut', { onclick: lenh('lai') }, 'Soạn lại câu chưa đạt'))));
  }
  function phanDan(xong, thieu) {
    const buocDan = (so, ten, mo, buoc) => {
      const o = h('textarea', { rows: 5, 'aria-label': 'Dán câu trả lời của trợ lý AI', placeholder: 'Dán trọn câu trả lời của trợ lý AI vào đây' });
      return h('div.buoc-dan', h('h3', `${so}. ${ten}`), h('p.mo', mo), h('div.hang', h('button.nut', { type: 'button', onclick: ev => lam(ev.currentTarget, async () => chep((await api(`/api/bn/dot/${dot.id}/loi-nhac?buoc=${buoc}`)).chu)) }, 'Chép lời nhắc')), o,
        h('div', h('button.nut.chinh', { type: 'button', onclick: ev => lam(ev.currentTarget, async () => { dot = await api(`/api/bn/dot/${dot.id}/dan`, { buoc, chu: o.value }); veDot(); await taiKho(); mach(buoc === 'soan' ? `Đã nhận. ${dot.o.filter(x => x.tt === 'xong').length}/${dot.o.length} câu đạt.` : 'Đã so với đáp án.'); }) }, 'Kiểm và nhận')));
    };
    return h('div.hai-dan', thieu > 0 && buocDan(1, 'Nhờ trợ lý AI soạn câu', `Chép lời nhắc cho ${thieu} câu còn thiếu, dán vào một trợ lý AI bất kỳ, rồi dán câu trả lời về đây.`, 'soan'),
      xong > 0 && buocDan(2, 'Nhờ một trợ lý AI khác giải lại', 'Mở cuộc trò chuyện mới, tốt nhất là ở một trợ lý AI khác. Lời nhắc này không có đáp án. Câu nào giải ra khác thì bị loại.', 'giai'));
  }
  async function taiDot() {
    const moi = dot ? await api('/api/bn/dot/' + dot.id) : null, dau = JSON.stringify(moi);
    if (dau === cu) return;
    const xongCu = dot?.o.filter(o => o.tt === 'xong').length;
    dot = moi; cu = dau; veDot();
    if (dot?.o.filter(o => o.tt === 'xong').length !== xongCu) await taiKho();
  }

  // ---- Kho ----
  const soLoc = { cho: 0, duyet: 0 };
  async function taiKho() {
    const k = (await api(T('/kho'))).ds;
    ds = k; soLoc.cho = k.filter(c => c.trang_thai === 'cho').length; soLoc.duyet = k.length - soLoc.cho;
    if (loc === 'cho' && !soLoc.cho && soLoc.duyet) loc = 'duyet';
    chon = new Set([...chon].filter(id => k.some(c => c.id === id && c.trang_thai === 'duyet')));
    veKho();
  }
  const viec = async (c, v, cau) => { await api(T('/cau'), { viec: v, id: c.id, ...(cau && { cau }) }); if (v === 'nhan' || v === 'sua') chon.add(c.id); await taiKho(); if (v === 'bo') await taiDot(); };
  const the = (c, i) => {
    const gan = c.cau.gan || [], yc = [...new Set(gan.map(g => g.yc))];
    const nen = c.kiem.filter(l => l.kq === 'canh');
    const cs = Object.values(c.chi_so || {}), n = cs.reduce((s, x) => s + x.so, 0);
    return h('article.the-cau.the-duyet', { 'data-id': c.id }, h('header', c.trang_thai === 'duyet' && h('input', { type: 'checkbox', 'aria-label': 'Chọn câu này', checked: chon.has(c.id), onchange: ev => { ev.target.checked ? chon.add(c.id) : chon.delete(c.id); veThanh(); } }),
      h('span.nhan-loai.l-' + c.cau.loai.toLowerCase(), LOAI[c.cau.loai][0]), h('span.mo', `${MUC[c.muc]}, ${diem(c.cau.diem)} điểm`),
      h('div.viec', c.trang_thai === 'cho' && h('button.nut.gon.chinh', { onclick: ev => lam(ev.currentTarget, () => viec(c, 'nhan')) }, 'Nhận'), h('button.nut.gon', { onclick: () => moSoanCau({ loai: c.cau.loai, cau: { ...c.cau, so: i + 1 }, luu: x => viec(c, 'sua', x) }) }, 'Sửa'),
        c.trang_thai === 'duyet' && h('button.nut.gon', { onclick: ev => lam(ev.currentTarget, () => viec(c, 'cho')) }, 'Xem lại sau'), h('button.nut.gon.nguy', { onclick: ev => lam(ev.currentTarget, () => viec(c, 'bo')) }, 'Bỏ'))),
    h('div.yc-cau', yc.map(m => h('p', h('span.ma-yc', m), ' ', theo[m]?.chu || 'Yêu cầu này không còn trong bản đồ', gan.length > 1 && h('span.mo', '  (ý ' + gan.map((g, j) => g.yc === m && String.fromCharCode(97 + j)).filter(Boolean).join(', ') + ')')))),
    congThuc(h('div', cauXem({ ...c.cau, so: i + 1 }), c.loi_giai && h('details.loi-giai', h('summary', 'Lời giải'), h('p', { style: 'white-space:pre-line' }, c.loi_giai)))),
    h('div.cac-lop', c.kiem.map(l => h('span.lop.' + l.kq, { title: (l.chi_tiet || []).join('; ') }, `${LOP[l.lop] || l.lop}: ${KQ[l.kq]}`)), c.nguoi_duyet && h('span.mo.nho', `${c.nguoi_duyet} đã duyệt`), n > 0 && h('span.mo.nho', `Đã thi ${n} em, đúng ${phanTram(cs.reduce((s, x) => s + x.do_kho * x.so, 0) / n)}`)),
    nen.length > 0 && c.trang_thai === 'cho' && h('ul.ds-canh.nho', nen.map(l => h('li', (l.chi_tiet || []).join('; ')))));
  };
  const thanh = h('div.thanh-chon.to', { hidden: true });
  function veThanh() {
    const c = ds.filter(x => chon.has(x.id)); thanh.hidden = loc !== 'duyet' || !c.length;
    thay(thanh, h('span', h('b', c.length), ` câu đã chọn, ${diem(c.reduce((s, x) => s + x.cau.diem, 0))} điểm`), h('div.hang', h('button.nut', { onclick: vaoDeCu }, 'Thêm vào đề đang soạn'), h('button.nut.chinh', { onclick: ev => lam(ev.currentTarget, () => vaoDe({ ten: nho.doc(b.id)?.ten || '' })) }, 'Tạo kỳ thi từ các câu này')));
  }
  async function vaoDe(them) {
    const c = ds.filter(x => chon.has(x.id)).reverse().map(x => x.id), k = await api(T('/vao-de'), { cau: c, ...them });
    mach(`Đã đưa ${k.so} câu vào đề`); di('thi/' + k.ky + '/0');
  }
  async function vaoDeCu() {
    const k = await lam(null, () => api('/api/gv/viec')); if (!k) return;
    const de = k.ds.filter(x => !x.ca && x.soan && !(x.soan.da_nhap > 0));
    await hop({ ten: 'Thêm vào đề nào?', nut: de.length ? 'Thêm vào đề' : null, noiDung: [de.length ? h('label.o', 'Kỳ thi đang soạn', h('select', { name: 'ky', required: true }, de.map(x => h('option', { value: x.id }, `${x.ten}${x.mon ? ', ' + x.mon : ''}, ${x.soan.so_cau} câu`)))) : h('p', 'Chưa có kỳ thi nào đang soạn. Dùng nút “Tạo kỳ thi từ các câu này”.')], luu: f => vaoDe({ ky: f.ky.value }) });
  }
  function veKho() {
    const tt = x => DANG.findIndex(d => d[1] === x.cau.loai), c = ds.filter(x => x.trang_thai === loc).sort((x, y) => tt(x) - tt(y) || x.tao_luc - y.tao_luc);
    if (!ds.length) return thay(kKho);
    const nutLoc = (k, t) => h('button', { type: 'button', 'aria-pressed': String(loc === k), onclick: () => { loc = k; veKho(); } }, `${t} (${soLoc[k]})`);
    thay(kKho, h('div.hang.dau-kho', h('div.nhom-loc', nutLoc('cho', 'Chờ duyệt'), nutLoc('duyet', 'Đã duyệt')), loc === 'duyet' && c.length > 0 && h('div.hang', h('button.nut-chu', { onclick: () => { c.forEach(x => chon.add(x.id)); veKho(); } }, 'Chọn hết'), h('button.nut-chu', { onclick: () => { chon.clear(); veKho(); } }, 'Bỏ chọn'))),
      c.length ? h('div.ds-cau', c.slice(0, 120).map(the)) : h('div.trong-cau', loc === 'cho' ? 'Không còn câu nào chờ duyệt.' : 'Chưa có câu nào được duyệt.'), c.length > 120 && h('p.mo', `Còn ${c.length - 120} câu cũ hơn.`), thanh);
    veThanh();
  }
  await taiKho(); veDot(); cu = JSON.stringify(dot);
  lap(async () => { if (dot?.trang_thai === 'chay') await taiDot(); }, 2000);
}
