package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

const hsts = "max-age=31536000"

func production(t *testing.T) *webtest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
		"APP_URL": "http://example.com",
	})).Client
}

func TestProductionRedirectsHTTPToHTTPS(t *testing.T) {
	res := production(t).Get("/login?a=1")

	if len(res.Redirects) == 0 || res.Redirects[0].Status != http.StatusMovedPermanently {
		t.Fatalf("expected a 301 first, got %v", res.Redirects)
	}
	if got := location(res); got != "https://example.com/login?a=1" {
		t.Fatalf("expected the same page over https, got %q", got)
	}
}

func TestProductionKeepsTheMethodOfAPost(t *testing.T) {
	res := production(t).Post("/login", url.Values{"email": {"info@company1.example"}})

	if res.Status != http.StatusPermanentRedirect || location(res) != "https://example.com/login" {
		t.Fatalf("expected a 308 to https, got %d to %q", res.Status, location(res))
	}
}

func TestProductionServesHTTPSBehindAProxyWithHSTS(t *testing.T) {
	res := production(t).WithIP("127.0.0.1").WithHeader("X-Forwarded-Proto", "https").Get("/login")

	if len(res.Redirects) != 0 || res.Status != http.StatusOK {
		t.Fatalf("expected the page itself, got %d after %v", res.Status, res.Redirects)
	}
	if got := res.Header.Get("Strict-Transport-Security"); got != hsts {
		t.Fatalf("expected HSTS, got %q", got)
	}
}

func TestProductionHealthRouteStaysOnHTTP(t *testing.T) {
	res := production(t).Get("/up")

	if len(res.Redirects) != 0 || res.Status != http.StatusOK {
		t.Fatalf("expected 200 without a redirect, got %d after %v", res.Status, res.Redirects)
	}
}

func TestHTTPStaysPossibleOutsideProduction(t *testing.T) {
	res := tests.New(t).Get("/login")

	if len(res.Redirects) != 0 || res.Status != http.StatusOK || res.Header.Get("Strict-Transport-Security") != "" {
		t.Fatalf("expected the plain page, got %d after %v", res.Status, res.Redirects)
	}
}
