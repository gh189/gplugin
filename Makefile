.PHONY: proto proto-python build build-remote build-python build-all run run-all clean

# Regenerate Go gRPC code from proto definition
proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/greeter.proto

# Install Python deps and regenerate Python gRPC stubs from proto definition
proto-python:
	pip3 install -q grpcio grpcio-tools grpcio-health-checking
	python3 -m grpc_tools.protoc \
		-I./proto \
		--python_out=./python-plugin \
		--grpc_python_out=./python-plugin \
		proto/greeter.proto
	python3 -m grpc_tools.protoc \
		-I./python-plugin \
		--python_out=./python-plugin \
		--grpc_python_out=./python-plugin \
		python-plugin/grpc_controller.proto

# Build the local Go plugin binary and the host binary
build:
	go build -o plugin/greeter-plugin ./plugin
	go build -o host .

# Build the remote Go plugin binary
build-remote:
	go build -o remote-plugin/remote-greeter-plugin ./remote-plugin

# Install Python runtime deps (no compilation needed – Python is interpreted)
build-python:
	pip3 install -q grpcio grpcio-health-checking

# Build everything (Go local + Go remote + host; Python deps installed)
build-all: build build-remote build-python

# Build then run the host with only the local Go Unix-socket plugin
run: build
	./host

# Start the remote plugin in the background, then run the host connecting to all three.
run-all: build-all
	@echo "Starting remote plugin on :9000..."
	@./remote-plugin/remote-greeter-plugin --addr :9000 & \
	REMOTE_PID=$$! ; \
	sleep 0.3 ; \
	./host --remote-addr 127.0.0.1:9000 ; \
	kill $$REMOTE_PID 2>/dev/null || true

clean:
	rm -f plugin/greeter-plugin remote-plugin/remote-greeter-plugin host
	rm -f proto/greeter.pb.go proto/greeter_grpc.pb.go
	rm -f python-plugin/greeter_pb2.py python-plugin/greeter_pb2_grpc.py
	rm -f python-plugin/grpc_controller_pb2.py python-plugin/grpc_controller_pb2_grpc.py

