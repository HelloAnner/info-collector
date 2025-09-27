#!/bin/bash

# gokao-daily 系统清理脚本
# 用于清理各种临时文件、缓存数据和构建产物

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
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

log_clean() {
    echo -e "${CYAN}[CLEAN]${NC} $1"
}

# 显示横幅
show_banner() {
    echo -e "${BLUE}"
    echo "================================================"
    echo "    gokao-daily 系统清理工具"
    echo "    清理临时文件 | 重置工作环境 | 释放空间"
    echo "================================================"
    echo -e "${NC}"
}

# 显示帮助
show_help() {
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  --all            清理所有内容（推荐）"
    echo "  --build          仅清理构建产物"
    echo "  --data           仅清理数据文件"
    echo "  --logs           仅清理日志文件"
    echo "  --temp           仅清理临时文件"
    echo "  --stats          仅清理统计文件"
    echo "  --dry-run        预览将要删除的文件（不实际删除）"
    echo "  --help, -h       显示帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 --all         # 清理所有文件（推荐）"
    echo "  $0 --dry-run     # 预览清理内容"
    echo "  $0 --build       # 仅清理构建文件"
    echo "  $0 --data        # 仅清理测试数据"
}

# 统计文件数量和大小
count_files() {
    local pattern="$1"
    local description="$2"

    if [ -n "$pattern" ]; then
        local count=$(find . -path "$pattern" 2>/dev/null | wc -l)
        local size=$(du -sh $pattern 2>/dev/null | cut -f1 2>/dev/null || echo "0B")
        if [ "$count" -gt 0 ]; then
            echo -e "  📁 $description: ${YELLOW}$count${NC} 个文件/目录 (${YELLOW}$size${NC})"
        fi
    fi
}

# 预览清理内容
preview_clean() {
    echo -e "${BLUE}预览将要清理的内容:${NC}"
    echo ""

    # 构建产物
    count_files "./bin" "构建产物"

    # 数据文件（包括test_开头的目录）
    count_files "./data" "生产数据"
    find . -maxdepth 1 -type d -name "test_*" 2>/dev/null | while read dir; do
        if [ -d "$dir" ]; then
            local size=$(du -sh "$dir" 2>/dev/null | cut -f1 2>/dev/null || echo "0B")
            echo -e "  📁 测试目录 $(basename "$dir"): ${YELLOW}$size${NC}"
        fi
    done

    # 日志文件
    count_files "./logs" "系统日志"

    # 统计文件
    count_files "./stats" "性能统计"

    # 临时文件
    local temp_count=$(find . -name "*.tmp" -o -name "*.temp" -o -name ".DS_Store" 2>/dev/null | wc -l)
    if [ "$temp_count" -gt 0 ]; then
        echo -e "  🗑️  临时文件: ${YELLOW}$temp_count${NC} 个文件"
    fi

    # Go 缓存
    if [ -d "$HOME/.cache/go-build" ]; then
        local go_cache_size=$(du -sh "$HOME/.cache/go-build" 2>/dev/null | cut -f1 || echo "0B")
        echo -e "  🔧 Go 构建缓存: ${YELLOW}$go_cache_size${NC}"
    fi

    echo ""
}

# 清理构建产物
clean_build() {
    log_clean "清理构建产物..."

    if [ -d "bin" ]; then
        rm -rf bin
        log_info "已删除 bin/ 目录"
    fi

    # 清理 Go 缓存（可选）
    if [ "$CLEAN_GO_CACHE" = "true" ]; then
        go clean -cache -modcache 2>/dev/null || true
        log_info "已清理 Go 缓存"
    fi
}

# 清理数据文件
clean_data() {
    log_clean "清理数据文件..."

    if [ -d "data" ]; then
        rm -rf data
        log_info "已删除 data/ 目录（生产数据）"
    fi

    # 清理所有test_开头的目录
    find . -maxdepth 1 -type d -name "test_*" | while read dir; do
        if [ -d "$dir" ]; then
            rm -rf "$dir"
            log_info "已删除 $(basename "$dir")/ 目录（测试数据）"
        fi
    done
}

# 清理日志文件
clean_logs() {
    log_clean "清理日志文件..."

    if [ -d "logs" ]; then
        rm -rf logs
        log_info "已删除 logs/ 目录"
    fi
}

# 清理统计文件
clean_stats() {
    log_clean "清理统计文件..."

    if [ -d "stats" ]; then
        rm -rf stats
        log_info "已删除 stats/ 目录"
    fi
}

# 清理临时文件
clean_temp() {
    log_clean "清理临时文件..."

    # 清理各种临时文件
    find . -name "*.tmp" -delete 2>/dev/null && log_info "已删除 .tmp 文件" || true
    find . -name "*.temp" -delete 2>/dev/null && log_info "已删除 .temp 文件" || true
    find . -name ".DS_Store" -delete 2>/dev/null && log_info "已删除 .DS_Store 文件" || true

    # 清理空目录
    find . -type d -empty -delete 2>/dev/null && log_info "已删除空目录" || true
}

# 清理Git忽略的文件
clean_git_ignored() {
    log_clean "清理Git忽略的文件..."

    if [ -f ".gitignore" ] && command -v git &> /dev/null && [ -d ".git" ]; then
        # 使用git clean -fX 清理被忽略的文件
        git clean -fX 2>/dev/null && log_info "已清理Git忽略的文件" || true
    fi
}

# 执行完整清理
clean_all() {
    log_info "开始完整清理..."

    clean_build
    clean_data
    clean_logs
    clean_stats
    clean_temp
    clean_git_ignored

    log_info "完整清理完成！"
}

# 显示清理后的状态
show_status() {
    echo ""
    echo -e "${GREEN}======================================${NC}"
    echo -e "${GREEN}         清理完成状态${NC}"
    echo -e "${GREEN}======================================${NC}"

    # 计算项目大小
    local project_size=$(du -sh . 2>/dev/null | cut -f1)
    echo -e "📊 项目总大小: ${CYAN}$project_size${NC}"

    # 统计剩余文件
    local go_files=$(find . -name "*.go" | wc -l)
    local yaml_files=$(find . -name "*.yaml" | wc -l)
    local tmpl_files=$(find . -name "*.tmpl" | wc -l)

    echo -e "📄 Go 源文件: ${CYAN}$go_files${NC} 个"
    echo -e "⚙️  配置文件: ${CYAN}$yaml_files${NC} 个"
    echo -e "📧 邮件模板: ${CYAN}$tmpl_files${NC} 个"

    echo ""
    echo -e "${GREEN}✨ 工作环境已重置，可以重新开始！${NC}"
}

# 主函数
main() {
    show_banner

    # 默认操作
    OPERATION="help"
    DRY_RUN=false
    CLEAN_GO_CACHE=false

    # 解析参数
    while [[ $# -gt 0 ]]; do
        case $1 in
            --all)
                OPERATION="all"
                shift
                ;;
            --build)
                OPERATION="build"
                shift
                ;;
            --data)
                OPERATION="data"
                shift
                ;;
            --logs)
                OPERATION="logs"
                shift
                ;;
            --temp)
                OPERATION="temp"
                shift
                ;;
            --stats)
                OPERATION="stats"
                shift
                ;;
            --with-go-cache)
                CLEAN_GO_CACHE=true
                shift
                ;;
            --dry-run)
                DRY_RUN=true
                OPERATION="preview"  # 设置操作为预览
                shift
                ;;
            --help|-h)
                show_help
                exit 0
                ;;
            *)
                log_error "未知参数: $1"
                show_help
                exit 1
                ;;
        esac
    done

    # 如果没有参数，显示帮助
    if [ "$OPERATION" = "help" ]; then
        show_help
        exit 0
    fi

    # 预览模式
    if [ "$OPERATION" = "preview" ]; then
        preview_clean
        echo -e "${YELLOW}这是预览模式，没有实际删除任何文件。${NC}"
        echo -e "使用 ${CYAN}$0 --all${NC} 执行实际清理。"
        exit 0
    fi

    # 确认操作
    if [ "$OPERATION" = "all" ]; then
        echo -e "${YELLOW}警告: 这将删除所有临时文件、数据文件和构建产物！${NC}"
        echo -e "确认要继续吗? (y/N): "
        read -r response
        if [[ ! "$response" =~ ^[Yy]$ ]]; then
            log_info "操作已取消"
            exit 0
        fi
    fi

    # 执行清理操作
    case $OPERATION in
        "all")
            clean_all
            ;;
        "build")
            clean_build
            ;;
        "data")
            clean_data
            ;;
        "logs")
            clean_logs
            ;;
        "stats")
            clean_stats
            ;;
        "temp")
            clean_temp
            ;;
    esac

    show_status
}

# 捕获中断信号
trap 'log_warn "清理操作被中断"; exit 1' INT TERM

# 执行主函数
main "$@"