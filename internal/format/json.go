package format

import (
	"encoding/json"
	"fmt"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// jsonLink is the JSON representation of a Link.
type jsonLink struct {
	Index     int      `json:"ifindex"`
	Name      string   `json:"ifname"`
	Flags     []string `json:"flags"`
	MTU       int      `json:"mtu"`
	OperState string   `json:"operstate"`
	Type      string   `json:"link_type"`
	Address   string   `json:"address,omitempty"`
	Broadcast string   `json:"broadcast,omitempty"`
	Master    string   `json:"master,omitempty"`
	Stats     *jsonLinkStats `json:"stats64,omitempty"`
}

type jsonLinkStats struct {
	Rx jsonRxTx `json:"rx"`
	Tx jsonRxTx `json:"tx"`
}

type jsonRxTx struct {
	Bytes      uint64 `json:"bytes"`
	Packets    uint64 `json:"packets"`
	Errors     uint64 `json:"errors"`
	Dropped    uint64 `json:"dropped"`
	Multicast  uint64 `json:"multicast,omitempty"`
	Collisions uint64 `json:"collisions,omitempty"`
}

func linkToJSON(l pkgnet.Link) jsonLink {
	jl := jsonLink{
		Index:     l.Index,
		Name:      l.Name,
		Flags:     linkFlagsToStrings(l.Flags),
		MTU:       l.MTU,
		OperState: l.OperState.String(),
		Type:      l.Type,
		Master:    l.Master,
	}
	if len(l.HardwareAddr) > 0 {
		jl.Address = l.HardwareAddr.String()
	}
	if len(l.BroadcastAddr) > 0 {
		jl.Broadcast = l.BroadcastAddr.String()
	} else if l.Type == "ether" && len(l.HardwareAddr) > 0 {
		jl.Broadcast = "ff:ff:ff:ff:ff:ff"
	}
	if l.Stats != nil {
		jl.Stats = &jsonLinkStats{
			Rx: jsonRxTx{Bytes: l.Stats.RxBytes, Packets: l.Stats.RxPackets, Errors: l.Stats.RxErrors, Dropped: l.Stats.RxDropped, Multicast: l.Stats.RxMcast},
			Tx: jsonRxTx{Bytes: l.Stats.TxBytes, Packets: l.Stats.TxPackets, Errors: l.Stats.TxErrors, Dropped: l.Stats.TxDropped, Collisions: l.Stats.Collisions},
		}
	}
	return jl
}

func linkFlagsToStrings(flags pkgnet.LinkFlags) []string {
	var out []string
	names := []struct {
		f pkgnet.LinkFlags
		n string
	}{
		{pkgnet.FlagUp, "UP"},
		{pkgnet.FlagBroadcast, "BROADCAST"},
		{pkgnet.FlagLoopback, "LOOPBACK"},
		{pkgnet.FlagPointToPoint, "POINTOPOINT"},
		{pkgnet.FlagRunning, "RUNNING"},
		{pkgnet.FlagNoARP, "NOARP"},
		{pkgnet.FlagPromisc, "PROMISC"},
		{pkgnet.FlagAllMulti, "ALLMULTI"},
		{pkgnet.FlagMulticast, "MULTICAST"},
	}
	for _, fn := range names {
		if flags&fn.f != 0 {
			out = append(out, fn.n)
		}
	}
	return out
}

// jsonAddr is the JSON representation of an Addr.
type jsonAddr struct {
	Family    string `json:"family"`
	Local     string `json:"local"`
	PrefixLen int    `json:"prefixlen"`
	Broadcast string `json:"broadcast,omitempty"`
	Peer      string `json:"peer,omitempty"`
	Scope     string `json:"scope"`
	Label     string `json:"label,omitempty"`
}

func addrToJSON(a pkgnet.Addr) jsonAddr {
	ipStr := a.IP.String()
	if a.IP.IsLinkLocalUnicast() && a.IP.To4() == nil && a.Interface != "" {
		ipStr = fmt.Sprintf("%s%%%s", a.IP, a.Interface)
	}
	ja := jsonAddr{
		Family:    a.Family.String(),
		Local:     ipStr,
		PrefixLen: a.PrefixLen(),
		Scope:     a.Scope.String(),
		Label:     a.Label,
	}
	if a.Broadcast != nil {
		ja.Broadcast = a.Broadcast.String()
	}
	if a.Peer != nil {
		ja.Peer = a.Peer.String()
	}
	return ja
}

// jsonRoute is the JSON representation of a Route.
type jsonRoute struct {
	Type      string   `json:"type"`
	Dst       string   `json:"dst"`
	Gateway   string   `json:"gateway,omitempty"`
	Dev       string   `json:"dev,omitempty"`
	Src       string   `json:"prefsrc,omitempty"`
	Metric    int      `json:"metric,omitempty"`
	Flags     []string `json:"flags"`
	Scope     string   `json:"scope"`
	Family    string   `json:"family"`
}

func routeToJSON(r pkgnet.Route, resolve bool) jsonRoute {
	jr := jsonRoute{
		Type:   r.Type.String(),
		Dev:    r.Interface,
		Metric: r.Metric,
		Flags:  routeFlagsToStrings(r.Flags),
		Scope:  r.Scope.String(),
		Family: r.Family.String(),
	}
	if r.Destination != nil {
		ones, _ := r.Destination.Mask.Size()
		if r.Destination.IP.IsUnspecified() && ones == 0 {
			jr.Dst = "default"
		} else if resolve {
			jr.Dst = fmt.Sprintf("%s/%d", maybeResolveIP(true, r.Destination.IP), ones)
		} else {
			jr.Dst = fmt.Sprintf("%s/%d", r.Destination.IP, ones)
		}
	} else {
		jr.Dst = "default"
	}
	if r.Gateway != nil {
		jr.Gateway = maybeResolveIP(resolve, r.Gateway)
	}
	if r.Source != nil {
		jr.Src = maybeResolveIP(resolve, r.Source)
	}
	return jr
}

func routeFlagsToStrings(flags pkgnet.RouteFlags) []string {
	var out []string
	names := []struct {
		f pkgnet.RouteFlags
		n string
	}{
		{pkgnet.RouteFlagUp, "up"},
		{pkgnet.RouteFlagGateway, "gateway"},
		{pkgnet.RouteFlagHost, "host"},
		{pkgnet.RouteFlagReject, "reject"},
		{pkgnet.RouteFlagDynamic, "dynamic"},
		{pkgnet.RouteFlagStatic, "static"},
		{pkgnet.RouteFlagBlkhole, "blackhole"},
		{pkgnet.RouteFlagLLInfo, "llinfo"},
		{pkgnet.RouteFlagLocal, "local"},
		{pkgnet.RouteFlagBcast, "broadcast"},
		{pkgnet.RouteFlagMcast, "multicast"},
		{pkgnet.RouteFlagIfScope, "ifscope"},
	}
	for _, fn := range names {
		if flags&fn.f != 0 {
			out = append(out, fn.n)
		}
	}
	return out
}

// jsonNeighbor is the JSON representation of a Neighbor.
type jsonNeighbor struct {
	Dst    string `json:"dst"`
	Dev    string `json:"dev"`
	LLAddr string `json:"lladdr,omitempty"`
	State  string `json:"state"`
	Family string `json:"family"`
}

func neighToJSON(n pkgnet.Neighbor, resolve bool) jsonNeighbor {
	var ipStr string
	if resolve {
		ipStr = maybeResolveIP(true, n.IP)
	} else if n.IP.IsLinkLocalUnicast() && n.IP.To4() == nil && n.Interface != "" {
		ipStr = fmt.Sprintf("%s%%%s", n.IP, n.Interface)
	} else {
		ipStr = n.IP.String()
	}
	jn := jsonNeighbor{
		Dst:    ipStr,
		Dev:    n.Interface,
		State:  n.State.String(),
		Family: n.Family.String(),
	}
	if len(n.HardwareAddr) > 0 {
		jn.LLAddr = n.HardwareAddr.String()
	}
	return jn
}

// jsonSocket is the JSON representation of a Socket.
type jsonSocket struct {
	Protocol string `json:"protocol"`
	State    string `json:"state"`
	RecvQ    uint64 `json:"recv_q"`
	SendQ    uint64 `json:"send_q"`
	Local    string `json:"local"`
	Peer     string `json:"peer"`
	Process  string `json:"process,omitempty"`
}

func socketToJSON(s pkgnet.Socket, numeric bool) jsonSocket {
	local := formatAddrPort(s.LocalAddr, s.LocalPort, s.Protocol, numeric)
	remote := formatAddrPort(s.RemoteAddr, s.RemotePort, s.Protocol, numeric)
	js := jsonSocket{
		Protocol: s.Protocol,
		State:    s.State,
		RecvQ:    s.RecvQ,
		SendQ:    s.SendQ,
		Local:    local,
		Peer:     remote,
	}
	if s.ProcessName != "" {
		js.Process = fmt.Sprintf("%s(%d)", s.ProcessName, s.PID)
	}
	return js
}

// jsonIfaceAddrs is used for ip addr show JSON output.
type jsonIfaceAddrs struct {
	jsonLink
	AddrInfo []jsonAddr `json:"addr_info"`
}

// --- helpers ---

func writeJSONTyped[T any](opts *Options, items []T) error {
	enc := json.NewEncoder(opts.writer())
	if opts.Pretty {
		enc.SetIndent("", "    ")
	}
	return enc.Encode(items)
}

// --- Bridge JSON types ---

type jsonBridgePort struct {
	Dev      string `json:"dev"`
	Master   string `json:"master"`
	State    string `json:"state"`
	Flags    string `json:"flags,omitempty"`
	Priority uint8  `json:"priority,omitempty"`
	Cost     uint32 `json:"cost,omitempty"`
	Port     uint8  `json:"port,omitempty"`
}

func bridgePortToJSON(p pkgnet.BridgePort) jsonBridgePort {
	return jsonBridgePort{
		Dev:      p.Name,
		Master:   p.Bridge,
		State:    p.STPState,
		Flags:    bridgeMemberFlags(p.Flags),
		Priority: p.Priority,
		Cost:     p.PathCost,
		Port:     p.Port,
	}
}

type jsonBridgeFDB struct {
	MAC   string `json:"mac"`
	Dev   string `json:"dev"`
	Master string `json:"master"`
	Flags string `json:"flags"`
	VLAN  uint16 `json:"vlan,omitempty"`
}

func bridgeFDBToJSON(e pkgnet.BridgeFDBEntry) jsonBridgeFDB {
	return jsonBridgeFDB{
		MAC:    e.HWAddr.String(),
		Dev:    e.Interface,
		Master: e.Bridge,
		Flags:  e.Flags,
		VLAN:   e.VLAN,
	}
}
