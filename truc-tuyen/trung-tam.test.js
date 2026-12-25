// Kiểm thử trên PostgreSQL thật. Chạy: CSDL_THU=postgres://… npm test
import { test, before, after, beforeEach } from 'node:test';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import zlib from 'node:zlib';
import pg from 'pg';
import { taoUngDung } from './ung-dung.js';
import { taoBao } from './bao.js';

const CSDL = process.env.CSDL_THU || 'postgres://postgres@localhost:5499/postgres';
const MA = 'ma-thiet-lap-de-thu', MK = 'matkhau-rat-dai-1';
let pool, uid, gio, app;

before(() => { pool = new pg.Pool({ connectionString: CSDL, max: 5 }); });
after(() => pool.end());
beforeEach(async () => {
  await pool.query('DROP SCHEMA IF EXISTS kt CASCADE; DROP SCHEMA IF EXISTS kt_thu CASCADE');
  gio = 1_800_000_000_000;
  app = taoUngDung({ pool, maThietLap: MA, biMat: 'bi-mat-de-thu', gio: () => gio });
});

// khach là một trình duyệt hoặc một máy chủ trường, tự giữ cookie.
function khach(dau = {}) {
  let cookie = '';
  const goi = async (duong, than, them = {}) => {
    const nhiPhan = than instanceof Uint8Array;
    const r = await app.xuLy(new Request('https://trungtam.test' + duong, {
      method: them.pt || (than === undefined ? 'GET' : 'POST'), body: than === undefined ? undefined : nhiPhan ? than : JSON.stringify(than),
      headers: { ...(than !== undefined && !nhiPhan && { 'Content-Type': 'application/json' }), 'x-real-ip': '1.2.3.4', ...(cookie && { cookie }), ...dau, ...them.dau },
    }));
    const c = r.headers.get('set-cookie');
    if (c) cookie = c.split(';')[0];
    const b = Buffer.from(await r.arrayBuffer());
    return { ma: r.status, k: r.headers.get('content-type')?.includes('json') ? JSON.parse(b) : b, cookie: c };
  };
  goi.ok = async (...a) => { const r = await goi(...a); assert.equal(r.ma, 200, a[0] + ' ' + JSON.stringify(r.k)); return r.k; };
  return goi;
}
async function chuHe() {
  const q = khach();
  await q.ok('/api/qt/thiet-lap', { ma: MA, ho_ten: 'Trần Quản Trị', dang_nhap: 'tong', mat_khau: MK });
  return q;
}
async function noiMay(q, ten = 'Máy Na Rì') {
  const { ma } = await q.ok('/api/qt/ma-ket-noi', { ten });
  const { publicKey } = crypto.generateKeyPairSync('x25519');
  const r = await khach().ok('/api/may/ket-noi', { ma, ten, khoa_cong: publicKey.export({ type: 'spki', format: 'der' }).subarray(-32).toString('base64'), phien_ban: '3.16.0' });
  const m = khach({ Authorization: `Bearer ${r.id}.${r.khoa}` });
  m.id = r.id;
  return m;
}
const PHAN = {
  truong: [{ id: 't1', ten: 'Trường Na Rì', tinh: 'Thái Nguyên', trang_thai: 'hoat_dong', giao_vien: 2 }],
  tai_khoan: [{ id: 'a1', ten: 'Nông Lam', dang_nhap: 'lam', truong: 't1', ten_truong: 'Trường Na Rì', vai: 'giao_vien', trang_thai: 'hoat_dong' }],
  ca: [{ ky: 'k1', ten: 'Giữa kì', trang_thai: 'dang_thi', so_em: 30, da_nop: 4 }], de: [{ id: 'd1', ten: 'Đề Tin 6', so_cau: 20 }],
};
const bam = v => crypto.createHash('sha256').update(JSON.stringify(v)).digest('hex').slice(0, 16);
const dongBo = (m, them = {}, phan = PHAN) => m.ok('/api/may/dong-bo', { phien_ban: '3.16.0', ten_he_thong: 'THCS Na Rì', tt: { vai: 'tat_ca', nhieu_truong: true, dia_chi: 'thi.nari.edu.vn' }, bam: Object.fromEntries(Object.entries(phan).map(([k, v]) => [k, bam(v)])), phan, ket_qua: [], ...them });

test('thiết lập chỉ làm được một lần, phải có đúng mã', async () => {
  const q = khach();
  assert.deepEqual(await q.ok('/api/qt/tinh-trang'), { csdl: true, da_thiet_lap: false, dang_nhap: false });
  const tk = { ho_ten: 'Trần Quản Trị', dang_nhap: 'tong', mat_khau: MK };
  assert.equal((await q('/api/qt/thiet-lap', { ...tk, ma: 'sai' })).ma, 403);
  assert.equal((await q('/api/qt/thiet-lap', { ...tk, ma: MA, mat_khau: 'ngan' })).ma, 400);
  const r = await q('/api/qt/thiet-lap', { ...tk, ma: MA });
  assert.equal(r.ma, 200);
  assert.match(r.cookie, /HttpOnly/); assert.match(r.cookie, /Secure/); assert.match(r.cookie, /SameSite=Strict/);
  assert.equal((await q.ok('/api/qt/toi')).ten, 'Trần Quản Trị');
  const la = khach();
  assert.equal((await la('/api/qt/thiet-lap', { ...tk, dang_nhap: 'keXau', ma: MA })).ma, 403, 'mã đã dùng thì hết hiệu lực');
  const { rows } = await pool.query('SELECT mat_khau FROM kt.quan_tri');
  assert.ok(!rows[0].mat_khau.includes(MK));
});

test('chưa đặt mã trên Vercel thì không ai thiết lập được', async () => {
  app = taoUngDung({ pool, maThietLap: '', biMat: 'x', gio: () => gio });
  assert.equal((await khach()('/api/qt/thiet-lap', { ma: '', ho_ten: 'Kẻ Xấu', dang_nhap: 'xau', mat_khau: MK })).ma, 403);
});

test('đăng nhập: sai nhiều lần bị chặn, đăng xuất và đổi mật khẩu làm phiên cũ hết hiệu lực', async () => {
  const q = await chuHe(), khac = khach();
  await khac.ok('/api/qt/dang-nhap', { dang_nhap: 'TONG ', mat_khau: MK });
  await khac.ok('/api/qt/toi');
  assert.equal((await q('/api/qt/doi-mat-khau', { cu: 'sai', moi: MK + 'x' })).ma, 400);
  await q.ok('/api/qt/doi-mat-khau', { cu: MK, moi: MK + 'x' });
  await q.ok('/api/qt/toi');
  assert.equal((await khac('/api/qt/toi')).ma, 401, 'máy khác phải đăng nhập lại');
  await q.ok('/api/qt/dang-xuat', {});
  assert.equal((await q('/api/qt/toi')).ma, 401);
  let r;
  for (let i = 0; i < 6; i++) r = await khac('/api/qt/dang-nhap', { dang_nhap: 'tong', mat_khau: 'sai' + i });
  assert.equal(r.ma, 429);
  assert.equal((await khac('/api/qt/dang-nhap', { dang_nhap: 'tong', mat_khau: MK + 'x' })).ma, 429, 'đang bị chặn thì mật khẩu đúng cũng phải chờ');
  gio += 16 * 60_000;
  await khac.ok('/api/qt/dang-nhap', { dang_nhap: 'tong', mat_khau: MK + 'x' });
  gio += 13 * 3600_000;
  assert.equal((await khac('/api/qt/toi')).ma, 401, 'bỏ đó nửa ngày thì phải đăng nhập lại');
});

test('mọi đường của quản trị đều cần đăng nhập và đúng nguồn', async () => {
  const q = await chuHe();
  for (const [d, t] of [['/api/qt/toi'], ['/api/qt/tong'], ['/api/qt/lenh'], ['/api/qt/lenh', { may: ['x'], loai: 'tai_khoan', y: {} }], ['/api/qt/ma-ket-noi', { ten: 'x' }], ['/api/qt/may', { id: 'x', viec: 'go' }], ['/api/qt/quan-tri'], ['/api/qt/quan-tri', { viec: 'them' }], ['/api/qt/nhat-ky'], ['/api/qt/chia-de', {}]])
    assert.equal((await khach()(d, t)).ma, 401, d);
  assert.equal((await q('/api/qt/ma-ket-noi', { ten: 'x' }, { dau: { Origin: 'https://trang-la.test' } })).ma, 403);
  assert.equal((await q('/api/qt/ma-ket-noi', { ten: 'x' }, { dau: { 'Content-Type': 'text/plain' } })).ma, 415);
  assert.equal((await q('/api/qt/khong-co')).ma, 404);
});

test('ghép máy chủ bằng mã một lần, mã hết hạn sau một ngày', async () => {
  const q = await chuHe();
  const { ma } = await q.ok('/api/qt/ma-ket-noi', { ten: 'Trường A' });
  assert.match(ma, /^[A-Z2-9]{4}-[A-Z2-9]{4}-[A-Z2-9]{4}$/);
  const y = { ma: ma.toLowerCase().replaceAll('-', ' '), ten: 'Máy A', khoa_cong: Buffer.alloc(32, 7).toString('base64'), phien_ban: '3.16.0' };
  const r = await khach().ok('/api/may/ket-noi', y);
  assert.ok(r.id && r.khoa.length > 30);
  assert.equal((await khach()('/api/may/ket-noi', y)).ma, 400, 'mã đã dùng');
  const hai = await q.ok('/api/qt/ma-ket-noi', { ten: 'Trường B' });
  gio += 25 * 3600_000;
  assert.equal((await khach()('/api/may/ket-noi', { ...y, ma: hai.ma })).ma, 400, 'mã quá hạn');
  const { rows } = await pool.query('SELECT bam_khoa FROM kt.may');
  assert.ok(!rows[0].bam_khoa.includes(r.khoa), 'không lưu khóa ở dạng đọc được');
});

test('máy chủ gửi số liệu, chỉ phải gửi lại phần đã đổi; quản trị thấy đủ', async () => {
  const q = await chuHe(), m = await noiMay(q);
  assert.equal((await khach({ Authorization: `Bearer ${m.id}.saikhoa` })('/api/may/dong-bo', {})).ma, 401);
  let r = await dongBo(m, {}, PHAN);
  assert.deepEqual(r.can, []); assert.deepEqual(r.lenh, []);
  const than = { phien_ban: '3.16.0', bam: { truong: bam(PHAN.truong), tai_khoan: 'khac', ca: bam(PHAN.ca), de: bam(PHAN.de) }, phan: {}, ket_qua: [] };
  r = await m.ok('/api/may/dong-bo', zlib.gzipSync(JSON.stringify(than)), { dau: { 'Content-Type': 'application/json', 'Content-Encoding': 'gzip' } });
  assert.deepEqual(r.can, ['tai_khoan']);
  const k = await q.ok('/api/qt/tong?phan=truong,tai_khoan,ca,de');
  assert.equal(k.may.length, 1);
  assert.equal(k.may[0].ten, 'Máy Na Rì'); assert.equal(k.may[0].phien_ban, '3.16.0'); assert.equal(k.may[0].lan_cuoi, gio);
  assert.deepEqual(k.may[0].tt, { vai: '', nhieu_truong: false, mot_quan_tri: false, dia_chi: '' }); assert.equal(k.may[0].khoa_cong, undefined); assert.equal(k.may[0].bam_khoa, undefined);
  assert.equal(k.phan.tai_khoan[m.id][0].ten, 'Nông Lam'); assert.equal(k.phan.ca[m.id][0].da_nop, 4);
  const lai = await q.ok('/api/qt/tong?phan=truong,tai_khoan,ca,de&bam=' + k.bam);
  assert.equal(lai.phan, undefined, 'không đổi thì không gửi lại'); assert.equal(lai.may.length, 1);
});

test('lệnh chờ máy chủ bật lên, làm đúng một lượt, mật khẩu tạm chỉ xem được một lần', async () => {
  const q = await chuHe(), m = await noiMay(q);
  await dongBo(m);
  assert.deepEqual(await khach().ok('/api/may/goi?may=' + m.id), { co: false, xem: false, sau: 0 });
  const { lenh: [id] } = await q.ok('/api/qt/lenh', { may: [m.id], loai: 'tai_khoan', y: { id: 'a1', lenh: 'dat_lai' } });
  assert.equal((await khach().ok('/api/may/goi?may=' + m.id)).co, true, 'máy hỏi nhanh thì biết có lệnh');
  let r = await dongBo(m);
  assert.deepEqual(r.lenh.map(l => [l.id, l.loai, l.y.lenh, l.nguoi]), [[id, 'tai_khoan', 'dat_lai', 'Trần Quản Trị']]);
  assert.equal((await khach().ok('/api/may/goi?may=' + m.id)).co, false);
  assert.deepEqual((await dongBo(m)).lenh, [], 'vừa giao xong thì chưa giao lại');
  gio += 3 * 60_000;
  assert.equal((await dongBo(m)).lenh.length, 1, 'chưa thấy báo kết quả thì giao lại, máy tự nhận ra lệnh cũ');
  r = await dongBo(m, { ket_qua: [{ id, ok: true, kq: { mat_khau: '55667788' } }] });
  assert.deepEqual(r.nhan, [id]);
  const { ds } = await q.ok('/api/qt/lenh');
  assert.equal(ds[0].trang_thai, 'xong'); assert.equal(ds[0].co_mk, true); assert.match(ds[0].mo_ta, /Nông Lam/);
  assert.ok(!JSON.stringify(ds).includes('55667788'));
  assert.ok(!JSON.stringify((await pool.query('SELECT * FROM kt.lenh')).rows).includes('55667788'), 'cơ sở dữ liệu không giữ mật khẩu đọc được');
  assert.deepEqual((await q.ok('/api/qt/lenh/mat-khau', { id })).mat_khaus, [{ ten: 'Nông Lam', dang_nhap: 'lam', mat_khau: '55667788' }]);
  assert.equal((await q('/api/qt/lenh/mat-khau', { id })).ma, 404);
});

test('lệnh lạ bị từ chối; lệnh chưa giao thì hủy được; lệnh hỏng báo lý do', async () => {
  const q = await chuHe(), m = await noiMay(q);
  await dongBo(m);
  for (const y of [{ may: [m.id], loai: 'xoa_het', y: {} }, { may: [m.id], loai: 'tai_khoan', y: { lenh: 'ma_dang_ky' } }, { may: ['la'], loai: 'tai_khoan', y: { id: 'a1', lenh: 'khoa' } }, { may: [], loai: 'tai_khoan', y: { lenh: 'khoa' } }])
    assert.notEqual((await q('/api/qt/lenh', y)).ma, 200, JSON.stringify(y));
  const { lenh: [a] } = await q.ok('/api/qt/lenh', { may: [m.id], loai: 'tai_khoan', y: { id: 'a1', lenh: 'khoa', ly_do: 'Nghỉ' } });
  await q.ok('/api/qt/lenh/huy', { id: a });
  assert.deepEqual((await dongBo(m)).lenh, []);
  const { lenh: [b] } = await q.ok('/api/qt/lenh', { may: [m.id], loai: 'truong', y: { id: 't1', lenh: 'khoa' } });
  await dongBo(m);
  assert.equal((await q('/api/qt/lenh/huy', { id: b })).ma, 400, 'đã giao thì không hủy được nữa');
  await dongBo(m, { ket_qua: [{ id: b, ok: false, loi: 'Không có trường này.' }] });
  const { ds } = await q.ok('/api/qt/lenh');
  assert.deepEqual(ds.map(l => [l.trang_thai, l.loi || '']), [['hong', 'Không có trường này.'], ['huy', '']]);
});

test('một máy không đụng được tới lệnh và số liệu của máy khác', async () => {
  const q = await chuHe(), a = await noiMay(q, 'Máy A'), b = await noiMay(q, 'Máy B');
  await dongBo(a); await dongBo(b);
  const { lenh: [id] } = await q.ok('/api/qt/lenh', { may: [a.id], loai: 'tai_khoan', y: { id: 'a1', lenh: 'dat_lai' } });
  await dongBo(a);
  const r = await dongBo(b, { ket_qua: [{ id, ok: true, kq: { mat_khau: 'gia-mao' } }] });
  assert.deepEqual(r.lenh, []);
  assert.equal((await q.ok('/api/qt/lenh')).ds[0].trang_thai, 'da_gui');
});

test('khóa thì máy tạm ngừng, gỡ thì máy bị ngắt hẳn và số liệu biến mất', async () => {
  const q = await chuHe(), m = await noiMay(q);
  await dongBo(m);
  await q.ok('/api/qt/may', { id: m.id, viec: 'doi_ten', ten: 'Trường Na Rì 1' });
  await q.ok('/api/qt/may', { id: m.id, viec: 'khoa' });
  let r = await m('/api/may/dong-bo', {});
  assert.deepEqual([r.ma, r.k.ly_do], [403, 'khoa']);
  await q.ok('/api/qt/may', { id: m.id, viec: 'mo' });
  await dongBo(m);
  assert.equal((await q.ok('/api/qt/tong')).may[0].ten, 'Trường Na Rì 1', 'tên do quản trị đặt thì máy không đè');
  await q.ok('/api/qt/may', { id: m.id, viec: 'go' });
  r = await m('/api/may/dong-bo', {});
  assert.deepEqual([r.ma, r.k.ly_do], [401, 'da_go']);
  assert.equal((await pool.query('SELECT count(*)::int n FROM kt.phan')).rows[0].n, 0);
  const hai = await noiMay(q);
  await hai.ok('/api/may/ngat', {});
  assert.equal((await q.ok('/api/qt/tong')).may.length, 0, 'máy tự ngắt thì cũng biến khỏi danh sách');
});

test('chia đề từ máy này sang máy khác, nội dung đi qua ở dạng khóa', async () => {
  const q = await chuHe(), a = await noiMay(q, 'Máy A'), b = await noiMay(q, 'Máy B'), c = await noiMay(q, 'Máy C');
  await dongBo(a); await dongBo(b); await dongBo(c);
  assert.equal((await q('/api/qt/chia-de', { may: a.id, de: 'khong-co', nhan: [{ may: b.id }] })).ma, 404);
  await q.ok('/api/qt/chia-de', { may: a.id, de: 'd1', loi_nhan: 'Dùng cho lớp 6', nhan: [{ may: b.id, truong: 't1' }, { may: a.id }] });
  let r = await dongBo(a);
  assert.deepEqual(r.lenh.map(l => l.loai).sort(), ['chia_de', 'gui_de']);
  const gui = r.lenh.find(l => l.loai === 'gui_de').y;
  assert.equal(gui.de, 'd1'); assert.deepEqual(gui.nhan.map(n => n.may), [b.id]); assert.equal(Buffer.from(gui.nhan[0].khoa_cong, 'base64').length, 32);
  const p = [crypto.randomBytes(200_000), crypto.randomBytes(5000)], d = '/api/may/chuyen/' + gui.chuyen;
  assert.equal((await b(d + '/0', p[0], { pt: 'PUT' })).ma, 403, 'chỉ máy có đề được gửi');
  await a.ok(d + '/0', p[0], { pt: 'PUT' }); await a.ok(d + '/1', p[1], { pt: 'PUT' });
  assert.equal((await b(d + '/0')).ma, 403, 'gửi chưa xong thì chưa tải được');
  await a.ok(d + '/xong', { so_phan: 2, khoa: { [b.id]: 'khoa-kin-cua-b' } });
  r = await dongBo(b);
  assert.equal(r.lenh.length, 1);
  const nhan = r.lenh[0];
  assert.equal(nhan.loai, 'nhan_de');
  assert.deepEqual([nhan.y.chuyen, nhan.y.so_phan, nhan.y.khoa, nhan.y.den, nhan.y.loi_nhan, nhan.y.ten, nhan.y.tu], [gui.chuyen, 2, 'khoa-kin-cua-b', [{ loai: 'truong', id: 't1' }], 'Dùng cho lớp 6', 'Đề Tin 6', 'Máy A']);
  assert.equal((await c(d + '/0')).ma, 403, 'máy không được chia thì không tải được');
  assert.ok((await b.ok(d + '/0')).equals(p[0])); assert.ok((await b.ok(d + '/1')).equals(p[1]));
  await dongBo(b, { ket_qua: [{ id: nhan.id, ok: true }] });
  assert.equal((await pool.query('SELECT count(*)::int n FROM kt.chuyen_phan')).rows[0].n, 0, 'giao xong thì dọn');
});

const NGAY = 86400_000;
const xin = async (t = {}) => {
  const c = khach(), khoaCong = Buffer.alloc(32, 7).toString('base64');
  const k = await c.ok('/api/may/xin-noi', { ten: 'THCS Hoa Sen', nguoi: 'Cô Sen', lien_he: '0912 345 678', tinh: 'Hà Nội', noi: 'Xã A', phien_ban: '3.17.0', khoa_cong: khoaCong, ...t });
  return Object.assign(khach({ Authorization: `Bearer ${k.id}.${k.khoa}` }), k);
};
test('máy xin kết nối: chưa duyệt thì không gửi được gì, duyệt xong mới vào danh sách', async () => {
  const q = await chuHe(), m = await xin();
  assert.match(m.doi_chieu, /^\d{4}$/);
  assert.deepEqual(await m.ok('/api/may/xin-noi'), { duyet: false, ten: 'THCS Hoa Sen' });
  assert.equal((await m('/api/may/dong-bo', { bam: {}, phan: PHAN, ket_qua: [] })).k.ly_do, 'cho_duyet');
  assert.equal((await m('/api/may/xin-vao', { ve: 'http://localhost' })).k.ly_do, 'cho_duyet');
  let t = await q.ok('/api/qt/tong');
  assert.equal(t.may.length, 0); assert.equal(t.xin.length, 1);
  assert.deepEqual([t.xin[0].ten, t.xin[0].xin.nguoi, t.xin[0].xin.lien_he, t.xin[0].doi_chieu], ['THCS Hoa Sen', 'Cô Sen', '0912 345 678', m.doi_chieu]);
  assert.ok(!JSON.stringify(t).includes(m.khoa));
  assert.equal((await q('/api/qt/lenh', { may: [m.id], loai: 'tai_khoan', y: { lenh: 'them', ho_ten: 'A B', dang_nhap: 'ab1' } })).ma, 404, 'chưa duyệt thì không giao lệnh được');
  assert.equal((await khach()('/api/qt/may', { id: m.id, viec: 'duyet' })).ma, 401);
  await q.ok('/api/qt/may', { id: m.id, viec: 'duyet', ten: 'Trường Hoa Sen' });
  assert.equal((await m.ok('/api/may/goi?may=' + m.id)).co, true, 'máy biết ngay');
  assert.deepEqual(await m.ok('/api/may/xin-noi'), { duyet: true, ten: 'Trường Hoa Sen' });
  await dongBo(m);
  t = await q.ok('/api/qt/tong?phan=ca');
  assert.equal(t.xin.length, 0); assert.equal(t.may[0].ten, 'Trường Hoa Sen'); assert.equal(t.phan.ca[m.id].length, PHAN.ca.length);
  assert.equal((await q('/api/qt/may', { id: m.id, viec: 'tu_choi' })).ma, 404, 'đã duyệt thì không từ chối được, phải gỡ');
});

test('từ chối yêu cầu, máy tự rút yêu cầu, và chặn gửi hàng loạt', async () => {
  const q = await chuHe(), a = await xin(), b = await xin({ ten: 'THCS Khác' });
  await q.ok('/api/qt/may', { id: a.id, viec: 'tu_choi' });
  assert.equal((await a('/api/may/xin-noi')).k.ly_do, 'da_go');
  await b.ok('/api/may/ngat', {});
  assert.equal((await q.ok('/api/qt/tong')).xin.length, 0);
  assert.equal((await khach()('/api/may/xin-noi', { ten: 'x', khoa_cong: 'sai' })).ma, 400);
  let ma; for (let i = 0; i < 12; i++) ma = (await khach()('/api/may/xin-noi', { ten: 'Trường ' + i, nguoi: 'A', khoa_cong: Buffer.alloc(32, 1).toString('base64') })).ma;
  assert.equal(ma, 429);
  gio += 31 * NGAY; // yêu cầu không ai duyệt thì tự hết hạn
  const q2 = khach(); await q2.ok('/api/qt/dang-nhap', { dang_nhap: 'tong', mat_khau: MK }); await q2.ok('/api/qt/lenh');
  assert.equal((await q2.ok('/api/qt/tong')).xin.length, 0);
});

test('quản trị tổng vào máy trường bằng mã một lần, không gõ mật khẩu ở máy trường', async () => {
  const q = await chuHe(), a = await noiMay(q, 'Máy A'), b = await noiMay(q, 'Máy B');
  await dongBo(a); await dongBo(b);
  assert.equal((await a('/api/may/xin-vao', { ve: 'http://trang-la.vn' })).ma, 400, 'http chỉ cho mạng trong trường');
  assert.equal((await a('/api/may/xin-vao', { ve: 'javascript:alert(1)' })).ma, 400);
  const { id } = await a.ok('/api/may/xin-vao', { ve: 'http://localhost:8080' });
  assert.equal((await khach()('/api/qt/vao?id=' + id)).ma, 401);
  assert.deepEqual(await q.ok('/api/qt/vao?id=' + id), { ten: 'Máy A', ve: 'http://localhost:8080' });
  assert.equal((await a('/api/may/vao', { id, ma: '' })).ma, 400, 'chưa ai đồng ý');
  const u = new URL((await q.ok('/api/qt/vao', { id })).den), ma = u.searchParams.get('ma');
  assert.equal(u.origin + u.pathname, 'http://localhost:8080/api/gv/tu-trung-tam'); assert.equal(u.searchParams.get('id'), id);
  assert.equal((await q('/api/qt/vao', { id })).ma, 404, 'mỗi lượt chỉ đồng ý một lần');
  assert.equal((await b('/api/may/vao', { id, ma })).ma, 400, 'máy khác không dùng được mã này');
  const n = await a.ok('/api/may/vao', { id, ma });
  assert.equal(n.ten, 'Trần Quản Trị'); assert.ok(n.id);
  assert.equal((await a('/api/may/vao', { id, ma })).ma, 400, 'dùng một lần');
  assert.ok((await dongBo(a)).quan_tri.includes(n.id));
  const { id: id2 } = await a.ok('/api/may/xin-vao', { ve: 'https://192.168.1.9' }), ma2 = new URL((await q.ok('/api/qt/vao', { id: id2 })).den).searchParams.get('ma');
  gio += 3 * 60_000;
  assert.equal((await a('/api/may/vao', { id: id2, ma: ma2 })).ma, 400, 'mã hết hạn sau hai phút');
});

test('đề gửi cho máy đang tắt chờ đủ 30 ngày như đã hứa', async () => {
  const q = await chuHe(), a = await noiMay(q, 'Máy A'), b = await noiMay(q, 'Máy B');
  await dongBo(a); await dongBo(b);
  await q.ok('/api/qt/chia-de', { may: a.id, de: 'd1', nhan: [{ may: b.id }] });
  gio += 20 * NGAY; // máy gửi cũng tắt 20 ngày
  const [l] = (await dongBo(a)).lenh;
  await a.ok(`/api/may/chuyen/${l.y.chuyen}/0`, new Uint8Array([1, 2, 3]), { pt: 'PUT' });
  await a.ok(`/api/may/chuyen/${l.y.chuyen}/xong`, { so_phan: 1, khoa: { [b.id]: 'k' } });
  await dongBo(a, { ket_qua: [{ id: l.id, ok: true }] });
  gio += 25 * NGAY;
  await dongBo(a); // máy khác đồng bộ không được xóa đề còn người chờ
  const [n] = (await dongBo(b)).lenh;
  assert.equal(n?.loai, 'nhan_de');
  assert.deepEqual([...await b.ok(`/api/may/chuyen/${n.y.chuyen}/0`)], [1, 2, 3]);
  await dongBo(b, { ket_qua: [{ id: n.id, ok: true }] });
  assert.equal((await pool.query('SELECT count(*)::int n FROM kt.chuyen')).rows[0].n, 0, 'xong rồi thì dọn');
});

test('máy không bao giờ bật lại: lệnh vẫn hết hạn sau 30 ngày, không treo mãi', async () => {
  const q = await chuHe(), a = await noiMay(q, 'Máy A'), b = await noiMay(q, 'Máy B');
  await dongBo(a); await dongBo(b);
  const { lenh: [chua] } = await q.ok('/api/qt/lenh', { may: [a.id], loai: 'tai_khoan', y: { lenh: 'khoa', id: 'a1' } });
  const { lenh: [da] } = await q.ok('/api/qt/lenh', { may: [b.id], loai: 'tai_khoan', y: { lenh: 'khoa', id: 'a1' } });
  await dongBo(b); // máy B nhận lệnh rồi tắt luôn, chưa kịp báo
  gio += 31 * NGAY;
  const q2 = khach(); await q2.ok('/api/qt/dang-nhap', { dang_nhap: 'tong', mat_khau: MK });
  const xem = async () => Object.fromEntries((await q2.ok('/api/qt/lenh')).ds.map(l => [l.id, l]));
  let ds = await xem();
  assert.equal(ds[chua].trang_thai, 'huy'); assert.match(ds[chua].loi, /30 ngày/); assert.ok(ds[chua].xong_luc > 0);
  assert.equal(ds[da].trang_thai, 'huy');
  assert.equal((await q2.ok('/api/qt/tong')).may.reduce((s, m) => s + m.lenh_cho, 0), 0);
  await dongBo(b, { ket_qua: [{ id: da, ok: true }] }); // bật lại và báo đã làm: ghi đúng sự thật
  ds = await xem();
  assert.equal(ds[da].trang_thai, 'xong'); assert.equal(ds[da].loi, '');
});

test('mở khóa máy chủ thì máy biết ngay ở lần hỏi nhanh kế tiếp', async () => {
  const q = await chuHe(), a = await noiMay(q);
  await dongBo(a);
  await q.ok('/api/qt/may', { id: a.id, viec: 'khoa' });
  assert.equal((await a('/api/may/dong-bo', {})).k.ly_do, 'khoa');
  await q.ok('/api/qt/may', { id: a.id, viec: 'mo' });
  assert.equal((await a.ok('/api/may/goi?may=' + a.id)).co, true);
});

test('chép dữ liệu sang máy khác: hai máy không thay nhau ghi đè số liệu', async () => {
  const q = await chuHe(), a = await noiMay(q);
  await dongBo(a, { chay: 'lan-1' }); await dongBo(a, { chay: 'lan-1' });
  await dongBo(a, { chay: 'lan-2' }); // tắt mở lại chương trình là chuyện thường
  const khac = { ...PHAN, ca: [] };
  let m = (await q.ok('/api/qt/tong?phan=ca')).may[0];
  assert.equal(m.trung, false);
  await dongBo(a, { chay: 'may-moi' }, khac); // máy mới dùng dữ liệu chép sang
  const cu = await a('/api/may/dong-bo', { chay: 'lan-2', bam: { ca: bam(PHAN.ca) }, phan: { ca: PHAN.ca }, ket_qua: [] });
  assert.equal(cu.ma, 409); assert.equal(cu.k.ly_do, 'trung');
  const t = await q.ok('/api/qt/tong?phan=ca');
  assert.deepEqual(t.phan.ca[a.id], []); assert.equal(t.may[0].trung, true);
  await a.ok('/api/may/ngat', { chay: 'lan-2' }); // máy cũ ngắt thì máy mới vẫn còn nối
  assert.equal((await q.ok('/api/qt/tong')).may.length, 1);
  await dongBo(a, { chay: 'may-moi' }, khac);
  gio += 2 * NGAY;
  const q2 = khach(); await q2.ok('/api/qt/dang-nhap', { dang_nhap: 'tong', mat_khau: MK });
  assert.equal((await q2.ok('/api/qt/tong')).may[0].trung, false, 'máy cũ thôi gọi thì hết báo');
  await a.ok('/api/may/ngat', { chay: 'may-moi' });
  assert.equal((await q2.ok('/api/qt/tong')).may.length, 0);
});

test('hàm mới khởi động lúc máy khác đang đồng bộ thì không vướng khóa bảng', async () => {
  const q = await chuHe();
  const c = await pool.connect();
  try {
    await c.query('BEGIN; LOCK TABLE kt.may, kt.lenh IN ROW EXCLUSIVE MODE');
    app = taoUngDung({ pool, maThietLap: MA, biMat: 'bi-mat-de-thu', gio: () => gio });
    const k = await Promise.race([q.ok('/api/qt/tong'), new Promise(r => setTimeout(r, 3000, 'kẹt'))]);
    assert.deepEqual(k.may, []);
  } finally { await c.query('ROLLBACK'); c.release(); }
});

test('nâng cấp từ bảng dữ liệu của bản 3.16.0 đang chạy, không mất gì', async () => {
  const q = await chuHe(), a = await noiMay(q); await dongBo(a);
  await pool.query("DELETE FROM kt.cai_dat WHERE ten='luoc_do'");
  await pool.query('ALTER TABLE kt.may DROP COLUMN chay, DROP COLUMN chay_cu, DROP COLUMN trung_luc');
  app = taoUngDung({ pool, maThietLap: MA, biMat: 'bi-mat-de-thu', gio: () => gio });
  await dongBo(a, { chay: 'x' });
  assert.equal((await q.ok('/api/qt/tong?phan=ca')).may.length, 1);
});

// Mỗi máy tự đánh T001, T002 nên các máy trùng nhau. Trang trung tâm cấp mã riêng cho từng trường trên toàn hệ thống.
test('mỗi trường một mã không trùng, cấp khi được duyệt, giữ nguyên khi nối lại', async () => {
  const q = await chuHe(), tr = (id, tt = 'hoat_dong') => ({ id, ma: 'T001', ten: 'Trường ' + id, trang_thai: tt, giao_vien: 1 });
  const ma = async () => Object.fromEntries(Object.values((await q.ok('/api/qt/tong?phan=truong')).phan.truong).flat().map(x => [x.id, x.ma_chung]));
  const a = await noiMay(q, 'Máy A'), b = await noiMay(q, 'Máy B');
  const r = await dongBo(a, {}, { ...PHAN, truong: [tr('a1'), tr('a2', 'cho_duyet')] });
  assert.deepEqual(r.ma_truong, { a1: 'KT0001' }, 'máy trường nhận đúng mã để hiện cùng một mã');
  assert.deepEqual((await dongBo(b, {}, { ...PHAN, truong: [tr('b1')] })).ma_truong, { b1: 'KT0002' });
  for (let i = 0; i < 3; i++) await dongBo(b, {}, { ...PHAN, truong: [{ ...tr('b1'), giao_vien: i }] });
  assert.deepEqual(await ma(), { a1: 'KT0001', a2: '', b1: 'KT0002' }, 'chưa duyệt thì chưa cấp');
  await dongBo(a, {}, { ...PHAN, truong: [tr('a1', 'khoa'), tr('a2')] });
  assert.deepEqual(await ma(), { a1: 'KT0001', a2: 'KT0003', b1: 'KT0002' }, 'gửi nhiều lần không nhảy số');
  // chỉ gửi phần khác, không gửi lại danh sách trường: máy vẫn nhận mã
  assert.deepEqual((await a.ok('/api/may/dong-bo', { phien_ban: '3.18.0', bam: {}, phan: {}, ket_qua: [] })).ma_truong, { a1: 'KT0001', a2: 'KT0003' });
  await q.ok('/api/qt/may', { id: a.id, viec: 'go' });
  const c = await noiMay(q, 'Máy A nối lại');
  assert.deepEqual((await dongBo(c, {}, { ...PHAN, truong: [tr('a1'), tr('a2')] })).ma_truong, { a1: 'KT0001', a2: 'KT0003' });
});

test('trường đã gửi lên từ bản 3.17.0 có mã ngay sau khi nâng cấp', async () => {
  const q = await chuHe(), a = await noiMay(q); await dongBo(a);
  await pool.query("UPDATE kt.cai_dat SET gia_tri='ban-cu' WHERE ten='luoc_do'; DROP TABLE kt.ma_truong");
  app = taoUngDung({ pool, maThietLap: MA, biMat: 'bi-mat-de-thu', gio: () => gio });
  assert.equal((await q.ok('/api/qt/tong?phan=truong')).phan.truong[a.id][0].ma_chung, 'KT0001');
});

// ---- Đăng ký ngay trên trang chủ ----
const TRUONG_MOI = { ten_truong: 'TH&THCS Na Rì 1', tinh: 'Thái Nguyên', noi: 'Xã Na Rì', lien_he: '0912 345 678', ho_ten: 'Thầy Tuyến', dang_nhap: 'TuyenC2' };
const GV_MOI = { truong: 't1', ho_ten: 'Cô Lan', lien_he: 'lan@truong.edu.vn', dang_nhap: 'colan', cap_hoc: 'thcs', don_vi: 'Tổ Toán Tin' };
const don = async q => (await q.ok('/api/qt/tong')).don;

test('trường đăng ký trên trang chủ: hiện ở trang quản trị, duyệt vào máy dùng chung thì có mật khẩu tạm', async () => {
  const q = await chuHe(), m = await noiMay(q); await dongBo(m);
  for (const [sua, chu] of [[{ ten_truong: 'ab' }, /Tên trường/], [{ lien_he: 'abc' }, /điện thoại hoặc email/], [{ tinh: 'Paris' }, /tỉnh/i], [{ dang_nhap: 'có dấu' }, /Tên đăng nhập/], [{ ho_ten: '' }, /Họ và tên/]]) {
    const r = await khach()('/api/dang-ky/truong', { ...TRUONG_MOI, ...sua }); assert.equal(r.ma, 400); assert.match(r.k.loi, chu);
  }
  assert.deepEqual(await khach().ok('/api/dang-ky/truong', TRUONG_MOI), { ok: true });
  assert.match((await khach()('/api/dang-ky/truong', TRUONG_MOI)).k.loi, /đã gửi đơn/i, 'gửi hai lần thì không thành hai đơn');
  const [d] = await don(q);
  assert.equal(d.loai, 'truong'); assert.equal(d.tt, 'cho'); assert.equal(d.ct.ten_truong, 'TH&THCS Na Rì 1'); assert.equal(d.ct.dang_nhap, 'tuyenc2');
  assert.equal((await khach()('/api/qt/dang-ky', { id: d.id, viec: 'duyet', may: m.id })).ma, 401, 'chỉ quản trị mới duyệt được');
  const { lenh } = await q.ok('/api/qt/dang-ky', { id: d.id, viec: 'duyet', may: m.id });
  assert.equal((await don(q))[0].tt, 'dang_lam');
  assert.equal((await q('/api/qt/dang-ky', { id: d.id, viec: 'duyet', may: m.id })).ma, 400, 'không tạo hai lần');
  const [l] = (await dongBo(m)).lenh;
  assert.equal(l.id, lenh[0]); assert.equal(l.loai, 'truong');
  assert.deepEqual(l.y, { lenh: 'them', ten: 'TH&THCS Na Rì 1', tinh: 'Thái Nguyên', noi: 'Xã Na Rì', lien_he: '0912 345 678', ho_ten: 'Thầy Tuyến', dang_nhap: 'tuyenc2' });
  await dongBo(m, { ket_qua: [{ id: l.id, ok: true, kq: { mat_khau: 'tam12345' } }] });
  assert.deepEqual(await don(q), []);
  assert.equal((await q.ok('/api/qt/lenh/mat-khau', { id: l.id })).mat_khaus.length, 1);
});

test('giáo viên đăng ký trên trang chủ: chọn trường, duyệt thì tạo tài khoản trên máy của trường đó', async () => {
  const q = await chuHe(), m = await noiMay(q);
  await dongBo(m, {}, { ...PHAN, truong: [...PHAN.truong, { id: 't2', ten: 'Chưa duyệt', trang_thai: 'cho_duyet' }] });
  const { ds, tinh } = await khach().ok('/api/dang-ky/truong');
  assert.deepEqual(ds, [{ id: 't1', ma: 'KT0001', ten: 'Trường Na Rì', tinh: 'Thái Nguyên', noi: '', dia_chi: 'thi.nari.edu.vn' }]); assert.ok(tinh.includes('Thái Nguyên'));
  assert.match((await khach()('/api/dang-ky/giao-vien', { ...GV_MOI, truong: 't2' })).k.loi, /Chọn trường/);
  assert.match((await khach()('/api/dang-ky/giao-vien', { ...GV_MOI, dang_nhap: 'LAM' })).k.loi, /đã có người dùng/);
  await khach().ok('/api/dang-ky/giao-vien', GV_MOI);
  let [d] = await don(q); assert.equal(d.ct.ten_truong, 'Trường Na Rì'); assert.equal(d.ct.ma_truong, 'KT0001');
  await q.ok('/api/qt/dang-ky', { id: d.id, viec: 'duyet' });
  let [l] = (await dongBo(m)).lenh;
  assert.deepEqual([l.loai, l.y], ['tai_khoan', { lenh: 'them', truong: 't1', ho_ten: 'Cô Lan', dang_nhap: 'colan', cap_hoc: 'thcs', don_vi: 'Tổ Toán Tin', vai_moi: 'giao_vien' }]);
  // máy làm không được thì đơn quay lại danh sách chờ, kèm lý do
  await dongBo(m, { ket_qua: [{ id: l.id, ok: false, loi: 'Tên đăng nhập này đã có người dùng.' }] });
  [d] = await don(q); assert.equal(d.tt, 'cho'); assert.match(d.loi, /đã có người dùng/);
  await q.ok('/api/qt/dang-ky', { id: d.id, viec: 'tu_choi' });
  assert.deepEqual(await don(q), []);
});

test('trường đăng ký trên trang chủ rồi mới cài máy: nhận đơn, máy cùng tên xin kết nối thì khép đơn', async () => {
  const q = await chuHe(), khoa = () => crypto.generateKeyPairSync('x25519').publicKey.export({ type: 'spki', format: 'der' }).subarray(-32).toString('base64');
  await khach().ok('/api/dang-ky/truong', TRUONG_MOI); gio += 1000;
  await khach().ok('/api/dang-ky/truong', { ...TRUONG_MOI, tinh: 'Cao Bằng', lien_he: '0999 888 777', dang_nhap: 'khac' });
  const d = await don(q); assert.equal(d.length, 2);
  await q.ok('/api/qt/dang-ky', { id: d[0].id, viec: 'nhan' });
  assert.equal((await don(q))[0].tt, 'nhan');
  await khach().ok('/api/may/xin-noi', { ten: 'Trường TH & THCS Na Rì 1', nguoi: 'Thầy Tuyến', lien_he: '0912345678', tinh: '', noi: '', khoa_cong: khoa(), phien_ban: '3.17.0' });
  const { xin } = await q.ok('/api/qt/tong'); assert.equal(xin[0].don, d[0].id, 'chỉ khớp đơn cùng số điện thoại hoặc cùng tỉnh');
  await q.ok('/api/qt/may', { id: xin[0].id, viec: 'duyet', ten: 'Na Rì 1' });
  assert.deepEqual((await don(q)).map(x => x.id), [d[1].id]);
});

test('đăng ký trên trang chủ: chặn gửi hàng loạt và yêu cầu từ trang khác', async () => {
  await chuHe();
  assert.equal((await khach({ origin: 'https://trang-la.test' })('/api/dang-ky/truong', TRUONG_MOI)).ma, 403);
  let ma; for (let i = 0; i < 12; i++) ma = (await khach()('/api/dang-ky/truong', { ...TRUONG_MOI, ten_truong: 'Trường số ' + i })).ma;
  assert.equal(ma, 429);
  gio += 16 * 60_000;
  await khach().ok('/api/dang-ky/truong', { ...TRUONG_MOI, ten_truong: 'Trường sau đó' });
});

test('nhiều quản trị: thêm, khóa, không tự khóa mình, mật khẩu tạm phải đổi', async () => {
  const q = await chuHe(), hai = khach();
  const { id, mat_khau } = await q.ok('/api/qt/quan-tri', { viec: 'them', ho_ten: 'Lê Thứ Hai', dang_nhap: 'hai' });
  await hai.ok('/api/qt/dang-nhap', { dang_nhap: 'hai', mat_khau });
  assert.equal((await hai.ok('/api/qt/toi')).phai_doi, true);
  assert.equal((await hai('/api/qt/tong')).k.ly_do, 'doi_mat_khau');
  await hai.ok('/api/qt/doi-mat-khau', { moi: MK + '2' });
  await hai.ok('/api/qt/tong');
  const { ds } = await q.ok('/api/qt/quan-tri');
  assert.equal(ds.length, 2); assert.ok(!JSON.stringify(ds).includes('mat_khau'));
  assert.equal((await q('/api/qt/quan-tri', { viec: 'khoa', id: ds.find(x => x.dang_nhap === 'tong').id })).ma, 400);
  await q.ok('/api/qt/quan-tri', { viec: 'khoa', id });
  assert.equal((await hai('/api/qt/tong')).ma, 401);
  assert.equal((await hai('/api/qt/dang-nhap', { dang_nhap: 'hai', mat_khau: MK + '2' })).ma, 403);
  const nk = await q.ok('/api/qt/nhat-ky');
  assert.ok(nk.ds.some(x => x.viec === 'qt_khoa' && x.nguoi_ten === 'Trần Quản Trị' && x.ct.includes('Lê Thứ Hai')));
});

test('bảng nằm ngoài khu public và người lạ trong cơ sở dữ liệu không đọc được', async () => {
  await chuHe();
  const { rows } = await pool.query("SELECT schemaname, tablename, rowsecurity FROM pg_tables WHERE tablename IN ('quan_tri','may','phien','lenh','chuyen_phan')");
  assert.equal(rows.length, 5); assert.ok(rows.every(r => r.schemaname === 'kt' && r.rowsecurity));
  const c = await pool.connect();
  try {
    await c.query("BEGIN; DROP ROLE IF EXISTS nguoi_la; CREATE ROLE nguoi_la; SET LOCAL ROLE nguoi_la");
    await assert.rejects(c.query('SELECT * FROM kt.quan_tri'), /permission denied/);
  } finally { await c.query('ROLLBACK'); c.release(); }
});

test('bản thử dùng khu dữ liệu riêng, không đụng dữ liệu thật', async () => {
  await chuHe();
  await pool.query('DROP SCHEMA IF EXISTS kt_thu CASCADE');
  app = taoUngDung({ pool, khu: 'kt_thu', maThietLap: 'ma-thu', biMat: 'x', gio: () => gio });
  const q = khach();
  assert.equal((await q.ok('/api/qt/tinh-trang')).da_thiet_lap, false);
  await q.ok('/api/qt/thiet-lap', { ma: 'ma-thu', ho_ten: 'Người Thử', dang_nhap: 'thu', mat_khau: MK });
  const m = await noiMay(q); await dongBo(m);
  assert.equal((await pool.query('SELECT count(*)::int n FROM kt.quan_tri')).rows[0].n, 1);
  assert.equal((await pool.query('SELECT count(*)::int n FROM kt.may')).rows[0].n, 0);
  assert.equal((await pool.query('SELECT count(*)::int n FROM kt_thu.may')).rows[0].n, 1);
});

test('bộ nhớ đệm của Vercel hỏng hay trống thì máy vẫn biết có lệnh', async () => {
  for (const dem of [{ get: async () => { throw new Error('hỏng'); }, set: async () => { throw new Error('hỏng'); } }, { get: async () => null, set: async () => {} }]) {
    const b = taoBao(dem, () => gio);
    await b.coLenh(['m1']); await b.dangXem();
    assert.deepEqual(await b.hoi('m1'), { co: true, xem: true, sau: 15 });
    await b.het('m1');
    assert.deepEqual(await b.hoi('m1'), { co: false, xem: true, sau: 15 });
  }
  let kho = null; const chung = { get: async () => kho, set: async (k, v) => { kho = JSON.parse(JSON.stringify(v)); } };
  const a = taoBao(chung, () => gio), b = taoBao(chung, () => gio); // hai hàm chạy song song
  await a.coLenh(['m1']);
  assert.equal((await b.hoi('m1')).co, true);
  gio += 10; await b.het('m1');
  assert.equal((await a.hoi('m1')).co, false);
});

test('chưa nối cơ sở dữ liệu thì báo rõ, không sập', async () => {
  app = taoUngDung({ pool: null, maThietLap: MA, biMat: 'x' });
  assert.deepEqual(await khach().ok('/api/qt/tinh-trang'), { csdl: false, da_thiet_lap: false, dang_nhap: false });
  assert.equal((await khach()('/api/qt/dang-nhap', { dang_nhap: 'a', mat_khau: 'b' })).ma, 503);
});

test('trang tổng chỉ tải phần vừa đổi, đông máy thì chia nhiều lượt', async () => {
  const q = await chuHe(), a = await noiMay(q, 'Máy A'), b = await noiMay(q, 'Máy B');
  await dongBo(a); await dongBo(b);
  const hoi = (moc, them = '') => q.ok(`/api/qt/tong?phan=truong,tai_khoan&moc=truong:${moc},tai_khoan:${moc}${them}`);
  let k = await hoi(0);
  assert.deepEqual(Object.keys(k.phan.tai_khoan).sort(), [a.id, b.id].sort());
  assert.equal(k.con, undefined);
  assert.match(k.phan.truong[a.id][0].ma_chung, /^KT/);
  // Không có gì đổi thì không gửi gì.
  gio += 120_000;
  const cu = k; k = await hoi(cu.gio, '&bam=' + cu.bam);
  assert.equal(k.phan, undefined);
  // Một máy đổi thì chỉ gửi phần đó của máy đó, dù máy ấy gửi kèm cả phần không đổi.
  await dongBo(b, {}, { ...PHAN, tai_khoan: [...PHAN.tai_khoan, { ...PHAN.tai_khoan[0], id: 'a2', dang_nhap: 'hai' }] });
  k = await hoi(cu.gio, '&bam=' + cu.bam);
  assert.deepEqual(k.phan, { truong: {}, tai_khoan: { [b.id]: k.phan.tai_khoan[b.id] } });
  assert.equal(k.phan.tai_khoan[b.id].length, 2);
  // Trang mở từ trước khi có cách tải này vẫn nhận đủ như cũ.
  assert.equal(Object.keys((await q.ok('/api/qt/tong?phan=truong,tai_khoan')).phan.tai_khoan).length, 2);
});

test('số liệu quá cỡ một lần trả lời thì chia trang, ghép lại không sót', async () => {
  const q = await chuHe(), id = [], to = n => Array.from({ length: 2500 }, (_, i) => ({ id: `${n}-${i}`, ten: 'Nguyễn Thị Minh Khai ' + i, dang_nhap: `gv${i}`, truong: 't1', ten_truong: 'Trường '.repeat(60) }));
  for (let i = 0; i < 5; i++) { const m = await noiMay(q, 'Máy ' + i); id.push(m.id); const n = to(i); await dongBo(m, { bam: { tai_khoan: bam(n) }, phan: { tai_khoan: n } }); }
  const co = {}; let sau = '', luot = 0;
  do {
    const r = await q('/api/qt/tong?phan=tai_khoan&moc=tai_khoan:0&sau=' + sau); assert.equal(r.ma, 200);
    assert.ok(Buffer.byteLength(JSON.stringify(r.k)) < 4_400_000, 'một lần trả lời phải nằm trong giới hạn 4,5 MB của Vercel');
    for (const [m, ds] of Object.entries(r.k.phan.tai_khoan)) { assert.equal(co[m], undefined, 'gửi lặp'); co[m] = ds.length; }
    sau = r.k.con || ''; luot++;
  } while (sau && luot < 20);
  assert.ok(luot > 1);
  assert.deepEqual(co, Object.fromEntries(id.map(x => [x, 2500])));
});

test('trang tổng điều nhịp hỏi của các máy: có người xem thì hỏi dày, vắng thì theo số máy', async () => {
  const q = await chuHe(), m = await noiMay(q), sau = async () => (await khach().ok('/api/may/goi?may=' + m.id)).sau;
  assert.equal(await sau(), 0);
  await q.ok('/api/qt/tong?phan=truong');
  assert.equal(await sau(), 15);
  gio += 5 * 60_000;
  assert.equal(await sau(), 60, 'vừa có người xem: họ hay mở lại');
  gio += 30 * 60_000;
  assert.equal(await sau(), 0);
  assert.equal((await dongBo(m)).nghi, 60, 'ít máy thì lệnh tới trong vòng một phút');
  await pool.query("INSERT INTO kt.may (id, ten, bam_khoa, khoa_cong, noi_luc) SELECT 'gia'||i, 'Máy '||i, '', '', 0 FROM generate_series(1,20) i");
  assert.equal((await dongBo(m)).nghi, 180);
  await pool.query("INSERT INTO kt.may (id, ten, bam_khoa, khoa_cong, noi_luc) SELECT 'dong'||i, 'Máy '||i, '', '', 0 FROM generate_series(1,40) i");
  assert.equal((await dongBo(m)).nghi, 300);
  assert.equal((await q.ok('/api/qt/tong?phan=truong')).nghi, 300, 'trang tổng biết để không vội báo máy tắt');
});
