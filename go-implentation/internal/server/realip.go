package server

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// RealIPConfig is real_ip's configuration: Drupal's reverse_proxy settings, moved to the
// server tier (doc 13 §1). With no trusted proxies (Drupal's reverse_proxy FALSE) the
// forwarded headers are ignored.
type RealIPConfig struct {
	// TrustedProxies are reverse_proxy_addresses: IP addresses or CIDR ranges.
	TrustedProxies []string `yaml:"trusted_proxies"`
	// Headers are reverse_proxy_trusted_headers: which of X-Forwarded-For,
	// X-Forwarded-Host, X-Forwarded-Port, X-Forwarded-Proto and Forwarded are believed.
	// Drupal's default is all of them.
	Headers []string `yaml:"headers"`

	proxies []netip.Prefix
}

var defaultForwardedHeaders = []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Port", "X-Forwarded-Proto", "Forwarded"}

func (c *RealIPConfig) Validate() error {
	c.proxies = nil
	for _, p := range c.TrustedProxies {
		pre, err := netip.ParsePrefix(p)
		if err != nil {
			a, err2 := netip.ParseAddr(p)
			if err2 != nil {
				return fmt.Errorf("trusted_proxies: %q is neither an IP address nor a CIDR range", p)
			}
			pre = netip.PrefixFrom(a, a.BitLen())
		}
		c.proxies = append(c.proxies, pre.Masked())
	}
	for i, h := range c.Headers {
		c.Headers[i] = http.CanonicalHeaderKey(h)
		if !slices.Contains(defaultForwardedHeaders, c.Headers[i]) {
			return fmt.Errorf("headers: %q is not one of %v", h, defaultForwardedHeaders)
		}
	}
	return nil
}

func (c *RealIPConfig) trusted(ip string) bool {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	a = a.Unmap()
	for _, p := range c.proxies {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// real_ip sets mw.ClientIP and mw.Scheme. When the peer is a trusted proxy, the client IP is
// Symfony's Request::getClientIp() over X-Forwarded-For (or Forwarded: for=): the
// right-most address that is not a trusted proxy. The forwarded proto, host and port are
// applied to the request too, so the site sees what the client used: RemoteAddr becomes
// the client's address, Host the forwarded host, and an https request gets a non-nil
// r.TLS (an empty tls.ConnectionState; the TLS ended at the proxy).
func newRealIP(b mw.BuildContext) (mw.Middleware, error) {
	cfg := b.Config().(*RealIPConfig)
	use := func(h string) bool { return slices.Contains(cfg.Headers, h) }
	return mw.Func(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peer := hostOnly(r.RemoteAddr)
			scheme := "http"
			if r.TLS != nil {
				scheme = "https"
			}
			client := peer
			if len(cfg.proxies) > 0 && cfg.trusted(peer) {
				fwd := parseForwarded(r.Header.Values("Forwarded"))
				var chain []string
				if use("X-Forwarded-For") && r.Header.Get("X-Forwarded-For") != "" {
					for _, v := range r.Header.Values("X-Forwarded-For") {
						for _, p := range strings.Split(v, ",") {
							chain = append(chain, strings.TrimSpace(p))
						}
					}
				} else if use("Forwarded") {
					for _, f := range fwd {
						if f["for"] != "" {
							chain = append(chain, f["for"])
						}
					}
				}
				client = clientIP(chain, peer, cfg)
				proto, host, port := "", "", ""
				if use("X-Forwarded-Proto") {
					proto = first(r.Header.Get("X-Forwarded-Proto"))
				}
				if proto == "" && use("Forwarded") && len(fwd) > 0 {
					proto = fwd[0]["proto"]
				}
				if use("X-Forwarded-Host") {
					host = first(r.Header.Get("X-Forwarded-Host"))
				}
				if host == "" && use("Forwarded") && len(fwd) > 0 {
					host = fwd[0]["host"]
				}
				if use("X-Forwarded-Port") {
					port = first(r.Header.Get("X-Forwarded-Port"))
				}
				r = r.Clone(r.Context())
				switch strings.ToLower(proto) {
				case "https", "on", "ssl", "1":
					scheme = "https"
					if r.TLS == nil {
						r.TLS = &tls.ConnectionState{}
					}
				case "http":
					scheme = "http"
					r.TLS = nil
				}
				if host != "" {
					r.Host = host
				}
				if port != "" {
					h := r.Host
					if hh, _, err := net.SplitHostPort(h); err == nil {
						h = hh
					}
					if (scheme == "https" && port == "443") || (scheme == "http" && port == "80") {
						r.Host = h
					} else {
						r.Host = net.JoinHostPort(strings.Trim(h, "[]"), port)
					}
				}
				if client != peer {
					_, p, err := net.SplitHostPort(r.RemoteAddr)
					if err != nil {
						p = "0"
					}
					r.RemoteAddr = net.JoinHostPort(client, p)
				}
			}
			ctx := mw.WithScheme(mw.WithClientIP(r.Context(), client), scheme)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}), nil
}

// clientIP is Request::normalizeAndFilterClientIps() followed by getClientIp(): the chain
// with the peer appended, ports stripped, invalid and trusted addresses dropped; the last
// remaining one, or the first trusted one when every address is a proxy.
func clientIP(chain []string, peer string, cfg *RealIPConfig) string {
	chain = append(chain, peer)
	var firstTrusted string
	var kept []string
	for _, ip := range chain {
		if strings.HasPrefix(ip, "[") {
			if i := strings.Index(ip, "]"); i > 0 {
				ip = ip[1:i]
			}
		} else if strings.Contains(ip, ".") && strings.Count(ip, ":") == 1 {
			ip = ip[:strings.Index(ip, ":")]
		}
		if _, err := netip.ParseAddr(ip); err != nil {
			continue
		}
		if cfg.trusted(ip) {
			if firstTrusted == "" {
				firstTrusted = ip
			}
			continue
		}
		kept = append(kept, ip)
	}
	if len(kept) == 0 {
		return firstTrusted
	}
	return kept[len(kept)-1]
}

// parseForwarded reads RFC 7239 Forwarded headers: one map per element.
func parseForwarded(values []string) []map[string]string {
	var out []map[string]string
	for _, v := range values {
		for _, elem := range strings.Split(v, ",") {
			m := map[string]string{}
			for _, pair := range strings.Split(elem, ";") {
				k, val, ok := strings.Cut(strings.TrimSpace(pair), "=")
				if !ok {
					continue
				}
				m[strings.ToLower(k)] = strings.Trim(val, `"`)
			}
			if len(m) > 0 {
				out = append(out, m)
			}
		}
	}
	return out
}

func first(v string) string {
	v, _, _ = strings.Cut(v, ",")
	return strings.TrimSpace(v)
}

func hostOnly(addr string) string {
	if h, _, err := net.SplitHostPort(addr); err == nil {
		return h
	}
	return addr
}
