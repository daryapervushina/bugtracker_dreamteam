package middleware

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

func (s *Stack) ClientIP(r *http.Request) string {
	host, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil {
		host = r.RemoteAddr
	}

	peer, e := netip.ParseAddr(host)
	if e != nil {
		return host
	}

	trusted := func(ip netip.Addr) bool {
		for _, prefix := range s.Config.TrustedProxyCIDRs {
			if prefix.Contains(ip) {
				return true
			}
		}

		return false
	}
	if !trusted(peer) {
		return peer.String()
	}

	parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	current := peer
	for i := len(parts) - 1; i >= 0; i-- {
		ip, e := netip.ParseAddr(strings.TrimSpace(parts[i]))
		if e != nil {
			return peer.String()
		}

		current = ip

		if !trusted(ip) {
			break
		}
	}

	return current.String()
}
