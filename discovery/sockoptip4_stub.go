//go:build js || wasip1 || plan9

package discovery

import (
	"fmt"
	"net"
	"runtime"
)

func setProbeMulticastInterface(*net.UDPConn, *net.Interface) error {
	return fmt.Errorf("ws-discovery probe: multicast options not supported on %s", runtime.GOOS)
}

func joinProbeMulticastGroup(*net.UDPConn, *net.Interface, net.IP) error {
	return fmt.Errorf("ws-discovery probe: multicast options not supported on %s", runtime.GOOS)
}
