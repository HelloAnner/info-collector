#!/bin/bash

# 运行集成测试脚本

set -e

BINARY_PATH="./bin/gokao-daily"

echo "[$(date '+%H:%M:%S')] 运行集成测试..."

# 确保二进制文件存在
if [ ! -f "$BINARY_PATH" ]; then
    echo "二进制文件不存在，开始编译..."
    ./build.sh
fi

if [ -f "tests/run_integration.sh" ]; then
    ./tests/run_integration.sh
else
    echo "警告: 集成测试脚本不存在"
    exit 1
fi