#!/bin/bash

# 执行一次任务脚本

set -e

BINARY_PATH="./bin/gokao-daily"

# 确保二进制文件存在
if [ ! -f "$BINARY_PATH" ]; then
    echo "错误: 二进制文件 $BINARY_PATH 不存在"
    echo "请先运行 ./build.sh 编译项目"
    exit 1
fi

# 创建必要目录
mkdir -p data logs

echo "[$(date '+%H:%M:%S')] 执行一次任务..."
"$BINARY_PATH" -once