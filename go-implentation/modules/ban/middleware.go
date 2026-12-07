package ban

import (
	"log/slog"
	"net"
	"net/http"

	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// MiddlewareID is the service ID of the middleware.
const MiddlewareID = "ban.middleware"

// MiddlewarePriority is the http_middleware tag's priority in ban.services.yml: before page
// caching (200), so banned users are never served cached pages.
const MiddlewarePriority = 250

// Middleware is BanMiddleware.
type Middleware struct {
	Manager IPManager
	// Logger logs a failed ban lookup, which Drupal turns into an error page.
	Logger *slog.Logger
}

// NewMiddleware is new BanMiddleware($http_kernel, $manager), without the kernel: Wrap
// takes it.
func NewMiddleware(manager IPManager, logger *slog.Logger) *Middleware {
	return &Middleware{Manager: manager, Logger: logger}
}

// Wrap is the middleware around the next handler (the decorated kernel).
func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.handle(w, r, next)
	})
}

// handle is handle(): a banned client gets a bare 403; everyone else goes on to next.
func (m *Middleware) handle(w http.ResponseWriter, r *http.Request, next http.Handler) {
	ip := ClientIP(r)
	banned, err := m.Manager.IsBanned(r.Context(), ip)
	if err != nil {
		// The exception reaches the outermost kernel, which answers with its error page.
		logger := m.Logger
		if logger == nil {
			logger = slog.Default()
		}
		logger.Error("ban: checking the client IP failed", "error", err)
		http.Error(w, "The website encountered an unexpected error. Try again later.", http.StatusInternalServerError)
		return
	}
	if banned {
		// new Response(new FormattableMarkup('@ip has been banned', ['@ip' => $ip]), 403).
		// The headers are what Symfony's Response and PHP add to it: the response leaves
		// before the kernel's response listeners run.
		w.Header().Set("Cache-Control", "no-cache, private")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte(crender.NewFormattableMarkup("@ip has been banned", crender.Args{"@ip": ip}).String()))
		}
		return
	}
	next.ServeHTTP(w, r)
}

// ClientIP is Request::getClientIp() with no trusted proxies (Drupal's default, without the
// reverse_proxy setting): the peer's address.
func ClientIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
