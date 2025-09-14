#!/bin/bash

# Go Webhook 项目启动脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_message() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}  Go Webhook 项目启动脚本${NC}"
    echo -e "${BLUE}================================${NC}"
}

# 检查依赖
check_dependencies() {
    print_message "检查系统依赖..."
    
    # 检查Go
    if ! command -v go &> /dev/null; then
        print_error "Go 未安装，请先安装 Go 1.21+"
        exit 1
    fi
    
    # 检查Go版本
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    REQUIRED_VERSION="1.21"
    
    if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
        print_error "Go 版本过低，需要 1.21+，当前版本: $GO_VERSION"
        exit 1
    fi
    
    print_message "Go 版本检查通过: $GO_VERSION"
    
    # 检查Docker（可选）
    if command -v docker &> /dev/null; then
        print_message "Docker 已安装"
        DOCKER_AVAILABLE=true
    else
        print_warning "Docker 未安装，将使用本地环境"
        DOCKER_AVAILABLE=false
    fi
    
    # 检查Docker Compose（可选）
    if command -v docker-compose &> /dev/null; then
        print_message "Docker Compose 已安装"
        COMPOSE_AVAILABLE=true
    else
        print_warning "Docker Compose 未安装"
        COMPOSE_AVAILABLE=false
    fi
}

# 安装依赖
install_dependencies() {
    print_message "安装项目依赖..."
    
    if [ ! -f "go.mod" ]; then
        print_error "go.mod 文件不存在，请确保在项目根目录运行此脚本"
        exit 1
    fi
    
    go mod download
    go mod tidy
    
    print_message "依赖安装完成"
}

# 检查配置文件
check_config() {
    print_message "检查配置文件..."
    
    if [ ! -f "config/config.yaml" ]; then
        print_warning "配置文件不存在，创建默认配置..."
        mkdir -p config
        
        cat > config/config.yaml << EOF
server:
  port: 8080
  host: "0.0.0.0"
  mode: "debug"
  read_timeout: 30
  write_timeout: 30

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "password"
  dbname: "webhook_db"
  sslmode: "disable"
  max_open_conns: 100
  max_idle_conns: 10

redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0

jwt:
  secret: "your-secret-key-here-change-in-production"
  expire_time: 24

log:
  level: "info"
  format: "json"
  output: "stdout"
EOF
        
        print_warning "请编辑 config/config.yaml 文件，设置正确的数据库连接信息"
    else
        print_message "配置文件已存在"
    fi
}

# 启动数据库（Docker方式）
start_database_docker() {
    if [ "$DOCKER_AVAILABLE" = true ] && [ "$COMPOSE_AVAILABLE" = true ]; then
        print_message "使用 Docker Compose 启动数据库服务..."
        
        # 只启动数据库和Redis
        docker-compose up -d postgres redis
        
        # 等待数据库启动
        print_message "等待数据库启动..."
        sleep 10
        
        # 检查数据库连接
        if docker-compose exec -T postgres pg_isready -U postgres -d webhook_db; then
            print_message "数据库启动成功"
        else
            print_error "数据库启动失败"
            exit 1
        fi
    else
        print_warning "Docker 不可用，请手动启动 PostgreSQL 和 Redis"
    fi
}

# 启动应用
start_application() {
    print_message "启动应用..."
    
    # 检查是否使用Docker
    if [ "$1" = "docker" ] && [ "$DOCKER_AVAILABLE" = true ] && [ "$COMPOSE_AVAILABLE" = true ]; then
        print_message "使用 Docker Compose 启动完整服务..."
        docker-compose up -d
        print_message "服务启动完成，访问 http://localhost:8080"
    else
        print_message "使用本地环境启动应用..."
        go run main.go
    fi
}

# 显示帮助信息
show_help() {
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  -h, --help     显示此帮助信息"
    echo "  -d, --docker   使用 Docker 启动完整服务"
    echo "  -l, --local    使用本地环境启动应用"
    echo ""
    echo "示例:"
    echo "  $0              # 检查环境并启动应用"
    echo "  $0 -d          # 使用 Docker 启动完整服务"
    echo "  $0 -l          # 使用本地环境启动应用"
}

# 主函数
main() {
    print_header
    
    # 解析命令行参数
    DOCKER_MODE=false
    LOCAL_MODE=false
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_help
                exit 0
                ;;
            -d|--docker)
                DOCKER_MODE=true
                shift
                ;;
            -l|--local)
                LOCAL_MODE=true
                shift
                ;;
            *)
                print_error "未知选项: $1"
                show_help
                exit 1
                ;;
        esac
    done
    
    # 检查依赖
    check_dependencies
    
    # 安装依赖
    install_dependencies
    
    # 检查配置
    check_config
    
    # 启动数据库
    start_database_docker
    
    # 启动应用
    if [ "$DOCKER_MODE" = true ]; then
        start_application "docker"
    elif [ "$LOCAL_MODE" = true ]; then
        start_application "local"
    else
        # 默认模式：询问用户
        echo ""
        read -p "选择启动方式 [1: 本地环境, 2: Docker]: " choice
        case $choice in
            1)
                start_application "local"
                ;;
            2)
                if [ "$DOCKER_AVAILABLE" = true ] && [ "$COMPOSE_AVAILABLE" = true ]; then
                    start_application "docker"
                else
                    print_error "Docker 不可用，使用本地环境启动"
                    start_application "local"
                fi
                ;;
            *)
                print_message "使用默认本地环境启动"
                start_application "local"
                ;;
        esac
    fi
}

# 运行主函数
main "$@"
