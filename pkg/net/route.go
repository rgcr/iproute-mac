package net

import (
	"fmt"
	gonet "net"
	"syscall"
)

// RouteList returns routes filtered by the given options.
func (c *Client) RouteList(opts RouteFilterOptions) ([]Route, error) {
	family := syscall.AF_UNSPEC
	switch opts.Family {
	case FamilyIPv4:
		family = syscall.AF_INET
	case FamilyIPv6:
		family = syscall.AF_INET6
	}

	raw, err := c.backend.RouteList(family)
	if err != nil {
		return nil, wrapSyscallErr("list routes", err)
	}

	// Routes hidden by default, matching Linux ip route show behavior.
	// Linux only shows RT_TABLE_MAIN; macOS has a flat table so we
	// filter by flag: cloned, multicast, broadcast, local, and
	// ARP/NDP (LLINFO) entries that Linux keeps separate from routes.
	const hiddenFlags = RouteFlagWasCloned | RouteFlagMcast | RouteFlagBcast | RouteFlagLocal | RouteFlagLLInfo

	var result []Route
	for _, r := range raw {
		rt := convertRoute(r)

		// Skip non-main-table routes unless cache mode requested.
		if !opts.Cache && rt.Flags&hiddenFlags != 0 {
			continue
		}

		if opts.Interface != "" && rt.Interface != opts.Interface {
			continue
		}
		if opts.Default && !isDefaultRoute(rt) {
			continue
		}
		if opts.Type != nil && rt.Type != *opts.Type {
			continue
		}
		if opts.Scope != nil && rt.Scope != *opts.Scope {
			continue
		}

		result = append(result, rt)
	}

	return result, nil
}

// RouteGet looks up the route for a specific destination.
func (c *Client) RouteGet(dst gonet.IP) (*Route, error) {
	raw, err := c.backend.RouteGet(dst)
	if err != nil {
		return nil, wrapSyscallErr(fmt.Sprintf("route get %s", dst), err)
	}
	rt := convertRoute(*raw)
	return &rt, nil
}

// RouteAdd adds a route.
func (c *Client) RouteAdd(route Route) error {
	raw := unconvertRoute(route)
	if err := c.backend.RouteAdd(&raw); err != nil {
		return wrapSyscallErr("route add", err)
	}
	return nil
}

// RouteDel deletes a route.
func (c *Client) RouteDel(route Route) error {
	raw := unconvertRoute(route)
	if err := c.backend.RouteDel(&raw); err != nil {
		return wrapSyscallErr("route del", err)
	}
	return nil
}

// RouteReplace adds or replaces a route.
// macOS has no atomic replace; this deletes then adds.
func (c *Client) RouteReplace(route Route) error {
	_ = c.RouteDel(route) // ignore error if route doesn't exist
	return c.RouteAdd(route)
}

// convertRoute converts a raw darwin RouteMessage to a public Route.
func convertRoute(raw RawRoute) Route {
	rt := Route{
		Gateway:   raw.Gateway,
		Interface: raw.Interface,
		IfIndex:   raw.IfIndex,
		Flags:     RouteFlags(raw.Flags),
		Metric:    raw.Metric,
	}

	// Build Destination as *net.IPNet.
	if raw.Destination != nil {
		rt.Destination = &gonet.IPNet{
			IP:   raw.Destination,
			Mask: raw.Mask,
		}
		// Fill default mask if missing.
		if rt.Destination.Mask == nil {
			if raw.Destination.To4() != nil {
				rt.Destination.Mask = gonet.CIDRMask(32, 32)
			} else {
				rt.Destination.Mask = gonet.CIDRMask(128, 128)
			}
		}
	}

	// Derive Family.
	if raw.Destination != nil {
		if raw.Destination.To4() != nil {
			rt.Family = FamilyIPv4
		} else {
			rt.Family = FamilyIPv6
		}
	} else if raw.Gateway != nil {
		if raw.Gateway.To4() != nil {
			rt.Family = FamilyIPv4
		} else {
			rt.Family = FamilyIPv6
		}
	}

	// Derive RouteType from macOS flags.
	rt.Type = routeTypeFromFlags(raw.Flags)

	// Derive Scope.
	rt.Scope = routeScope(rt)

	return rt
}

// unconvertRoute converts a public Route back to a raw darwin RouteMessage.
func unconvertRoute(rt Route) RawRoute {
	raw := RawRoute{
		Gateway:   rt.Gateway,
		Interface: rt.Interface,
		Flags:     int32(rt.Flags),
		Metric:    rt.Metric,
	}
	if rt.Destination != nil {
		raw.Destination = rt.Destination.IP
		raw.Mask = gonet.IPMask(rt.Destination.Mask)
	}
	return raw
}

// routeTypeFromFlags maps macOS RTF_* flags to a RouteType.
func routeTypeFromFlags(flags int32) RouteType {
	f := uint32(flags)
	if f&uint32(RouteFlagLocal) != 0 {
		return RouteLocal
	}
	if f&uint32(RouteFlagBcast) != 0 {
		return RouteBroadcast
	}
	if f&uint32(RouteFlagMcast) != 0 {
		return RouteMulticast
	}
	if f&uint32(RouteFlagBlkhole) != 0 {
		return RouteBlackhole
	}
	if f&uint32(RouteFlagReject) != 0 {
		return RouteUnreachable
	}
	return RouteUnicast
}

// routeScope infers scope from route properties.
func routeScope(rt Route) Scope {
	if rt.Type == RouteLocal {
		return ScopeHost
	}
	if rt.Gateway == nil && rt.Interface != "" {
		return ScopeLink
	}
	return ScopeUniverse
}

// isDefaultRoute checks if a route is a default route (0.0.0.0/0 or ::/0).
func isDefaultRoute(rt Route) bool {
	if rt.Destination == nil {
		return true
	}
	ones, bits := rt.Destination.Mask.Size()
	if ones == 0 && bits > 0 {
		return true
	}
	if rt.Destination.IP.IsUnspecified() && ones == 0 {
		return true
	}
	return false
}
