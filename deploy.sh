#!/bin/bash
set -e

echo "=========================================================="
echo "   ⚡ Varxs Open API 一键服务部署 (Linux x86_64)"
echo "=========================================================="

INSTALL_DIR="/var/www/varxs-api"
mkdir -p "$INSTALL_DIR/bin"

echo "1. 安装二进制文件至 $INSTALL_DIR/bin/varxs-api-linux ..."
cp -f varxs-api-linux "$INSTALL_DIR/bin/varxs-api-linux"
chmod +x "$INSTALL_DIR/bin/varxs-api-linux"

if [ ! -f "$INSTALL_DIR/.env" ]; then
  if [ -f ".env.example" ]; then
    cp .env.example "$INSTALL_DIR/.env"
    echo "2. 初始化模板配置文件至 $INSTALL_DIR/.env"
  fi
fi

if [ -f "varxs-api.service" ]; then
  echo "3. 注册 systemd 系统守护服务..."
  cp -f varxs-api.service /etc/systemd/system/varxs-api.service
  systemctl daemon-reload
  systemctl enable varxs-api
  systemctl restart varxs-api
  echo "✔ 服务已成功启动！"
  echo "• 查看运行状态: systemctl status varxs-api"
  echo "• 查看实时日志: journalctl -u varxs-api -f"
fi

echo "=========================================================="
echo "🎉 部署完成！请在浏览器访问进行数据库连接配置："
echo "   http://<你的服务器IP>:8080/install"
echo "=========================================================="
