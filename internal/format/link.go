package format

import (
	"fmt"
	"strings"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// FormatLinks writes links to the configured output.
func FormatLinks(opts *Options, links []pkgnet.Link) error {
	switch opts.Mode {
	case ModeJSON:
		jlinks := make([]jsonLink, len(links))
		for i, l := range links {
			jlinks[i] = linkToJSON(l)
		}
		return writeJSONTyped(opts, jlinks)
	case ModeNative:
		return formatLinksNative(opts, links)
	default:
		return formatLinksText(opts, links)
	}
}

func formatLinksText(opts *Options, links []pkgnet.Link) error {
	w := opts.writer()
	c := opts.Color

	for _, l := range links {
		flags := formatLinkFlags(l.Flags)
		state := l.OperState.String()

		if opts.Brief {
			fmt.Fprintf(w, "%-16s %-10s %-6s %s\n",
				colorIfName(c, l.Name),
				colorOperState(c, state),
				l.Type,
				colorMAC(c, l.HardwareAddr.String()))
			continue
		}

		// Line 1: index: name: <FLAGS> mtu MTU state STATE
		fmt.Fprintf(w, "%d: %s: <%s> mtu %d state %s",
			l.Index,
			colorIfName(c, l.Name),
			colorFlags(c, flags),
			l.MTU,
			colorOperState(c, state))

		if opts.Oneline {
			fmt.Fprintf(w, " \\ ")
		} else {
			fmt.Fprintln(w)
		}

		// Line 2: link/TYPE HW_ADDR brd FF:FF:FF:FF:FF:FF
		fmt.Fprintf(w, "    link/%s", l.Type)
		if len(l.HardwareAddr) > 0 {
			fmt.Fprintf(w, " %s", colorMAC(c, l.HardwareAddr.String()))
			if len(l.BroadcastAddr) > 0 {
				fmt.Fprintf(w, " brd %s", colorMAC(c, l.BroadcastAddr.String()))
			} else if l.Type == "ether" {
				fmt.Fprintf(w, " brd %s", colorMAC(c, "ff:ff:ff:ff:ff:ff"))
			}
		}
		fmt.Fprintln(w)

		// Stats (if requested).
		if opts.Stats && l.Stats != nil {
			s := l.Stats
			fmt.Fprintf(w, "    RX:  bytes  packets  errors  dropped  multicast\n")
			fmt.Fprintf(w, "    %10d %8d %7d %7d %9d\n",
				s.RxBytes, s.RxPackets, s.RxErrors, s.RxDropped, s.RxMcast)
			fmt.Fprintf(w, "    TX:  bytes  packets  errors  dropped  collisions\n")
			fmt.Fprintf(w, "    %10d %8d %7d %7d %10d\n",
				s.TxBytes, s.TxPackets, s.TxErrors, s.TxDropped, s.Collisions)
		}
	}
	return nil
}

func formatLinkFlags(flags pkgnet.LinkFlags) string {
	var parts []string
	flagNames := []struct {
		flag pkgnet.LinkFlags
		name string
	}{
		{pkgnet.FlagUp, "UP"},
		{pkgnet.FlagBroadcast, "BROADCAST"},
		{pkgnet.FlagLoopback, "LOOPBACK"},
		{pkgnet.FlagPointToPoint, "POINTOPOINT"},
		{pkgnet.FlagRunning, "RUNNING"},
		{pkgnet.FlagNoARP, "NOARP"},
		{pkgnet.FlagPromisc, "PROMISC"},
		{pkgnet.FlagAllMulti, "ALLMULTI"},
		{pkgnet.FlagMulticast, "MULTICAST"},
	}
	for _, fn := range flagNames {
		if flags&fn.flag != 0 {
			parts = append(parts, fn.name)
		}
	}
	return strings.Join(parts, ",")
}
