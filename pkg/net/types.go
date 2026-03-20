package net

import gonet "net"

// --- Enumerations ---

// Family represents an address family.
type Family uint8

const (
	FamilyIPv4 Family = 2  // AF_INET
	FamilyIPv6 Family = 30 // AF_INET6 (macOS)
	FamilyAll  Family = 0  // any
)

// OperState represents the operational state of a link.
type OperState uint8

const (
	OperUnknown        OperState = iota // IF_OPER_UNKNOWN
	OperNotPresent                      // IF_OPER_NOTPRESENT
	OperDown                            // IF_OPER_DOWN
	OperLowerLayerDown                  // IF_OPER_LOWERLAYERDOWN
	OperDormant                         // IF_OPER_DORMANT
	OperUp                              // IF_OPER_UP
)

// LinkFlags mirrors IFF_* flags, compatible with Linux values.
type LinkFlags uint32

const (
	FlagUp           LinkFlags = 0x1
	FlagBroadcast    LinkFlags = 0x2
	FlagLoopback     LinkFlags = 0x8
	FlagPointToPoint LinkFlags = 0x10
	FlagRunning      LinkFlags = 0x40
	FlagNoARP        LinkFlags = 0x80
	FlagPromisc      LinkFlags = 0x100
	FlagAllMulti     LinkFlags = 0x200
	FlagMulticast    LinkFlags = 0x8000
)

// Scope represents the scope of an address or route.
type Scope uint8

const (
	ScopeUniverse Scope = 0   // RT_SCOPE_UNIVERSE
	ScopeSite     Scope = 200 // RT_SCOPE_SITE
	ScopeLink     Scope = 253 // RT_SCOPE_LINK
	ScopeHost     Scope = 254 // RT_SCOPE_HOST
	ScopeNowhere  Scope = 255 // RT_SCOPE_NOWHERE
)

// RouteType represents the type of a route.
type RouteType uint8

const (
	RouteUnicast     RouteType = iota // RTN_UNICAST
	RouteLocal                        // RTN_LOCAL
	RouteBroadcast                    // RTN_BROADCAST
	RouteMulticast                    // RTN_MULTICAST
	RouteBlackhole                    // RTN_BLACKHOLE
	RouteUnreachable                  // RTN_UNREACHABLE
	RouteProhibit                     // RTN_PROHIBIT
)

// RouteFlags are per-route flags from the kernel.
type RouteFlags uint32

const (
	RouteFlagUp      RouteFlags = 0x1       // RTF_UP
	RouteFlagGateway RouteFlags = 0x2       // RTF_GATEWAY
	RouteFlagHost    RouteFlags = 0x4       // RTF_HOST
	RouteFlagReject  RouteFlags = 0x8       // RTF_REJECT
	RouteFlagDynamic RouteFlags = 0x10      // RTF_DYNAMIC
	RouteFlagStatic  RouteFlags = 0x800     // RTF_STATIC
	RouteFlagBlkhole    RouteFlags = 0x1000    // RTF_BLACKHOLE
	RouteFlagLLInfo     RouteFlags = 0x400     // RTF_LLINFO
	RouteFlagLocal      RouteFlags = 0x200000  // RTF_LOCAL
	RouteFlagBcast      RouteFlags = 0x400000  // RTF_BROADCAST
	RouteFlagMcast      RouteFlags = 0x800000  // RTF_MULTICAST
	RouteFlagIfScope    RouteFlags = 0x1000000 // RTF_IFSCOPE
	RouteFlagWasCloned  RouteFlags = 0x20000   // RTF_WASCLONED
)

// AddrFlags represents flags on an address.
type AddrFlags uint32

const (
	AddrFlagSecondary  AddrFlags = 0x01
	AddrFlagNoDad      AddrFlags = 0x02
	AddrFlagDeprecated AddrFlags = 0x20
	AddrFlagTentative  AddrFlags = 0x40
	AddrFlagPermanent  AddrFlags = 0x80
)

// NeighborState represents the NUD state of a neighbor entry.
type NeighborState uint16

const (
	NeighNone       NeighborState = 0x00
	NeighIncomplete NeighborState = 0x01
	NeighReachable  NeighborState = 0x02
	NeighStale      NeighborState = 0x04
	NeighDelay      NeighborState = 0x08
	NeighProbe      NeighborState = 0x10
	NeighFailed     NeighborState = 0x20
	NeighNoARP      NeighborState = 0x40
	NeighPermanent  NeighborState = 0x80
)

// MonitorType selects which events to listen for.
type MonitorType uint8

const (
	MonitorLink MonitorType = iota
	MonitorAddr
	MonitorRoute
	MonitorNeigh
	MonitorAll
)

// --- Bridge types ---

// BridgePort represents a bridge member port.
type BridgePort struct {
	Name     string
	Bridge   string
	Flags    uint32
	STPState string
	Port     uint8
	Priority uint8
	PathCost uint32
}

// BridgeFDBEntry represents a bridge forwarding database entry.
type BridgeFDBEntry struct {
	HWAddr    gonet.HardwareAddr
	Interface string
	Bridge    string
	VLAN      uint16
	Flags     string // "static", "dynamic"
}

// --- Multicast types ---

// McastEntry represents a multicast group membership.
type McastEntry struct {
	Interface string
	Family    string // "inet", "inet6", "link"
	Group     string // IP or MAC address string
}

// --- Tunnel types ---

// TunnelInfo represents a tunnel interface.
type TunnelInfo struct {
	Name  string
	Type  string // "utun", "gif", "stf"
	MTU   int
	Flags LinkFlags
	Up    bool
}

// --- Wi-Fi types ---

// WiFiInfo represents Wi-Fi interface details.
type WiFiInfo struct {
	Interface string
	SSID      string
	BSSID     string
	Channel   int
	Band      string  // "2.4GHz", "5GHz", "6GHz"
	RSSI      int     // dBm
	Noise     int     // dBm
	TxRate    float64 // Mbps
	TxPower   int     // mW
	Security  string
}

// --- Domain types ---

// Link represents a network interface.
type Link struct {
	Index         int
	Name          string
	Flags         LinkFlags
	MTU           int
	HardwareAddr  gonet.HardwareAddr
	BroadcastAddr gonet.HardwareAddr
	OperState     OperState
	Type          string // "ether", "loopback", "gif", ...
	Master        string // bridge master (if any)
	Stats         *LinkStats
}

// LinkStats holds interface traffic counters.
type LinkStats struct {
	RxBytes    uint64
	RxPackets  uint64
	RxErrors   uint64
	RxDropped  uint64
	TxBytes    uint64
	TxPackets  uint64
	TxErrors   uint64
	TxDropped  uint64
	Collisions uint64
	RxMcast    uint64
	TxMcast    uint64
}

// Addr represents an IP address assigned to an interface.
type Addr struct {
	IP        gonet.IP
	Mask      gonet.IPMask
	Broadcast gonet.IP
	Peer      gonet.IP
	Scope     Scope
	Label     string
	Interface string
	Family    Family
	Flags     AddrFlags
}

// PrefixLen returns the CIDR prefix length of the address mask.
func (a *Addr) PrefixLen() int {
	ones, _ := a.Mask.Size()
	return ones
}

// IPNet returns the address as a *gonet.IPNet.
func (a *Addr) IPNet() *gonet.IPNet {
	return &gonet.IPNet{IP: a.IP, Mask: a.Mask}
}

// Route represents a routing table entry.
type Route struct {
	Destination *gonet.IPNet
	Gateway     gonet.IP
	Source      gonet.IP
	Interface   string
	IfIndex     int
	Flags       RouteFlags
	Metric      int
	Scope       Scope
	Type        RouteType
	Family      Family
}

// Neighbor represents an ARP/NDP table entry.
type Neighbor struct {
	IP           gonet.IP
	HardwareAddr gonet.HardwareAddr
	Interface    string
	State        NeighborState
	Family       Family
}

// Socket represents a network socket.
type Socket struct {
	Protocol    string // "tcp", "udp"
	State       string // "ESTAB", "LISTEN", ...
	RecvQ       uint64
	SendQ       uint64
	LocalAddr   string
	LocalPort   uint16
	RemoteAddr  string
	RemotePort  uint16
	PID         int
	ProcessName string
}

// Event represents a network change event from the monitor.
type Event struct {
	Type    MonitorType
	Message string
}

// SocketStats holds summary statistics for ss -s.
type SocketStats struct {
	Total int      `json:"total"`
	TCP   TCPStats `json:"tcp"`
	UDP   int      `json:"udp"`
	Unix  int      `json:"unix"`
}

// TCPStats holds TCP-specific summary counters.
type TCPStats struct {
	Total     int `json:"total"`
	Estab     int `json:"estab"`
	Listen    int `json:"listen"`
	CloseWait int `json:"close_wait"`
	TimeWait  int `json:"time_wait"`
	SynSent   int `json:"syn_sent"`
	SynRecv   int `json:"syn_recv"`
	FinWait   int `json:"fin_wait"`
}

// --- Option structs ---

// LinkSetOptions configures a LinkSet call.
type LinkSetOptions struct {
	MTU      *int
	HWAddr   gonet.HardwareAddr
	Name     *string
	Up       *bool
	ARP      *bool
	Promisc  *bool
	AllMulti *bool
}

// AddrFilterOptions filters AddrList results.
type AddrFilterOptions struct {
	Interface string
	Family    Family
	Scope     Scope
	Label     string
}

// AddrAddOptions configures an AddrAdd call.
type AddrAddOptions struct {
	Broadcast gonet.IP
	Label     string
	Peer      gonet.IP
}

// RouteFilterOptions filters RouteList results.
type RouteFilterOptions struct {
	Family    Family
	Interface string
	Type      *RouteType
	Scope     *Scope
	Default   bool
	Cache     bool // include cloned/cache routes (hidden by default)
}

// NeighFilterOptions filters NeighList / NeighFlush results.
type NeighFilterOptions struct {
	Interface string
	Family    Family
	State     *NeighborState
}

// SocketFilterOptions filters SocketList results.
type SocketFilterOptions struct {
	TCP       bool
	UDP       bool
	Unix      bool
	Listening bool
	All       bool
	Family    Family
	Resolve   bool
}

// --- String methods ---

func (f Family) String() string {
	switch f {
	case FamilyIPv4:
		return "inet"
	case FamilyIPv6:
		return "inet6"
	default:
		return "any"
	}
}

func (s Scope) String() string {
	switch s {
	case ScopeUniverse:
		return "global"
	case ScopeSite:
		return "site"
	case ScopeLink:
		return "link"
	case ScopeHost:
		return "host"
	case ScopeNowhere:
		return "nowhere"
	default:
		return "unknown"
	}
}

func (o OperState) String() string {
	switch o {
	case OperUp:
		return "UP"
	case OperDown:
		return "DOWN"
	case OperDormant:
		return "DORMANT"
	case OperLowerLayerDown:
		return "LOWERLAYERDOWN"
	case OperNotPresent:
		return "NOT_PRESENT"
	default:
		return "UNKNOWN"
	}
}

func (s NeighborState) String() string {
	switch s {
	case NeighReachable:
		return "REACHABLE"
	case NeighStale:
		return "STALE"
	case NeighDelay:
		return "DELAY"
	case NeighProbe:
		return "PROBE"
	case NeighFailed:
		return "FAILED"
	case NeighIncomplete:
		return "INCOMPLETE"
	case NeighPermanent:
		return "PERMANENT"
	case NeighNoARP:
		return "NOARP"
	default:
		return "NONE"
	}
}

func (t RouteType) String() string {
	switch t {
	case RouteUnicast:
		return "unicast"
	case RouteLocal:
		return "local"
	case RouteBroadcast:
		return "broadcast"
	case RouteMulticast:
		return "multicast"
	case RouteBlackhole:
		return "blackhole"
	case RouteUnreachable:
		return "unreachable"
	case RouteProhibit:
		return "prohibit"
	default:
		return "unicast"
	}
}
