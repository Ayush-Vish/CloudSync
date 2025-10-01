BINARY=cloudsync-agent
CMD=main.go
OUT=../bin/$(BINARY)

.PHONY: build run clean

build:
	@echo ">> Building agent..."
	@go build -o $(OUT) $(CMD)

run: build
	@echo ">> Running agent (as gRPC client)..."
	@$(OUT)

clean:
	@echo ">> Cleaning agent build"
	@rm -f $(OUT)
