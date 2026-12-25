// Dữ liệu cũ: đưa ca thi, đề, bài làm, điểm và tài khoản ở thư mục của bản trước hoặc của máy khác vào máy chủ này.
// Dùng ở ba chỗ: trang thiết lập lần đầu, trang Máy chủ và lời nhắc trên danh sách ca thi.
import { h, thay, api, mach, hop, ngay, coTep, LoiAPI } from './chung.js';

const D = '/api/qt/du-lieu-cu';
const so = n => n.toLocaleString('vi-VN');
const nghi = ms => new Promise(r => setTimeout(r, ms));

export const timDuLieuCu = lai => api(D + (lai ? '?tim=1' : ''));

// nhap chạy một lượt nhập trên máy chủ và chờ tới khi xong. bao(chữ) hiện tiến độ.
async function nhap(than, bao) {
  bao('Đang đọc dữ liệu cũ…');
  await api(D, { viec: 'nhap', ...than });
  for (let hong = 0; ;) {
    await nghi(500);
    let v;
    try { v = (await api(D)).viec; hong = 0; } catch (e) { if (e.ma || ++hong > 20) throw e; continue; } // máy chủ bận chép, chưa kịp trả lời
    if (v.loi) throw new LoiAPI(400, { loi: v.loi });
    if (!v.dang) return v.kq;
    if (v.tong) bao(v.xong < v.tong ? `Đang chép kỳ thi ${so(v.xong + 1)}/${so(v.tong)}…` : 'Đang đưa vào danh sách…');
  }
}

// Mỗi thư mục KhaoThi-DuLieu là một nhóm tệp, kể cả khi người dùng chọn thư mục bên ngoài hoặc chỉ chọn thư mục “ca”.
const CHUNG = /^(?:(.*)\/)?(cau-hinh\.json|chung-chi\.pem|nhat-ky-quan-tri\.jsonl|(?:trung-tam|bo-nao)\.db(?:-wal)?|ca\/[a-z0-9]{6,40}\.db(?:-wal|\.tep\/[0-9a-f]{24})?)$/;
const ROI = /^(?:(.*)\/)?(\d{6}[a-z0-9]{0,34}\.db(?:-wal|\.tep\/[0-9a-f]{24})?)$/;
export function xepTep(ds) {
  const nhom = new Map();
  for (const f of ds) {
    const p = f.webkitRelativePath || f.name;
    let m = p.match(CHUNG);
    if (!m && (m = p.match(ROI))) m[2] = 'ca/' + m[2];
    if (!m || /(^|\/)nhap-cu-/.test(m[1] || '')) continue;
    const g = m[1] || '';
    if (!nhom.has(g)) nhom.set(g, []);
    nhom.get(g).push([m[2], f]);
  }
  // Ca tự lưu trong luu-tru là bản chép của ca ở ngoài: chỉ nhập khi người dùng chọn riêng chúng.
  const ds1 = [...nhom].filter(([, g]) => g.some(([t]) => t.startsWith('ca/') || t === 'trung-tam.db')), ngoai = ds1.filter(([g]) => !/(^|\/)luu-tru(\/|$)/.test(g));
  return ngoai.length ? ngoai : ds1;
}

const chonThuMuc = () => new Promise(r => {
  const i = h('input', { type: 'file', multiple: true, onchange: () => r([...i.files]) });
  i.webkitdirectory = true;
  i.addEventListener('cancel', () => r(null));
  i.click();
});

async function guiThuMuc(ds, bao) {
  let nhom = xepTep(ds);
  // Chọn thư mục bên ngoài thì có thể trúng cả thư mục máy chủ này đang dùng: nhận ra nhờ mã của lần chạy hiện tại.
  const { lan_chay } = await api(D), day = [];
  for (const f of ds) if (f.name === 'lan-chay.txt' && (await f.text().catch(() => '')) === lan_chay) day.push(f.webkitRelativePath.replace(/\/?[^/]*$/, ''));
  if (nhom.length && nhom.every(([g]) => day.includes(g))) throw new LoiAPI(400, { loi: 'Đây chính là thư mục máy chủ này đang dùng.' });
  nhom = nhom.filter(([g]) => !day.includes(g));
  if (!nhom.length) throw new LoiAPI(400, { loi: 'Không thấy dữ liệu KhaoThi trong thư mục này. Chọn đúng thư mục KhaoThi-DuLieu của bản cũ.' });
  let gop = null;
  const them = k => { if (!gop) gop = k; else for (const [t, v] of Object.entries(k)) gop[t] = Array.isArray(v) ? [...gop[t], ...v] : gop[t] + v; };
  const mot = async tep => {
    const { lo } = await api(D, { viec: 'mo_lo' });
    const tong = tep.reduce((s, [, f]) => s + f.size, 0), hang = [...tep];
    let xong = 0;
    const gui = async () => {
      for (let x; (x = hang.shift());) {
        let r;
        try { r = await fetch(`${D}/tep?lo=${lo}&ten=${encodeURIComponent(x[0])}`, { method: 'POST', headers: { 'Content-Type': 'application/octet-stream' }, body: x[1] }); }
        catch { hang.length = 0; throw new LoiAPI(400, { loi: `Không đọc được tệp ${x[1].name}. Đóng chương trình KhaoThi cũ rồi chọn lại thư mục.` }); }
        if (!r.ok) { hang.length = 0; throw new LoiAPI(r.status, await r.json().catch(() => null)); }
        xong += x[1].size;
        bao(`Đang đọc thư mục cũ, ${coTep(xong)} trên ${coTep(tong)}…`);
      }
    };
    await Promise.all([gui(), gui(), gui(), gui()]);
    them(await nhap({ lo }, bao));
  };
  for (const [ten, tep] of nhom) {
    try { await mot(tep); }
    catch (e) { if (nhom.length === 1 || !e.ma || e.ma === 401 || e.ma === 409) throw e; them({ ca: 0, de: 0, da_co: 0, tai_khoan: 0, truong: 0, ban_do: 0, thieu_tep: 0, bo_ca: 0, khac: [], hong: [`${ten}: ${e.message}`] }); }
  }
  return gop;
}

// tomTat là những gì vừa nhập, kèm phần cần người dùng để ý.
function tomTat(k) {
  const them = [k.ca && so(k.ca) + ' kỳ thi', k.de && so(k.de) + ' đề', k.tai_khoan && so(k.tai_khoan) + ' tài khoản', k.truong && so(k.truong) + ' trường', k.ban_do && so(k.ban_do) + ' bản đồ chương trình'].filter(Boolean);
  return [
    h('p.bao.duoc', them.length ? `Đã thêm ${them.join(', ')}.` : 'Mọi kỳ thi trong thư mục đó đã có sẵn ở đây.', them.length > 0 && k.da_co > 0 && ` ${so(k.da_co)} kỳ thi đã có sẵn nên giữ nguyên.`),
    k.hong.length > 0 && h('div.bao.loi', h('p', 'Phần không đọc được:'), k.hong.map(x => h('p.nho', x)), h('p.nho', 'Thư mục cũ còn nguyên. Nếu còn bản sao lưu khác thì nhập thêm từ bản đó.')),
    k.khac.length > 0 && h('p.bao.canh', `Ở máy cũ có nhiều bài nộp hơn, nhưng kỳ thi này ở đây cũng đã có học sinh làm nên giữ bản ở đây: ${k.khac.join(', ')}.`),
    k.thieu_tep > 0 && h('p.bao.canh', `Thư mục cũ thiếu ${so(k.thieu_tep)} tệp học sinh đã nộp. Các tệp này nằm trong những thư mục có đuôi .db.tep, cạnh tệp kỳ thi.`),
    k.bo_ca > 0 && h('p.bao.canh', `Máy này chỉ soạn đề nên ${so(k.bo_ca)} kỳ thi không được nhập. Nhập các kỳ thi đó ở máy tổ chức thi.`),
  ];
}

const canXem = k => k.hong.length + k.khac.length + k.thieu_tep + k.bo_ca > 0;
const dongNguon = n => h('div', h('b', [n.ten, n.so_ca ? so(n.so_ca) + ' kỳ thi' : 'Đề đã soạn, chưa có kỳ thi'].filter(Boolean).join(', ')),
  h('div.mo.nho', { style: 'overflow-wrap:anywhere' }, `Dùng lần cuối ngày ${ngay(n.luc)}. ${n.duong}`));

// khungNhap: danh sách thư mục tìm thấy, nút chọn thư mục khác và tiến độ. xong(kết quả) chạy sau mỗi lượt nhập.
function khungNhap({ chuNut, loc = () => true, tu = true, khiChay, khiHong, xong, nutChon = 'Chọn thư mục khác' }) {
  const ds = h('div'), bao = h('p.bao', { role: 'status', hidden: true }), kq = h('div.xep', { hidden: true });
  const nut = [];
  const khoa = b => nut.forEach(n => { n.disabled = b; });
  const chay = async viec => {
    khoa(true); kq.hidden = true; bao.hidden = false; khiChay?.();
    try {
      const k = await viec(s => { bao.textContent = s + ' Đừng đóng trang này.'; });
      thay(kq, tomTat(k)); kq.hidden = false;
      await xong?.(k);
    } catch (e) { thay(kq, h('p.bao.loi', { role: 'alert' }, e.message)); kq.hidden = false; khiHong?.(); }
    finally { bao.hidden = true; khoa(false); }
  };
  const tai = async lai => {
    let k;
    try { k = await timDuLieuCu(lai); } catch { return; }
    const co = (k.tim || []).filter(loc);
    nut.length = 2;
    thay(ds, co.map(n => {
      const b = h('button.nut.gon' + (n.moi ? '.chinh' : ''), { type: 'button', onclick: () => chay(s => nhap({ duong: n.duong }, s)).then(() => tai()) }, n.moi || !n.so_ca ? chuNut : 'Nhập lại');
      nut.push(b);
      return h('div.ky', dongNguon(n), tu && n.so_ca > 0 && h('span.nho', n.moi ? `${so(n.moi)} kỳ thi chưa có ở đây` : 'Đã có đủ ở đây'), b);
    }));
    return co;
  };
  const chon = h('button.nut', { type: 'button', onclick: async () => { const f = await chonThuMuc(); if (f) await chay(s => guiThuMuc(f, s)).then(() => tai()); } }, nutChon);
  const lai = h('button.nut', { type: 'button', onclick: async () => { khoa(true); bao.hidden = false; bao.textContent = 'Đang tìm trên máy này…'; const co = await tai(true); bao.hidden = true; khoa(false); if (!co?.length) mach('Không thấy thư mục dữ liệu nào khác trên máy này'); } }, 'Tìm lại');
  nut.push(chon, lai);
  return { ds, bao, kq, chon, lai, tai };
}

// Mục “Dữ liệu cũ” trên trang Máy chủ.
export function mucDuLieuCu(toi) {
  const k = khungNhap({ chuNut: 'Nhập vào đây' });
  if (toi.tai_cho) k.tai();
  return h('section.to.xep', h('h2', 'Dữ liệu cũ'),
    h('p', 'Kỳ thi cũ nằm trong thư mục KhaoThi-DuLieu của bản trước hoặc của máy cũ. Nhập vào đây thì thấy lại đủ đề, danh sách, bài làm, điểm và tài khoản giáo viên. Thư mục cũ giữ nguyên, kỳ thi đang có ở đây không bị đè.'),
    k.ds, k.bao, k.kq, h('div.hang', k.chon, toi.tai_cho && k.lai),
    h('p.mo.nho', 'Đóng chương trình cũ trước khi nhập. Trình duyệt hỏi có tải các tệp lên không thì chọn Tải lên: tệp chỉ đi vào máy chủ này.'));
}

// Lời nhắc trên danh sách ca thi, khi có dữ liệu cũ mà ca trong đó chưa có ở đây.
const KHO = 'ktqg.bo_nhac_cu';
export async function nhacDuLieuCu(noi, toi, xong) {
  if (!toi.quan_tri || !toi.tai_cho || toi.vai === 'du_phong') return;
  let ds, bo = [];
  try { bo = JSON.parse(localStorage.getItem(KHO)) || []; } catch { /* chưa có */ }
  try { ds = (await timDuLieuCu()).tim.filter(n => n.moi > 0 && !bo.includes(n.duong + n.moi)); } catch { return; }
  const n = ds[0];
  if (!n || !noi.isConnected) return;
  const chu = h('p', h('b', `Tìm thấy ${so(n.moi)} kỳ thi cũ chưa có ở đây.`), h('span.nho', { style: 'display:block;overflow-wrap:anywhere' }, n.duong));
  const nhanh = h('button.nut.gon.chinh', { onclick: async () => {
    nhanh.disabled = sau.disabled = true;
    try {
      const k = await nhap({ duong: n.duong }, s => { chu.textContent = s; });
      thay(noi);
      if (canXem(k)) hop({ ten: 'Đã nhập dữ liệu cũ', nut: null, huy: 'Đóng', noiDung: tomTat(k) }); else mach(`Đã thêm ${so(k.ca)} kỳ thi cũ`);
      await xong();
      nhacDuLieuCu(noi, toi, xong);
    } catch (e) { chu.textContent = e.message; nhanh.disabled = sau.disabled = false; }
  } }, 'Nhập vào đây');
  const sau = h('button.nut.gon', { onclick: () => { try { localStorage.setItem(KHO, JSON.stringify([...bo, n.duong + n.moi].slice(-20))); } catch { /* đầy */ } thay(noi); mach('Muốn nhập sau thì vào mục Máy chủ, phần Dữ liệu cũ'); } }, 'Để sau');
  thay(noi, h('div.bao.nhac-cu', chu, h('div.hang', nhanh, sau)));
}

// Trang thiết lập lần đầu: dùng tiếp trọn dữ liệu cũ thay cho tạo tài khoản mới. bieuMau(hiện) ẩn khung tạo tài khoản khi đang chuyển.
export function dungTiepDuLieuCu(bieuMau) {
  const k = khungNhap({ chuNut: 'Dùng tiếp', tu: false, loc: n => n.day_du, nutChon: 'Chọn thư mục dữ liệu cũ', khiChay: () => {
    if (e.hidden) { thay(e, h('h2', 'Chuyển dữ liệu cũ'), k.bao, k.kq); e.hidden = false; } // chọn tay thì tiến độ cũng hiện ở khung trên
    e.scrollIntoView({ block: 'nearest' });
    bieuMau(false);
  }, khiHong: () => bieuMau(true), xong: () => {
    thay(e, h('h2', 'Đã chuyển xong dữ liệu cũ'), k.kq, h('p', 'Đăng nhập bằng đúng tên đăng nhập và mật khẩu đã dùng ở bản cũ.'), h('div', h('a.nut.chinh.lon', { href: '/giao-vien' }, 'Đăng nhập')));
  } });
  const nhieu = h('p.mo.nho', { hidden: true }, 'Chọn thư mục dùng gần đây nhất. Các thư mục còn lại nhập thêm được sau khi đăng nhập, ở mục Máy chủ.');
  const e = h('section.to.xep', { hidden: true }, h('h2', 'Đã dùng KhaoThi trước đây?'),
    h('p', 'Tìm thấy dữ liệu cũ trên máy này. Bấm Dùng tiếp để chuyển kỳ thi, đề, điểm và tài khoản sang bản này rồi đăng nhập như cũ.'), nhieu, k.ds, k.bao, k.kq);
  const chan = h('div.xep', h('p.mo.nho', 'Đã dùng KhaoThi trước đây mà chưa thấy dữ liệu cũ? Đóng chương trình cũ rồi chọn thư mục KhaoThi-DuLieu của bản đó.'), h('div', k.chon));
  k.tai().then(co => { if (co?.length) e.hidden = false; nhieu.hidden = !(co?.length > 1); });
  return { khung: e, chan };
}
