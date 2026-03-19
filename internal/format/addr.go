package format

import (
	"fmt"
	"io"
	gonet "net"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// FormatAddrs writes addresses to the configured output.
func FormatAddrs(opts *Options, addrs []pkgnet.Addr) error {
	switch opts.Mode {
	case ModeJSON:
		jaddrs := make([]jsonAddr, len(addrs))
		for i, a := range addrs {
			jaddrs[i] = addrToJSON(a)
		}
		return writeJSONTyped(opts, jaddrs)
	default:
		return formatAddrsText(opts, addrs)
	}
}

// FormatAddrsByInterface groups addresses under their interfaces and
// prints link info + addresses, mimicking `ip addr show`.
func FormatAddrsByInterface(opts *Options, links []pkgnet.Link, addrs []pkgnet.Addr) error {
	if opts.Mode == ModeJSON {
		var out []jsonIfaceAddrs
		for _, l := range links {
			ia := jsonIfaceAddrs{jsonLink: linkToJSON(l)}
			for _, a := range addrs {
				if a.Interface == l.Name {
					ia.AddrInfo = append(ia.AddrInfo, addrToJSON(a))
				}
			}
			out = append(out, ia)
		}
		return writeJSONTyped(opts, out)
	}
	if opts.Mode == ModeNative {
		return formatAddrsByInterfaceNative(opts, links, addrs)
	}

	w := opts.writer()
	c := opts.Color
	for _, l := range links {
		flags := formatLinkFlags(l.Flags)
		fmt.Fprintf(w, "%d: %s: <%s> mtu %d state %s\n",
			l.Index,
			colorIfName(c, l.Name),
			colorFlags(c, flags),
			l.MTU,
			colorOperState(c, l.OperState.String()))
		fmt.Fprintf(w, "    link/%s", l.Type)
		if len(l.HardwareAddr) > 0 {
			fmt.Fprintf(w, " %s", colorMAC(c, l.HardwareAddr.String()))
			if l.Type == "ether" {
				fmt.Fprintf(w, " brd %s", colorMAC(c, "ff:ff:ff:ff:ff:ff"))
			}
		}
		fmt.Fprintln(w)

		for _, a := range addrs {
			if a.Interface != l.Name {
				continue
			}
			formatSingleAddr(w, c, a)
		}
	}
	return nil
}

func formatAddrsText(opts *Options, addrs []pkgnet.Addr) error {
	w := opts.writer()
	c := opts.Color
	for _, a := range addrs {
		formatSingleAddr(w, c, a)
	}
	return nil
}

func formatSingleAddr(w io.Writer, color bool, a pkgnet.Addr) {
	prefix := a.PrefixLen()
	scope := a.Scope.String()

	ipStr := formatIPWithScope(a.IP, a.Interface)
	addrStr := fmt.Sprintf("%s/%d", ipStr, prefix)
	var coloredAddr string
	if a.Family == pkgnet.FamilyIPv6 {
		coloredAddr = colorInet6(color, addrStr)
	} else {
		coloredAddr = colorInet(color, addrStr)
	}

	fmt.Fprintf(w, "    %s %s", a.Family, coloredAddr)
	if a.Peer != nil {
		fmt.Fprintf(w, " peer %s", a.Peer)
	}
	if a.Broadcast != nil {
		fmt.Fprintf(w, " brd %s", a.Broadcast)
	}
	fmt.Fprintf(w, " scope %s %s", scope, colorIfName(color, a.Interface))

	if a.Label != "" {
		fmt.Fprintf(w, " label %s", a.Label)
	}
	fmt.Fprintln(w)
}

// formatIPWithScope appends %ifname to link-local IPv6 addresses.
func formatIPWithScope(ip gonet.IP, iface string) string {
	if ip.IsLinkLocalUnicast() && ip.To4() == nil && iface != "" {
		return fmt.Sprintf("%s%%%s", ip, iface)
	}
	return ip.String()
}
