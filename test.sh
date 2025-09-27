#!/bin/bash

# 运行单元测试脚本

set -e

echo "[$(date '+%H:%M:%S')] 运行单元测试..."

if command -v go &> /dev/null; then
    go test ./internal/... -v
else
    echo "错误: Go 未安装，无法运行测试"
    exit 1
fi