//go:build darwin

package darwin

/*
#include <ifaddrs.h>
#include <net/if.h>
#include <net/if_dl.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <string.h>
*/
import "C"

import (
	"fmt"
	"net"
	"unsafe"
)

// McastAddr represents a multicast group membership.
type McastAddr struct {
	Interface string
	Family    uint8 // AF_INET, AF_INET6, AF_LINK
	Addr      net.IP
	HWAddr    net.HardwareAddr
}

// MulticastAddrs returns all multicast group memberships.
func MulticastAddrs() ([]McastAddr, error) {
	var ifmap *C.struct_ifmaddrs
	if C.getifmaddrs(&ifmap) != 0 {
		return nil, fmt.Errorf("getifmaddrs failed")
	}
	defer C.freeifmaddrs(ifmap)

	var result []McastAddr
	for ifma := ifmap; ifma != nil; ifma = ifma.ifma_next {
		if ifma.ifma_name == nil || ifma.ifma_addr == nil {
			continue
		}

		// Get interface name from ifma_name (sockaddr_dl).
		sdl := (*C.struct_sockaddr_dl)(unsafe.Pointer(ifma.ifma_name))
		nameLen := int(sdl.sdl_nlen)
		if nameLen <= 0 || nameLen > C.IF_NAMESIZE {
			continue
		}
		ifname := C.GoStringN(&sdl.sdl_data[0], C.int(nameLen))

		sa := (*C.struct_sockaddr)(unsafe.Pointer(ifma.ifma_addr))
		entry := McastAddr{Interface: ifname}

		switch sa.sa_family {
		case C.AF_INET:
			sin := (*C.struct_sockaddr_in)(unsafe.Pointer(sa))
			addr := (*[4]byte)(unsafe.Pointer(&sin.sin_addr))
			entry.Family = uint8(C.AF_INET)
			entry.Addr = net.IPv4(addr[0], addr[1], addr[2], addr[3])

		case C.AF_INET6:
			sin6 := (*C.struct_sockaddr_in6)(unsafe.Pointer(sa))
			entry.Family = uint8(C.AF_INET6)
			entry.Addr = make(net.IP, net.IPv6len)
			copy(entry.Addr, (*[16]byte)(unsafe.Pointer(&sin6.sin6_addr))[:])

		case C.AF_LINK:
			dl := (*C.struct_sockaddr_dl)(unsafe.Pointer(sa))
			alen := int(dl.sdl_alen)
			if alen > 0 {
				entry.Family = uint8(C.AF_LINK)
				entry.HWAddr = make(net.HardwareAddr, alen)
				// sdl_data contains name followed by address bytes.
				data := (*[64]byte)(unsafe.Pointer(&dl.sdl_data[0]))
				nlen := int(dl.sdl_nlen)
				for i := 0; i < alen && nlen+i < 64; i++ {
					entry.HWAddr[i] = data[nlen+i]
				}
			}

		default:
			continue
		}

		result = append(result, entry)
	}

	return result, nil
}
