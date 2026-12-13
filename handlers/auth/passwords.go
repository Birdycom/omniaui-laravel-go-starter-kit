package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ForgotPasswordForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPasswordForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type ResetPasswordForm struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *ResetPasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("auth/forgot-password")
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	// The same message whether or not the email has an account.
	r.Session().Flash("status", "If that email has an account, we've sent it a reset link.")

	return web.Back()
}

func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("auth/reset-password", inertia.Props{
		"token":         r.PathValue("token"),
		"email":         r.URL.Query().Get("email"),
		"passwordRules": PasswordRules,
	})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ResetPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := laravelauth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Your password has been reset.")

	return web.RedirectRoute("login")
}
