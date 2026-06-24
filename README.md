# lplugin – hashicorp/go-plugin + gRPC example

A Go project that demonstrates **two plugin transports** using [hashicorp/go-plugin](https://github.com/hashicorp/go-plugin) and gRPC:

| Plugin | Transport | Topology |
|---|---|---|
| `plugin/greeter-plugin` | **Unix domain socket** | Same host, launched as subprocess |
| `remote-plugin/remote-greeter-plugin` | **TCP** | Different host (or same host for testing), pre-started independently |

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
│   └── main.go                    # Local plugin binary (subprocess, Unix socket)
├── remote-plugin/
│   └── main.go                    # Remote plugin binary (standalone TCP gRPC server)
├── main.go                        # Host application (talks to both plugins)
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

1. The host spawns `plugin/greeter-plugin` as a child process.
2. hashicorp/go-plugin negotiates a **Unix domain socket** path via stdout.
3. Every `Greet` call is serialised as protobuf and sent over the socket.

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

### Option B – both plugins (local Unix socket + remote TCP)

```bash
# Terminal 1: start the remote plugin
make build-all
./remote-plugin/remote-greeter-plugin --addr :9000

# Terminal 2: run the host (connects to both plugins)
./host --remote-addr 127.0.0.1:9000
```

Or, run both in one command:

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
```

---

## Adding a new RPC

1. Add the RPC to `proto/greeter.proto`.
2. Run `make proto` to regenerate.
3. Add the method to the `Greeter` interface in `shared/shared.go`.
4. Implement it in `shared.GRPCClient` (host side) and `shared.GRPCServer` (plugin side).
5. Implement it in `plugin/main.go`'s `greeterImpl` and `remote-plugin/main.go`'s `remoteGreeterImpl`.
