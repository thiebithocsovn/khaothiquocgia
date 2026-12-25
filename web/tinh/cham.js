// Chấm tự luận và thực hành: danh sách học sinh, bài làm mở sẵn, tiêu chí để tích. Kèm danh sách biên bản làm bài và khung bật trạm in.
import { h, thay, api, diem, congThuc, gioGiay, chuY, cacY, coTep } from './chung.js';
import { xemTep } from './xem-tep.js';

/**
 * Vẽ khung chấm tay vào noi. Trả về số bài còn chờ, hoặc -1 khi chưa có gì để chấm.
 * lap: lặp lại một việc khi còn ở trang này, để bài mới nộp tự hiện ra trong lúc đang thi.
 */
export async function veChamTay(noi, { id, doi, lap }) {
  let ds = await api(`/api/ca/${id}/cham-tay`), daVe = false;
  const conCho = x => x.bai.filter(b => b.diem == null).length, tongCho = () => ds.reduce((s, x) => s + conCho(x), 0);
  let goc = 0, sbd = '', chiCho = false, anTen = false;
  const cauNay = () => ds.find(x => x.goc === goc), baiNay = () => cauNay()?.bai.find(b => b.sbd === sbd);
  const hien = x => x.bai.filter(b => !chiCho || b.diem == null || b.sbd === sbd);
  const dau = h('div.chon-cau', { role: 'tablist', 'aria-label': 'Câu cần chấm' }), than = h('div'), tinh = h('span.mo', { role: 'status' });
  const dsEm = h('nav.ds-em', { 'aria-label': 'Học sinh' }), baiLam = h('div.bai-lam'), cotDiem = h('aside.cot-diem');
  const tenEm = (x, b) => anTen ? 'Bài ' + (x.bai.indexOf(b) + 1) : b.ho_ten;

  function veDau() {
    const n = tongCho();
    tinh.textContent = n ? `Còn ${n} bài chờ chấm` : 'Đã chấm hết các bài đã nộp';
    thay(dau, ds.map(x => h('button', { type: 'button', role: 'tab', 'aria-selected': String(x.goc === goc), onclick: () => moCau(x.goc) }, `Câu ${x.goc}`, h('small', conCho(x) ? `còn ${conCho(x)}/${x.bai.length}` : x.bai.length ? 'xong' : 'chưa có bài'))));
  }
  function veDsEm() {
    const x = cauNay(), cu = dsEm.scrollTop;
    thay(dsEm, hien(x).map(b => h('button', { type: 'button', 'aria-current': b.sbd === sbd ? 'true' : null, onclick: () => moEm(b.sbd) },
      h('span', h('b', tenEm(x, b)), h('small', anTen ? '' : [b.sbd, b.lop].filter(Boolean).join(' · '), b.dang_lam && (b.tra_loi ? ' · đã báo xong' : ' · đang làm'))), h('span.d' + (b.diem == null ? '.cho' : ''), b.diem == null ? 'chờ' : diem(b.diem)))));
    dsEm.scrollTop = cu;
  }
  const emKe = buoc => { const x = cauNay(), i = x.bai.findIndex(b => b.sbd === sbd); return x.bai[i + buoc]; };
  function sangEm() { // em chưa chấm tiếp theo; hết thì sang em kế
    const x = cauNay(), i = x.bai.findIndex(b => b.sbd === sbd), sau = [...x.bai.slice(i + 1), ...x.bai.slice(0, i)];
    const k = sau.find(b => b.diem == null) || x.bai[i + 1];
    if (k) moEm(k.sbd);
  }

  // ---- Lưu: mỗi em một hàng đợi, lần lưu sau luôn mang trạng thái mới nhất ----
  async function luu(b) {
    b.can = true; b.tt?.('Đang lưu…');
    if (b.dangLuu) return;
    b.dangLuu = true;
    while (b.can) {
      b.can = false;
      const y = { sbd: b.sbd, c: b.c, diem: b.diem ?? null, dat: b.dat || [], nhan_xet: b.nhan_xet };
      try { await api(`/api/ca/${id}/cham-tay`, y); if (!b.can) b.tt?.(y.diem == null ? 'Đã lưu, chưa có điểm' : 'Đã lưu', 'duoc'); }
      catch (e) { if (!b.can) { b.tt?.(e.ma ? e.message : 'Mất kết nối, điểm vừa chấm chưa lưu. Tích lại khi có mạng.', 'hong'); b.dangLuu = false; return; } }
    }
    b.dangLuu = false;
    doi?.();
  }

  // ---- Cột điểm ----
  function veDiem() {
    const x = cauNay(), b = baiNay(), tc = x.tieu_chi || [];
    b.dat = b.dat || [];
    const tt = h('span.tt-luu', { role: 'status' }, b.diem != null && 'Đã chấm');
    if (b.diem != null) tt.classList.add('duoc');
    b.tt = (chu, lop = '') => { tt.className = 'tt-luu ' + lop; tt.textContent = chu; };
    const oDiem = h('input', { type: 'number', min: 0, max: x.diem, step: .25, value: b.diem ?? '', 'aria-label': `Điểm của ${b.ho_ten}`, inputmode: 'decimal' });
    const oNX = h('textarea', { rows: 2, value: b.nhan_xet, maxlength: 500, placeholder: 'Nhận xét, in trên phiếu', 'aria-label': `Nhận xét cho ${b.ho_ten}` });
    const cong = () => tc.reduce((s, t, i) => s + (b.dat.includes(i) ? t.diem : 0), 0), lech = h('p.mo.nho', { hidden: true });
    const veLech = () => { lech.hidden = !tc.length || b.diem == null || Math.abs(b.diem - cong()) < .001; lech.textContent = `Các tiêu chí đã tích cộng được ${diem(cong())} điểm.`; };
    const dat = v => { b.diem = v; oDiem.value = v ?? ''; veLech(); luu(b); veDau(); veDsEm(); };
    const oTC = tc.map((t, i) => h('input', { type: 'checkbox', checked: b.dat.includes(i), onchange: ev => { b.dat = ev.target.checked ? [...b.dat, i].sort((a, z) => a - z) : b.dat.filter(k => k !== i); dat(cong()); } }));
    const tichHet = co => { b.dat = co ? tc.map((_, i) => i) : []; oTC.forEach(o => { o.checked = co; }); dat(co ? x.diem : 0); };
    oDiem.addEventListener('change', () => {
      if (!oDiem.checkValidity()) return b.tt(`Điểm từ 0 đến ${diem(x.diem)}, theo bước 0,25`, 'hong');
      const v = oDiem.value === '' ? null : +oDiem.value;
      if (v == null) { b.dat = []; oTC.forEach(o => { o.checked = false; }); }
      if (v !== (b.diem ?? null)) dat(v);
    });
    oNX.addEventListener('change', () => { if (oNX.value !== b.nhan_xet) { b.nhan_xet = oNX.value; luu(b); } });
    oDiem.addEventListener('keydown', ev => { if (ev.key === 'Enter') { ev.preventDefault(); oDiem.blur(); if (oDiem.checkValidity()) sangEm(); } });
    const nhanh = v => h('button.nut-nho', { type: 'button', onclick: () => dat(v) }, diem(v)), giua = Math.round(x.diem * 2) / 4;
    let yTruoc = 0;
    thay(cotDiem,
      tc.length > 0 && h('div.tich', tc.map((t, i) => { const moiY = t.y > 0 && t.y !== yTruoc && x.y?.length > 0; yTruoc = t.y || 0; return h('label', oTC[i], h('span', moiY && h('b', chuY(t.y - 1) + ' '), t.ten), h('span.d', diem(t.diem))); })),
      h('div.hang.nhanh', tc.length ? [h('button.nut-nho', { type: 'button', onclick: () => tichHet(true) }, 'Đạt hết'), h('button.nut-nho', { type: 'button', onclick: () => tichHet(false) }, 'Không đạt')] : [nhanh(0), giua > 0 && giua < x.diem && nhanh(giua), nhanh(x.diem)]),
      h('label.tong-em', 'Điểm', oDiem, h('span', '/ ' + diem(x.diem))), lech, oNX, tt,
      x.huong_dan && h('details', { open: !tc.length }, h('summary', tc.length ? 'Gợi ý đáp án' : 'Hướng dẫn chấm'), h('p.huong-dan', x.huong_dan)),
      h('div.di-em', h('button.nut.gon', { type: 'button', disabled: !emKe(-1), onclick: () => moEm(emKe(-1).sbd) }, 'Em trước'), h('button.nut.chinh', { type: 'button', disabled: x.bai.length < 2, onclick: sangEm }, 'Em tiếp theo')));
    veLech();
  }

  // ---- Bài làm ----
  let luotXem = 0;
  function veBai() {
    const x = cauNay(), b = baiNay(), so = ++luotXem, xem = h('div.xem');
    const tep = b.tep || [], lk = b.lien_ket || [], conDung = () => so === luotXem;
    let chon = tep[0];
    const the = h('div.the-tep', { role: 'tablist', 'aria-label': 'Tệp đã nộp' }), viec = h('div.hang');
    const veThe = () => {
      thay(the, tep.map(t => h('button', { type: 'button', role: 'tab', 'aria-selected': String(t === chon), title: t.ten, onclick: () => { chon = t; veThe(); } }, t.ten, h('small', coTep(t.co)))));
      thay(viec, chon && h('a.nut.gon', { href: `/api/ca/${id}/tep/${chon.id}` }, 'Tải về'), chon && document.fullscreenEnabled && h('button.nut.gon', { type: 'button', onclick: () => xem.requestFullscreen() }, 'Toàn màn hình'));
      const t = chon;
      xemTep(xem, id, t, () => conDung() && t === chon);
    };
    thay(baiLam, h('header', h('h3', tenEm(x, b)), !anTen && h('span.mo', [b.sbd, b.lop].filter(Boolean).join(' · ')), viec),
      lk.length > 0 && h('ul.ds-lk', lk.map(u => h('li', h('a', { href: u, target: '_blank', rel: 'noopener noreferrer' }, u)))),
      tep.length > 0 && the,
      tep.length > 0 && xem,
      x.loai === 'TL' && h('div.bai-viet', b.tra_loi),
      x.nop === 'truc_tiep' && h('p.bao', b.tra_loi ? 'Em đã báo làm xong. Đến máy của em để chấm.' : b.dang_lam ? 'Em đang làm. Câu này chấm trực tiếp tại máy của em.' : 'Câu này chấm trực tiếp tại máy, em không báo đã làm xong.'),
      x.loai === 'TH' && x.nop !== 'truc_tiep' && !tep.length && lk.length > 0 && h('p.mo.nho', 'Em chỉ nộp liên kết. Bấm vào liên kết để mở ở thẻ mới.'));
    if (tep.length) veThe();
  }
  function moEm(s) { sbd = s; veDsEm(); veBai(); veDiem(); dsEm.querySelector('[aria-current]')?.scrollIntoView({ block: 'nearest' }); }

  function moCau(g) {
    goc = g; const x = cauNay();
    sbd = (x.bai.find(b => b.diem == null) || x.bai[0])?.sbd || '';
    veDau();
    thay(than, congThuc(h('details.de-tay', { open: true }, h('summary', `Câu ${x.goc}, ${diem(x.diem)} điểm`), h('div', { html: x.nd }), x.anh && h('img', { src: x.anh, alt: 'Hình của câu' }), x.y?.length > 0 && cacY(x.y))),
      x.bo_trong > 0 && h('p.mo.nho', `${x.bo_trong} em không làm câu này, tự nhận 0 điểm.`),
      x.bai.length ? h('div.ban-cham', dsEm, baiLam, cotDiem) : h('p.bao', 'Chưa có bài nào làm câu này.'));
    if (sbd) moEm(sbd);
  }

  function ve() {
    daVe = true;
    const hop = (chu, viec) => h('label.danh', h('input', { type: 'checkbox', onchange: ev => { viec(ev.target.checked); if (sbd) { veDsEm(); veBai(); } } }), h('span', chu));
    thay(noi, h('section.to.xep', h('div.tieu', h('h2', 'Chấm tự luận, thực hành'), tinh), h('p.mo.nho', 'Số câu theo bước Soạn đề. Mỗi câu gom bài của mọi mã đề. Điểm tự lưu ngay khi tích.'), dau, h('div.hang', hop('Chỉ hiện bài chưa chấm', v => { chiCho = v; }), hop('Ẩn họ tên khi chấm', v => { anTen = v; })), than));
    moCau((ds.find(conCho) || ds[0]).goc);
  }
  if (ds.length) ve();

  // Bài mới nộp trong lúc đang thi: thêm vào danh sách, không đụng phần giáo viên đang chấm.
  lap?.(async () => {
    const moi = await api(`/api/ca/${id}/cham-tay`);
    if (!moi.length) return;
    if (!daVe) { ds = moi; return ve(); }
    let doiBai = false, coBai = false;
    for (const m of moi) {
      const x = ds.find(y => y.goc === m.goc);
      if (!x) { ds.push(m); coBai = true; continue; }
      x.bo_trong = m.bo_trong;
      const cu = new Map(x.bai.map(b => [b.sbd, b]));
      if (!x.bai.length && m.bai.length && x.goc === goc) coBai = true;
      x.bai = m.bai.map(b => {
        const c = cu.get(b.sbd); if (!c) return b;
        const khac = JSON.stringify([c.tra_loi, c.tep, c.lien_ket, c.dang_lam]) !== JSON.stringify([b.tra_loi, b.tep, b.lien_ket, b.dang_lam]);
        Object.assign(c, { tra_loi: b.tra_loi, tep: b.tep, lien_ket: b.lien_ket, dang_lam: b.dang_lam, c: b.c });
        if (khac && x.goc === goc && c.sbd === sbd) doiBai = true;
        return c;
      });
    }
    ds.sort((a, b) => a.goc - b.goc);
    if (coBai && !baiNay()) return moCau(goc);
    veDau();
    if (baiNay()) { veDsEm(); if (doiBai) veBai(); }
  }, 8000);
  return ds.length ? tongCho() : -1;
}

/** Bảng các bài đã nộp khi ca chưa chấm: xem biên bản nào đã in, in lại biên bản nào. */
export function bangPhieu(id, ds) {
  const nop = ds.filter(x => x.nop_luc).sort((a, b) => b.nop_luc - a.nop_luc);
  return h('section.to.xep', h('div.tieu', h('h2', 'Biên bản làm bài'), nop.length > 0 && h('a.nut', { href: `/phieu-nop?ca=${id}&tat_ca=1`, target: '_blank' }, `In tất cả ${nop.length} biên bản`)),
    nop.length ? h('div.cuon', { style: 'max-height:62vh;overflow:auto' }, h('table.b.dinh', h('thead', h('tr', ['SBD', 'Họ và tên', 'Lớp', 'Nộp lúc', 'Biên bản', ''].map(x => h('th', x)))), h('tbody', nop.map(x => h('tr', h('td.so', x.sbd), h('td', x.ho_ten), h('td', x.lop), h('td.so', gioGiay(x.nop_luc)), h('td', daIn(x)), h('td', linkPhieu(id, x))))))) : h('p', 'Chưa có em nào nộp bài.'));
}
const daIn = x => x.in_luc >= x.nop_luc ? 'Đã in lúc ' + gioGiay(x.in_luc) : 'Chưa in';
export const linkPhieu = (id, x) => x.nop_luc > 0 && h('a', { href: `/phieu-nop?ca=${id}&sbd=${encodeURIComponent(x.sbd)}`, target: '_blank' }, x.in_luc >= x.nop_luc ? 'In lại' : 'In');

/** Khung bật trạm in ở bước Tổ chức thi. */
export function dungTramIn(id, tuIn) {
  return h('section.to.xep', h('h2', 'Trạm in biên bản làm bài'),
    h('p', tuIn ? 'Mở trạm in trên máy nối máy in và để cửa sổ đó mở suốt kỳ thi. Em nào nộp bài thì biên bản của em được in ngay, lần lượt từng em.' : 'Tự động in đang tắt. Bật ở bước Soạn đề, khung Biên bản làm bài. Vẫn in tay được ở bước Kết quả.'),
    tuIn && h('div.hang', h('a.nut.gon.chinh', { href: `/phieu-nop?ca=${id}&tram=1`, target: '_blank' }, 'Mở trạm in'), h('a.nut.gon', { href: `/api/ca/${id}/tram-in.cmd` }, 'Tải lệnh in thẳng')),
    tuIn && h('p.mo.nho', '“Mở trạm in” sẽ hỏi xác nhận từng biên bản. Muốn in thẳng không hỏi thì tải Tram-in.cmd, bấm đúp để chạy và đăng nhập một lần trong cửa sổ vừa mở.'));
}
