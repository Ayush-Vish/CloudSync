# Makefile for CloudSync

.PHONY: all proto agent master clean

# Default target
all: agent master

# Generate protobuf code
proto:
	@echo "Generating protobuf code..."
	@protoc --go_out=. --go_opt=paths=source_relative \
		   --go-grpc_out=. --go-grpc_opt=paths=source_relative \
		   proto/cloudsync.proto

# Build the agent binary
agent: proto
	@echo "Building agent..."
	@go build -o bin/agent agent/main.go

# Build the master binary
master: proto
	@echo "Building master..."
	@go build -o bin/master master/main.go

# Clean up build artifacts
clean:
	@echo "Cleaning up..."
	@rm -f bin/agent bin/master
	@rm -f proto/*.pb.go
	@rm -f proto/*.pb.gw.go

# Run all components
run:
	@echo "Running all components..."
	@make master &
	@make agent

# Stop all running components
stop:
	@echo "Stopping all components..."
	@pkill -f "bin/master"
	@pkill -f "bin/agent"
