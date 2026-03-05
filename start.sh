#!/bin/bash
echo "正在启动 Docker Desktop..."
open -a Docker

echo "正在等待 Docker 准备就绪..."
# 最多等待 5 分钟
for i in {1..60}; do
    if docker info > /dev/null 2>&1; then
        echo ""
        echo "Docker 已就绪！"
        break
    fi
    echo -n "."
    sleep 5
done

if ! docker info > /dev/null 2>&1; then
    echo ""
    echo "Docker 启动超时，请手动检查 Docker Desktop 状态。"
    exit 1
fi

echo "正在构建并启动 seoaudit..."
docker compose up -d --build

if [ $? -eq 0 ]; then
    echo "seoaudit 已成功启动！"
    echo "请访问: http://localhost:9000"
else
    echo "启动失败，请检查错误信息。"
fi
