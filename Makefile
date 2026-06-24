.PHONY: proto build build-remote run run-remote clean

# Regenerate gRPC code from proto definition
proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/greeter.proto

# Build the local plugin binary and the host binary
build:
	go build -o plugin/greeter-plugin ./plugin
	go build -o host .

# Build the remote plugin binary
build-remote:
	go build -o remote-plugin/remote-greeter-plugin ./remote-plugin

# Build everything (local plugin + remote plugin + host)
build-all: build build-remote

# Build then run the host with only the local Unix-socket plugin
run: build
	./host

# Run the remote plugin in the background, then run the host connecting to both.
# The remote plugin is killed automatically when the host exits.
run-all: build-all
	@echo "Starting remote plugin on :9000..."
	./remote-plugin/remote-greeter-plugin --addr :9000 &
	@REMOTE_PID=$$! ; \
	sleep 0.3 ; \
	./host --remote-addr 127.0.0.1:9000 ; \
	kill $$REMOTE_PID 2>/dev/null || true

clean:
	rm -f plugin/greeter-plugin remote-plugin/remote-greeter-plugin host

