#!/bin/bash

# 集成测试运行脚本
# 专门用于运行gokao-daily系统的集成测试

set -e

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}======================================${NC}"
echo -e "${BLUE}  gokao-daily 集成测试启动器${NC}"
echo -e "${BLUE}======================================${NC}"

# 回到项目根目录
cd "$(dirname "$0")/.."

# 创建测试目录
mkdir -p test_data test_emails stats logs

echo -e "${GREEN}[INFO]${NC} 开始运行集成测试..."

# 运行集成测试主程序
if go run tests/integration_test_main.go 2>&1 | tee logs/integration_$(date +%Y%m%d_%H%M%S).log; then
    echo -e "${GREEN}[SUCCESS]${NC} 集成测试完成"
else
    echo -e "${YELLOW}[WARN]${NC} 集成测试部分失败，但已生成报告"
fi

# 运行质量测试
echo -e "${GREEN}[INFO]${NC} 运行网站质量测试..."
if go run tests/quality_test.go 2>&1 | tee -a logs/quality_$(date +%Y%m%d_%H%M%S).log; then
    echo -e "${GREEN}[SUCCESS]${NC} 质量测试完成"
else
    echo -e "${YELLOW}[WARN]${NC} 质量测试部分失败"
fi

echo -e "${BLUE}======================================${NC}"
echo -e "${GREEN}集成测试结果:${NC}"
echo "- 测试数据: ./test_data/"
echo "- 邮件预览: ./test_emails/"
echo "- 测试日志: ./logs/"
echo "- 详细报告: ./INTEGRATION_TEST_REPORT.md"
echo -e "${BLUE}======================================${NC}"