# Đổi README.md thành HUONG-DAN.txt đọc được bằng Notepad.
import re, sys
s = open('README.md', encoding='utf-8').read()
ra, cot = [], []
for d in s.split('\n'):
    if re.match(r'^\|[\s:|-]+\|$', d):
        continue
    if d.startswith('|'):
        o = [c.strip() for c in d.strip('|').split('|')]
        if not cot:  # dòng đầu của bảng là tên cột
            cot = o
            continue
        d = '- ' + o[0] + '. ' + '; '.join((t + ': ' + c) if t else c for t, c in zip(cot[1:], o[1:]) if c)
    else:
        cot = []
    if d.startswith('#'):
        d = d.lstrip('# ').upper()
        if d.startswith('BIÊN DỊCH'):
            break
    d = re.sub(r'\[([^\]]+)\]\(([^)]+)\)', r'\1 (\2)', d)
    d = d.replace('**', '').replace('`', '')
    d = re.sub(r'(?<!\w)\*([^*]+)\*(?!\w)', r'“\1”', d)
    ra.append(d)
t = re.sub(r'\n{3,}', '\n\n', '\n'.join(ra)).strip() + '\n'
open(sys.argv[1], 'w', encoding='utf-8-sig', newline='\r\n').write(t)
