//go:build darwin

package darwin

import "net"

// High-level types returned by this package.
// These are intermediate representations between raw kernel structs
// and the public pkg/net types.

// InterfaceMessage represents a network interface from the kernel.
type InterfaceMessage struct {
	Index int
	Name  string
	Flags uint32
	MTU   int
	Type  uint8 // IFT_ETHER, IFT_LOOPBACK, etc.
	HWAddr net.HardwareAddr
	Stats  InterfaceStats
}

// InterfaceStats holds interface traffic counters.
type InterfaceStats struct {
	RxBytes    uint64
	RxPackets  uint64
	RxErrors   uint64
	RxDropped  uint64
	TxBytes    uint64
	TxPackets  uint64
	TxErrors   uint64
	Collisions uint64
	RxMcast    uint64
	TxMcast    uint64
}

// IfAddr represents an address from getifaddrs.
type IfAddr struct {
	Interface string
	Family    uint8 // unix.AF_INET, unix.AF_INET6, unix.AF_LINK
	IP        net.IP
	Mask      net.IPMask
	Broadcast net.IP
	Peer      net.IP
	HWAddr    net.HardwareAddr
	Flags     uint32
}

// RouteMessage represents a routing table entry.
type RouteMessage struct {
	Destination net.IP
	Mask        net.IPMask
	Gateway     net.IP
	Interface   string
	IfIndex     int
	Flags       int32
	Metric      int
}

// ARPEntry represents an entry in the ARP table.
type ARPEntry struct {
	IP        net.IP
	HWAddr    net.HardwareAddr
	Interface string
	IfIndex   int
	Flags     int32
}

// NDPEntry represents an entry in the NDP (IPv6 neighbor) table.
type NDPEntry struct {
	IP        net.IP
	HWAddr    net.HardwareAddr
	Interface string
	IfIndex   int
	Flags     int32
}

// SocketInfo represents a kernel socket (TCP/UDP/Unix PCB).
type SocketInfo struct {
	Family      uint8
	Protocol    uint8
	LocalAddr   net.IP
	LocalPort   uint16
	RemoteAddr  net.IP
	RemotePort  uint16
	State       uint8
	RecvQ       uint32
	SendQ       uint32
	PID         int32
	ProcessName string
	// Unix socket fields.
	SocketType uint8  // SOCK_STREAM, SOCK_DGRAM
	Path       string // local path for AF_UNIX
}

// Interface types (IFT_*) not in x/sys/unix.
const (
	IFT_ETHER    = 0x6
	IFT_LOOPBACK = 0x18
	IFT_GIF      = 0x37
	IFT_STF      = 0x39
	IFT_IEEE8023 = 0x7
	IFT_BRIDGE   = 0xd1
	IFT_CELLULAR = 0xff
)

// TCP control sysctl identifiers.
const (
	TCPCTL_PCBLIST = 11
)

// TCP states matching XNU kernel tcp_fsm.h.
const (
	TCPS_CLOSED       = 0
	TCPS_LISTEN       = 1
	TCPS_SYN_SENT     = 2
	TCPS_SYN_RECEIVED = 3
	TCPS_ESTABLISHED  = 4
	TCPS_CLOSE_WAIT   = 5
	TCPS_FIN_WAIT_1   = 6
	TCPS_CLOSING      = 7
	TCPS_LAST_ACK     = 8
	TCPS_FIN_WAIT_2   = 9
	TCPS_TIME_WAIT    = 10
)

// TCPStateName maps TCP state numbers to human-readable names.
var TCPStateName = map[uint8]string{
	TCPS_CLOSED:       "CLOSED",
	TCPS_LISTEN:       "LISTEN",
	TCPS_SYN_SENT:     "SYN-SENT",
	TCPS_SYN_RECEIVED: "SYN-RECV",
	TCPS_ESTABLISHED:  "ESTAB",
	TCPS_CLOSE_WAIT:   "CLOSE-WAIT",
	TCPS_FIN_WAIT_1:   "FIN-WAIT-1",
	TCPS_CLOSING:      "CLOSING",
	TCPS_LAST_ACK:     "LAST-ACK",
	TCPS_FIN_WAIT_2:   "FIN-WAIT-2",
	TCPS_TIME_WAIT:    "TIME-WAIT",
}

// InterfaceTypeName maps IFT_* constants to human-readable names.
var InterfaceTypeName = map[uint8]string{
	IFT_ETHER:    "ether",
	IFT_LOOPBACK: "loopback",
	IFT_GIF:      "gif",
	IFT_STF:      "stf",
	IFT_IEEE8023: "ether",
	IFT_BRIDGE:   "bridge",
	IFT_CELLULAR: "cellular",
}
