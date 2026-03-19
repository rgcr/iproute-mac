package format

import (
	gonet "net"
	"sync"
)

// resolveIP does a reverse DNS lookup on an IP, returning the hostname
// or the original IP string if resolution fails. Results are cached.
func resolveIP(ip gonet.IP) string {
	if ip == nil {
		return ""
	}
	s := ip.String()
	resolveCache.mu.RLock()
	if name, ok := resolveCache.m[s]; ok {
		resolveCache.mu.RUnlock()
		return name
	}
	resolveCache.mu.RUnlock()

	names, err := gonet.LookupAddr(s)
	result := s
	if err == nil && len(names) > 0 {
		// LookupAddr returns FQDN with trailing dot — strip it.
		name := names[0]
		if len(name) > 0 && name[len(name)-1] == '.' {
			name = name[:len(name)-1]
		}
		result = name
	}

	resolveCache.mu.Lock()
	resolveCache.m[s] = result
	resolveCache.mu.Unlock()
	return result
}

var resolveCache = struct {
	mu sync.RWMutex
	m  map[string]string
}{m: make(map[string]string)}

// maybeResolveIP returns a resolved hostname if resolve is true,
// otherwise the plain IP string.
func maybeResolveIP(resolve bool, ip gonet.IP) string {
	if ip == nil {
		return ""
	}
	if resolve {
		return resolveIP(ip)
	}
	return ip.String()
}
