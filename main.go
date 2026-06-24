// main is the host application. It launches the greeter plugin binary as a
// subprocess, connects to it over a Unix socket with gRPC (via
// hashicorp/go-plugin), and calls the Greet RPC.
package main

import (
	"fmt"
	"log"
	"os/exec"

	hclog "github.com/hashicorp/go-hclog"
	goplugin "github.com/hashicorp/go-plugin"

	"lplugin/shared"
)

func main() {
	logger := hclog.New(&hclog.LoggerOptions{
		Name:  "host",
		Level: hclog.Info,
	})

	// hashicorp/go-plugin manages the plugin subprocess lifecycle.
	// On Unix/macOS it automatically uses a Unix domain socket when gRPC
	// transport is selected.
	client := goplugin.NewClient(&goplugin.ClientConfig{
		HandshakeConfig:  shared.Handshake,
		Plugins:          shared.PluginMap,
		Cmd:              exec.Command("./plugin/greeter-plugin"),
		AllowedProtocols: []goplugin.Protocol{goplugin.ProtocolGRPC},
		Logger:           logger,
	})
	defer client.Kill()

	// Connect via gRPC over the Unix socket.
	rpcClient, err := client.Client()
	if err != nil {
		log.Fatalf("failed to create RPC client: %v", err)
	}

	// Request the "greeter" plugin by name.
	raw, err := rpcClient.Dispense("greeter")
	if err != nil {
		log.Fatalf("failed to dispense plugin: %v", err)
	}

	// The returned value is a *shared.GRPCClient which satisfies shared.Greeter.
	greeter := raw.(shared.Greeter)

	// Call the remote Greet method – the call travels over the Unix socket via gRPC.
	names := []string{"Alice", "Bob", "World"}
	for _, name := range names {
		msg, err := greeter.Greet(name)
		if err != nil {
			log.Fatalf("Greet(%q) failed: %v", name, err)
		}
		fmt.Printf("Response: %s\n", msg)
	}
}
