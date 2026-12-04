# GoatCounter

This is a Laravel for Go application: privacy-friendly web analytics. Tracked sites embed `/count.js`, which posts pageviews to `/count`, and a server-rendered dashboard (HTML templates, plain JavaScript, Chart.js, and Tailwind) shows them. The dashboard signs in with OpenID Connect.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, schema dumps, seeders, ticks, the OIDC provider, and services.
- `routes/` — Route definitions: `web.go` for the dashboard and sign-in, `collector.go` for the bare `/count` and `/count.js` routes that tracked sites call.
- `handlers/` — Request handler packages organized by resource (`dashboard`, `events`, `countscript`, `oidc`).
- `analytics/` — The `events` table and the dashboard's queries, periods, filters, and breakdowns.
- `visitor/` — What a request says about its visitor: IP, user agent, location, language, and source.
- `blocklist/` — Bot, cloud provider, and referrer spam lists, downloaded on start and refreshed hourly.
- `sites/` — The sites from `GOATCOUNTER_SITES` that are accepted and shown.
- `headers/` — HTTP header middleware (caching, HSTS, CSP).
- `libsql/` — The libSQL database driver for remote databases.
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `database/` — Migrations, schema dumps, and seeders (`sample_traffic` generates 30 days of traffic).
- `resources/views/` — Dashboard HTML templates; `resources/js/` — dashboard and `count.js` scripts.
- `tests/feature/` — Feature tests using `tests.New(t)` (signed in) or `tests.Guest(t)`.

## Commands

- Run the app locally: `laravel dev` (server and Vite), or `npm run dev:server` / `npm run dev:vite` on their own
- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Dashboard`) and `npm test` for the JavaScript
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate:fresh --seed`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...` (CI also runs `staticcheck`)
- Format Go: `gofmt -w .`
- Build frontend assets: `npm run build`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, as `analytics/`, `visitor/`, and `blocklist/` do.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) and test domain packages directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.
- The database is SQLite locally and libSQL in production; keep queries compatible with both.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `auth.Ability` policies, and permission checks. GoatCounter has no user model; the dashboard signs in through `handlers/oidc`.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks. GoatCounter uses none of these yet; background work runs as `Ticks` in `bootstrap/app.go`.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Inertia v3 + React + TypeScript pages. GoatCounter doesn't use Inertia; its dashboard is HTML templates in `resources/views/` with plain JavaScript in `resources/js/`.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
