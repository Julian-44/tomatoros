@echo off
chcp 65001 >nul
echo "запуст video-server"
start "" /d "C:\Users\JK\Desktop\petProject\video-server" "video-server.exe"
echo "запуст auth-server"
start "" /d "C:\Users\JK\Desktop\petProject\auth-server" "auth-server.exe"
echo "запуст gateway"
start "" /d "C:\Users\JK\Desktop\petProject\gateway" "gateway.exe"
echo "приложение успешно запущенно"
exit
