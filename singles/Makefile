.PHONY: help install env-init run query query-payment-request query-cart-mandate query-flow-id

install:
	@npm install

env-init:
	@if [ ! -f ./.env ]; then \
		cp ./.env.example ./.env; \
		echo "已复制 .env 到 sdks/singles/.env"; \
	else \
		echo "已存在 sdks/singles/.env，跳过复制"; \
	fi

run:
	@npx tsx cart-mandate-paylink.ts

# 查询测试（注意：make 会把 --xxx= 当成 make 的选项，必须用变量或 ARGS= 传参）
# 通用: make query ARGS="--payment-request-id=REQ-xxx"
query:
	@npx tsx query-payments.ts $(ARGS)

# 单付：按 payment_request_id 查询，例: make query-payment-request PAYMENT_REQUEST_ID="YOUR_PAYMENT_REQUEST_ID_DEMO_xxx"
query-payment-request:
	@npx tsx query-payments.ts --payment-request-id="$(PAYMENT_REQUEST_ID)"

# 单付：按 cart_mandate_id 查询，例: make query-cart-mandate CART_MANDATE_ID="ORDER-xxx"
query-cart-mandate:
	@npx tsx query-payments.ts --cart-mandate-id="$(CART_MANDATE_ID)"

# 单付：按 flow_id 查询，例: make query-flow-id FLOW_ID="flow-uuid"
query-flow-id:
	@npx tsx query-payments.ts --flow-id="$(FLOW_ID)"

# 多付：可复用订单查询，例: make query ARGS="--reusable --cart-mandate-id=ORDER-xxx"

help:
	@echo "可用命令:"
	@echo "  make install   - 在当前 singles 目录安装依赖"
	@echo "  make env-init  - 复制 singles/.env.example 到 singles/.env"
	@echo "  make run       - 运行 cart-mandate-paylink.ts（创建多笔订单）"
	@echo "  make query     - 查询测试，传参用 ARGS=，例如: make query ARGS='--payment-request-id=REQ-xxx'"
	@echo "  make query-payment-request PAYMENT_REQUEST_ID=xxx - 单付按 payment_request_id 查询"
	@echo "  make query-cart-mandate CART_MANDATE_ID=xxx - 单付按 cart_mandate_id 查询"
	@echo "  make query-flow-id FLOW_ID=xxx - 单付按 flow_id 查询"
	@echo "  make help      - 显示帮助信息"
