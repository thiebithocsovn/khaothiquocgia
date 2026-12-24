// Điểm vào trên Vercel: mọi đường /api/… đi qua đây (xem vercel.json).
import pg from 'pg';
import { attachDatabasePool, getCache } from '@vercel/functions';
import { taoUngDung } from '../truc-tuyen/ung-dung.js';

// verify-full: phải đúng chứng chỉ của máy chủ dữ liệu mới gửi mật khẩu.
const noi = (process.env.DATABASE_URL || process.env.POSTGRES_URL || '').replace(/sslmode=(prefer|require|verify-ca)\b/, 'sslmode=verify-full');
let pool = null;
if (noi) {
  pool = new pg.Pool({ connectionString: noi, max: 5, idleTimeoutMillis: 5000, connectionTimeoutMillis: 15_000 });
  pool.on('error', e => console.error('Kết nối cơ sở dữ liệu bị ngắt:', e.message));
  attachDatabasePool(pool);
  // Hàm và cơ sở dữ liệu nên ở cùng một vùng. Chỉ ghi tên vùng, không ghi địa chỉ.
  console.log(`Vùng của hàm: ${process.env.VERCEL_REGION || 'máy lập trình'}, vùng của cơ sở dữ liệu: ${/\.([a-z]+-[a-z]+-\d)\./.exec(noi)?.[1] || 'không rõ'}`);
}
let dem = null;
try { dem = getCache({ namespace: 'khao-thi' }); } catch (e) { console.error('Không có bộ nhớ đệm:', e.message); }

const { xuLy } = taoUngDung({ pool, khu: process.env.VERCEL_ENV === 'production' ? 'kt' : 'kt_thu', dem, maThietLap: process.env.MA_THIET_LAP || '', biMat: process.env.KHOA_BI_MAT || noi });
export default { fetch: xuLy };
