// Giữ bài làm tại máy và gửi dần về máy chủ. Không đụng tới giao diện, để kiểm thử
// được bằng node. Mỗi lần sửa một câu mang số thứ tự tăng dần; máy chủ chỉ nhận số
// lớn hơn, nên gửi lại bao nhiêu lần cũng an toàn.

export const CHO_GUI = 5000;
export const CHO_THU_LAI = 5000;

// Những lỗi mà gửi lại cũng vô ích: bài đã sang máy khác, đã nộp, hoặc dữ liệu sai.
const DUNG_HAN = new Set(['phien_cu', 'da_nop', 'bai_gui_sai', 'ca_dong']);

export class DongBo {
  // gui(cau, nop) trả về {gio, nopLuc}; ném {ma} khi lỗi. bao(trangThai) để vẽ lại.
  constructor({ kho, khoaKho, gui, bao = () => {} }) {
    Object.assign(this, { kho, khoaKho, gui, bao });
    this.phien = 0;
    this.bai = {}; //   câu -> {t, v}
    this.daLuu = {}; // câu -> số thứ tự máy chủ đã xác nhận
    this.muonNop = false;
    this.trangThai = { loai: 'moi' };
  }

  // Sau khi đăng nhập: ghép bài trên máy chủ với phần chưa gửi còn trong máy này.
  // Chỉ ghép khi lần đăng nhập liền trước cũng ở máy này; nếu ở giữa em đã làm ở
  // máy khác thì bản trong máy này đã cũ.
  batDau(phien, traLoi) {
    const cu = this.#doc();
    const dungDuoc = cu && (cu.phien === phien - 1 || cu.phien === phien);
    this.phien = phien;
    this.bai = {};
    this.daLuu = {};
    for (const { c, t, v } of traLoi) {
      this.bai[c] = { t, v };
      this.daLuu[c] = t;
    }
    if (dungDuoc) {
      for (const [c, b] of Object.entries(cu.bai)) if (b.t > (this.bai[c]?.t ?? 0)) this.bai[c] = b;
    }
    this.#ghi();
    if (this.#chuaGui().length) this.#hen(0);
  }

  // Sau khi tải lại trang: dùng tiếp bản trong máy.
  tiepTuc(phien) {
    const cu = this.#doc();
    if (cu?.phien !== phien) return false;
    Object.assign(this, { phien, bai: cu.bai, daLuu: cu.daLuu });
    if (this.#chuaGui().length) this.#hen(0);
    return true;
  }

  giaTri(cau) {
    return this.bai[cau]?.v ?? '';
  }

  dat(cau, v) {
    if (this.giaTri(cau) === v || this.dung) return;
    this.bai[cau] = { t: (this.bai[cau]?.t ?? 0) + 1, v };
    this.#ghi();
    if (this.trangThai.loai !== 'loi') this.#doi({ loai: 'cho' });
    this.#hen(CHO_GUI);
  }

  nop() {
    this.muonNop = true;
    this.#hen(0);
  }

  ngung() {
    this.dung = true;
    clearTimeout(this.dongHo);
  }

  xoa() {
    this.ngung();
    this.kho.removeItem(this.khoaKho);
  }

  #chuaGui() {
    return Object.entries(this.bai)
      .filter(([c, b]) => b.t > (this.daLuu[c] ?? 0))
      .map(([c, b]) => ({ c: Number(c), t: b.t, v: b.v }));
  }

  #hen(sau) {
    if (this.dung || this.dangGui) return;
    const luc = Date.now() + sau;
    if (this.dongHo && this.lucGui <= luc) return;
    clearTimeout(this.dongHo);
    this.lucGui = luc;
    this.dongHo = setTimeout(() => this.#guiDi(), sau);
  }

  async #guiDi() {
    this.dongHo = undefined;
    const cau = this.#chuaGui();
    const nop = this.muonNop;
    if (!cau.length && !nop) return;
    this.dangGui = true;
    let sau = CHO_GUI;
    try {
      const r = await this.gui(cau, nop);
      for (const { c, t } of cau) this.daLuu[c] = t;
      this.#ghi();
      if (nop) {
        this.ngung();
        this.#doi({ loai: 'da_nop', luc: r.nopLuc, muon: r.muon });
      } else {
        this.#doi(this.#chuaGui().length ? { loai: 'cho' } : { loai: 'da_luu', luc: r.gio });
      }
    } catch (e) {
      if (DUNG_HAN.has(e?.ma)) {
        this.ngung();
        this.#doi({ loai: e.ma, chu: e.chu });
      } else {
        sau = CHO_THU_LAI;
        this.#doi({ loai: 'loi' });
      }
    }
    this.dangGui = false;
    if (this.muonNop && !nop) sau = 0; // bấm nộp trong lúc đang gửi dở
    if (this.muonNop || this.#chuaGui().length) this.#hen(sau);
  }

  #doi(t) {
    this.trangThai = t;
    this.bao(t);
  }

  #doc() {
    try {
      return JSON.parse(this.kho.getItem(this.khoaKho));
    } catch {
      return null;
    }
  }

  #ghi() {
    try {
      this.kho.setItem(this.khoaKho, JSON.stringify({ phien: this.phien, bai: this.bai, daLuu: this.daLuu }));
    } catch {
      // Bộ nhớ trình duyệt đầy hoặc bị khóa: bài vẫn còn trong trang và vẫn được gửi đi.
    }
  }
}
