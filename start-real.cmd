@echo off
rem Baut heliocontrol neu und startet es read-only mit Protokoll-Debug gegen die
rem echte Waermepumpe (10.0.0.5:4001).
rem Web-UI: http://127.0.0.1:18081  -  Log zusaetzlich in captures\real\server3.log
cd /d "%~dp0"
title heliocontrol (real, read-only, debug)
where go >nul 2>&1 && (
  echo Baue bin\heliocontrol.exe ...
  go build -trimpath -o bin\heliocontrol.exe .\cmd\heliocontrol || (echo Build fehlgeschlagen - starte vorhandene exe & pause)
)
powershell -NoProfile -NoExit -Command "cmd /c 'bin\heliocontrol.exe -debug -config captures\real\heliocontrol.yaml 2>&1' | Tee-Object -FilePath captures\real\server3.log"
