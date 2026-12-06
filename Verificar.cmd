@echo off
chcp 65001 > nul
cd /d "%~dp0"
if "%~1"=="interno" goto ejecutar
call "%~f0" interno > "%~dp0resultado_verificacion.txt" 2>&1
type "%~dp0resultado_verificacion.txt"
echo.
echo Resultado guardado en resultado_verificacion.txt
pause
exit /b
:ejecutar
echo COMPROBACION DEL PROYECTO
echo.
go fmt ./...
if errorlevel 1 goto fallo
go test ./...
if errorlevel 1 goto fallo
go vet ./...
if errorlevel 1 goto fallo
go run ./cmd/streaming -demo
if errorlevel 1 goto fallo
go build -o SistemaStreaming.exe ./cmd/streaming
if errorlevel 1 goto fallo
echo.
echo COMPROBACION COMPLETADA. Ya puedes abrir Iniciar.cmd.
exit /b 0
:fallo
echo.
echo No se completo la comprobacion. Conserva el mensaje que aparece arriba.
exit /b 1
