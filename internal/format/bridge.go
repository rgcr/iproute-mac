package format

import (
	"fmt"
	"strings"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// FormatBridgeLinks writes bridge member ports.
func FormatBridgeLinks(opts *Options, ports []pkgnet.BridgePort) error {
	if opts.Mode == ModeJSON {
		jp := make([]jsonBridgePort, len(ports))
		for i, p := range ports {
			jp[i] = bridgePortToJSON(p)
		}
		return writeJSONTyped(opts, jp)
	}

	w := opts.writer()
	c := opts.Color
	for _, p := range ports {
		flags := bridgeMemberFlags(p.Flags)
		fmt.Fprintf(w, "%s: <%s> master %s state %s",
			colorIfName(c, p.Name),
			colorFlags(c, flags),
			colorIfName(c, p.Bridge),
			p.STPState)
		if p.Priority > 0 || p.PathCost > 0 {
			fmt.Fprintf(w, " priority %d cost %d", p.Priority, p.PathCost)
		}
		fmt.Fprintln(w)
	}
	return nil
}

// FormatBridgeFDB writes bridge forwarding database entries.
func FormatBridgeFDB(opts *Options, entries []pkgnet.BridgeFDBEntry) error {
	if opts.Mode == ModeJSON {
		je := make([]jsonBridgeFDB, len(entries))
		for i, e := range entries {
			je[i] = bridgeFDBToJSON(e)
		}
		return writeJSONTyped(opts, je)
	}

	w := opts.writer()
	c := opts.Color
	for _, e := range entries {
		fmt.Fprintf(w, "%s dev %s master %s %s",
			colorMAC(c, e.HWAddr.String()),
			colorIfName(c, e.Interface),
			colorIfName(c, e.Bridge),
			e.Flags)
		if e.VLAN > 0 {
			fmt.Fprintf(w, " vlan %d", e.VLAN)
		}
		fmt.Fprintln(w)
	}
	return nil
}

func bridgeMemberFlags(flags uint32) string {
	var out []string
	names := []struct {
		f uint32
		n string
	}{
		{0x0001, "LEARNING"},
		{0x0002, "DISCOVER"},
		{0x0004, "STP"},
		{0x0008, "SPAN"},
		{0x0010, "STICKY"},
		{0x0800, "PRIVATE"},
	}
	for _, fn := range names {
		if flags&fn.f != 0 {
			out = append(out, fn.n)
		}
	}
	return strings.Join(out, ",")
}
