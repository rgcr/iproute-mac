//go:build darwin

package darwin

import (
	"fmt"
	"net"
	"os"
	"syscall"

	"golang.org/x/net/route"
	xunix "golang.org/x/sys/unix"
)

// ifNames returns a map of interface index to name.
func ifNames() (map[int]string, error) {
	rib, err := route.FetchRIB(syscall.AF_UNSPEC, route.RIBTypeInterface, 0)
	if err != nil {
		return nil, fmt.Errorf("fetch interface RIB: %w", err)
	}
	msgs, err := route.ParseRIB(route.RIBTypeInterface, rib)
	if err != nil {
		return nil, fmt.Errorf("parse interface RIB: %w", err)
	}
	names := make(map[int]string)
	for _, msg := range msgs {
		if ifm, ok := msg.(*route.InterfaceMessage); ok {
			names[ifm.Index] = ifm.Name
		}
	}
	return names, nil
}

// ifNameToIndex returns the interface index for a given name.
func ifNameToIndex(name string) (int, error) {
	names, err := ifNames()
	if err != nil {
		return 0, err
	}
	for idx, n := range names {
		if n == name {
			return idx, nil
		}
	}
	return 0, fmt.Errorf("interface %q not found", name)
}

// RouteList returns all routes for the given address family.
// Use syscall.AF_INET, syscall.AF_INET6, or syscall.AF_UNSPEC for all.
func RouteList(family int) ([]RouteMessage, error) {
	names, err := ifNames()
	if err != nil {
		return nil, err
	}

	var families []int
	if family == syscall.AF_UNSPEC {
		families = []int{syscall.AF_INET, syscall.AF_INET6}
	} else {
		families = []int{family}
	}

	var result []RouteMessage
	for _, af := range families {
		rib, err := route.FetchRIB(af, route.RIBTypeRoute, 0)
		if err != nil {
			return nil, fmt.Errorf("fetch route RIB (af=%d): %w", af, err)
		}
		msgs, err := route.ParseRIB(route.RIBTypeRoute, rib)
		if err != nil {
			return nil, fmt.Errorf("parse route RIB (af=%d): %w", af, err)
		}

		for _, msg := range msgs {
			rm, ok := msg.(*route.RouteMessage)
			if !ok {
				continue
			}
			r := convertRouteMessage(rm, names)
			result = append(result, r)
		}
	}

	return result, nil
}

// RouteGet looks up the route for a specific destination IP.
func RouteGet(dst net.IP) (*RouteMessage, error) {
	names, err := ifNames()
	if err != nil {
		return nil, err
	}

	var dstAddr route.Addr
	if dst4 := dst.To4(); dst4 != nil {
		dstAddr = &route.Inet4Addr{IP: [4]byte(dst4)}
	} else if dst6 := dst.To16(); dst6 != nil {
		dstAddr = &route.Inet6Addr{IP: [16]byte(dst6)}
	} else {
		return nil, fmt.Errorf("invalid destination IP: %s", dst)
	}

	m := &route.RouteMessage{
		Version: syscall.RTM_VERSION,
		Type:    syscall.RTM_GET,
		Flags:   syscall.RTF_UP | syscall.RTF_HOST,
		ID:      uintptr(os.Getpid()),
		Seq:     1,
		Addrs: []route.Addr{
			syscall.RTAX_DST: dstAddr,
		},
	}

	b, err := m.Marshal()
	if err != nil {
		return nil, fmt.Errorf("marshal RTM_GET: %w", err)
	}

	fd, err := syscall.Socket(syscall.AF_ROUTE, syscall.SOCK_RAW, 0)
	if err != nil {
		return nil, fmt.Errorf("open route socket: %w", err)
	}
	defer syscall.Close(fd)

	if _, err := syscall.Write(fd, b); err != nil {
		return nil, fmt.Errorf("write RTM_GET: %w", err)
	}

	buf := make([]byte, 2048)
	n, err := syscall.Read(fd, buf)
	if err != nil {
		return nil, fmt.Errorf("read RTM_GET response: %w", err)
	}

	msgs, err := route.ParseRIB(route.RIBTypeRoute, buf[:n])
	if err != nil {
		return nil, fmt.Errorf("parse RTM_GET response: %w", err)
	}

	for _, msg := range msgs {
		rm, ok := msg.(*route.RouteMessage)
		if !ok {
			continue
		}
		r := convertRouteMessage(rm, names)
		return &r, nil
	}

	return nil, fmt.Errorf("no route to %s", dst)
}

// RouteAdd adds a route.
func RouteAdd(msg *RouteMessage) error {
	return routeModify(syscall.RTM_ADD, msg)
}

// RouteDel deletes a route.
func RouteDel(msg *RouteMessage) error {
	return routeModify(syscall.RTM_DELETE, msg)
}

// routeModify sends a route add or delete message via the route socket.
func routeModify(msgType int, msg *RouteMessage) error {
	addrs := make([]route.Addr, syscall.RTAX_MAX)

	if dst4 := msg.Destination.To4(); dst4 != nil {
		addrs[syscall.RTAX_DST] = &route.Inet4Addr{IP: [4]byte(dst4)}
		if msg.Mask != nil {
			addrs[syscall.RTAX_NETMASK] = &route.Inet4Addr{IP: [4]byte(msg.Mask)}
		}
	} else if dst6 := msg.Destination.To16(); dst6 != nil {
		addrs[syscall.RTAX_DST] = &route.Inet6Addr{IP: [16]byte(dst6)}
		if msg.Mask != nil {
			mask16 := [16]byte{}
			copy(mask16[:], msg.Mask)
			addrs[syscall.RTAX_NETMASK] = &route.Inet6Addr{IP: mask16}
		}
	} else {
		return fmt.Errorf("invalid destination: %s", msg.Destination)
	}

	flags := syscall.RTF_UP | syscall.RTF_STATIC
	if msg.Gateway != nil {
		flags |= syscall.RTF_GATEWAY
		if gw4 := msg.Gateway.To4(); gw4 != nil {
			addrs[syscall.RTAX_GATEWAY] = &route.Inet4Addr{IP: [4]byte(gw4)}
		} else if gw6 := msg.Gateway.To16(); gw6 != nil {
			addrs[syscall.RTAX_GATEWAY] = &route.Inet6Addr{IP: [16]byte(gw6)}
		}
	} else if msg.Interface != "" {
		addrs[syscall.RTAX_GATEWAY] = &route.LinkAddr{Name: msg.Interface}
	}

	// Check if this is a host route (all-ones mask).
	if msg.Mask != nil {
		allOnes := true
		for _, b := range msg.Mask {
			if b != 0xff {
				allOnes = false
				break
			}
		}
		if allOnes {
			flags |= syscall.RTF_HOST
		}
	}

	m := &route.RouteMessage{
		Version: syscall.RTM_VERSION,
		Type:    msgType,
		Flags:   flags,
		ID:      uintptr(os.Getpid()),
		Seq:     1,
		Addrs:   addrs,
	}

	b, err := m.Marshal()
	if err != nil {
		return fmt.Errorf("marshal route message: %w", err)
	}

	fd, err := syscall.Socket(syscall.AF_ROUTE, syscall.SOCK_RAW, 0)
	if err != nil {
		return fmt.Errorf("open route socket: %w", err)
	}
	defer syscall.Close(fd)

	if _, err := syscall.Write(fd, b); err != nil {
		return fmt.Errorf("write route message: %w", err)
	}

	return nil
}

// ARPTable returns all ARP (IPv4 neighbor) entries.
func ARPTable() ([]ARPEntry, error) {
	names, err := ifNames()
	if err != nil {
		return nil, err
	}

	rib, err := route.FetchRIB(syscall.AF_INET, route.RIBType(xunix.NET_RT_FLAGS), int(xunix.RTF_LLINFO))
	if err != nil {
		return nil, fmt.Errorf("fetch ARP table: %w", err)
	}

	msgs, err := route.ParseRIB(route.RIBType(xunix.NET_RT_FLAGS), rib)
	if err != nil {
		return nil, fmt.Errorf("parse ARP table: %w", err)
	}

	var result []ARPEntry
	for _, msg := range msgs {
		rm, ok := msg.(*route.RouteMessage)
		if !ok {
			continue
		}

		entry := ARPEntry{
			IfIndex: rm.Index,
			Flags:   int32(rm.Flags),
		}
		entry.Interface = names[rm.Index]

		if dst, ok := rm.Addrs[syscall.RTAX_DST].(*route.Inet4Addr); ok {
			entry.IP = net.IPv4(dst.IP[0], dst.IP[1], dst.IP[2], dst.IP[3])
		}
		if gw, ok := rm.Addrs[syscall.RTAX_GATEWAY].(*route.LinkAddr); ok {
			if len(gw.Addr) > 0 {
				entry.HWAddr = make(net.HardwareAddr, len(gw.Addr))
				copy(entry.HWAddr, gw.Addr)
			}
		}

		result = append(result, entry)
	}

	return result, nil
}

// NDPTable returns all NDP (IPv6 neighbor) entries.
func NDPTable() ([]NDPEntry, error) {
	names, err := ifNames()
	if err != nil {
		return nil, err
	}

	rib, err := route.FetchRIB(syscall.AF_INET6, route.RIBType(xunix.NET_RT_FLAGS), int(xunix.RTF_LLINFO))
	if err != nil {
		return nil, fmt.Errorf("fetch NDP table: %w", err)
	}

	msgs, err := route.ParseRIB(route.RIBType(xunix.NET_RT_FLAGS), rib)
	if err != nil {
		return nil, fmt.Errorf("parse NDP table: %w", err)
	}

	var result []NDPEntry
	for _, msg := range msgs {
		rm, ok := msg.(*route.RouteMessage)
		if !ok {
			continue
		}

		entry := NDPEntry{
			IfIndex: rm.Index,
			Flags:   int32(rm.Flags),
		}
		entry.Interface = names[rm.Index]

		if dst, ok := rm.Addrs[syscall.RTAX_DST].(*route.Inet6Addr); ok {
			entry.IP = make(net.IP, net.IPv6len)
			copy(entry.IP, dst.IP[:])
		}
		if gw, ok := rm.Addrs[syscall.RTAX_GATEWAY].(*route.LinkAddr); ok {
			if len(gw.Addr) > 0 {
				entry.HWAddr = make(net.HardwareAddr, len(gw.Addr))
				copy(entry.HWAddr, gw.Addr)
			}
		}

		result = append(result, entry)
	}

	return result, nil
}

// NeighAdd adds a static ARP/NDP entry.
// Requires root privileges.
func NeighAdd(ip net.IP, hwAddr net.HardwareAddr, iface string) error {
	ifIdx, err := ifNameToIndex(iface)
	if err != nil {
		return err
	}

	addrs := make([]route.Addr, syscall.RTAX_MAX)

	if ip4 := ip.To4(); ip4 != nil {
		addrs[syscall.RTAX_DST] = &route.Inet4Addr{IP: [4]byte(ip4)}
	} else if ip6 := ip.To16(); ip6 != nil {
		addrs[syscall.RTAX_DST] = &route.Inet6Addr{IP: [16]byte(ip6)}
	} else {
		return fmt.Errorf("invalid IP: %s", ip)
	}

	addrs[syscall.RTAX_GATEWAY] = &route.LinkAddr{
		Index: ifIdx,
		Addr:  []byte(hwAddr),
	}

	flags := syscall.RTF_HOST | syscall.RTF_STATIC | int(xunix.RTF_LLINFO)

	m := &route.RouteMessage{
		Version: syscall.RTM_VERSION,
		Type:    syscall.RTM_ADD,
		Flags:   flags,
		Index:   ifIdx,
		ID:      uintptr(os.Getpid()),
		Seq:     1,
		Addrs:   addrs,
	}

	b, err := m.Marshal()
	if err != nil {
		return fmt.Errorf("marshal RTM_ADD: %w", err)
	}

	fd, err := syscall.Socket(syscall.AF_ROUTE, syscall.SOCK_RAW, 0)
	if err != nil {
		return fmt.Errorf("open route socket: %w", err)
	}
	defer syscall.Close(fd)

	if _, err := syscall.Write(fd, b); err != nil {
		return fmt.Errorf("write RTM_ADD: %w", err)
	}
	return nil
}

// NeighDel deletes an ARP/NDP entry.
// Requires root privileges.
func NeighDel(ip net.IP, iface string) error {
	ifIdx, err := ifNameToIndex(iface)
	if err != nil {
		return err
	}

	addrs := make([]route.Addr, syscall.RTAX_MAX)

	if ip4 := ip.To4(); ip4 != nil {
		addrs[syscall.RTAX_DST] = &route.Inet4Addr{IP: [4]byte(ip4)}
	} else if ip6 := ip.To16(); ip6 != nil {
		addrs[syscall.RTAX_DST] = &route.Inet6Addr{IP: [16]byte(ip6)}
	} else {
		return fmt.Errorf("invalid IP: %s", ip)
	}

	// Gateway must be a LinkAddr so the kernel matches the LLINFO entry.
	addrs[syscall.RTAX_GATEWAY] = &route.LinkAddr{
		Index: ifIdx,
	}

	flags := syscall.RTF_HOST | int(xunix.RTF_LLINFO)

	m := &route.RouteMessage{
		Version: syscall.RTM_VERSION,
		Type:    syscall.RTM_DELETE,
		Flags:   flags,
		Index:   ifIdx,
		ID:      uintptr(os.Getpid()),
		Seq:     1,
		Addrs:   addrs,
	}

	b, err := m.Marshal()
	if err != nil {
		return fmt.Errorf("marshal RTM_DELETE: %w", err)
	}

	fd, err := syscall.Socket(syscall.AF_ROUTE, syscall.SOCK_RAW, 0)
	if err != nil {
		return fmt.Errorf("open route socket: %w", err)
	}
	defer syscall.Close(fd)

	if _, err := syscall.Write(fd, b); err != nil {
		return fmt.Errorf("write RTM_DELETE: %w", err)
	}
	return nil
}

// NeighFlush deletes all dynamic (non-permanent) ARP entries on an interface.
// If iface is empty, flushes all interfaces. Requires root privileges.
func NeighFlush(iface string, family int) error {
	var entries []struct {
		IP    net.IP
		Iface string
		Flags int32
	}

	if family == syscall.AF_UNSPEC || family == syscall.AF_INET {
		arp, err := ARPTable()
		if err != nil {
			return fmt.Errorf("list ARP for flush: %w", err)
		}
		for _, a := range arp {
			if iface != "" && a.Interface != iface {
				continue
			}
			// Skip permanent/static entries.
			if uint32(a.Flags)&syscall.RTF_STATIC != 0 {
				continue
			}
			entries = append(entries, struct {
				IP    net.IP
				Iface string
				Flags int32
			}{a.IP, a.Interface, a.Flags})
		}
	}

	if family == syscall.AF_UNSPEC || family == syscall.AF_INET6 {
		ndp, err := NDPTable()
		if err != nil {
			return fmt.Errorf("list NDP for flush: %w", err)
		}
		for _, n := range ndp {
			if iface != "" && n.Interface != iface {
				continue
			}
			if uint32(n.Flags)&syscall.RTF_STATIC != 0 {
				continue
			}
			entries = append(entries, struct {
				IP    net.IP
				Iface string
				Flags int32
			}{n.IP, n.Interface, n.Flags})
		}
	}

	var firstErr error
	for _, e := range entries {
		if err := NeighDel(e.IP, e.Iface); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// convertRouteMessage converts a route.RouteMessage to our RouteMessage.
func convertRouteMessage(rm *route.RouteMessage, names map[int]string) RouteMessage {
	r := RouteMessage{
		Flags:   int32(rm.Flags),
		IfIndex: rm.Index,
	}
	r.Interface = names[rm.Index]

	for _, s := range rm.Sys() {
		if metrics, ok := s.(*route.RouteMetrics); ok {
			r.Metric = metrics.PathMTU
		}
	}

	switch dst := rm.Addrs[syscall.RTAX_DST].(type) {
	case *route.Inet4Addr:
		r.Destination = net.IPv4(dst.IP[0], dst.IP[1], dst.IP[2], dst.IP[3])
	case *route.Inet6Addr:
		r.Destination = make(net.IP, net.IPv6len)
		copy(r.Destination, dst.IP[:])
	}

	switch mask := rm.Addrs[syscall.RTAX_NETMASK].(type) {
	case *route.Inet4Addr:
		r.Mask = net.IPMask(mask.IP[:])
	case *route.Inet6Addr:
		r.Mask = make(net.IPMask, net.IPv6len)
		copy(r.Mask, mask.IP[:])
	}

	switch gw := rm.Addrs[syscall.RTAX_GATEWAY].(type) {
	case *route.Inet4Addr:
		r.Gateway = net.IPv4(gw.IP[0], gw.IP[1], gw.IP[2], gw.IP[3])
	case *route.Inet6Addr:
		r.Gateway = make(net.IP, net.IPv6len)
		copy(r.Gateway, gw.IP[:])
	case *route.LinkAddr:
		if gw.Name != "" {
			r.Interface = gw.Name
		}
	}

	return r
}
