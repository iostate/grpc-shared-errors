.PHONY: generate go-deps server client demo

generate:
	buf generate

go-deps:
	go mod tidy

server:
	go run ./cmd/server

client:
	cd ts && npm run client

demo: generate go-deps
	@echo "Starting server in background..."
	@go run ./cmd/server & echo $$! > /tmp/grpc-shared-errors.pid
	@sleep 1
	@cd ts && npm run client || true
	@kill $$(cat /tmp/grpc-shared-errors.pid) 2>/dev/null || true
	@rm -f /tmp/grpc-shared-errors.pid
