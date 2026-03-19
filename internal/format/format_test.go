package format

import (
	"bytes"
	"encoding/json"
	"net"
	"strings"
	"testing"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

func testOpts(mode OutputMode) (*Options, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	return &Options{Mode: mode, Writer: buf}, buf
}

// --- Link formatting ---

func TestFormatLinks_Text(t *testing.T) {
	links := []pkgnet.Link{
		{
			Index:        1,
			Name:         "lo0",
			Flags:        pkgnet.FlagUp | pkgnet.FlagLoopback | pkgnet.FlagRunning | pkgnet.FlagMulticast,
			MTU:          16384,
			OperState:    pkgnet.OperUp,
			Type:         "loopback",
			HardwareAddr: nil,
		},
		{
			Index:        14,
			Name:         "en0",
			Flags:        pkgnet.FlagUp | pkgnet.FlagBroadcast | pkgnet.FlagRunning | pkgnet.FlagMulticast,
			MTU:          1500,
			OperState:    pkgnet.OperUp,
			Type:         "ether",
			HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
		},
	}

	opts, buf := testOpts(ModeLinux)
	if err := FormatLinks(opts, links); err != nil {
		t.Fatal(err)
	}
	out := buf.String()

	// Check loopback line.
	if !strings.Contains(out, "1: lo0: <UP,LOOPBACK,RUNNING,MULTICAST> mtu 16384 state UP") {
		t.Errorf("missing lo0 header in:\n%s", out)
	}
	if !strings.Contains(out, "    link/loopback\n") {
		t.Errorf("missing lo0 link line in:\n%s", out)
	}

	// Check ether line.
	if !strings.Contains(out, "14: en0: <UP,BROADCAST,RUNNING,MULTICAST> mtu 1500 state UP") {
		t.Errorf("missing en0 header in:\n%s", out)
	}
	if !strings.Contains(out, "    link/ether aa:bb:cc:dd:ee:ff brd ff:ff:ff:ff:ff:ff") {
		t.Errorf("missing en0 link line in:\n%s", out)
	}
}

func TestFormatLinks_Brief(t *testing.T) {
	links := []pkgnet.Link{
		{Name: "lo0", OperState: pkgnet.OperUp, Type: "loopback"},
		{Name: "en0", OperState: pkgnet.OperDown, Type: "ether", HardwareAddr: net.HardwareAddr{0x11, 0x22, 0x33, 0x44, 0x55, 0x66}},
	}
	opts, buf := testOpts(ModeLinux)
	opts.Brief = true
	if err := FormatLinks(opts, links); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "lo0") || !strings.Contains(out, "UP") {
		t.Errorf("brief missing lo0/UP in:\n%s", out)
	}
	if !strings.Contains(out, "en0") || !strings.Contains(out, "DOWN") {
		t.Errorf("brief missing en0/DOWN in:\n%s", out)
	}
}

func TestFormatLinks_Stats(t *testing.T) {
	links := []pkgnet.Link{
		{
			Index: 1, Name: "lo0", Flags: pkgnet.FlagUp | pkgnet.FlagLoopback,
			MTU: 16384, OperState: pkgnet.OperUp, Type: "loopback",
			Stats: &pkgnet.LinkStats{
				RxBytes: 1000, RxPackets: 10, RxErrors: 1, RxDropped: 2, RxMcast: 3,
				TxBytes: 2000, TxPackets: 20, TxErrors: 4, TxDropped: 5, Collisions: 6,
			},
		},
	}
	opts, buf := testOpts(ModeLinux)
	opts.Stats = true
	if err := FormatLinks(opts, links); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "RX:") || !strings.Contains(out, "TX:") {
		t.Errorf("missing stats headers in:\n%s", out)
	}
	if !strings.Contains(out, "1000") || !strings.Contains(out, "2000") {
		t.Errorf("missing stats values in:\n%s", out)
	}
}

func TestFormatLinks_Oneline(t *testing.T) {
	links := []pkgnet.Link{
		{Index: 1, Name: "lo0", Flags: pkgnet.FlagUp, MTU: 16384, OperState: pkgnet.OperUp, Type: "loopback"},
	}
	opts, buf := testOpts(ModeLinux)
	opts.Oneline = true
	if err := FormatLinks(opts, links); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Errorf("expected 1 line, got %d:\n%s", len(lines), buf.String())
	}
	if !strings.Contains(lines[0], `\ `) {
		t.Errorf("missing backslash separator in oneline:\n%s", lines[0])
	}
}

func TestFormatLinks_JSON(t *testing.T) {
	links := []pkgnet.Link{
		{Index: 1, Name: "lo0", MTU: 16384, Type: "loopback",
			Flags: pkgnet.FlagUp | pkgnet.FlagLoopback, OperState: pkgnet.OperUp},
	}
	opts, buf := testOpts(ModeJSON)
	if err := FormatLinks(opts, links); err != nil {
		t.Fatal(err)
	}
	var parsed []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	if len(parsed) != 1 {
		t.Fatalf("expected 1 link, got %d", len(parsed))
	}
	if parsed[0]["ifname"] != "lo0" {
		t.Errorf("expected ifname=lo0, got %v", parsed[0]["ifname"])
	}
	if parsed[0]["operstate"] != "UP" {
		t.Errorf("expected operstate=UP, got %v", parsed[0]["operstate"])
	}
	flags, ok := parsed[0]["flags"].([]any)
	if !ok || len(flags) == 0 {
		t.Errorf("expected flags array, got %v", parsed[0]["flags"])
	}
}

func TestFormatLinks_Color(t *testing.T) {
	links := []pkgnet.Link{
		{Index: 1, Name: "lo0", Flags: pkgnet.FlagUp, MTU: 16384, OperState: pkgnet.OperUp, Type: "loopback"},
	}
	opts, buf := testOpts(ModeLinux)
	opts.Color = true
	if err := FormatLinks(opts, links); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	// Bold cyan for interface name.
	if !strings.Contains(out, "\033[1;36mlo0\033[0m") {
		t.Errorf("missing bold cyan interface name in:\n%q", out)
	}
	// Bold green for UP state.
	if !strings.Contains(out, "\033[1;32mUP\033[0m") {
		t.Errorf("missing bold green UP state in:\n%q", out)
	}
}

func TestFormatLinkFlags(t *testing.T) {
	tests := []struct {
		flags pkgnet.LinkFlags
		want  string
	}{
		{0, ""},
		{pkgnet.FlagUp, "UP"},
		{pkgnet.FlagUp | pkgnet.FlagLoopback | pkgnet.FlagMulticast, "UP,LOOPBACK,MULTICAST"},
		{pkgnet.FlagBroadcast | pkgnet.FlagRunning | pkgnet.FlagMulticast, "BROADCAST,RUNNING,MULTICAST"},
		{pkgnet.FlagPromisc | pkgnet.FlagAllMulti, "PROMISC,ALLMULTI"},
	}
	for _, tt := range tests {
		got := formatLinkFlags(tt.flags)
		if got != tt.want {
			t.Errorf("formatLinkFlags(%d) = %q, want %q", tt.flags, got, tt.want)
		}
	}
}

// --- Addr formatting ---

func TestFormatAddrs_Text(t *testing.T) {
	addrs := []pkgnet.Addr{
		{
			IP: net.ParseIP("10.0.0.1"), Mask: net.CIDRMask(24, 32),
			Broadcast: net.ParseIP("10.0.0.255"),
			Interface: "en0", Family: pkgnet.FamilyIPv4, Scope: pkgnet.ScopeUniverse,
		},
		{
			IP: net.ParseIP("fe80::1"), Mask: net.CIDRMask(64, 128),
			Interface: "en0", Family: pkgnet.FamilyIPv6, Scope: pkgnet.ScopeLink,
		},
	}
	opts, buf := testOpts(ModeLinux)
	if err := FormatAddrs(opts, addrs); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "inet 10.0.0.1/24") {
		t.Errorf("missing inet addr in:\n%s", out)
	}
	if !strings.Contains(out, "brd 10.0.0.255") {
		t.Errorf("missing broadcast in:\n%s", out)
	}
	if !strings.Contains(out, "inet6 fe80::1%en0/64") {
		t.Errorf("missing inet6 addr in:\n%s", out)
	}
	if !strings.Contains(out, "scope link") {
		t.Errorf("missing scope link in:\n%s", out)
	}
}

func TestFormatAddrsByInterface(t *testing.T) {
	links := []pkgnet.Link{
		{Index: 1, Name: "lo0", Flags: pkgnet.FlagUp | pkgnet.FlagLoopback, MTU: 16384, OperState: pkgnet.OperUp, Type: "loopback"},
	}
	addrs := []pkgnet.Addr{
		{IP: net.ParseIP("127.0.0.1"), Mask: net.CIDRMask(8, 32), Interface: "lo0", Family: pkgnet.FamilyIPv4, Scope: pkgnet.ScopeHost},
		{IP: net.ParseIP("::1"), Mask: net.CIDRMask(128, 128), Interface: "lo0", Family: pkgnet.FamilyIPv6, Scope: pkgnet.ScopeHost},
	}
	opts, buf := testOpts(ModeLinux)
	if err := FormatAddrsByInterface(opts, links, addrs); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "1: lo0:") {
		t.Errorf("missing lo0 header in:\n%s", out)
	}
	if !strings.Contains(out, "inet 127.0.0.1/8") {
		t.Errorf("missing inet addr in:\n%s", out)
	}
	if !strings.Contains(out, "inet6 ::1/128") {
		t.Errorf("missing inet6 addr in:\n%s", out)
	}
}

// --- Route formatting ---

func TestFormatRoutes_Text(t *testing.T) {
	routes := []pkgnet.Route{
		{
			Destination: nil, // default
			Gateway:     net.ParseIP("192.168.1.1"),
			Interface:   "en0",
			Metric:      100,
			Family:      pkgnet.FamilyIPv4,
			Type:        pkgnet.RouteUnicast,
		},
		{
			Destination: &net.IPNet{IP: net.ParseIP("10.0.0.0"), Mask: net.CIDRMask(24, 32)},
			Interface:   "en0",
			Family:      pkgnet.FamilyIPv4,
			Type:        pkgnet.RouteUnicast,
		},
		{
			Destination: &net.IPNet{IP: net.ParseIP("224.0.0.0"), Mask: net.CIDRMask(4, 32)},
			Interface:   "en0",
			Family:      pkgnet.FamilyIPv4,
			Type:        pkgnet.RouteMulticast,
		},
	}
	opts, buf := testOpts(ModeLinux)
	if err := FormatRoutes(opts, routes); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "default via 192.168.1.1 dev en0 metric 100") {
		t.Errorf("missing default route in:\n%s", out)
	}
	if !strings.Contains(out, "10.0.0.0/24 dev en0") {
		t.Errorf("missing 10.0.0.0/24 in:\n%s", out)
	}
	if !strings.Contains(out, "multicast 224.0.0.0/4") {
		t.Errorf("missing multicast prefix in:\n%s", out)
	}
}

func TestFormatRoutes_Details(t *testing.T) {
	routes := []pkgnet.Route{
		{
			Destination: &net.IPNet{IP: net.ParseIP("10.0.0.0"), Mask: net.CIDRMask(24, 32)},
			Interface:   "en0",
			Family:      pkgnet.FamilyIPv4,
			Scope:       pkgnet.ScopeLink,
		},
	}
	opts, buf := testOpts(ModeLinux)
	opts.Details = true
	if err := FormatRoutes(opts, routes); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "scope link") {
		t.Errorf("missing scope in details mode:\n%s", buf.String())
	}
}

// --- Neighbor formatting ---

func TestFormatNeighbors_Text(t *testing.T) {
	neighs := []pkgnet.Neighbor{
		{
			IP:           net.ParseIP("192.168.1.1"),
			HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			Interface:    "en0",
			Family:       pkgnet.FamilyIPv4,
			State:        pkgnet.NeighReachable,
		},
		{
			IP:           net.ParseIP("fe80::1"),
			HardwareAddr: net.HardwareAddr{0x11, 0x22, 0x33, 0x44, 0x55, 0x66},
			Interface:    "en0",
			Family:       pkgnet.FamilyIPv6,
			State:        pkgnet.NeighStale,
		},
	}
	opts, buf := testOpts(ModeLinux)
	if err := FormatNeighbors(opts, neighs); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "192.168.1.1 dev en0 lladdr aa:bb:cc:dd:ee:ff REACHABLE") {
		t.Errorf("missing IPv4 neigh in:\n%s", out)
	}
	if !strings.Contains(out, "fe80::1%en0 dev en0 lladdr 11:22:33:44:55:66 STALE") {
		t.Errorf("missing IPv6 neigh in:\n%s", out)
	}
}

func TestFormatNeighbors_NoHWAddr(t *testing.T) {
	neighs := []pkgnet.Neighbor{
		{IP: net.ParseIP("10.0.0.1"), Interface: "en0", Family: pkgnet.FamilyIPv4, State: pkgnet.NeighFailed},
	}
	opts, buf := testOpts(ModeLinux)
	if err := FormatNeighbors(opts, neighs); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "lladdr") {
		t.Errorf("should not contain lladdr when HW is empty:\n%s", out)
	}
	if !strings.Contains(out, "FAILED") {
		t.Errorf("missing FAILED state in:\n%s", out)
	}
}

// --- Socket formatting ---

func TestFormatSockets_Text(t *testing.T) {
	sockets := []pkgnet.Socket{
		{Protocol: "tcp", State: "ESTAB", RecvQ: 0, SendQ: 0, LocalAddr: "127.0.0.1", LocalPort: 8080, RemoteAddr: "10.0.0.1", RemotePort: 443},
		{Protocol: "tcp", State: "LISTEN", RecvQ: 0, SendQ: 0, LocalAddr: "0.0.0.0", LocalPort: 80, RemoteAddr: "*", RemotePort: 0},
	}
	opts, buf := testOpts(ModeLinux)
	opts.Numeric = true
	if err := FormatSockets(opts, sockets); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	// Header.
	if !strings.Contains(out, "Netid") || !strings.Contains(out, "Recv-Q") {
		t.Errorf("missing header in:\n%s", out)
	}
	if !strings.Contains(out, "tcp    ESTAB") {
		t.Errorf("missing ESTAB socket in:\n%s", out)
	}
	if !strings.Contains(out, "127.0.0.1:8080") {
		t.Errorf("missing local addr:port in:\n%s", out)
	}
	if !strings.Contains(out, "tcp    LISTEN") {
		t.Errorf("missing LISTEN socket in:\n%s", out)
	}
	if !strings.Contains(out, "*:*") {
		t.Errorf("missing wildcard remote in:\n%s", out)
	}
}

func TestFormatSockets_JSON(t *testing.T) {
	sockets := []pkgnet.Socket{
		{Protocol: "tcp", State: "ESTAB", LocalAddr: "127.0.0.1", LocalPort: 80},
	}
	opts, buf := testOpts(ModeJSON)
	opts.Numeric = true
	if err := FormatSockets(opts, sockets); err != nil {
		t.Fatal(err)
	}
	var parsed []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	if len(parsed) != 1 {
		t.Fatalf("expected 1 socket, got %d", len(parsed))
	}
	if parsed[0]["protocol"] != "tcp" {
		t.Errorf("expected protocol=tcp, got %v", parsed[0]["protocol"])
	}
	if parsed[0]["local"] != "127.0.0.1:80" {
		t.Errorf("expected local=127.0.0.1:80, got %v", parsed[0]["local"])
	}
}

func TestFormatAddrPort(t *testing.T) {
	tests := []struct {
		addr string
		port uint16
		want string
	}{
		{"127.0.0.1", 80, "127.0.0.1:80"},
		{"*", 0, "*:*"},
		{"0.0.0.0", 0, "0.0.0.0:*"},
		{"::1", 443, "::1:443"},
		{"", 0, "*:*"},
	}
	for _, tt := range tests {
		got := formatAddrPort(tt.addr, tt.port, "tcp", true)
		if got != tt.want {
			t.Errorf("formatAddrPort(%q, %d, true) = %q, want %q", tt.addr, tt.port, got, tt.want)
		}
	}
}

func TestFormatAddrPort_Resolve(t *testing.T) {
	// Without -n, well-known ports should resolve to service names.
	got := formatAddrPort("127.0.0.1", 80, "tcp", false)
	if got != "127.0.0.1:http" {
		t.Errorf("expected 127.0.0.1:http, got %q", got)
	}
	got = formatAddrPort("127.0.0.1", 443, "tcp", false)
	if got != "127.0.0.1:https" {
		t.Errorf("expected 127.0.0.1:https, got %q", got)
	}
	got = formatAddrPort("127.0.0.1", 53, "udp", false)
	if got != "127.0.0.1:domain" {
		t.Errorf("expected 127.0.0.1:domain, got %q", got)
	}
	// Unknown port stays numeric.
	got = formatAddrPort("127.0.0.1", 55555, "tcp", false)
	if got != "127.0.0.1:55555" {
		t.Errorf("expected 127.0.0.1:55555, got %q", got)
	}
	// With -n, always numeric.
	got = formatAddrPort("127.0.0.1", 80, "tcp", true)
	if got != "127.0.0.1:80" {
		t.Errorf("expected 127.0.0.1:80, got %q", got)
	}
}

func TestFormatRoutes_JSON(t *testing.T) {
	routes := []pkgnet.Route{
		{
			Destination: &net.IPNet{IP: net.ParseIP("0.0.0.0"), Mask: net.CIDRMask(0, 32)},
			Gateway:     net.ParseIP("192.168.1.1"),
			Interface:   "en0",
			Flags:       pkgnet.RouteFlagUp | pkgnet.RouteFlagGateway | pkgnet.RouteFlagStatic,
			Metric:      100,
			Family:      pkgnet.FamilyIPv4,
			Scope:       pkgnet.ScopeUniverse,
			Type:        pkgnet.RouteUnicast,
		},
	}
	opts, buf := testOpts(ModeJSON)
	opts.Pretty = true
	if err := FormatRoutes(opts, routes); err != nil {
		t.Fatal(err)
	}
	var parsed []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	r := parsed[0]
	if r["dst"] != "default" {
		t.Errorf("expected dst=default, got %v", r["dst"])
	}
	if r["gateway"] != "192.168.1.1" {
		t.Errorf("expected gateway=192.168.1.1, got %v", r["gateway"])
	}
	if r["scope"] != "global" {
		t.Errorf("expected scope=global, got %v", r["scope"])
	}
	if r["family"] != "inet" {
		t.Errorf("expected family=inet, got %v", r["family"])
	}
	flags, ok := r["flags"].([]any)
	if !ok {
		t.Fatalf("expected flags array, got %T", r["flags"])
	}
	flagStrs := make(map[string]bool)
	for _, f := range flags {
		flagStrs[f.(string)] = true
	}
	for _, want := range []string{"up", "gateway", "static"} {
		if !flagStrs[want] {
			t.Errorf("missing flag %q in %v", want, flags)
		}
	}
}

func TestFormatNeighbors_JSON(t *testing.T) {
	neighs := []pkgnet.Neighbor{
		{
			IP:           net.ParseIP("192.168.1.1"),
			HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			Interface:    "en0",
			Family:       pkgnet.FamilyIPv4,
			State:        pkgnet.NeighReachable,
		},
	}
	opts, buf := testOpts(ModeJSON)
	if err := FormatNeighbors(opts, neighs); err != nil {
		t.Fatal(err)
	}
	var parsed []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	n := parsed[0]
	if n["dst"] != "192.168.1.1" {
		t.Errorf("expected dst=192.168.1.1, got %v", n["dst"])
	}
	if n["lladdr"] != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("expected lladdr, got %v", n["lladdr"])
	}
	if n["state"] != "REACHABLE" {
		t.Errorf("expected state=REACHABLE, got %v", n["state"])
	}
}

func TestFormatIPWithScope_LinkLocal(t *testing.T) {
	ip := net.ParseIP("fe80::1")
	got := formatIPWithScope(ip, "en0")
	if got != "fe80::1%en0" {
		t.Errorf("expected fe80::1%%en0, got %q", got)
	}
}

func TestFormatIPWithScope_Global(t *testing.T) {
	ip := net.ParseIP("2001:db8::1")
	got := formatIPWithScope(ip, "en0")
	if got != "2001:db8::1" {
		t.Errorf("expected 2001:db8::1, got %q", got)
	}
}

func TestFormatIPWithScope_IPv4(t *testing.T) {
	ip := net.ParseIP("192.168.1.1")
	got := formatIPWithScope(ip, "en0")
	if got != "192.168.1.1" {
		t.Errorf("expected 192.168.1.1, got %q", got)
	}
}

func TestFormatAddrs_IPv6ScopeID(t *testing.T) {
	addrs := []pkgnet.Addr{
		{
			IP:        net.ParseIP("fe80::1"),
			Mask:      net.CIDRMask(64, 128),
			Interface: "en0",
			Family:    pkgnet.FamilyIPv6,
			Scope:     pkgnet.ScopeLink,
		},
	}
	opts, buf := testOpts(ModeLinux)
	if err := FormatAddrs(opts, addrs); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "fe80::1%en0/64") {
		t.Errorf("expected scope-id in output, got:\n%s", out)
	}
}

func TestFormatAddrs_IPv6ScopeID_JSON(t *testing.T) {
	addrs := []pkgnet.Addr{
		{
			IP:        net.ParseIP("fe80::1"),
			Mask:      net.CIDRMask(64, 128),
			Interface: "en0",
			Family:    pkgnet.FamilyIPv6,
			Scope:     pkgnet.ScopeLink,
		},
	}
	opts, buf := testOpts(ModeJSON)
	if err := FormatAddrs(opts, addrs); err != nil {
		t.Fatal(err)
	}
	var parsed []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if parsed[0]["local"] != "fe80::1%en0" {
		t.Errorf("expected fe80::1%%en0, got %v", parsed[0]["local"])
	}
}

func TestFormatNeighbors_IPv6ScopeID(t *testing.T) {
	neighs := []pkgnet.Neighbor{
		{
			IP:           net.ParseIP("fe80::1"),
			HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			Interface:    "en0",
			Family:       pkgnet.FamilyIPv6,
			State:        pkgnet.NeighReachable,
		},
	}
	opts, buf := testOpts(ModeLinux)
	if err := FormatNeighbors(opts, neighs); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "fe80::1%en0") {
		t.Errorf("expected scope-id in output, got:\n%s", out)
	}
}
// --- Bridge format tests ---

func TestFormatBridgeLinks_Text(t *testing.T) {
	opts, buf := testOpts(ModeLinux)
	ports := []pkgnet.BridgePort{
		{Name: "en1", Bridge: "bridge0", Flags: 0x0003, STPState: "disabled", Port: 10},
		{Name: "en2", Bridge: "bridge0", Flags: 0x0003, STPState: "forwarding", Port: 11, Priority: 128, PathCost: 100},
	}
	if err := FormatBridgeLinks(opts, ports); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "en1") {
		t.Error("expected en1")
	}
	if !strings.Contains(out, "master bridge0") {
		t.Error("expected master bridge0")
	}
	if !strings.Contains(out, "state disabled") {
		t.Error("expected state disabled")
	}
	if !strings.Contains(out, "priority 128 cost 100") {
		t.Error("expected priority/cost for en2")
	}
}

func TestFormatBridgeLinks_JSON(t *testing.T) {
	opts, buf := testOpts(ModeJSON)
	ports := []pkgnet.BridgePort{
		{Name: "en1", Bridge: "bridge0", Flags: 0x0003, STPState: "disabled", Port: 10},
	}
	if err := FormatBridgeLinks(opts, ports); err != nil {
		t.Fatal(err)
	}
	var result []jsonBridgePort
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Dev != "en1" {
		t.Errorf("unexpected: %+v", result)
	}
	if result[0].Master != "bridge0" {
		t.Errorf("expected bridge0, got %s", result[0].Master)
	}
}

func TestFormatBridgeFDB_Text(t *testing.T) {
	opts, buf := testOpts(ModeLinux)
	entries := []pkgnet.BridgeFDBEntry{
		{
			HWAddr:    net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			Interface: "en1",
			Bridge:    "bridge0",
			Flags:     "static",
		},
	}
	if err := FormatBridgeFDB(opts, entries); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "aa:bb:cc:dd:ee:ff") {
		t.Error("expected MAC")
	}
	if !strings.Contains(out, "dev en1") {
		t.Error("expected dev en1")
	}
	if !strings.Contains(out, "static") {
		t.Error("expected static")
	}
}

func TestFormatBridgeFDB_JSON(t *testing.T) {
	opts, buf := testOpts(ModeJSON)
	entries := []pkgnet.BridgeFDBEntry{
		{
			HWAddr:    net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			Interface: "en1",
			Bridge:    "bridge0",
			Flags:     "dynamic",
			VLAN:      100,
		},
	}
	if err := FormatBridgeFDB(opts, entries); err != nil {
		t.Fatal(err)
	}
	var result []jsonBridgeFDB
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].MAC != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("unexpected: %+v", result)
	}
	if result[0].VLAN != 100 {
		t.Errorf("expected vlan 100, got %d", result[0].VLAN)
	}
}

// --- Mcast format tests ---

func TestFormatMcastAddrs_Text(t *testing.T) {
	opts, buf := testOpts(ModeLinux)
	entries := []pkgnet.McastEntry{
		{Interface: "en0", Family: "inet", Group: "224.0.0.1"},
		{Interface: "en0", Family: "inet6", Group: "ff02::1"},
		{Interface: "lo0", Family: "inet", Group: "224.0.0.251"},
	}
	if err := FormatMcastAddrs(opts, entries); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "en0") {
		t.Error("expected en0")
	}
	if !strings.Contains(out, "224.0.0.1") {
		t.Error("expected 224.0.0.1")
	}
	if !strings.Contains(out, "lo0") {
		t.Error("expected lo0 on separate line")
	}
}

func TestFormatMcastAddrs_JSON(t *testing.T) {
	opts, buf := testOpts(ModeJSON)
	entries := []pkgnet.McastEntry{
		{Interface: "en0", Family: "inet", Group: "224.0.0.1"},
	}
	if err := FormatMcastAddrs(opts, entries); err != nil {
		t.Fatal(err)
	}
	var result []jsonMcast
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Group != "224.0.0.1" {
		t.Errorf("unexpected: %+v", result)
	}
}

// --- Tunnel format tests ---

func TestFormatTunnels_Text(t *testing.T) {
	opts, buf := testOpts(ModeLinux)
	tunnels := []pkgnet.TunnelInfo{
		{Name: "utun0", Type: "utun", MTU: 1380, Flags: pkgnet.FlagUp | pkgnet.FlagPointToPoint | pkgnet.FlagRunning | pkgnet.FlagMulticast, Up: true},
		{Name: "gif0", Type: "gif", MTU: 1280, Flags: pkgnet.FlagPointToPoint | pkgnet.FlagMulticast, Up: false},
	}
	if err := FormatTunnels(opts, tunnels); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "utun0") {
		t.Error("expected utun0")
	}
	if !strings.Contains(out, "state UP") {
		t.Error("expected state UP for utun0")
	}
	if !strings.Contains(out, "state DOWN") {
		t.Error("expected state DOWN for gif0")
	}
	if !strings.Contains(out, "mtu 1380") {
		t.Error("expected mtu 1380")
	}
}

func TestFormatTunnels_JSON(t *testing.T) {
	opts, buf := testOpts(ModeJSON)
	tunnels := []pkgnet.TunnelInfo{
		{Name: "utun0", Type: "utun", MTU: 1380, Flags: pkgnet.FlagUp, Up: true},
	}
	if err := FormatTunnels(opts, tunnels); err != nil {
		t.Fatal(err)
	}
	var result []jsonTunnel
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Name != "utun0" {
		t.Errorf("unexpected: %+v", result)
	}
	if !result[0].Up {
		t.Error("expected up=true")
	}
}

// --- WiFi format tests ---

func TestFormatWiFi_Text(t *testing.T) {
	opts, buf := testOpts(ModeLinux)
	wifis := []pkgnet.WiFiInfo{
		{
			Interface: "en0",
			SSID:      "MyNetwork",
			BSSID:     "aa:bb:cc:dd:ee:ff",
			Channel:   44,
			Band:      "5GHz",
			RSSI:      -55,
			Noise:     -90,
			TxRate:    650,
			TxPower:   1000,
			Security:  "WPA2 Personal",
		},
	}
	if err := FormatWiFi(opts, wifis); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "en0") {
		t.Error("expected en0")
	}
	if !strings.Contains(out, "ssid MyNetwork") {
		t.Error("expected ssid MyNetwork")
	}
	if !strings.Contains(out, "channel 44 (5GHz)") {
		t.Error("expected channel 44 (5GHz)")
	}
	if !strings.Contains(out, "signal -55 dBm") {
		t.Error("expected signal -55 dBm")
	}
	if !strings.Contains(out, "security WPA2 Personal") {
		t.Error("expected security WPA2 Personal")
	}
}

func TestFormatWiFi_JSON(t *testing.T) {
	opts, buf := testOpts(ModeJSON)
	wifis := []pkgnet.WiFiInfo{
		{
			Interface: "en0",
			Channel:   44,
			Band:      "5GHz",
			RSSI:      -55,
			Noise:     -90,
			TxRate:    650,
			TxPower:   1000,
			Security:  "WPA2 Personal",
		},
	}
	if err := FormatWiFi(opts, wifis); err != nil {
		t.Fatal(err)
	}
	var result []jsonWiFi
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1, got %d", len(result))
	}
	if result[0].Channel != 44 {
		t.Errorf("expected channel 44, got %d", result[0].Channel)
	}
	if result[0].RSSI != -55 {
		t.Errorf("expected rssi -55, got %d", result[0].RSSI)
	}
	if result[0].Security != "WPA2 Personal" {
		t.Errorf("expected WPA2 Personal, got %s", result[0].Security)
	}
}

func TestFormatWiFi_NoSSID(t *testing.T) {
	opts, buf := testOpts(ModeLinux)
	wifis := []pkgnet.WiFiInfo{
		{Interface: "en0", Channel: 6, Band: "2.4GHz", RSSI: -70, Noise: -95},
	}
	if err := FormatWiFi(opts, wifis); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "ssid") {
		t.Error("should not contain ssid when empty")
	}
	if strings.Contains(out, "bssid") {
		t.Error("should not contain bssid when empty")
	}
}

// --- Native format tests ---

func TestFormatLinks_Native(t *testing.T) {
	opts, buf := testOpts(ModeNative)
	links := []pkgnet.Link{
		{
			Index:        1,
			Name:         "en0",
			Flags:        pkgnet.FlagUp | pkgnet.FlagBroadcast | pkgnet.FlagRunning | pkgnet.FlagMulticast,
			MTU:          1500,
			HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			OperState:    pkgnet.OperUp,
			Type:         "ether",
		},
	}
	if err := FormatLinks(opts, links); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	// Native format uses "flags=XXXX<...>" style
	if !strings.Contains(out, "en0: flags=") {
		t.Error("expected 'en0: flags=' in native output")
	}
	if !strings.Contains(out, "ether aa:bb:cc:dd:ee:ff") {
		t.Error("expected ether line in native output")
	}
}

func TestFormatLinks_NativeStats(t *testing.T) {
	opts, buf := testOpts(ModeNative)
	opts.Stats = true
	links := []pkgnet.Link{
		{
			Name:  "en0",
			Flags: pkgnet.FlagUp,
			MTU:   1500,
			Stats: &pkgnet.LinkStats{
				RxBytes: 1000, RxPackets: 10, RxErrors: 1, RxDropped: 2,
				TxBytes: 2000, TxPackets: 20, TxErrors: 3, TxDropped: 4, Collisions: 5,
			},
		},
	}
	if err := FormatLinks(opts, links); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "RX packets 10 bytes 1000") {
		t.Error("expected RX stats")
	}
	if !strings.Contains(out, "TX packets 20 bytes 2000") {
		t.Error("expected TX stats")
	}
}

func TestFormatAddrsByInterface_Native(t *testing.T) {
	opts, buf := testOpts(ModeNative)
	links := []pkgnet.Link{
		{Index: 14, Name: "en0", Flags: pkgnet.FlagUp, MTU: 1500,
			HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}},
	}
	addrs := []pkgnet.Addr{
		{
			IP:        net.IPv4(192, 168, 1, 100),
			Mask:      net.CIDRMask(24, 32),
			Broadcast: net.IPv4(192, 168, 1, 255),
			Interface: "en0",
			Family:    pkgnet.FamilyIPv4,
		},
		{
			IP:        net.ParseIP("fe80::1"),
			Mask:      net.CIDRMask(64, 128),
			Interface: "en0",
			Family:    pkgnet.FamilyIPv6,
		},
	}
	if err := FormatAddrsByInterface(opts, links, addrs); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "inet 192.168.1.100") {
		t.Error("expected inet address")
	}
	if !strings.Contains(out, "netmask 0xffffff00") {
		t.Error("expected netmask in hex")
	}
	if !strings.Contains(out, "broadcast 192.168.1.255") {
		t.Error("expected broadcast")
	}
	if !strings.Contains(out, "inet6 fe80::1") {
		t.Error("expected inet6 address")
	}
}

func TestFormatRoutes_Native(t *testing.T) {
	opts, buf := testOpts(ModeNative)
	_, dst, _ := net.ParseCIDR("10.0.0.0/24")
	routes := []pkgnet.Route{
		{
			Destination: dst,
			Gateway:     net.ParseIP("192.168.1.1"),
			Interface:   "en0",
			Flags:       0x3, // UP + GATEWAY
		},
		{
			Interface: "en0",
			Flags:     0x1, // UP (default route with nil dst)
		},
	}
	if err := FormatRoutes(opts, routes); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "Destination") {
		t.Error("expected header")
	}
	if !strings.Contains(out, "10.0.0.0/24") {
		t.Error("expected 10.0.0.0/24")
	}
	if !strings.Contains(out, "192.168.1.1") {
		t.Error("expected gateway")
	}
	if !strings.Contains(out, "UG") {
		t.Error("expected UG flags")
	}
	if !strings.Contains(out, "default") {
		t.Error("expected default route")
	}
}

func TestFormatNeighbors_Native(t *testing.T) {
	opts, buf := testOpts(ModeNative)
	neighs := []pkgnet.Neighbor{
		{
			IP:           net.ParseIP("192.168.1.1"),
			HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			Interface:    "en0",
			State:        pkgnet.NeighReachable,
			Family:       pkgnet.FamilyIPv4,
		},
		{
			IP:        net.ParseIP("fe80::1"),
			Interface: "en0",
			State:     pkgnet.NeighStale,
			Family:    pkgnet.FamilyIPv6,
		},
	}
	if err := FormatNeighbors(opts, neighs); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "Neighbor") {
		t.Error("expected header")
	}
	if !strings.Contains(out, "192.168.1.1") {
		t.Error("expected 192.168.1.1")
	}
	if !strings.Contains(out, "aa:bb:cc:dd:ee:ff") {
		t.Error("expected MAC")
	}
	if !strings.Contains(out, "(incomplete)") {
		t.Error("expected (incomplete) for missing MAC")
	}
	if !strings.Contains(out, "REACHABLE") {
		t.Error("expected REACHABLE")
	}
}

// --- Socket summary format test ---

func TestFormatSocketSummary(t *testing.T) {
	opts, buf := testOpts(ModeLinux)
	stats := &pkgnet.SocketStats{
		Total: 10,
		TCP: pkgnet.TCPStats{
			Total: 5, Estab: 3, Listen: 1, TimeWait: 1,
		},
		UDP:  3,
		Unix: 2,
	}
	if err := FormatSocketSummary(opts, stats); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "TCP:") {
		t.Error("expected TCP: header")
	}
	if !strings.Contains(out, "estab 3") {
		t.Error("expected estab 3")
	}
	if !strings.Contains(out, "UDP:") {
		t.Error("expected UDP:")
	}
}

func TestFormatSocketSummary_JSON(t *testing.T) {
	opts, buf := testOpts(ModeJSON)
	stats := &pkgnet.SocketStats{
		Total: 5,
		TCP:   pkgnet.TCPStats{Total: 3, Estab: 2, Listen: 1},
		UDP:   1,
		Unix:  1,
	}
	if err := FormatSocketSummary(opts, stats); err != nil {
		t.Fatal(err)
	}
	var result []pkgnet.SocketStats
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1, got %d", len(result))
	}
	if result[0].TCP.Estab != 2 {
		t.Errorf("expected estab 2, got %d", result[0].TCP.Estab)
	}
}

// --- Resolve tests ---

func TestResolveIP_Localhost(t *testing.T) {
	result := maybeResolveIP(true, net.ParseIP("127.0.0.1"))
	if result != "localhost" {
		t.Errorf("expected localhost, got %s", result)
	}
}

func TestResolveIP_NoResolve(t *testing.T) {
	result := maybeResolveIP(false, net.ParseIP("127.0.0.1"))
	if result != "127.0.0.1" {
		t.Errorf("expected 127.0.0.1, got %s", result)
	}
}

func TestResolveIP_Nil(t *testing.T) {
	result := maybeResolveIP(true, nil)
	if result != "" {
		t.Errorf("expected empty, got %s", result)
	}
}

// --- Color helper tests ---

func TestColorIfName(t *testing.T) {
	// With color off, should return plain text.
	result := colorIfName(false, "en0")
	if result != "en0" {
		t.Errorf("expected en0, got %s", result)
	}
	// With color on, should contain ANSI codes.
	result = colorIfName(true, "en0")
	if !strings.Contains(result, "\033[") {
		t.Error("expected ANSI escape in colored output")
	}
	if !strings.Contains(result, "en0") {
		t.Error("expected en0 in colored output")
	}
}

func TestColorMAC(t *testing.T) {
	result := colorMAC(false, "aa:bb:cc:dd:ee:ff")
	if result != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("expected plain MAC, got %s", result)
	}
	result = colorMAC(true, "aa:bb:cc:dd:ee:ff")
	if !strings.Contains(result, "\033[") {
		t.Error("expected ANSI escape")
	}
}

func TestColorOperState(t *testing.T) {
	result := colorOperState(false, "UP")
	if result != "UP" {
		t.Errorf("expected UP, got %s", result)
	}
	result = colorOperState(true, "UP")
	if !strings.Contains(result, "\033[") {
		t.Error("expected ANSI escape for UP")
	}
	result = colorOperState(true, "DOWN")
	if !strings.Contains(result, "\033[") {
		t.Error("expected ANSI escape for DOWN")
	}
}

func TestFormatRoutes_NativeFlags(t *testing.T) {
	opts, buf := testOpts(ModeNative)
	_, dst, _ := net.ParseCIDR("192.168.1.0/24")
	routes := []pkgnet.Route{
		{
			Destination: dst,
			Gateway:     net.ParseIP("192.168.1.1"),
			Interface:   "en0",
			IfIndex:     14,
			Flags:       0x1000803, // UP + GATEWAY + STATIC + IFSCOPE
		},
		{
			Destination: dst,
			Interface:   "en0",
			IfIndex:     14,
			Flags:       0x101, // UP + CLONING → on-link route
		},
	}
	if err := FormatRoutes(opts, routes); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	// First route: UGS + I
	if !strings.Contains(out, "UGSI") {
		t.Errorf("expected UGSI flags, got: %s", out)
	}
	// Second route: on-link → link#14
	if !strings.Contains(out, "link#14") {
		t.Errorf("expected link#14 for on-link route, got: %s", out)
	}
	// UC for UP + CLONING
	if !strings.Contains(out, "UC") {
		t.Errorf("expected UC flags, got: %s", out)
	}
}

func TestFormatRoutes_NativeRejectFlag(t *testing.T) {
	opts, buf := testOpts(ModeNative)
	_, dst, _ := net.ParseCIDR("10.0.0.0/8")
	routes := []pkgnet.Route{
		{
			Destination: dst,
			Interface:   "lo0",
			Flags:       0x9, // UP + REJECT
		},
	}
	if err := FormatRoutes(opts, routes); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "UR") {
		t.Errorf("expected UR (reject) flags, got: %s", out)
	}
}
