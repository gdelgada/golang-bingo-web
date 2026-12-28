package server

import (
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"sync"
)

// clientIP returns a function that tells which address the limits apply to.
func clientIP(trustProxy bool) func(*http.Request) string {
	var warn sync.Once
	return func(r *http.Request) string {
		forwarded := r.Header.Values("X-Forwarded-For")
		if trustProxy && len(forwarded) > 0 {
			// The proxy adds the address it sees at the end. Whatever comes
			// before may have been written by the client.
			last := forwarded[len(forwarded)-1]
			last = strings.TrimSpace(last[strings.LastIndex(last, ",")+1:])
			if ip, err := netip.ParseAddr(last); err == nil {
				return limitKey(ip)
			}
		}
		if !trustProxy && len(forwarded) > 0 {
			warn.Do(func() {
				log.Print("⚠️  Requests come through a proxy: set TRUST_PROXY=true, or all players will share the limits of a single address")
			})
		}
		addr, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil {
			return r.RemoteAddr
		}
		return limitKey(addr.Addr())
	}
}

// limitKey groups the IPv6 addresses of a network, since a single computer can
// use any of them.
func limitKey(ip netip.Addr) string {
	ip = ip.Unmap().WithZone("")
	if ip.Is6() {
		if network, err := ip.Prefix(64); err == nil {
			return network.String()
		}
	}
	return ip.String()
}

// publicURL returns a function that tells where players can open the page, or
// "" if the address that the host is using works for them too.
func publicURL(configured, lanIP string) func(*http.Request) string {
	return func(r *http.Request) string {
		if configured != "" {
			return configured
		}
		host, port, err := net.SplitHostPort(r.Host)
		if err != nil {
			host, port = strings.Trim(r.Host, "[]"), ""
		}
		if lanIP == "" || !isLoopback(host) {
			return ""
		}
		if port == "" {
			return "http://" + lanIP
		}
		return "http://" + net.JoinHostPort(lanIP, port)
	}
}

func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.Unmap().IsLoopback()
}

// LANURL returns the address of this server for other devices of the network,
// or "" if it is unknown.
func LANURL(port string) string {
	if ip := lanIP(); ip != "" {
		return "http://" + net.JoinHostPort(ip, port)
	}
	return ""
}

// lanIP returns the IPv4 address of this computer in its network, or "".
func lanIP() string {
	// Inside a container it would be an address that only the host can reach
	for _, file := range []string{"/.dockerenv", "/run/.containerenv"} {
		if _, err := os.Stat(file); err == nil {
			return ""
		}
	}

	// Choosing a route for UDP sends nothing. The address is reserved for
	// documentation, so it follows the default route.
	if conn, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		defer conn.Close()
		if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok && !addr.IP.IsLoopback() {
			return addr.IP.String()
		}
	}

	// Networks without internet access may have no default route
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		if network, ok := addr.(*net.IPNet); ok && network.IP.To4() != nil && network.IP.IsPrivate() {
			return network.IP.String()
		}
	}
	return ""
}
