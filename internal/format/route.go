package format

import (
	"fmt"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// FormatRoutes writes routes to the configured output.
func FormatRoutes(opts *Options, routes []pkgnet.Route) error {
	switch opts.Mode {
	case ModeJSON:
		jroutes := make([]jsonRoute, len(routes))
		for i, r := range routes {
			jroutes[i] = routeToJSON(r, opts.Resolve)
		}
		return writeJSONTyped(opts, jroutes)
	case ModeNative:
		return formatRoutesNative(opts, routes)
	default:
		return formatRoutesText(opts, routes)
	}
}

func formatRoutesText(opts *Options, routes []pkgnet.Route) error {
	w := opts.writer()
	c := opts.Color

	for _, r := range routes {
		// Destination.
		dst := "default"
		if r.Destination != nil {
			ones, _ := r.Destination.Mask.Size()
			if !r.Destination.IP.IsUnspecified() || ones != 0 {
				if opts.Resolve {
					dst = fmt.Sprintf("%s/%d", maybeResolveIP(true, r.Destination.IP), ones)
				} else {
					dst = r.Destination.String()
				}
			}
		}

		// Route type prefix (only for non-unicast).
		if r.Type != pkgnet.RouteUnicast {
			fmt.Fprintf(w, "%s ", r.Type)
		}

		// Color the destination based on family.
		if r.Family == pkgnet.FamilyIPv6 {
			fmt.Fprint(w, colorInet6(c, dst))
		} else {
			fmt.Fprint(w, colorInet(c, dst))
		}

		if r.Gateway != nil {
			gwStr := maybeResolveIP(opts.Resolve, r.Gateway)
			if r.Family == pkgnet.FamilyIPv6 {
				gwStr = colorInet6(c, gwStr)
			} else {
				gwStr = colorInet(c, gwStr)
			}
			fmt.Fprintf(w, " via %s", gwStr)
		}
		if r.Interface != "" {
			fmt.Fprintf(w, " dev %s", colorIfName(c, r.Interface))
		}
		if r.Source != nil {
			fmt.Fprintf(w, " src %s", maybeResolveIP(opts.Resolve, r.Source))
		}
		if r.Metric > 0 {
			fmt.Fprintf(w, " metric %d", r.Metric)
		}

		if opts.Details {
			if r.Scope != pkgnet.ScopeUniverse {
				fmt.Fprintf(w, " scope %s", r.Scope)
			}
		}

		fmt.Fprintln(w)
	}
	return nil
}
