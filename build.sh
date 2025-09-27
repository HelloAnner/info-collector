#!/bin/bash

# 编译项目脚本

set -e

echo "[$(date '+%H:%M:%S')] 编译项目..."

if ! command -v go &> /dev/null; then
    echo "错误: Go 未安装"
    exit 1
fi

mkdir -p bin

if go build -o ./bin/gokao-daily main.go; then
    chmod +x ./bin/gokao-daily
    echo "[$(date '+%H:%M:%S')] 编译完成: ./bin/gokao-daily"
else
    echo "错误: 编译失败"
    exit 1
fi