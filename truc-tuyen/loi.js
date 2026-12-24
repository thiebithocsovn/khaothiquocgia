export class Loi extends Error { constructor(ma, chu, them) { super(chu); this.ma = ma; this.them = them; } }
export const loi = (ma, chu, them) => new Loi(ma, chu, them);
export const gon = s => String(s ?? '').normalize('NFC').replace(/\s+/g, ' ').trim();
export function chu(s, ten, it, nhieu) {
  const g = gon(s), n = [...g].length;
  if (n < it || n > nhieu) throw loi(400, `${ten} cần từ ${it} đến ${nhieu} ký tự.`);
  return g;
}
