# lplugin – hashicorp/go-plugin + gRPC example

A minimal Go project that shows how a **host application** and a **plugin** running as a separate process can communicate over a **Unix domain socket** using **gRPC** and the [hashicorp/go-plugin](https://github.com/hashicorp/go-plugin) framework.

---

## Directory layout

```
lplugin/
├── proto/
│   ├── greeter.proto          # Protobuf service definition
│   ├── greeter.pb.go          # Generated message types
│   └── greeter_grpc.pb.go     # Generated gRPC stubs
├── shared/
│   └── shared.go              # Shared interface + gRPC plugin wrappers
├── plugin/
│   └── main.go                # Plugin binary (subprocess)
├── main.go                    # Host application
├── Makefile
└── go.mod
```

---

## How it works

```
┌──────────────────────────────┐          Unix socket + gRPC          ┌────────────────────────────────┐
│        host  (main.go)       │ ──────────────────────────────────►  │  plugin/greeter-plugin (subprocess) │
│                              │                                       │                                │
│  plugin.NewClient(...)       │   proto.Greeter/Greet RPC call        │  plugin.Serve(...)             │
│  greeter.Greet("Alice")  ───►│──────────────────────────────────────►│  greeterImpl.Greet("Alice")    │
│                              │◄──────────────────────────────────────│  → "Hello, Alice! 🔌"          │
└──────────────────────────────┘                                       └────────────────────────────────┘
```

1. The **host** compiles and launches `plugin/greeter-plugin` as a child process.
2. `hashicorp/go-plugin` negotiates a **Unix socket** path over the plugin's stdout (the "cookie" handshake).
3. The host dials the socket and wraps it in a **gRPC client** (`shared.GRPCClient`).
4. Every call to `greeter.Greet(name)` is serialised as a protobuf message, sent over the socket, and handled by `shared.GRPCServer` → `greeterImpl` inside the plugin process.

---

## Quick start

```bash
# 1. (Optional) Regenerate proto code after editing proto/greeter.proto
make proto

# 2. Build both binaries
make build

# 3. Run
make run
```

Expected output:
```
Response: Hello, Alice! (from the plugin process 🔌)
Response: Hello, Bob! (from the plugin process 🔌)
Response: Hello, World! (from the plugin process 🔌)
```

---

## Adding a new RPC

1. Add the RPC to `proto/greeter.proto`.
2. Run `make proto` to regenerate.
3. Add the method to the `Greeter` interface in `shared/shared.go`.
4. Implement it in `shared.GRPCClient` (host side) and `shared.GRPCServer` (plugin side).
5. Implement it in `plugin/main.go`'s `greeterImpl`.

