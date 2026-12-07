package server

import (
	"compress/gzip"
	"fmt"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// CompressionConfig is compression's configuration.
type CompressionConfig struct {
	// MinSize: a response that declares a smaller Content-Length is sent as is.
	MinSize int64 `yaml:"min_size"`
	// Types are the media types compressed.
	Types []string `yaml:"types"`
	// Level is the gzip level (-1 is gzip's default, 1 fastest to 9 best).
	Level int `yaml:"level"`
}

var defaultCompressionTypes = []string{"text/html", "application/json", "application/vnd.api+json", "text/css",
	"text/javascript", "application/javascript", "image/svg+xml", "text/plain", "application/xml"}

func (c *CompressionConfig) Validate() error {
	if c.Level < gzip.HuffmanOnly || c.Level > gzip.BestCompression {
		return fmt.Errorf("level %d: want -1 to 9", c.Level)
	}
	return nil
}

// compression gzips responses of the configured types for clients that accept gzip. It
// holds the first min_size bytes, then decides from the Content-Type, the Content-Length
// and the size, and streams: a flush (BigPipe) ends the holding and flushes the compressor
// too, so every chunk sent so far reaches the client.
func newCompression(b mw.BuildContext) (mw.Middleware, error) {
	cfg := b.Config().(*CompressionConfig)
	pool := sync.Pool{New: func() any {
		w, _ := gzip.NewWriterLevel(nil, cfg.Level)
		return w
	}}
	return mw.Func(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Range") != "" {
				next.ServeHTTP(w, r)
				return
			}
			accepts := r.Method != http.MethodHead && acceptsGzip(r.Header.Get("Accept-Encoding"))
			var gz *gzip.Writer
			var iw mw.Intercepted
			var buffer *mw.Buffering
			if cfg.MinSize > 0 {
				// Up to min_size bytes are held, so that a short response without a
				// Content-Length is not compressed either.
				buffer = mw.BufferUpTo(int(cfg.MinSize))
			}
			iw = mw.Intercept(w, mw.Hooks{
				Buffer: buffer,
				BeforeHeader: func(status int, h http.Header) int {
					if !compressible(status, h, cfg) {
						return status
					}
					if body, complete := iw.Buffered(); complete && int64(len(body)) < cfg.MinSize {
						addVary(h)
						return status
					}
					addVary(h)
					if !accepts {
						return status
					}
					gz = pool.Get().(*gzip.Writer)
					gz.Reset(w)
					h.Set("Content-Encoding", "gzip")
					h.Del("Content-Length")
					if et := h.Get("ETag"); et != "" && !strings.HasPrefix(et, "W/") {
						h.Set("ETag", "W/"+et)
					}
					return status
				},
				OnWrite: func(p []byte) ([]byte, error) {
					if gz == nil {
						return p, nil
					}
					_, err := gz.Write(p)
					return nil, err
				},
				OnFlush: func() {
					if gz != nil {
						_ = gz.Flush()
					}
				},
			})
			// Not deferred: after a panic nothing is sent, so recover can still answer 500.
			next.ServeHTTP(iw, r)
			_ = iw.Finish()
			if gz != nil {
				_ = gz.Close()
				gz.Reset(nil)
				pool.Put(gz)
			}
		})
	}), nil
}

func addVary(h http.Header) {
	for _, v := range h.Values("Vary") {
		for _, p := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(p), "Accept-Encoding") {
				return
			}
		}
	}
	h.Add("Vary", "Accept-Encoding")
}

func compressible(status int, h http.Header, cfg *CompressionConfig) bool {
	if status < 200 || status == http.StatusNoContent || status == http.StatusNotModified || status == http.StatusPartialContent {
		return false
	}
	if h.Get("Content-Encoding") != "" || strings.Contains(h.Get("Cache-Control"), "no-transform") {
		return false
	}
	if cl := h.Get("Content-Length"); cl != "" {
		if n, err := strconv.ParseInt(cl, 10, 64); err == nil && n < cfg.MinSize {
			return false
		}
	}
	t, _, err := mime.ParseMediaType(h.Get("Content-Type"))
	return err == nil && slices.Contains(cfg.Types, t)
}

// acceptsGzip reads Accept-Encoding: gzip (or *) with a non-zero q.
func acceptsGzip(ae string) bool {
	for _, part := range strings.Split(ae, ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		coding = strings.ToLower(strings.TrimSpace(coding))
		if coding != "gzip" && coding != "*" {
			continue
		}
		if q, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			if f, err := strconv.ParseFloat(q, 64); err == nil && f == 0 {
				return false
			}
		}
		return true
	}
	return false
}
