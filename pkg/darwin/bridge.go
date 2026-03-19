//go:build darwin

package darwin

/*
#include <stdint.h>
#include <string.h>
#include <sys/ioctl.h>
#include <net/if.h>
#include <net/ethernet.h>

// Bridge ioctl commands via SIOCGDRVSPEC/SIOCSDRVSPEC.
// From XNU bsd/net/if_bridgevar.h (PRIVATE header).
#define BRDGADD         0
#define BRDGDEL         1
#define BRDGGIFFLGS     2
#define BRDGSIFFLGS     3
#define BRDGGIFS        6
#define BRDGRTS         7
#define BRDGSADDR       8
#define BRDGDADDR       11
#define BRDGFLUSH       12

#ifndef SIOCGDRVSPEC
#define SIOCGDRVSPEC    _IOWR('i', 123, struct ifdrv)
#endif
#ifndef SIOCSDRVSPEC
#define SIOCSDRVSPEC    _IOW('i', 124, struct ifdrv)
#endif

#pragma pack(4)

struct ifbreq_c {
    char     ifbr_ifsname[IFNAMSIZ];
    uint32_t ifbr_ifsflags;
    uint32_t ifbr_stpflags;
    uint32_t ifbr_path_cost;
    uint8_t  ifbr_portno;
    uint8_t  ifbr_priority;
    uint8_t  ifbr_proto;
    uint8_t  ifbr_role;
    uint8_t  ifbr_state;
    uint32_t ifbr_addrcnt;
    uint32_t ifbr_addrmax;
    uint32_t ifbr_addrexceeded;
    uint8_t  pad[32];
};

struct ifbifconf_c {
    uint32_t ifbic_len;
    union {
        void            *ifbicu_buf;
        struct ifbreq_c *ifbicu_req;
    } ifbic_ifbicu;
};

struct ifbareq_c {
    char          ifba_ifsname[IFNAMSIZ];
    unsigned long ifba_expire;
    uint8_t       ifba_flags;
    uint8_t       ifba_dst[ETHER_ADDR_LEN];
    uint16_t      ifba_vlan;
};

struct ifbaconf_c {
    uint32_t ifbac_len;
    union {
        void             *ifbacu_buf;
        struct ifbareq_c *ifbacu_req;
    } ifbac_ifbacu;
};

#pragma pack()
*/
import "C"

import (
	"fmt"
	"net"
	"syscall"
	"unsafe"
)

// Bridge member flags.
const (
	IFBIF_LEARNING = 0x0001
	IFBIF_DISCOVER = 0x0002
	IFBIF_STP      = 0x0004
	IFBIF_SPAN     = 0x0008
	IFBIF_STICKY   = 0x0010
	IFBIF_PRIVATE  = 0x0800
	IFBIF_MAC_NAT  = 0x8000
)

// Bridge FDB address flags.
const (
	IFBAF_DYNAMIC = 0x00
	IFBAF_STATIC  = 0x01
)

// STP states.
const (
	BridgeSTDisabled   = 0
	BridgeSTListening  = 1
	BridgeSTLearning   = 2
	BridgeSTForwarding = 3
	BridgeSTBlocking   = 4
)

// BridgeMember represents a bridge port/member interface.
type BridgeMember struct {
	Name     string
	Flags    uint32
	STPState uint8
	Port     uint8
	Priority uint8
	PathCost uint32
	Role     uint8
	Proto    uint8
}

// BridgeFDBEntry represents a forwarding database entry.
type BridgeFDBEntry struct {
	Interface string
	HWAddr    net.HardwareAddr
	Flags     uint8
	VLAN      uint16
	Expire    uint64
}

// BridgeMembers returns all member interfaces of a bridge.
func BridgeMembers(bridge string) ([]BridgeMember, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return nil, fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	const maxMembers = 64
	buf := make([]C.struct_ifbreq_c, maxMembers)

	var bifc C.struct_ifbifconf_c
	bifc.ifbic_len = C.uint32_t(maxMembers * C.sizeof_struct_ifbreq_c)
	*(*unsafe.Pointer)(unsafe.Pointer(&bifc.ifbic_ifbicu[0])) = unsafe.Pointer(&buf[0])

	var ifd C.struct_ifdrv
	copyIfName(&ifd.ifd_name[0], bridge)
	ifd.ifd_cmd = C.BRDGGIFS
	ifd.ifd_len = C.ulong(C.sizeof_struct_ifbifconf_c)
	ifd.ifd_data = unsafe.Pointer(&bifc)

	if err := drvspecGet(fd, &ifd); err != nil {
		return nil, fmt.Errorf("BRDGGIFS %s: %w", bridge, err)
	}

	n := int(bifc.ifbic_len) / int(C.sizeof_struct_ifbreq_c)
	members := make([]BridgeMember, n)
	for i := 0; i < n; i++ {
		br := &buf[i]
		members[i] = BridgeMember{
			Name:     C.GoString(&br.ifbr_ifsname[0]),
			Flags:    uint32(br.ifbr_ifsflags),
			STPState: uint8(br.ifbr_state),
			Port:     uint8(br.ifbr_portno),
			Priority: uint8(br.ifbr_priority),
			PathCost: uint32(br.ifbr_path_cost),
			Role:     uint8(br.ifbr_role),
			Proto:    uint8(br.ifbr_proto),
		}
	}
	return members, nil
}

// BridgeFDB returns the forwarding database of a bridge.
func BridgeFDB(bridge string) ([]BridgeFDBEntry, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return nil, fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	const maxEntries = 1024
	buf := make([]C.struct_ifbareq_c, maxEntries)

	var baconf C.struct_ifbaconf_c
	baconf.ifbac_len = C.uint32_t(maxEntries * C.sizeof_struct_ifbareq_c)
	*(*unsafe.Pointer)(unsafe.Pointer(&baconf.ifbac_ifbacu[0])) = unsafe.Pointer(&buf[0])

	var ifd C.struct_ifdrv
	copyIfName(&ifd.ifd_name[0], bridge)
	ifd.ifd_cmd = C.BRDGRTS
	ifd.ifd_len = C.ulong(C.sizeof_struct_ifbaconf_c)
	ifd.ifd_data = unsafe.Pointer(&baconf)

	if err := drvspecGet(fd, &ifd); err != nil {
		return nil, fmt.Errorf("BRDGRTS %s: %w", bridge, err)
	}

	n := int(baconf.ifbac_len) / int(C.sizeof_struct_ifbareq_c)
	entries := make([]BridgeFDBEntry, n)
	for i := 0; i < n; i++ {
		ba := &buf[i]
		hw := make(net.HardwareAddr, 6)
		for j := 0; j < 6; j++ {
			hw[j] = byte(ba.ifba_dst[j])
		}
		entries[i] = BridgeFDBEntry{
			Interface: C.GoString(&ba.ifba_ifsname[0]),
			HWAddr:    hw,
			Flags:     uint8(ba.ifba_flags),
			VLAN:      uint16(ba.ifba_vlan),
			Expire:    uint64(ba.ifba_expire),
		}
	}
	return entries, nil
}

func copyIfName(dst *C.char, name string) {
	for i := 0; i < len(name) && i < C.IFNAMSIZ-1; i++ {
		*(*C.char)(unsafe.Pointer(uintptr(unsafe.Pointer(dst)) + uintptr(i))) = C.char(name[i])
	}
}

func drvspecGet(fd int, ifd *C.struct_ifdrv) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(C.SIOCGDRVSPEC), uintptr(unsafe.Pointer(ifd)))
	if errno != 0 {
		return errno
	}
	return nil
}
