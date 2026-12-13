package auth

import (
	"net/http"
	"time"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// confirmedAt is the session key of the last password confirmation (Unix seconds).
const confirmedAt = "auth.password_confirmed_at"

// ConfirmTimeout is how long a password confirmation lasts, as in Laravel.
const ConfirmTimeout = 3 * time.Hour

type ConfirmPasswordForm struct {
	Password string `json:"password"`
}

func (ConfirmPasswordForm) Authorize(r *web.Request) error {
	return laravelauth.Authenticated(r)
}

func (f *ConfirmPasswordForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, laravelauth.CurrentPassword))
}

func ShowConfirmPassword(r *web.Request) *web.Response {
	return inertia.Render("auth/confirm-password")
}

func ConfirmPassword(r *web.Request) *web.Response {
	if _, err := r.Validate[ConfirmPasswordForm](); err != nil {
		return web.Fail(err)
	}

	r.Session().Put(confirmedAt, time.Now().Unix())

	return laravelauth.RedirectIntendedRoute("dashboard")
}

// RecentlyConfirmed reports whether the user confirmed their password in the last three hours.
func RecentlyConfirmed(r *web.Request) bool {
	var at int64
	switch value := r.Session().Get(confirmedAt).(type) {
	case int64:
		at = value
	case int:
		at = int64(value)
	case float64:
		at = int64(value)
	default:
		return false
	}

	return time.Since(time.Unix(at, 0)) < ConfirmTimeout
}

// RequirePassword sends users who haven't confirmed their password recently to the confirm page first.
type RequirePassword struct{}

func (RequirePassword) Handle(r *web.Request, next web.Next) *web.Response {
	if RecentlyConfirmed(r) {
		return next(r)
	}

	// The same key that Authenticate uses, so RedirectIntendedRoute returns here after the confirmation.
	if r.Method == http.MethodGet {
		r.Session().Put("url.intended", r.FullURL())
	}

	return web.Redirect("/user/confirm-password")
}
