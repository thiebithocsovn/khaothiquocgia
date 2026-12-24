// Các trang nạp thẳng mô-đun, không qua bước đóng gói: thiếu một tên xuất ra là cả trang trắng. Soát mọi lệnh import ở đây.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

const goc = path.resolve(import.meta.dirname, '..');
const tep = ['web/tinh', 'trang/quan-tri', 'trang/giao-vien', 'trang/hoc-sinh'].flatMap(d => fs.readdirSync(path.join(goc, d)).filter(f => f.endsWith('.js')).map(f => path.join(goc, d, f)));
// Trên trang web, thư mục trang/ và web/ được ghép lại: ../tinh/x.js là web/tinh/x.js.
const den = (f, m) => m.startsWith('../tinh/') ? path.join(goc, 'web/tinh', m.slice(8)) : m.startsWith('/tinh/') ? path.join(goc, 'web/tinh', m.slice(6)) : path.resolve(path.dirname(f), m);

test('mọi tên được import đều có thật', () => {
  let dem = 0;
  for (const f of tep) {
    const s = fs.readFileSync(f, 'utf8');
    for (const [, ten, m] of s.matchAll(/^import\s*\{([^}]*)\}\s*from\s*'([^']+)'/gm)) {
      const g = den(f, m);
      assert.ok(fs.existsSync(g), `${path.relative(goc, f)}: không có tệp ${m}`);
      const t = fs.readFileSync(g, 'utf8');
      for (const x of ten.split(',').map(x => x.trim().split(/\s+as\s+/)[0]).filter(Boolean)) {
        dem++;
        assert.ok(new RegExp(`^export (?:async )?(?:const|let|function\\*?|class) ${x.replace('$', '\\$')}(?![\\w$])`, 'm').test(t) || new RegExp(`^export \\{[^}]*\\b${x.replace('$', '\\$')}\\b[^}]*\\}`, 'm').test(t), `${path.relative(goc, f)}: ${m} không xuất ra ${x}`);
      }
    }
  }
  assert.ok(dem > 100);
});
