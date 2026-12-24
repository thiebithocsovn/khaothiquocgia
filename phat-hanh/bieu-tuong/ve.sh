#!/bin/sh
# Vẽ lại khao-thi.ico và hai ảnh của bộ cài từ các file .svg. Chỉ cần chạy khi đổi biểu tượng.
# Cần: librsvg2-bin, icoutils, imagemagick.
set -e
cd "$(dirname "$0")"
t=$(mktemp -d)
for c in 16 20 24 32 40 48; do rsvg-convert -w $c -h $c nho.svg -o "$t/$c.png"; done
for c in 64 96 128 256; do rsvg-convert -w $c -h $c lon.svg -o "$t/$c.png"; done
icotool -c -o khao-thi.ico "$t/16.png" "$t/20.png" "$t/24.png" "$t/32.png" "$t/40.png" "$t/48.png" "$t/64.png" "$t/96.png" "$t/128.png" -r "$t/256.png"
rsvg-convert -w 164 -h 314 ben-trai.svg -o "$t/trai.png"
convert "$t/trai.png" -background white -flatten -type TrueColor BMP3:ben-trai.bmp
rm -r "$t"
