# Suricata-API 重构版本 Makefile

# 变量定义
APP_NAME = suricata-api-refactored
MAIN_FILE = main_refactored.go
BUILD_DIR = ./build
GO_VERSION = 1.21.5

# 默认目标
.PHONY: all
all: clean deps build

# 安装依赖
.PHONY: deps
deps:
	@echo "安装Go依赖..."
	go mod download
	go mod tidy

# 构建应用
.PHONY: build
build:
	@echo "构建应用..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_FILE)
	@echo "✅ 构建完成: $(BUILD_DIR)/$(APP_NAME)"

# 运行应用
.PHONY: run
run: build
	@echo "启动应用..."
	$(BUILD_DIR)/$(APP_NAME)

# 检查Go版本
.PHONY: check-go
check-go:
	@which go > /dev/null || (echo "❌ Go未安装" && exit 1)
	@echo "✅ Go版本: $$(go version)"

# 测试API
.PHONY: test-api
test-api:
	@echo "测试基础API..."
	@curl -s http://localhost:8080/api/health | jq . || echo "健康检查API测试"
	@echo ""
	@echo "测试认证API..."
	@curl -s -H "X-Auth-Token: suricata-api-token" http://localhost:8080/api/node/info | jq . || echo "节点信息API测试"

# 清理构建文件
.PHONY: clean
clean:
	@echo "清理构建文件..."
	rm -rf $(BUILD_DIR)
	rm -f $(APP_NAME)

# 格式化代码
.PHONY: fmt
fmt:
	go fmt ./...

# 检查代码
.PHONY: vet
vet:
	go vet ./...

# 完整检查
.PHONY: check
check: fmt vet
	@echo "✅ 代码检查完成"

# 显示帮助
.PHONY: help
help:
	@echo "可用命令："
	@echo "  make build    - 构建应用"
	@echo "  make run      - 构建并运行应用"
	@echo "  make clean    - 清理构建文件"
	@echo "  make deps     - 安装依赖"
	@echo "  make check    - 代码检查和格式化"
	@echo "  make test-api - 测试API接口"
	@echo "  make help     - 显示此帮助"

# 开发环境设置
.PHONY: dev-setup
dev-setup: check-go deps
	@echo "✅ 开发环境设置完成"