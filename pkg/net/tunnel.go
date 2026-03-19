package net

// TunnelList returns tunnel-type interfaces (utun, gif, stf).
func (c *Client) TunnelList() ([]TunnelInfo, error) {
	links, err := c.LinkList()
	if err != nil {
		return nil, err
	}

	var result []TunnelInfo
	for _, l := range links {
		tunType := tunnelType(l.Name, l.Type)
		if tunType == "" {
			continue
		}
		result = append(result, TunnelInfo{
			Name:  l.Name,
			Type:  tunType,
			MTU:   l.MTU,
			Flags: l.Flags,
			Up:    l.OperState == OperUp,
		})
	}
	return result, nil
}

// tunnelType returns the tunnel type string, or "" if not a tunnel.
func tunnelType(name, ifType string) string {
	switch ifType {
	case "gif", "stf":
		return ifType
	}
	for _, prefix := range []string{"utun", "gif", "stf", "ipsec"} {
		if len(name) >= len(prefix) && name[:len(prefix)] == prefix {
			return prefix
		}
	}
	return ""
}
