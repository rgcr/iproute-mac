//go:build darwin

package darwin

import (
	"fmt"
	"net"
	"syscall"

	"golang.org/x/net/route"
)

// GetIfAddrs returns all interface addresses using the routing information base.
func GetIfAddrs() ([]IfAddr, error) {
	rib, err := route.FetchRIB(syscall.AF_UNSPEC, route.RIBTypeInterface, 0)
	if err != nil {
		return nil, fmt.Errorf("fetch address RIB: %w", err)
	}

	msgs, err := route.ParseRIB(route.RIBTypeInterface, rib)
	if err != nil {
		return nil, fmt.Errorf("parse address RIB: %w", err)
	}

	// Build index-to-name map from InterfaceMessages.
	names := make(map[int]string)
	for _, msg := range msgs {
		if ifm, ok := msg.(*route.InterfaceMessage); ok {
			names[ifm.Index] = ifm.Name
		}
	}

	var result []IfAddr
	for _, msg := range msgs {
		m, ok := msg.(*route.InterfaceAddrMessage)
		if !ok {
			continue
		}

		name := names[m.Index]
		ifa := m.Addrs[syscall.RTAX_IFA]
		if ifa == nil {
			continue
		}

		switch a := ifa.(type) {
		case *route.Inet4Addr:
			addr := IfAddr{
				Interface: name,
				Family:    syscall.AF_INET,
				IP:        net.IPv4(a.IP[0], a.IP[1], a.IP[2], a.IP[3]),
				Flags:     uint32(m.Flags),
			}
			if mask, ok := m.Addrs[syscall.RTAX_NETMASK].(*route.Inet4Addr); ok {
				addr.Mask = net.IPMask(mask.IP[:])
			}
			if brd, ok := m.Addrs[syscall.RTAX_BRD].(*route.Inet4Addr); ok {
				brdIP := net.IPv4(brd.IP[0], brd.IP[1], brd.IP[2], brd.IP[3])
				if uint32(m.Flags)&syscall.IFF_POINTOPOINT != 0 {
					addr.Peer = brdIP
				} else {
					addr.Broadcast = brdIP
				}
			}
			result = append(result, addr)

		case *route.Inet6Addr:
			addr := IfAddr{
				Interface: name,
				Family:    syscall.AF_INET6,
				IP:        make(net.IP, net.IPv6len),
				Flags:     uint32(m.Flags),
			}
			copy(addr.IP, a.IP[:])
			if mask, ok := m.Addrs[syscall.RTAX_NETMASK].(*route.Inet6Addr); ok {
				addr.Mask = make(net.IPMask, net.IPv6len)
				copy(addr.Mask, mask.IP[:])
			}
			if peer, ok := m.Addrs[syscall.RTAX_BRD].(*route.Inet6Addr); ok {
				if uint32(m.Flags)&syscall.IFF_POINTOPOINT != 0 {
					addr.Peer = make(net.IP, net.IPv6len)
					copy(addr.Peer, peer.IP[:])
				}
			}
			result = append(result, addr)
		}
	}

	return result, nil
}
