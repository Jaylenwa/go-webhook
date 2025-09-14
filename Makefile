# Go Webhook 项目 Makefile

# 变量定义
BINARY_NAME=go-webhook
BINARY_UNIX=$(BINARY_NAME)_unix
BUILD_DIR=build
MAIN_FILE=main.go

# Go 相关变量
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_WINDOWS=$(BINARY_NAME).exe

# 版本信息
VERSION=$(shell git describe --tags --always --dirty)
BUILD_TIME=$(shell date +%FT%T%z)
LDFLAGS=-ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}"

# 默认目标
.DEFAULT_GOAL := build

# 构建应用
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_FILE)
	@echo "Build completed: $(BUILD_DIR)/$(BINARY_NAME)"

# 清理构建文件
.PHONY: clean
clean:
	@echo "Cleaning build files..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	@echo "Clean completed"

# 运行测试
.PHONY: test
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...
	@echo "Tests completed"

# 运行测试并显示覆盖率
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# 下载依赖
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	@echo "Dependencies downloaded"

# 整理依赖
.PHONY: tidy
tidy:
	@echo "Tidying dependencies..."
	$(GOMOD) tidy
	@echo "Dependencies tidied"

# 验证依赖
.PHONY: verify
verify:
	@echo "Verifying dependencies..."
	$(GOMOD) verify
	@echo "Dependencies verified"

# 运行应用
.PHONY: run
run:
	@echo "Running $(BINARY_NAME)..."
	$(GOCMD) run $(MAIN_FILE)

# 开发模式运行（自动重载）
.PHONY: dev
dev:
	@echo "Running in development mode..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air not found, installing..."; \
		go install github.com/cosmtrek/air@latest; \
		air; \
	fi

# 构建多平台版本
.PHONY: build-all
build-all: clean
	@echo "Building for multiple platforms..."
	mkdir -p $(BUILD_DIR)
	
	# Linux
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_UNIX) $(MAIN_FILE)
	
	# Windows
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_WINDOWS) $(MAIN_FILE)
	
	# macOS
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)_darwin $(MAIN_FILE)
	
	@echo "Multi-platform build completed"

# 构建Docker镜像
.PHONY: docker-build
docker-build:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME):$(VERSION) .
	docker tag $(BINARY_NAME):$(VERSION) $(BINARY_NAME):latest
	@echo "Docker image built: $(BINARY_NAME):$(VERSION)"

# 运行Docker容器
.PHONY: docker-run
docker-run:
	@echo "Running Docker container..."
	docker run -d --name $(BINARY_NAME) -p 8080:8080 $(BINARY_NAME):latest

# 停止Docker容器
.PHONY: docker-stop
docker-stop:
	@echo "Stopping Docker container..."
	docker stop $(BINARY_NAME) || true
	docker rm $(BINARY_NAME) || true

# 使用Docker Compose启动
.PHONY: up
up:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

# 停止Docker Compose服务
.PHONY: down
down:
	@echo "Stopping services with Docker Compose..."
	docker-compose down

# 查看Docker Compose日志
.PHONY: logs
logs:
	@echo "Showing Docker Compose logs..."
	docker-compose logs -f

# 格式化代码
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	$(GOCMD) fmt ./...
	@echo "Code formatted"

# 代码静态分析
.PHONY: lint
lint:
	@echo "Running linter..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found, installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi

# 生成API文档
.PHONY: docs
docs:
	@echo "Generating API documentation..."
	@if command -v swag > /dev/null; then \
		swag init -g $(MAIN_FILE); \
	else \
		echo "swag not found, installing..."; \
		go install github.com/swaggo/swag/cmd/swag@latest; \
		swag init -g $(MAIN_FILE); \
	fi

# 数据库迁移
.PHONY: migrate
migrate:
	@echo "Running database migrations..."
	$(GOCMD) run $(MAIN_FILE) migrate

# 数据库回滚
.PHONY: rollback
rollback:
	@echo "Rolling back database migrations..."
	$(GOCMD) run $(MAIN_FILE) rollback

# 安装开发工具
.PHONY: install-tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	@echo "Development tools installed"

# 显示帮助信息
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  clean          - Clean build files"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage"
	@echo "  deps           - Download dependencies"
	@echo "  tidy           - Tidy dependencies"
	@echo "  verify         - Verify dependencies"
	@echo "  run            - Run the application"
	@echo "  dev            - Run in development mode with auto-reload"
	@echo "  build-all      - Build for multiple platforms"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  docker-stop    - Stop Docker container"
	@echo "  up             - Start services with Docker Compose"
	@echo "  down           - Stop Docker Compose services"
	@echo "  logs           - Show Docker Compose logs"
	@echo "  fmt            - Format code"
	@echo "  lint           - Run linter"
	@echo "  docs           - Generate API documentation"
	@echo "  migrate        - Run database migrations"
	@echo "  rollback       - Rollback database migrations"
	@echo "  install-tools  - Install development tools"
	@echo "  help           - Show this help message"

# 创建构建目录
$(BUILD_DIR):
	mkdir -p $(BUILD_DIR)
