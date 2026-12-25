package discovery

import (
	"bytes"
	"context"
	"net"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mickeyzzc/onvif-go/v2/wsdiscovery"
)

// regression-uniform: the camera stand-in replies UNICAST to the probe's
// source address — the behavior of every real ONVIF camera on a normal LAN
// (verified against multiple brands/firmwares; issue #194).

const unicastRegressEndpointRef = "urn:uuid:unicast-replies-194"

// startCameraStandIn binds a group-member socket (like a real device), waits
// for a WS-Discovery Probe and answers it UNICAST to the probe's source
// address, the way cameras do. It retries the reply a few times for robust
// delivery on busy test hosts.
func startCameraStandIn(t *testing.T) {
	t.Helper()

	camera, err := net.ListenMulticastUDP("udp", nil, &net.UDPAddr{
		IP:   net.IPv4(239, 255, 255, 250),
		Port: 3702,
	})
	if err != nil {
		t.Skipf("cannot bind camera stand-in socket: %v", err)
	}
	t.Cleanup(func() { _ = camera.Close() })

	go func() {
		buf := make([]byte, 8192)
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			_ = camera.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
			n, src, err := camera.ReadFromUDP(buf)
			if err != nil {
				continue
			}
			payload := buf[:n]
			if !bytes.Contains(payload, []byte(`/Probe<`)) &&
				!bytes.Contains(payload, []byte(`discovery/Probe`)) {
				continue
			}
			msgID := probeMessageID(payload)
			if msgID == "" {
				continue
			}
			reply := wsdiscovery.BuildProbeMatches(msgID, wsdiscovery.Match{
				EndpointRef:     unicastRegressEndpointRef,
				Types:           "dp0:NetworkVideoTransmitter",
				XAddrs:          "http://127.0.0.1:1/onvif/device_service",
				MetadataVersion: 1,
			})
			// A few repeats so a single lost datagram doesn't fail the run.
			for range 3 {
				_, _ = camera.WriteToUDP(reply, src)
				time.Sleep(20 * time.Millisecond)
			}
		}
	}()
}

// probeMessageID extracts the raw MessageID (without the uuid: scheme prefix)
// from a BuildProbe-style envelope.
func probeMessageID(payload []byte) string {
	i := bytes.Index(payload, []byte(`<a:MessageID>uuid:`))
	if i < 0 {
		return ""
	}
	rest := payload[i+len(`<a:MessageID>uuid:`):]
	j := bytes.IndexByte(rest, '<')
	if j < 0 {
		return ""
	}
	return string(rest[:j])
}

// TestDiscoverReceivesUnicastProbeMatches is the regression test for #194.
// The probe socket must bind an EPHEMERAL wildcard port (+ group join):
// a socket bound to the multicast group address structurally cannot receive
// the cameras' unicast ProbeMatches — the kernel only delivers a unicast
// datagram to a socket whose bind address matches the destination, and a
// group-address bind never matches the host address. With the old
// ListenMulticastUDP-based bind, Discover returned zero devices even though
// the camera answered instantly.
func TestDiscoverReceivesUnicastProbeMatches(t *testing.T) {
	skipWithoutMulticast(t)
	if runtime.GOOS == "windows" {
		// Local multicast delivery to a group-bound receiver is not
		// deterministic on windows (see loopbackListener docs); the unicast
		// reply leg this test exercises is exactly what the windows-native
		// sockopt unit test covers for the socket setup itself.
		t.Skip("local multicast delivery is not deterministic on windows")
	}

	startCameraStandIn(t)

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	devices, err := DiscoverWithOptions(ctx, 3*time.Second, &DiscoverOptions{})
	if err != nil {
		t.Fatalf("DiscoverWithOptions() error = %v", err)
	}

	for _, d := range devices {
		if d.EndpointRef == unicastRegressEndpointRef {
			if len(d.XAddrs) == 0 || !strings.Contains(d.XAddrs[0], "127.0.0.1") {
				t.Errorf("XAddrs = %v, want the advertised endpoint", d.XAddrs)
			}
			return
		}
	}
	names := make([]string, 0, len(devices))
	for _, d := range devices {
		names = append(names, d.EndpointRef)
	}
	t.Fatalf("unicast ProbeMatches not received: devices = %v", names)
}

// TestProbeSocketMulticastOptions exercises the per-platform socket option
// helpers on a real socket — the join and (when an interface is given) the
// egress selection — without needing any actual multicast traffic. This is
// the piece of the fix the windows CI leg (where the end-to-end regression
// test skips) still covers.
func TestProbeSocketMulticastOptions(t *testing.T) {
	switch runtime.GOOS {
	case "js", "wasip1", "plan9":
		t.Skipf("multicast options not supported on %s", runtime.GOOS)
	}

	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP() error = %v", err)
	}
	defer func() { _ = conn.Close() }()

	if err := joinProbeMulticastGroup(conn, nil, net.IPv4(239, 255, 255, 250)); err != nil {
		t.Fatalf("joinProbeMulticastGroup(nil iface) error = %v", err)
	}

	// A socket can hold a group membership only once, so the iface-specific
	// variants get their own socket.
	iface := findMulticastIPv4Iface(t)
	if iface == nil {
		t.Skip("no up multicast interface with an IPv4 address")
	}
	ifaceConn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP() (iface socket) error = %v", err)
	}
	defer func() { _ = ifaceConn.Close() }()
	if err := joinProbeMulticastGroup(ifaceConn, iface, net.IPv4(239, 255, 255, 250)); err != nil {
		t.Fatalf("joinProbeMulticastGroup(%s) error = %v", iface.Name, err)
	}
	if err := setProbeMulticastInterface(ifaceConn, iface); err != nil {
		t.Fatalf("setProbeMulticastInterface(%s) error = %v", iface.Name, err)
	}
}

// findMulticastIPv4Iface returns an up, multicast-capable interface that has
// an IPv4 address, or nil.
func findMulticastIPv4Iface(t *testing.T) *net.Interface {
	t.Helper()

	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatalf("net.Interfaces() error = %v", err)
	}
	for i := range ifaces {
		ifi := &ifaces[i]
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagMulticast == 0 {
			continue
		}
		if _, err := ifaceIPv4Addr(ifi); err == nil {
			return ifi
		}
	}
	return nil
}
