// Package settings holds the profile, password and appearance settings.
package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// toast flashes a message for the toaster of the React layout.
func toast(r *web.Request, message string) {
	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": message})
}

type ProfileForm struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *ProfileForm) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255),
			model.Unique[models.User]().Ignore(r.User[models.User]())),
	), nil
}

type DeleteForm struct {
	Password string `json:"password"`
}

func (DeleteForm) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *DeleteForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

type PasswordForm struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (PasswordForm) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *PasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func RedirectToProfile(r *web.Request) *web.Response {
	return web.Redirect("/settings/profile")
}

func ShowProfile(r *web.Request) *web.Response {
	return inertia.Render("settings/profile", inertia.Props{"mustVerifyEmail": true})
}

func UpdateProfile(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if form.Email == user.Email {
		err = model.Update(r, user, db.Values{"name": form.Name})
	} else {
		// A new address has to be verified again.
		err = model.Update(r, user, db.Values{"name": form.Name, "email": form.Email, "email_verified_at": nil})
		if err == nil {
			err = auth.SendVerificationLink(r, user)
		}
	}
	if err != nil {
		return web.Fail(err)
	}

	toast(r, "Profile updated.")

	return web.Redirect("/settings/profile")
}

func DeleteAccount(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteForm](); err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func ShowSecurity(r *web.Request) *web.Response {
	return inertia.Render("settings/security", inertia.Props{"passwordRules": "minlength: 8;"})
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[PasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	toast(r, "Password updated.")

	return web.Back()
}

func ShowAppearance(r *web.Request) *web.Response {
	return inertia.Render("settings/appearance")
}
