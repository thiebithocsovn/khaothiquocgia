// Mật khẩu, mã và khóa. Chỉ dùng phần mật mã có sẵn của Node.
import crypto from 'node:crypto';
import { promisify } from 'node:util';

const scrypt = promisify(crypto.scrypt), THAM_SO = { N: 1 << 15, r: 8, p: 1, maxmem: 64 << 20 };

export const bam = s => crypto.createHash('sha256').update(s).digest('base64url');
export const ngauNhien = n => crypto.randomBytes(n).toString('base64url');
export const chuSo = n => Array.from({ length: n }, () => crypto.randomInt(10)).join('');
export function bangNhau(a, b) { // so mà không lộ thời gian
  const x = crypto.createHash('sha256').update(String(a)).digest(), y = crypto.createHash('sha256').update(String(b)).digest();
  return crypto.timingSafeEqual(x, y);
}

export async function bamMatKhau(mk) {
  const muoi = crypto.randomBytes(16);
  return `scrypt$${muoi.toString('base64url')}$${(await scrypt(mk.normalize('NFC'), muoi, 32, THAM_SO)).toString('base64url')}`;
}
export async function dungMatKhau(b, mk) {
  const [kieu, muoi, dung] = String(b).split('$');
  if (kieu !== 'scrypt' || !dung) return false;
  return crypto.timingSafeEqual(await scrypt(String(mk).normalize('NFC'), Buffer.from(muoi, 'base64url'), 32, THAM_SO), Buffer.from(dung, 'base64url'));
}

// Mã ghép máy chủ: bỏ các chữ dễ đọc nhầm (0, O, 1, I, L).
const CHU = 'ABCDEFGHJKMNPQRSTUVWXYZ23456789';
export const taoMaGhep = () => Array.from({ length: 12 }, (_, i) => (i && i % 4 === 0 ? '-' : '') + CHU[crypto.randomInt(CHU.length)]).join('');
export const gonMa = s => String(s ?? '').toUpperCase().replace(/[^A-Z0-9]/g, '');

const khoaTu = bi => crypto.hkdfSync('sha256', bi, 'khao-thi', 'mat-khau-tam', 32);
export function khoaKin(bi, v) {
  const iv = crypto.randomBytes(12), c = crypto.createCipheriv('aes-256-gcm', Buffer.from(khoaTu(bi)), iv);
  return Buffer.concat([iv, c.update(JSON.stringify(v)), c.final(), c.getAuthTag()]).toString('base64');
}
export function moKin(bi, s) {
  const b = Buffer.from(s, 'base64'), d = crypto.createDecipheriv('aes-256-gcm', Buffer.from(khoaTu(bi)), b.subarray(0, 12));
  d.setAuthTag(b.subarray(-16));
  return JSON.parse(Buffer.concat([d.update(b.subarray(12, -16)), d.final()]));
}
