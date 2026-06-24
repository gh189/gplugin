// The greeter plugin binary. It is launched as a subprocess by the host app
// and communicates via Unix socket + gRPC using the hashicorp/go-plugin
// framework.
package main

import (
	"fmt"

	goplugin "github.com/hashicorp/go-plugin"

	"gplugin/shared"
)

// greeterImpl is the concrete implementation of the Greeter interface that
// lives inside the plugin process.
type greeterImpl struct{}

// Greet returns a friendly greeting message.
func (g *greeterImpl) Greet(name string) (string, error) {
	return fmt.Sprintf("Hello, %s! (from the plugin process 🔌)", name), nil
}

func main() {
	goplugin.Serve(&goplugin.ServeConfig{
		HandshakeConfig: shared.Handshake,
		Plugins: map[string]goplugin.Plugin{
			"greeter": &shared.GreeterGRPCPlugin{Impl: &greeterImpl{}},
		},
		GRPCServer: goplugin.DefaultGRPCServer,
	})
}
