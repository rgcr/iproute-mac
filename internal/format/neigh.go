package format

import (
	"fmt"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// FormatNeighbors writes neighbor entries to the configured output.
func FormatNeighbors(opts *Options, neighs []pkgnet.Neighbor) error {
	switch opts.Mode {
	case ModeJSON:
		jneighs := make([]jsonNeighbor, len(neighs))
		for i, n := range neighs {
			jneighs[i] = neighToJSON(n, opts.Resolve)
		}
		return writeJSONTyped(opts, jneighs)
	case ModeNative:
		return formatNeighsNative(opts, neighs)
	default:
		return formatNeighsText(opts, neighs)
	}
}

func formatNeighsText(opts *Options, neighs []pkgnet.Neighbor) error {
	w := opts.writer()
	c := opts.Color

	for _, n := range neighs {
		// Format address: resolve if requested, add scope-id for link-local.
		var ipStr string
		if opts.Resolve {
			ipStr = maybeResolveIP(true, n.IP)
		} else {
			ipStr = formatIPWithScope(n.IP, n.Interface)
		}
		if n.Family == pkgnet.FamilyIPv6 {
			ipStr = colorInet6(c, ipStr)
		} else {
			ipStr = colorInet(c, ipStr)
		}

		fmt.Fprintf(w, "%s dev %s", ipStr, colorIfName(c, n.Interface))
		if len(n.HardwareAddr) > 0 {
			fmt.Fprintf(w, " lladdr %s", colorMAC(c, n.HardwareAddr.String()))
		}

		state := n.State.String()
		fmt.Fprintf(w, " %s", colorOperState(c, state))
		fmt.Fprintln(w)
	}
	return nil
}
