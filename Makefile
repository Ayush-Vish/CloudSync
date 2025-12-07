.PHONY: all proto build-master run-master build-agent run-agent frontend clean

all: proto build-master build-agent

proto:
	@echo ">> Generating gRPC code"
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/cloudsync.proto

build-master:
	@echo ">> Building master (checking compile)..."
	go build ./master/cmd/server

run-master:
	@echo ">> Running master server..."
	go run ./master/cmd/server

build-agent:
	@echo ">> Building agent (checking compile)..."
	go build ./agent/cmd/agent

run-agent:
	@echo ">> Running agent..."
	go run ./agent/cmd/agent $(ARGS)

frontend:
	@echo ">> Running frontend..."
	@$(MAKE) -C frontend

clean:
	@echo ">> Cleaning build artifacts..."
	@go clean ./...
