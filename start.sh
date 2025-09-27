#!/bin/bash

# gokao-daily 项目管理入口脚本

echo ""
echo "========== gokao-daily 项目管理 =========="
echo ""
echo "可用脚本:"
echo ""
echo "  ./build.sh        - 编译项目"
echo "  ./service.sh       - 启动定时服务"
echo "  ./stop.sh          - 停止定时服务"
echo "  ./once.sh          - 执行一次任务"
echo "  ./test.sh          - 运行单元测试"
echo "  ./integration.sh   - 运行集成测试"
echo "  ./clean.sh         - 清理临时文件"
echo ""
echo "部署到服务器时只需要:"
echo "  - bin/gokao-daily (二进制文件)"
echo "  - configs/ (配置目录)"
echo "  - service.sh + stop.sh (服务控制)"
echo "  - once.sh (单次运行)"
echo ""