package auth

import (
	"errors"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

func VerificationNotice(r *web.Request) *web.Response {
	if r.User[models.User]().HasVerifiedEmail() {
		return laravelauth.RedirectIntended("/dashboard")
	}

	return inertia.Render("auth/verify-email")
}

func ResendVerification(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasVerifiedEmail() {
		return laravelauth.RedirectIntended("/dashboard")
	}

	if err := laravelauth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "verification-link-sent")

	return web.Back()
}

func VerifyEmail(r *web.Request) *web.Response {
	_, err := laravelauth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, laravelauth.ErrInvalidVerificationLink):
		r.Session().Flash("status", "That verification link has expired or is invalid. Please request a new one.")

		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}

	return laravelauth.RedirectIntended("/dashboard")
}
