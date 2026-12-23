// Chạy trước mọi thứ trong từng trang của phần mềm. Thay đường mạng bằng lời gọi thẳng tới máy chủ
// đang chạy trong trang vỏ, để phần còn lại của phần mềm không phải biết mình ở trên web.
(() => {
  'use strict';
  const goc = parent !== window ? window : opener; // trang in phiếu mở ở thẻ mới, đi nhờ trang đã mở nó
  let vo = null;
  try { vo = goc?.parent?.KHAOTHI_VO; } catch { /* trang khác nguồn */ }
  if (!vo) { location.replace('../'); return; }
  const may = goc.name;
  const TRANG = { '/hoc-sinh': 'thi', '/giam-thi': 'giam-thi', '/giao-vien': 'giao-vien', '/thiet-lap': 'thiet-lap', '/phieu': 'phieu', '/phieu-nop': 'phieu-nop', '/xem-tep': 'xem-tep' };
  const laMayChu = d => d.startsWith('/api/') || d.startsWith('/cai-dat/');

  globalThis.KT = {
    kho: may + '.', matKhau: 'lamthu2026',
    webHocSinh: ma => '../hoc-sinh.html?ca=' + ma, // web học sinh là trang riêng, mở ở thẻ khác
    duong(d) { const [, t, q] = /^([^?#]*)(.*)$/.exec(d); return TRANG[t] ? TRANG[t] + '.html' + q : d; },
    anh(e, d) {
      vo.goi(may, 'GET', d).then(k => { if (k.ma !== 200) throw 0; e.src = URL.createObjectURL(new Blob([k.than], { type: k.dau['content-type'] })); }).catch(() => e.dispatchEvent(new Event('error')));
    },
    // Các file vừa tải ở máy khác (gói đề, kết quả): chọn lại bằng một lần bấm, như cắm chung một USB.
    fileSan(duoi) {
      const ds = vo.usb.filter(f => f.name.endsWith(duoi)).slice(-4).reverse();
      if (!ds.length) return null;
      return new Promise(tra => {
        const d = document.createElement('dialog'), f = document.createElement('form'), t = document.createElement('h2');
        d.setAttribute('aria-label', t.textContent = 'Chọn file'); f.append(t);
        const nut = (chu, lop, viec) => { const n = document.createElement('button'); n.type = 'button'; n.className = 'nut ' + lop; n.style.cssText = 'width:100%;overflow-wrap:anywhere'; n.textContent = chu; n.onclick = () => { d.remove(); tra(viec); }; f.append(n); };
        ds.forEach((x, i) => nut(x.name, i ? '' : 'chinh', [x]));
        nut('Chọn file khác trong máy', '', null);
        nut('Thôi', '', []);
        d.addEventListener('cancel', () => { d.remove(); tra([]); });
        d.append(f); document.body.append(d); d.showModal();
      });
    },
  };

  const that = window.fetch.bind(window);
  window.fetch = async (u, o = {}) => {
    const d = new URL(u, location.href);
    if (!laMayChu(d.pathname)) return that(u, o);
    const dau = Object.fromEntries(new Headers(o.headers));
    let than = null;
    if (o.body != null) { const r = new Response(o.body); than = new Uint8Array(await r.arrayBuffer()); dau['content-type'] ??= r.headers.get('content-type'); }
    const cho = vo.goi(may, o.method || 'GET', d.pathname + d.search, dau, than);
    const k = await (o.signal ? Promise.race([cho, new Promise((_, h) => { const bo = () => h(new DOMException('Đã hủy', 'AbortError')); o.signal.aborted ? bo() : o.signal.addEventListener('abort', bo, { once: true }); })]) : cho);
    return new Response(k.ma === 204 ? null : k.than, { status: k.ma, headers: k.dau });
  };

  addEventListener('click', ev => {
    const a = ev.target.closest?.('a[href]'); if (!a) return;
    const d = a.getAttribute('href');
    if (laMayChu(d)) { ev.preventDefault(); vo.tai(may, d); }
    else if (a.target === '_blank' && !/^https?:/.test(d)) { ev.preventDefault(); window.open(a.href, 'phieu'); }
  });

  // Mỗi thẻ là một máy riêng: chuyển thẻ không tính là học sinh rời màn hình, nhưng bỏ trình duyệt thì có.
  document.hasFocus = () => !document.hidden;
  // Mở toàn màn hình sẽ che mất các thẻ, nên bản web không hỏi.
  document.documentElement.requestFullscreen = undefined;
})();
