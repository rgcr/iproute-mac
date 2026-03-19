//go:build darwin

package darwin

/*
#include <libproc.h>
#include <sys/proc_info.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <netinet/in.h>
#include <stdlib.h>
*/
import "C"

import (
	"encoding/binary"
	"net"
	"syscall"
	"unsafe"
)

// TCPSocketList returns all TCP sockets on the system.
func TCPSocketList() ([]SocketInfo, error) {
	return listInetSockets(C.SOCKINFO_TCP)
}

// UDPSocketList returns all UDP sockets on the system.
func UDPSocketList() ([]SocketInfo, error) {
	return listInetSockets(C.SOCKINFO_IN)
}

// UnixSocketList returns all Unix domain sockets on the system.
func UnixSocketList() ([]SocketInfo, error) {
	pids, err := allPids()
	if err != nil {
		return nil, err
	}

	var result []SocketInfo
	seen := make(map[uint64]bool)

	for _, pid := range pids {
		sockets := pidUnixSockets(pid)
		for _, s := range sockets {
			key := unixSocketKey(s)
			if seen[key] {
				continue
			}
			seen[key] = true
			result = append(result, s)
		}
	}

	return result, nil
}

func listInetSockets(kind C.int) ([]SocketInfo, error) {
	pids, err := allPids()
	if err != nil {
		return nil, err
	}

	var result []SocketInfo
	seen := make(map[uint64]bool)

	for _, pid := range pids {
		sockets := pidInetSockets(pid, kind)
		for _, s := range sockets {
			key := inetSocketKey(s)
			if seen[key] {
				continue
			}
			seen[key] = true
			result = append(result, s)
		}
	}

	return result, nil
}

func allPids() ([]C.pid_t, error) {
	n := C.proc_listallpids(nil, 0)
	if n <= 0 {
		return nil, nil
	}
	pids := make([]C.pid_t, n)
	n = C.proc_listallpids(unsafe.Pointer(&pids[0]), C.int(n)*C.int(unsafe.Sizeof(pids[0])))
	if n <= 0 {
		return nil, nil
	}
	return pids[:n], nil
}

func procName(pid C.pid_t) string {
	var buf [256]byte
	C.proc_name(pid, unsafe.Pointer(&buf[0]), 256)
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf[:])
}

func pidInetSockets(pid C.pid_t, kind C.int) []SocketInfo {
	bufsize := C.proc_pidinfo(pid, C.PROC_PIDLISTFDS, 0, nil, 0)
	if bufsize <= 0 {
		return nil
	}

	fds := make([]C.struct_proc_fdinfo, bufsize/C.int(unsafe.Sizeof(C.struct_proc_fdinfo{})))
	bufsize = C.proc_pidinfo(pid, C.PROC_PIDLISTFDS, 0, unsafe.Pointer(&fds[0]), bufsize)
	if bufsize <= 0 {
		return nil
	}
	nfds := int(bufsize) / int(unsafe.Sizeof(C.struct_proc_fdinfo{}))

	name := "" // lazy — only resolve if we find a socket
	var result []SocketInfo
	for i := 0; i < nfds; i++ {
		if fds[i].proc_fdtype != C.PROX_FDTYPE_SOCKET {
			continue
		}

		var si C.struct_socket_fdinfo
		ret := C.proc_pidfdinfo(pid, fds[i].proc_fd, C.PROC_PIDFDSOCKETINFO,
			unsafe.Pointer(&si), C.int(unsafe.Sizeof(si)))
		if ret <= 0 {
			continue
		}

		family := si.psi.soi_family
		if family != C.AF_INET && family != C.AF_INET6 {
			continue
		}
		if si.psi.soi_kind != kind {
			continue
		}

		if name == "" {
			name = procName(pid)
		}

		info := SocketInfo{
			Family:      uint8(family),
			RecvQ:       uint32(si.psi.soi_rcv.sbi_cc),
			SendQ:       uint32(si.psi.soi_snd.sbi_cc),
			PID:         int32(pid),
			ProcessName: name,
		}

		proto := unsafe.Pointer(&si.psi.soi_proto[0])

		if kind == C.SOCKINFO_TCP {
			info.Protocol = syscall.IPPROTO_TCP
			tcp := (*C.struct_tcp_sockinfo)(proto)
			info.State = uint8(tcp.tcpsi_state)
			extractAddrs(&info, uint8(family), &tcp.tcpsi_ini)
		} else {
			info.Protocol = syscall.IPPROTO_UDP
			info.State = TCPS_CLOSED
			udp := (*C.struct_in_sockinfo)(proto)
			extractAddrs(&info, uint8(family), udp)
		}

		result = append(result, info)
	}

	return result
}

func pidUnixSockets(pid C.pid_t) []SocketInfo {
	bufsize := C.proc_pidinfo(pid, C.PROC_PIDLISTFDS, 0, nil, 0)
	if bufsize <= 0 {
		return nil
	}

	fds := make([]C.struct_proc_fdinfo, bufsize/C.int(unsafe.Sizeof(C.struct_proc_fdinfo{})))
	bufsize = C.proc_pidinfo(pid, C.PROC_PIDLISTFDS, 0, unsafe.Pointer(&fds[0]), bufsize)
	if bufsize <= 0 {
		return nil
	}
	nfds := int(bufsize) / int(unsafe.Sizeof(C.struct_proc_fdinfo{}))

	name := ""
	var result []SocketInfo
	for i := 0; i < nfds; i++ {
		if fds[i].proc_fdtype != C.PROX_FDTYPE_SOCKET {
			continue
		}

		var si C.struct_socket_fdinfo
		ret := C.proc_pidfdinfo(pid, fds[i].proc_fd, C.PROC_PIDFDSOCKETINFO,
			unsafe.Pointer(&si), C.int(unsafe.Sizeof(si)))
		if ret <= 0 {
			continue
		}

		if si.psi.soi_family != C.AF_UNIX {
			continue
		}

		if name == "" {
			name = procName(pid)
		}

		un := (*C.struct_un_sockinfo)(unsafe.Pointer(&si.psi.soi_proto[0]))
		// unsi_addr and unsi_caddr are unions → cgo sees [255]byte.
		// sockaddr_un: sun_path starts at byte offset 2 (after sun_len + sun_family).
		addrBytes := (*[255]byte)(unsafe.Pointer(&un.unsi_addr[0]))
		path := goStringFromBytes(addrBytes[2:])

		// Derive a state from soi_state flags.
		state := uint8(TCPS_CLOSED)
		soiState := uint16(si.psi.soi_state)
		if soiState&0x0002 != 0 { // SOI_S_ISCONNECTED
			state = TCPS_ESTABLISHED
		} else if soiState&0x0004 != 0 { // SOI_S_ISCONNECTING
			state = TCPS_SYN_SENT
		}
		// If it has no peer and is stream type, treat as listening.
		caddrBytes := (*[255]byte)(unsafe.Pointer(&un.unsi_caddr[0]))
		cpath := goStringFromBytes(caddrBytes[2:])
		if path != "" && cpath == "" && state == TCPS_CLOSED && si.psi.soi_type == C.SOCK_STREAM {
			state = TCPS_LISTEN
		}

		info := SocketInfo{
			Family:      syscall.AF_UNIX,
			Protocol:    0, // no protocol for unix
			State:       state,
			RecvQ:       uint32(si.psi.soi_rcv.sbi_cc),
			SendQ:       uint32(si.psi.soi_snd.sbi_cc),
			PID:         int32(pid),
			ProcessName: name,
			SocketType:  uint8(si.psi.soi_type),
			Path:        path,
		}

		result = append(result, info)
	}

	return result
}

// extractAddrs reads local/remote addresses and ports from an in_sockinfo.
func extractAddrs(info *SocketInfo, family uint8, ini *C.struct_in_sockinfo) {
	info.LocalPort = ntohs16(uint16(ini.insi_lport))
	info.RemotePort = ntohs16(uint16(ini.insi_fport))

	laddr := (*[16]byte)(unsafe.Pointer(&ini.insi_laddr[0]))
	faddr := (*[16]byte)(unsafe.Pointer(&ini.insi_faddr[0]))

	if family == syscall.AF_INET {
		info.LocalAddr = net.IPv4(laddr[12], laddr[13], laddr[14], laddr[15])
		info.RemoteAddr = net.IPv4(faddr[12], faddr[13], faddr[14], faddr[15])
	} else {
		info.LocalAddr = make(net.IP, net.IPv6len)
		copy(info.LocalAddr, laddr[:])
		info.RemoteAddr = make(net.IP, net.IPv6len)
		copy(info.RemoteAddr, faddr[:])
	}
}

func ntohs16(v uint16) uint16 {
	b := [2]byte{}
	binary.BigEndian.PutUint16(b[:], v)
	return binary.LittleEndian.Uint16(b[:])
}

func inetSocketKey(s SocketInfo) uint64 {
	h := uint64(s.Protocol)<<56 | uint64(s.LocalPort)<<40 | uint64(s.RemotePort)<<24
	if len(s.LocalAddr) >= 4 {
		h ^= uint64(s.LocalAddr[0])<<16 | uint64(s.LocalAddr[1])<<8 |
			uint64(s.LocalAddr[2]) | uint64(s.LocalAddr[3])<<32
	}
	return h
}

func unixSocketKey(s SocketInfo) uint64 {
	// Use PID + FD-position hash for dedup since path can be empty.
	h := uint64(s.PID) << 32
	for i, c := range s.Path {
		if i > 7 {
			break
		}
		h ^= uint64(c) << (uint(i) * 8)
	}
	h ^= uint64(s.SocketType) << 24
	return h
}

// goStringFromBytes extracts a Go string from a null-terminated byte slice.
func goStringFromBytes(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}
