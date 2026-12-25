// Chia sẻ đề giữa các giáo viên. Người nhận xem câu hỏi và đáp án, lấy bản riêng rồi dùng như đề của mình;
// sửa bản riêng không đụng tới đề gốc. Danh sách học sinh và điểm không đi theo.
import { h, thay, api, mach, lam, hop, ngay, diem, congThuc } from './chung.js';
import { hinh } from './cong.js';
import { chonDe } from './de-cu.js';
import { khongDau } from './bang.js';
import { cauXem } from './de-thi.js';
import { LOAI } from './soan-cau.js';

const NHAC = 'Người nhận xem được câu hỏi và đáp án, không thấy danh sách học sinh và điểm. Họ lấy bản riêng để dùng, đề gốc không đổi.';
const dangThi = x => ['cho', 'dang_thi'].includes(x.ca?.trang_thai) || x.cac_ca?.some(c => ['cho', 'dang_thi'].includes(c.trang_thai));
const canhThi = x => dangThi(x) && h('p.bao.canh', 'Đề này đang có kỳ thi chưa xong. Chia bây giờ là người nhận biết đề và đáp án trước khi thi xong.');
const oNhan = () => h('label.o', 'Lời nhắn', h('textarea', { name: 'loi_nhan', rows: 2, maxlength: 300, placeholder: 'Ví dụ: đề kiểm tra giữa kỳ khối 6, thầy cô dùng chung' }), h('small', 'Không bắt buộc'));

/** hopChia mở hộp chọn người nhận của một đề, kèm danh sách đang chia để thu hồi. Trả về true khi có thay đổi. */
export async function hopChia(k) {
  const T = `/api/tt/ky/${k.id}/chia`;
  const [db, ban] = await Promise.all([api('/api/tt/nguoi-nhan'), api(T)]);
  let dangChia = ban, doi = false;
  const chon = new Map(), tenTruong = Object.fromEntries(db.truong.map(t => [t.id, t.ten])), nguoi = db.ds.filter(x => x.id !== k.chu).sort((a, b) => a.ten.localeCompare(b.ten, 'vi'));
  const tim = h('input', { type: 'search', placeholder: 'Tìm tên, tổ hoặc trường', 'aria-label': 'Tìm người nhận', oninput: () => ve(), onkeydown: ev => { if (ev.key === 'Enter') ev.preventDefault(); } });
  const ds = h('div.ds-nhan'), dem = h('p.mo.nho', { role: 'status' }), dang = h('div');
  const co = (loai, id) => dangChia.den.some(d => d.loai === loai && d.id === id);
  const o = (loai, id, chu, phu, lop = '') => { const khoa = loai + ':' + id, roi = co(loai, id);
    return h('label.danh' + lop, h('input', { type: 'checkbox', checked: roi || chon.has(khoa), disabled: roi, onchange: ev => { ev.target.checked ? chon.set(khoa, { loai, id, ten: loai === 'nguoi' ? nguoi.find(x => x.id === id).ten : loai === 'truong' ? 'cả ' + tenTruong[id] : 'mọi giáo viên' }) : chon.delete(khoa); demLai(); } }), h('span', chu, h('small.mo', roi ? 'đã chia' : phu || ''))); };
  const demLai = () => { const t = [...chon.values()].map(x => x.ten); dem.textContent = t.length ? `Đã chọn: ${t.slice(0, 5).join(', ')}${t.length > 5 ? ` và ${t.length - 5} người khác` : ''}` : 'Chưa chọn ai'; };
  const ve = () => {
    const tu = khongDau(tim.value.trim()).split(/\s+/).filter(Boolean), khop = s => tu.every(y => khongDau(s).includes(y));
    const nhom = db.truong.map(t => { const n = nguoi.filter(x => x.truong === t.id); return [t, khop(t.ten) ? n : n.filter(x => khop(`${x.ten} ${x.don_vi} ${t.ten}`)), n.length]; }).filter(([t, n]) => n.length || khop(t.ten));
    const ngoai = nguoi.filter(x => !x.truong && khop(x.ten));
    let con = 400;
    thay(ds, db.tat_ca && !tu.length && o('tat_ca', '', h('b', 'Mọi giáo viên trên hệ thống'), 'cả người đăng ký sau này', '.ca-truong'),
      nhom.map(([t, n, tong]) => { const hien = n.slice(0, Math.max(0, con)); con -= hien.length; return h('fieldset', h('legend', t.ten), o('truong', t.id, h('b', 'Cả trường'), `${tong} người, cả người vào sau`, '.ca-truong'), hien.map(x => o('nguoi', x.id, x.ten, x.don_vi))); }),
      ngoai.length > 0 && h('fieldset', h('legend', 'Không thuộc trường'), ngoai.map(x => o('nguoi', x.id, x.ten, ''))),
      con <= 0 && h('p.mo.nho', 'Còn người chưa hiện hết. Gõ tên để tìm.'), !nhom.length && !ngoai.length && h('p.mo', nguoi.length ? 'Không có ai khớp.' : 'Trường chưa có giáo viên nào khác.'));
    demLai();
  };
  const veDang = () => thay(dang, dangChia.den.length > 0 && h('div.dang-chia', h('h3', 'Đang chia cho'), dangChia.den.map(d => h('span.the-nhan', d.ten, dangChia.da_dung.some(x => x.id === d.id) && h('small', 'đã lấy bản'), h('button', { type: 'button', 'aria-label': `Thu hồi của ${d.ten}`, title: 'Thu hồi', onclick: ev => lam(ev.currentTarget, async () => { dangChia = await api(T, { bo: true, den: [{ loai: d.loai, id: d.id }] }); doi = true; veDang(); ve(); }, 'Đã thu hồi') }, '×')))));
  ve(); veDang();
  const ok = await hop({ ten: `Chia sẻ “${k.ten}”`, nut: 'Chia đề', huy: 'Đóng', rong: true, noiDung: [h('p.mo', NHAC), canhThi(k), dang, h('label.tim-gv', hinh('tim'), tim), ds, dem, oNhan()],
    luu: async f => { if (!chon.size) throw new Error('Chưa chọn người nhận.'); await api(T, { den: [...chon.values()].map(({ loai, id }) => ({ loai, id })), loi_nhan: f.loi_nhan.value }); return true; } });
  if (ok) mach('Đã chia đề');
  return !!ok || doi;
}

/** chiaChoNguoi: đã biết người nhận, chọn đề nào để chia. Dùng ở trang quản trị giáo viên. */
export async function chiaChoNguoi(ds) {
  if (!ds.length) return mach('Chỉ chia đề được cho tài khoản đang hoạt động.', true);
  const x = await chonDe({ ten: ds.length > 1 ? `Chia đề cho ${ds.length} người` : `Chia đề cho ${ds[0].ten}`, moTa: 'Chọn đề để chia. ' + NHAC, moi: true });
  if (!x) return;
  const nhan = ds.filter(t => t.id !== x.chu), boQua = ds.length - nhan.length;
  if (!nhan.length) return mach(`${ds[0].ten} là người soạn đề này.`, true);
  await hop({ ten: `Chia “${x.ten}”?`, nut: 'Chia đề', noiDung: [h('p', 'Người nhận: ', h('b', nhan.slice(0, 6).map(t => t.ten).join(', ') + (nhan.length > 6 ? ` và ${nhan.length - 6} người khác` : ''))), boQua > 0 && h('p.mo.nho', 'Người soạn đề có sẵn đề này nên không cần chia.'), canhThi(x), oNhan()],
    luu: async f => { await api(`/api/tt/ky/${x.id}/chia`, { den: nhan.map(t => ({ loai: 'nguoi', id: t.id })), loi_nhan: f.loi_nhan.value }); mach(`Đã chia đề cho ${nhan.length} người`); } });
}

async function xemDe(d, dung) {
  const cau = await api(`/api/tt/duoc-chia/${d.ky}/cau-hoi`) || [], loai = Object.keys(LOAI).map(l => [l, cau.filter(c => c.loai === l).length]).filter(x => x[1]);
  const ok = await hop({ ten: d.ten, nut: d.ban ? null : 'Dùng đề này', huy: 'Đóng', rong: true, noiDung: [h('p.mo', [d.mon, `${cau.length} câu`, `${d.thoi_luong / 60} phút`, diem(cau.reduce((s, c) => s + c.diem, 0)) + ' điểm', ...loai.map(([l, n]) => `${n} ${LOAI[l][0].toLowerCase()}`)].filter(Boolean).join(' · ')), congThuc(h('div.xem-de', cau.map((c, i) => cauXem(c, cau[i - 1]))))] });
  if (ok) await dung();
}

export async function veChiaDe(khung, di, toi) {
  const doc = () => Promise.all([api('/api/tt/duoc-chia'), api('/api/tt/da-chia')]);
  let [nhan, da] = await doc();
  if (nhan.ds.some(d => d.moi)) { api('/api/tt/duoc-chia/da-xem', {}).catch(() => {}); toi.de_moi = 0; }
  const noi = h('div'), qt = toi.vai_tro !== 'giao_vien';
  const taiLai = async () => { [nhan, da] = await doc(); ve(); };
  const chiaMoi = async ev => { const nut = ev.currentTarget; await lam(nut, async () => { const x = await chonDe({ ten: 'Chia đề nào?', moTa: qt ? 'Chọn đề của bất kỳ giáo viên nào bạn quản lý.' : 'Chọn một đề của bạn.', moi: true }); if (x && await hopChia(x)) await taiLai(); }); };
  const dungDe = d => async () => { const r = await api(`/api/tt/duoc-chia/${d.ky}/dung`, {}); mach('Đã có bản riêng của bạn. Thêm danh sách học sinh rồi mở kỳ thi.'); di('thi/' + r.id); };
  function ve() {
    thay(noi, h('section.nhom', h('h2', 'Đề được chia cho bạn', h('small', nhan.ds.length)), !nhan.ds.length ? h('div.to', h('p.mo', 'Chưa có đề nào. Đề đồng nghiệp hoặc quản trị chia cho bạn sẽ hiện ở đây.')) : h('div.luoi-de', nhan.ds.map(d => h('article.to.the-de', h('div.dau-de', h('h3', d.ten), d.moi && h('span.nhan-moi', 'Mới')), h('p.mo.nho', [d.mon, `${d.so_cau} câu`, `${d.thoi_luong / 60} phút`].filter(Boolean).join(' · ')),
      h('p.nho', 'Người soạn: ', h('b', d.chu_ten || 'Không rõ'), toi.nhieu_truong && d.ten_truong && d.ten_truong !== toi.ten_truong && ', ' + d.ten_truong, h('br'), `Chia ngày ${ngay(d.luc)}`, d.nguoi_ten && d.nguoi !== d.chu && ` bởi ${d.nguoi_ten}`), d.loi_nhan && h('p.loi-nhan', d.loi_nhan),
      h('div.hang', h('button.nut.gon', { type: 'button', onclick: ev => lam(ev.currentTarget, () => xemDe(d, dungDe(d))) }, 'Xem đề'), d.ban ? h('a.nut.gon.chinh', { href: '#/thi/' + d.ban }, 'Mở bản của bạn') : h('button.nut.gon.chinh', { type: 'button', onclick: ev => lam(ev.currentTarget, dungDe(d)) }, 'Dùng đề này')))))),
    h('section.nhom', h('h2', toi.quan_tri ? 'Đề đang chia trên hệ thống' : qt ? 'Đề đang chia của trường' : 'Đề bạn đang chia', h('small', da.ds.length)), !da.ds.length ? h('div.to', h('p.mo', toi.chia_duoc ? 'Chưa chia đề nào. Bấm “Chia đề” để chọn đề và người nhận.' : 'Quản trị trường chưa cho tài khoản của bạn chia sẻ đề.')) : h('div.to.cuon', h('table.b', h('thead', h('tr', h('th', 'Đề'), qt && h('th', 'Người soạn'), h('th', 'Đang chia cho'), h('th.p', 'Đã lấy bản'), h('th', 'Ngày chia'), h('th'))),
      h('tbody', da.ds.map(d => h('tr', h('td', h('a', { href: '#/thi/' + d.ky }, h('b', d.ten)), h('div.mo.nho', [d.mon, `${d.so_cau} câu`].filter(Boolean).join(' · '))), qt && h('td', d.chu_ten || ''), h('td', d.den.slice(0, 3).map(x => h('span.the-nhan', x.ten)), d.den.length > 3 && h('span.mo.nho', ` và ${d.den.length - 3} nơi khác`)), h('td.p', { title: d.da_dung.map(x => x.ten).join(', ') }, d.da_dung.length), h('td.so', ngay(d.den[0].luc)),
        h('td.p', h('button.nut.gon', { type: 'button', onclick: ev => lam(ev.currentTarget, async () => { if (await hopChia({ id: d.ky, ten: d.ten, chu: d.chu })) await taiLai(); }) }, toi.chia_duoc ? 'Sửa' : 'Thu hồi')))))))));
  }
  khung('chia-de', h('div.tieu', h('div', h('h1', 'Chia sẻ đề'), h('p.mo', 'Giáo viên dùng chung đề mà không phải gửi file qua lại.')), toi.chia_duoc && h('button.nut.chinh', { type: 'button', onclick: chiaMoi }, hinh('chia'), 'Chia đề')), noi);
  ve();
}
