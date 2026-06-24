# lplugin – hashicorp/go-plugin + gRPC example

A Go project that demonstrates **three plugin transports** using [hashicorp/go-plugin](https://github.com/hashicorp/go-plugin) and gRPC:

| Plugin | Language | Transport | Topology |
|---|---|---|---|
| `plugin/greeter-plugin` | Go | **Unix domain socket** | Same host, launched as subprocess |
| `remote-plugin/remote-greeter-plugin` | Go | **TCP** | Different host, pre-started independently |
| `python-plugin/greeter_plugin.py` | Python | **Unix domain socket** | Same host, launched as subprocess |

---

## Directory layout

```
lplugin/
├── proto/
│   ├── greeter.proto              # Protobuf service definition
│   ├── greeter.pb.go              # Generated message types
│   └── greeter_grpc.pb.go         # Generated gRPC stubs
├── shared/
│   └── shared.go                  # Shared interface + gRPC plugin wrappers
├── plugin/
│   └── main.go                    # Local Go plugin (subprocess, Unix socket)
├── remote-plugin/
│   └── main.go                    # Remote Go plugin (standalone TCP gRPC server)
├── python-plugin/
│   ├── greeter_plugin.py          # Python plugin (subprocess, Unix socket)
│   ├── grpc_controller.proto      # go-plugin internal controller proto (copied)
│   ├── greeter_pb2.py             # Generated – run make proto-python
│   ├── greeter_pb2_grpc.py        # Generated – run make proto-python
│   ├── grpc_controller_pb2.py     # Generated – run make proto-python
│   ├── grpc_controller_pb2_grpc.py # Generated – run make proto-python
│   └── requirements.txt           # grpcio, grpcio-tools, grpcio-health-checking
├── main.go                        # Host application (talks to all three plugins)
├── Makefile
└── go.mod
```

---

## How it works

### Local plugin (Unix socket)

```
┌─────────────────┐   Unix socket + gRPC   ┌──────────────────────────┐
│   host (main)   │ ──────────────────────► │  plugin/greeter-plugin   │
│                 │                         │  (subprocess)            │
│  NewClient(Cmd) │  greeter.Greet("Alice") │  greeterImpl.Greet(...)  │
└─────────────────┘ ◄────────────────────── └──────────────────────────┘
```

### Python plugin (Unix socket, cross-language)

```
┌─────────────────┐   Unix socket + gRPC   ┌──────────────────────────────┐
│   host (main)   │ ──────────────────────► │  python-plugin/              │
│                 │                         │  greeter_plugin.py           │
│  NewClient(Cmd) │  greeter.Greet("Alice") │  (subprocess)                │
└─────────────────┘ ◄────────────────────── └──────────────────────────────┘
```

1. The host spawns `python3 greeter_plugin.py` as a child process.
2. The Python plugin creates a temp Unix socket, starts a gRPC server, and prints the go-plugin handshake line to stdout.
3. go-plugin reads that line and dials the Unix socket.
4. The Python plugin also registers the go-plugin internal `GRPCController` service — when the host calls `client.Close()`, it sends a `Shutdown` RPC which stops the Python gRPC server cleanly (no SIGKILL needed).

### Remote plugin (TCP)

```
┌─────────────────┐         TCP + gRPC          ┌────────────────────────────────┐
│   host (main)   │ ───────────────────────────► │  remote-plugin/               │
│                 │                              │  remote-greeter-plugin        │
│  NewClient(     │  greeter.Greet("Alice")      │  (standalone, any host)       │
│   Reattach: ─── │ ──────────────────────────── │  remoteGreeterImpl.Greet(...) │
│   TCPAddr)      │ ◄──────────────────────────── └────────────────────────────────┘
└─────────────────┘
```

1. The remote plugin is started **independently** (no subprocess management).
2. The host uses `ReattachConfig{Addr: tcpAddr}` — go-plugin dials the TCP address directly.
3. The same `shared.GRPCServer` / proto types are reused on both sides.
4. Because `ReattachConfig.Test = true`, go-plugin skips the PID liveness check, allowing connections to processes on a different machine.

---

## Quick start

### Option A – local plugin only

```bash
make build
make run
```

### Option B – all three plugins

```bash
# One-time setup: install Python deps and regenerate all proto stubs
make proto-python

# Terminal 1: start the remote Go plugin
make build-all
./remote-plugin/remote-greeter-plugin --addr :9000

# Terminal 2: run the host (connects to all three plugins)
./host --remote-addr 127.0.0.1:9000
```

Or, run everything in one shot:

```bash
make run-all
```

### Remote host scenario

On the **remote machine**:
```bash
./remote-greeter-plugin --addr 0.0.0.0:9000
```

On the **host machine**:
```bash
./host --remote-addr <remote-ip>:9000
```

Expected output:
```
=== LOCAL plugin (Unix socket + gRPC) ===
  Response: Hello, Alice! (from the plugin process 🔌)
  Response: Hello, Bob! (from the plugin process 🔌)
  Response: Hello, World! (from the plugin process 🔌)

=== REMOTE plugin (TCP + gRPC → 127.0.0.1:9000) ===
  Response: Hello, Alice! (from the REMOTE plugin 🌐 on your-hostname)
  Response: Hello, Bob! (from the REMOTE plugin 🌐 on your-hostname)
  Response: Hello, World! (from the REMOTE plugin 🌐 on your-hostname)

=== PYTHON plugin (Unix socket + gRPC) ===
  Response: Hello, Alice! (from the Python plugin 🐍 on your-hostname)
  Response: Hello, Bob! (from the Python plugin 🐍 on your-hostname)
  Response: Hello, World! (from the Python plugin 🐍 on your-hostname)
```

---

## Adding a new RPC

1. Add the RPC to `proto/greeter.proto`.
2. Run `make proto` (Go) and `make proto-python` (Python) to regenerate stubs.
3. Add the method to the `Greeter` interface in `shared/shared.go`.
4. Implement it in `shared.GRPCClient` (host side) and `shared.GRPCServer` (plugin side).
5. Implement it in `plugin/main.go`'s `greeterImpl`, `remote-plugin/main.go`'s `remoteGreeterImpl`, and `python-plugin/greeter_plugin.py`'s `GreeterServicer`.
