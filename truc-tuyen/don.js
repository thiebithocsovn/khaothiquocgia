// Dọn những thứ đã quá hạn. Chạy nhiều nhất mỗi giờ một lần, nhân lúc có máy đồng bộ hoặc có người xem.
export const HAN_LENH = 30 * 86400_000, HAN_MK = 3 * 86400_000, HAN_CHUYEN = 14 * 86400_000, HAN_XIN = 30 * 86400_000, HAN_VAO = 10 * 60_000, HAN_DON = 365 * 86400_000;

// hetHanLenh: máy tắt quá 30 ngày thì lệnh hết hạn. may là null thì xét mọi máy, vì máy hỏng hẳn sẽ không bao giờ tự gọi tới.
export const hetHanLenh = (q, luc, may = null) => q.lam(`UPDATE kt.lenh SET trang_thai='huy', xong_luc=$1, loi=CASE trang_thai WHEN 'cho' THEN 'Quá 30 ngày máy chủ không bật nên lệnh hết hạn.'
  ELSE 'Máy chủ đã nhận lệnh nhưng quá 30 ngày không báo kết quả.' END WHERE trang_thai IN ('cho','da_gui') AND tao_luc < $2 AND ($3::text IS NULL OR may=$3)`, luc, luc - HAN_LENH, may);

export function taoDon(gio) {
  let truoc = 0;
  return async q => {
    const luc = gio();
    if (luc - truoc < 3600_000) return;
    truoc = luc;
    try {
      await hetHanLenh(q, luc);
      await q.lam('UPDATE kt.lenh SET kin=NULL WHERE kin IS NOT NULL AND xong_luc < $1', luc - HAN_MK);
      await q.lam('DELETE FROM kt.vao WHERE tao_luc < $1', luc - HAN_VAO);
      await q.lam('DELETE FROM kt.may WHERE cho AND noi_luc < $1', luc - HAN_XIN); // yêu cầu kết nối không ai duyệt
      await q.lam("DELETE FROM kt.dang_ky d WHERE luc < $1 OR xu_luc BETWEEN 1 AND $2 AND (trang_thai IN ('xong','tu_choi') OR EXISTS (SELECT 1 FROM kt.lenh l WHERE l.id=d.lenh AND l.trang_thai='xong'))", luc - HAN_DON, luc - HAN_LENH); // có tên và số điện thoại nên không giữ lâu
      // Đề còn máy chờ gửi hoặc chờ nhận thì giữ lại, dù đã lâu.
      await q.lam(`DELETE FROM kt.chuyen c WHERE tao_luc < $1 AND NOT EXISTS (SELECT 1 FROM kt.lenh l WHERE l.loai IN ('gui_de','nhan_de') AND l.y->>'chuyen'=c.id AND l.trang_thai IN ('cho','da_gui'))`, luc - HAN_CHUYEN);
    } catch (e) { truoc = 0; console.error('Chưa dọn được dữ liệu quá hạn:', e.message); }
  };
}
