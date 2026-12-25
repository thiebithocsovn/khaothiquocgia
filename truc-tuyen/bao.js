// Bảng báo nhanh: máy chủ trường hỏi mỗi phút xem có lệnh mới không mà không phải đánh thức cơ sở dữ liệu.
// Nằm trong bộ nhớ đệm của Vercel nên có thể mất bất cứ lúc nào. Mất thì máy vẫn nhận lệnh ở lần đồng bộ đều đặn kế tiếp.
const KHOA = 'khao-thi-bao', XEM = 150_000, VUA_XEM = 15 * 60_000;
// Máy từ bản 3.21.0 hỏi lại sau chừng này giây: 15 khi đang có người xem trang quản trị, 60 khi vừa có người xem. Lúc vắng người (sau: 0)
// thì theo nhịp nghỉ mà lần đồng bộ gần nhất đã hẹn: ít máy vẫn mỗi phút một lần, đông máy thì giãn ra để không vượt hạn mức của Vercel.
export const nhipNghi = soMay => soMay <= 15 ? 60 : soMay <= 50 ? 180 : 300;

export function taoBao(dem, gio) {
  let nho = { luc: 0, xem: 0, lenh: {} }, xemLuc = 0;
  // Lấy bản mới hơn giữa bộ nhớ đệm chung và bộ nhớ của chính hàm này.
  const doc = async () => { let v; try { v = await dem?.get(KHOA); } catch { /* dùng bản trong bộ nhớ */ } return v?.luc >= nho.luc ? v : nho; };
  const ghi = async v => { v = nho = { ...v, luc: gio() }; try { await dem?.set(KHOA, v, { ttl: 3600 }); } catch { /* xem chú thích đầu tệp */ } };
  return {
    async hoi(may) { const v = await doc(); const con = v.xem - gio(); return { co: !!v.lenh[may], xem: con > 0, sau: con > 0 ? 15 : con > -VUA_XEM ? 60 : 0 }; },
    async coLenh(ds) { const v = await doc(); await ghi({ ...v, lenh: { ...v.lenh, ...Object.fromEntries(ds.map(m => [m, 1])) } }); },
    async het(may) { const v = await doc(); if (!v.lenh[may]) return; const lenh = { ...v.lenh }; delete lenh[may]; await ghi({ ...v, lenh }); },
    async dangXem() { if (gio() - xemLuc < 50_000) return; xemLuc = gio(); await ghi({ ...await doc(), xem: gio() + XEM }); },
  };
}
