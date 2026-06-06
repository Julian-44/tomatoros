@echo off
chcp 65001 >nul
go build -o gateway.exe .
echo "Сборка завершина"
pause