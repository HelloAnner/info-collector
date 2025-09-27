#!/bin/bash

# 启动定时服务脚本

set -e

BINARY_PATH="./bin/gokao-daily"
PID_FILE="gokao-daily.pid"

# 清理函数
cleanup() {
    echo ""
    echo "[$(date '+%H:%M:%S')] 收到停止信号，正在停止服务..."
    if [ -f "$PID_FILE" ]; then
        PID=$(cat "$PID_FILE")
        if kill -0 "$PID" 2>/dev/null; then
            kill "$PID"
            echo "[$(date '+%H:%M:%S')] 服务已停止"
        fi
        rm -f "$PID_FILE"
    fi
    exit 0
}

# 设置信号处理
trap cleanup INT TERM

# 确保二进制文件存在
if [ ! -f "$BINARY_PATH" ]; then
    echo "错误: 二进制文件 $BINARY_PATH 不存在"
    echo "请先运行 ./build.sh 编译项目"
    exit 1
fi

# 创建必要目录
mkdir -p data logs

echo "[$(date '+%H:%M:%S')] 启动定时服务 (6小时间隔)..."
echo "[$(date '+%H:%M:%S')] 按 Ctrl+C 停止服务"

# 启动服务并记录PID
"$BINARY_PATH" -interval=6h &
SERVICE_PID=$!
echo $SERVICE_PID > "$PID_FILE"

# 等待服务进程
wait $SERVICE_PID

# 清理PID文件
rm -f "$PID_FILE"