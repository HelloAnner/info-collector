#!/bin/bash

# gokao-daily 系统启动脚本
# 作者: 系统集成测试
# 版本: V4.0 优化版
# 日期: 2025-09-27

set -e  # 遇到错误立即退出

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

log_debug() {
    echo -e "${BLUE}[DEBUG]${NC} $1"
}

# 显示横幅
show_banner() {
    echo -e "${BLUE}"
    echo "========================================================"
    echo "    gokao-daily 多领域信息聚合系统 v4.0"
    echo "    高性能并发抓取 | 智能内容处理 | 精美邮件模板"
    echo "========================================================"
    echo -e "${NC}"
}

# 检查依赖
check_dependencies() {
    log_info "检查系统依赖..."

    if ! command -v go &> /dev/null; then
        log_error "Go 未安装，请先安装 Go 1.19+ 版本"
        exit 1
    fi

    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    log_info "检测到 Go 版本: $GO_VERSION"
}

# 创建必要目录
create_directories() {
    log_info "创建必要目录结构..."

    mkdir -p data
    mkdir -p test_data
    mkdir -p test_emails
    mkdir -p emails_optimized
    mkdir -p data_optimized
    mkdir -p stats
    mkdir -p logs

    log_debug "目录结构创建完成"
}

# 编译项目
build_project() {
    log_info "编译项目..."

    # 下载依赖
    go mod tidy

    # 编译主程序
    if go build -o bin/gokao-daily main.go; then
        log_info "主程序编译成功"
    else
        log_error "主程序编译失败"
        exit 1
    fi

    mkdir -p bin
    log_debug "项目编译完成"
}

# 运行单元测试
run_unit_tests() {
    log_info "运行单元测试..."

    if go test ./internal/... -v 2>&1 | tee logs/unit_tests_$(date +%Y%m%d_%H%M%S).log; then
        log_info "所有单元测试通过"
        return 0
    else
        log_warn "部分单元测试失败，但不影响系统运行"
        return 1
    fi
}

# 运行集成测试
run_integration_tests() {
    log_info "运行系统集成测试..."

    if [ -f "tests/run_integration.sh" ]; then
        ./tests/run_integration.sh
        log_info "集成测试完成"
    else
        log_warn "集成测试脚本不存在"
        return 1
    fi
}

# 运行所有测试
run_all_tests() {
    log_info "运行所有测试（单元测试 + 集成测试）..."

    local unit_result=0
    local integration_result=0

    # 运行单元测试
    run_unit_tests || unit_result=1

    # 运行集成测试
    run_integration_tests || integration_result=1

    # 汇总结果
    if [ $unit_result -eq 0 ] && [ $integration_result -eq 0 ]; then
        log_info "所有测试都通过"
    else
        log_warn "部分测试失败，请查看日志"
    fi
}

# 运行生产系统
run_production() {
    log_info "启动生产系统..."

    # 检查配置文件
    if [ ! -f "global.yaml" ]; then
        log_warn "global.yaml 不存在，请确保已正确配置SMTP设置"
        log_warn "系统将尝试运行但邮件发送可能失败"
    fi

    if [ -f "bin/gokao-daily" ]; then
        ./bin/gokao-daily 2>&1 | tee logs/production_$(date +%Y%m%d_%H%M%S).log
    else
        log_error "主程序不存在，请先运行编译"
        exit 1
    fi

    log_info "系统运行完成"
}

# 清理功能
cleanup() {
    log_info "清理临时文件..."

    # 清理临时下载文件
    find . -name "*.tmp" -delete 2>/dev/null || true

    # 清理空目录
    find data test_data -type d -empty -delete 2>/dev/null || true

    log_debug "清理完成"
}

# 显示统计信息
show_statistics() {
    log_info "生成运行统计..."

    # 统计抓取文章数
    if [ -d "data" ]; then
        ARTICLE_COUNT=$(find data -name "index.md" | wc -l)
        log_info "本次抓取文章数: $ARTICLE_COUNT"
    fi

    # 统计生成邮件数
    if [ -d "test_emails" ]; then
        EMAIL_COUNT=$(find test_emails -name "*.html" | wc -l)
        log_info "生成邮件数: $EMAIL_COUNT"
    fi

    # 显示最新性能统计
    if [ -d "stats" ]; then
        LATEST_STATS=$(ls -t stats/performance_*.json 2>/dev/null | head -1)
        if [ -n "$LATEST_STATS" ]; then
            log_info "最新性能统计: $LATEST_STATS"
        fi
    fi
}

# 显示结果总结
show_summary() {
    echo -e "${GREEN}"
    echo "========================================================"
    echo "                   运行完成总结"
    echo "========================================================"
    echo -e "${NC}"

    log_info "数据目录: ./data (生产数据)"
    log_info "测试目录: ./test_data (测试数据)"
    log_info "邮件预览: ./test_emails (HTML邮件)"
    log_info "运行日志: ./logs (系统日志)"
    log_info "性能统计: ./stats (性能数据)"

    echo -e "${BLUE}"
    echo "查看详细报告: cat INTEGRATION_TEST_REPORT.md"
    echo "查看邮件效果: open test_emails/*.html"
    echo "查看性能统计: cat stats/performance_*.json"
    echo -e "${NC}"
}

# 主函数
main() {
    show_banner

    # 解析命令行参数
    MODE="full"  # 默认完整运行

    while [[ $# -gt 0 ]]; do
        case $1 in
            --unit-tests)
                MODE="unit_tests"
                shift
                ;;
            --integration-tests)
                MODE="integration_tests"
                shift
                ;;
            --all-tests)
                MODE="all_tests"
                shift
                ;;
            --test-only)
                MODE="all_tests"  # 兼容旧参数
                shift
                ;;
            --production-only)
                MODE="production"
                shift
                ;;
            --build-only)
                MODE="build"
                shift
                ;;
            --clean)
                cleanup
                exit 0
                ;;
            --help|-h)
                echo "用法: $0 [选项]"
                echo ""
                echo "选项:"
                echo "  --unit-tests       仅运行单元测试"
                echo "  --integration-tests 仅运行集成测试"
                echo "  --all-tests        运行所有测试（单元+集成）"
                echo "  --test-only        同 --all-tests（兼容旧版）"
                echo "  --production-only  仅运行生产系统"
                echo "  --build-only       仅编译项目"
                echo "  --clean           清理临时文件"
                echo "  --help, -h        显示帮助信息"
                echo ""
                echo "示例:"
                echo "  $0                     # 完整运行（推荐）"
                echo "  $0 --unit-tests        # 仅运行单元测试"
                echo "  $0 --integration-tests # 仅运行集成测试"
                echo "  $0 --all-tests         # 运行所有测试"
                echo "  $0 --production-only   # 仅运行生产系统"
                echo "  $0 --clean             # 清理临时文件"
                exit 0
                ;;
            *)
                log_error "未知参数: $1"
                log_info "使用 --help 查看使用说明"
                exit 1
                ;;
        esac
    done

    # 根据模式执行相应操作
    case $MODE in
        "unit_tests")
            check_dependencies
            create_directories
            build_project
            run_unit_tests
            ;;
        "integration_tests")
            check_dependencies
            create_directories
            build_project
            run_integration_tests
            ;;
        "all_tests")
            check_dependencies
            create_directories
            build_project
            run_all_tests
            ;;
        "production")
            check_dependencies
            create_directories
            build_project
            run_production
            ;;
        "build")
            check_dependencies
            build_project
            ;;
        "full")
            check_dependencies
            create_directories
            build_project
            run_all_tests
            show_statistics
            ;;
    esac

    cleanup
    show_summary

    log_info "gokao-daily 系统启动脚本执行完成！"
}

# 捕获中断信号
trap 'log_warn "脚本被中断"; cleanup; exit 1' INT TERM

# 执行主函数
main "$@"