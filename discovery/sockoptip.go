package discovery

import (
	"fmt"
	"net"
)

// The probe socket (see DiscoverWithOptions) binds an ephemeral wildcard
// port and joins the WS-Discovery multicast group, instead of binding the
// group address the way net.ListenMulticastUDP does. The net package exposes
// no public API for the IP_MULTICAST_* options — only ListenMulticastUDP sets
// them internally — so the join and the optional interface selection go
// through the syscall layer. sockoptip4_*.go carry the per-platform forms,
// mirroring the shapes net itself uses (sockoptip4_linux.go,
// sockoptip4_windows.go, sockoptip4_bsdvar.go).

// controlSockopt runs fn with the socket's raw file descriptor.
func controlSockopt(conn *net.UDPConn, fn func(fd uintptr) error) error {
	rc, err := conn.SyscallConn()
	if err != nil {
		return err
	}
	var sockErr error
	if err := rc.Control(func(fd uintptr) {
		sockErr = fn(fd)
	}); err != nil {
		return err
	}
	return sockErr
}

// groupIPv4 normalizes the multicast group address to 4 bytes. net.IP
// literals (net.IPv4, net.ParseIP) are the 16-byte v4-mapped form, so raw
// indexing yields zeros and the kernel rejects the join with EINVAL.
func groupIPv4(group net.IP) ([4]byte, error) {
	var out [4]byte
	ip4 := group.To4()
	if ip4 == nil {
		return out, fmt.Errorf("not an IPv4 address: %s", group)
	}
	copy(out[:], ip4)
	return out, nil
}

// ifaceIPv4Addr returns the interface's first IPv4 address in 4-byte form —
// the shape IP_MULTICAST_IF and IPMreq.Interface want on the non-Linux
// platforms (mirrors net's interfaceToIPv4Addr).
func ifaceIPv4Addr(iface *net.Interface) ([4]byte, error) {
	var zero [4]byte
	ifat, err := iface.Addrs()
	if err != nil {
		return zero, fmt.Errorf("interface %s: %w", iface.Name, err)
	}
	for _, ifa := range ifat {
		var ip net.IP
		switch v := ifa.(type) {
		case *net.IPAddr:
			ip = v.IP.To4()
		case *net.IPNet:
			ip = v.IP.To4()
		}
		if ip != nil {
			var out [4]byte
			copy(out[:], ip)
			return out, nil
		}
	}
	return zero, fmt.Errorf("interface %s has no IPv4 address", iface.Name)
}
