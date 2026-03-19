package net

import (
	"syscall"

	"github.com/rgcr/iproute-mac/pkg/darwin"
)

// SocketList returns sockets filtered by the given options.
func (c *Client) SocketList(opts SocketFilterOptions) ([]Socket, error) {
	var result []Socket

	// If nothing specified, default to TCP+UDP (not Unix — matches Linux ss).
	anyProto := !opts.TCP && !opts.UDP && !opts.Unix
	showTCP := opts.TCP || anyProto
	showUDP := opts.UDP || anyProto
	showUnix := opts.Unix

	if showTCP {
		raw, err := c.backend.TCPSocketList()
		if err != nil {
			return nil, wrapSyscallErr("list TCP sockets", err)
		}
		for _, s := range raw {
			sock := convertSocket(s)
			if !matchSocketFilter(sock, s, opts) {
				continue
			}
			result = append(result, sock)
		}
	}

	if showUDP {
		raw, err := c.backend.UDPSocketList()
		if err != nil {
			return nil, wrapSyscallErr("list UDP sockets", err)
		}
		for _, s := range raw {
			sock := convertSocket(s)
			if !matchSocketFilter(sock, s, opts) {
				continue
			}
			result = append(result, sock)
		}
	}

	if showUnix {
		raw, err := c.backend.UnixSocketList()
		if err != nil {
			return nil, wrapSyscallErr("list Unix sockets", err)
		}
		for _, s := range raw {
			sock := convertUnixSocket(s)
			if !matchUnixSocketFilter(sock, s, opts) {
				continue
			}
			result = append(result, sock)
		}
	}

	return result, nil
}

// SocketSummary returns summary statistics about sockets.
func (c *Client) SocketSummary() (*SocketStats, error) {
	stats := &SocketStats{}

	tcp, err := c.backend.TCPSocketList()
	if err != nil {
		return nil, err
	}
	stats.TCP.Total = len(tcp)
	for _, s := range tcp {
		switch s.State {
		case darwin.TCPS_ESTABLISHED:
			stats.TCP.Estab++
		case darwin.TCPS_LISTEN:
			stats.TCP.Listen++
		case darwin.TCPS_CLOSE_WAIT:
			stats.TCP.CloseWait++
		case darwin.TCPS_TIME_WAIT:
			stats.TCP.TimeWait++
		case darwin.TCPS_SYN_SENT:
			stats.TCP.SynSent++
		case darwin.TCPS_SYN_RECEIVED:
			stats.TCP.SynRecv++
		case darwin.TCPS_FIN_WAIT_1, darwin.TCPS_FIN_WAIT_2:
			stats.TCP.FinWait++
		}
	}

	udp, err := c.backend.UDPSocketList()
	if err != nil {
		return nil, err
	}
	stats.UDP = len(udp)

	unix, err := c.backend.UnixSocketList()
	if err != nil {
		return nil, err
	}
	stats.Unix = len(unix)

	stats.Total = stats.TCP.Total + stats.UDP + stats.Unix
	return stats, nil
}

// convertSocket converts a raw darwin SocketInfo to a public Socket.
func convertSocket(raw RawSocketInfo) Socket {
	proto := "tcp"
	if raw.Protocol == syscall.IPPROTO_UDP {
		proto = "udp"
	}

	state := darwin.TCPStateName[raw.State]
	if state == "" {
		state = "UNCONN"
	}

	local := "*"
	if raw.LocalAddr != nil {
		local = raw.LocalAddr.String()
	}
	remote := "*"
	if raw.RemoteAddr != nil {
		remote = raw.RemoteAddr.String()
	}

	return Socket{
		Protocol:    proto,
		State:       state,
		RecvQ:       uint64(raw.RecvQ),
		SendQ:       uint64(raw.SendQ),
		LocalAddr:   local,
		LocalPort:   raw.LocalPort,
		RemoteAddr:  remote,
		RemotePort:  raw.RemotePort,
		PID:         int(raw.PID),
		ProcessName: raw.ProcessName,
	}
}

// convertUnixSocket converts a raw darwin Unix SocketInfo to a public Socket.
func convertUnixSocket(raw RawSocketInfo) Socket {
	netid := "u_str"
	if raw.SocketType == syscall.SOCK_DGRAM {
		netid = "u_dgr"
	} else if raw.SocketType == syscall.SOCK_SEQPACKET {
		netid = "u_seq"
	}

	state := darwin.TCPStateName[raw.State]
	if state == "" {
		state = "UNCONN"
	}

	local := raw.Path
	if local == "" {
		local = "*"
	}

	return Socket{
		Protocol:    netid,
		State:       state,
		RecvQ:       uint64(raw.RecvQ),
		SendQ:       uint64(raw.SendQ),
		LocalAddr:   local,
		LocalPort:   0,
		RemoteAddr:  "*",
		RemotePort:  0,
		PID:         int(raw.PID),
		ProcessName: raw.ProcessName,
	}
}

// matchSocketFilter returns true if an inet socket matches the filter options.
func matchSocketFilter(sock Socket, raw RawSocketInfo, opts SocketFilterOptions) bool {
	// Family filter.
	if opts.Family == FamilyIPv4 && raw.Family != syscall.AF_INET {
		return false
	}
	if opts.Family == FamilyIPv6 && raw.Family != syscall.AF_INET6 {
		return false
	}

	// Listening filter: show only listening sockets.
	if opts.Listening && raw.State != darwin.TCPS_LISTEN {
		if raw.Protocol == syscall.IPPROTO_UDP {
			if raw.LocalPort == 0 {
				return false
			}
		} else {
			return false
		}
	}

	// Default (no -a, no -l): show established connections only.
	if !opts.All && !opts.Listening {
		if raw.Protocol == syscall.IPPROTO_TCP && raw.State == darwin.TCPS_LISTEN {
			return false
		}
		if raw.Protocol == syscall.IPPROTO_TCP && raw.State == darwin.TCPS_CLOSED {
			return false
		}
		if raw.Protocol == syscall.IPPROTO_TCP && raw.State == darwin.TCPS_TIME_WAIT {
			return false
		}
	}

	return true
}

// matchUnixSocketFilter returns true if a Unix socket matches the filter.
func matchUnixSocketFilter(sock Socket, raw RawSocketInfo, opts SocketFilterOptions) bool {
	if opts.Listening {
		return raw.State == darwin.TCPS_LISTEN
	}
	if !opts.All {
		// Default: show connected only.
		return raw.State == darwin.TCPS_ESTABLISHED
	}
	return true
}
