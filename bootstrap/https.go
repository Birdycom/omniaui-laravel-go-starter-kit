package bootstrap

import (
	"net/http"

	"go.laravel.com/web"
)

// forceHTTPS sends every visitor to HTTPS and tells browsers to remember it for a year. Options registers it in
// production only.
func forceHTTPS(r *web.Request, next web.Next) *web.Response {
	// Load balancers check the health route over plain HTTP.
	if r.URL.Path == "/up" {
		return next(r)
	}

	if !r.IsSecure() {
		status := http.StatusMovedPermanently
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			status = http.StatusPermanentRedirect // keeps the method and the body
		}

		return web.Redirect("https://" + r.Host + r.URL.RequestURI()).WithStatus(status)
	}

	return next(r).WithHeader("Strict-Transport-Security", "max-age=31536000")
}
