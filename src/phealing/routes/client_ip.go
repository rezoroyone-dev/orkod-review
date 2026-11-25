package routes

import (
	"net"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
)

const defaultTrustedProxyCIDRs = "127.0.0.0/8,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16"

var trustedProxyNets = loadTrustedProxyNets()

func loadTrustedProxyNets() []*net.IPNet {
	raw, ok := os.LookupEnv("TRUSTED_PROXY_CIDRS")
	if !ok {
		raw = defaultTrustedProxyCIDRs
	}
	return parseTrustedProxyNets(raw)
}

func parseTrustedProxyNets(raw string) []*net.IPNet {
	var nets []*net.IPNet
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, network, err := net.ParseCIDR(part); err == nil {
			nets = append(nets, network)
			continue
		}
		if ip := net.ParseIP(part); ip != nil {
			bits := 128
			if ip.To4() != nil {
				bits = 32
			}
			nets = append(nets, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
		}
	}
	return nets
}

func ipInNets(ip net.IP, nets []*net.IPNet) bool {
	if ip == nil {
		return false
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	for _, network := range nets {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func clientIPFromRequest(remote net.IP, forwardedFor string, trusted []*net.IPNet) string {
	if remote == nil {
		return ""
	}
	remote = normalizeIP(remote)
	if !ipInNets(remote, trusted) {
		return remote.String()
	}

	value := strings.TrimSpace(forwardedFor)
	if value == "" {
		return remote.String()
	}
	parts := strings.Split(value, ",")
	if len(parts) > 32 {
		return remote.String()
	}

	client := remote.String()
	for i := len(parts) - 1; i >= 0; i-- {
		candidate := net.ParseIP(strings.TrimSpace(parts[i]))
		if candidate == nil {
			return remote.String()
		}
		candidate = normalizeIP(candidate)
		client = candidate.String()
		if !ipInNets(candidate, trusted) {
			return client
		}
	}
	return client
}

func normalizeIP(ip net.IP) net.IP {
	if v4 := ip.To4(); v4 != nil {
		return v4
	}
	return ip
}

func clientIPKey(c fiber.Ctx) string {
	return clientIPFromRequest(c.RequestCtx().RemoteIP(), c.Get(fiber.HeaderXForwardedFor), trustedProxyNets)
}
