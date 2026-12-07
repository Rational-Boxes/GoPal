package server

import (
	"fmt"
	"net/http"
	"net/netip"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// SingleSiteConfig is singlesite's configuration.
type SingleSiteConfig struct {
	// Site is the ID of the site to bind requests to; empty is the host's only site.
	Site string `yaml:"site"`
	// TrustedHostPatterns are $settings['trusted_host_patterns'], added to the site's own
	// (mw.TrustedHosts): regular expressions matched case-insensitively against the
	// request host without its port.
	TrustedHostPatterns []string `yaml:"trusted_host_patterns"`
}

// singlesite is the default site.resolver (doc 13 §5.1): every request is bound to the one
// site. Only trusted_host_patterns is checked, as DrupalKernel::initializeSettings() does:
// with patterns, a host that matches none, or that is malformed, gets Drupal's 400.
func newSingleSite(b mw.BuildContext) (mw.Middleware, error) {
	cfg := b.Config().(*SingleSiteConfig)
	var site mw.SiteHandle
	if cfg.Site != "" {
		if site = b.Sites().Site(cfg.Site); site == nil {
			return nil, fmt.Errorf("site %q is not one of the host's sites", cfg.Site)
		}
	} else {
		sites := b.Sites().Sites()
		if len(sites) != 1 {
			return nil, fmt.Errorf("the host has %d sites; singlesite serves one (set site:, or use a multisite resolver)", len(sites))
		}
		site = sites[0]
	}
	patterns := cfg.TrustedHostPatterns
	if th, ok := site.(mw.TrustedHosts); ok {
		patterns = append(th.TrustedHostPatterns(), patterns...)
	}
	hosts, err := compileTrustedHosts(patterns)
	if err != nil {
		return nil, err
	}
	return mw.Func(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if hosts != nil && !hosts.trusted(r.Host) {
				badHost(w)
				return
			}
			next.ServeHTTP(w, r.WithContext(mw.WithSite(r.Context(), site)))
		})
	}), nil
}

// trustedHosts is Request::setTrustedHosts(): patterns as "{pattern}i".
type trustedHosts struct{ res []*regexp.Regexp }

func compileTrustedHosts(patterns []string) (*trustedHosts, error) {
	if len(patterns) == 0 {
		return nil, nil
	}
	t := &trustedHosts{}
	for _, p := range patterns {
		re, err := regexp.Compile("(?i)" + p)
		if err != nil {
			return nil, fmt.Errorf("trusted_host_patterns: %q: %v", p, err)
		}
		t.res = append(t.res, re)
	}
	return t, nil
}

var portSuffix = regexp.MustCompile(`:\d+$`)

// trusted is Request::getHost() with trusted hosts: the host without its port, lowercase,
// must be well formed (isHostValid) and match a pattern.
func (t *trustedHosts) trusted(host string) bool {
	host = strings.ToLower(portSuffix.ReplaceAllString(strings.TrimSpace(host), ""))
	if host != "" && !validHost(host) {
		return false
	}
	for _, re := range t.res {
		if re.MatchString(host) {
			return true
		}
	}
	return false
}

var (
	hostChars    = regexp.MustCompile(`[-a-zA-Z0-9_]+\.?`)
	numericLabel = regexp.MustCompile(`\.[0-9]+\.?$`)
)

// validHost is Request::isHostValid().
func validHost(host string) bool {
	if host[0] == '[' {
		if host[len(host)-1] != ']' {
			return false
		}
		a, err := netip.ParseAddr(host[1 : len(host)-1])
		return err == nil && a.Is6()
	}
	if numericLabel.MatchString(host) {
		a, err := netip.ParseAddr(strings.TrimSuffix(host, "."))
		return err == nil && a.Is4()
	}
	return hostChars.ReplaceAllString(host, "") == ""
}

// badHost is DrupalKernel::handleException() for the BadRequestHttpException of
// initializeSettings().
func badHost(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=UTF-8")
	h.Set("Cache-Control", "no-cache, private")
	w.WriteHeader(http.StatusBadRequest)
	_, _ = w.Write([]byte("The provided host name is not valid for this server."))
}
