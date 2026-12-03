This is a heavily trimmed-down fork of [GoatCounter][www] for our own sites. It
replaces Plausible: the data model and counting rules follow Plausible, and a
Plausible CSV export was imported into the database once, so the dashboard
shows the full history.

What's left is the `count.js` tracking script, the `/count` endpoint, and the
dashboard. There is no API, no export, no user management, no settings page,
no email, no translations, and no background jobs. It's built on
[Laravel for Go][laravel].

[www]: https://www.goatcounter.com
[laravel]: https://laravel.com/blog/introducing-laravel-for-go


How data is stored
------------------
All data is in one table, `events` (see [its migration](database/migrations/0001_01_01_000000_create_events_tables.sql)),
plus `salts` for the daily random salts of visitor hashes (older than a day
are deleted).

A collected row is one pageview or custom event, stored the way Plausible
stores them: the event `name` ("pageview" or a custom name), `hostname`
without "www.", the URL `path` as sent (decoded, without query string, a
trailing slash kept), custom event `props`, `source` ("Google", "LinkedIn",
"news.ycombinator.com" or the `utm_source`), `referrer` (host and path), all
five UTM parameters, browser and OS with major.minor versions, the device type
(from the User-Agent), country, and language.

The Plausible history is in the same table, with the same columns. A
Plausible export isn't a list of visits but a separate daily total for each
dimension (visits per browser per day, visits per source per day, …), so a
migrated row is one of those totals: `aggregate` says which export file it's
from, Plausible's counts are in the `visits`, `pageviews`, `bounces`, …
columns, and its `ts` is midnight of that day. Values are stored as
exported, which is how the collector stores new data too; only the column
names were mapped (`page` → `path`, `operating_system` → `os`, `link_url` →
`props`, …). Collected rows have `aggregate = ''`. This keeps every number as
Plausible reported it, without inventing which browser came with which source.

The dashboard calculates everything from this table at query time. Nothing
else is written, and nothing runs in the background.

### Counting rules

These are the same as Plausible's:

- A **visitor** is a hash of a daily salt, the site, the IP address and the
  User-Agent. The IP address is never stored, and once a salt is deleted a
  hash can't be linked to anyone. Visitors are unique per day.
- A **visit** ends after 30 minutes of inactivity, and continues across
  midnight. It takes its source, browser, location, etc. from its first
  pageview.
- A **bounce** is a visit with one pageview and no custom events; the **visit
  duration** is the time between its first and last event.
- **Pages** and **events** count unique visitors, the other breakdowns count
  visits.

With a path filter, only matching events are considered. Migrated data then
only contributes to the totals and the page list: Plausible doesn't export
other dimensions by page.


Tracking
--------

    <script data-site="example.com"
            async src="//stats.example.com/count.js"></script>

`count.js` sends data to `count` in the same directory it was loaded from;
override this with `data-endpoint`, such as `data-endpoint="//foobar.com/events"`.
It sends a `POST` with `navigator.sendBeacon()`, or `fetch()` if that fails, and
the response is always an empty `204`.

The script counts one pageview when the page first becomes visible and another
when the browser restores it from the back/forward cache. It sends the
hostname, path and query string, the referrer, and an automation flag. The UTM parameters are read from the query string, which
isn't stored.

Once the script has loaded, use `window.goatcounter.count()` to count another
pageview, for example in a single-page app after changing the URL. Count a
custom event with `window.goatcounter.count({event: 'Signup', props: {plan: 'pro'}})`;
it's recorded for the current page. The other options are `path`, `referrer`,
`no_session`, and `site`.

Clicks on links to other sites are counted as `Outbound Link: Click` events
with a `url` property, as with Plausible's outbound link tracking. Set
`window.goatcounter = {no_outbound: true}` before loading the script to
disable this.

To disable the automatic pageview, set `no_onload: true` in the same object.
Local addresses and frames are skipped by default; set `allow_local: true` or
`allow_frame: true` to enable them.


Running
-------

    % export APP_KEY=base64:… APP_URL=https://stats.example.com \
      DATABASE_URL=libsql://db.example.com?authToken=TOKEN \
      GOATCOUNTER_SITES=example.com,foobar.net \
      TZ=Europe/Berlin
    % ./goatcounter migrate --force
    % ./goatcounter serve

Settings are environment variables, or a `.env` file in the working directory;
`.env.example` lists them.

- `DATABASE_URL` is a remote libSQL URL (`libsql://`, `http://`, or `https://`,
  with the token as `?authToken=`), or a local SQLite file as
  `sqlite:storage/goatcounter.db`.
- `GOATCOUNTER_SITES` lists the sites that are accepted and shown; the name is
  stored with every row.
- `TZ` is the dashboard timezone, for everyone (default UTC).
- `APP_URL` is the address the dashboard is opened on: in production, requests
  for another host are refused with a 400.
- `APP_KEY` encrypts the session cookie; generate one with
  `goatcounter key:generate --show`.
- `SERVER_HOST` and `SERVER_PORT` are the address to listen on, `LOG_LEVEL`
  is `debug` for HTTP requests and SQL queries.

Run `goatcounter migrate --force` after an upgrade, before starting the new
version; `goatcounter list` shows all commands. The binary serves the files in
`public/` from its working directory (or `APP_BASE_PATH`), so start it next to
them.

GoatCounter serves plain HTTP; TLS is terminated by the CDN in front.

### CDN headers

GoatCounter is made to run behind bunny.net's CDN, and trusts the headers it
sets for the visitor's IP (`X-Real-IP`) and country (`CDN-RequestCountryCode`).
As anyone can send these headers, all traffic must go through the CDN. They're
defined in `enrich/cdn.go`; that's the place to change for another CDN.

### Multiple containers and regions

Containers are stateless, so any number can run in any region, as long as they
all use the same libSQL database. Every pageview is a single `INSERT`; the
visit is resolved in the same statement from the visitor's most recent
pageview, so no transaction, queue, or sticky session is needed, and an idle
container makes no database requests. Each container reads the daily salt
once a day.

`/count` is limited to 4 requests per second per IP and User-Agent, per
container.

`/up` is the health check. On SIGTERM a container finishes requests within 20
seconds (`SERVER_SHUTDOWN_TIMEOUT`). The Docker image has a `HEALTHCHECK`
that requests `/up` with `wget`.

### Dashboard authentication

Choose a mode with `GOATCOUNTER_AUTH`:

- `public` (the default): anyone who can reach the server can view it.
- `basic`: set `GOATCOUNTER_BASIC_AUTH=alice:password,bob:password`.
- `oidc`: register a confidential web client, then set:

      GOATCOUNTER_OIDC_ISSUER=https://id.example.com
      GOATCOUNTER_OIDC_CLIENT_ID=goatcounter
      GOATCOUNTER_OIDC_CLIENT_SECRET=provider-client-secret

  Register `APP_URL/auth/callback` as the redirect URL. Only the `openid`
  scope is requested. The login is kept in Laravel's encrypted session cookie,
  so it works on every container; changing `APP_KEY` logs everyone out.

### Locations

The country comes from bunny.net's `CDN-RequestCountryCode` header, which it
sends on every request through a pull zone; the "Vary" country options are
about caching and aren't needed. Without the header, locations aren't
recorded. Only the country is recorded; the Plausible import dropped regions
and cities too.

### Bot and referrer spam lists

Bots are recognized by their User-Agent and by coming from a hosting
provider's network; referrer spam from Matomo's list. All lists are built in,
and the ones with an upstream – Matomo, and the networks of AWS, Google Cloud,
Oracle, DigitalOcean, and Linode – are downloaded once a day. A failed download
keeps the lists in use and is retried later. `enrich` has all lookups, a file for each.

### Docker

    % docker build -t goatcounter .
    % docker run --rm --env-file prod.env goatcounter migrate --force
    % docker run -p 8080:8080 --env-file prod.env goatcounter

where `prod.env` sets `APP_KEY`, `APP_URL`, `DATABASE_URL`, and
`GOATCOUNTER_SITES`. `compose.yaml` runs the migrations and the app with a
local libSQL server, for testing. Add `-f compose.sample.yaml` for a sample setup with 30
days of generated traffic.


Schema changes
--------------
Schema changes are migrations in `database/migrations`, which
`goatcounter migrate` runs. The first one creates the tables only if they
don't exist, so a database from before migrations keeps its data.


Building from source
--------------------
You need Go 1.27 or newer and Node.js 22.12 or newer. Everything is pure Go,
including SQLite ([modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)),
so no C compiler is needed and `CGO_ENABLED=0` builds a static binary.

    % npm ci && npm run build
    % go build -o goatcounter .

While developing, run `go run . serve` beside `npm run dev:vite`, which
serves the scripts and styles with hot reloading; `go run . migrate:fresh
--seed` starts over with 30 days of generated traffic for the first site (the
`sample_traffic` seeder).

Code layout, as in a Laravel for Go application:

    main.go, bootstrap/  The application: routes, middleware, seeders, ticks.
    routes/              The dashboard's routes, and the collector's (/count
                         and /count.js), which have no session.
    handlers/            A package for each route's handlers.
    analytics/           Pageviews and sites: collecting and querying them, for
                         date ranges in the dashboard's timezone.
    dashboard/           Loading the dashboard's widgets, its period and
                         grouping, and the functions its views use.
      widgets/           The dashboard's widgets.
    dashauth/            Public, Basic, and OIDC authentication.
    collector/, sites/,  Middleware: the collector's rate limit, selecting the
    security/            site, and the security headers.
    services/            The settings read from the environment.
    enrich/              Lookups for a pageview: bots, browser, country, etc.
    database/migrations  The schema.
    database/seeders     sample_traffic, generated traffic for development.
    support/libsql       The database driver for remote libSQL servers.
    resources/           Views, JavaScript, and CSS; Vite builds into
                         public/build/.
    tests/               The test application, and feature tests.

Tests are run with `go test ./...` and `npm test`.
