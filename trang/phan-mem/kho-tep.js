// Hệ tệp cho máy chủ chạy trong trình duyệt.
//
// Tệp nằm trong bộ nhớ; mỗi lần máy chủ yêu cầu ghi chắc (fsync) thì mọi phần đã đổi được chép vào
// IndexedDB trong MỘT giao dịch rồi mới trả lời. Nhờ vậy câu đã báo “Đã lưu” vẫn còn khi đóng trình duyệt,
// và bản nằm trên đĩa luôn là trạng thái trọn vẹn của mọi tệp tại một thời điểm.
(goc => {
  'use strict';
  const KHUC = 65536;
  const loi = (ma, d) => Object.assign(new Error(ma + ' ' + (d ?? '')), { code: ma });
  const O = { O_RDONLY: 0, O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 };
  // Khóa và bộ nhớ chung của SQLite chỉ có nghĩa trong một lần chạy, không được giữ sang lần sau.
  const tamThoi = d => d.startsWith('/tmp') || d.endsWith('.lock') || d.endsWith('-shm');
  const gon = d => { const r = []; for (const x of String(d).split('/')) { if (!x || x === '.') continue; if (x === '..') r.pop(); else r.push(x); } return '/' + r.join('/'); };
  const cha = d => d.slice(0, d.lastIndexOf('/')) || '/';

  // dia: { nap() → [{duong, so, dai, muc, luc, khuc: Map}], ghi({tep, boTep, khuc, boKhuc}) → Promise }
  goc.taoKhoTep = async (dia, { cho = 300, baoLoi = () => {} } = {}) => {
    const cay = new Map(), mo = new Map();
    let soMoi = 1, fdMoi = 10;
    let doi = { tep: new Set(), khuc: new Map(), bo: new Map() }; // bo: số tệp → bỏ các khúc từ số này
    const nut = (thuMuc, so = soMoi++) => ({ so, thuMuc, b: new Uint8Array(0), dai: 0, luc: Date.now(), giu: true });

    cay.set('/', nut(true)); cay.set('/tmp', nut(true));
    for (const t of await dia.nap()) {
      const n = nut(t.muc, t.so);
      n.dai = t.dai; n.luc = t.luc; n.b = new Uint8Array(t.dai);
      for (const [i, k] of t.khuc) if (i * KHUC < t.dai) n.b.set(k.subarray(0, Math.min(k.length, t.dai - i * KHUC)), i * KHUC);
      cay.set(t.duong, n); soMoi = Math.max(soMoi, t.so + 1);
    }

    // ---- Ghi xuống đĩa ----
    let dang = null, keTiep = null, hen = null;
    const coDoi = () => doi.tep.size || doi.khuc.size || doi.bo.size;
    const chay = () => (dang = ghiMotLan().finally(() => { dang = null; }));
    async function ghiMotLan() {
      if (!coDoi()) return;
      const d = doi; doi = { tep: new Set(), khuc: new Map(), bo: new Map() };
      const y = { tep: [], boTep: [], khuc: [], boKhuc: [...d.bo] };
      for (const p of d.tep) { const n = cay.get(p); if (n) y.tep.push({ duong: p, so: n.so, dai: n.dai, muc: n.thuMuc, luc: n.luc }); else y.boTep.push(p); }
      for (const [n, ds] of d.khuc) if (n.giu) for (const i of ds) if (i * KHUC < n.dai) y.khuc.push([n.so, i, n.b.slice(i * KHUC, Math.min(n.dai, (i + 1) * KHUC))]);
      try { await dia.ghi(y); } catch (e) { // chưa ghi được thì vẫn còn nợ
        for (const p of d.tep) doi.tep.add(p);
        for (const [n, ds] of d.khuc) { const s = doi.khuc.get(n) || new Set(); ds.forEach(i => s.add(i)); doi.khuc.set(n, s); }
        for (const [so, tu] of d.bo) doi.bo.set(so, Math.min(tu, doi.bo.get(so) ?? tu));
        baoLoi(e); throw loi('EIO', e.message);
      }
    }
    function xa() { // yêu cầu đến giữa lúc đang ghi thì chờ lượt sau, vì lượt này đã chụp dữ liệu trước đó
      clearTimeout(hen); hen = null;
      if (!dang) return chay();
      return keTiep ??= dang.catch(() => {}).then(() => { keTiep = null; return chay(); });
    }
    const henXa = () => { hen ??= setTimeout(() => { hen = null; xa().catch(() => {}); }, cho); };
    const danhTep = (p, n) => { if (n.giu && !tamThoi(p)) { doi.tep.add(p); henXa(); } };
    const danhKhuc = (p, n, tu, den) => {
      if (!n.giu || tamThoi(p) || den <= tu) return;
      let s = doi.khuc.get(n); if (!s) doi.khuc.set(n, s = new Set());
      for (let i = Math.floor(tu / KHUC); i * KHUC < den; i++) s.add(i);
    };
    const boKhuc = (p, n, tu) => { if (!tamThoi(p)) doi.bo.set(n.so, Math.min(tu, doi.bo.get(n.so) ?? tu)); };

    // ---- Thao tác ----
    const tim = p => { const n = cay.get(gon(p)); if (!n) throw loi('ENOENT', p); return n; };
    const timFd = fd => { const f = mo.get(fd); if (!f) throw loi('EBADF', fd); return f; };
    const nhaCo = p => { const c = cay.get(cha(p)); if (!c) throw loi('ENOENT', p); if (!c.thuMuc) throw loi('ENOTDIR', p); };
    const con = p => { const t = p === '/' ? '/' : p + '/', r = []; for (const k of cay.keys()) if (k !== '/' && k.startsWith(t) && !k.slice(t.length).includes('/')) r.push(k.slice(t.length)); return r; };
    const boNut = (p, n) => { cay.delete(p); if (!tamThoi(p)) { doi.tep.add(p); if (!n.thuMuc) boKhuc(p, n, 0); henXa(); } n.giu = false; };
    const catDai = (p, n, dai) => {
      if (dai < n.dai) { n.b.fill(0, dai, n.dai); boKhuc(p, n, Math.ceil(dai / KHUC)); if (dai % KHUC) danhKhuc(p, n, dai - 1, dai); }
      else if (dai > n.dai) { noi(n, dai); danhKhuc(p, n, n.dai, dai); }
      n.dai = dai; n.luc = Date.now(); danhTep(p, n);
    };
    const noi = (n, can) => { if (n.b.length < can) { const m = new Uint8Array(Math.max(can, Math.min(n.b.length * 2, n.b.length + (32 << 20)), 4096)); m.set(n.b.subarray(0, n.dai)); n.b = m; } };
    const xem = n => ({ dev: 1, ino: n.so, mode: n.thuMuc ? 0o40700 : 0o100600, nlink: 1, uid: 0, gid: 0, rdev: 0, size: n.dai, blksize: 4096, blocks: Math.ceil(n.dai / 512), atimeMs: n.luc, mtimeMs: n.luc, ctimeMs: n.luc, isDirectory: () => n.thuMuc });

    const viec = {
      open(p, co) {
        p = gon(p); let n = cay.get(p);
        if (n && co & O.O_CREAT && co & O.O_EXCL) throw loi('EEXIST', p);
        if (!n) { if (!(co & O.O_CREAT)) throw loi('ENOENT', p); nhaCo(p); cay.set(p, n = nut(false)); danhTep(p, n); }
        if (n.thuMuc && co & 3) throw loi('EISDIR', p);
        if (!n.thuMuc && co & O.O_DIRECTORY) throw loi('ENOTDIR', p);
        const f = { n, p, vt: 0, noi: !!(co & O.O_APPEND) };
        if (co & O.O_TRUNC && n.dai) catDai(p, n, 0);
        mo.set(fdMoi, f); return fdMoi++;
      },
      close(fd) { timFd(fd); mo.delete(fd); },
      read(fd, dich, o, dai, vt) {
        const f = timFd(fd), tu = vt ?? f.vt, k = Math.max(0, Math.min(dai, f.n.dai - tu));
        if (k) dich.set(f.n.b.subarray(tu, tu + k), o);
        if (vt == null) f.vt += k;
        return k;
      },
      write(fd, nguon, o, dai, vt) {
        if (fd === 1 || fd === 2) { console.log(new TextDecoder().decode(nguon.subarray(o, o + dai)).trimEnd()); return dai; }
        const f = timFd(fd), n = f.n, tu = vt ?? (f.noi ? n.dai : f.vt), den = tu + dai;
        noi(n, den); n.b.set(nguon.subarray(o, o + dai), tu);
        danhKhuc(f.p, n, Math.min(tu, n.dai), den);
        if (den > n.dai) n.dai = den;
        n.luc = Date.now(); danhTep(f.p, n);
        if (vt == null) f.vt = den;
        return dai;
      },
      stat: p => xem(tim(p)), lstat: p => xem(tim(p)), fstat: fd => fd < 3 ? xem(nut(false, 0)) : xem(timFd(fd).n),
      mkdir(p) { p = gon(p); if (cay.has(p)) throw loi('EEXIST', p); nhaCo(p); const n = nut(true); cay.set(p, n); danhTep(p, n); },
      readdir(p) { if (!tim(p).thuMuc) throw loi('ENOTDIR', p); return con(gon(p)); },
      unlink(p) { const n = tim(p); if (n.thuMuc) throw loi('EISDIR', p); boNut(gon(p), n); },
      rmdir(p) { const n = tim(p); if (!n.thuMuc) throw loi('ENOTDIR', p); if (con(gon(p)).length) throw loi('ENOTEMPTY', p); boNut(gon(p), n); },
      rename(a, b) {
        a = gon(a); b = gon(b); const n = tim(a); nhaCo(b); if (a === b) return;
        const cu = cay.get(b);
        if (cu && cu.thuMuc !== n.thuMuc) throw loi(cu.thuMuc ? 'EISDIR' : 'ENOTDIR', b);
        if (cu?.thuMuc && con(b).length) throw loi('ENOTEMPTY', b);
        if (cu) boNut(b, cu);
        for (const [k, x] of [...cay]) if (k === a || k.startsWith(a + '/')) {
          const m = b + k.slice(a.length);
          cay.delete(k); cay.set(m, x);
          if (!tamThoi(k)) doi.tep.add(k);
          if (tamThoi(k) && !tamThoi(m)) danhKhuc(m, x, 0, x.dai);
          danhTep(m, x);
        }
        for (const f of mo.values()) if (f.p === a) f.p = b;
      },
      truncate: (p, dai) => catDai(gon(p), tim(p), dai || 0),
      ftruncate(fd, dai) { const f = timFd(fd); catDai(f.p, f.n, dai || 0); },
      utimes(p, _, m) { tim(p).luc = m * 1000; },
      chmod() {}, fchmod() {}, chown() {}, fchown() {}, lchown() {},
      readlink(p) { tim(p); throw loi('EINVAL', p); }, link(p) { throw loi('EPERM', p); }, symlink(p) { throw loi('EPERM', p); },
    };
    const fs = { constants: O, writeSync: (fd, b) => viec.write(fd, b, 0, b.length, null) };
    for (const [ten, f] of Object.entries(viec)) fs[ten] = (...a) => {
      const tra = a.pop(); let k;
      try { k = f(...a); } catch (e) { if (!e.code) console.error(e); return tra(e.code ? e : loi('EIO', e.message)); }
      tra(null, k);
    };
    fs.fsync = (fd, tra) => { const f = mo.get(fd); if (!f) return tra(loi('EBADF', fd)); if (tamThoi(f.p)) return tra(null); xa().then(() => tra(null), e => tra(e)); };

    return {
      fs, xa,
      chup: () => [...cay].filter(([p]) => p !== '/' && !tamThoi(p)).map(([duong, n]) => ({ duong, muc: n.thuMuc, b: n.b.slice(0, n.dai) })),
    };
  };

  // ---- IndexedDB ----
  goc.TEN_KHO = 'khaothi-web';
  const yeuCau = r => new Promise((d, h) => { r.onsuccess = () => d(r.result); r.onerror = () => h(r.error); });
  goc.moDiaIDB = async (ten = goc.TEN_KHO) => {
    const r = indexedDB.open(ten, 1);
    r.onupgradeneeded = () => { r.result.createObjectStore('tep', { keyPath: 'duong' }); r.result.createObjectStore('khuc'); };
    const db = await yeuCau(r);
    return {
      dong: () => db.close(),
      async nap() {
        const g = db.transaction(['tep', 'khuc']), tep = await yeuCau(g.objectStore('tep').getAll());
        const theo = new Map(tep.map(t => { t.khuc = new Map(); return [t.so, t]; }));
        await new Promise((d, h) => {
          const c = g.objectStore('khuc').openCursor();
          c.onsuccess = () => { const x = c.result; if (!x) return d(); theo.get(x.key[0])?.khuc.set(x.key[1], x.value); x.continue(); };
          c.onerror = () => h(c.error);
        });
        return tep;
      },
      ghi: y => new Promise((d, h) => {
        const g = db.transaction(['tep', 'khuc'], 'readwrite', { durability: 'strict' }), t = g.objectStore('tep'), k = g.objectStore('khuc');
        g.oncomplete = () => d(); g.onabort = g.onerror = () => h(g.error || new Error('không ghi được'));
        for (const [so, tu] of y.boKhuc) k.delete(IDBKeyRange.bound([so, tu], [so, Infinity]));
        for (const p of y.boTep) t.delete(p);
        for (const x of y.tep) t.put(x);
        for (const [so, i, b] of y.khuc) k.put(b, [so, i]);
      }),
    };
  };
})(globalThis);
