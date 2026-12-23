#!/bin/sh
# Dựng trang GitHub vào thư mục đích (mặc định: _trang). Dùng cả ở máy và trên GitHub.
set -eu
cd "$(dirname "$0")/.."
dich="${1:-_trang}"; ban="${2:-$(date +%s)}"
rm -rf "$dich"; mkdir -p "$dich/hoc-sinh"
cp -r trang/. "$dich/"; rm "$dich/dung.sh"
cp -r web/tinh "$dich/tinh"
# Trang học sinh thật, nối với máy chủ thi của trường. Chỉ chạy mã của chính trang này, dù máy chủ gửi về gì.
csp="default-src 'self'; script-src 'self'; connect-src 'self' https:; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; base-uri 'none'; form-action 'self'"
sed -e 's#"/tinh/thi.js"#"noi.js"#' -e 's#"/tinh/#"../tinh/#g' -e "s#<meta charset=\"utf-8\">#&<meta http-equiv=\"Content-Security-Policy\" content=\"$csp\"><meta name=\"referrer\" content=\"no-referrer\">#" -e 's#<div id="goc"></div>#&<p class="luu-y">Đây không phải trang của cơ quan nhà nước và không tổ chức kỳ thi quốc gia nào.</p>#' web/trang/thi.html > "$dich/hoc-sinh/index.html"
# Mọi tệp của cổng vào dùng cùng mã bản dựng, kể cả các mô-đun nạp sau khi chọn máy chủ.
sed -i -E "s@(src|href)=\"([^\"]+\.(css|js))\"@\1=\"\2?v=$ban\"@g" \
  "$dich/index.html" "$dich/gioi-thieu.html" "$dich/giao-vien/index.html" "$dich/hoc-sinh/index.html"
sed -i -E "s@(from |import\()'([.][^']+\.js)'@\1'\2?v=$ban'@g" \
  "$dich/giao-vien/cua.js" "$dich/hoc-sinh/noi.js" "$dich/tinh/"*.js
