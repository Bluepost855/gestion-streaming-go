@echo off
chcp 65001 > nul
cd /d "%~dp0"
if exist SistemaStreaming.exe (
    SistemaStreaming.exe -datos "%~dp0datos\sistema.json"
) else (
    go run ./cmd/streaming -datos "%~dp0datos\sistema.json"
)
pause
