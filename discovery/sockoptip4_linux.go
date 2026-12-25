//go:build linux

package discovery

import (
	"fmt"
	"net"
	"syscall"
)

// setProbeMulticastInterface pins multicast egress to iface via
// IP_MULTICAST_IF (ifindex form, mirroring net/sockoptip4_linux.go).
func setProbeMulticastInterface(conn *net.UDPConn, iface *net.Interface) error {
	mreq := &syscall.IPMreqn{Ifindex: int32(iface.Index)}
	return controlSockopt(conn, func(fd uintptr) error {
		return syscall.SetsockoptIPMreqn(int(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF, mreq)
	})
}

// joinProbeMulticastGroup adds the socket to the multicast group. A nil iface
// joins the kernel default multicast interface (Ifindex 0), matching what
// net.ListenMulticastUDP does for a nil iface.
func joinProbeMulticastGroup(conn *net.UDPConn, iface *net.Interface, group net.IP) error {
	multi, err := groupIPv4(group)
	if err != nil {
		return fmt.Errorf("join multicast group: %w", err)
	}
	mreq := &syscall.IPMreqn{Multiaddr: multi}
	if iface != nil {
		mreq.Ifindex = int32(iface.Index)
	}
	return controlSockopt(conn, func(fd uintptr) error {
		return syscall.SetsockoptIPMreqn(int(fd), syscall.IPPROTO_IP, syscall.IP_ADD_MEMBERSHIP, mreq)
	})
}
