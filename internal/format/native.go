package format

// native.go implements macOS-native output formatting (--native mode).
// link/addr: ifconfig style
// route: netstat -nr style
// neigh: arp -an / ndp -an style

import (
	"fmt"
	"strings"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// --- Link: ifconfig style ---

func formatLinksNative(opts *Options, links []pkgnet.Link) error {
	w := opts.writer()
	for _, l := range links {
		flags := formatLinkFlags(l.Flags)
		// Add macOS-specific flags.
		var extra []string
		if l.Flags&0x400 != 0 {
			extra = append(extra, "SMART")
		}
		if l.Flags&0x800 != 0 {
			extra = append(extra, "SIMPLEX")
		}
		allFlags := flags
		if len(extra) > 0 {
			if allFlags != "" {
				allFlags += ","
			}
			allFlags += strings.Join(extra, ",")
		}

		fmt.Fprintf(w, "%s: flags=%x<%s> mtu %d\n",
			l.Name, uint32(l.Flags), allFlags, l.MTU)

		if len(l.HardwareAddr) > 0 {
			fmt.Fprintf(w, "\tether %s\n", l.HardwareAddr)
		}

		if opts.Stats && l.Stats != nil {
			s := l.Stats
			fmt.Fprintf(w, "\tRX packets %d bytes %d errors %d dropped %d\n",
				s.RxPackets, s.RxBytes, s.RxErrors, s.RxDropped)
			fmt.Fprintf(w, "\tTX packets %d bytes %d errors %d dropped %d collisions %d\n",
				s.TxPackets, s.TxBytes, s.TxErrors, s.TxDropped, s.Collisions)
		}
	}
	return nil
}

// --- Link+Addr: ifconfig style with addresses ---

func formatAddrsByInterfaceNative(opts *Options, links []pkgnet.Link, addrs []pkgnet.Addr) error {
	w := opts.writer()
	for _, l := range links {
		flags := formatLinkFlags(l.Flags)
		fmt.Fprintf(w, "%s: flags=%x<%s> mtu %d\n",
			l.Name, uint32(l.Flags), flags, l.MTU)

		if len(l.HardwareAddr) > 0 {
			fmt.Fprintf(w, "\tether %s\n", l.HardwareAddr)
		}

		for _, a := range addrs {
			if a.Interface != l.Name {
				continue
			}
			if a.Family == pkgnet.FamilyIPv4 {
				fmt.Fprintf(w, "\tinet %s", a.IP)
				if len(a.Mask) > 0 {
					fmt.Fprintf(w, " netmask 0x%02x%02x%02x%02x",
						a.Mask[0], a.Mask[1], a.Mask[2], a.Mask[3])
				}
				if a.Broadcast != nil {
					fmt.Fprintf(w, " broadcast %s", a.Broadcast)
				}
				fmt.Fprintln(w)
			} else {
				ipStr := formatIPWithScope(a.IP, a.Interface)
				fmt.Fprintf(w, "\tinet6 %s prefixlen %d", ipStr, a.PrefixLen())
				fmt.Fprintf(w, " scopeid 0x%x", l.Index)
				fmt.Fprintln(w)
			}
		}
	}
	return nil
}

// --- Route: netstat -nr style ---

func formatRoutesNative(opts *Options, routes []pkgnet.Route) error {
	w := opts.writer()
	fmt.Fprintf(w, "%-20s %-20s %-8s %6s\n",
		"Destination", "Gateway", "Flags", "Netif")

	for _, r := range routes {
		dst := "default"
		if r.Destination != nil && !r.Destination.IP.IsUnspecified() {
			dst = r.Destination.String()
		}

		gw := ""
		if r.Gateway != nil {
			gw = r.Gateway.String()
		} else if r.IfIndex > 0 {
			gw = fmt.Sprintf("link#%d", r.IfIndex)
		} else {
			gw = r.Interface
		}

		flags := routeFlags(uint32(r.Flags))

		fmt.Fprintf(w, "%-20s %-20s %-8s %6s\n",
			dst, gw, flags, r.Interface)
	}
	return nil
}

// routeFlags converts route flags bitmask to the letter codes used by netstat -nr.
// Mapping matches XNU net/route.h and macOS network_cmds netstat.
func routeFlags(flags uint32) string {
	var s strings.Builder
	type fl struct {
		mask uint32
		ch   byte
	}
	defs := []fl{
		{0x1, 'U'},       // RTF_UP
		{0x2, 'G'},       // RTF_GATEWAY
		{0x4, 'H'},       // RTF_HOST
		{0x8, 'R'},       // RTF_REJECT
		{0x10, 'D'},      // RTF_DYNAMIC
		{0x20, 'M'},      // RTF_MODIFIED
		{0x80, 'C'},      // RTF_DELCLONE
		{0x100, 'C'},     // RTF_CLONING
		{0x400, 'L'},     // RTF_LLINFO
		{0x800, 'S'},     // RTF_STATIC
		{0x1000, 'B'},    // RTF_BLACKHOLE
		{0x10000, 'c'},   // RTF_PRCLONING
		{0x20000, 'W'},   // RTF_WASCLONED
		{0x200000, 'l'},  // RTF_LOCAL
		{0x400000, 'b'},  // RTF_BROADCAST
		{0x800000, 'm'},  // RTF_MULTICAST
		{0x1000000, 'I'}, // RTF_IFSCOPE
		{0x2000000, 'i'}, // RTF_CONDEMNED
		{0x2000, 'r'},    // RTF_NOIFREF
	}
	for _, d := range defs {
		if flags&d.mask != 0 {
			s.WriteByte(d.ch)
		}
	}
	return s.String()
}

// --- Neighbor: arp -an / ndp -an style ---

func formatNeighsNative(opts *Options, neighs []pkgnet.Neighbor) error {
	w := opts.writer()
	fmt.Fprintf(w, "%-40s %-20s %6s %-10s\n",
		"Neighbor", "Linklayer Address", "Netif", "State")

	for _, n := range neighs {
		ipStr := formatIPWithScope(n.IP, n.Interface)
		hwStr := "(incomplete)"
		if len(n.HardwareAddr) > 0 {
			hwStr = n.HardwareAddr.String()
		}
		state := n.State.String()

		fmt.Fprintf(w, "%-40s %-20s %6s %-10s\n",
			ipStr, hwStr, n.Interface, state)
	}
	return nil
}
