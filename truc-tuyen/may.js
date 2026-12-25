// Phần của máy chủ các trường: ghép, gửi số liệu, nhận lệnh, gửi và nhận đề. Máy trường luôn là bên gọi tới.
import { loi, gon, chu } from './loi.js';
import { bam, bangNhau, chuSo, gonMa, khoaKin, ngauNhien } from './mat-ma.js';
import { PHAN } from './quan-tri.js';
import { CAP_MA, chuMa } from './csdl.js';
import { HAN_VAO, hetHanLenh } from './don.js';
import { nhipNghi } from './bao.js';

const GIAO_LAI = 2 * 60_000, NHO_LAN_CHAY = 30;
const XIN_MOT_IP = 10, XIN_NHIEU = 300;
// Nơi quay lại sau khi quản trị tổng đồng ý: https, hoặc http ngay trên máy đó hay trong mạng nội bộ của trường.
const NOI_VE = /^(https:\/\/[a-z0-9.-]{1,120}(:\d{2,5})?|http:\/\/(localhost|(10|127|192\.168|172\.(1[6-9]|2\d|3[01]))(\.\d{1,3}){2,3})(:\d{2,5})?)$/;
const PHAN_NHIEU = 20, PHAN_TO = 3_500_000;

export function duongMay({ csdl, bao, don, gio, biMat }) {
  const xacNhan = async (r, q, choDuyet) => {
    const [, id, khoa] = /^Bearer ([\w-]{6,40})\.([\w-]{20,100})$/.exec(r.dau.get('authorization') || '') || [];
    const m = id && await q.mot('SELECT * FROM kt.may WHERE id=$1', id);
    if (!m || !bangNhau(m.bam_khoa, bam(khoa))) throw loi(401, 'Quản trị trung tâm đã gỡ máy chủ này.', { ly_do: 'da_go' });
    if (m.khoa) { await bao.het(m.id); throw loi(403, 'Quản trị trung tâm đang tạm khóa máy chủ này.', { ly_do: 'khoa' }); }
    if (m.cho && !choDuyet) throw loi(403, 'Yêu cầu kết nối đang chờ quản trị hệ thống duyệt.', { ly_do: 'cho_duyet' });
    return m;
  };
  const docKhoaCong = y => { const b = Buffer.from(String(y.khoa_cong ?? ''), 'base64'); if (b.length !== 32) throw loi(400, 'Yêu cầu không đúng dạng.'); return b.toString('base64'); };
  // Mỗi lần mở chương trình, máy trường có một mã lần chạy mới. Lần chạy đã bị lần khác thay mà vẫn gọi tới, nghĩa là có hai
  // máy đang dùng chung một kết nối, thường do chép cả thư mục dữ liệu sang máy mới mà máy cũ còn bật. Chỉ nhận máy mở sau.
  const lanChay = y => typeof y.chay === 'string' ? y.chay.slice(0, 40) : '';
  // tachMatKhau lấy mật khẩu tạm ra khỏi kết quả để cất riêng ở dạng khóa.
  async function tachMatKhau(q, l, kq) {
    if (!kq || typeof kq !== 'object') return [null, null];
    const { mat_khau, mat_khaus, ...con } = kq;
    let ds = Array.isArray(mat_khaus) ? mat_khaus : [];
    if (mat_khau) {
      const t = l.loai === 'tai_khoan' && (await q.mot("SELECT noi_dung FROM kt.phan WHERE may=$1 AND ten='tai_khoan'", l.may))?.noi_dung.find(x => x.id === (l.y.id || l.y.ids?.[0]));
      ds = [{ ten: l.y.ho_ten || t?.ten || '', dang_nhap: con.dang_nhap || l.y.dang_nhap || t?.dang_nhap || '', mat_khau }];
    }
    return [con, ds.length ? khoaKin(biMat, ds.map(x => ({ ten: String(x.ten), dang_nhap: String(x.dang_nhap), mat_khau: String(x.mat_khau) }))) : null];
  }
  const donChuyen = (q, c) => q.lam(`DELETE FROM kt.chuyen WHERE id=$1 AND NOT EXISTS (SELECT 1 FROM kt.lenh WHERE loai='nhan_de' AND y->>'chuyen'=$1 AND trang_thai IN ('cho','da_gui'))`, c);

  const chuyen = f => async (r, ma, so) => {
    const q = await csdl.dung(), m = await xacNhan(r, q), c = await q.mot('SELECT * FROM kt.chuyen WHERE id=$1', ma);
    if (!c) throw loi(404, 'Không còn lượt chuyển đề này.');
    return f(q, m, c, Number(so), r);
  };

  return {
    'POST /ket-noi': async r => {
      const y = r.than, q = await csdl.dung(), k = 'ghep:' + r.ip;
      const d = await q.mot('SELECT so, tu FROM kt.dem_sai WHERE khoa=$1', k);
      if (d && Number(d.tu) > gio() - 15 * 60_000 && d.so >= 20) throw loi(429, 'Nhập sai mã nhiều lần. Chờ 15 phút rồi thử lại.');
      const khoaCong = docKhoaCong(y);
      const ma = await q.mot('DELETE FROM kt.ma_ghep WHERE bam=$1 RETURNING ten, het_luc', bam(gonMa(y.ma)));
      if (!ma || Number(ma.het_luc) < gio()) {
        await q.lam('INSERT INTO kt.dem_sai VALUES ($1,1,$2) ON CONFLICT (khoa) DO UPDATE SET so = CASE WHEN dem_sai.tu > $3 THEN dem_sai.so + 1 ELSE 1 END, tu = $2', k, gio(), gio() - 15 * 60_000);
        throw loi(400, 'Mã kết nối không đúng, đã dùng hoặc đã quá hạn. Lấy mã mới ở trang quản trị trung tâm.');
      }
      const id = ngauNhien(12), khoa = ngauNhien(32);
      await q.lam('INSERT INTO kt.may (id, ten, ten_he_thong, bam_khoa, khoa_cong, phien_ban, noi_luc, lan_cuoi) VALUES ($1,$2,$3,$4,$5,$6,$7,$7)', id, ma.ten, gon(y.ten).slice(0, 80), bam(khoa), khoaCong, gon(y.phien_ban).slice(0, 20), gio());
      await q.lam("INSERT INTO kt.nhat_ky (luc, nguoi, nguoi_ten, viec, ct) VALUES ($1,'','Máy chủ','may_noi',$2)", gio(), ma.ten);
      return { id, khoa, ten: ma.ten };
    },

    // Máy trường xin kết nối, không cần mã. Quản trị tổng so mã đối chiếu rồi duyệt; chưa duyệt thì máy đó không gửi hay nhận được gì.
    'POST /xin-noi': async r => {
      const y = r.than, q = await csdl.dung(), k = 'xin:' + r.ip, khoaCong = docKhoaCong(y), ten = chu(y.ten, 'Tên trường', 2, 80);
      const d = await q.mot('INSERT INTO kt.dem_sai VALUES ($1,1,$2) ON CONFLICT (khoa) DO UPDATE SET so = CASE WHEN dem_sai.tu > $3 THEN dem_sai.so + 1 ELSE 1 END, tu = $2 RETURNING so', k, gio(), gio() - 15 * 60_000);
      if (d.so > XIN_MOT_IP) throw loi(429, 'Gửi yêu cầu quá nhiều lần. Chờ 15 phút rồi thử lại.');
      if ((await q.mot('SELECT count(*)::int n FROM kt.may WHERE cho')).n >= XIN_NHIEU) throw loi(429, 'Đang có quá nhiều yêu cầu chờ duyệt. Hãy gửi lại sau.');
      const id = ngauNhien(12), khoa = ngauNhien(32), doiChieu = chuSo(4), ct = Object.fromEntries(['nguoi', 'lien_he', 'tinh', 'noi'].map(t => [t, gon(y[t]).slice(0, 120)]));
      await q.lam('INSERT INTO kt.may (id, ten, ten_he_thong, bam_khoa, khoa_cong, phien_ban, noi_luc, cho, xin, doi_chieu) VALUES ($1,$2,$2,$3,$4,$5,$6,true,$7,$8)', id, ten, bam(khoa), khoaCong, gon(y.phien_ban).slice(0, 20), gio(), JSON.stringify(ct), doiChieu);
      await q.lam("INSERT INTO kt.nhat_ky (luc, nguoi, nguoi_ten, viec, ct) VALUES ($1,'','Máy chủ','may_xin',$2)", gio(), ten);
      return { id, khoa, doi_chieu: doiChieu };
    },
    'GET /xin-noi': async r => { const m = await xacNhan(r, await csdl.dung(), true); return { duyet: !m.cho, ten: m.ten }; },

    // Quản trị tổng vào máy trường: máy xin một lượt, người đó đồng ý trên trang trung tâm, máy đổi mã một lần lấy tên người vào.
    // Mật khẩu của quản trị tổng không bao giờ đi qua máy trường.
    'POST /xin-vao': async r => {
      const q = await csdl.dung(), m = await xacNhan(r, q), ve = String(r.than.ve ?? '').toLowerCase();
      if (!NOI_VE.test(ve)) throw loi(400, 'Địa chỉ của máy chủ chưa dùng được để đăng nhập. Mở trang bằng localhost hoặc bằng địa chỉ https.');
      const id = ngauNhien(18);
      await q.lam('INSERT INTO kt.vao (id, may, ve, tao_luc) VALUES ($1,$2,$3,$4)', id, m.id, ve, gio());
      return { id };
    },
    'POST /vao': async r => {
      const q = await csdl.dung(), m = await xacNhan(r, q);
      const v = await q.mot("DELETE FROM kt.vao USING kt.quan_tri n WHERE vao.id=$1 AND vao.may=$2 AND vao.ma_bam=$3 AND vao.ma_bam<>'' AND vao.het_luc > $4 AND n.id=vao.nguoi AND NOT n.khoa RETURNING n.id, n.ho_ten", String(r.than.id ?? ''), m.id, bam(String(r.than.ma ?? '')), gio());
      if (!v) throw loi(400, 'Lượt đăng nhập này đã dùng hoặc đã quá hạn. Bấm đăng nhập lại.');
      return { id: v.id, ten: v.ho_ten };
    },

    // Hỏi nhanh mỗi phút. Không đụng tới cơ sở dữ liệu, và không lộ gì ngoài hai chữ có, không.
    'GET /goi': async r => bao.hoi(r.hoi.get('may') || ''),

    'POST /dong-bo': async r => {
      const y = r.than;
      const { m, k } = await csdl.giaoDich(async q => {
        const m = await xacNhan(r, q), luc = gio(), chay = lanChay(y);
        if (chay && chay !== m.chay) {
          if (m.chay_cu.includes(chay)) { await q.lam('UPDATE kt.may SET trung_luc=$2 WHERE id=$1', m.id, luc); return {}; }
          await q.lam('UPDATE kt.may SET chay=$2, chay_cu=$3 WHERE id=$1', m.id, chay, JSON.stringify([m.chay, ...m.chay_cu].filter(Boolean).slice(0, NHO_LAN_CHAY)));
        }
        await q.lam('UPDATE kt.may SET lan_cuoi=$2, phien_ban=$3, ten_he_thong=$4, tt=$5 WHERE id=$1', m.id, luc, gon(y.phien_ban).slice(0, 20) || m.phien_ban, gon(y.ten_he_thong).slice(0, 80) || m.ten_he_thong,
          JSON.stringify({ vai: gon(y.tt?.vai).slice(0, 20), nhieu_truong: !!y.tt?.nhieu_truong, mot_quan_tri: !!y.tt?.mot_quan_tri, dia_chi: typeof y.tt?.dia_chi === 'string' && /^[a-z0-9.-]{3,120}$/.test(y.tt.dia_chi) ? y.tt.dia_chi : '' }));

        const nhan = [];
        for (const x of (Array.isArray(y.ket_qua) ? y.ket_qua : []).slice(0, 200)) {
          const l = await q.mot('SELECT id, may, loai, y, trang_thai, gui_luc::float8 FROM kt.lenh WHERE id=$1 AND may=$2', String(x.id), m.id);
          nhan.push(x.id); // lệnh lạ hay đã xong thì máy cũng không phải báo lại nữa
          if (!l || !(['da_gui', 'cho'].includes(l.trang_thai) || l.trang_thai === 'huy' && l.gui_luc)) continue; // báo muộn hơn 30 ngày vẫn ghi đúng là đã làm
          const [kq, kin] = await tachMatKhau(q, l, x.kq);
          await q.lam('UPDATE kt.lenh SET trang_thai=$2, loi=$3, ket_qua=$4, kin=$5, xong_luc=$6 WHERE id=$1', l.id, x.ok ? 'xong' : 'hong', gon(x.loi).slice(0, 500), kq && JSON.stringify(kq), kin, luc);
          if (l.loai === 'nhan_de' || l.loai === 'gui_de' && !x.ok) await donChuyen(q, l.y.chuyen);
        }

        for (const ten of PHAN) {
          const v = y.phan?.[ten];
          if (!Array.isArray(v)) continue;
          await q.lam('INSERT INTO kt.phan VALUES ($1,$2,$3,$4,$5) ON CONFLICT (may, ten) DO UPDATE SET bam=$3, noi_dung=$4, luc=$5 WHERE phan.bam <> $3 OR $3 = \'\'', m.id, ten, String(y.bam?.[ten] ?? '').slice(0, 64), JSON.stringify(v), luc);
        }
        if (Array.isArray(y.phan?.truong)) await q.lam(CAP_MA + ' AND p.may = $1 ORDER BY x.thu ON CONFLICT DO NOTHING', m.id);
        const maTruong = Object.fromEntries((await q.hoi("SELECT c.truong, c.so FROM kt.phan p, jsonb_array_elements(p.noi_dung) t JOIN kt.ma_truong c ON c.truong = t->>'id' WHERE p.may=$1 AND p.ten='truong'", m.id)).map(x => [x.truong, chuMa(x.so)]));
        const co = Object.fromEntries((await q.hoi('SELECT ten, bam FROM kt.phan WHERE may=$1', m.id)).map(x => [x.ten, x.bam]));
        const can = PHAN.filter(t => y.bam && t in y.bam && co[t] !== y.bam[t]);

        await hetHanLenh(q, luc, m.id);
        const lenh = await q.hoi(`UPDATE kt.lenh SET trang_thai='da_gui', gui_luc=$2 WHERE id IN (SELECT id FROM kt.lenh WHERE may=$1 AND (trang_thai='cho' OR trang_thai='da_gui' AND gui_luc < $3) ORDER BY so LIMIT 50)
          RETURNING id, so, loai, y, nguoi_ten AS nguoi`, m.id, luc, luc - GIAO_LAI);
        const quanTri = (await q.hoi('SELECT id FROM kt.quan_tri WHERE NOT khoa')).map(x => x.id);
        const nghi = nhipNghi((await q.mot('SELECT count(*)::int n FROM kt.may WHERE NOT cho')).n);
        return { m, k: { gio: luc, nghi, quan_tri: quanTri, ma_truong: maTruong, ten: m.ten, nhan, can, lenh: lenh.sort((a, b) => a.so - b.so).map(({ so, ...l }) => l) } };
      });
      if (!m) throw loi(409, 'Có máy khác mở sau đang dùng chính kết nối này, vì dữ liệu đã được chép sang đó. Máy này ngừng gửi số liệu. Muốn quản lý cả hai máy thì ngắt kết nối ở máy này rồi nhập một mã kết nối mới.', { ly_do: 'trung' });
      await bao.het(m.id);
      await don(await csdl.dung());
      return { ...k, xem: (await bao.hoi(m.id)).xem };
    },

    'POST /ngat': async r => {
      const q = await csdl.dung(), m = await xacNhan(r, q, true);
      if (m.chay_cu.includes(lanChay(r.than))) { await q.lam('UPDATE kt.may SET trung_luc=0 WHERE id=$1', m.id); return { ok: true }; } // máy cũ rút lui, máy mới giữ kết nối
      await q.lam("UPDATE kt.lenh SET trang_thai='huy', loi='Máy chủ đã tự ngắt kết nối.', xong_luc=$2 WHERE may=$1 AND trang_thai IN ('cho','da_gui')", m.id, gio());
      await q.lam('DELETE FROM kt.may WHERE id=$1', m.id);
      await q.lam("INSERT INTO kt.nhat_ky (luc, nguoi, nguoi_ten, viec, ct) VALUES ($1,'','Máy chủ','may_ngat',$2)", gio(), m.ten);
      return { ok: true };
    },

    'PUT /chuyen/:ma/:so': chuyen(async (q, m, c, so, r) => {
      if (c.tu_may !== m.id || c.so_phan) throw loi(403, 'Máy này không gửi được đề ở lượt chuyển này.');
      if (!(so >= 0 && so < PHAN_NHIEU) || !r.tho.length || r.tho.length > PHAN_TO) throw loi(400, 'Phần gửi không hợp lệ.');
      await q.lam('INSERT INTO kt.chuyen_phan VALUES ($1,$2,$3) ON CONFLICT (chuyen, so) DO UPDATE SET noi_dung=$3', c.id, so, r.tho);
      return { ok: true };
    }),
    'GET /chuyen/:ma/:so': chuyen(async (q, m, c, so) => {
      if (!c.so_phan || !c.nhan.some(x => x.may === m.id)) throw loi(403, 'Đề này không gửi cho máy này.');
      const p = await q.mot('SELECT noi_dung FROM kt.chuyen_phan WHERE chuyen=$1 AND so=$2', c.id, so);
      if (!p) throw loi(404, 'Thiếu một phần của đề.');
      return p.noi_dung;
    }),
    'POST /chuyen/:ma/xong': async (r, ma) => {
      const co = [];
      await csdl.giaoDich(async q => {
        const m = await xacNhan(r, q), c = await q.mot('SELECT * FROM kt.chuyen WHERE id=$1 AND tu_may=$2 FOR UPDATE', ma, m.id), so = r.than.so_phan;
        if (!c) throw loi(404, 'Không còn lượt chuyển đề này.');
        if (c.so_phan) return; // máy hỏi lại vì chưa nhận được trả lời lần trước
        if ((await q.mot('SELECT count(*)::int n FROM kt.chuyen_phan WHERE chuyen=$1', c.id)).n !== so || !so) throw loi(400, 'Đề gửi chưa trọn.');
        await q.lam('UPDATE kt.chuyen SET so_phan=$2 WHERE id=$1', c.id, so);
        for (const x of c.nhan) {
          const n = await q.mot('SELECT id, ten FROM kt.may WHERE id=$1', x.may), khoa = r.than.khoa?.[x.may];
          if (!n || typeof khoa !== 'string') continue;
          await q.lam('INSERT INTO kt.lenh (id, may, ten_may, loai, y, mo_ta, nguoi, nguoi_ten, tao_luc) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)', ngauNhien(9), n.id, n.ten, 'nhan_de',
            JSON.stringify({ chuyen: c.id, so_phan: so, khoa: khoa.slice(0, 400), den: x.den, loi_nhan: c.loi_nhan, ten: c.ten, tu: m.ten }), `Nhận đề: ${c.ten}, từ ${m.ten}`, c.nguoi, c.nguoi_ten, gio());
          co.push(n.id);
        }
      });
      await bao.coLenh(co);
      return { ok: true };
    },
  };
}
