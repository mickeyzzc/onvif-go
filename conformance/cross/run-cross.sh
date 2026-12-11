#!/bin/sh
# Cross-library ONVIF matrix runner (P2) for the pairs in matrix.json.
#
#   conformance/cross/run-cross.sh
#
# Needs sibling onvif-rs (../onvif-rs, or ONVIF_RS_DIR) and onvif-c
# (../onvif-c, or ONVIF_C_DIR) checkouts, plus cargo, cc, go and python3.
# The C server is driven through its host socket shim
# (onvif-c/tests/cross_server.c).
#
# Ports: RS_PORT (18443), GO_PORT (18444), C_PORT (18445).
set -e
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(cd "$HERE/../.." && pwd)
RS_DIR=${ONVIF_RS_DIR:-$REPO/../onvif-rs}
C_DIR=${ONVIF_C_DIR:-$REPO/../onvif-c}
RS_PORT=${RS_PORT:-18443}
GO_PORT=${GO_PORT:-18444}
C_PORT=${C_PORT:-18445}
USER=admin
PASSWORD=conformance-password

TMP=$(mktemp -d)
rs_pid=
go_pid=
c_pid=
cleanup() {
    [ -n "$rs_pid" ] && kill "$rs_pid" 2>/dev/null || true
    [ -n "$go_pid" ] && kill "$go_pid" 2>/dev/null || true
    [ -n "$c_pid" ] && kill "$c_pid" 2>/dev/null || true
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
[ -d "$C_DIR/tests" ] || {
    echo "onvif-c checkout not found at $C_DIR (set ONVIF_C_DIR)" >&2
    exit 1
}

echo "== build ==="
(cd "$RS_DIR" && cargo build --quiet --examples)
go build -o "$TMP/go_server" ./conformance/cross/go_server
CC=${CC:-cc}
$CC -std=c99 -O1 -g -D_DEFAULT_SOURCE -DONVIF_C_ENABLE_DISCOVERY=0 \
    -I"$C_DIR/tests/host_stubs" -I"$C_DIR/include" -I"$C_DIR/core" -I"$C_DIR/esp_idf" \
    "$C_DIR/tests/cross_server.c" "$C_DIR"/core/*.c "$C_DIR"/esp_idf/*.c \
    "$C_DIR/tests/host_stubs/onvif_fake.c" -lpthread -o "$TMP/c_server"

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
echo "== pair: onvif-go client -> onvif-c server (tcp/$C_PORT) =="
"$TMP/c_server" "$C_PORT" >"$TMP/c-server.log" 2>&1 &
c_pid=$!
wait_port "$C_PORT"
go run ./conformance/cross/go_client_probe "http://127.0.0.1:$C_PORT/onvif/device_service" "$USER" "$PASSWORD"

echo
echo "cross matrix: all three pairs green"
