package net

import (
	"fmt"
	"syscall"
)

// NeighList returns neighbor (ARP/NDP) entries filtered by options.
func (c *Client) NeighList(opts NeighFilterOptions) ([]Neighbor, error) {
	var result []Neighbor

	if opts.Family == FamilyAll || opts.Family == FamilyIPv4 {
		arp, err := c.backend.ARPTable()
		if err != nil {
			return nil, wrapSyscallErr("list ARP table", err)
		}
		for _, a := range arp {
			n := convertARPEntry(a)
			if opts.Interface != "" && n.Interface != opts.Interface {
				continue
			}
			if opts.State != nil && n.State != *opts.State {
				continue
			}
			result = append(result, n)
		}
	}

	if opts.Family == FamilyAll || opts.Family == FamilyIPv6 {
		ndp, err := c.backend.NDPTable()
		if err != nil {
			return nil, wrapSyscallErr("list NDP table", err)
		}
		for _, n := range ndp {
			neigh := convertNDPEntry(n)
			if opts.Interface != "" && neigh.Interface != opts.Interface {
				continue
			}
			if opts.State != nil && neigh.State != *opts.State {
				continue
			}
			result = append(result, neigh)
		}
	}

	return result, nil
}

// NeighAdd adds a static neighbor entry.
func (c *Client) NeighAdd(neigh Neighbor) error {
	if neigh.IP == nil {
		return fmt.Errorf("neighbor IP: %w", ErrInvalidArg)
	}
	if len(neigh.HardwareAddr) == 0 {
		return fmt.Errorf("neighbor lladdr: %w", ErrInvalidArg)
	}
	if neigh.Interface == "" {
		return fmt.Errorf("neighbor interface: %w", ErrInvalidArg)
	}
	if err := c.backend.NeighAdd(neigh.IP, neigh.HardwareAddr, neigh.Interface); err != nil {
		return wrapSyscallErr(fmt.Sprintf("neigh add %s dev %s", neigh.IP, neigh.Interface), err)
	}
	return nil
}

// NeighDel deletes a neighbor entry.
func (c *Client) NeighDel(neigh Neighbor) error {
	if neigh.IP == nil {
		return fmt.Errorf("neighbor IP: %w", ErrInvalidArg)
	}
	if neigh.Interface == "" {
		return fmt.Errorf("neighbor interface: %w", ErrInvalidArg)
	}
	if err := c.backend.NeighDel(neigh.IP, neigh.Interface); err != nil {
		return wrapSyscallErr(fmt.Sprintf("neigh del %s dev %s", neigh.IP, neigh.Interface), err)
	}
	return nil
}

// NeighFlush deletes all dynamic (non-permanent) neighbor entries matching the filter.
func (c *Client) NeighFlush(opts NeighFilterOptions) error {
	family := syscall.AF_UNSPEC
	switch opts.Family {
	case FamilyIPv4:
		family = syscall.AF_INET
	case FamilyIPv6:
		family = syscall.AF_INET6
	}
	if err := c.backend.NeighFlush(opts.Interface, family); err != nil {
		return wrapSyscallErr("neigh flush", err)
	}
	return nil
}

// convertARPEntry converts a raw darwin ARPEntry to a public Neighbor.
func convertARPEntry(raw RawARPEntry) Neighbor {
	return Neighbor{
		IP:           raw.IP,
		HardwareAddr: raw.HWAddr,
		Interface:    raw.Interface,
		Family:       FamilyIPv4,
		State:        neighStateFromFlags(raw.Flags),
	}
}

// convertNDPEntry converts a raw darwin NDPEntry to a public Neighbor.
func convertNDPEntry(raw RawNDPEntry) Neighbor {
	return Neighbor{
		IP:           raw.IP,
		HardwareAddr: raw.HWAddr,
		Interface:    raw.Interface,
		Family:       FamilyIPv6,
		State:        neighStateFromFlags(raw.Flags),
	}
}

// neighStateFromFlags maps macOS RTF_* flags to a NeighborState.
// macOS doesn't expose NUD states directly; we infer from route flags.
func neighStateFromFlags(flags int32) NeighborState {
	f := uint32(flags)
	if f&syscall.RTF_STATIC != 0 {
		return NeighPermanent
	}
	if len(flagsToHW(f)) > 0 {
		return NeighReachable
	}
	return NeighStale
}

// flagsToHW is a helper — if RTF_REJECT is not set, the entry has HW info.
func flagsToHW(flags uint32) string {
	if flags&syscall.RTF_REJECT != 0 {
		return ""
	}
	return "present"
}
