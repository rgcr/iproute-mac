package net

import gonet "net"

// Backend abstracts low-level OS operations for testability.
// The production implementation calls into pkg/darwin.
type Backend interface {
	// Interfaces
	InterfaceList() ([]RawInterface, error)
	GetIfAddrs() ([]RawIfAddr, error)
	GetInterfaceFlags(name string) (uint32, error)
	SetInterfaceFlags(name string, flags uint32) error
	SetInterfaceMTU(name string, mtu int) error
	SetInterfaceHWAddr(name string, addr gonet.HardwareAddr) error

	// Addresses
	AddIPv4Addr(name string, addr, mask, broadcast gonet.IP) error
	DelIPv4Addr(name string, addr gonet.IP) error
	AddIPv6Addr(name string, addr gonet.IP, prefixLen int) error
	DelIPv6Addr(name string, addr gonet.IP) error

	// Routes
	RouteList(family int) ([]RawRoute, error)
	RouteGet(dst gonet.IP) (*RawRoute, error)
	RouteAdd(route *RawRoute) error
	RouteDel(route *RawRoute) error

	// Neighbors
	ARPTable() ([]RawARPEntry, error)
	NDPTable() ([]RawNDPEntry, error)
	NeighAdd(ip gonet.IP, hwAddr gonet.HardwareAddr, iface string) error
	NeighDel(ip gonet.IP, iface string) error
	NeighFlush(iface string, family int) error

	// Sockets
	TCPSocketList() ([]RawSocketInfo, error)
	UDPSocketList() ([]RawSocketInfo, error)
	UnixSocketList() ([]RawSocketInfo, error)

	// Bridge
	BridgeMembers(bridge string) ([]RawBridgeMember, error)
	BridgeFDB(bridge string) ([]RawBridgeFDBEntry, error)

	// Multicast
	MulticastAddrs() ([]RawMcastAddr, error)

	// Monitor
	Monitor(eventCh chan<- RawMonitorEvent, stopCh <-chan struct{}) error

	// Wi-Fi
	WiFiInterfaces() []string
	WiFiStatus(ifname string) (*RawWiFiInfo, error)
}

// Client provides high-level network operations for macOS.
type Client struct {
	backend Backend
}

// NewWithBackend creates a Client with a custom backend (for testing).
func NewWithBackend(b Backend) *Client {
	return &Client{backend: b}
}
