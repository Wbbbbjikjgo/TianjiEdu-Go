# 天机学堂 Go 版本 Makefile

.PHONY: build clean run-gateway run-user run-course run-aigc run-search run-message run-trade run-learning run-remark run-media run-exam run-pay run-promotion run-auth run-data init-all init-mongo init-es

# Go 参数
GO=go
BUILD_DIR=build
APP_DIR=app

# 所有服务列表
SERVICES=gateway user course aigc search message trade learning remark media exam pay promotion auth data

# 编译所有服务
build:
	@echo "编译所有服务..."
	@for svc in $(SERVICES); do \
		echo "编译 $$svc..."; \
		$(GO) build -o $(BUILD_DIR)/$$svc ./app/$$svc; \
	done
	@echo "编译完成"

# 清理编译产物
clean:
	@echo "清理编译产物..."
	@rm -rf $(BUILD_DIR)
	@echo "清理完成"

# 运行网关
run-gateway:
	$(GO) run ./app/gateway

# 运行各服务
run-user:
	$(GO) run ./app/user/api

run-course:
	$(GO) run ./app/course/api

run-aigc:
	$(GO) run ./app/aigc/api

run-search:
	$(GO) run ./app/search/api

run-message:
	$(GO) run ./app/message/api

run-trade:
	$(GO) run ./app/trade/api

run-learning:
	$(GO) run ./app/learning/api

run-remark:
	$(GO) run ./app/remark/api

run-media:
	$(GO) run ./app/media/api

run-exam:
	$(GO) run ./app/exam/api

run-pay:
	$(GO) run ./app/pay/api

run-promotion:
	$(GO) run ./app/promotion/api

run-auth:
	$(GO) run ./app/auth/api

run-data:
	$(GO) run ./app/data/api

# 初始化所有基础设施
init-all: init-mongo init-es
	@echo "所有基础设施初始化完成"

# 初始化MongoDB
init-mongo:
	@echo "初始化MongoDB..."
	$(GO) run ./scripts/init_mongodb.go

# 初始化ES索引
init-es:
	@echo "初始化ES索引..."
	$(GO) run ./scripts/init_elasticsearch.go
