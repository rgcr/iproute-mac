package net

import "syscall"

// McastList returns multicast group memberships filtered by interface.
func (c *Client) McastList(iface string) ([]McastEntry, error) {
	raw, err := c.backend.MulticastAddrs()
	if err != nil {
		return nil, wrapSyscallErr("list multicast addresses", err)
	}

	var result []McastEntry
	for _, m := range raw {
		if iface != "" && m.Interface != iface {
			continue
		}
		entry := McastEntry{Interface: m.Interface}
		switch m.Family {
		case syscall.AF_INET:
			entry.Family = "inet"
			entry.Group = m.Addr.String()
		case syscall.AF_INET6:
			entry.Family = "inet6"
			entry.Group = m.Addr.String()
		case syscall.AF_LINK:
			entry.Family = "link"
			entry.Group = m.HWAddr.String()
		default:
			continue
		}
		result = append(result, entry)
	}
	return result, nil
}
