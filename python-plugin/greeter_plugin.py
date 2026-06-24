#!/usr/bin/env python3
"""
greeter_plugin.py – Python implementation of the Greeter gRPC plugin.

Protocol contract with the Go host (hashicorp/go-plugin):
  1. The host launches this script as a subprocess.
  2. It sets the magic-cookie env var  GREETER_PLUGIN=hello.
  3. This script creates a Unix-domain socket, starts a gRPC server on it,
     then writes a single handshake line to stdout:
         CORE_PROTOCOL|PLUGIN_PROTOCOL|NETWORK|ADDRESS|PROTOCOL
     e.g.  1|1|unix|/tmp/go-plugin-python-abc123.sock|grpc
  4. go-plugin reads that line, dials the socket, runs the health check,
     and then calls the Greeter/Greet RPC through the shared proto stubs.
"""

import os
import sys
import signal
import socket
import tempfile
import concurrent.futures

import grpc
from grpc_health.v1 import health
from grpc_health.v1 import health_pb2
from grpc_health.v1 import health_pb2_grpc

# greeter_pb2 / greeter_pb2_grpc are generated from proto/greeter.proto
# and placed in this directory via  make proto-python.
import greeter_pb2
import greeter_pb2_grpc
import grpc_controller_pb2
import grpc_controller_pb2_grpc


# ── Greeter service implementation ──────────────────────────────────────────

class GreeterServicer(greeter_pb2_grpc.GreeterServicer):
    """Concrete Greeter implementation that lives inside the Python plugin."""

    def Greet(self, request: greeter_pb2.GreetRequest, context) -> greeter_pb2.GreetResponse:
        hostname = socket.gethostname()
        msg = f"Hello, {request.name}! (from the Python plugin 🐍 on {hostname})"
        return greeter_pb2.GreetResponse(message=msg)


# ── GRPCController service ───────────────────────────────────────────────────

class GRPCControllerServicer(grpc_controller_pb2_grpc.GRPCControllerServicer):
    """
    Implements the go-plugin internal GRPCController service.
    The host calls Shutdown() inside client.Close() to trigger a graceful stop
    of the plugin server — this is what allows the plugin process to exit
    cleanly without waiting for SIGKILL.
    """

    def __init__(self, server: grpc.Server) -> None:
        self._server = server

    def Shutdown(self, request, context) -> grpc_controller_pb2.Empty:
        # Stop the server immediately; this unblocks wait_for_termination().
        self._server.stop(grace=0)
        return grpc_controller_pb2.Empty()


# ── go-plugin handshake ──────────────────────────────────────────────────────

def check_magic_cookie() -> None:
    """
    Exit early if the magic cookie is wrong.
    This prevents the plugin binary from being accidentally run directly.
    """
    key      = "GREETER_PLUGIN"
    expected = "hello"
    if os.environ.get(key) != expected:
        print(
            "This binary is a go-plugin plugin. It should only be started "
            "by the host application.",
            file=sys.stderr,
        )
        sys.exit(1)


def negotiate_protocol_version() -> int:
    """
    Read PLUGIN_PROTOCOL_VERSIONS (set by go-plugin) and return the highest
    version we support. Falls back to 1 if the env var is absent.
    """
    raw = os.environ.get("PLUGIN_PROTOCOL_VERSIONS", "1")
    supported_by_host = {int(v) for v in raw.split(",") if v.strip().isdigit()}
    our_max = 1
    # Use the highest version that both sides understand.
    shared_versions = supported_by_host & {our_max}
    return max(shared_versions) if shared_versions else our_max


# ── Main ─────────────────────────────────────────────────────────────────────

def main() -> None:
    check_magic_cookie()

    protocol_version = negotiate_protocol_version()

    # Create a temporary path for the Unix-domain socket.
    # tempfile.mktemp returns an absolute path so it is independent of CWD.
    sock_path = tempfile.mktemp(suffix=".sock", prefix="go-plugin-python-")

    # Build the gRPC server.
    server = grpc.server(concurrent.futures.ThreadPoolExecutor(max_workers=10))

    # Register the Greeter service.
    greeter_pb2_grpc.add_GreeterServicer_to_server(GreeterServicer(), server)

    # Register the go-plugin internal GRPCController service.
    # The host calls GRPCController.Shutdown() inside client.Close() so that
    # the plugin process can exit cleanly instead of waiting to be SIGKILL'd.
    grpc_controller_pb2_grpc.add_GRPCControllerServicer_to_server(
        GRPCControllerServicer(server), server
    )

    # Register the gRPC health service.
    # go-plugin calls Health/Check(service="plugin") before dispensing,
    # so we must advertise SERVING for that service name (and the default "").
    health_servicer = health.HealthServicer()
    health_pb2_grpc.add_HealthServicer_to_server(health_servicer, server)
    health_servicer.set("plugin", health_pb2.HealthCheckResponse.SERVING)
    health_servicer.set("",       health_pb2.HealthCheckResponse.SERVING)

    server.add_insecure_port(f"unix:{sock_path}")
    server.start()

    # ── go-plugin handshake line ─────────────────────────────────────────────
    # Must be flushed immediately; go-plugin blocks reading this from stdout.
    # Format: CORE_PROTOCOL|PLUGIN_PROTOCOL|NETWORK|ADDRESS|PROTOCOL
    print(f"1|{protocol_version}|unix|{sock_path}|grpc", flush=True)

    # ── Graceful shutdown via signals ────────────────────────────────────────
    # The normal clean-exit path is: host calls GRPCController.Shutdown() RPC →
    # server.stop(0) → wait_for_termination() returns → process exits cleanly.
    # The signal handlers below are a fallback for manual interrupts.
    def _shutdown(signum, frame):
        server.stop(grace=0)
        try:
            os.unlink(sock_path)
        except FileNotFoundError:
            pass
        os._exit(0)

    signal.signal(signal.SIGINT,  _shutdown)
    signal.signal(signal.SIGTERM, _shutdown)

    server.wait_for_termination()
    # Clean up the socket file on normal exit (via Shutdown RPC).
    try:
        os.unlink(sock_path)
    except FileNotFoundError:
        pass


if __name__ == "__main__":
    main()

