// Chạy trong khung cách ly (sandbox) của trang chấm: nhận nội dung một tệp Word hoặc PowerPoint rồi vẽ ra.
// Khung này không có quyền gì ở trang giáo viên, và CSP không cho gọi ra mạng.
(() => {
  'use strict';
  const goc = new URL('.', document.currentScript.src), ban = new URL(document.currentScript.src).search;
  const tin = document.getElementById('tin'), tep = document.getElementById('tep');
  const nap = t => new Promise((r, l) => { const s = document.createElement('script'); s.src = new URL('thu-vien/' + t + '.min.js' + ban, goc).href; s.onload = r; s.onerror = () => l(new Error('thiếu phần xem tệp')); document.head.append(s); });
  const bao = (loai, them) => parent.postMessage({ xemTep: loai, ...them }, '*');

  // Tệp do học sinh gửi: liên kết trong bài chỉ hiện chữ, không bấm được.
  const boLienKet = () => { for (const a of tep.querySelectorAll('a')) { a.title = a.getAttribute('href') || ''; a.removeAttribute('href'); a.removeAttribute('target'); } };

  // Dấu đầu dòng của Word là chữ trong phông Symbol, Wingdings. Máy thiếu phông thì mất dấu, nên đổi sang chữ thường có sẵn.
  const DAU = { '\uf0b7': '•', '\uf0a7': '▪', '\uf0fc': '✓', '\uf0d8': '➢', '\uf076': '❖', '\uf0a8': '□', '\uf0e0': '→', '\uf02d': '–', '\uf0be': '—' };
  const doiDau = s => s.replace(/[\uf020-\uf0ff]/g, c => DAU[c] || '•');
  function suaDau() {
    for (const s of tep.querySelectorAll('style')) if (/[\uf020-\uf0ff]/.test(s.textContent)) s.textContent = doiDau(s.textContent).replace(/font-family:\s*"?(Symbol|Wingdings[^;"]*)"?/g, 'font-family: sans-serif');
    const w = document.createTreeWalker(tep, NodeFilter.SHOW_TEXT);
    while (w.nextNode()) if (w.currentNode.parentNode.tagName !== 'STYLE' && /[\uf020-\uf0ff]/.test(w.currentNode.data)) w.currentNode.data = doiDau(w.currentNode.data);
  }

  function vuaKhung() { // trang giấy rộng hơn khung thì thu lại cho vừa
    const t = tep.querySelector('section.trang'); if (!t) return;
    tep.style.zoom = 1;
    tep.style.zoom = Math.min(1, (document.documentElement.clientWidth - 24) / t.offsetWidth);
  }

  async function word(b) {
    await nap('xem-word');
    await VE_WORD(b, tep, tep, { className: 'trang', inWrapper: true, breakPages: true, ignoreLastRenderedPageBreak: false, renderAltChunks: false, renderComments: false, useBase64URL: true, experimental: true });
    suaDau(); boLienKet(); vuaKhung();
    addEventListener('resize', vuaKhung);
  }
  async function pptx(b) {
    await nap('xem-pptx');
    const v = await VE_PPTX.PptxViewer.open(b, tep, { zipLimits: VE_PPTX.RECOMMENDED_ZIP_LIMITS, pdfjs: false, fitMode: 'contain', renderMode: 'list', lazyMedia: true, lazySlides: true, listOptions: { windowed: true, initialSlides: 3, batchSize: 4 }, onSlideRendered: boLienKet });
    boLienKet();
    return { so: v.slideCount };
  }
  const VE = { docx: word, pptx };

  addEventListener('message', async ev => {
    if (ev.source !== parent || !ev.data?.tep || !Object.hasOwn(VE, ev.data.loai)) return;
    try { const k = await VE[ev.data.loai](ev.data.tep); tin.hidden = true; bao('xong', k); }
    catch (e) { console.error(e); tep.replaceChildren(); tin.hidden = false; tin.className = 'loi'; tin.textContent = 'Không xem được tệp này. Tệp có thể bị hỏng, có mật khẩu, hoặc sai loại. Bấm “Tải về” để mở bằng phần mềm trên máy.'; bao('loi'); }
  });
  addEventListener('click', ev => { if (ev.target.closest('a')) ev.preventDefault(); }, true);
  bao('san');
})();
