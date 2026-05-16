.PHONY: build run test clean deploy dev

# 开发环境
dev:
	go run main.go

# 编译
build:
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o bin/main .

# 运行
run: build
	./bin/main

# 测试
test:
	go test -v -cover ./...

# 清理
clean:
	rm -rf bin/
	rm -rf uploads/*

# Docker开发环境
docker-dev:
	docker-compose up -d

# Docker生产环境
docker-prod:
	docker-compose -f docker-compose.prod.yml up -d

# 数据库迁移
migrate:
	psql -U postgres -d provincial_eval -f migrations/001_init.sql

# 种子数据
seed:
	@echo "请运行: bash scripts/seed.sh 或 .\scripts\seed.ps1"

# 格式化代码
fmt:
	go fmt ./...

# 代码检查
lint:
	golangci-lint run ./...

# 依赖整理
tidy:
	go mod tidy

# 帮助
help:
	@echo "可用命令:"
	@echo "  make dev        - 开发环境运行"
	@echo "  make build      - 编译二进制"
	@echo "  make run        - 编译并运行"
	@echo "  make test       - 运行测试"
	@echo "  make clean      - 清理构建产物"
	@echo "  make docker-dev - 启动开发Docker环境"
	@echo "  make docker-prod- 启动生产Docker环境"
	@echo "  make migrate    - 运行数据库迁移"
	@echo "  make seed       - 初始化测试数据"
	@echo "  make fmt        - 格式化代码"
	@echo "  make lint       - 代码检查"
	@echo "  make tidy       - 整理依赖"
