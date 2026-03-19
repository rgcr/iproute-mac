//go:build darwin

package darwin

import (
	"fmt"
	"net"
	"syscall"
	"unsafe"

	"golang.org/x/net/route"
	xunix "golang.org/x/sys/unix"
)

// InterfaceList returns all network interfaces with their stats.
func InterfaceList() ([]InterfaceMessage, error) {
	rib, err := route.FetchRIB(syscall.AF_UNSPEC, route.RIBType(syscall.NET_RT_IFLIST2), 0)
	if err != nil {
		return nil, fmt.Errorf("fetch interface RIB: %w", err)
	}

	msgs, err := route.ParseRIB(route.RIBType(syscall.NET_RT_IFLIST2), rib)
	if err != nil {
		return nil, fmt.Errorf("parse interface RIB: %w", err)
	}

	statsMap := parseInterfaceStats(rib)

	var result []InterfaceMessage
	for _, msg := range msgs {
		ifm, ok := msg.(*route.InterfaceMessage)
		if !ok {
			continue
		}

		im := InterfaceMessage{
			Index: ifm.Index,
			Name:  ifm.Name,
			Flags: uint32(ifm.Flags),
		}

		for _, s := range ifm.Sys() {
			if metrics, ok := s.(*route.InterfaceMetrics); ok {
				im.MTU = metrics.MTU
				im.Type = uint8(metrics.Type)
			}
		}

		for _, a := range ifm.Addrs {
			if la, ok := a.(*route.LinkAddr); ok && len(la.Addr) > 0 {
				im.HWAddr = make(net.HardwareAddr, len(la.Addr))
				copy(im.HWAddr, la.Addr)
			}
		}

		if stats, ok := statsMap[im.Index]; ok {
			im.Stats = stats
		}

		result = append(result, im)
	}

	return result, nil
}

// parseInterfaceStats walks raw RIB bytes from NET_RT_IFLIST2
// and extracts stats from IfMsghdr2 messages using unsafe cast.
func parseInterfaceStats(rib []byte) map[int]InterfaceStats {
	stats := make(map[int]InterfaceStats)

	for len(rib) >= 4 {
		msgLen := int(*(*uint16)(unsafe.Pointer(&rib[0])))
		if msgLen < 4 || msgLen > len(rib) {
			break
		}

		msgType := rib[3]
		if msgType == syscall.RTM_IFINFO2 && msgLen >= int(xunix.SizeofIfMsghdr2) {
			hdr := (*xunix.IfMsghdr2)(unsafe.Pointer(&rib[0]))
			d := &hdr.Data
			stats[int(hdr.Index)] = InterfaceStats{
				RxPackets:  d.Ipackets,
				RxErrors:   d.Ierrors,
				TxPackets:  d.Opackets,
				TxErrors:   d.Oerrors,
				Collisions: d.Collisions,
				RxBytes:    d.Ibytes,
				TxBytes:    d.Obytes,
				RxMcast:    d.Imcasts,
				TxMcast:    d.Omcasts,
				RxDropped:  d.Iqdrops,
			}
		}

		rib = rib[msgLen:]
	}

	return stats
}
