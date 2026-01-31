#!/bin/bash

# CloudQuantBot 启动脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查 Go 是否安装
check_go() {
    if ! command -v go &> /dev/null; then
        echo -e "${RED}错误: Go 未安装${NC}"
        echo "请从 https://go.dev/dl/ 下载并安装 Go 1.24 或更高版本"
        exit 1
    fi
    echo -e "${GREEN}✓ Go 已安装: $(go version)${NC}"
}

# 检查环境变量
check_env() {
    if [ -z "$DEEPSEEK_API_KEY" ]; then
        echo -e "${YELLOW}警告: DEEPSEEK_API_KEY 环境变量未设置${NC}"
        echo "请设置环境变量: export DEEPSEEK_API_KEY=your_api_key"
        echo "或者在 .env 文件中配置"
    else
        echo -e "${GREEN}✓ DEEPSEEK_API_KEY 已设置${NC}"
    fi
}

# 创建数据目录
create_dirs() {
    mkdir -p data
    echo -e "${GREEN}✓ 数据目录已创建${NC}"
}

# 安装依赖
install_deps() {
    echo "安装 Go 依赖..."
    go mod download
    echo -e "${GREEN}✓ 依赖安装完成${NC}"
}

# 构建应用
build_app() {
    echo "构建应用..."
    go build -o cloudquantbot ./cmd/main.go
    echo -e "${GREEN}✓ 应用构建完成${NC}"
}

# 启动应用
start_app() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  CloudQuantBot 启动中...${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    
    if [ -f "./cloudquantbot" ]; then
        ./cloudquantbot
    else
        go run ./cmd/main.go
    fi
}

# 主函数
main() {
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  CloudQuantBot 启动脚本${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    
    check_go
    check_env
    create_dirs
    install_deps
    
    echo ""
    read -p "是否先构建应用？(y/n) [y]: " build_choice
    build_choice=${build_choice:-y}
    
    if [ "$build_choice" = "y" ] || [ "$build_choice" = "Y" ]; then
        build_app
    fi
    
    echo ""
    read -p "是否立即启动应用？(y/n) [y]: " start_choice
    start_choice=${start_choice:-y}
    
    if [ "$start_choice" = "y" ] || [ "$start_choice" = "Y" ]; then
        start_app
    fi
}

# 运行主函数
main
