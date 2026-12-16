@echo off
rem Compileaza FoaieParcurs.exe (Windows, fara fereastra de consola).
rem Necesita Go 1.22+ : https://go.dev/dl/
go vet . || exit /b 1
go build -trimpath -ldflags "-H windowsgui -s -w" -o FoaieParcurs.exe .
echo Gata: FoaieParcurs.exe
