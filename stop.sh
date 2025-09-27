#!/bin/bash

# 停止定时服务脚本

PID_FILE="gokao-daily.pid"

if [ ! -f "$PID_FILE" ]; then
    echo "[$(date '+%H:%M:%S')] 服务未运行或PID文件不存在"
    exit 1
fi

PID=$(cat "$PID_FILE")

if ! kill -0 "$PID" 2>/dev/null; then
    echo "[$(date '+%H:%M:%S')] 进程 $PID 不存在，清理PID文件"
    rm -f "$PID_FILE"
    exit 1
fi

echo "[$(date '+%H:%M:%S')] 正在停止服务 (PID: $PID)..."
kill "$PID"

# 等待进程结束
for i in {1..10}; do
    if ! kill -0 "$PID" 2>/dev/null; then
        break
    fi
    sleep 1
done

# 如果进程仍然存在，强制杀死
if kill -0 "$PID" 2>/dev/null; then
    echo "[$(date '+%H:%M:%S')] 强制停止服务..."
    kill -9 "$PID"
fi

rm -f "$PID_FILE"
echo "[$(date '+%H:%M:%S')] 服务已停止"