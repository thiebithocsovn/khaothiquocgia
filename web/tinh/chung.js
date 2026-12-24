// Tiện ích dùng chung cho mọi trang.
export const $ = (s, g = document) => g.querySelector(s);

// Trang học sinh trên GitHub nằm khác nơi với máy chủ, nên phải ghi rõ địa chỉ máy chủ. Bình thường để trống.
export let MAY_CHU = '';
export function datMayChu(url) { MAY_CHU = url; }

// h('button.nut', {onclick}, 'chữ', nút con): tạo phần tử. Chữ luôn được chèn dạng văn bản, không phải HTML.
export function h(the, tt, ...con) {
  const [ten, ...lop] = the.split('.');
  const e = document.createElement(ten || 'div');
  if (lop.length) e.className = lop.join(' ');
  if (tt === 0 || tt && (typeof tt !== 'object' || tt instanceof Node || Array.isArray(tt))) { con.unshift(tt); tt = null; }
  for (const [k, v] of Object.entries(tt || {})) {
    if (v == null || v === false) continue;
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'html') e.innerHTML = v; // chỉ dùng cho nội dung câu hỏi đã làm sạch
    else if (k === 'value' || k === 'checked' || k === 'disabled') e[k] = v;
    else e.setAttribute(k, v === true ? '' : v);
  }
  for (const c of con.flat(3)) if (c != null && c !== false) e.append(c);
  return e;
}

export function thay(e, ...con) { e.replaceChildren(...con.flat(3).filter(c => c != null && c !== false)); return e; }

export class LoiAPI extends Error { constructor(ma, k) { super(k?.loi || 'Không liên lạc được máy chủ.'); this.ma = ma; this.k = k || {}; } }

export async function api(duong, than, pt) {
  const o = { method: pt || (than === undefined ? 'GET' : 'POST'), headers: {}, credentials: MAY_CHU ? 'omit' : 'same-origin' };
  if (than instanceof FormData) o.body = than;
  else if (than !== undefined) { o.body = JSON.stringify(than); o.headers['Content-Type'] = 'application/json'; }
  let r;
  try { r = await fetch(MAY_CHU + duong, o); } catch { throw new LoiAPI(0); }
  const k = await r.json().catch(() => null);
  if (!r.ok) throw new LoiAPI(r.status, k);
  return k;
}

// Tên trường, thông báo và dòng hỗ trợ do quản trị đặt. Nhớ lần đọc trước, để máy chủ chưa kịp trả lời thì trang vẫn hiện đúng tên.
const KHO_TRUONG = 'ktqg.truong';
export function truongDaNho() { try { return JSON.parse(localStorage.getItem(KHO_TRUONG)) || {}; } catch { return {}; } }
export async function docTruong() {
  try { const t = await api('/api/trang-chu'); try { localStorage.setItem(KHO_TRUONG, JSON.stringify(t)); } catch { /* đầy */ } return t; } catch { return truongDaNho(); }
}

export function mach(chu, loi) {
  let g = $('#mach');
  if (!g) document.body.append(g = h('div', { id: 'mach', role: 'status' }));
  const e = h(loi ? 'div.loi' : 'div', chu);
  g.append(e);
  while (g.children.length > 2) g.firstChild.remove();
  setTimeout(() => e.remove(), loi ? 7000 : 3500);
}

// Chạy một việc khi bấm nút: khóa nút trong lúc chờ, hiện lỗi nếu có.
export async function lam(nut, viec, xong) {
  if (nut) nut.disabled = true;
  try { const k = await viec(); if (xong) mach(xong); return k; }
  catch (e) { mach(e.message, true); }
  finally { if (nut) nut.disabled = false; }
}

// Hộp thoại có biểu mẫu. luu(form) ném lỗi thì hộp vẫn mở và hiện lỗi.
export function hop({ ten, noiDung = [], nut = 'Đồng ý', kieu = 'chinh', luu, rong, huy = 'Thôi' }) {
  return new Promise(tra => {
    const loi = h('p.bao.loi', { hidden: true, role: 'alert' });
    const ok = nut && h('button.nut.' + kieu, { type: 'submit' }, nut);
    const d = h(rong ? 'dialog.rong' : 'dialog', { 'aria-label': ten },
      h('form', { onsubmit: async ev => {
        ev.preventDefault();
        if (ok) ok.disabled = true;
        loi.hidden = true;
        try { const k = luu ? await luu(ev.target) : true; d.close(); tra(k ?? true); }
        catch (e) { loi.textContent = e.message; loi.hidden = false; }
        finally { if (ok) ok.disabled = false; }
      } }, h('h2', ten), noiDung, loi,
      h('div.cuoi', h('button.nut', { type: 'button', onclick: () => { d.close(); tra(null); } }, huy), ok)));
    d.addEventListener('cancel', () => tra(null));
    d.addEventListener('close', () => d.remove());
    document.body.append(d);
    d.showModal();
  });
}

export const chep = s => Promise.resolve().then(() => navigator.clipboard.writeText(s)).then(() => mach('Đã chép'), () => hop({ ten: 'Chép đoạn này', nut: null, huy: 'Đóng', noiDung: [h('textarea', { rows: 3, readonly: true, style: 'width:100%;font-size:16px', onfocus: ev => ev.target.select() }, s)] }));

export const hai = n => String(n).padStart(2, '0');
export const gioPhut = ms => { const d = new Date(ms); return hai(d.getHours()) + ':' + hai(d.getMinutes()); };
export const gioGiay = ms => gioPhut(ms) + ':' + hai(new Date(ms).getSeconds());
export const ngay = x => { const d = new Date(x); return `${hai(d.getDate())}/${hai(d.getMonth() + 1)}/${d.getFullYear()}`; };
export const ngayGio = x => `${gioPhut(new Date(x).getTime())} ngày ${ngay(x)}`;
export function dongHo(ms) {
  const s = Math.max(0, Math.ceil(ms / 1000)), g = Math.floor(s / 3600);
  return (g ? g + ':' : '') + hai(Math.floor(s / 60) % 60) + ':' + hai(s % 60);
}
// Giá trị cho ô chọn ngày giờ của trình duyệt, theo giờ của máy đang xem.
export const gioO = x => { const g = new Date(x); return `${g.getFullYear()}-${hai(g.getMonth() + 1)}-${hai(g.getDate())}T${hai(g.getHours())}:${hai(g.getMinutes())}`; };
// Cùng ngày với hôm nay thì chỉ ghi giờ.
export const gioGon = x => ngay(x) === ngay(Date.now()) ? gioPhut(x) : ngayGio(x);
export const diem = x => x.toLocaleString('vi-VN', { maximumFractionDigits: 2 });

export function congThuc(e) {
  globalThis.renderMathInElement?.(e, { delimiters: [{ left: '$$', right: '$$', display: true }, { left: '$', right: '$', display: false }], throwOnError: false });
  return e;
}

const anh = (s, chu) => s && /^data:image\//.test(s) ? h('img', { src: s, alt: chu }) : null;

// Loại tệp học sinh được nộp: tên và các đuôi. Phải khớp CacLoaiTep trong noidung/thuchanh.go.
export const LOAI_TEP = {
  word: ['Word (.docx)', '.docx'],
  excel: ['Excel (.xlsx)', '.xlsx'],
  powerpoint: ['PowerPoint (.pptx)', '.pptx'],
  pdf: ['PDF (.pdf)', '.pdf'],
  anh: ['Hình ảnh (.png, .jpg)', '.png,.jpg,.jpeg,.bmp,.gif,.webp'],
  video: ['Video (.mp4, .webm, .mov)', '.mp4,.webm,.mov,.m4v'],
  scratch: ['Scratch (.sb3)', '.sb3'],
  python: ['Python (.py)', '.py'],
};
export const chuY = i => String.fromCharCode(97 + i) + ')';
export const coTep = n => n >= 1073741824 ? (n / 1073741824).toLocaleString('vi-VN', { maximumFractionDigits: 2 }) + ' GB' : n < 1048576 ? Math.max(1, Math.round(n / 1024)) + ' KB' : (n / 1048576).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) + ' MB';

// Phần đề của một câu: đoạn dẫn, nội dung, hình, các ý thực hành. Không có phần chọn đáp án.
export function deCau(c, truoc) {
  return [
    c.dan && c.dan !== truoc?.dan && h('div.dan', { html: c.dan }),
    h('div.nd', h('strong', `Câu ${c.so}. `), h('span', { html: c.nd }), anh(c.anh, `Hình của câu ${c.so}`)),
    c.y?.length > 0 && cacY(c.y),
  ];
}
export const cacY = ds => h('div.cac-y', ds.map((y, i) => h('div', h('b', chuY(i)), h('span', phuongAn(y)))));
export const phuongAn = p => [h('span', { html: p.nd }), anh(p.anh, 'Hình của phương án')];

export function khongMatKhi(ham, ms) { // lặp lại, không chồng nhau, dừng khi trang bị ẩn
  let chay = true;
  (async () => { while (chay) { if (!document.hidden) await ham().catch(e => console.error(e)); await new Promise(r => setTimeout(r, ms)); } })();
  return () => { chay = false; };
}

export function chonFile(duoi, nhieu) {
  return new Promise(r => {
    const i = h('input', { type: 'file', accept: duoi, multiple: nhieu, onchange: () => r([...i.files]) });
    i.click();
  });
}
