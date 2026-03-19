//go:build darwin

package darwin

import (
	"fmt"
	"net"
	"syscall"
	"unsafe"
)

const ifNameSize = 16

// ifreq is the Go representation of struct ifreq (32 bytes).
type ifreq struct {
	Name [ifNameSize]byte
	Data [16]byte // union: flags (int32), mtu (int32), addr, etc.
}

// ifaliasreq is the Go representation of struct ifaliasreq (64 bytes).
// Used for SIOCAIFADDR (add IPv4 address).
type ifaliasreq struct {
	Name      [ifNameSize]byte
	Addr      sockaddrIn // ifra_addr
	BroadAddr sockaddrIn // ifra_broadaddr
	Mask      sockaddrIn // ifra_mask
}

// sockaddrIn mirrors struct sockaddr_in (16 bytes).
type sockaddrIn struct {
	Len    uint8
	Family uint8
	Port   uint16
	Addr   [4]byte
	Zero   [8]byte
}

// sockaddrIn6 mirrors struct sockaddr_in6 (28 bytes).
type sockaddrIn6 struct {
	Len      uint8
	Family   uint8
	Port     uint16
	Flowinfo uint32
	Addr     [16]byte
	ScopeID  uint32
}

// in6Addrlifetime mirrors struct in6_addrlifetime (24 bytes on arm64).
type in6Addrlifetime struct {
	Expire    int64  // ia6t_expire (time_t = int64 on arm64)
	Preferred int64  // ia6t_preferred
	Vltime    uint32 // ia6t_vltime
	Pltime    uint32 // ia6t_pltime
}

// in6Aliasreq mirrors struct in6_aliasreq (128 bytes).
// Used for SIOCAIFADDR_IN6 (add IPv6 address).
type in6Aliasreq struct {
	Name       [ifNameSize]byte
	Addr       sockaddrIn6     // ifra_addr
	DstAddr    sockaddrIn6     // ifra_dstaddr
	PrefixMask sockaddrIn6     // ifra_prefixmask
	Flags      int32           // ifra_flags
	Lifetime   in6Addrlifetime // ifra_lifetime
}

// in6Ifreq mirrors struct in6_ifreq.
// Used for SIOCDIFADDR_IN6 (delete IPv6 address).
type in6Ifreq struct {
	Name [ifNameSize]byte
	Addr sockaddrIn6
	_    [244]byte // padding to match 288 byte size
}

// ioctl constants not in x/sys/unix.
const (
	siocAIFADDR_IN6 = 0x8080691a
	siocDIFADDR_IN6 = 0x81206919
)

func setIfName(dst *[ifNameSize]byte, name string) {
	copy(dst[:], name)
}

func newSockaddrIn(ip net.IP) sockaddrIn {
	sa := sockaddrIn{
		Len:    16,
		Family: syscall.AF_INET,
	}
	copy(sa.Addr[:], ip.To4())
	return sa
}

func newSockaddrIn6(ip net.IP) sockaddrIn6 {
	sa := sockaddrIn6{
		Len:    28,
		Family: syscall.AF_INET6,
	}
	copy(sa.Addr[:], ip.To16())
	return sa
}

// SetInterfaceFlags sets the interface flags (e.g., IFF_UP).
func SetInterfaceFlags(name string, flags uint32) error {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	var req ifreq
	setIfName(&req.Name, name)
	*(*uint32)(unsafe.Pointer(&req.Data[0])) = flags

	if err := ioctlReq(fd, syscall.SIOCSIFFLAGS, unsafe.Pointer(&req)); err != nil {
		return fmt.Errorf("SIOCSIFFLAGS %s: %w", name, err)
	}
	return nil
}

// GetInterfaceFlags returns the current interface flags.
func GetInterfaceFlags(name string) (uint32, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return 0, fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	var req ifreq
	setIfName(&req.Name, name)

	if err := ioctlReq(fd, syscall.SIOCGIFFLAGS, unsafe.Pointer(&req)); err != nil {
		return 0, fmt.Errorf("SIOCGIFFLAGS %s: %w", name, err)
	}
	return *(*uint32)(unsafe.Pointer(&req.Data[0])), nil
}

// SetInterfaceMTU sets the interface MTU.
func SetInterfaceMTU(name string, mtu int) error {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	var req ifreq
	setIfName(&req.Name, name)
	*(*int32)(unsafe.Pointer(&req.Data[0])) = int32(mtu)

	if err := ioctlReq(fd, syscall.SIOCSIFMTU, unsafe.Pointer(&req)); err != nil {
		return fmt.Errorf("SIOCSIFMTU %s: %w", name, err)
	}
	return nil
}

// SetInterfaceHWAddr sets the interface hardware (MAC) address.
func SetInterfaceHWAddr(name string, addr net.HardwareAddr) error {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	var req ifreq
	setIfName(&req.Name, name)
	req.Data[0] = byte(len(addr)) // sa_len
	req.Data[1] = syscall.AF_LINK // sa_family
	copy(req.Data[2:], addr)

	if err := ioctlReq(fd, syscall.SIOCSIFLLADDR, unsafe.Pointer(&req)); err != nil {
		return fmt.Errorf("SIOCSIFLLADDR %s: %w", name, err)
	}
	return nil
}

// AddIPv4Addr adds an IPv4 address to an interface.
func AddIPv4Addr(name string, addr, mask, broadcast net.IP) error {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	var req ifaliasreq
	setIfName(&req.Name, name)
	req.Addr = newSockaddrIn(addr)
	req.Mask = newSockaddrIn(mask)
	if broadcast != nil {
		req.BroadAddr = newSockaddrIn(broadcast)
	}

	if err := ioctlReq(fd, syscall.SIOCAIFADDR, unsafe.Pointer(&req)); err != nil {
		return fmt.Errorf("SIOCAIFADDR %s %s: %w", name, addr, err)
	}
	return nil
}

// DelIPv4Addr removes an IPv4 address from an interface.
func DelIPv4Addr(name string, addr net.IP) error {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	var req ifreq
	setIfName(&req.Name, name)
	sa := newSockaddrIn(addr)
	*(*sockaddrIn)(unsafe.Pointer(&req.Data[0])) = sa

	if err := ioctlReq(fd, syscall.SIOCDIFADDR, unsafe.Pointer(&req)); err != nil {
		return fmt.Errorf("SIOCDIFADDR %s %s: %w", name, addr, err)
	}
	return nil
}

// AddIPv6Addr adds an IPv6 address to an interface.
func AddIPv6Addr(name string, addr net.IP, prefixLen int) error {
	fd, err := syscall.Socket(syscall.AF_INET6, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	var req in6Aliasreq
	setIfName(&req.Name, name)
	req.Addr = newSockaddrIn6(addr)
	req.PrefixMask = prefixMask6(prefixLen)
	req.Lifetime.Vltime = 0xffffffff // infinite
	req.Lifetime.Pltime = 0xffffffff // infinite

	if err := ioctlReq(fd, siocAIFADDR_IN6, unsafe.Pointer(&req)); err != nil {
		return fmt.Errorf("SIOCAIFADDR_IN6 %s %s/%d: %w", name, addr, prefixLen, err)
	}
	return nil
}

// DelIPv6Addr removes an IPv6 address from an interface.
func DelIPv6Addr(name string, addr net.IP) error {
	fd, err := syscall.Socket(syscall.AF_INET6, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return fmt.Errorf("open socket: %w", err)
	}
	defer syscall.Close(fd)

	var req in6Ifreq
	setIfName(&req.Name, name)
	req.Addr = newSockaddrIn6(addr)

	if err := ioctlReq(fd, siocDIFADDR_IN6, unsafe.Pointer(&req)); err != nil {
		return fmt.Errorf("SIOCDIFADDR_IN6 %s %s: %w", name, addr, err)
	}
	return nil
}

// prefixMask6 builds a sockaddr_in6 representing a prefix mask.
func prefixMask6(prefixLen int) sockaddrIn6 {
	sa := sockaddrIn6{
		Len:    28,
		Family: syscall.AF_INET6,
	}
	for i := 0; i < prefixLen/8; i++ {
		sa.Addr[i] = 0xff
	}
	if rem := prefixLen % 8; rem > 0 {
		sa.Addr[prefixLen/8] = byte(0xff << (8 - rem))
	}
	return sa
}

// ioctlReq is a thin wrapper around syscall.Syscall for ioctl calls.
func ioctlReq(fd int, req uint64, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(req), uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}
