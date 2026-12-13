package bootstrap

import (
	"net/url"
	"strings"

	"go.laravel.com/web"
)

// sameHostReferer drops a Referer header from another host, so web.Back() and failed validation never
// redirect to another site.
func sameHostReferer(r *web.Request, next web.Next) *web.Response {
	if referer := r.Header.Get("Referer"); referer != "" && !sameHost(referer, r.Host) {
		r.Header.Del("Referer")
	}

	return next(r)
}

// sameHost reports whether referer is a path on this site or an http(s) URL on host.
func sameHost(referer, host string) bool {
	if strings.HasPrefix(referer, "/") {
		// A path, but not "//other.example" or "/\other.example", which browsers read as another host.
		return !strings.HasPrefix(referer, "//") && !strings.HasPrefix(referer, "/\\")
	}

	u, err := url.Parse(referer)

	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && strings.EqualFold(u.Host, host)
}
