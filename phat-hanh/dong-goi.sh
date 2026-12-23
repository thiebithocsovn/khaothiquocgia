#!/bin/sh
# Biên dịch bản Windows và đóng gói. Dùng: sh phat-hanh/dong-goi.sh <thư mục ra>
set -e
ra=${1:?thiếu thư mục ra}
rm -rf "$ra/KhaoThi" "$ra/KhaoThi-Windows.zip"
mkdir -p "$ra/KhaoThi"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$ra/KhaoThi/KhaoThi.exe" .
python3 phat-hanh/huong-dan.py "$ra/KhaoThi/HUONG-DAN.txt"
printf '%s\r\n' '@echo off' 'cd /d "%~dp0"' 'KhaoThi.exe thu-tai -so 3000' 'pause' > "$ra/KhaoThi/Thu-tai-3000.cmd"
cp "$ra/KhaoThi/KhaoThi.exe" "$ra/KhaoThi.exe" # tải về mở thẳng, không cần giải nén
cd "$ra" && zip -q -r KhaoThi-Windows.zip KhaoThi && ls -l KhaoThi-Windows.zip
