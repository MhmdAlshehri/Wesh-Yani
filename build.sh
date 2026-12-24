#!/bin/sh
set -e
x86_64-w64-mingw32-windres --preprocessor=cat --preprocessor-arg= app.rc -O coff -o rsrc_windows_amd64.syso 2>/dev/null || { cp app.rc /tmp/app.i; x86_64-w64-mingw32-windres --use-temp-file --preprocessor=/usr/bin/cpp app.rc -O coff -o rsrc_windows_amd64.syso; }
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o Wesh-Yani.exe .
GOOS=windows GOARCH=amd64 go build -tags cputest -trimpath -ldflags "-H windowsgui -s -w" -o Wesh-Yani-CPU-test.exe .
