package httpfoundation

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// RedirectResponse is Symfony\Component\HttpFoundation\RedirectResponse: a redirect with
// its Location header and an HTML page that refreshes to the target.
type RedirectResponse struct {
	*Response
	targetURL string
}

// NewRedirectResponse is new RedirectResponse($url, $status): an error for an empty URL or
// a status that is not a redirect (InvalidArgumentException). A 301 has no Cache-Control
// header unless one is set later.
func NewRedirectResponse(url string, status int) (*RedirectResponse, error) {
	r := &RedirectResponse{Response: NewResponse("", status)}
	if err := r.SetTargetURL(url); err != nil {
		return nil, err
	}
	if !r.IsRedirect() {
		return nil, fmt.Errorf("the HTTP status code is not a redirect (\"%d\" given)", status)
	}
	if status == 301 {
		r.Headers.Remove("Cache-Control")
	}
	return r, nil
}

// TargetURL is getTargetUrl().
func (r *RedirectResponse) TargetURL() string { return r.targetURL }

// SetTargetURL is setTargetUrl(): the URL, the HTML page and the Location and Content-Type
// headers.
func (r *RedirectResponse) SetTargetURL(url string) error {
	if url == "" {
		return errors.New("cannot redirect to an empty URL")
	}
	r.targetURL = url
	r.SetContent(RedirectPage(url))
	r.Headers.Set("Location", url)
	r.Headers.Set("Content-Type", "text/html; charset=utf-8")
	return nil
}

// RedirectPage is the content setTargetUrl() gives a redirect to url.
func RedirectPage(url string) string {
	escaped := htmlspecialchars(url)
	return `<!DOCTYPE html>
<html>
    <head>
        <meta charset="UTF-8" />
        <meta http-equiv="refresh" content="0;url='` + escaped + `'" />

        <title>Redirecting to ` + escaped + `</title>
    </head>
    <body>
        Redirecting to <a href="` + escaped + `">` + escaped + `</a>.
    </body>
</html>`
}

// htmlspecialchars is htmlspecialchars($s, ENT_QUOTES, 'UTF-8'): "" for invalid UTF-8.
func htmlspecialchars(s string) string {
	if !utf8.ValidString(s) {
		return ""
	}
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;").Replace(s)
}
