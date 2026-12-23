#!/bin/sh
# Dựng phần mềm chạy trong trình duyệt vào thư mục đích (mặc định: _trang). Dùng cả ở máy và trên GitHub.
set -eu
cd "$(dirname "$0")/.."
dich="${1:-_trang}"; ban="${2:-$(date +%s)}"
rm -rf "$dich"; mkdir -p "$dich"
cp -r trang/. "$dich/"; rm "$dich/dung.sh" "$dich/phan-mem/vo.html"
mkdir -p "$dich/katex/fonts"
cp web/tinh/thu-vien/katex.min.js web/tinh/thu-vien/katex.min.css web/tinh/thu-vien/LICENSE-katex.txt "$dich/katex/"
cp web/tinh/thu-vien/fonts/* "$dich/katex/fonts/"
pm="$dich/phan-mem"
cp -r web/tinh "$pm/tinh"; mkdir -p "$pm/m"
for t in thi giam-thi giao-vien thiet-lap phieu phieu-nop; do
  sed -e 's#"/tinh/#"../tinh/#g' -e 's#<meta charset="utf-8">#&<script src="../nen.js"></script>#' "web/trang/$t.html" > "$pm/m/$t.html"
done
sed 's#"/tinh/#"../tinh/#g' web/trang/xem-tep.html > "$pm/m/xem-tep.html" # khung cách ly, không nối vào máy chủ
# Trang học sinh thật, nối với máy chủ thi của trường. Chỉ chạy mã của chính trang này, dù máy chủ gửi về gì.
csp="default-src 'self'; script-src 'self'; connect-src 'self' https:; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; base-uri 'none'; form-action 'self'"
sed -e 's#"/tinh/thi.js"#"noi.js"#' -e 's#"/tinh/#"../phan-mem/tinh/#g' -e "s#<meta charset=\"utf-8\">#&<meta http-equiv=\"Content-Security-Policy\" content=\"$csp\"><meta name=\"referrer\" content=\"no-referrer\">#" -e 's#<div id="goc"></div>#&<p class="luu-y">Đây không phải trang của cơ quan nhà nước và không tổ chức kỳ thi quốc gia nào.</p>#' web/trang/thi.html > "$dich/hoc-sinh/index.html"
# Bản dùng thử: hai trang vỏ, một cho giáo viên và một cho học sinh.
sed -e 's/__WEB__/giao-vien/; s/__TEN__/Web giáo viên/; s/__TEN2__/web giáo viên/; s/__HINH__/bieu-tuong-gv/' trang/phan-mem/vo.html > "$pm/giao-vien.html"
sed -e 's/__WEB__/hoc-sinh/; s/__TEN__/Web học sinh/; s/__TEN2__/web học sinh/; s/__HINH__/bieu-tuong/' trang/phan-mem/vo.html > "$pm/hoc-sinh.html"
# Mọi tệp của cổng vào dùng cùng mã bản dựng, kể cả các mô-đun nạp sau khi chọn máy chủ.
sed -i -E "s@(src|href)=\"([^\"]+\.(css|js))\"@\1=\"\2?v=$ban\"@g" \
  "$dich/index.html" "$dich/giao-vien/index.html" "$dich/hoc-sinh/index.html" "$pm/m/"*.html
sed -i -E "s@(from |import\()'([.][^']+\.js)'@\1'\2?v=$ban'@g" \
  "$dich/giao-vien/cua.js" "$dich/hoc-sinh/noi.js" "$pm/tinh/"*.js "$pm/vo.js"
GOOS=js GOARCH=wasm go build -tags sqlite3_dotlk -trimpath -gcflags=all=-l -ldflags "-s -w" -o "$pm/khaothi.wasm" ./banweb
gzip -9n "$pm/khaothi.wasm"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$pm/"
sed -i "s/__BAN__/$ban/g" "$pm/giao-vien.html" "$pm/hoc-sinh.html"
ls -l "$pm/khaothi.wasm.gz"
