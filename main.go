// main is the host application. It demonstrates three plugin transports:
//
//  1. LOCAL Go plugin     – subprocess, Unix domain socket + gRPC.
//  2. REMOTE Go plugin    – pre-started TCP gRPC server, ReattachConfig.
//  3. LOCAL Python plugin – subprocess, Unix domain socket + gRPC (cross-lang).
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os/exec"

	hclog "github.com/hashicorp/go-hclog"
	goplugin "github.com/hashicorp/go-plugin"

	"lplugin/shared"
)

func main() {
	remoteAddr := flag.String("remote-addr", "127.0.0.1:9000",
		"Address of the remote greeter plugin (host:port). "+
			"Start remote-plugin/remote-greeter-plugin before running the host.")
	flag.Parse()

	logger := hclog.New(&hclog.LoggerOptions{
		Name:  "host",
		Level: hclog.Info,
	})

	names := []string{"Alice", "Bob", "World"}

	// ─── LOCAL plugin (Unix socket) ──────────────────────────────────────────
	fmt.Println("=== LOCAL plugin (Unix socket + gRPC) ===")

	// hashicorp/go-plugin manages the plugin subprocess lifecycle.
	// On Unix/macOS it automatically uses a Unix domain socket when gRPC
	// transport is selected.
	localClient := goplugin.NewClient(&goplugin.ClientConfig{
		HandshakeConfig:  shared.Handshake,
		Plugins:          shared.PluginMap,
		Cmd:              exec.Command("./plugin/greeter-plugin"),
		AllowedProtocols: []goplugin.Protocol{goplugin.ProtocolGRPC},
		Logger:           logger,
	})
	defer localClient.Kill()

	localRPC, err := localClient.Client()
	if err != nil {
		log.Fatalf("local: failed to create RPC client: %v", err)
	}

	localRaw, err := localRPC.Dispense("greeter")
	if err != nil {
		log.Fatalf("local: failed to dispense plugin: %v", err)
	}

	localGreeter := localRaw.(shared.Greeter)
	for _, name := range names {
		msg, err := localGreeter.Greet(name)
		if err != nil {
			log.Fatalf("local: Greet(%q) failed: %v", name, err)
		}
		fmt.Printf("  Response: %s\n", msg)
	}

	// ─── REMOTE plugin (TCP) ─────────────────────────────────────────────────
	fmt.Printf("\n=== REMOTE plugin (TCP + gRPC → %s) ===\n", *remoteAddr)

	tcpAddr, err := net.ResolveTCPAddr("tcp", *remoteAddr)
	if err != nil {
		log.Fatalf("remote: invalid address %q: %v", *remoteAddr, err)
	}

	// ReattachConfig tells go-plugin to dial an already-running plugin instead
	// of spawning a subprocess. Test:true skips the PID liveness check so we
	// can connect to a process on a different host.
	remoteClient := goplugin.NewClient(&goplugin.ClientConfig{
		HandshakeConfig: shared.Handshake,
		Plugins:         shared.PluginMap,
		Reattach: &goplugin.ReattachConfig{
			Protocol:        goplugin.ProtocolGRPC,
			ProtocolVersion: int(shared.Handshake.ProtocolVersion),
			Addr:            tcpAddr,
			Test:            true, // skip PID check — process may be on a remote host
		},
		AllowedProtocols: []goplugin.Protocol{goplugin.ProtocolGRPC},
		Logger:           logger,
	})
	defer remoteClient.Kill()

	remoteRPC, err := remoteClient.Client()
	if err != nil {
		log.Fatalf("remote: failed to create RPC client: %v", err)
	}

	remoteRaw, err := remoteRPC.Dispense("greeter")
	if err != nil {
		log.Fatalf("remote: failed to dispense plugin: %v", err)
	}

	remoteGreeter := remoteRaw.(shared.Greeter)
	for _, name := range names {
		msg, err := remoteGreeter.Greet(name)
		if err != nil {
			log.Fatalf("remote: Greet(%q) failed: %v", name, err)
		}
		fmt.Printf("  Response: %s\n", msg)
	}

	// ─── PYTHON plugin (Unix socket) ─────────────────────────────────────────
	// The Python plugin is a subprocess just like the Go local plugin.
	// go-plugin launches it, reads the handshake line from its stdout, then
	// dials the Unix socket that the Python gRPC server is listening on.
	fmt.Println("\n=== PYTHON plugin (Unix socket + gRPC) ===")

	// Run  python3 -u greeter_plugin.py  from inside python-plugin/ so that
	// the generated greeter_pb2 / greeter_pb2_grpc modules are on sys.path.
	pythonCmd := exec.Command("python3", "-u", "greeter_plugin.py")
	pythonCmd.Dir = "python-plugin"

	pythonClient := goplugin.NewClient(&goplugin.ClientConfig{
		HandshakeConfig:  shared.Handshake,
		Plugins:          shared.PluginMap,
		Cmd:              pythonCmd,
		AllowedProtocols: []goplugin.Protocol{goplugin.ProtocolGRPC},
		Logger:           logger,
	})
	defer pythonClient.Kill()

	pythonRPC, err := pythonClient.Client()
	if err != nil {
		log.Fatalf("python: failed to create RPC client: %v", err)
	}

	pythonRaw, err := pythonRPC.Dispense("greeter")
	if err != nil {
		log.Fatalf("python: failed to dispense plugin: %v", err)
	}

	pythonGreeter := pythonRaw.(shared.Greeter)
	for _, name := range names {
		msg, err := pythonGreeter.Greet(name)
		if err != nil {
			log.Fatalf("python: Greet(%q) failed: %v", name, err)
		}
		fmt.Printf("  Response: %s\n", msg)
	}
}
