//go:build darwin

package net

import (
	gonet "net"

	"github.com/rgcr/iproute-mac/pkg/darwin"
)

// Raw type aliases — map Backend interface types to pkg/darwin types.
type (
	RawInterface     = darwin.InterfaceMessage
	RawIfAddr        = darwin.IfAddr
	RawRoute         = darwin.RouteMessage
	RawARPEntry      = darwin.ARPEntry
	RawNDPEntry      = darwin.NDPEntry
	RawSocketInfo    = darwin.SocketInfo
	RawBridgeMember   = darwin.BridgeMember
	RawBridgeFDBEntry = darwin.BridgeFDBEntry
	RawMcastAddr      = darwin.McastAddr
	RawMonitorEvent   = darwin.MonitorEvent
	RawWiFiInfo       = darwin.WiFiInfo
)

// New creates a Client backed by the real macOS kernel.
func New() (*Client, error) {
	return &Client{backend: &darwinBackend{}}, nil
}

// darwinBackend implements Backend by delegating to pkg/darwin functions.
type darwinBackend struct{}

func (b *darwinBackend) InterfaceList() ([]RawInterface, error)   { return darwin.InterfaceList() }
func (b *darwinBackend) GetIfAddrs() ([]RawIfAddr, error)         { return darwin.GetIfAddrs() }
func (b *darwinBackend) GetInterfaceFlags(name string) (uint32, error) {
	return darwin.GetInterfaceFlags(name)
}
func (b *darwinBackend) SetInterfaceFlags(name string, flags uint32) error {
	return darwin.SetInterfaceFlags(name, flags)
}
func (b *darwinBackend) SetInterfaceMTU(name string, mtu int) error {
	return darwin.SetInterfaceMTU(name, mtu)
}
func (b *darwinBackend) SetInterfaceHWAddr(name string, addr gonet.HardwareAddr) error {
	return darwin.SetInterfaceHWAddr(name, addr)
}
func (b *darwinBackend) AddIPv4Addr(name string, addr, mask, broadcast gonet.IP) error {
	return darwin.AddIPv4Addr(name, addr, mask, broadcast)
}
func (b *darwinBackend) DelIPv4Addr(name string, addr gonet.IP) error {
	return darwin.DelIPv4Addr(name, addr)
}
func (b *darwinBackend) AddIPv6Addr(name string, addr gonet.IP, prefixLen int) error {
	return darwin.AddIPv6Addr(name, addr, prefixLen)
}
func (b *darwinBackend) DelIPv6Addr(name string, addr gonet.IP) error {
	return darwin.DelIPv6Addr(name, addr)
}
func (b *darwinBackend) RouteList(family int) ([]RawRoute, error) {
	return darwin.RouteList(family)
}
func (b *darwinBackend) RouteGet(dst gonet.IP) (*RawRoute, error) {
	return darwin.RouteGet(dst)
}
func (b *darwinBackend) RouteAdd(route *RawRoute) error { return darwin.RouteAdd(route) }
func (b *darwinBackend) RouteDel(route *RawRoute) error { return darwin.RouteDel(route) }
func (b *darwinBackend) ARPTable() ([]RawARPEntry, error)       { return darwin.ARPTable() }
func (b *darwinBackend) NDPTable() ([]RawNDPEntry, error)       { return darwin.NDPTable() }
func (b *darwinBackend) NeighAdd(ip gonet.IP, hwAddr gonet.HardwareAddr, iface string) error {
	return darwin.NeighAdd(ip, hwAddr, iface)
}
func (b *darwinBackend) NeighDel(ip gonet.IP, iface string) error {
	return darwin.NeighDel(ip, iface)
}
func (b *darwinBackend) NeighFlush(iface string, family int) error {
	return darwin.NeighFlush(iface, family)
}
func (b *darwinBackend) TCPSocketList() ([]RawSocketInfo, error)  { return darwin.TCPSocketList() }
func (b *darwinBackend) UDPSocketList() ([]RawSocketInfo, error)  { return darwin.UDPSocketList() }
func (b *darwinBackend) UnixSocketList() ([]RawSocketInfo, error) { return darwin.UnixSocketList() }
func (b *darwinBackend) BridgeMembers(bridge string) ([]RawBridgeMember, error) {
	return darwin.BridgeMembers(bridge)
}
func (b *darwinBackend) BridgeFDB(bridge string) ([]RawBridgeFDBEntry, error) {
	return darwin.BridgeFDB(bridge)
}
func (b *darwinBackend) MulticastAddrs() ([]RawMcastAddr, error) {
	return darwin.MulticastAddrs()
}
func (b *darwinBackend) Monitor(eventCh chan<- RawMonitorEvent, stopCh <-chan struct{}) error {
	return darwin.Monitor(eventCh, stopCh)
}
func (b *darwinBackend) WiFiInterfaces() []string {
	return darwin.WiFiInterfaces()
}
func (b *darwinBackend) WiFiStatus(ifname string) (*RawWiFiInfo, error) {
	return darwin.WiFiStatus(ifname)
}
