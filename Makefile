.PHONY: proto build run clean

# Regenerate gRPC code from proto definition
proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/greeter.proto

# Build the plugin binary and the host binary
build:
	go build -o plugin/greeter-plugin ./plugin
	go build -o host .

# Build then run the host (it launches the plugin automatically)
run: build
	./host

clean:
	rm -f plugin/greeter-plugin host

