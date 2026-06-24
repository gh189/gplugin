// Package shared contains the interface and plugin glue code used by both
// the host application and the plugin binary.
package shared

import (
	"context"

	goplugin "github.com/hashicorp/go-plugin"
	"google.golang.org/grpc"

	proto "lplugin/proto"
)

// Handshake is a common handshake that is shared between the host and plugins.
// It prevents the host from accidentally starting a non-plugin process and
// ensures both sides are speaking the same protocol.
var Handshake = goplugin.HandshakeConfig{
	ProtocolVersion:  1,
	MagicCookieKey:   "GREETER_PLUGIN",
	MagicCookieValue: "hello",
}

// PluginMap is the map of plugins that the host can request.
var PluginMap = map[string]goplugin.Plugin{
	"greeter": &GreeterGRPCPlugin{},
}

// Greeter is the interface that the plugin must implement.
type Greeter interface {
	Greet(name string) (string, error)
}

// GreeterGRPCPlugin is the implementation of plugin.GRPCPlugin so we can
// serve/consume this plugin over gRPC.
type GreeterGRPCPlugin struct {
	// Embed the no-op net/rpc stubs so we satisfy the plugin.Plugin interface
	// without implementing legacy net/rpc support.
	goplugin.NetRPCUnsupportedPlugin

	// Concrete implementation provided to plugins written in Go.
	Impl Greeter
}

// GRPCServer registers the gRPC server implementation with the given registrar.
func (p *GreeterGRPCPlugin) GRPCServer(broker *goplugin.GRPCBroker, s *grpc.Server) error {
	proto.RegisterGreeterServer(s, &GRPCServer{Impl: p.Impl})
	return nil
}

// GRPCClient returns the gRPC client that the host uses to call the plugin.
func (p *GreeterGRPCPlugin) GRPCClient(ctx context.Context, broker *goplugin.GRPCBroker, c *grpc.ClientConn) (interface{}, error) {
	return &GRPCClient{client: proto.NewGreeterClient(c)}, nil
}

// GRPCClient implements the Greeter interface on the host side, forwarding
// calls over gRPC to the plugin.
type GRPCClient struct {
	client proto.GreeterClient
}

// Greet calls the plugin's Greet RPC method.
func (c *GRPCClient) Greet(name string) (string, error) {
	resp, err := c.client.Greet(context.Background(), &proto.GreetRequest{Name: name})
	if err != nil {
		return "", err
	}
	return resp.Message, nil
}

// GRPCServer implements the proto.GreeterServer interface on the plugin side,
// delegating to the concrete Greeter implementation.
type GRPCServer struct {
	// This is the real implementation
	Impl Greeter
	proto.UnimplementedGreeterServer
}

// Greet handles the gRPC Greet call on the plugin side.
func (s *GRPCServer) Greet(ctx context.Context, req *proto.GreetRequest) (*proto.GreetResponse, error) {
	msg, err := s.Impl.Greet(req.Name)
	if err != nil {
		return nil, err
	}
	return &proto.GreetResponse{Message: msg}, nil
}

