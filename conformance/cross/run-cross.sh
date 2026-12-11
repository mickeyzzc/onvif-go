#!/bin/sh
# Cross-library ONVIF matrix runner (P2) for the pairs in matrix.json.
#
#   conformance/cross/run-cross.sh
#
# Needs a sibling onvif-rs checkout (../onvif-rs by default, or
# ONVIF_RS_DIR) with cargo, plus go and python3. The Go client <-> C server
# pair is not driven yet: the C server only exists inside its host
# fake-httpd harness and needs a socket shim first.
#
# Ports: RS_PORT (default 18443), GO_PORT (default 18444).
set -e
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(cd "$HERE/../.." && pwd)
RS_DIR=${ONVIF_RS_DIR:-$REPO/../onvif-rs}
RS_PORT=${RS_PORT:-18443}
GO_PORT=${GO_PORT:-18444}
USER=admin
PASSWORD=conformance-password

TMP=$(mktemp -d)
rs_pid=
go_pid=
cleanup() {
    [ -n "$rs_pid" ] && kill "$rs_pid" 2>/dev/null || true
    [ -n "$go_pid" ] && kill "$go_pid" 2>/dev/null || true
    rm -rf "$TMP"
}
trap cleanup EXIT INT TERM

# wait_port <port>: python3 is already a test dependency (vector generator).
wait_port() {
    python3 - "$1" <<'PY'
import socket, sys, time
port = int(sys.argv[1])
for _ in range(120):
    try:
        with socket.create_connection(("127.0.0.1", port), timeout=1):
            sys.exit(0)
    except OSError:
        time.sleep(1)
sys.exit(f"port {port} never came up")
PY
}

[ -d "$RS_DIR/examples" ] || {
    echo "onvif-rs checkout not found at $RS_DIR (set ONVIF_RS_DIR)" >&2
    exit 1
}

echo "== build ==="
(cd "$RS_DIR" && cargo build --quiet --examples)
go build -o "$TMP/go_server" ./conformance/cross/go_server

echo
echo "== pair: onvif-go client -> onvif-rs server (tcp/$RS_PORT) =="
"$RS_DIR/target/debug/examples/conformance_server" --port "$RS_PORT" >"$TMP/rs-server.log" 2>&1 &
rs_pid=$!
wait_port "$RS_PORT"
go run ./conformance/cross/go_client_probe "http://127.0.0.1:$RS_PORT/onvif/device_service" "$USER" "$PASSWORD"

echo
echo "== pair: onvif-rs client -> onvif-go server (tcp/$GO_PORT) =="
"$TMP/go_server" "$GO_PORT" >"$TMP/go-server.log" 2>&1 &
go_pid=$!
wait_port "$GO_PORT"
(cd "$RS_DIR" && cargo run --quiet --example conformance_client -- \
    --url "http://127.0.0.1:$GO_PORT/onvif/device_service" \
    --user "$USER" --password "$PASSWORD")

echo
echo "cross matrix: both runnable pairs green"
