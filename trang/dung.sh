#!/bin/sh
# Dựng trang GitHub vào thư mục đích (mặc định: _trang). Dùng cả ở máy và trên GitHub.
set -eu
cd "$(dirname "$0")/.."
dich="${1:-_trang}"; ban="${2:-$(date +%s)}"
rm -rf "$dich"; mkdir -p "$dich/hoc-sinh"
cp -r trang/. "$dich/"; rm "$dich/dung.sh"
cp -r web/tinh "$dich/tinh"
cp excel/mau-thi-sinh.xlsx "$dich/" # cùng một file mẫu với mọi máy của trường
# Trang quản trị cần biết bản mới nhất để chỉ ra máy nào chưa cập nhật.
sed -i -E "s@<html lang=\"vi\">@<html lang=\"vi\" data-ban=\"$(sed -n 's/^var phienBan = "\(.*\)"$/\1/p' main.go)\">@" "$dich/quan-tri/index.html"
# Trang chủ và /hoc-sinh/ dùng cùng biểu mẫu, cả khi đang làm bài. Địa chỉ có dấu hai chấm (tel:, https:) thì giữ nguyên.
sed -E 's@(src|href)="([^":]*)"@\1="../\2"@g' trang/index.html > "$dich/hoc-sinh/index.html"
# Mọi tệp của cổng vào dùng cùng mã bản dựng, kể cả các mô-đun nạp sau khi chọn máy chủ.
sed -i -E "s@(src|href)=\"([^\"]+\.(css|js))\"@\1=\"\2?v=$ban\"@g" \
  "$dich/index.html" "$dich/gioi-thieu.html" "$dich/giao-vien/index.html" "$dich/hoc-sinh/index.html" "$dich/quan-tri/index.html"
sed -i -E "s@(from |import\()'([.][^']+\.js)'@\1'\2?v=$ban'@g" \
  "$dich/giao-vien/cua.js" "$dich/hoc-sinh/noi.js" "$dich/quan-tri/"*.js "$dich/tinh/"*.js
