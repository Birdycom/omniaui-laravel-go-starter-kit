# OmniaUI Laravel for Go starter kit

A [Laravel for Go](https://laravel.com/go) 0.3 + Inertia 3 + React 19 starter kit built with
[OmniaCSS](https://omniacss.eu) and [OmniaUI](https://omniaui.eu) instead of Tailwind. One Go binary serves the app;
SQLite (pure Go, no cgo) is the database out of the box.

- Log in, register, forgot / reset password, email verification, password confirmation
- Settings: profile, password, appearance (light / dark / system), delete account
- An app shell with a collapsible sidebar (a sheet on phones), a top bar and three auth layouts
- A dashboard made of free OmniaUI React components: KPI tiles, an SVG line chart, status rows and a table
- 34 feature tests (`go test ./...`)

Laravel for Go has no two-factor authentication or passkeys yet, so this kit has neither.

## Install

The Laravel installer's `--using` works for PHP kits only, so clone this repository. You need Go 1.27+, Node 22+ and the
[Laravel CLI](https://laravel.com/go/docs/installation).

```bash
git clone https://github.com/Birdycom/omniaui-laravel-go-starter-kit my-app
cd my-app
laravel key:generate   # creates .env from .env.example
npm install
laravel migrate
laravel db:seed        # demo user: demo@omniaui.test / password
laravel dev
```

There is no live demo of this kit: run it locally, it takes a minute.

## Tests

```bash
go test ./...         # feature tests, SQLite in memory
npm run types:check
npm run build && npm run check:css
```

## How the styling works

- `resources/css/app.css` has `@omniaui;` (components) and `@omnia;` (utilities). The PostCSS plugin keeps only what the
  app uses.
- `postcss.config.js` scans `resources/js` and the source of every `@birdycom/omniaui-react` component the app imports.
- Theme tokens live in `resources/css/theme.css`; every component follows light and dark mode.
- `vite.config.ts` dedupes React, so the app and the OmniaUI components share one copy.
- `npm run check:css` fails when a page uses a class that the built CSS does not have.

## Icons

The icons are the OmniaCSS webicons, drawn by the `iconify-icon` web component: Material Design Icons (`mdi:`), MDI
Light (`mdi-light:`), Material Symbols (`material-symbols:`), SVG Spinners (`svg-spinners:`), Flags (`flag:`) and
VSCode Icons (`vscode-icons:`). Write `<Icon icon="mdi:cog-outline" />` anywhere in `resources/`; `vite-icons.js`
bundles only the icons you use, so the app never calls the Iconify API. Find names on https://omniaui.eu/ui/webicons.

## Routes

The pages call small route helpers in `resources/js/routes` (`login.form()`, `profile.update.url()` …) that match
`routes/web.go`. Add a helper there when you add a route.

## HTTPS

With `APP_ENV=production` the app only runs over HTTPS: plain HTTP is redirected (except the health check `/up`) and browsers
remember it for a year (`Strict-Transport-Security`). So your server needs a certificate before the first visitor. Local
development stays on HTTP. Behind a load balancer, add its address to `m.Proxies` in `bootstrap/app.go`; without it the app keeps redirecting.

## AI assistants

```bash
claude mcp add omniacss -- npx -y @birdycom/omniacss-mcp
```

The MCP server checks every class and gives the reference markup of every component; without MCP, point the assistant
at https://omniacss.eu/llms.txt and https://omniaui.eu/llms.txt.

## License

MIT, Copyright (c) Birdycom. Based on the MIT-licensed official
[Laravel for Go template](https://github.com/laravel/go).
