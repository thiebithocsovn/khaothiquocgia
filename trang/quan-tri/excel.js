// Ghi file Excel (.xlsx) ngay trên trình duyệt, không cần thư viện. File là một gói zip không nén chứa vài tệp XML.
const BANG_CRC = Uint32Array.from({ length: 256 }, (_, n) => { for (let i = 0; i < 8; i++) n = n & 1 ? 0xedb88320 ^ (n >>> 1) : n >>> 1; return n >>> 0; });
export const crc32 = b => { let c = ~0; for (const x of b) c = BANG_CRC[(c ^ x) & 255] ^ (c >>> 8); return ~c >>> 0; };
// eslint-disable-next-line no-control-regex
const thoat = s => String(s).replace(/[\u0000-\u0008\u000b\u000c\u000e-\u001f]/g, '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
const cotSo = i => { let s = ''; for (i++; i; i = Math.floor((i - 1) / 26)) s = String.fromCharCode(65 + (i - 1) % 26) + s; return s; };

function goi(tep) {
  const ma = new TextEncoder(), phan = [], muc = []; let vt = 0;
  for (const [ten, chu] of Object.entries(tep)) {
    const t = ma.encode(ten), b = ma.encode(chu), dau = new DataView(new ArrayBuffer(30)), cuoi = new DataView(new ArrayBuffer(46)), crc = crc32(b);
    dau.setUint32(0, 0x04034b50, true); cuoi.setUint32(0, 0x02014b50, true); cuoi.setUint16(4, 20, true);
    for (const [d, o] of [[dau, 4], [cuoi, 6]]) { d.setUint16(o, 20, true); d.setUint16(o + 2, 0x0800, true); d.setUint16(o + 8, 0x5c21, true); d.setUint32(o + 10, crc, true); d.setUint32(o + 14, b.length, true); d.setUint32(o + 18, b.length, true); d.setUint16(o + 22, t.length, true); }
    cuoi.setUint32(42, vt, true); phan.push(dau, t, b); muc.push(cuoi, t); vt += 30 + t.length + b.length;
  }
  const dai = muc.reduce((s, x) => s + x.byteLength, 0), het = new DataView(new ArrayBuffer(22)), n = Object.keys(tep).length;
  het.setUint32(0, 0x06054b50, true); het.setUint16(8, n, true); het.setUint16(10, n, true); het.setUint32(12, dai, true); het.setUint32(16, vt, true);
  return new Blob([...phan, ...muc, het], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' });
}

// trang: [{ ten, tieuDe: các dòng ghi chú ở trên, cot: [[tên cột, độ rộng]], dong: [[giá trị]], tong: dòng cộng }]. Số giữ là số để Excel cộng được.
export function taoExcel(trang) {
  const NS = 'http://schemas.openxmlformats.org/spreadsheetml/2006/main', R = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships', DAU = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>';
  const o = (v, i, d, kieu) => v === '' || v == null ? '' : typeof v === 'number' ? `<c r="${cotSo(i)}${d}" s="${kieu}"><v>${v}</v></c>` : `<c r="${cotSo(i)}${d}" s="${kieu}" t="inlineStr"><is><t xml:space="preserve">${thoat(v)}</t></is></c>`;
  const to = t => {
    let d = 0; const dong = [], them = (ds, kieu) => { d++; dong.push(`<row r="${d}">${ds.map((v, i) => o(v, i, d, kieu)).join('')}</row>`); };
    t.tieuDe.forEach((x, i) => them([x], i ? 0 : 2)); them(t.cot.map(c => c[0]), 1); const dau = d; for (const x of t.dong) them(x, 0); if (t.tong) them(t.tong, 1);
    return `${DAU}<worksheet xmlns="${NS}"><sheetViews><sheetView workbookViewId="0"><pane ySplit="${dau}" topLeftCell="A${dau + 1}" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols>${t.cot.map((c, i) => `<col min="${i + 1}" max="${i + 1}" width="${c[1]}" customWidth="1"/>`).join('')}</cols><sheetData>${dong.join('')}</sheetData>${t.dong.length ? `<autoFilter ref="A${dau}:${cotSo(t.cot.length - 1)}${dau + t.dong.length}"/>` : ''}</worksheet>`;
  };
  return goi({
    '[Content_Types].xml': `${DAU}<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>${trang.map((_, i) => `<Override PartName="/xl/worksheets/sheet${i + 1}.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`).join('')}</Types>`,
    '_rels/.rels': `${DAU}<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="${R}/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
    'xl/workbook.xml': `${DAU}<workbook xmlns="${NS}" xmlns:r="${R}"><sheets>${trang.map((t, i) => `<sheet name="${thoat(t.ten)}" sheetId="${i + 1}" r:id="rId${i + 1}"/>`).join('')}</sheets></workbook>`,
    'xl/_rels/workbook.xml.rels': `${DAU}<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">${trang.map((_, i) => `<Relationship Id="rId${i + 1}" Type="${R}/worksheet" Target="worksheets/sheet${i + 1}.xml"/>`).join('')}<Relationship Id="rId${trang.length + 1}" Type="${R}/styles" Target="styles.xml"/></Relationships>`,
    'xl/styles.xml': `${DAU}<styleSheet xmlns="${NS}"><fonts count="3"><font><sz val="11"/><name val="Arial"/></font><font><b/><sz val="11"/><name val="Arial"/></font><font><b/><sz val="14"/><name val="Arial"/></font></fonts><fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FFE3F1EC"/><bgColor indexed="64"/></patternFill></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="3"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/><xf numFmtId="0" fontId="2" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`,
    ...Object.fromEntries(trang.map((t, i) => [`xl/worksheets/sheet${i + 1}.xml`, to(t)])),
  });
}
