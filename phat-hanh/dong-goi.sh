#!/bin/sh
# Biên dịch bản Windows và đóng gói. Dùng: sh phat-hanh/dong-goi.sh <thư mục ra>
# Cần: go, python3, zip, gcc, nsis, binutils-mingw-w64-x86-64. Ra ba file:
#   KhaoThi-Setup.exe    bộ cài kiểu Tiếp theo, Hoàn tất
#   KhaoThi.exe          chạy thẳng, không cần cài
#   KhaoThi-Windows.zip  chạy thẳng, dữ liệu nằm cùng thư mục
set -e
ra=${1:?thiếu thư mục ra}
mkdir -p "$ra"
ra=$(cd "$ra" && pwd)
so=$(sed -n 's/.*phienBan = "\([0-9.]*\)".*/\1/p' main.go)
rm -rf "$ra/KhaoThi" "$ra/KhaoThi-Windows.zip" "$ra/KhaoThi-Setup.exe"
mkdir -p "$ra/KhaoThi"
# go build tự gắn file .syso nằm cạnh main.go vào chương trình: biểu tượng và số phiên bản.
trap 'rm -f khao-thi_windows_amd64.syso' EXIT
x86_64-w64-mingw32-windres --preprocessor=gcc --preprocessor-arg=-E --preprocessor-arg=-xc --preprocessor-arg=-DRC_INVOKED -c 65001 -I phat-hanh -DSO_PHAY="$(echo "$so" | tr . ,),0" -DSO="\\\"$so\\\"" -O coff -i phat-hanh/khao-thi.rc -o khao-thi_windows_amd64.syso
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$ra/KhaoThi/KhaoThi.exe" .
python3 phat-hanh/huong-dan.py "$ra/KhaoThi/HUONG-DAN.txt"
printf '%s\r\n' '@echo off' 'cd /d "%~dp0"' 'KhaoThi.exe thu-tai -so 3000' 'pause' > "$ra/KhaoThi/Thu-tai-3000.cmd"
makensis -V2 -WX -INPUTCHARSET UTF8 -DSO="$so" -DNGUON="$ra/KhaoThi" -DRA="$ra/KhaoThi-Setup.exe" phat-hanh/bo-cai.nsi
cp "$ra/KhaoThi/KhaoThi.exe" "$ra/KhaoThi.exe" # tải về mở thẳng, không cần giải nén
cd "$ra" && zip -q -r KhaoThi-Windows.zip KhaoThi && ls -l KhaoThi-Setup.exe KhaoThi.exe KhaoThi-Windows.zip
