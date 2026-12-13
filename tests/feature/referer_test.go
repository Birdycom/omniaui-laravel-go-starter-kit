package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/webtest"

	"app/tests"
)

// location is where the response to the request the test sent redirected, before the client followed it.
func location(res *webtest.Response) string {
	if len(res.Redirects) > 0 {
		return res.Redirects[0].Header.Get("Location")
	}

	return res.Header.Get("Location")
}

func TestBackIgnoresARefererFromAnotherSite(t *testing.T) {
	client := tests.New(t)

	res := client.WithHeader("Referer", "https://evil.example/phish").
		Post("/forgot-password", url.Values{"email": {"info@company1.example"}})

	if got := location(res); got == "" || strings.Contains(got, "evil.example") {
		t.Fatalf("expected a redirect within the app, got %q", got)
	}
}

func TestBackKeepsARefererFromTheSameSite(t *testing.T) {
	client := tests.New(t)

	res := client.WithHeader("Referer", "http://example.com/forgot-password").
		Post("/forgot-password", url.Values{"email": {"info@company1.example"}})

	if got := location(res); !strings.HasSuffix(got, "/forgot-password") {
		t.Fatalf("expected a redirect back to /forgot-password, got %q", got)
	}
}

func TestBackIgnoresAProtocolRelativeReferer(t *testing.T) {
	client := tests.New(t)

	for _, referer := range []string{"//evil.example/phish", `/\evil.example/phish`} {
		res := client.WithHeader("Referer", referer).
			Post("/forgot-password", url.Values{"email": {"info@company1.example"}})

		if got := location(res); strings.Contains(got, "evil.example") {
			t.Fatalf("expected a redirect within the app for %q, got %q", referer, got)
		}
	}
}
