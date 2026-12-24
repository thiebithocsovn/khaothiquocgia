// Bảng báo nhanh: máy chủ trường hỏi mỗi phút xem có lệnh mới không mà không phải đánh thức cơ sở dữ liệu.
// Nằm trong bộ nhớ đệm của Vercel nên có thể mất bất cứ lúc nào. Mất thì máy vẫn nhận lệnh ở lần đồng bộ đều đặn kế tiếp.
const KHOA = 'khao-thi-bao', XEM = 150_000;

export function taoBao(dem, gio) {
  let nho = { luc: 0, xem: 0, lenh: {} }, xemLuc = 0;
  // Lấy bản mới hơn giữa bộ nhớ đệm chung và bộ nhớ của chính hàm này.
  const doc = async () => { let v; try { v = await dem?.get(KHOA); } catch { /* dùng bản trong bộ nhớ */ } return v?.luc >= nho.luc ? v : nho; };
  const ghi = async v => { v = nho = { ...v, luc: gio() }; try { await dem?.set(KHOA, v, { ttl: 3600 }); } catch { /* xem chú thích đầu tệp */ } };
  return {
    async hoi(may) { const v = await doc(); return { co: !!v.lenh[may], xem: v.xem > gio() }; },
    async coLenh(ds) { const v = await doc(); await ghi({ ...v, lenh: { ...v.lenh, ...Object.fromEntries(ds.map(m => [m, 1])) } }); },
    async het(may) { const v = await doc(); if (!v.lenh[may]) return; const lenh = { ...v.lenh }; delete lenh[may]; await ghi({ ...v, lenh }); },
    async dangXem() { if (gio() - xemLuc < 50_000) return; xemLuc = gio(); await ghi({ ...await doc(), xem: gio() + XEM }); },
  };
}
