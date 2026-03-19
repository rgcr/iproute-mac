//go:build darwin

package darwin

import (
	"fmt"
	"net"
	"syscall"

	"golang.org/x/net/route"
)

// MonitorEvent represents a routing socket event.
type MonitorEvent struct {
	Type      int    // RTM_ADD, RTM_DELETE, RTM_NEWADDR, etc.
	TypeName  string // human-readable name
	Interface string
	IfIndex   int
	// Route fields (RTM_ADD, RTM_DELETE, RTM_CHANGE)
	Destination net.IP
	Gateway     net.IP
	Mask        net.IPMask
	Flags       int
	// Address fields (RTM_NEWADDR, RTM_DELADDR)
	Addr net.IP
}

// RTM type names.
var rtmTypeName = map[int]string{
	syscall.RTM_ADD:     "RTM_ADD",
	syscall.RTM_DELETE:  "RTM_DELETE",
	syscall.RTM_CHANGE:  "RTM_CHANGE",
	syscall.RTM_GET:     "RTM_GET",
	0x5:                 "RTM_LOSING",
	syscall.RTM_REDIRECT: "RTM_REDIRECT",
	0x7:                 "RTM_MISS",
	0x8:                 "RTM_LOCK",
	0xb:                 "RTM_RESOLVE",
	syscall.RTM_NEWADDR: "RTM_NEWADDR",
	syscall.RTM_DELADDR: "RTM_DELADDR",
	0xe:                 "RTM_IFINFO",
	0xf:                 "RTM_NEWMADDR",
	0x10:                "RTM_DELMADDR",
	0x12:                "RTM_IFINFO2",
}

// Monitor reads events from a PF_ROUTE socket and sends them to the channel.
// It blocks until the context is cancelled (close stopCh) or an error occurs.
func Monitor(eventCh chan<- MonitorEvent, stopCh <-chan struct{}) error {
	fd, err := syscall.Socket(syscall.AF_ROUTE, syscall.SOCK_RAW, 0)
	if err != nil {
		return fmt.Errorf("open route socket: %w", err)
	}
	defer syscall.Close(fd)

	names, _ := ifNames() // best-effort interface name resolution

	buf := make([]byte, 4096)
	for {
		select {
		case <-stopCh:
			return nil
		default:
		}

		// Set a read timeout so we can check stopCh periodically.
		tv := syscall.Timeval{Sec: 1}
		_ = syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv)

		n, err := syscall.Read(fd, buf)
		if err != nil {
			if err == syscall.EAGAIN || err == syscall.EINTR {
				continue
			}
			return fmt.Errorf("read route socket: %w", err)
		}
		if n < 4 {
			continue
		}

		msgs, err := route.ParseRIB(route.RIBTypeRoute, buf[:n])
		if err != nil {
			// Not all messages parse cleanly; skip unparseable ones.
			continue
		}

		for _, msg := range msgs {
			ev := parseRouteMessage(msg, names)
			if ev != nil {
				select {
				case eventCh <- *ev:
				case <-stopCh:
					return nil
				}
			}
		}
	}
}

func parseRouteMessage(msg route.Message, names map[int]string) *MonitorEvent {
	switch m := msg.(type) {
	case *route.RouteMessage:
		ev := &MonitorEvent{
			Type:     m.Type,
			TypeName: rtmTypeName[m.Type],
			IfIndex:  m.Index,
			Flags:    m.Flags,
		}
		if ev.TypeName == "" {
			ev.TypeName = fmt.Sprintf("RTM_%d", m.Type)
		}
		ev.Interface = names[m.Index]

		if len(m.Addrs) > syscall.RTAX_DST {
			ev.Destination = addrToIP(m.Addrs[syscall.RTAX_DST])
		}
		if len(m.Addrs) > syscall.RTAX_GATEWAY {
			ev.Gateway = addrToIP(m.Addrs[syscall.RTAX_GATEWAY])
		}
		if len(m.Addrs) > syscall.RTAX_NETMASK {
			ev.Mask = addrToMask(m.Addrs[syscall.RTAX_NETMASK])
		}
		return ev

	case *route.InterfaceMessage:
		ev := &MonitorEvent{
			Type:     m.Type,
			TypeName: rtmTypeName[m.Type],
			IfIndex:  m.Index,
		}
		if ev.TypeName == "" {
			ev.TypeName = fmt.Sprintf("RTM_%d", m.Type)
		}
		ev.Interface = m.Name
		if ev.Interface == "" {
			ev.Interface = names[m.Index]
		}
		return ev

	case *route.InterfaceAddrMessage:
		ev := &MonitorEvent{
			Type:     m.Type,
			TypeName: rtmTypeName[m.Type],
			IfIndex:  m.Index,
		}
		if ev.TypeName == "" {
			ev.TypeName = fmt.Sprintf("RTM_%d", m.Type)
		}
		ev.Interface = names[m.Index]
		if len(m.Addrs) > syscall.RTAX_IFA {
			ev.Addr = addrToIP(m.Addrs[syscall.RTAX_IFA])
		}
		return ev

	default:
		return nil
	}
}

func addrToIP(addr route.Addr) net.IP {
	if addr == nil {
		return nil
	}
	switch a := addr.(type) {
	case *route.Inet4Addr:
		return net.IPv4(a.IP[0], a.IP[1], a.IP[2], a.IP[3])
	case *route.Inet6Addr:
		ip := make(net.IP, net.IPv6len)
		copy(ip, a.IP[:])
		return ip
	}
	return nil
}

func addrToMask(addr route.Addr) net.IPMask {
	if addr == nil {
		return nil
	}
	switch a := addr.(type) {
	case *route.Inet4Addr:
		return net.IPMask(a.IP[:])
	case *route.Inet6Addr:
		mask := make(net.IPMask, net.IPv6len)
		copy(mask, a.IP[:])
		return mask
	}
	return nil
}
