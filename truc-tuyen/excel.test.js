// File Excel ghi trên trình duyệt phải là gói zip đúng và giữ số là số.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import zlib from 'node:zlib';
import { taoExcel } from '../trang/quan-tri/excel.js';

test('file Excel: gói zip đúng, số là số, chữ lạ không làm hỏng file', async () => {
  const b = Buffer.from(await taoExcel([{ ten: 'Theo trường', tieuDe: ['Thống kê'], cot: [['Trường', 30], ['Số', 8]], dong: [['Trường <A> & "B"\u0001', 12], ['=1+1', 0]], tong: ['Cộng', 12] }]).arrayBuffer());
  const dau = b.lastIndexOf(Buffer.from('504b0506', 'hex')), n = b.readUInt16LE(dau + 10), tep = {};
  for (let i = 0, p = b.readUInt32LE(dau + 16); i < n; i++) {
    const ten = b.toString('utf8', p + 46, p + 46 + b.readUInt16LE(p + 28)), o = b.readUInt32LE(p + 42), dai = b.readUInt32LE(p + 20), tu = o + 30 + b.readUInt16LE(o + 26);
    tep[ten] = b.subarray(tu, tu + dai); assert.equal(zlib.crc32(tep[ten]), b.readUInt32LE(p + 16), ten); assert.equal(b.readUInt32LE(o + 14), b.readUInt32LE(p + 16));
    p += 46 + b.readUInt16LE(p + 28);
  }
  const s = tep['xl/worksheets/sheet1.xml'].toString();
  assert.match(s, /Trường &lt;A&gt; &amp; &quot;B&quot;</); assert.match(s, /<c r="B3" s="0"><v>12<\/v>/); assert.match(s, /t="inlineStr"><is><t xml:space="preserve">=1\+1</, 'không thành công thức');
});

test('danh sách tỉnh ở máy chủ và ở trang quản trị là một', async () => {
  const { TINH } = await import('./dang-ky.js'), { readFile } = await import('node:fs/promises');
  const trang = /const TINH = (\[.*?\]);/s.exec(await readFile(new URL('../trang/quan-tri/quan-tri.js', import.meta.url), 'utf8'))[1];
  assert.deepEqual(TINH, JSON.parse(trang.replaceAll("'", '"')));
});
