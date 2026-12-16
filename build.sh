#!/bin/sh
# Compileaza FoaieParcurs.exe pentru Windows de pe Linux/macOS (cross-compile).
# Necesita Go 1.22+ : https://go.dev/dl/
set -e
go vet .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o FoaieParcurs.exe .
echo "Gata: FoaieParcurs.exe"
# Iconita si detaliile fisierului sunt deja in rsrc_windows_amd64.syso.
# Pentru a le regenera dupa ce modifici app.rc sau assets/app.ico:
#   x86_64-w64-mingw32-windres -O coff -i app.rc -o rsrc_windows_amd64.syso
