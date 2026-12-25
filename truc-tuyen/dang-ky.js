// Đăng ký ngay trên trang chủ khaothiso.vercel.app: trường mới, hoặc giáo viên của một trường đã có. Đơn nằm ở trang quản trị chờ duyệt.
// Không nhận mật khẩu ở đây. Duyệt xong thì máy của trường tạo tài khoản với mật khẩu tạm, người đó đặt lại khi đăng nhập lần đầu.
import { loi, gon, chu } from './loi.js';
import { chuMa } from './csdl.js';
import { ngauNhien } from './mat-ma.js';

export const TINH = ['An Giang', 'Bắc Ninh', 'Cà Mau', 'Cần Thơ', 'Cao Bằng', 'Đà Nẵng', 'Đắk Lắk', 'Điện Biên', 'Đồng Nai', 'Đồng Tháp', 'Gia Lai', 'Hà Nội', 'Hà Tĩnh', 'Hải Phòng', 'Huế', 'Hưng Yên', 'Khánh Hòa', 'Lai Châu', 'Lâm Đồng', 'Lạng Sơn', 'Lào Cai', 'Nghệ An', 'Ninh Bình', 'Phú Thọ', 'Quảng Ngãi', 'Quảng Ninh', 'Quảng Trị', 'Sơn La', 'Tây Ninh', 'Thái Nguyên', 'Thanh Hóa', 'Thành phố Hồ Chí Minh', 'Tuyên Quang', 'Vĩnh Long'];
const CHAN = 15 * 60_000, MOT_IP = { truong: 10, giao_vien: 60 }, CHO_NHIEU = { truong: 500, giao_vien: 5000 }; // cả trường cùng đăng ký thì chung một địa chỉ mạng

export const kiemDN = dn => { const s = gon(dn).toLowerCase(); if (!/^[a-z0-9._@+-]{3,60}$/.test(s)) throw loi(400, 'Tên đăng nhập là email, số điện thoại, hoặc chữ không dấu và số, từ 3 ký tự, không có dấu cách.'); return s; };
const kiemLH = s => { const g = gon(s); if (!/^[0-9+() .-]{8,20}$|^[^@\s]{1,60}@[^@\s]{1,60}\.[^@\s]{2,20}$/.test(g)) throw loi(400, 'Cần số điện thoại hoặc email, để quản trị hệ thống liên lạc.'); return g; };

// Hai cách viết của cùng một tên trường: “Trường TH & THCS Na Rì 1” và “TH&THCS Na Rì 1”.
export const tenGon = s => gon(s).toLowerCase().replace(/[\s.,\-–_'"()&]+/g, '').replace(/^trường/, '');
const soGon = s => String(s ?? '').replace(/\D/g, '').replace(/^84/, '0');
// Tên trường trùng nhau nhiều giữa các tỉnh, nên phải cùng số điện thoại hoặc cùng tỉnh mới coi là một.
export const cungTruong = (ct, x) => tenGon(ct.ten_truong) === tenGon(x.ten) && (soGon(ct.lien_he).length > 7 && soGon(ct.lien_he) === soGon(x.lien_he) || !!ct.tinh && ct.tinh === x.tinh);

// Đơn còn phải xem: chưa ai duyệt, đang chờ máy tạo tài khoản, hoặc đã nhận và chờ trường cài máy. Máy làm không được thì đơn tự trở lại.
const TT = "CASE WHEN l.trang_thai IN ('cho','da_gui') THEN 'dang_lam' ELSE d.trang_thai END";
export const donCho = q => q.hoi(`SELECT d.id, d.loai, d.ct, d.luc::float8, ${TT} AS tt, CASE WHEN l.trang_thai IN ('hong','huy') THEN l.loi ELSE '' END AS loi, coalesce(l.ten_may,'') AS ten_may
  FROM kt.dang_ky d LEFT JOIN kt.lenh l ON l.id = d.lenh WHERE d.trang_thai IN ('cho','nhan') AND l.trang_thai IS DISTINCT FROM 'xong' ORDER BY d.luc LIMIT 1000`);
export const truongDangDung = q => q.hoi(`SELECT t->>'id' AS id, t->>'ten' AS ten, coalesce(t->>'tinh','') AS tinh, coalesce(t->>'noi','') AS noi, m.id AS may, m.tt->>'dia_chi' AS dia_chi, c.so
  FROM kt.phan p JOIN kt.may m ON m.id = p.may AND NOT m.cho AND NOT m.khoa, jsonb_array_elements(p.noi_dung) t LEFT JOIN kt.ma_truong c ON c.truong = t->>'id'
  WHERE p.ten = 'truong' AND t->>'trang_thai' = 'hoat_dong' ORDER BY m.lan_cuoi DESC`);

export function duongDangKy({ csdl, gio }) {
  async function nhan(r, loai, ct, trung) {
    const q = await csdl.dung(), k = `dk:${loai}:${r.ip}`;
    if (await trung(q)) throw loi(400, 'Bạn đã gửi đơn này rồi. Quản trị hệ thống sẽ liên lạc khi duyệt.');
    const d = await q.mot('INSERT INTO kt.dem_sai VALUES ($1,1,$2) ON CONFLICT (khoa) DO UPDATE SET so = CASE WHEN dem_sai.tu > $3 THEN dem_sai.so + 1 ELSE 1 END, tu = CASE WHEN dem_sai.tu > $3 THEN dem_sai.tu ELSE $2 END RETURNING so', k, gio(), gio() - CHAN);
    if (d.so > MOT_IP[loai]) throw loi(429, 'Có quá nhiều đơn gửi từ mạng này. Chờ 15 phút rồi thử lại.');
    if ((await q.mot("SELECT count(*)::int n FROM kt.dang_ky WHERE loai=$1 AND trang_thai='cho'", loai)).n >= CHO_NHIEU[loai]) throw loi(429, 'Đang có quá nhiều đơn chờ duyệt. Hãy gửi lại sau.');
    await q.lam('INSERT INTO kt.dang_ky (id, loai, ct, luc) VALUES ($1,$2,$3,$4)', ngauNhien(9), loai, JSON.stringify(ct), gio());
    await q.lam("INSERT INTO kt.nhat_ky (luc, nguoi, nguoi_ten, viec, ct) VALUES ($1,'','Trang chủ',$2,$3)", gio(), 'dk_' + loai, `${ct.ten_truong}, ${ct.ho_ten}`);
    return { ok: true };
  }
  return {
    'GET /truong': async () => {
      const co = new Set(), ds = (await truongDangDung(await csdl.dung())).filter(t => !co.has(t.id) && co.add(t.id));
      return { tinh: TINH, ds: ds.map(t => ({ id: t.id, ma: t.so ? chuMa(t.so) : '', ten: t.ten, tinh: t.tinh, noi: t.noi, dia_chi: t.dia_chi || '' })).sort((a, b) => a.ten.localeCompare(b.ten, 'vi')) };
    },
    'POST /truong': async r => {
      const y = r.than, ct = { ten_truong: chu(y.ten_truong, 'Tên trường', 3, 80), tinh: gon(y.tinh), noi: gon(y.noi).slice(0, 120), lien_he: kiemLH(y.lien_he), ho_ten: chu(y.ho_ten, 'Họ và tên', 2, 60), dang_nhap: kiemDN(y.dang_nhap) };
      if (!TINH.includes(ct.tinh)) throw loi(400, 'Chọn tỉnh, thành phố của trường.');
      return nhan(r, 'truong', ct, async q => (await q.hoi("SELECT ct FROM kt.dang_ky WHERE loai='truong' AND trang_thai IN ('cho','nhan')")).some(d => cungTruong(d.ct, { ten: ct.ten_truong, lien_he: ct.lien_he })));
    },
    'POST /giao-vien': async r => {
      const y = r.than, q = await csdl.dung(), t = (await truongDangDung(q)).find(t => t.id === String(y.truong ?? ''));
      if (!t) throw loi(400, 'Chọn trường của bạn trong danh sách. Chưa thấy trường thì đăng ký trường trước.');
      const ct = { truong: t.id, ten_truong: t.ten, ma_truong: t.so ? chuMa(t.so) : '', tinh: t.tinh, ho_ten: chu(y.ho_ten, 'Họ và tên', 2, 60), lien_he: kiemLH(y.lien_he), dang_nhap: kiemDN(y.dang_nhap),
        cap_hoc: ['tieu_hoc', 'thcs', 'thpt'].includes(y.cap_hoc) ? y.cap_hoc : '', don_vi: gon(y.don_vi).slice(0, 80) };
      if (await q.mot("SELECT 1 FROM kt.phan p, jsonb_array_elements(p.noi_dung) x WHERE p.may=$1 AND p.ten='tai_khoan' AND x->>'dang_nhap'=$2", t.may, ct.dang_nhap)) throw loi(400, 'Tên đăng nhập này đã có người dùng. Chọn tên khác, hoặc đăng nhập nếu đó là tài khoản của bạn.');
      return nhan(r, 'giao_vien', ct, async q => !!await q.mot("SELECT 1 FROM kt.dang_ky d LEFT JOIN kt.lenh l ON l.id=d.lenh WHERE d.loai='giao_vien' AND d.trang_thai='cho' AND l.trang_thai IS DISTINCT FROM 'xong' AND d.ct->>'truong'=$1 AND d.ct->>'dang_nhap'=$2", ct.truong, ct.dang_nhap));
    },
  };
}
