// Chạy thử quản trị trung tâm trên máy lập trình: npm run chay
//   CSDL_THU=postgres://… MA_THIET_LAP=… CONG=8600 TRANG=_trang node truc-tuyen/chay-thu.js
import http from 'node:http';
import fs from 'node:fs/promises';
import path from 'node:path';
import pg from 'pg';
import { taoUngDung } from './ung-dung.js';

const cong = Number(process.env.CONG || 8600), goc = path.resolve(process.env.TRANG || '_trang');
const { xuLy } = taoUngDung({ pool: new pg.Pool({ connectionString: process.env.CSDL_THU }), maThietLap: process.env.MA_THIET_LAP || 'thu', biMat: 'chay-thu' });
const LOAI = { html: 'text/html; charset=utf-8', js: 'text/javascript; charset=utf-8', css: 'text/css; charset=utf-8', svg: 'image/svg+xml', json: 'application/json', woff2: 'font/woff2' };

http.createServer(async (q, r) => {
  const u = new URL(q.url, `http://${q.headers.host}`);
  if (u.pathname.startsWith('/api/')) {
    const b = []; for await (const x of q) b.push(x);
    const k = await xuLy(new Request(u, { method: q.method, headers: { ...q.headers, 'x-real-ip': q.socket.remoteAddress }, body: ['GET', 'HEAD'].includes(q.method) ? undefined : Buffer.concat(b) }));
    r.writeHead(k.status, Object.fromEntries(k.headers)); return r.end(Buffer.from(await k.arrayBuffer()));
  }
  const f = path.join(goc, decodeURIComponent(u.pathname), u.pathname.endsWith('/') ? 'index.html' : '');
  try { if (!f.startsWith(goc)) throw 0; const b = await fs.readFile(f); r.writeHead(200, { 'Content-Type': LOAI[f.split('.').pop()] || 'application/octet-stream', 'Cache-Control': 'no-store' }); r.end(b); } catch { r.writeHead(404); r.end('Không có trang này'); }
}).listen(cong, () => console.log('Quản trị trung tâm: http://localhost:' + cong + '/quan-tri/'));
