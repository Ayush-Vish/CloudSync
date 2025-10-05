.PHONY: all proto build-master run-master build-agent run-agent frontend clean

# Default: generate proto + build all
all: proto build-master build-agent

# -------------------
# Proto generation
# -------------------
proto:
	@echo ">> Generating gRPC code"
	protoc --go_out=. --go-grpc_out=. proto/cloudsync.proto

# -------------------
# Master server
# -------------------
build-master:
	@echo ">> Building master server..."
	@$(MAKE) -C master build

run-master:
	@echo ">> Running master server..."
	@$(MAKE) -C master run

# -------------------
# Agent client
# -------------------
build-agent:
	@echo ">> Building agent client..."
	@$(MAKE) -C agent build

run-agent:
	@echo ">> Running agent client..."
	# THIS IS THE CORRECTED LINE: It captures arguments and passes them.
	@$(MAKE) -C agent run ARGS="$(filter-out $@,$(MAKECMDGOALS))"

# -------------------
# Frontend (optional)
# -------------------
frontend:
	@echo ">> Frontend commands..."
	@$(MAKE) -C frontend

# -------------------
# Clean everything
# -------------------
clean:
	@echo ">> Cleaning all build files..."
	@rm -rf bin/
	@$(MAKE) -C master clean
	@$(MAKE) -C agent clean
	@$(MAKE) -C frontend clean


