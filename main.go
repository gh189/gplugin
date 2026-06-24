// main is the host application. It demonstrates two plugin transports:
//
//  1. LOCAL plugin  – launched as a subprocess, communicates over a Unix domain
//     socket via gRPC (managed by hashicorp/go-plugin).
//  2. REMOTE plugin – a separately-started TCP gRPC server; the host connects
//     using go-plugin's ReattachConfig so no subprocess is spawned.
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
}
