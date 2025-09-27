#!/bin/bash

# 清理系统脚本 - 清理所有临时文件，准备git提交

set -e

echo "[$(date '+%H:%M:%S')] 清理所有临时文件和构建产物..."

# 清理构建产物
rm -rf bin 2>/dev/null || true

# 清理运行时数据
rm -rf data logs stats 2>/dev/null || true

# 清理测试相关目录
rm -rf test_* 2>/dev/null || true

# 清理各种临时文件
rm -f *.log *.tmp *.temp 2>/dev/null || true

# 清理macOS系统文件
find . -name ".DS_Store" -delete 2>/dev/null || true

# 清理编辑器临时文件
rm -f *~ *.swp *.swo 2>/dev/null || true

# 清理Go模块缓存（项目目录下的）
rm -rf vendor 2>/dev/null || true

echo "[$(date '+%H:%M:%S')] 清理完成，项目已准备好git提交"