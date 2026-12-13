package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/handlers/dashboard"
	"app/handlers/settings"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", authhandlers.ShowRegister)
		route.Post("/register", authhandlers.Register)

		route.Get("/login", authhandlers.ShowLogin).Name("login")
		route.Post("/login", authhandlers.Login)

		route.Get("/forgot-password", authhandlers.ShowForgotPassword)
		route.Post("/forgot-password", authhandlers.SendResetLink)

		route.Get("/reset-password/{token}", authhandlers.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", authhandlers.ResetPassword)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", authhandlers.Logout)

		route.Get("/verify-email", authhandlers.VerificationNotice).Name("verification.notice")
		route.Post("/email/verification-notification", authhandlers.ResendVerification).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/verify-email/{id}/{hash}", authhandlers.VerifyEmail).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Get("/user/confirm-password", authhandlers.ShowConfirmPassword)
		route.Post("/user/confirm-password", authhandlers.ConfirmPassword).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-confirm"))

		route.Get("/settings", settings.RedirectToProfile)
		route.Get("/settings/profile", settings.ShowProfile)
		route.Patch("/settings/profile", settings.UpdateProfile)
	})

	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Delete("/settings/profile", settings.DeleteAccount)
		route.Get("/settings/security", settings.ShowSecurity).Middleware(authhandlers.RequirePassword{})
		route.Put("/settings/password", settings.UpdatePassword).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-update"))
		route.Get("/settings/appearance", settings.ShowAppearance)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
