// Phần của quản trị trung tâm: đăng nhập, xem số liệu của mọi máy chủ, giao lệnh, chia đề.
import { loi, gon, chu } from './loi.js';
import { HAN_VAO } from './don.js';
import { nhipNghi } from './bao.js';
import { chuMa } from './csdl.js';
import { cungTruong, donCho, kiemDN, truongDangDung } from './dang-ky.js';
import { bam, bangNhau, bamMatKhau, chuSo, dungMatKhau, moKin, ngauNhien, taoMaGhep } from './mat-ma.js';

const PHIEN_IM = 12 * 3600_000, PHIEN_DAI = 14 * 86400_000, CHAN = 15 * 60_000, SAI_NHIEU = 5, SAI_MOT_IP = 40;
export const PHAN = ['truong', 'tai_khoan', 'ca', 'de'];
const MOT_LUOT = 3_000_000; // Vercel giới hạn 4,5 MB một lần trả lời
const LENH = {
  tai_khoan: ['them', 'duyet', 'mo', 'khoa', 'vai', 'tu_mo_ca', 'chia_de', 'cap_hoc', 'dat_lai', 'dang_xuat', 'sua', 'tu_choi', 'xoa'],
  truong: ['them', 'duyet', 'mo', 'khoa', 'tu_choi', 'sua', 'tinh', 'duyet_ca'],
};
const TEN_LENH = {
  tai_khoan: { them: 'Thêm giáo viên', duyet: 'Duyệt tài khoản', mo: 'Mở khóa tài khoản', khoa: 'Khóa tài khoản', vai: 'Đổi quyền', tu_mo_ca: 'Quyền tự mở kỳ thi', chia_de: 'Quyền chia sẻ đề', cap_hoc: 'Đổi cấp học', dat_lai: 'Đặt lại mật khẩu', dang_xuat: 'Đăng xuất khỏi mọi máy', sua: 'Sửa hồ sơ', tu_choi: 'Từ chối đăng ký', xoa: 'Xóa tài khoản' },
  truong: { them: 'Thêm trường', duyet: 'Duyệt trường', mo: 'Mở khóa trường', khoa: 'Khóa trường', tu_choi: 'Từ chối trường', sua: 'Sửa trường', tinh: 'Khai tỉnh', duyet_ca: 'Cách duyệt kỳ thi' },
};
const TEN_VAI = { giao_vien: 'giáo viên', qt_truong: 'quản trị trường', quan_tri: 'quản trị hệ thống' };

export function duongQuanTri({ csdl, bao, don, gio, maThietLap, biMat }) {
  const id = () => ngauNhien(9);
  const ghi = (q, n, viec, ct = '') => q.lam('INSERT INTO kt.nhat_ky (luc, nguoi, nguoi_ten, viec, ct) VALUES ($1,$2,$3,$4,$5)', gio(), n.id, n.ho_ten, viec, ct);
  const kiemMK = mk => { if (typeof mk !== 'string' || [...mk].length < 10 || mk.length > 200) throw loi(400, 'Mật khẩu cần ít nhất 10 ký tự.'); return mk; };
  async function moPhien(q, nguoi) {
    const t = ngauNhien(32);
    await q.lam('DELETE FROM kt.phien WHERE dung_luc < $1 OR tao_luc < $2', gio() - PHIEN_IM, gio() - PHIEN_DAI);
    await q.lam('INSERT INTO kt.phien VALUES ($1,$2,$3,$3)', bam(t), nguoi, gio());
    return t;
  }

  // Đếm lần sai theo tên đăng nhập và theo địa chỉ mạng. Quá số lần thì phải chờ, kể cả khi nhập đúng.
  async function conThu(q, khoa, nhieu) {
    const d = await q.mot('SELECT so, tu FROM kt.dem_sai WHERE khoa=$1', khoa);
    if (d && Number(d.tu) > gio() - CHAN && d.so >= nhieu) throw loi(429, 'Nhập sai nhiều lần. Chờ 15 phút rồi thử lại.');
  }
  const demSai = (q, khoa) => q.lam(`INSERT INTO kt.dem_sai VALUES ($1,1,$2) ON CONFLICT (khoa) DO UPDATE SET
    so = CASE WHEN dem_sai.tu > $3 THEN dem_sai.so + 1 ELSE 1 END, tu = $2`, khoa, gio(), gio() - CHAN);

  async function nguoi(r) {
    if (!r.phien) throw loi(401, 'Cần đăng nhập lại.');
    const q = await csdl.dung(), b = bam(r.phien);
    const n = await q.mot('SELECT n.id, n.ho_ten, n.dang_nhap, n.phai_doi, p.dung_luc FROM kt.phien p JOIN kt.quan_tri n ON n.id=p.nguoi WHERE p.bam=$1 AND p.dung_luc > $2 AND p.tao_luc > $3 AND NOT n.khoa', b, gio() - PHIEN_IM, gio() - PHIEN_DAI);
    if (!n) throw loi(401, 'Cần đăng nhập lại.');
    if (gio() - Number(n.dung_luc) > 10 * 60_000) await q.lam('UPDATE kt.phien SET dung_luc=$1 WHERE bam=$2', gio(), b);
    return n;
  }
  const qt = f => async r => {
    const n = await nguoi(r);
    if (n.phai_doi) throw loi(403, 'Đặt mật khẩu mới trước đã.', { ly_do: 'doi_mat_khau' });
    return f(r, n, await csdl.dung());
  };
  const may = async (q, ma) => { const m = await q.mot('SELECT * FROM kt.may WHERE id=$1 AND NOT cho', String(ma ?? '')); if (!m) throw loi(404, 'Không có máy chủ này.'); return m; };
  const phanCua = async (q, m, ten) => (await q.mot('SELECT noi_dung FROM kt.phan WHERE may=$1 AND ten=$2', m, ten))?.noi_dung || [];

  // moTa viết lại lệnh thành câu đọc được, lấy tên từ số liệu máy đã gửi chứ không tin chữ của trình duyệt.
  async function moTa(q, m, loai, y) {
    const ten = TEN_LENH[loai][y.lenh], ds = await phanCua(q, m.id, loai), ct = [];
    if (y.lenh === 'them') ct.push(gon(loai === 'truong' ? y.ten : `${gon(y.ho_ten)} (${gon(y.dang_nhap)})`));
    else {
      const ma = y.ids?.length ? y.ids : [y.id], co = ma.map(i => ds.find(x => x.id === i)).filter(Boolean);
      if (co.length !== ma.length) throw loi(404, loai === 'truong' ? 'Không có trường này trên máy chủ đó.' : 'Có tài khoản không còn trên máy chủ đó. Tải lại trang rồi chọn lại.');
      ct.push(co.slice(0, 3).map(x => x.ten).join(', ') + (co.length > 3 ? ` và ${co.length - 3} người nữa` : ''));
    }
    if (y.lenh === 'vai') ct.push('thành ' + (TEN_VAI[y.vai_moi] || '?'));
    if (typeof y.bat === 'boolean') ct.push(y.bat ? 'bật' : 'tắt');
    if (y.ly_do) ct.push('lý do: ' + gon(y.ly_do));
    return `${ten}: ${ct.join(', ')}`.slice(0, 400);
  }
  async function giao(q, n, m, loai, y, mo_ta) {
    const ma = id();
    await q.lam('INSERT INTO kt.lenh (id, may, ten_may, loai, y, mo_ta, nguoi, nguoi_ten, tao_luc) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)', ma, m.id, m.ten, loai, JSON.stringify(y), mo_ta, n.id, n.ho_ten, gio());
    return ma;
  }

  return {
    'GET /tinh-trang': async r => {
      if (!csdl) return { csdl: false, da_thiet_lap: false, dang_nhap: false };
      const q = await csdl.dung();
      return { csdl: true, da_thiet_lap: !!await q.mot('SELECT 1 FROM kt.quan_tri LIMIT 1'), dang_nhap: await nguoi(r).then(() => true, () => false) };
    },

    // Mã thiết lập đặt trong phần cấu hình của Vercel, dùng một lần. Quên mật khẩu tổng thì chủ tài khoản Vercel đổi mã khác rồi thiết lập lại.
    'POST /thiet-lap': async r => {
      const y = r.than, q = await csdl.dung(), k = 'tl:' + r.ip;
      await conThu(q, k, 10);
      const dung = maThietLap && bangNhau(gon(y.ma), maThietLap) && (await q.mot("SELECT gia_tri FROM kt.cai_dat WHERE ten='ma_da_dung'"))?.gia_tri !== bam(maThietLap);
      if (!dung) { await demSai(q, k); throw loi(403, 'Mã thiết lập không đúng hoặc đã dùng rồi.'); }
      const n = { id: id(), ho_ten: chu(y.ho_ten, 'Họ và tên', 2, 60) }, dn = kiemDN(y.dang_nhap), mk = await bamMatKhau(kiemMK(y.mat_khau));
      return { dat: await csdl.giaoDich(async q => {
        await q.lam("INSERT INTO kt.cai_dat VALUES ('ma_da_dung',$1) ON CONFLICT (ten) DO UPDATE SET gia_tri=$1", bam(maThietLap));
        const co = await q.mot('SELECT id FROM kt.quan_tri WHERE dang_nhap=$1', dn);
        if (co) { n.id = co.id; await q.lam('UPDATE kt.quan_tri SET ho_ten=$2, mat_khau=$3, khoa=false, phai_doi=false WHERE id=$1', co.id, n.ho_ten, mk); await q.lam('DELETE FROM kt.phien WHERE nguoi=$1', co.id); }
        else await q.lam('INSERT INTO kt.quan_tri (id, ho_ten, dang_nhap, mat_khau, tao_luc, vao_luc) VALUES ($1,$2,$3,$4,$5,$5)', n.id, n.ho_ten, dn, mk, gio());
        await ghi(q, n, 'thiet_lap', dn);
        return moPhien(q, n.id);
      }) };
    },
    'POST /dang-nhap': async r => {
      const q = await csdl.dung(), dn = gon(r.than.dang_nhap).toLowerCase().slice(0, 60), k = ['dn:' + dn, 'ip:' + r.ip];
      await conThu(q, k[0], SAI_NHIEU); await conThu(q, k[1], SAI_MOT_IP);
      const n = await q.mot('SELECT * FROM kt.quan_tri WHERE dang_nhap=$1', dn);
      if (!await dungMatKhau(n?.mat_khau || 'scrypt$AAAAAAAAAAAAAAAAAAAAAA$' + 'A'.repeat(43), r.than.mat_khau ?? '') || !n) { for (const x of k) await demSai(q, x); throw loi(400, 'Tên đăng nhập hoặc mật khẩu chưa đúng.'); }
      if (n.khoa) throw loi(403, 'Tài khoản này đang bị khóa.');
      await q.lam('DELETE FROM kt.dem_sai WHERE khoa=$1', k[0]);
      await q.lam('UPDATE kt.quan_tri SET vao_luc=$1 WHERE id=$2', gio(), n.id);
      await ghi(q, n, 'dang_nhap', r.ip);
      return { dat: await moPhien(q, n.id), phai_doi: n.phai_doi };
    },
    'POST /dang-xuat': async r => { if (r.phien) await (await csdl.dung()).lam('DELETE FROM kt.phien WHERE bam=$1', bam(r.phien)); return { dat: '' }; },
    'GET /toi': async r => { const n = await nguoi(r); return { id: n.id, ten: n.ho_ten, dang_nhap: n.dang_nhap, phai_doi: n.phai_doi }; },
    'POST /doi-mat-khau': async r => {
      const n = await nguoi(r), q = await csdl.dung(), cu = (await q.mot('SELECT mat_khau FROM kt.quan_tri WHERE id=$1', n.id)).mat_khau;
      await conThu(q, 'doi:' + n.id, SAI_NHIEU);
      if (!n.phai_doi && !await dungMatKhau(cu, r.than.cu ?? '')) { await demSai(q, 'doi:' + n.id); throw loi(400, 'Mật khẩu đang dùng chưa đúng.'); }
      if (await dungMatKhau(cu, kiemMK(r.than.moi))) throw loi(400, 'Mật khẩu mới phải khác mật khẩu đang dùng.');
      const mk = await bamMatKhau(r.than.moi);
      return csdl.giaoDich(async q => {
        await q.lam('UPDATE kt.quan_tri SET mat_khau=$2, phai_doi=false WHERE id=$1', n.id, mk);
        await q.lam('DELETE FROM kt.phien WHERE nguoi=$1 AND bam<>$2', n.id, bam(r.phien));
        await ghi(q, n, 'doi_mat_khau');
        return { ok: true };
      });
    },

    // Số liệu mọi máy chủ gửi về. Trang đưa kèm vân tay lần trước để khỏi tải lại khi không có gì đổi, và mốc giờ của từng loại số
    // liệu đã có để chỉ nhận phần vừa đổi. Nhiều quá một lượt thì trả thêm "con", trang hỏi tiếp với sau=con.
    'GET /tong': qt(async (r, n, q) => {
      await bao.dangXem();
      const phan = (r.hoi.get('phan') || '').split(',').filter(x => PHAN.includes(x));
      const ds = await q.hoi(`SELECT id, ten, ten_he_thong, phien_ban, noi_luc::float8, lan_cuoi::float8, khoa, tt, trung_luc > $1 AS trung,
        (SELECT count(*)::int FROM kt.lenh WHERE may=may.id AND trang_thai IN ('cho','da_gui')) AS lenh_cho FROM kt.may WHERE NOT cho ORDER BY ten`, gio() - 86400_000);
      const xin = await q.hoi('SELECT id, ten, phien_ban, noi_luc::float8, xin, doi_chieu FROM kt.may WHERE cho ORDER BY noi_luc');
      const don = await donCho(q);
      for (const x of xin) x.don = don.find(d => d.loai === 'truong' && d.tt !== 'dang_lam' && cungTruong(d.ct, { ten: x.ten, ...x.xin }))?.id;
      const b = await q.hoi('SELECT may, ten, bam FROM kt.phan WHERE ten=ANY($1) ORDER BY may, ten', phan);
      const vt = bam(JSON.stringify([phan, b])).slice(0, 16), k = { gio: gio(), nghi: nhipNghi(ds.length), may: ds, xin, don, bam: vt };
      if (r.hoi.get('bam') === vt) return k;
      k.phan = Object.fromEntries(phan.map(p => [p, {}]));
      const moc = Object.fromEntries((r.hoi.get('moc') || '').split(',').map(x => x.split(':')).filter(x => PHAN.includes(x[0])).map(([p, l]) => [p, Number(l) || 0]));
      if (r.hoi.has('moc')) {
        const [luc = '0', may = '', ten = ''] = (r.hoi.get('sau') || '').split('.');
        const can = await q.hoi(`SELECT p.may, p.ten, p.luc::float8, octet_length(p.noi_dung::text)::float8 AS dai FROM kt.phan p JOIN unnest($1::text[], $2::bigint[]) c(ten, tu) ON c.ten=p.ten
          WHERE p.luc > c.tu AND (p.luc, p.may, p.ten) > ($3::bigint, $4, $5) ORDER BY p.luc, p.may, p.ten`, phan, phan.map(p => Math.trunc(moc[p] || 0)), Math.trunc(Number(luc) || 0), may, ten);
        let tong = 0, n = 0;
        while (n < can.length && (!n || tong + can[n].dai <= MOT_LUOT)) tong += can[n++].dai;
        const lay = can.slice(0, n), cuoi = lay.at(-1);
        for (const x of lay.length ? await q.hoi('SELECT p.may, p.ten, p.noi_dung FROM kt.phan p JOIN unnest($1::text[], $2::text[]) c(may, ten) ON c.may=p.may AND c.ten=p.ten', lay.map(x => x.may), lay.map(x => x.ten)) : []) k.phan[x.ten][x.may] = x.noi_dung;
        if (n < can.length) k.con = [cuoi.luc, cuoi.may, cuoi.ten].join('.');
      } else for (const x of await q.hoi('SELECT may, ten, noi_dung FROM kt.phan WHERE ten=ANY($1)', phan)) k.phan[x.ten][x.may] = x.noi_dung; // trang mở từ bản trước
      if (k.phan.truong) {
        const so = new Map((await q.hoi('SELECT truong, so FROM kt.ma_truong')).map(x => [x.truong, x.so]));
        for (const ds of Object.values(k.phan.truong)) for (const t of ds) t.ma_chung = t.trang_thai !== 'cho_duyet' && so.has(t.id) ? chuMa(so.get(t.id)) : '';
      }
      return k;
    }),

    'POST /ma-ket-noi': qt(async (r, n, q) => {
      const ten = chu(r.than.ten, 'Tên máy chủ', 2, 80), ma = taoMaGhep(), het = gio() + 86400_000;
      await q.lam('DELETE FROM kt.ma_ghep WHERE het_luc < $1', gio());
      await q.lam('INSERT INTO kt.ma_ghep VALUES ($1,$2,$3,$4)', bam(ma.replaceAll('-', '')), ten, gio(), het);
      await ghi(q, n, 'ma_ghep', ten);
      return { ma, het_luc: het };
    }),
    'POST /may': qt(async (r, n, q) => {
      const y = r.than;
      if (['duyet', 'tu_choi'].includes(y.viec)) {
        const m = await q.mot('SELECT id, ten, xin FROM kt.may WHERE id=$1 AND cho', String(y.id ?? ''));
        if (!m) throw loi(404, 'Yêu cầu này không còn. Có thể máy đã rút yêu cầu, hoặc người khác đã duyệt.');
        const ten = y.viec === 'duyet' && y.ten ? chu(y.ten, 'Tên máy chủ', 2, 80) : m.ten;
        if (y.viec === 'duyet') {
          await q.lam('UPDATE kt.may SET cho=false, ten=$2, noi_luc=$3 WHERE id=$1 AND cho', m.id, ten, gio());
          for (const d of await donCho(q)) if (d.loai === 'truong' && d.tt !== 'dang_lam' && cungTruong(d.ct, { ten: m.ten, ...m.xin })) await q.lam("UPDATE kt.dang_ky SET trang_thai='xong', xu_luc=$2 WHERE id=$1", d.id, gio());
        }
        else await q.lam('DELETE FROM kt.may WHERE id=$1 AND cho', m.id);
        await bao.coLenh([m.id]);
        await ghi(q, n, 'may_' + y.viec, ten);
        return { ok: true };
      }
      const m = await may(q, y.id);
      switch (y.viec) {
        case 'doi_ten': await q.lam('UPDATE kt.may SET ten=$2 WHERE id=$1', m.id, chu(y.ten, 'Tên máy chủ', 2, 80)); break;
        case 'khoa': case 'mo': await q.lam('UPDATE kt.may SET khoa=$2 WHERE id=$1', m.id, y.viec === 'khoa'); break;
        case 'go': await q.lam("UPDATE kt.lenh SET trang_thai='huy', loi='Máy chủ đã bị gỡ.', xong_luc=$2 WHERE may=$1 AND trang_thai IN ('cho','da_gui')", m.id, gio()); await q.lam('DELETE FROM kt.may WHERE id=$1', m.id); break;
        default: throw loi(400, 'Không có việc này.');
      }
      if (['khoa', 'mo'].includes(y.viec)) await bao.coLenh([m.id]); // để máy biết ngay, không chờ tới mốc đồng bộ
      await ghi(q, n, 'may_' + y.viec, m.ten + (y.viec === 'doi_ten' ? ' thành ' + gon(y.ten) : ''));
      return { ok: true };
    }),

    // Đồng ý vào một máy trường bằng quyền quản trị hệ thống. Nơi quay lại do chính máy đó khai lúc xin, không lấy từ link.
    'GET /vao': qt(async (r, n, q) => {
      const v = await q.mot("SELECT m.ten, v.ve FROM kt.vao v JOIN kt.may m ON m.id=v.may WHERE v.id=$1 AND v.ma_bam='' AND v.tao_luc > $2 AND NOT m.cho AND NOT m.khoa", r.hoi.get('id') || '', gio() - HAN_VAO);
      if (!v) throw loi(404, 'Lượt đăng nhập này đã dùng hoặc đã quá hạn. Quay lại máy của trường rồi bấm đăng nhập lại.');
      return v;
    }),
    'POST /vao': qt(async (r, n, q) => {
      const ma = ngauNhien(24), v = await q.mot("UPDATE kt.vao SET ma_bam=$2, nguoi=$3, nguoi_ten=$4, het_luc=$5 FROM kt.may m WHERE vao.id=$1 AND vao.ma_bam='' AND vao.tao_luc > $6 AND m.id=vao.may AND NOT m.cho AND NOT m.khoa RETURNING vao.id, vao.ve, m.ten", String(r.than.id ?? ''), bam(ma), n.id, n.ho_ten, gio() + 2 * 60_000, gio() - HAN_VAO);
      if (!v) throw loi(404, 'Lượt đăng nhập này đã dùng hoặc đã quá hạn. Quay lại máy của trường rồi bấm đăng nhập lại.');
      await ghi(q, n, 'vao_may', `${v.ten}, ${v.ve}`);
      return { den: `${v.ve}/api/gv/tu-trung-tam?id=${v.id}&ma=${ma}` };
    }),

    // Đơn đăng ký trên trang chủ. Trường: duyệt vào một máy dùng chung, hoặc nhận đơn rồi chờ trường cài máy riêng. Giáo viên: tạo tài khoản trên máy của trường.
    'POST /dang-ky': qt(async (r, n) => {
      const y = r.than, k = await csdl.giaoDich(async q => {
        const co = await q.mot('SELECT id FROM kt.dang_ky WHERE id=$1 FOR UPDATE', String(y.id ?? '')), d = co && (await donCho(q)).find(x => x.id === co.id);
        if (!d) throw loi(404, 'Đơn này không còn. Có thể người khác đã xử lý.');
        if (d.tt === 'dang_lam') throw loi(400, 'Đơn này đã duyệt, đang chờ máy chủ tạo tài khoản.');
        const ct = d.ct, ghiDon = viec => ghi(q, n, 'dk_' + viec, `${ct.ten_truong}, ${ct.ho_ten}`);
        if (['nhan', 'xong', 'tu_choi'].includes(y.viec) && (d.loai === 'truong' || y.viec === 'tu_choi')) {
          await q.lam('UPDATE kt.dang_ky SET trang_thai=$2, xu_luc=$3, lenh=NULL WHERE id=$1', d.id, y.viec, gio()); await ghiDon(y.viec);
          return { ok: true };
        }
        if (y.viec !== 'duyet') throw loi(400, 'Không có việc này.');
        let m, loai = d.loai === 'truong' ? 'truong' : 'tai_khoan', v;
        if (loai === 'truong') {
          m = await may(q, y.may);
          if (!m.tt.nhieu_truong) throw loi(400, 'Máy chủ này chỉ dành cho một trường. Chọn máy dùng chung khác, hoặc nhận đơn rồi chờ trường cài máy riêng.');
          v = { lenh: 'them', ten: ct.ten_truong, tinh: ct.tinh, noi: ct.noi, lien_he: ct.lien_he, ho_ten: ct.ho_ten, dang_nhap: ct.dang_nhap };
        } else {
          const t = (await truongDangDung(q)).find(t => t.id === ct.truong);
          if (!t) throw loi(400, 'Trường này không còn hoạt động trên máy chủ nào.');
          m = await may(q, t.may);
          v = { lenh: 'them', truong: ct.truong, ho_ten: ct.ho_ten, dang_nhap: ct.dang_nhap, cap_hoc: ct.cap_hoc, don_vi: ct.don_vi, vai_moi: 'giao_vien' };
        }
        const chuLenh = await moTa(q, m, loai, v), ma = await giao(q, n, m, loai, v, chuLenh);
        await q.lam("UPDATE kt.dang_ky SET trang_thai='cho', xu_luc=$2, lenh=$3 WHERE id=$1", d.id, gio(), ma); await ghiDon('duyet');
        return { lenh: [ma], may: m.id };
      });
      if (k.may) await bao.coLenh([k.may]);
      return k;
    }),

    'POST /lenh': qt(async (r, n) => {
      const { loai, y } = r.than, ds = [...new Set(r.than.may || [])];
      if (!Array.isArray(r.than.may) || !ds.length || ds.length > 500 || !y || typeof y !== 'object' || !LENH[loai]?.includes(y.lenh)) throw loi(400, 'Lệnh không hợp lệ.');
      if (y.ids && (!Array.isArray(y.ids) || y.ids.length > 200)) throw loi(400, 'Mỗi lần làm nhiều nhất 200 người trên một máy chủ.');
      const k = await csdl.giaoDich(async q => {
        const ma = [];
        for (const x of ds) { const m = await may(q, x), chuLenh = await moTa(q, m, loai, y); ma.push(await giao(q, n, m, loai, y, chuLenh)); await ghi(q, n, 'lenh', `${m.ten}. ${chuLenh}`); }
        return ma;
      });
      await bao.coLenh(ds);
      return { lenh: k };
    }),
    'GET /lenh': qt(async (r, n, q) => (await don(q), { gio: gio(), ds: await q.hoi(`SELECT id, may, ten_may, loai, mo_ta, nguoi_ten, tao_luc::float8, gui_luc::float8, xong_luc::float8, trang_thai, loi, ket_qua, kin IS NOT NULL AS co_mk FROM kt.lenh ORDER BY so DESC LIMIT 300`) })),
    'POST /lenh/huy': qt(async (r, n, q) => {
      const l = await q.mot("UPDATE kt.lenh SET trang_thai='huy', xong_luc=$2 WHERE id=$1 AND trang_thai='cho' RETURNING mo_ta, ten_may", String(r.than.id ?? ''), gio());
      if (!l) throw loi(400, 'Máy chủ đã nhận lệnh này nên không hủy được nữa.');
      await ghi(q, n, 'lenh_huy', `${l.ten_may}. ${l.mo_ta}`);
      return { ok: true };
    }),
    'POST /lenh/mat-khau': qt(async (r, n, q) => { // xem xong là xóa
      const l = await q.mot('WITH cu AS (SELECT id, kin, mo_ta FROM kt.lenh WHERE id=$1 AND kin IS NOT NULL FOR UPDATE) UPDATE kt.lenh SET kin=NULL FROM cu WHERE lenh.id=cu.id RETURNING cu.kin, cu.mo_ta', String(r.than.id ?? ''));
      if (!l) throw loi(404, 'Mật khẩu tạm này đã được xem rồi. Cần nữa thì đặt lại mật khẩu.');
      await ghi(q, n, 'xem_mat_khau', l.mo_ta);
      return { mat_khaus: moKin(biMat, l.kin) };
    }),

    'POST /chia-de': qt(async (r, n) => {
      const y = r.than, nhan = Array.isArray(y.nhan) ? y.nhan : [], loiNhan = gon(y.loi_nhan).slice(0, 300);
      if (!nhan.length || nhan.length > 500) throw loi(400, 'Chưa chọn nơi nhận.');
      const co = [];
      await csdl.giaoDich(async q => {
        const nguon = await may(q, y.may), de = (await phanCua(q, nguon.id, 'de')).find(d => d.id === y.de);
        if (!de) throw loi(404, 'Không thấy đề này trên máy chủ đó nữa.');
        const theo = new Map(); // mỗi máy nhận một lượt, có thể cho nhiều trường
        for (const x of nhan) {
          const m = theo.get(x.may)?.m || await may(q, x.may), den = theo.get(m.id)?.den || [];
          den.push(x.truong ? { loai: 'truong', id: String(x.truong) } : { loai: 'tat_ca', id: '' });
          theo.set(m.id, { m, den });
        }
        const khac = [...theo.values()].filter(x => x.m.id !== nguon.id), minh = theo.get(nguon.id);
        if (minh) { await giao(q, n, nguon, 'chia_de', { de: de.id, den: minh.den, loi_nhan: loiNhan }, `Chia đề: ${de.ten}`); co.push(nguon.id); }
        if (khac.length) {
          const c = id();
          await q.lam('INSERT INTO kt.chuyen (id, tu_may, de, ten, nhan, loi_nhan, nguoi, nguoi_ten, tao_luc) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)', c, nguon.id, de.id, de.ten, JSON.stringify(khac.map(x => ({ may: x.m.id, den: x.den }))), loiNhan, n.id, n.ho_ten, gio());
          await giao(q, n, nguon, 'gui_de', { chuyen: c, de: de.id, nhan: khac.map(x => ({ may: x.m.id, khoa_cong: x.m.khoa_cong })) }, `Gửi đề: ${de.ten}, tới ${khac.map(x => x.m.ten).slice(0, 3).join(', ')}${khac.length > 3 ? ` và ${khac.length - 3} máy nữa` : ''}`);
          co.push(nguon.id);
        }
        await ghi(q, n, 'chia_de', `${de.ten}, từ ${nguon.ten} tới ${[...theo.values()].map(x => x.m.ten).slice(0, 5).join(', ')}`);
      });
      await bao.coLenh(co);
      return { ok: true };
    }),

    'GET /quan-tri': qt(async (r, n, q) => ({ ds: await q.hoi('SELECT id, ho_ten, dang_nhap, khoa, phai_doi, tao_luc::float8, vao_luc::float8 FROM kt.quan_tri ORDER BY tao_luc') })),
    'POST /quan-tri': qt(async (r, n, q) => {
      const y = r.than, tam = chuSo(10);
      if (y.viec === 'them') {
        const m = { id: id(), ho_ten: chu(y.ho_ten, 'Họ và tên', 2, 60), dn: kiemDN(y.dang_nhap) };
        if (await q.mot('SELECT 1 FROM kt.quan_tri WHERE dang_nhap=$1', m.dn)) throw loi(400, 'Tên đăng nhập này đã có người dùng.');
        await q.lam('INSERT INTO kt.quan_tri (id, ho_ten, dang_nhap, mat_khau, phai_doi, tao_luc) VALUES ($1,$2,$3,$4,true,$5)', m.id, m.ho_ten, m.dn, await bamMatKhau(tam), gio());
        await ghi(q, n, 'qt_them', `${m.ho_ten} (${m.dn})`);
        return { id: m.id, dang_nhap: m.dn, mat_khau: tam };
      }
      const t = await q.mot('SELECT * FROM kt.quan_tri WHERE id=$1', String(y.id ?? ''));
      if (!t) throw loi(404, 'Không có tài khoản này.');
      if (t.id === n.id) throw loi(400, 'Không tự khóa hay xóa tài khoản của chính mình được.');
      let k = { ok: true };
      switch (y.viec) {
        case 'khoa': await q.lam('UPDATE kt.quan_tri SET khoa=true WHERE id=$1', t.id); break;
        case 'mo': await q.lam('UPDATE kt.quan_tri SET khoa=false WHERE id=$1', t.id); break;
        case 'dat_lai': await q.lam('UPDATE kt.quan_tri SET mat_khau=$2, phai_doi=true WHERE id=$1', t.id, await bamMatKhau(tam)); k = { dang_nhap: t.dang_nhap, mat_khau: tam }; break;
        case 'xoa': await q.lam('DELETE FROM kt.quan_tri WHERE id=$1', t.id); break;
        default: throw loi(400, 'Không có việc này.');
      }
      if (y.viec !== 'mo') await q.lam('DELETE FROM kt.phien WHERE nguoi=$1', t.id);
      await ghi(q, n, 'qt_' + y.viec, `${t.ho_ten} (${t.dang_nhap})`);
      return k;
    }),
    'GET /nhat-ky': qt(async (r, n, q) => ({ ds: await q.hoi('SELECT luc::float8, nguoi_ten, viec, ct FROM kt.nhat_ky ORDER BY id DESC LIMIT 400') })),
  };
}
