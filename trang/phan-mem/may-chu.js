// Máy chủ thi, chạy trong một luồng riêng của trình duyệt.
'use strict';
importScripts('kho-tep.js' + self.location.search);

const bao = m => postMessage(m);
let kho = null, goi = null;

async function mo(wasm) {
  const dia = await moDiaIDB();
  kho = await taoKhoTep(dia, { baoLoi: e => bao({ loai: 'dia-loi', loi: String(e?.message || e) }) });
  if (!kho.fs) throw new Error('không mở được chỗ lưu dữ liệu');
  globalThis.fs = kho.fs;
  globalThis.path = { resolve: (...a) => a.join('/') };
  importScripts('wasm_exec.js' + self.location.search);
  Object.assign(globalThis.process, { cwd: () => '/', pid: 1 });

  const r = await fetch(wasm);
  if (!r.ok) throw new Error('không tải được phần mềm (' + r.status + ')');
  const tong = +r.headers.get('content-length') || 0;
  let nhan = 0, truoc = 0;
  const dem = new TransformStream({ transform(k, c) { nhan += k.length; if (nhan - truoc > 1e5) { truoc = nhan; bao({ loai: 'tai', nhan, tong }); } c.enqueue(k); } });
  const luong = r.body.pipeThrough(dem).pipeThrough(new DecompressionStream('gzip'));
  const go = new Go();
  go.env = { TMPDIR: '/tmp', HOME: '/' };
  go.exit = ma => bao({ loai: 'dung', ma });
  const tra = new Response(luong, { headers: { 'Content-Type': 'application/wasm' } });
  const m = WebAssembly.instantiateStreaming ? await WebAssembly.instantiateStreaming(tra, go.importObject) : await WebAssembly.instantiate(await tra.arrayBuffer(), go.importObject);
  bao({ loai: 'chay' });
  await new Promise((d, h) => {
    globalThis.khaothiBao = (loi, g) => { if (loi) h(new Error(loi)); else { goi = g; d(); } };
    go.run(m.instance).catch(h);
  });
  await kho.xa();
}

onmessage = async ({ data: y }) => {
  try {
    if (y.loai === 'mo') { await mo(y.wasm); bao({ loai: 'san-sang' }); }
    else if (y.loai === 'goi') goi(y.may, y.pt, y.duong, y.dau, y.than, (ma, dau, than) => postMessage({ loai: 'tra', id: y.id, k: { ma, dau, than } }, [than.buffer]));
    else if (y.loai === 'chup') { await kho.xa(); bao({ loai: 'tra', id: y.id, k: kho.chup() }); }
  } catch (e) { bao({ loai: 'hong', loi: String(e?.message || e) }); }
};
