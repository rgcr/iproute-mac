package net

import (
	"fmt"
	gonet "net"
	"syscall"
)

// LinkList returns all network interfaces.
func (c *Client) LinkList() ([]Link, error) {
	ifaces, err := c.backend.InterfaceList()
	if err != nil {
		return nil, wrapSyscallErr("list interfaces", err)
	}

	addrs, err := c.backend.GetIfAddrs()
	if err != nil {
		return nil, wrapSyscallErr("get addresses", err)
	}

	// Build a map of interface → hardware address from address list,
	// in case the InterfaceList doesn't have it (some virtual interfaces).
	hwMap := make(map[string]gonet.HardwareAddr)
	for _, a := range addrs {
		if a.Family == syscall.AF_LINK && len(a.HWAddr) > 0 {
			hwMap[a.Interface] = a.HWAddr
		}
	}

	links := make([]Link, 0, len(ifaces))
	for _, iface := range ifaces {
		link := convertInterface(iface)
		if len(link.HardwareAddr) == 0 {
			if hw, ok := hwMap[link.Name]; ok {
				link.HardwareAddr = hw
			}
		}
		links = append(links, link)
	}

	return links, nil
}

// LinkGet returns a single interface by name.
func (c *Client) LinkGet(name string) (*Link, error) {
	links, err := c.LinkList()
	if err != nil {
		return nil, err
	}
	for i := range links {
		if links[i].Name == name {
			return &links[i], nil
		}
	}
	return nil, fmt.Errorf("interface %q: %w", name, ErrNotFound)
}

// LinkSet modifies interface properties.
func (c *Client) LinkSet(name string, opts LinkSetOptions) error {
	if opts.Up != nil {
		if *opts.Up {
			if err := c.LinkSetUp(name); err != nil {
				return err
			}
		} else {
			if err := c.LinkSetDown(name); err != nil {
				return err
			}
		}
	}

	if opts.MTU != nil {
		if err := c.backend.SetInterfaceMTU(name, *opts.MTU); err != nil {
			return wrapSyscallErr(fmt.Sprintf("set mtu %d on %s", *opts.MTU, name), err)
		}
	}

	if opts.HWAddr != nil {
		if err := c.backend.SetInterfaceHWAddr(name, opts.HWAddr); err != nil {
			return wrapSyscallErr(fmt.Sprintf("set hwaddr on %s", name), err)
		}
	}

	if opts.ARP != nil {
		flags, err := c.backend.GetInterfaceFlags(name)
		if err != nil {
			return wrapSyscallErr(fmt.Sprintf("get flags %s", name), err)
		}
		if *opts.ARP {
			flags &^= uint32(FlagNoARP)
		} else {
			flags |= uint32(FlagNoARP)
		}
		if err := c.backend.SetInterfaceFlags(name, flags); err != nil {
			return wrapSyscallErr(fmt.Sprintf("set arp on %s", name), err)
		}
	}

	if opts.Promisc != nil {
		flags, err := c.backend.GetInterfaceFlags(name)
		if err != nil {
			return wrapSyscallErr(fmt.Sprintf("get flags %s", name), err)
		}
		if *opts.Promisc {
			flags |= uint32(FlagPromisc)
		} else {
			flags &^= uint32(FlagPromisc)
		}
		if err := c.backend.SetInterfaceFlags(name, flags); err != nil {
			return wrapSyscallErr(fmt.Sprintf("set promisc on %s", name), err)
		}
	}

	if opts.AllMulti != nil {
		flags, err := c.backend.GetInterfaceFlags(name)
		if err != nil {
			return wrapSyscallErr(fmt.Sprintf("get flags %s", name), err)
		}
		if *opts.AllMulti {
			flags |= uint32(FlagAllMulti)
		} else {
			flags &^= uint32(FlagAllMulti)
		}
		if err := c.backend.SetInterfaceFlags(name, flags); err != nil {
			return wrapSyscallErr(fmt.Sprintf("set allmulticast on %s", name), err)
		}
	}

	if opts.Name != nil {
		return fmt.Errorf("rename interface: %w", ErrNotSupported)
	}

	return nil
}

// LinkSetUp brings an interface up.
func (c *Client) LinkSetUp(name string) error {
	flags, err := c.backend.GetInterfaceFlags(name)
	if err != nil {
		return wrapSyscallErr(fmt.Sprintf("get flags %s", name), err)
	}
	flags |= uint32(FlagUp)
	if err := c.backend.SetInterfaceFlags(name, flags); err != nil {
		return wrapSyscallErr(fmt.Sprintf("set up %s", name), err)
	}
	return nil
}

// LinkSetDown brings an interface down.
func (c *Client) LinkSetDown(name string) error {
	flags, err := c.backend.GetInterfaceFlags(name)
	if err != nil {
		return wrapSyscallErr(fmt.Sprintf("get flags %s", name), err)
	}
	flags &^= uint32(FlagUp)
	if err := c.backend.SetInterfaceFlags(name, flags); err != nil {
		return wrapSyscallErr(fmt.Sprintf("set down %s", name), err)
	}
	return nil
}

// convertInterface converts a raw darwin interface to a public Link.
func convertInterface(raw RawInterface) Link {
	link := Link{
		Index:        raw.Index,
		Name:         raw.Name,
		Flags:        LinkFlags(raw.Flags),
		MTU:          raw.MTU,
		HardwareAddr: raw.HWAddr,
		Type:         interfaceTypeName(raw.Type),
	}

	// Derive OperState from flags.
	if raw.Flags&uint32(FlagUp) != 0 && raw.Flags&syscall.IFF_RUNNING != 0 {
		link.OperState = OperUp
	} else if raw.Flags&uint32(FlagUp) != 0 {
		link.OperState = OperDown // up but not running
	} else {
		link.OperState = OperDown
	}

	link.Stats = &LinkStats{
		RxBytes:    raw.Stats.RxBytes,
		RxPackets:  raw.Stats.RxPackets,
		RxErrors:   raw.Stats.RxErrors,
		RxDropped:  raw.Stats.RxDropped,
		TxBytes:    raw.Stats.TxBytes,
		TxPackets:  raw.Stats.TxPackets,
		TxErrors:   raw.Stats.TxErrors,
		Collisions: raw.Stats.Collisions,
		RxMcast:    raw.Stats.RxMcast,
		TxMcast:    raw.Stats.TxMcast,
	}

	return link
}

func interfaceTypeName(t uint8) string {
	switch t {
	case 0x6, 0x7: // IFT_ETHER, IFT_IEEE8023
		return "ether"
	case 0x18: // IFT_LOOPBACK
		return "loopback"
	case 0x37: // IFT_GIF
		return "gif"
	case 0x39: // IFT_STF
		return "stf"
	case 0xd1: // IFT_BRIDGE
		return "bridge"
	case 0xff: // IFT_CELLULAR
		return "cellular"
	default:
		return "unknown"
	}
}
