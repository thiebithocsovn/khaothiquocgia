#!/bin/sh
# Dựng phần mềm chạy trong trình duyệt vào thư mục đích (mặc định: _trang). Dùng cả ở máy và trên GitHub.
set -eu
cd "$(dirname "$0")/.."
dich="${1:-_trang}"; ban="${2:-$(date +%s)}"
rm -rf "$dich"; mkdir -p "$dich"
cp -r trang/. "$dich/"; rm "$dich/dung.sh"
mkdir -p "$dich/katex/fonts"
cp web/tinh/thu-vien/katex.min.js web/tinh/thu-vien/katex.min.css web/tinh/thu-vien/LICENSE-katex.txt "$dich/katex/"
cp web/tinh/thu-vien/fonts/* "$dich/katex/fonts/"
pm="$dich/phan-mem"
cp -r web/tinh "$pm/tinh"; mkdir -p "$pm/m"
for t in thi giam-thi quan-tri trung-tam thiet-lap phieu; do
  sed -e 's#"/tinh/#"../tinh/#g' -e 's#<meta charset="utf-8">#&<script src="../nen.js"></script>#' "web/trang/$t.html" > "$pm/m/$t.html"
done
GOOS=js GOARCH=wasm go build -tags sqlite3_dotlk -trimpath -gcflags=all=-l -ldflags "-s -w" -o "$pm/khaothi.wasm" ./banweb
gzip -9n "$pm/khaothi.wasm"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$pm/"
sed -i "s/__BAN__/$ban/g" "$pm/index.html"
ls -l "$pm/khaothi.wasm.gz"
