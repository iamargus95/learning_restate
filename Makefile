GO ?= go
GOFILES := $(shell find cmd internal test -type f -name '*.go' 2>/dev/null)

.PHONY: fmt fmt-check vet test test-contract test-integration build run infra-up infra-down \
	setup-local publish-event build-lambdas package-lambdas clean \
	build-InventoryFunction build-OrderFunction build-PaymentFunction

fmt:
	gofmt -w $(GOFILES)

fmt-check:
	test -z "$$(gofmt -l $(GOFILES))"

vet:
	$(GO) vet ./...

test: fmt-check vet
	$(GO) test ./...

test-contract:
	$(GO) test ./internal/contracts

test-integration:
	./scripts/test-integration.sh

build:
	$(GO) build ./cmd/local

run:
	$(GO) run ./cmd/local

infra-up:
	docker compose up -d --wait

infra-down:
	docker compose down

setup-local:
	docker compose exec -T redpanda rpk topic create orders.submitted.v1 --if-not-exists
	$(GO) run ./cmd/local-setup

publish-event:
	$(GO) run ./cmd/event-publisher

build-lambdas:
	mkdir -p build/inventory build/order build/payment
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -o build/inventory/bootstrap ./cmd/inventory-lambda
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -o build/order/bootstrap ./cmd/order-lambda
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -o build/payment/bootstrap ./cmd/payment-lambda

package-lambdas: build-lambdas
	mkdir -p dist
	cd build/inventory && zip -q ../../dist/inventory.zip bootstrap
	cd build/order && zip -q ../../dist/order.zip bootstrap
	cd build/payment && zip -q ../../dist/payment.zip bootstrap

build-InventoryFunction:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -o $(ARTIFACTS_DIR)/bootstrap ./cmd/inventory-lambda

build-OrderFunction:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -o $(ARTIFACTS_DIR)/bootstrap ./cmd/order-lambda

build-PaymentFunction:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -o $(ARTIFACTS_DIR)/bootstrap ./cmd/payment-lambda

clean:
	rm -rf build dist .aws-sam local
