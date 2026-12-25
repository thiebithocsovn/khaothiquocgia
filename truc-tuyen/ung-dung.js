// Quản trị trung tâm của Khảo Thí Số EDU: một ứng dụng web nhỏ chạy trong một hàm của Vercel.
import zlib from 'node:zlib';
import { promisify } from 'node:util';
import { taoCSDL } from './csdl.js';
import { taoBao } from './bao.js';
import { taoDon } from './don.js';
import { duongQuanTri } from './quan-tri.js';
import { duongMay } from './may.js';
import { duongDangKy } from './dang-ky.js';
import { Loi, loi } from './loi.js';

const giai = promisify(zlib.gunzip), CO_THAN = 4_400_000, CO_GIAI = 24_000_000;

export function taoUngDung({ pool, khu, dem, maThietLap, biMat, gio = Date.now }) {
  const csdl = pool && taoCSDL(pool, khu), bao = taoBao(dem, gio), moi = { csdl, bao, don: taoDon(gio), gio, maThietLap, biMat };
  const duong = [];
  for (const [goc, ds] of [['/api/qt', duongQuanTri(moi)], ['/api/may', duongMay(moi)], ['/api/dang-ky', duongDangKy(moi)]])
    for (const [k, f] of Object.entries(ds)) {
      const [pt, d] = k.split(' ');
      duong.push({ pt, mau: new RegExp('^' + (goc + d).replace(/:\w+/g, '([\\w-]{1,40})') + '$'), qt: goc === '/api/qt', web: goc !== '/api/may', f });
    }
  const tim = (pt, d) => { // đường ghi rõ chữ đứng trước đường có biến
    const co = duong.map(x => ({ ...x, k: x.pt === pt && x.mau.exec(d) })).filter(x => x.k);
    return co.sort((a, b) => a.k.length - b.k.length)[0];
  };

  async function doc(req, x) {
    if (req.method === 'GET') return {};
    const b = Buffer.from(await req.arrayBuffer());
    if (b.length > CO_THAN) throw loi(413, 'Dữ liệu gửi lên quá lớn.');
    if (x.pt === 'PUT') return { tho: b };
    if (!/^application\/json\b/.test(req.headers.get('content-type') || '')) throw loi(415, 'Yêu cầu không đúng dạng.');
    let s = b;
    if (req.headers.get('content-encoding') === 'gzip') s = await giai(b, { maxOutputLength: CO_GIAI }).catch(() => { throw loi(400, 'Yêu cầu không đọc được.'); });
    let than; try { than = JSON.parse(s); } catch { throw loi(400, 'Yêu cầu không đọc được.'); }
    if (!than || typeof than !== 'object' || Array.isArray(than)) throw loi(400, 'Yêu cầu không đúng dạng.');
    return { than };
  }

  async function xuLy(req) {
    const u = new URL(req.url), an = u.protocol === 'https:', ten = an ? '__Host-ktqt' : 'ktqt';
    const tra = (ma, k, them) => Buffer.isBuffer(k) ? new Response(k, { status: ma, headers: { 'Content-Type': 'application/octet-stream', 'Cache-Control': 'no-store' } })
      : new Response(JSON.stringify(k), { status: ma, headers: { 'Content-Type': 'application/json; charset=utf-8', 'Cache-Control': 'no-store', 'X-Content-Type-Options': 'nosniff', ...them } });
    try {
      const x = tim(req.method, u.pathname.replace(/\/+$/, ''));
      if (!x) throw loi(404, 'Không có đường dẫn này.');
      if (!csdl && !u.pathname.startsWith('/api/qt/tinh-trang')) throw loi(503, 'Trang quản trị trung tâm chưa nối cơ sở dữ liệu.');
      const nguon = req.headers.get('origin');
      if (x.web && nguon && URL.parse(nguon)?.host !== u.host) throw loi(403, 'Yêu cầu không đến từ trang này.');
      const phien = (req.headers.get('cookie') || '').split(/;\s*/).find(c => c.startsWith(ten + '='))?.slice(ten.length + 1);
      const { dat, ...k } = await (async () => {
        const v = await x.f({ dau: req.headers, hoi: u.searchParams, ip: req.headers.get('x-real-ip') || '', phien: x.qt ? phien : undefined, ...await doc(req, x) }, ...x.k.slice(1));
        return Buffer.isBuffer(v) ? { dat: undefined, tho: v } : v;
      })();
      if (k.tho) return tra(200, k.tho);
      return tra(200, dat === undefined ? k : { ok: true, ...k }, dat !== undefined && { 'Set-Cookie': `${ten}=${dat}; Path=/; HttpOnly; SameSite=Strict${an ? '; Secure' : ''}; Max-Age=${dat ? 14 * 86400 : 0}` });
    } catch (e) {
      if (e instanceof Loi) return tra(e.ma, { loi: e.message, ...e.them });
      console.error(req.method, u.pathname, e);
      return tra(500, { loi: 'Trang quản trị trung tâm đang gặp lỗi. Thử lại sau ít phút.' });
    }
  }
  return { xuLy };
}
