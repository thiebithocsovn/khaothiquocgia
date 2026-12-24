// Bảng báo nhanh: máy chủ trường hỏi mỗi phút xem có lệnh mới không mà không phải đánh thức cơ sở dữ liệu.
// Nằm trong bộ nhớ đệm của Vercel nên có thể mất bất cứ lúc nào. Mất thì máy vẫn nhận lệnh ở lần đồng bộ đều đặn kế tiếp.
const KHOA = 'khao-thi-bao', XEM = 150_000;

export function taoBao(dem, gio) {
  let nho = { xem: 0, lenh: {} }, xemLuc = 0;
  const doc = async () => { try { return dem ? await dem.get(KHOA) || { xem: 0, lenh: {} } : nho; } catch { return { xem: 0, lenh: {} }; } };
  const ghi = async v => { nho = v; try { await dem?.set(KHOA, v, { ttl: 3600 }); } catch { /* xem chú thích đầu tệp */ } };
  return {
    async hoi(may) { const v = await doc(); return { co: !!v.lenh[may], xem: v.xem > gio() }; },
    async coLenh(ds) { const v = await doc(); await ghi({ ...v, lenh: { ...v.lenh, ...Object.fromEntries(ds.map(m => [m, 1])) } }); },
    async het(may) { const v = await doc(); if (!v.lenh[may]) return; const lenh = { ...v.lenh }; delete lenh[may]; await ghi({ ...v, lenh }); },
    async dangXem() { if (gio() - xemLuc < 50_000) return; xemLuc = gio(); await ghi({ ...await doc(), xem: gio() + XEM }); },
  };
}
