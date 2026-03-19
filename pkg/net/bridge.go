package net

import (
	"fmt"

	"github.com/rgcr/iproute-mac/pkg/darwin"
)

// BridgeLinkList returns all bridge member ports.
// If bridge is empty, returns members of all bridges.
func (c *Client) BridgeLinkList(bridge string) ([]BridgePort, error) {
	bridges, err := c.findBridges(bridge)
	if err != nil {
		return nil, err
	}

	var result []BridgePort
	for _, br := range bridges {
		members, err := c.backend.BridgeMembers(br)
		if err != nil {
			return nil, wrapSyscallErr(fmt.Sprintf("bridge members %s", br), err)
		}
		for _, m := range members {
			result = append(result, convertBridgeMember(m, br))
		}
	}
	return result, nil
}

// BridgeFDBList returns forwarding database entries for a bridge.
// If bridge is empty, returns FDB of all bridges.
func (c *Client) BridgeFDBList(bridge string) ([]BridgeFDBEntry, error) {
	bridges, err := c.findBridges(bridge)
	if err != nil {
		return nil, err
	}

	var result []BridgeFDBEntry
	for _, br := range bridges {
		entries, err := c.backend.BridgeFDB(br)
		if err != nil {
			return nil, wrapSyscallErr(fmt.Sprintf("bridge fdb %s", br), err)
		}
		for _, e := range entries {
			result = append(result, convertBridgeFDB(e, br))
		}
	}
	return result, nil
}

// findBridges returns the list of bridge interface names to query.
func (c *Client) findBridges(name string) ([]string, error) {
	if name != "" {
		return []string{name}, nil
	}
	// Find all bridge-type interfaces.
	links, err := c.LinkList()
	if err != nil {
		return nil, err
	}
	var bridges []string
	for _, l := range links {
		if l.Type == "bridge" {
			bridges = append(bridges, l.Name)
		}
	}
	return bridges, nil
}

func convertBridgeMember(raw RawBridgeMember, bridge string) BridgePort {
	return BridgePort{
		Name:     raw.Name,
		Bridge:   bridge,
		Flags:    raw.Flags,
		STPState: stpStateName(raw.STPState),
		Port:     raw.Port,
		Priority: raw.Priority,
		PathCost: raw.PathCost,
	}
}

func convertBridgeFDB(raw RawBridgeFDBEntry, bridge string) BridgeFDBEntry {
	flags := "dynamic"
	if raw.Flags&darwin.IFBAF_STATIC != 0 {
		flags = "static"
	}
	return BridgeFDBEntry{
		HWAddr:    raw.HWAddr,
		Interface: raw.Interface,
		Bridge:    bridge,
		VLAN:      raw.VLAN,
		Flags:     flags,
	}
}

func stpStateName(state uint8) string {
	switch state {
	case darwin.BridgeSTDisabled:
		return "disabled"
	case darwin.BridgeSTListening:
		return "listening"
	case darwin.BridgeSTLearning:
		return "learning"
	case darwin.BridgeSTForwarding:
		return "forwarding"
	case darwin.BridgeSTBlocking:
		return "blocking"
	default:
		return "unknown"
	}
}
