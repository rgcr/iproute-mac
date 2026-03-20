//go:build darwin

package net

import (
	"errors"
	"fmt"
	gonet "net"
	"syscall"
	"testing"

	"github.com/rgcr/iproute-mac/pkg/darwin"
)

// mockBackend implements Backend for testing.
type mockBackend struct {
	interfaces  []RawInterface
	addrs       []RawIfAddr
	routes      []RawRoute
	arpEntries  []RawARPEntry
	ndpEntries  []RawNDPEntry
	tcpSockets  []RawSocketInfo
	udpSockets  []RawSocketInfo
	unixSockets []RawSocketInfo
	flags       map[string]uint32
	setFlagErr  error
	setMTUErr   error
	setHWErr    error
	addIPv4Err  error
	delIPv4Err  error
	addIPv6Err  error
	delIPv6Err  error
	routeAddErr  error
	routeDelErr  error
	neighAddErr   error
	neighDelErr   error
	neighFlushErr error
	bridgeMembers []RawBridgeMember
	bridgeFDB     []RawBridgeFDBEntry
	mcastAddrs    []RawMcastAddr
}

func (m *mockBackend) InterfaceList() ([]RawInterface, error) { return m.interfaces, nil }
func (m *mockBackend) GetIfAddrs() ([]RawIfAddr, error)       { return m.addrs, nil }
func (m *mockBackend) GetInterfaceFlags(name string) (uint32, error) {
	if f, ok := m.flags[name]; ok {
		return f, nil
	}
	return 0, errors.New("not found")
}
func (m *mockBackend) SetInterfaceFlags(name string, flags uint32) error {
	if m.setFlagErr != nil {
		return m.setFlagErr
	}
	if m.flags == nil {
		m.flags = make(map[string]uint32)
	}
	m.flags[name] = flags
	return nil
}
func (m *mockBackend) SetInterfaceMTU(name string, mtu int) error { return m.setMTUErr }
func (m *mockBackend) SetInterfaceHWAddr(name string, addr gonet.HardwareAddr) error {
	return m.setHWErr
}
func (m *mockBackend) AddIPv4Addr(name string, addr, mask, broadcast gonet.IP) error {
	return m.addIPv4Err
}
func (m *mockBackend) DelIPv4Addr(name string, addr gonet.IP) error  { return m.delIPv4Err }
func (m *mockBackend) AddIPv6Addr(name string, addr gonet.IP, prefixLen int) error {
	return m.addIPv6Err
}
func (m *mockBackend) DelIPv6Addr(name string, addr gonet.IP) error  { return m.delIPv6Err }
func (m *mockBackend) RouteList(family int) ([]RawRoute, error)      { return m.routes, nil }
func (m *mockBackend) RouteGet(dst gonet.IP) (*RawRoute, error) {
	if len(m.routes) > 0 {
		return &m.routes[0], nil
	}
	return nil, errors.New("no route")
}
func (m *mockBackend) RouteAdd(route *RawRoute) error        { return m.routeAddErr }
func (m *mockBackend) RouteDel(route *RawRoute) error        { return m.routeDelErr }
func (m *mockBackend) ARPTable() ([]RawARPEntry, error)      { return m.arpEntries, nil }
func (m *mockBackend) NDPTable() ([]RawNDPEntry, error)      { return m.ndpEntries, nil }
func (m *mockBackend) NeighAdd(ip gonet.IP, hwAddr gonet.HardwareAddr, iface string) error {
	return m.neighAddErr
}
func (m *mockBackend) NeighDel(ip gonet.IP, iface string) error {
	return m.neighDelErr
}
func (m *mockBackend) NeighFlush(iface string, family int) error {
	return m.neighFlushErr
}
func (m *mockBackend) TCPSocketList() ([]RawSocketInfo, error)  { return m.tcpSockets, nil }
func (m *mockBackend) UDPSocketList() ([]RawSocketInfo, error)  { return m.udpSockets, nil }
func (m *mockBackend) UnixSocketList() ([]RawSocketInfo, error) { return m.unixSockets, nil }
func (m *mockBackend) BridgeMembers(bridge string) ([]RawBridgeMember, error) {
	return m.bridgeMembers, nil
}
func (m *mockBackend) BridgeFDB(bridge string) ([]RawBridgeFDBEntry, error) {
	return m.bridgeFDB, nil
}
func (m *mockBackend) MulticastAddrs() ([]RawMcastAddr, error) {
	return m.mcastAddrs, nil
}
func (m *mockBackend) Monitor(eventCh chan<- RawMonitorEvent, stopCh <-chan struct{}) error {
	<-stopCh
	return nil
}
func (m *mockBackend) WiFiInterfaces() []string { return nil }
func (m *mockBackend) WiFiStatus(ifname string) (*RawWiFiInfo, error) {
	return nil, fmt.Errorf("no wifi")
}

// --- Link tests ---

func TestLinkList(t *testing.T) {
	m := &mockBackend{
		interfaces: []RawInterface{
			{Index: 1, Name: "lo0", Flags: 0x8049, MTU: 16384, Type: 0x18},
			{Index: 14, Name: "en0", Flags: 0x8863, MTU: 1500, Type: 0x6,
				HWAddr: gonet.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}},
		},
	}
	c := NewWithBackend(m)
	links, err := c.LinkList()
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 {
		t.Fatalf("expected 2 links, got %d", len(links))
	}
	if links[0].Name != "lo0" || links[0].Type != "loopback" {
		t.Errorf("lo0: name=%q type=%q", links[0].Name, links[0].Type)
	}
	if links[0].OperState != OperUp {
		t.Errorf("lo0: expected OperUp, got %v", links[0].OperState)
	}
	if links[1].Name != "en0" || links[1].Type != "ether" {
		t.Errorf("en0: name=%q type=%q", links[1].Name, links[1].Type)
	}
	if links[1].HardwareAddr.String() != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("en0: hwaddr=%v", links[1].HardwareAddr)
	}
}

func TestLinkGet_Found(t *testing.T) {
	m := &mockBackend{
		interfaces: []RawInterface{
			{Index: 1, Name: "lo0", Flags: 0x8049, MTU: 16384, Type: 0x18},
		},
	}
	c := NewWithBackend(m)
	link, err := c.LinkGet("lo0")
	if err != nil {
		t.Fatal(err)
	}
	if link.Name != "lo0" {
		t.Errorf("expected lo0, got %q", link.Name)
	}
}

func TestLinkGet_NotFound(t *testing.T) {
	m := &mockBackend{}
	c := NewWithBackend(m)
	_, err := c.LinkGet("nonexistent")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestLinkSetUp(t *testing.T) {
	m := &mockBackend{
		flags: map[string]uint32{"en0": 0x8862}, // UP not set
	}
	c := NewWithBackend(m)
	if err := c.LinkSetUp("en0"); err != nil {
		t.Fatal(err)
	}
	if m.flags["en0"]&uint32(FlagUp) == 0 {
		t.Error("UP flag not set after LinkSetUp")
	}
}

func TestLinkSetDown(t *testing.T) {
	m := &mockBackend{
		flags: map[string]uint32{"en0": 0x8863}, // UP set
	}
	c := NewWithBackend(m)
	if err := c.LinkSetDown("en0"); err != nil {
		t.Fatal(err)
	}
	if m.flags["en0"]&uint32(FlagUp) != 0 {
		t.Error("UP flag still set after LinkSetDown")
	}
}

func TestLinkSet_Options(t *testing.T) {
	m := &mockBackend{
		flags: map[string]uint32{"en0": uint32(FlagUp | FlagBroadcast | FlagMulticast)},
	}
	c := NewWithBackend(m)

	// Set promisc on.
	tr := true
	err := c.LinkSet("en0", LinkSetOptions{Promisc: &tr})
	if err != nil {
		t.Fatal(err)
	}
	if m.flags["en0"]&uint32(FlagPromisc) == 0 {
		t.Error("PROMISC not set")
	}

	// Set promisc off.
	f := false
	err = c.LinkSet("en0", LinkSetOptions{Promisc: &f})
	if err != nil {
		t.Fatal(err)
	}
	if m.flags["en0"]&uint32(FlagPromisc) != 0 {
		t.Error("PROMISC still set")
	}

	// Rename → ErrNotSupported.
	name := "eth0"
	err = c.LinkSet("en0", LinkSetOptions{Name: &name})
	if !errors.Is(err, ErrNotSupported) {
		t.Errorf("expected ErrNotSupported for rename, got %v", err)
	}
}

func TestInterfaceTypeName(t *testing.T) {
	tests := []struct {
		t    uint8
		want string
	}{
		{0x6, "ether"},
		{0x7, "ether"},
		{0x18, "loopback"},
		{0x37, "gif"},
		{0x39, "stf"},
		{0xd1, "bridge"},
		{0xff, "cellular"},
		{0x42, "unknown"},
	}
	for _, tt := range tests {
		got := interfaceTypeName(tt.t)
		if got != tt.want {
			t.Errorf("interfaceTypeName(0x%x) = %q, want %q", tt.t, got, tt.want)
		}
	}
}

func TestOperStateDerivation(t *testing.T) {
	tests := []struct {
		flags uint32
		want  OperState
	}{
		{0x8049, OperUp},          // UP | LOOPBACK | RUNNING | MULTICAST
		{0x8863, OperUp},          // UP | BROADCAST | RUNNING | PROMISC | MULTICAST
		{0x8001, OperDown},        // UP but no RUNNING
		{0x8000, OperDown},        // MULTICAST only, no UP
		{0, OperDown},             // nothing
	}
	for _, tt := range tests {
		raw := RawInterface{Flags: tt.flags}
		link := convertInterface(raw)
		if link.OperState != tt.want {
			t.Errorf("flags=0x%x: got %v, want %v", tt.flags, link.OperState, tt.want)
		}
	}
}

// --- Addr tests ---

func TestAddrList_FilterByInterface(t *testing.T) {
	m := &mockBackend{
		addrs: []RawIfAddr{
			{Interface: "en0", Family: syscall.AF_INET, IP: gonet.ParseIP("10.0.0.1"), Mask: gonet.CIDRMask(24, 32)},
			{Interface: "lo0", Family: syscall.AF_INET, IP: gonet.ParseIP("127.0.0.1"), Mask: gonet.CIDRMask(8, 32)},
			{Interface: "en0", Family: syscall.AF_LINK, HWAddr: gonet.HardwareAddr{1, 2, 3, 4, 5, 6}},
		},
	}
	c := NewWithBackend(m)
	addrs, err := c.AddrList(AddrFilterOptions{Interface: "en0"})
	if err != nil {
		t.Fatal(err)
	}
	if len(addrs) != 1 {
		t.Fatalf("expected 1 addr, got %d", len(addrs))
	}
	if addrs[0].IP.String() != "10.0.0.1" {
		t.Errorf("expected 10.0.0.1, got %s", addrs[0].IP)
	}
}

func TestAddrList_FilterByFamily(t *testing.T) {
	m := &mockBackend{
		addrs: []RawIfAddr{
			{Interface: "en0", Family: syscall.AF_INET, IP: gonet.ParseIP("10.0.0.1")},
			{Interface: "en0", Family: syscall.AF_INET6, IP: gonet.ParseIP("fe80::1")},
		},
	}
	c := NewWithBackend(m)

	addrs, _ := c.AddrList(AddrFilterOptions{Family: FamilyIPv4})
	if len(addrs) != 1 || addrs[0].Family != FamilyIPv4 {
		t.Errorf("IPv4 filter: got %d addrs", len(addrs))
	}

	addrs, _ = c.AddrList(AddrFilterOptions{Family: FamilyIPv6})
	if len(addrs) != 1 || addrs[0].Family != FamilyIPv6 {
		t.Errorf("IPv6 filter: got %d addrs", len(addrs))
	}

	addrs, _ = c.AddrList(AddrFilterOptions{Family: FamilyAll})
	if len(addrs) != 2 {
		t.Errorf("All filter: expected 2, got %d", len(addrs))
	}
}

func TestAddrList_SkipsLinkLayer(t *testing.T) {
	m := &mockBackend{
		addrs: []RawIfAddr{
			{Interface: "en0", Family: syscall.AF_LINK, HWAddr: gonet.HardwareAddr{1, 2, 3, 4, 5, 6}},
			{Interface: "en0", Family: syscall.AF_INET, IP: gonet.ParseIP("10.0.0.1")},
		},
	}
	c := NewWithBackend(m)
	addrs, _ := c.AddrList(AddrFilterOptions{})
	if len(addrs) != 1 {
		t.Errorf("expected 1 addr (AF_LINK skipped), got %d", len(addrs))
	}
}

func TestAddrScope(t *testing.T) {
	tests := []struct {
		ip   string
		want Scope
	}{
		{"127.0.0.1", ScopeHost},
		{"::1", ScopeHost},
		{"fe80::1", ScopeLink},
		{"169.254.1.1", ScopeLink},
		{"10.0.0.1", ScopeUniverse},
		{"2001:db8::1", ScopeUniverse},
	}
	for _, tt := range tests {
		got := addrScope(gonet.ParseIP(tt.ip))
		if got != tt.want {
			t.Errorf("addrScope(%s) = %v, want %v", tt.ip, got, tt.want)
		}
	}
}

func TestAddrAdd_IPv4(t *testing.T) {
	m := &mockBackend{}
	c := NewWithBackend(m)
	_, ipnet, _ := gonet.ParseCIDR("10.0.0.1/24")
	ipnet.IP = gonet.ParseIP("10.0.0.1")
	err := c.AddrAdd("en0", ipnet, AddrAddOptions{})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAddrAdd_NilAddr(t *testing.T) {
	c := NewWithBackend(&mockBackend{})
	err := c.AddrAdd("en0", nil, AddrAddOptions{})
	if !errors.Is(err, ErrInvalidArg) {
		t.Errorf("expected ErrInvalidArg, got %v", err)
	}
}

func TestAddrDel_NilAddr(t *testing.T) {
	c := NewWithBackend(&mockBackend{})
	err := c.AddrDel("en0", nil)
	if !errors.Is(err, ErrInvalidArg) {
		t.Errorf("expected ErrInvalidArg, got %v", err)
	}
}

// --- Route tests ---

func TestRouteList_FilterByFamily(t *testing.T) {
	m := &mockBackend{
		routes: []RawRoute{
			{Destination: gonet.ParseIP("0.0.0.0"), Mask: gonet.CIDRMask(0, 32), Gateway: gonet.ParseIP("192.168.1.1"), Interface: "en0"},
			{Destination: gonet.ParseIP("10.0.0.0"), Mask: gonet.CIDRMask(24, 32), Interface: "en0"},
		},
	}
	c := NewWithBackend(m)
	routes, err := c.RouteList(RouteFilterOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(routes))
	}
}

func TestRouteList_FilterDefault(t *testing.T) {
	m := &mockBackend{
		routes: []RawRoute{
			{Destination: gonet.ParseIP("0.0.0.0"), Mask: gonet.CIDRMask(0, 32), Gateway: gonet.ParseIP("192.168.1.1"), Interface: "en0"},
			{Destination: gonet.ParseIP("10.0.0.0"), Mask: gonet.CIDRMask(24, 32), Interface: "en0"},
		},
	}
	c := NewWithBackend(m)
	routes, err := c.RouteList(RouteFilterOptions{Default: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 {
		t.Fatalf("expected 1 default route, got %d", len(routes))
	}
}

func TestRouteList_FilterByInterface(t *testing.T) {
	m := &mockBackend{
		routes: []RawRoute{
			{Destination: gonet.ParseIP("10.0.0.0"), Mask: gonet.CIDRMask(24, 32), Interface: "en0"},
			{Destination: gonet.ParseIP("172.16.0.0"), Mask: gonet.CIDRMask(16, 32), Interface: "utun0"},
		},
	}
	c := NewWithBackend(m)
	routes, _ := c.RouteList(RouteFilterOptions{Interface: "utun0"})
	if len(routes) != 1 || routes[0].Interface != "utun0" {
		t.Errorf("interface filter failed: got %d routes", len(routes))
	}
}

func TestRouteGet(t *testing.T) {
	m := &mockBackend{
		routes: []RawRoute{
			{Destination: gonet.ParseIP("0.0.0.0"), Mask: gonet.CIDRMask(0, 32), Gateway: gonet.ParseIP("192.168.1.1"), Interface: "en0"},
		},
	}
	c := NewWithBackend(m)
	rt, err := c.RouteGet(gonet.ParseIP("8.8.8.8"))
	if err != nil {
		t.Fatal(err)
	}
	if rt.Gateway.String() != "192.168.1.1" {
		t.Errorf("expected gw 192.168.1.1, got %s", rt.Gateway)
	}
}

func TestRouteTypeFromFlags(t *testing.T) {
	tests := []struct {
		flags int32
		want  RouteType
	}{
		{0, RouteUnicast},
		{int32(RouteFlagLocal), RouteLocal},
		{int32(RouteFlagBcast), RouteBroadcast},
		{int32(RouteFlagMcast), RouteMulticast},
		{int32(RouteFlagBlkhole), RouteBlackhole},
		{int32(RouteFlagReject), RouteUnreachable},
	}
	for _, tt := range tests {
		got := routeTypeFromFlags(tt.flags)
		if got != tt.want {
			t.Errorf("routeTypeFromFlags(%d) = %v, want %v", tt.flags, got, tt.want)
		}
	}
}

func TestIsDefaultRoute(t *testing.T) {
	tests := []struct {
		name string
		rt   Route
		want bool
	}{
		{"nil dst", Route{}, true},
		{"0.0.0.0/0", Route{Destination: &gonet.IPNet{IP: gonet.ParseIP("0.0.0.0"), Mask: gonet.CIDRMask(0, 32)}}, true},
		{"::/0", Route{Destination: &gonet.IPNet{IP: gonet.ParseIP("::"), Mask: gonet.CIDRMask(0, 128)}}, true},
		{"10.0.0.0/24", Route{Destination: &gonet.IPNet{IP: gonet.ParseIP("10.0.0.0"), Mask: gonet.CIDRMask(24, 32)}}, false},
	}
	for _, tt := range tests {
		got := isDefaultRoute(tt.rt)
		if got != tt.want {
			t.Errorf("%s: isDefaultRoute = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// --- Neighbor tests ---

func TestNeighList_All(t *testing.T) {
	m := &mockBackend{
		arpEntries: []RawARPEntry{
			{IP: gonet.ParseIP("192.168.1.1"), HWAddr: gonet.HardwareAddr{1, 2, 3, 4, 5, 6}, Interface: "en0"},
		},
		ndpEntries: []RawNDPEntry{
			{IP: gonet.ParseIP("fe80::1"), HWAddr: gonet.HardwareAddr{0xa, 0xb, 0xc, 0xd, 0xe, 0xf}, Interface: "en0"},
		},
	}
	c := NewWithBackend(m)
	neighs, err := c.NeighList(NeighFilterOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(neighs) != 2 {
		t.Fatalf("expected 2 neighbors, got %d", len(neighs))
	}
	if neighs[0].Family != FamilyIPv4 {
		t.Errorf("first neigh: expected IPv4, got %v", neighs[0].Family)
	}
	if neighs[1].Family != FamilyIPv6 {
		t.Errorf("second neigh: expected IPv6, got %v", neighs[1].Family)
	}
}

func TestNeighList_FilterIPv4Only(t *testing.T) {
	m := &mockBackend{
		arpEntries: []RawARPEntry{
			{IP: gonet.ParseIP("192.168.1.1"), Interface: "en0"},
		},
		ndpEntries: []RawNDPEntry{
			{IP: gonet.ParseIP("fe80::1"), Interface: "en0"},
		},
	}
	c := NewWithBackend(m)
	neighs, _ := c.NeighList(NeighFilterOptions{Family: FamilyIPv4})
	if len(neighs) != 1 {
		t.Fatalf("expected 1, got %d", len(neighs))
	}
}

func TestNeighList_FilterByInterface(t *testing.T) {
	m := &mockBackend{
		arpEntries: []RawARPEntry{
			{IP: gonet.ParseIP("192.168.1.1"), Interface: "en0"},
			{IP: gonet.ParseIP("10.0.0.1"), Interface: "utun0"},
		},
	}
	c := NewWithBackend(m)
	neighs, _ := c.NeighList(NeighFilterOptions{Interface: "en0"})
	if len(neighs) != 1 || neighs[0].Interface != "en0" {
		t.Errorf("interface filter: got %d", len(neighs))
	}
}

func TestNeighAdd_Valid(t *testing.T) {
	c := NewWithBackend(&mockBackend{})
	err := c.NeighAdd(Neighbor{
		IP:           gonet.ParseIP("192.168.1.100"),
		HardwareAddr: gonet.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
		Interface:    "en0",
	})
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestNeighAdd_MissingIP(t *testing.T) {
	c := NewWithBackend(&mockBackend{})
	err := c.NeighAdd(Neighbor{
		HardwareAddr: gonet.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
		Interface:    "en0",
	})
	if !errors.Is(err, ErrInvalidArg) {
		t.Errorf("expected ErrInvalidArg, got %v", err)
	}
}

func TestNeighAdd_MissingHWAddr(t *testing.T) {
	c := NewWithBackend(&mockBackend{})
	err := c.NeighAdd(Neighbor{
		IP:        gonet.ParseIP("192.168.1.100"),
		Interface: "en0",
	})
	if !errors.Is(err, ErrInvalidArg) {
		t.Errorf("expected ErrInvalidArg, got %v", err)
	}
}

func TestNeighAdd_MissingInterface(t *testing.T) {
	c := NewWithBackend(&mockBackend{})
	err := c.NeighAdd(Neighbor{
		IP:           gonet.ParseIP("192.168.1.100"),
		HardwareAddr: gonet.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
	})
	if !errors.Is(err, ErrInvalidArg) {
		t.Errorf("expected ErrInvalidArg, got %v", err)
	}
}

func TestNeighAdd_EPERM(t *testing.T) {
	c := NewWithBackend(&mockBackend{neighAddErr: syscall.EPERM})
	err := c.NeighAdd(Neighbor{
		IP:           gonet.ParseIP("192.168.1.100"),
		HardwareAddr: gonet.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
		Interface:    "en0",
	})
	if !errors.Is(err, ErrPermission) {
		t.Errorf("expected ErrPermission, got %v", err)
	}
}

func TestNeighDel_Valid(t *testing.T) {
	c := NewWithBackend(&mockBackend{})
	err := c.NeighDel(Neighbor{
		IP:        gonet.ParseIP("192.168.1.100"),
		Interface: "en0",
	})
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestNeighDel_MissingIP(t *testing.T) {
	c := NewWithBackend(&mockBackend{})
	err := c.NeighDel(Neighbor{Interface: "en0"})
	if !errors.Is(err, ErrInvalidArg) {
		t.Errorf("expected ErrInvalidArg, got %v", err)
	}
}

func TestNeighDel_ENOENT(t *testing.T) {
	c := NewWithBackend(&mockBackend{neighDelErr: syscall.ESRCH})
	err := c.NeighDel(Neighbor{
		IP:        gonet.ParseIP("192.168.1.100"),
		Interface: "en0",
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestNeighFlush(t *testing.T) {
	c := NewWithBackend(&mockBackend{})
	err := c.NeighFlush(NeighFilterOptions{Interface: "en0"})
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestNeighFlush_EPERM(t *testing.T) {
	c := NewWithBackend(&mockBackend{neighFlushErr: syscall.EPERM})
	err := c.NeighFlush(NeighFilterOptions{})
	if !errors.Is(err, ErrPermission) {
		t.Errorf("expected ErrPermission, got %v", err)
	}
}

// --- Socket tests ---

func TestSocketList_TCPOnly(t *testing.T) {
	m := &mockBackend{
		tcpSockets: []RawSocketInfo{
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_ESTABLISHED,
				LocalAddr: gonet.ParseIP("127.0.0.1"), LocalPort: 80},
		},
		udpSockets: []RawSocketInfo{
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_UDP,
				LocalAddr: gonet.ParseIP("0.0.0.0"), LocalPort: 53},
		},
	}
	c := NewWithBackend(m)
	socks, err := c.SocketList(SocketFilterOptions{TCP: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(socks) != 1 || socks[0].Protocol != "tcp" {
		t.Errorf("expected 1 TCP socket, got %d", len(socks))
	}
}

func TestSocketList_UDPOnly(t *testing.T) {
	m := &mockBackend{
		tcpSockets: []RawSocketInfo{
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_ESTABLISHED,
				LocalAddr: gonet.ParseIP("127.0.0.1"), LocalPort: 80},
		},
		udpSockets: []RawSocketInfo{
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_UDP,
				LocalAddr: gonet.ParseIP("0.0.0.0"), LocalPort: 53},
		},
	}
	c := NewWithBackend(m)
	socks, err := c.SocketList(SocketFilterOptions{UDP: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(socks) != 1 || socks[0].Protocol != "udp" {
		t.Errorf("expected 1 UDP socket, got %d", len(socks))
	}
}

func TestSocketList_DefaultShowsBoth(t *testing.T) {
	m := &mockBackend{
		tcpSockets: []RawSocketInfo{
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_ESTABLISHED,
				LocalAddr: gonet.ParseIP("127.0.0.1"), LocalPort: 80},
		},
		udpSockets: []RawSocketInfo{
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_UDP,
				LocalAddr: gonet.ParseIP("0.0.0.0"), LocalPort: 53},
		},
	}
	c := NewWithBackend(m)
	socks, _ := c.SocketList(SocketFilterOptions{All: true})
	if len(socks) != 2 {
		t.Errorf("expected 2 sockets (both protocols), got %d", len(socks))
	}
}

func TestSocketList_ListeningFilter(t *testing.T) {
	m := &mockBackend{
		tcpSockets: []RawSocketInfo{
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_LISTEN,
				LocalAddr: gonet.ParseIP("0.0.0.0"), LocalPort: 80},
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_ESTABLISHED,
				LocalAddr: gonet.ParseIP("127.0.0.1"), LocalPort: 8080},
		},
	}
	c := NewWithBackend(m)
	socks, _ := c.SocketList(SocketFilterOptions{TCP: true, Listening: true})
	if len(socks) != 1 || socks[0].State != "LISTEN" {
		t.Errorf("expected 1 LISTEN socket, got %d", len(socks))
	}
}

func TestSocketList_FamilyFilter(t *testing.T) {
	m := &mockBackend{
		tcpSockets: []RawSocketInfo{
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_ESTABLISHED,
				LocalAddr: gonet.ParseIP("127.0.0.1"), LocalPort: 80},
			{Family: syscall.AF_INET6, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_ESTABLISHED,
				LocalAddr: gonet.ParseIP("::1"), LocalPort: 443},
		},
	}
	c := NewWithBackend(m)
	socks, _ := c.SocketList(SocketFilterOptions{TCP: true, All: true, Family: FamilyIPv4})
	if len(socks) != 1 {
		t.Errorf("expected 1 IPv4 socket, got %d", len(socks))
	}
}

func TestSocketList_DefaultHidesListenAndClosed(t *testing.T) {
	m := &mockBackend{
		tcpSockets: []RawSocketInfo{
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_LISTEN,
				LocalAddr: gonet.ParseIP("0.0.0.0"), LocalPort: 80},
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_CLOSED,
				LocalAddr: gonet.ParseIP("127.0.0.1"), LocalPort: 0},
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_ESTABLISHED,
				LocalAddr: gonet.ParseIP("127.0.0.1"), LocalPort: 8080},
			{Family: syscall.AF_INET, Protocol: syscall.IPPROTO_TCP, State: darwin.TCPS_TIME_WAIT,
				LocalAddr: gonet.ParseIP("127.0.0.1"), LocalPort: 9090},
		},
	}
	c := NewWithBackend(m)
	// Default: no -a, no -l → hide LISTEN, CLOSED, TIME_WAIT.
	socks, _ := c.SocketList(SocketFilterOptions{TCP: true})
	if len(socks) != 1 || socks[0].State != "ESTAB" {
		t.Errorf("expected 1 ESTAB, got %d sockets", len(socks))
		for _, s := range socks {
			t.Logf("  %s %s", s.Protocol, s.State)
		}
	}
}

// --- String method tests ---

func TestFamilyString(t *testing.T) {
	tests := []struct {
		f    Family
		want string
	}{
		{FamilyIPv4, "inet"},
		{FamilyIPv6, "inet6"},
		{FamilyAll, "any"},
	}
	for _, tt := range tests {
		if got := tt.f.String(); got != tt.want {
			t.Errorf("Family(%d).String() = %q, want %q", tt.f, got, tt.want)
		}
	}
}

func TestScopeString(t *testing.T) {
	tests := []struct {
		s    Scope
		want string
	}{
		{ScopeUniverse, "global"},
		{ScopeLink, "link"},
		{ScopeHost, "host"},
		{ScopeNowhere, "nowhere"},
		{ScopeSite, "site"},
		{Scope(99), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.s.String(); got != tt.want {
			t.Errorf("Scope(%d).String() = %q, want %q", tt.s, got, tt.want)
		}
	}
}

func TestOperStateString(t *testing.T) {
	tests := []struct {
		o    OperState
		want string
	}{
		{OperUp, "UP"},
		{OperDown, "DOWN"},
		{OperUnknown, "UNKNOWN"},
		{OperDormant, "DORMANT"},
	}
	for _, tt := range tests {
		if got := tt.o.String(); got != tt.want {
			t.Errorf("OperState(%d).String() = %q, want %q", tt.o, got, tt.want)
		}
	}
}

func TestNeighborStateString(t *testing.T) {
	tests := []struct {
		s    NeighborState
		want string
	}{
		{NeighReachable, "REACHABLE"},
		{NeighStale, "STALE"},
		{NeighPermanent, "PERMANENT"},
		{NeighFailed, "FAILED"},
		{NeighNone, "NONE"},
	}
	for _, tt := range tests {
		if got := tt.s.String(); got != tt.want {
			t.Errorf("NeighborState(%d).String() = %q, want %q", tt.s, got, tt.want)
		}
	}
}

func TestRouteTypeString(t *testing.T) {
	tests := []struct {
		r    RouteType
		want string
	}{
		{RouteUnicast, "unicast"},
		{RouteLocal, "local"},
		{RouteBroadcast, "broadcast"},
		{RouteMulticast, "multicast"},
		{RouteBlackhole, "blackhole"},
		{RouteUnreachable, "unreachable"},
		{RouteProhibit, "prohibit"},
	}
	for _, tt := range tests {
		if got := tt.r.String(); got != tt.want {
			t.Errorf("RouteType(%d).String() = %q, want %q", tt.r, got, tt.want)
		}
	}
}

func TestAddrPrefixLen(t *testing.T) {
	a := &Addr{Mask: gonet.CIDRMask(24, 32)}
	if a.PrefixLen() != 24 {
		t.Errorf("PrefixLen = %d, want 24", a.PrefixLen())
	}
}

func TestAddrIPNet(t *testing.T) {
	a := &Addr{IP: gonet.ParseIP("10.0.0.1"), Mask: gonet.CIDRMask(24, 32)}
	ipnet := a.IPNet()
	if ipnet.IP.String() != "10.0.0.1" {
		t.Errorf("IPNet.IP = %s", ipnet.IP)
	}
	ones, _ := ipnet.Mask.Size()
	if ones != 24 {
		t.Errorf("IPNet.Mask prefix = %d", ones)
	}
}

// --- Error wrapping tests ---

func TestWrapSyscallErr_EPERM(t *testing.T) {
	err := wrapSyscallErr("set up en0", syscall.EPERM)
	if !errors.Is(err, ErrPermission) {
		t.Errorf("expected ErrPermission, got: %v", err)
	}
	if err.Error() != "set up en0: operation requires root privileges" {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestWrapSyscallErr_EACCES(t *testing.T) {
	err := wrapSyscallErr("open socket", syscall.EACCES)
	if !errors.Is(err, ErrPermission) {
		t.Errorf("expected ErrPermission, got: %v", err)
	}
}

func TestWrapSyscallErr_ENOENT(t *testing.T) {
	err := wrapSyscallErr("route del", syscall.ENOENT)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestWrapSyscallErr_ENXIO(t *testing.T) {
	err := wrapSyscallErr("get flags", syscall.ENXIO)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestWrapSyscallErr_EEXIST(t *testing.T) {
	err := wrapSyscallErr("route add", syscall.EEXIST)
	if !errors.Is(err, ErrExists) {
		t.Errorf("expected ErrExists, got: %v", err)
	}
}

func TestWrapSyscallErr_EINVAL(t *testing.T) {
	err := wrapSyscallErr("set mtu", syscall.EINVAL)
	if !errors.Is(err, ErrInvalidArg) {
		t.Errorf("expected ErrInvalidArg, got: %v", err)
	}
}

func TestWrapSyscallErr_OtherErrno(t *testing.T) {
	err := wrapSyscallErr("something", syscall.EBUSY)
	if errors.Is(err, ErrPermission) || errors.Is(err, ErrNotFound) {
		t.Errorf("should not match sentinel errors, got: %v", err)
	}
	// Should still contain the original errno.
	if !errors.Is(err, syscall.EBUSY) {
		t.Errorf("expected EBUSY in chain, got: %v", err)
	}
}

func TestWrapSyscallErr_NonSyscall(t *testing.T) {
	err := wrapSyscallErr("something", errors.New("random error"))
	if err == nil || err.Error() != "something: random error" {
		t.Errorf("unexpected: %v", err)
	}
}

func TestWrapSyscallErr_Nil(t *testing.T) {
	if wrapSyscallErr("something", nil) != nil {
		t.Error("expected nil for nil input")
	}
}

func TestLinkSetUp_EPERM(t *testing.T) {
	m := &mockBackend{
		flags:      map[string]uint32{"en0": 0},
		setFlagErr: syscall.EPERM,
	}
	c := NewWithBackend(m)
	err := c.LinkSetUp("en0")
	if !errors.Is(err, ErrPermission) {
		t.Errorf("expected ErrPermission, got: %v", err)
	}
}

func TestAddrAdd_EPERM(t *testing.T) {
	m := &mockBackend{
		addIPv4Err: syscall.EPERM,
	}
	c := NewWithBackend(m)
	_, ipnet, _ := gonet.ParseCIDR("10.0.0.1/24")
	ipnet.IP = gonet.ParseIP("10.0.0.1")
	err := c.AddrAdd("en0", ipnet, AddrAddOptions{})
	if !errors.Is(err, ErrPermission) {
		t.Errorf("expected ErrPermission, got: %v", err)
	}
}

func TestRouteAdd_EEXIST(t *testing.T) {
	m := &mockBackend{
		routeAddErr: syscall.EEXIST,
	}
	c := NewWithBackend(m)
	err := c.RouteAdd(Route{
		Destination: &gonet.IPNet{IP: gonet.ParseIP("10.0.0.0"), Mask: gonet.CIDRMask(24, 32)},
		Gateway:     gonet.ParseIP("192.168.1.1"),
	})
	if !errors.Is(err, ErrExists) {
		t.Errorf("expected ErrExists, got: %v", err)
	}
}

func TestRouteDel_ENOENT(t *testing.T) {
	m := &mockBackend{
		routeDelErr: syscall.ESRCH,
	}
	c := NewWithBackend(m)
	err := c.RouteDel(Route{
		Destination: &gonet.IPNet{IP: gonet.ParseIP("10.0.0.0"), Mask: gonet.CIDRMask(24, 32)},
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

// --- Bridge tests ---

func TestBridgeLinkList(t *testing.T) {
	m := &mockBackend{
		interfaces: []RawInterface{
			{Index: 15, Name: "bridge0", Type: 0xd1, Flags: 0x8863},
		},
		bridgeMembers: []RawBridgeMember{
			{Name: "en1", Flags: 0x0003, STPState: 0, Port: 10, Priority: 0, PathCost: 0},
			{Name: "en2", Flags: 0x0003, STPState: 3, Port: 11, Priority: 128, PathCost: 100},
		},
	}
	c := NewWithBackend(m)
	ports, err := c.BridgeLinkList("bridge0")
	if err != nil {
		t.Fatal(err)
	}
	if len(ports) != 2 {
		t.Fatalf("expected 2 ports, got %d", len(ports))
	}
	if ports[0].Name != "en1" || ports[0].Bridge != "bridge0" {
		t.Errorf("port 0: %+v", ports[0])
	}
	if ports[0].STPState != "disabled" {
		t.Errorf("expected disabled, got %s", ports[0].STPState)
	}
	if ports[1].STPState != "forwarding" {
		t.Errorf("expected forwarding, got %s", ports[1].STPState)
	}
}

func TestBridgeLinkList_AllBridges(t *testing.T) {
	m := &mockBackend{
		interfaces: []RawInterface{
			{Index: 1, Name: "lo0", Type: 0x18},
			{Index: 15, Name: "bridge0", Type: 0xd1, Flags: 0x8863},
		},
		bridgeMembers: []RawBridgeMember{
			{Name: "en1", Flags: 0x0003},
		},
	}
	c := NewWithBackend(m)
	ports, err := c.BridgeLinkList("")
	if err != nil {
		t.Fatal(err)
	}
	if len(ports) != 1 {
		t.Fatalf("expected 1 port, got %d", len(ports))
	}
	if ports[0].Bridge != "bridge0" {
		t.Errorf("expected bridge0, got %s", ports[0].Bridge)
	}
}

func TestBridgeFDBList(t *testing.T) {
	m := &mockBackend{
		interfaces: []RawInterface{
			{Index: 15, Name: "bridge0", Type: 0xd1},
		},
		bridgeFDB: []RawBridgeFDBEntry{
			{
				Interface: "en1",
				HWAddr:    gonet.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
				Flags:     0x00,
			},
			{
				Interface: "en2",
				HWAddr:    gonet.HardwareAddr{0x11, 0x22, 0x33, 0x44, 0x55, 0x66},
				Flags:     0x01,
			},
		},
	}
	c := NewWithBackend(m)
	entries, err := c.BridgeFDBList("bridge0")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].Flags != "dynamic" {
		t.Errorf("expected dynamic, got %s", entries[0].Flags)
	}
	if entries[1].Flags != "static" {
		t.Errorf("expected static, got %s", entries[1].Flags)
	}
	if entries[0].Bridge != "bridge0" {
		t.Errorf("expected bridge0, got %s", entries[0].Bridge)
	}
}
// --- Multicast tests ---

func TestMcastList(t *testing.T) {
	m := &mockBackend{
		mcastAddrs: []RawMcastAddr{
			{Interface: "en0", Family: 2, Addr: gonet.IPv4(224, 0, 0, 1)},
			{Interface: "en0", Family: 30, Addr: gonet.ParseIP("ff02::1")},
			{Interface: "lo0", Family: 2, Addr: gonet.IPv4(224, 0, 0, 251)},
		},
	}
	c := NewWithBackend(m)

	// All interfaces.
	entries, err := c.McastList("")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}

	// Filter by interface.
	entries, err = c.McastList("lo0")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Family != "inet" {
		t.Errorf("expected inet, got %s", entries[0].Family)
	}
}

// --- Tunnel tests ---

func TestTunnelList(t *testing.T) {
	m := &mockBackend{
		interfaces: []RawInterface{
			{Index: 1, Name: "lo0", Type: 0x18},
			{Index: 2, Name: "en0", Type: 0x06, Flags: 0x8863},
			{Index: 10, Name: "utun0", Type: 0x00, Flags: 0x8051},
			{Index: 11, Name: "gif0", Type: 0x37, Flags: 0x8010},
		},
	}
	c := NewWithBackend(m)
	tunnels, err := c.TunnelList()
	if err != nil {
		t.Fatal(err)
	}
	if len(tunnels) != 2 {
		t.Fatalf("expected 2 tunnels, got %d", len(tunnels))
	}
	names := map[string]bool{}
	for _, tun := range tunnels {
		names[tun.Name] = true
	}
	if !names["utun0"] || !names["gif0"] {
		t.Errorf("expected utun0 and gif0, got %v", names)
	}
}

// --- Route add/del/replace success tests ---

func TestRouteAdd_Success(t *testing.T) {
	m := &mockBackend{}
	c := NewWithBackend(m)
	_, dst, _ := gonet.ParseCIDR("10.0.0.0/24")
	err := c.RouteAdd(Route{
		Destination: dst,
		Gateway:     gonet.ParseIP("192.168.1.1"),
		Interface:   "en0",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRouteDel_Success(t *testing.T) {
	m := &mockBackend{}
	c := NewWithBackend(m)
	_, dst, _ := gonet.ParseCIDR("10.0.0.0/24")
	err := c.RouteDel(Route{
		Destination: dst,
		Gateway:     gonet.ParseIP("192.168.1.1"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRouteReplace(t *testing.T) {
	m := &mockBackend{}
	c := NewWithBackend(m)
	_, dst, _ := gonet.ParseCIDR("10.0.0.0/24")
	err := c.RouteReplace(Route{
		Destination: dst,
		Gateway:     gonet.ParseIP("192.168.1.1"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRouteReplace_AddFails(t *testing.T) {
	m := &mockBackend{routeAddErr: syscall.EINVAL}
	c := NewWithBackend(m)
	_, dst, _ := gonet.ParseCIDR("10.0.0.0/24")
	err := c.RouteReplace(Route{
		Destination: dst,
		Gateway:     gonet.ParseIP("192.168.1.1"),
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

// --- Socket summary tests ---

func TestSocketSummary(t *testing.T) {
	m := &mockBackend{
		tcpSockets: []RawSocketInfo{
			{State: 4}, // ESTABLISHED
			{State: 4}, // ESTABLISHED
			{State: 1}, // LISTEN
			{State: 5}, // CLOSE_WAIT
			{State: 10}, // TIME_WAIT
		},
		udpSockets: []RawSocketInfo{
			{State: 0},
			{State: 0},
		},
		unixSockets: []RawSocketInfo{
			{State: 0},
		},
	}
	c := NewWithBackend(m)
	stats, err := c.SocketSummary()
	if err != nil {
		t.Fatal(err)
	}
	if stats.TCP.Total != 5 {
		t.Errorf("TCP total: expected 5, got %d", stats.TCP.Total)
	}
	if stats.TCP.Estab != 2 {
		t.Errorf("TCP estab: expected 2, got %d", stats.TCP.Estab)
	}
	if stats.TCP.Listen != 1 {
		t.Errorf("TCP listen: expected 1, got %d", stats.TCP.Listen)
	}
	if stats.TCP.CloseWait != 1 {
		t.Errorf("TCP close_wait: expected 1, got %d", stats.TCP.CloseWait)
	}
	if stats.TCP.TimeWait != 1 {
		t.Errorf("TCP time_wait: expected 1, got %d", stats.TCP.TimeWait)
	}
	if stats.UDP != 2 {
		t.Errorf("UDP: expected 2, got %d", stats.UDP)
	}
	if stats.Unix != 1 {
		t.Errorf("Unix: expected 1, got %d", stats.Unix)
	}
	if stats.Total != 8 {
		t.Errorf("Total: expected 8, got %d", stats.Total)
	}
}

// --- Unix socket tests ---

func TestSocketList_UnixOnly(t *testing.T) {
	m := &mockBackend{
		tcpSockets: []RawSocketInfo{
			{Family: 2, State: 4, LocalPort: 80},
		},
		unixSockets: []RawSocketInfo{
			{Family: 1, State: 0, LocalAddr: gonet.IP{0}, LocalPort: 0},
		},
	}
	c := NewWithBackend(m)
	socks, err := c.SocketList(SocketFilterOptions{
		Unix: true,
		All:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(socks) != 1 {
		t.Fatalf("expected 1 unix socket, got %d", len(socks))
	}
	if socks[0].Protocol != "u_str" {
		t.Errorf("expected u_str, got %s", socks[0].Protocol)
	}
}

// --- Monitor convertMonitorEvent tests ---

func TestConvertMonitorEvent_RouteAdd(t *testing.T) {
	raw := RawMonitorEvent{
		Type:        0x1, // RTM_ADD
		TypeName:    "RTM_ADD",
		Interface:   "en0",
		Destination: gonet.ParseIP("10.0.0.0"),
		Gateway:     gonet.ParseIP("192.168.1.1"),
	}
	ev := convertMonitorEvent(raw, MonitorAll)
	if ev == nil {
		t.Fatal("expected event")
	}
	if ev.Type != MonitorRoute {
		t.Errorf("expected MonitorRoute, got %d", ev.Type)
	}
	if ev.Message == "" {
		t.Error("expected non-empty message")
	}
}

func TestConvertMonitorEvent_RouteDelete(t *testing.T) {
	raw := RawMonitorEvent{
		Type:        0x2, // RTM_DELETE
		TypeName:    "RTM_DELETE",
		Interface:   "en0",
		Destination: gonet.ParseIP("10.0.0.0"),
	}
	ev := convertMonitorEvent(raw, MonitorAll)
	if ev == nil {
		t.Fatal("expected event")
	}
	if ev.Type != MonitorRoute {
		t.Errorf("expected MonitorRoute, got %d", ev.Type)
	}
}

func TestConvertMonitorEvent_NewAddr(t *testing.T) {
	raw := RawMonitorEvent{
		Type:      0xc, // RTM_NEWADDR
		TypeName:  "RTM_NEWADDR",
		Interface: "en0",
		Addr:      gonet.ParseIP("192.168.1.100"),
	}
	ev := convertMonitorEvent(raw, MonitorAll)
	if ev == nil {
		t.Fatal("expected event")
	}
	if ev.Type != MonitorAddr {
		t.Errorf("expected MonitorAddr, got %d", ev.Type)
	}
	if ev.Message == "" {
		t.Error("expected non-empty message")
	}
}

func TestConvertMonitorEvent_DelAddr(t *testing.T) {
	raw := RawMonitorEvent{
		Type:      0xd, // RTM_DELADDR
		TypeName:  "RTM_DELADDR",
		Interface: "en0",
		Addr:      gonet.ParseIP("192.168.1.100"),
	}
	ev := convertMonitorEvent(raw, MonitorAll)
	if ev == nil {
		t.Fatal("expected event")
	}
	if ev.Type != MonitorAddr {
		t.Errorf("expected MonitorAddr, got %d", ev.Type)
	}
}

func TestConvertMonitorEvent_IfInfo(t *testing.T) {
	raw := RawMonitorEvent{
		Type:      0xe, // RTM_IFINFO
		TypeName:  "RTM_IFINFO",
		Interface: "en0",
	}
	ev := convertMonitorEvent(raw, MonitorAll)
	if ev == nil {
		t.Fatal("expected event")
	}
	if ev.Type != MonitorLink {
		t.Errorf("expected MonitorLink, got %d", ev.Type)
	}
}

func TestConvertMonitorEvent_IfInfo2(t *testing.T) {
	raw := RawMonitorEvent{
		Type:      0x12, // RTM_IFINFO2
		TypeName:  "RTM_IFINFO2",
		Interface: "en0",
	}
	ev := convertMonitorEvent(raw, MonitorLink)
	if ev == nil {
		t.Fatal("expected event, filter=MonitorLink should pass")
	}
}

func TestConvertMonitorEvent_FilterRejectsWrongType(t *testing.T) {
	raw := RawMonitorEvent{
		Type:        0x1, // RTM_ADD → route event
		TypeName:    "RTM_ADD",
		Destination: gonet.ParseIP("10.0.0.0"),
	}
	ev := convertMonitorEvent(raw, MonitorLink)
	if ev != nil {
		t.Error("expected nil — route event should be filtered by MonitorLink")
	}
}

func TestConvertMonitorEvent_FilterPassesAll(t *testing.T) {
	raw := RawMonitorEvent{
		Type:     0x1,
		TypeName: "RTM_ADD",
	}
	ev := convertMonitorEvent(raw, MonitorAll)
	if ev == nil {
		t.Error("MonitorAll should pass all events")
	}
}

func TestConvertMonitorEvent_DefaultRoute(t *testing.T) {
	raw := RawMonitorEvent{
		Type:      0x1, // RTM_ADD
		TypeName:  "RTM_ADD",
		Interface: "en0",
		// nil Destination → "default"
	}
	ev := convertMonitorEvent(raw, MonitorAll)
	if ev == nil {
		t.Fatal("expected event")
	}
	if ev.Message == "" || ev.Message != "[ROUTE] RTM_ADD default dev en0" {
		t.Errorf("unexpected message: %q", ev.Message)
	}
}

func TestConvertMonitorEvent_Maddr(t *testing.T) {
	raw := RawMonitorEvent{
		Type:      0xf, // RTM_NEWMADDR
		TypeName:  "RTM_NEWMADDR",
		Interface: "en0",
	}
	ev := convertMonitorEvent(raw, MonitorAll)
	if ev == nil {
		t.Fatal("expected event")
	}
	if ev.Type != MonitorNeigh {
		t.Errorf("expected MonitorNeigh, got %d", ev.Type)
	}
}

func TestConvertMonitorEvent_UnknownType(t *testing.T) {
	raw := RawMonitorEvent{
		Type:      0xff,
		TypeName:  "RTM_255",
		Interface: "en0",
	}
	ev := convertMonitorEvent(raw, MonitorAll)
	if ev == nil {
		t.Fatal("expected event")
	}
	if ev.Type != MonitorAll {
		t.Errorf("expected MonitorAll fallback, got %d", ev.Type)
	}
}

// --- WiFi tests ---

func TestWiFiList_NoInterfaces(t *testing.T) {
	m := &mockBackend{}
	c := NewWithBackend(m)
	wifis, err := c.WiFiList()
	if err != nil {
		t.Fatal(err)
	}
	if len(wifis) != 0 {
		t.Errorf("expected 0 wifi interfaces, got %d", len(wifis))
	}
}

func TestWiFiStatus_NoInterface(t *testing.T) {
	m := &mockBackend{}
	c := NewWithBackend(m)
	_, err := c.WiFiStatus("")
	if err == nil {
		t.Error("expected error for no wifi")
	}
}

// --- Mcast filter by family ---

func TestMcastList_FilterByFamily(t *testing.T) {
	m := &mockBackend{
		mcastAddrs: []RawMcastAddr{
			{Interface: "en0", Family: 2, Addr: gonet.IPv4(224, 0, 0, 1)},
			{Interface: "en0", Family: 30, Addr: gonet.ParseIP("ff02::1")},
			{Interface: "en0", Family: 18, HWAddr: gonet.HardwareAddr{0x01, 0x00, 0x5e, 0x00, 0x00, 0x01}},
			{Interface: "en0", Family: 99}, // unknown family — skipped
		},
	}
	c := NewWithBackend(m)
	entries, err := c.McastList("en0")
	if err != nil {
		t.Fatal(err)
	}
	// Should have 3 entries (inet, inet6, link) — unknown family skipped
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
	families := map[string]bool{}
	for _, e := range entries {
		families[e.Family] = true
	}
	if !families["inet"] || !families["inet6"] || !families["link"] {
		t.Errorf("expected inet/inet6/link families, got %v", families)
	}
}

// --- Tunnel type detection ---

func TestTunnelList_NoTunnels(t *testing.T) {
	m := &mockBackend{
		interfaces: []RawInterface{
			{Index: 1, Name: "lo0", Type: 0x18},
			{Index: 2, Name: "en0", Type: 0x06},
		},
	}
	c := NewWithBackend(m)
	tunnels, err := c.TunnelList()
	if err != nil {
		t.Fatal(err)
	}
	if len(tunnels) != 0 {
		t.Errorf("expected 0 tunnels, got %d", len(tunnels))
	}
}

func TestTunnelList_IpsecDetected(t *testing.T) {
	m := &mockBackend{
		interfaces: []RawInterface{
			{Index: 1, Name: "ipsec0", Type: 0x00, Flags: 0x8051},
		},
	}
	c := NewWithBackend(m)
	tunnels, err := c.TunnelList()
	if err != nil {
		t.Fatal(err)
	}
	if len(tunnels) != 1 {
		t.Fatalf("expected 1, got %d", len(tunnels))
	}
	if tunnels[0].Type != "ipsec" {
		t.Errorf("expected ipsec, got %s", tunnels[0].Type)
	}
}

func TestTunnelList_StfDetected(t *testing.T) {
	m := &mockBackend{
		interfaces: []RawInterface{
			{Index: 5, Name: "stf0", Type: 0x39, Flags: 0},
		},
	}
	c := NewWithBackend(m)
	tunnels, err := c.TunnelList()
	if err != nil {
		t.Fatal(err)
	}
	if len(tunnels) != 1 {
		t.Fatalf("expected 1, got %d", len(tunnels))
	}
	if tunnels[0].Type != "stf" {
		t.Errorf("expected stf, got %s", tunnels[0].Type)
	}
}

// --- Addr.Flags population test ---

func TestAddrList_FlagsPopulated(t *testing.T) {
	m := &mockBackend{
		addrs: []RawIfAddr{
			{
				Interface: "en0",
				Family:    2, // AF_INET
				IP:        gonet.IPv4(192, 168, 1, 100),
				Mask:      gonet.CIDRMask(24, 32),
				Flags:     0x80, // IFF_PERMANENT
			},
		},
	}
	c := NewWithBackend(m)
	addrs, err := c.AddrList(AddrFilterOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(addrs) != 1 {
		t.Fatalf("expected 1 addr, got %d", len(addrs))
	}
	if addrs[0].Flags != AddrFlagPermanent {
		t.Errorf("expected AddrFlagPermanent (0x80), got 0x%x", addrs[0].Flags)
	}
}

// --- Route.IfIndex population test ---

func TestRouteList_IfIndexPopulated(t *testing.T) {
	m := &mockBackend{
		routes: []RawRoute{
			{
				Destination: gonet.IPv4(10, 0, 0, 0),
				Mask:        gonet.CIDRMask(24, 32),
				Gateway:     gonet.IPv4(192, 168, 1, 1),
				Interface:   "en0",
				IfIndex:     14,
				Flags:       0x803, // UP + GATEWAY + STATIC
			},
		},
	}
	c := NewWithBackend(m)
	routes, err := c.RouteList(RouteFilterOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}
	if routes[0].IfIndex != 14 {
		t.Errorf("expected IfIndex 14, got %d", routes[0].IfIndex)
	}
}

// --- Route cache filter tests ---

func TestRouteList_HidesNonMainByDefault(t *testing.T) {
	m := &mockBackend{
		routes: []RawRoute{
			{ // normal unicast — visible
				Destination: gonet.IPv4(0, 0, 0, 0),
				Mask:        gonet.CIDRMask(0, 32),
				Gateway:     gonet.IPv4(192, 168, 1, 1),
				Interface:   "en0",
				Flags:       0x803, // UP + GATEWAY + STATIC
			},
			{ // cloned — hidden
				Destination: gonet.IPv4(8, 8, 8, 8),
				Mask:        gonet.CIDRMask(32, 32),
				Gateway:     gonet.IPv4(192, 168, 1, 1),
				Interface:   "en0",
				Flags:       0x20007, // UP + GATEWAY + HOST + WASCLONED
			},
			{ // multicast — hidden
				Destination: gonet.IPv4(224, 0, 0, 0),
				Mask:        gonet.CIDRMask(4, 32),
				Interface:   "en0",
				Flags:       0x800001, // UP + MULTICAST
			},
			{ // broadcast — hidden
				Destination: gonet.IPv4(192, 168, 1, 255),
				Mask:        gonet.CIDRMask(32, 32),
				Interface:   "en0",
				Flags:       0x400001, // UP + BROADCAST
			},
			{ // local — hidden
				Destination: gonet.IPv4(127, 0, 0, 1),
				Mask:        gonet.CIDRMask(32, 32),
				Interface:   "lo0",
				Flags:       0x200001, // UP + LOCAL
			},
			{ // LLINFO (ARP entry) — hidden
				Destination: gonet.IPv4(192, 168, 1, 1),
				Mask:        gonet.CIDRMask(32, 32),
				Interface:   "en0",
				Flags:       0x407, // UP + GATEWAY + HOST + LLINFO
			},
		},
	}
	c := NewWithBackend(m)
	routes, err := c.RouteList(RouteFilterOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 {
		t.Fatalf("expected 1 route (all non-main hidden), got %d", len(routes))
	}
	if routes[0].Destination.String() != "0.0.0.0/0" {
		t.Errorf("expected default route, got %s", routes[0].Destination)
	}
}

func TestRouteList_CacheShowsAll(t *testing.T) {
	m := &mockBackend{
		routes: []RawRoute{
			{
				Destination: gonet.IPv4(0, 0, 0, 0),
				Mask:        gonet.CIDRMask(0, 32),
				Gateway:     gonet.IPv4(192, 168, 1, 1),
				Interface:   "en0",
				Flags:       0x803,
			},
			{
				Destination: gonet.IPv4(8, 8, 8, 8),
				Mask:        gonet.CIDRMask(32, 32),
				Gateway:     gonet.IPv4(192, 168, 1, 1),
				Interface:   "en0",
				Flags:       0x20007, // WASCLONED
			},
			{
				Destination: gonet.IPv4(224, 0, 0, 0),
				Mask:        gonet.CIDRMask(4, 32),
				Interface:   "en0",
				Flags:       0x800001, // MULTICAST
			},
		},
	}
	c := NewWithBackend(m)
	routes, err := c.RouteList(RouteFilterOptions{Cache: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 3 {
		t.Fatalf("expected 3 routes (cache=true), got %d", len(routes))
	}
}
