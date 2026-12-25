// Bảng dữ liệu của quản trị trung tâm. Không có tên, bài làm hay điểm của học sinh.
// Bảng nằm trong khu riêng tên kt, không nằm ở khu public: Neon có cổng đọc dữ liệu qua web (Data API) nhìn vào khu public.
import { bam } from './mat-ma.js';

const BANG = ['cai_dat', 'quan_tri', 'phien', 'dem_sai', 'ma_ghep', 'may', 'phan', 'lenh', 'chuyen', 'chuyen_phan', 'nhat_ky', 'vao', 'ma_truong', 'dang_ky'];
export const chuMa = so => 'KT' + String(so).padStart(4, '0');
// Mỗi máy tự đánh T001, T002 nên mã ở các máy trùng nhau. Mã trường ở đây là một số riêng trên toàn hệ thống, theo trường chứ không theo máy.
// Cấp số cho những trường đã duyệt mà chưa có. Trường gửi lại bao nhiêu lần cũng chỉ dùng một số.
export const CAP_MA = `INSERT INTO kt.ma_truong (truong) SELECT t->>'id' FROM kt.phan p JOIN kt.may m ON m.id = p.may, jsonb_array_elements(p.noi_dung) WITH ORDINALITY x(t, thu)
  WHERE p.ten = 'truong' AND coalesce(t->>'id','') <> '' AND t->>'trang_thai' <> 'cho_duyet' AND NOT EXISTS (SELECT 1 FROM kt.ma_truong c WHERE c.truong = t->>'id')`;
const LUOC_DO = `
CREATE SCHEMA IF NOT EXISTS kt;
REVOKE ALL ON SCHEMA kt FROM PUBLIC;
CREATE TABLE IF NOT EXISTS kt.cai_dat (ten text PRIMARY KEY, gia_tri text NOT NULL);
CREATE TABLE IF NOT EXISTS kt.quan_tri (id text PRIMARY KEY, ho_ten text NOT NULL, dang_nhap text NOT NULL UNIQUE, mat_khau text NOT NULL,
  khoa boolean NOT NULL DEFAULT false, phai_doi boolean NOT NULL DEFAULT false, tao_luc bigint NOT NULL, vao_luc bigint NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS kt.phien (bam text PRIMARY KEY, nguoi text NOT NULL REFERENCES kt.quan_tri ON DELETE CASCADE, tao_luc bigint NOT NULL, dung_luc bigint NOT NULL);
CREATE TABLE IF NOT EXISTS kt.dem_sai (khoa text PRIMARY KEY, so int NOT NULL, tu bigint NOT NULL);
CREATE TABLE IF NOT EXISTS kt.ma_ghep (bam text PRIMARY KEY, ten text NOT NULL, tao_luc bigint NOT NULL, het_luc bigint NOT NULL);
CREATE TABLE IF NOT EXISTS kt.may (id text PRIMARY KEY, ten text NOT NULL, ten_he_thong text NOT NULL DEFAULT '', bam_khoa text NOT NULL, khoa_cong text NOT NULL,
  phien_ban text NOT NULL DEFAULT '', noi_luc bigint NOT NULL, lan_cuoi bigint NOT NULL DEFAULT 0, khoa boolean NOT NULL DEFAULT false, tt jsonb NOT NULL DEFAULT '{}');
ALTER TABLE kt.may ADD COLUMN IF NOT EXISTS chay text NOT NULL DEFAULT '', ADD COLUMN IF NOT EXISTS chay_cu jsonb NOT NULL DEFAULT '[]', ADD COLUMN IF NOT EXISTS trung_luc bigint NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS cho boolean NOT NULL DEFAULT false, ADD COLUMN IF NOT EXISTS xin jsonb NOT NULL DEFAULT '{}', ADD COLUMN IF NOT EXISTS doi_chieu text NOT NULL DEFAULT '';
CREATE TABLE IF NOT EXISTS kt.phan (may text NOT NULL REFERENCES kt.may ON DELETE CASCADE, ten text NOT NULL, bam text NOT NULL, noi_dung jsonb NOT NULL, luc bigint NOT NULL, PRIMARY KEY (may, ten));
CREATE TABLE IF NOT EXISTS kt.lenh (id text PRIMARY KEY, so bigserial, may text NOT NULL, ten_may text NOT NULL, loai text NOT NULL, y jsonb NOT NULL, mo_ta text NOT NULL,
  nguoi text NOT NULL, nguoi_ten text NOT NULL, tao_luc bigint NOT NULL, gui_luc bigint NOT NULL DEFAULT 0, xong_luc bigint NOT NULL DEFAULT 0,
  trang_thai text NOT NULL DEFAULT 'cho', loi text NOT NULL DEFAULT '', ket_qua jsonb, kin text);
CREATE INDEX IF NOT EXISTS lenh_may ON kt.lenh (may, trang_thai, so);
CREATE INDEX IF NOT EXISTS lenh_so ON kt.lenh (so DESC);
CREATE TABLE IF NOT EXISTS kt.chuyen (id text PRIMARY KEY, tu_may text NOT NULL, de text NOT NULL, ten text NOT NULL, nhan jsonb NOT NULL, loi_nhan text NOT NULL, nguoi text NOT NULL, nguoi_ten text NOT NULL,
  so_phan int NOT NULL DEFAULT 0, tao_luc bigint NOT NULL);
CREATE TABLE IF NOT EXISTS kt.chuyen_phan (chuyen text NOT NULL REFERENCES kt.chuyen ON DELETE CASCADE, so int NOT NULL, noi_dung bytea NOT NULL, PRIMARY KEY (chuyen, so));
CREATE TABLE IF NOT EXISTS kt.vao (id text PRIMARY KEY, may text NOT NULL REFERENCES kt.may ON DELETE CASCADE, ve text NOT NULL, tao_luc bigint NOT NULL,
  ma_bam text NOT NULL DEFAULT '', nguoi text NOT NULL DEFAULT '', nguoi_ten text NOT NULL DEFAULT '', het_luc bigint NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS kt.ma_truong (truong text PRIMARY KEY, so serial UNIQUE);
${CAP_MA} ORDER BY m.noi_luc, x.thu ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS kt.dang_ky (id text PRIMARY KEY, loai text NOT NULL, ct jsonb NOT NULL, luc bigint NOT NULL, trang_thai text NOT NULL DEFAULT 'cho', lenh text, xu_luc bigint NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS kt.nhat_ky (id bigserial PRIMARY KEY, luc bigint NOT NULL, nguoi text NOT NULL, nguoi_ten text NOT NULL, viec text NOT NULL, ct text NOT NULL);
` + BANG.map(b => `ALTER TABLE kt.${b} ENABLE ROW LEVEL SECURITY;`).join('\n');

// taoCSDL bọc một nhóm kết nối PostgreSQL. Bảng được lập ở lần dùng đầu tiên. Đã lập đúng bản này rồi thì không chạm tới nữa:
// lệnh lập bảng khóa cả bảng, dễ vướng nhau với các máy đang đồng bộ cùng lúc.
// khu: tên khu dữ liệu. Bản thử trên Vercel dùng khu riêng để không đụng vào dữ liệu thật.
export function taoCSDL(pool, khu = 'kt') {
  if (!/^[a-z_]{2,20}$/.test(khu)) throw new Error('Tên khu dữ liệu không hợp lệ');
  const doi = sql => khu === 'kt' ? sql : sql.replace(/\bkt\b/g, khu);
  let san;
  const dauBan = bam(LUOC_DO), daLap = async c => (await c.query(doi("SELECT gia_tri FROM kt.cai_dat WHERE ten='luoc_do'"))).rows[0]?.gia_tri === dauBan;
  const lap = () => (san ||= (async () => {
    if (await daLap(pool).catch(e => { if (['3F000', '42P01'].includes(e.code)) return false; throw e; })) return; // chưa có khu hay bảng nào
    const c = await pool.connect();
    try { // hai bản cùng khởi động một lúc thì chờ nhau
      await c.query('BEGIN'); await c.query('SELECT pg_advisory_xact_lock(481516)'); await c.query(doi(LUOC_DO)); await c.query(doi("INSERT INTO kt.cai_dat VALUES ('luoc_do',$1) ON CONFLICT (ten) DO UPDATE SET gia_tri=$1"), [dauBan]); await c.query('COMMIT');
    } catch (e) { await c.query('ROLLBACK').catch(() => {}); throw e; } finally { c.release(); }
  })().catch(e => { san = null; throw e; }));
  const boc = q => ({
    hoi: async (sql, ...ts) => (await q.query(doi(sql), ts)).rows,
    mot: async (sql, ...ts) => (await q.query(doi(sql), ts)).rows[0],
    lam: async (sql, ...ts) => (await q.query(doi(sql), ts)).rowCount,
  });
  return {
    async dung() { await lap(); return boc(pool); },
    async giaoDich(f) {
      await lap();
      const c = await pool.connect();
      try { await c.query('BEGIN'); const k = await f(boc(c)); await c.query('COMMIT'); return k; }
      catch (e) { await c.query('ROLLBACK').catch(() => {}); throw e; } finally { c.release(); }
    },
  };
}
