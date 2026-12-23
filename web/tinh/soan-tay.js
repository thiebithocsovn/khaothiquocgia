// Phần riêng của câu tự luận và thực hành trong hộp soạn: các ý, cách nhận bài, tiêu chí chấm.
import { h, thay, diem, chuY, LOAI_TEP } from './chung.js';
import { hinh } from './cong.js';

const CACH_NOP = [['tep', 'Nộp tệp hoặc liên kết'], ['lien_ket', 'Chỉ nộp liên kết (URL)'], ['truc_tiep', 'Giáo viên chấm trực tiếp tại lớp']];
const THEM_NHANH = ['Gõ đúng nội dung yêu cầu', 'Có chữ in đậm', 'Căn giữa tiêu đề', 'Có chữ in nghiêng', 'Có chữ gạch chân', 'Đổi màu chữ', 'Chèn được hình ảnh', 'Chèn được bảng', 'Lưu tệp đúng tên'];
const Y_NHIEU = 10, TC_NHIEU = 20;

/**
 * Vẽ phần riêng vào rieng. moi: đang thêm câu mới. oDiem: ô điểm của câu, tự tính khi có tiêu chí.
 * Trả về hàm đọc dữ liệu; hàm ném lỗi khi còn chỗ chưa điền.
 */
export function phanTay({ loai, c, moi, rieng, doi, oSoan, oDiem }) {
  const TH = loai === 'TH', ten = 'nop' + Math.random();
  const dapAn = h('textarea', { rows: 3, maxlength: 4000, value: c.dap_an || '', placeholder: 'Ví dụ: Không chia sẻ mật khẩu cho người khác; đặt mật khẩu dài, khó đoán…', oninput: doi });
  const nut = (chu, viec, lop = '.gon') => h('button.nut' + lop, { type: 'button', onclick: () => { doi(); viec(); } }, chu);
  const bo = (nhan, viec) => h('button.bo-dong', { type: 'button', title: nhan, 'aria-label': nhan, onclick: () => { doi(); viec(); } }, hinh('xoa'));

  // ---- Các ý a, b, c ----
  const dsY = (c.y || []).map(y => oSoan({ ...y, nhan: 'Nội dung ý', doi }));
  const khungY = h('div.ds-dong'), nutY = h('div');
  function veY() {
    thay(khungY, dsY.map((o, i) => h('div.dong-soan', h('b.chu-y', chuY(i)), o, bo(`Bỏ ý ${chuY(i)}`, () => {
      dsY.splice(i, 1);
      for (const t of dsTC) t.y = t.y === i + 1 ? 0 : t.y > i + 1 ? t.y - 1 : t.y; // tiêu chí của ý bị bỏ thành tiêu chí chung
      veY(); veTC();
    }))));
    thay(nutY, dsY.length < Y_NHIEU && nut(`+ Thêm ý ${chuY(dsY.length)}`, () => { dsY.push(oSoan({ nhan: 'Nội dung ý', doi })); veY(); veTC(); dsY.at(-1).nham(); }));
  }

  // ---- Cách nhận bài ----
  const loaiTep = h('select', { onchange: doi }, h('option', { value: '' }, 'Mọi loại tệp'), Object.entries(LOAI_TEP).map(([k, [t]]) => h('option', { value: k }, t)));
  loaiTep.value = c.loai_tep || (moi ? 'word' : '');
  const phuNop = h('div.phu-nop');
  const rNop = CACH_NOP.map(([v, t]) => ({ v, e: h('input', { type: 'radio', name: ten, value: v, checked: (c.nop || 'tep') === v, onchange: () => { doi(); veNop(); } }), t }));
  const nop = () => rNop.find(x => x.e.checked).v;
  const oLoai = h('label.hang', 'Loại tệp học sinh nộp', loaiTep, h('small.mo', 'Nhiều nhất 5 tệp, mỗi tệp tới 1 GB. Có thể nộp liên kết thay tệp.'));
  function veNop() {
    const v = nop();
    thay(phuNop, v === 'tep' ? oLoai : h('p.mo.nho', v === 'lien_ket' ? 'Học sinh dán địa chỉ trang web, Google Drive, Padlet, Scratch… Máy giáo viên cần có Internet để mở.' : 'Học sinh không nộp gì. Đến từng máy xem rồi tích tiêu chí ở bước Kết quả, chấm được ngay khi các em đang làm bài.'));
  }

  // ---- Tiêu chí ----
  // Câu tự luận luôn chấm theo từng ý. Câu cũ chỉ có một ô hướng dẫn: máy chủ tách sẵn được thì dùng, không thì mở ra hai ý; tổng điểm giữ nguyên.
  const chiaY = d => { const a = Math.round(d * 2) / 4; return d % .25 ? [] : d < .5 ? [{ ten: 'Ý 1: ', diem: d }] : [{ ten: 'Ý 1: ', diem: a }, { ten: 'Ý 2: ', diem: d - a }]; };
  const dsTC = (c.tieu_chi || (TH ? [] : c.tach || chiaY(moi ? 1 : c.diem || 1))).map(t => ({ y: t.y || 0, ten: t.ten, diem: t.diem || '' }));
  const khungTC = h('div.ds-tc'), tong = h('span.mo', { role: 'status' });
  const cong = () => dsTC.reduce((s, t) => s + (+t.diem || 0), 0);
  function veTong() {
    const co = dsTC.length > 0;
    oDiem.readOnly = co;
    oDiem.title = co ? 'Bằng tổng điểm các tiêu chí' : '';
    if (co) oDiem.value = cong();
    tong.textContent = co ? `Tổng ${diem(cong())} điểm` : '';
  }
  function veTC(nham) {
    thay(khungTC, dsTC.map((t, i) => {
      const o = h('input.ten-tc', { value: t.ten, maxlength: 300, placeholder: TH ? 'Ví dụ: Chèn được hình ảnh' : 'Ví dụ: Nêu được hai cách giữ mật khẩu', 'aria-label': `${TH ? 'Tiêu chí' : 'Ý chấm'} ${i + 1}`, oninput: ev => { t.ten = ev.target.value; doi(); }, onkeydown: ev => { if (ev.key === 'Enter') { ev.preventDefault(); doi(); themTC('', i + 1); } } });
      if (i === nham) requestAnimationFrame(() => { o.focus(); o.setSelectionRange(o.value.length, o.value.length); });
      return h('div.dong-tc', h('span.stt', i + 1),
        dsY.length > 0 && h('select', { 'aria-label': `Tiêu chí ${i + 1} thuộc ý`, onchange: ev => { t.y = +ev.target.value; doi(); } }, h('option', { value: 0 }, 'Chung'), dsY.map((_, k) => h('option', { value: k + 1, selected: t.y === k + 1 }, chuY(k)))),
        o, h('input.diem-tc', { type: 'number', min: .25, max: 100, step: .25, value: t.diem, required: true, 'aria-label': `Điểm tiêu chí ${i + 1}`, oninput: ev => { t.diem = ev.target.value; veTong(); doi(); } }), h('span.mo', 'đ'),
        bo(`Bỏ tiêu chí ${i + 1}`, () => { dsTC.splice(i, 1); danhSo(); veTC(); }));
    }));
    for (const n of nhanh) n.disabled = dsTC.some(t => t.ten === n.dataset.ten);
    veTong();
  }
  // “Ý 1:”, “Ý 2:” do trang tự ghi thì đánh số lại khi thêm, bớt dòng.
  const danhSo = () => { if (!TH) dsTC.forEach((t, i) => { t.ten = t.ten.replace(/^Ý \d+(?=:)/, 'Ý ' + (i + 1)); }); };
  function themTC(ten, cho = dsTC.length) {
    if (dsTC.length >= TC_NHIEU) return;
    dsTC.splice(cho, 0, { y: dsTC[cho - 1]?.y || 0, ten: ten || (TH ? '' : `Ý ${cho + 1}: `), diem: .5 });
    danhSo(); veTC(ten ? -1 : cho);
  }
  const nhanh = TH ? THEM_NHANH.map(t => { const n = nut('+ ' + t, () => themTC(t), '.the-nhanh'); n.dataset.ten = t; return n; }) : [];

  const khungDA = h('label.o', 'Gợi ý đáp án (chỉ giáo viên thấy khi chấm)', dapAn);
  thay(rieng,
    !TH && khungDA,
    TH && h('section.khung-y', h('h3', 'Các ý thực hành (a, b, c…)'), khungY, nutY, h('p.mo.nho', 'Thêm ý nếu câu có nhiều nhiệm vụ. Câu một nhiệm vụ thì chỉ cần phần nội dung.')),
    TH && h('fieldset.khung-nop', h('legend', 'Cách nhận bài'), h('div.chon-nop', rNop.map(x => h('label', x.e, x.t))), phuNop),
    h('section', h('div.dau-khung', h('h3', TH ? 'Tiêu chí chấm (tích khi chấm, điểm tự cộng)' : 'Các ý chấm (tích khi chấm, điểm tự cộng)'), h('span.hang', tong, nut(TH ? '+ Thêm tiêu chí' : '+ Thêm ý', () => themTC('')))),
      TH && h('div.them-nhanh', h('span', 'Thêm nhanh:'), nhanh), khungTC,
      h('p.mo.nho', TH ? 'Học sinh không thấy phần này. Mỗi tiêu chí từ 0,25 điểm, theo bước 0,25. Không đặt tiêu chí thì giáo viên cho điểm cả câu.' : 'Học sinh không thấy phần này. Mỗi ý từ 0,25 điểm, theo bước 0,25. Điểm của câu bằng tổng các ý. Bấm Enter để thêm ý tiếp theo.')),
    TH && khungDA);
  if (TH) { veY(); veNop(); }
  veTC();

  return () => {
    const y = dsY.map(o => o.trong() ? null : o.doc());
    if (y.includes(null)) throw new Error(`Ý ${chuY(y.indexOf(null))} chưa có nội dung. Điền vào hoặc bỏ ý đó.`);
    const i = dsTC.findIndex(t => !t.ten.trim());
    if (i >= 0) throw new Error(`${TH ? 'Tiêu chí' : 'Ý chấm'} ${i + 1} chưa có nội dung. Điền vào hoặc bỏ dòng đó.`);
    return { dap_an: dapAn.value, tieu_chi: dsTC.map(t => ({ y: t.y, ten: t.ten, diem: +t.diem })), ...(TH && { y, nop: nop(), loai_tep: nop() === 'tep' ? loaiTep.value : '' }) };
  };
}
