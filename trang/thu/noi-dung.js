// Viết nội dung câu hỏi vào trang: chữ thường giữ nguyên, phần giữa hai dấu $ là
// công thức. Chữ luôn đi qua textContent nên nội dung trong Excel không chạy được mã.
export function vietNoiDung(o, chu) {
  chu.split(/(?<!\\)\$/).forEach((doan, i, tat) => {
    const congThuc = i % 2 === 1 && i < tat.length - 1;
    const the = document.createElement('span');
    if (congThuc && globalThis.katex) {
      globalThis.katex.render(doan, the, { throwOnError: false });
    } else {
      the.textContent = (i % 2 === 1 ? '$' : '') + doan.replaceAll('\\$', '$') + (congThuc ? '$' : '');
      the.className = 'chu';
    }
    if (doan || i % 2 === 1) o.append(the);
  });
  return o;
}
