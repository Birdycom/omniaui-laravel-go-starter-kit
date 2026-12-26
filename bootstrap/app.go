package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// A reverse proxy on the same machine (Laravel Herd, nginx) terminates HTTPS: trust its X-Forwarded-*
			// headers so redirects and links keep https://. List your load balancer here in production, or
			// forceHTTPS sees every request as plain HTTP and redirects without end.
			m.Proxies = []string{"127.0.0.1", "::1"}

			if cfg.App.Env == config.Production {
				m.Global.Prepend(web.MiddlewareFunc(forceHTTPS))
			}

			// The frontend writes these two cookies itself, without encryption.
			m.Replace(middleware.EncryptCookies{Except: []string{"appearance", "sidebar_state"}})

			// web.Back() and failed validation redirect to the Referer: ignore one from another site.
			m.Web.Append(web.MiddlewareFunc(sameHostReferer))
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	sidebarOpen := true
	if c, err := r.Cookie("sidebar_state"); err == nil {
		sidebarOpen = c.Value != "false"
	}

	return inertia.Props{
		"name":        config.From(r).App.Name,
		"auth":        map[string]any{"user": models.CurrentUser(r.Context())},
		"sidebarOpen": sidebarOpen,
		"status":      r.Session().Get("status"),
	}, nil
}
