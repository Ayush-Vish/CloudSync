BINARY=cloudsync-master
CMD=cmd/server/main.go
OUT=../bin/$(BINARY)

.PHONY: build run clean

build:
	@echo ">> Building master..."
	@go build -o $(OUT) $(CMD)

run: build
	@echo ">> Running master..."
	@$(OUT)

clean:
	@echo ">> Cleaning master build"
	@rm -f $(OUT)
