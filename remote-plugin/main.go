// remote-plugin is a standalone gRPC server that listens on a TCP port.
// It can run on a different host from the main application.
// The host connects to it via hashicorp/go-plugin's ReattachConfig (no subprocess needed).
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	proto "lplugin/proto"
	"lplugin/shared"
)

// remoteGreeterImpl is the concrete Greeter implementation for the remote plugin.
type remoteGreeterImpl struct{}

// Greet returns a greeting that identifies this as the remote plugin.
func (g *remoteGreeterImpl) Greet(name string) (string, error) {
	hostname, _ := os.Hostname()
	return fmt.Sprintf("Hello, %s! (from the REMOTE plugin 🌐 on %s)", name, hostname), nil
}

func main() {
	addr := flag.String("addr", ":9000", "TCP address to listen on (host:port)")
	flag.Parse()

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", *addr, err)
	}

	s := grpc.NewServer()

	// Register the Greeter service using the shared gRPC server wrapper.
	proto.RegisterGreeterServer(s, &shared.GRPCServer{Impl: &remoteGreeterImpl{}})

	// hashicorp/go-plugin performs a gRPC health check (service "plugin") before
	// dispensing a plugin when using ReattachConfig. Register the health server so
	// that check succeeds.
	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(s, healthSrv)
	healthSrv.SetServingStatus("plugin", healthpb.HealthCheckResponse_SERVING)
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	// Print a go-plugin compatible protocol advertisement line so that the address
	// can be shared with the host when running locally for testing.
	// Format: CORE_PROTOCOL|PLUGIN_PROTOCOL|NETWORK|ADDRESS|PROTOCOL
	fmt.Printf("1|1|tcp|%s|grpc\n", lis.Addr().String())
	log.Printf("Remote greeter plugin listening on tcp://%s\n", lis.Addr())

	// Graceful shutdown on SIGINT / SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		log.Println("Shutting down remote plugin...")
		s.GracefulStop()
	}()

	if err := s.Serve(lis); err != nil {
		log.Fatalf("gRPC server stopped with error: %v", err)
	}
}

