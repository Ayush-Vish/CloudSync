BINARY_NAME=cloudsync-agent
OUT=../bin/$(BINARY_NAME)
CMD=./cmd/agent/main.go

# Define ARGS. This allows passing commands like 'register' from the root Makefile.
# If no ARGS are provided, it will default to 'start'.
ARGS ?= start

.PHONY: build run clean

build:
	@echo ">> Building agent CLI..."
	@go build -o $(OUT) $(CMD)

run: build
	@echo ">> Running agent (CLI)..."
	@$(OUT) $(ARGS)

clean:
	@echo ">> Cleaning agent build..."
	@rm -f $(OUT)

