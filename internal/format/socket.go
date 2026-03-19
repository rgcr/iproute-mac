package format

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// FormatSockets writes socket entries to the configured output.
func FormatSockets(opts *Options, sockets []pkgnet.Socket) error {
	switch opts.Mode {
	case ModeJSON:
		jsocks := make([]jsonSocket, len(sockets))
		for i, s := range sockets {
			jsocks[i] = socketToJSON(s, opts.Numeric)
		}
		return writeJSONTyped(opts, jsocks)
	default:
		return formatSocketsText(opts, sockets)
	}
}

func formatSocketsText(opts *Options, sockets []pkgnet.Socket) error {
	w := opts.writer()

	// Header.
	fmt.Fprintf(w, "%-6s %-12s %6s %6s %-25s %-25s\n",
		"Netid", "State", "Recv-Q", "Send-Q", "Local Address:Port", "Peer Address:Port")

	for _, s := range sockets {
		local := formatAddrPort(s.LocalAddr, s.LocalPort, s.Protocol, opts.Numeric)
		remote := formatAddrPort(s.RemoteAddr, s.RemotePort, s.Protocol, opts.Numeric)

		fmt.Fprintf(w, "%-6s %-12s %6d %6d %-25s %-25s",
			s.Protocol, s.State, s.RecvQ, s.SendQ, local, remote)

		if s.ProcessName != "" {
			fmt.Fprintf(w, " users:((\"%s\",pid=%d))", s.ProcessName, s.PID)
		}

		fmt.Fprintln(w)
	}
	return nil
}

func formatAddrPort(addr string, port uint16, proto string, numeric bool) string {
	if addr == "" || addr == "*" {
		addr = "*"
	}
	if port == 0 {
		return fmt.Sprintf("%s:*", addr)
	}
	if numeric {
		return fmt.Sprintf("%s:%d", addr, port)
	}
	// Try to resolve port to service name.
	if name := lookupPort(proto, port); name != "" {
		return fmt.Sprintf("%s:%s", addr, name)
	}
	return fmt.Sprintf("%s:%d", addr, port)
}

// --- Service name resolution from /etc/services ---

var (
	servicesOnce sync.Once
	// serviceMap: "tcp/80" → "http", "udp/53" → "domain"
	serviceMap map[string]string
)

func loadServices() {
	serviceMap = make(map[string]string)
	f, err := os.Open("/etc/services")
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := fields[0]
		// portProto is "80/tcp"
		parts := strings.SplitN(fields[1], "/", 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[1] + "/" + parts[0] // "tcp/80"
		if _, exists := serviceMap[key]; !exists {
			serviceMap[key] = name
		}
	}
}

// lookupPort returns the service name for the given protocol/port, or "".
func lookupPort(proto string, port uint16) string {
	servicesOnce.Do(loadServices)
	// Normalize protocol for Unix sockets.
	p := proto
	switch proto {
	case "u_str":
		p = "tcp"
	case "u_dgr":
		p = "udp"
	}
	return serviceMap[p+"/"+strconv.Itoa(int(port))]
}

// FormatSocketSummary writes socket summary statistics.
func FormatSocketSummary(opts *Options, stats *pkgnet.SocketStats) error {
	if opts.Mode == ModeJSON {
		return writeJSONTyped(opts, []any{stats})
	}

	w := opts.writer()
	fmt.Fprintf(w, "Total: %d\n", stats.Total)
	fmt.Fprintf(w, "TCP:   %d (estab %d, listen %d, closed %d, time-wait %d, syn-sent %d, syn-recv %d, fin-wait %d)\n",
		stats.TCP.Total, stats.TCP.Estab, stats.TCP.Listen,
		stats.TCP.Total-stats.TCP.Estab-stats.TCP.Listen-stats.TCP.CloseWait-stats.TCP.TimeWait-stats.TCP.SynSent-stats.TCP.SynRecv-stats.TCP.FinWait,
		stats.TCP.TimeWait, stats.TCP.SynSent, stats.TCP.SynRecv, stats.TCP.FinWait)
	fmt.Fprintf(w, "UDP:   %d\n", stats.UDP)
	fmt.Fprintf(w, "UNIX:  %d\n", stats.Unix)
	return nil
}
