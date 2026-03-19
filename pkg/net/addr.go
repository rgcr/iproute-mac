package net

import (
	"fmt"
	gonet "net"
	"syscall"
)

// AddrList returns addresses filtered by the given options.
func (c *Client) AddrList(opts AddrFilterOptions) ([]Addr, error) {
	raw, err := c.backend.GetIfAddrs()
	if err != nil {
		return nil, wrapSyscallErr("list addresses", err)
	}

	var result []Addr
	for _, a := range raw {
		if a.Family == syscall.AF_LINK {
			continue // skip link-layer addresses
		}

		addr := convertAddr(a)

		if opts.Interface != "" && addr.Interface != opts.Interface {
			continue
		}
		if opts.Family != FamilyAll && addr.Family != opts.Family {
			continue
		}

		result = append(result, addr)
	}

	return result, nil
}

// AddrAdd adds an IP address to an interface.
func (c *Client) AddrAdd(iface string, addr *gonet.IPNet, opts AddrAddOptions) error {
	if addr == nil {
		return fmt.Errorf("address: %w", ErrInvalidArg)
	}

	if ip4 := addr.IP.To4(); ip4 != nil {
		mask := gonet.IP(addr.Mask)
		brd := opts.Broadcast
		if brd == nil {
			// Compute default broadcast for IPv4.
			brd = make(gonet.IP, 4)
			for i := 0; i < 4; i++ {
				brd[i] = ip4[i] | ^addr.Mask[i]
			}
		}
		if err := c.backend.AddIPv4Addr(iface, ip4, mask, brd); err != nil {
			return wrapSyscallErr(fmt.Sprintf("add %s to %s", addr, iface), err)
		}
		return nil
	}

	if ip6 := addr.IP.To16(); ip6 != nil {
		ones, _ := addr.Mask.Size()
		if err := c.backend.AddIPv6Addr(iface, ip6, ones); err != nil {
			return wrapSyscallErr(fmt.Sprintf("add %s to %s", addr, iface), err)
		}
		return nil
	}

	return fmt.Errorf("unsupported address %s: %w", addr, ErrInvalidArg)
}

// AddrDel removes an IP address from an interface.
func (c *Client) AddrDel(iface string, addr *gonet.IPNet) error {
	if addr == nil {
		return fmt.Errorf("address: %w", ErrInvalidArg)
	}

	if ip4 := addr.IP.To4(); ip4 != nil {
		if err := c.backend.DelIPv4Addr(iface, ip4); err != nil {
			return wrapSyscallErr(fmt.Sprintf("del %s from %s", addr, iface), err)
		}
		return nil
	}

	if ip6 := addr.IP.To16(); ip6 != nil {
		if err := c.backend.DelIPv6Addr(iface, ip6); err != nil {
			return wrapSyscallErr(fmt.Sprintf("del %s from %s", addr, iface), err)
		}
		return nil
	}

	return fmt.Errorf("unsupported address %s: %w", addr, ErrInvalidArg)
}

// convertAddr converts a raw darwin IfAddr to a public Addr.
func convertAddr(raw RawIfAddr) Addr {
	addr := Addr{
		IP:        raw.IP,
		Mask:      raw.Mask,
		Broadcast: raw.Broadcast,
		Peer:      raw.Peer,
		Interface: raw.Interface,
	}

	switch raw.Family {
	case syscall.AF_INET:
		addr.Family = FamilyIPv4
	case syscall.AF_INET6:
		addr.Family = FamilyIPv6
	}

	// Derive scope from address.
	addr.Scope = addrScope(raw.IP)

	// Propagate per-address flags.
	addr.Flags = AddrFlags(raw.Flags)

	return addr
}

// addrScope infers the scope from an IP address.
func addrScope(ip gonet.IP) Scope {
	if ip.IsLoopback() {
		return ScopeHost
	}
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return ScopeLink
	}
	return ScopeUniverse
}
