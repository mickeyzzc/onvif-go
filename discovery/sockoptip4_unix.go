//go:build aix || darwin || dragonfly || freebsd || netbsd || openbsd || solaris

package discovery

import (
	"fmt"
	"net"
	"syscall"
)

// setProbeMulticastInterface pins multicast egress to iface via
// IP_MULTICAST_IF (struct in_addr form, mirroring net/sockoptip4_bsdvar.go).
func setProbeMulticastInterface(conn *net.UDPConn, iface *net.Interface) error {
	ip, err := ifaceIPv4Addr(iface)
	if err != nil {
		return err
	}
	return controlSockopt(conn, func(fd uintptr) error {
		return syscall.SetsockoptInet4Addr(int(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF, ip)
	})
}

// joinProbeMulticastGroup adds the socket to the multicast group via
// IP_ADD_MEMBERSHIP. A nil iface joins the kernel default multicast
// interface (zero Interface address).
func joinProbeMulticastGroup(conn *net.UDPConn, iface *net.Interface, group net.IP) error {
	multi, err := groupIPv4(group)
	if err != nil {
		return fmt.Errorf("join multicast group: %w", err)
	}
	mreq := &syscall.IPMreq{Multiaddr: multi}
	if iface != nil {
		ip, err := ifaceIPv4Addr(iface)
		if err != nil {
			return fmt.Errorf("join multicast group: %w", err)
		}
		copy(mreq.Interface[:], ip[:])
	}
	return controlSockopt(conn, func(fd uintptr) error {
		return syscall.SetsockoptIPMreq(int(fd), syscall.IPPROTO_IP, syscall.IP_ADD_MEMBERSHIP, mreq)
	})
}
