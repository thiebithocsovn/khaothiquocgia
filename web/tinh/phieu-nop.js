// Trang in biên bản làm bài của từng học sinh, và trạm in: nhận từng bài vừa nộp rồi gửi lệnh in lần lượt.
import { $, h, thay, api, gioPhut, lam } from './chung.js';
import { veBienBan } from './bien-ban-em.js';

const q = new URLSearchParams(location.search), cacCa = (q.get('ca') || '').split(','), duong = ca => `/api/ca/${encodeURIComponent(ca)}/phieu-nop`, T = duong(cacCa[0]);
const inNgay = () => new Promise(r => { const xong = () => { removeEventListener('afterprint', xong); clearTimeout(t); r(); }, t = setTimeout(xong, 120000); addEventListener('afterprint', xong); print(); });

async function inTay() { // ca=mã,mã: một đề nhiều lớp thì in các lớp liền nhau
  const ds = [], to = h('main.to-in');
  for (const ca of cacCa) ds.push({ ca, d: await api(duong(ca) + (q.get('tat_ca') ? '?tat_ca=1' : '?sbd=' + encodeURIComponent(q.get('sbd') || ''))) });
  const bai = ds.flatMap(x => x.d.bai), chu = bai.length === 1 ? `Biên bản làm bài của ${bai[0].ho_ten}` : `Biên bản làm bài, ${bai.length} em`, ten = h('h1', chu);
  const nut = h('button.nut.chinh', { disabled: true, onclick: ev => lam(ev.target, async () => { await inNgay(); for (const x of ds) if (x.d.bai.length) await api(duong(x.ca), { viec: 'da_in', sbd: x.d.bai.map(b => b.sbd) }); }) }, 'In');
  document.title = bai.length === 1 ? `Biên bản làm bài ${bai[0].sbd}` : chu;
  thay($('#goc'), h('header.dau', ten, h('div.day', nut)), to);
  if (!bai.length) return thay(to, h('p.bao', 'Chưa có em nào nộp bài.'));
  let xong = 0;
  for (const x of ds) { await veBienBan(to, x.d, x.d.bai, n => { ten.textContent = `Đang dàn trang ${xong + n}/${bai.length}`; }); xong += x.d.bai.length; }
  ten.textContent = chu; nut.disabled = false;
}

async function tram() {
  const to = h('main.to-in'), tt = h('p.tt-tram', { role: 'status' }), so = h('b', '0'), ds = h('ol.vua-in');
  let dung = false, dem = 0;
  const nut = h('button.nut', { onclick: () => { dung = !dung; nut.textContent = dung ? 'In tiếp' : 'Tạm dừng'; dat(dung ? 'Đang tạm dừng. Bài mới nộp vẫn được giữ lại, chờ in.' : 'Đang chờ bài nộp…'); } }, 'Tạm dừng');
  const dat = (s, loi) => { tt.textContent = s; tt.classList.toggle('loi', !!loi); };
  const ten = h('h1', 'Trạm in biên bản làm bài');
  thay($('#goc'), h('section.tram', h('div.to.xep', ten, tt, h('p.dem-lon', so, ' biên bản đã gửi lệnh in từ khi mở trạm'), h('div.hang', nut), h('p.mo.nho', 'Để cửa sổ này mở và ở phía trước trong suốt kỳ thi. Mở thêm trạm in ở máy khác cũng không in trùng.'), ds)), to);
  document.title = 'Trạm in biên bản làm bài';
  dat('Đang chờ bài nộp…');
  while (true) {
    let nghi = 2000;
    if (!dung) try {
      const d = await api(T, { viec: 'nhan' });
      ten.textContent = 'Trạm in, ' + d.ten;
      if (!d.tu_in) dat('Tự động in đang tắt. Bật ở bước Soạn đề, khung Biên bản làm bài.', true);
      else if (d.bai.length) {
        const b = d.bai[0];
        dat(`Đang in biên bản của ${b.ho_ten}, số báo danh ${b.sbd}` + (d.con ? `. Còn ${d.con} biên bản chờ.` : '.'));
        to.replaceChildren(); await veBienBan(to, d, [b]);
        await inNgay();
        so.textContent = ++dem;
        ds.prepend(h('li', `${gioPhut(Date.now())}  ${b.sbd}  ${b.ho_ten}`));
        while (ds.children.length > 12) ds.lastChild.remove();
        nghi = d.con ? 200 : 1000;
      } else dat(d.trang_thai === 'cho' ? 'Kỳ thi chưa bắt đầu. Trạm in tự chạy khi có bài nộp.' : 'Đang chờ bài nộp…');
    } catch (e) {
      if (e.ma === 401) return thay($('#goc'), h('main.giua', h('div.to.xep', h('h1', 'Trạm in cần đăng nhập'), h('p', 'Đăng nhập tài khoản giáo viên trong cửa sổ này, rồi mở lại trạm in từ bước Tổ chức thi hoặc chạy lại Tram-in.cmd.'), h('a.nut.chinh', { href: '/giao-vien' }, 'Đăng nhập'))));
      dat(e.message + ' Trạm in tự thử lại.', true); nghi = 4000;
    }
    await new Promise(r => setTimeout(r, nghi));
  }
}

try { await (q.get('tram') ? tram() : inTay()); }
catch (e) { thay($('#goc'), h('main.giua', h('div.to', h('p.bao.loi', e.message)))); }
