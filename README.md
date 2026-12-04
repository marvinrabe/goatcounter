GoatCounter
===========
A heavily trimmed-down fork of [GoatCounter][www] for our own sites. It has
the `count.js` tracking script, the `/count` endpoint, and the dashboard, and
nothing else. It's built on [Laravel for Go][laravel].

[www]: https://www.goatcounter.com
[laravel]: https://laravel.com/blog/introducing-laravel-for-go


Tracking
--------

    <script data-site="example.com"
            async src="//stats.example.com/count.js"></script>

This counts a pageview on load, and clicks on links to other sites as
`Outbound Link: Click` events. To count more yourself:

    window.goatcounter.count()                                          // a pageview, e.g. in an SPA
    window.goatcounter.count({event: 'Signup', props: {plan: 'pro'}})   // a custom event

Set options in `window.goatcounter = {…}` before the script loads:

| Option         | Effect                                    |
| -------------- | ----------------------------------------- |
| `no_onload`    | Don't count a pageview on load.           |
| `no_outbound`  | Don't count clicks on outbound links.     |
| `allow_local`  | Count on local addresses such as localhost. |
| `allow_frame`  | Count when loaded in a frame.             |

The script sends to `count` next to where it was loaded from; change that with
`data-endpoint` on the script tag.


Running
-------

    % docker build -t goatcounter .
    % docker run --rm --env-file prod.env goatcounter migrate --force
    % docker run -p 8080:8080 --env-file prod.env goatcounter

Run `migrate --force` after every upgrade, before starting the new version.

Settings are environment variables, or a `.env` file; `.env.example` lists
them all.

| Variable            | Value                                                    |
| ------------------- | -------------------------------------------------------- |
| `APP_KEY`           | Encrypts the session cookie: `goatcounter key:generate --show`. |
| `APP_URL`           | The dashboard's address. Other hosts get a 400 in production. |
| `DATABASE_URL`      | `libsql://host?authToken=TOKEN`, or `sqlite:storage/goatcounter.db`. |
| `GOATCOUNTER_SITES` | The sites that are accepted and shown, comma-separated.  |
| `TZ`                | The dashboard's timezone, for everyone (default UTC).    |
| `GOATCOUNTER_OIDC_*` | The dashboard login, see below.                         |

Things to know:

- **All traffic must go through bunny.net's CDN.** It terminates TLS, and the
  visitor's IP and country are read from its `X-Real-IP` and
  `CDN-RequestCountryCode` headers, which anyone could send otherwise. For
  another CDN, change `visitor/request.go`.
- Containers are stateless: run any number, in any region, on the same libSQL
  database.
- `/up` is the health check.
- `/count` is limited to 4 requests per second per visitor, per container.
- The server needs outgoing HTTPS for the bot lists.

### Dashboard login

The dashboard signs in with an OpenID Connect provider; the collector is
public. Register a confidential web client with `APP_URL/auth/callback` as the
redirect URL, then set all five:

    GOATCOUNTER_OIDC_AUTHORIZE_URL=https://id.example.com/authorize
    GOATCOUNTER_OIDC_TOKEN_URL=https://id.example.com/token
    GOATCOUNTER_OIDC_USERINFO_URL=https://id.example.com/userinfo
    GOATCOUNTER_OIDC_CLIENT_ID=goatcounter
    GOATCOUNTER_OIDC_CLIENT_SECRET=provider-client-secret

The endpoints are in the provider's `/.well-known/openid-configuration`.
Everyone the provider signs in can see the dashboard, so restrict who may use
the client there. A login lasts as long as the provider's access token, at
most a day; `/auth/logout` ends it.


What is counted
---------------
- A **visitor** is a hash of a daily salt, the site, the IP address and the
  User-Agent, so visitors are unique per day. The IP address is never stored.
- A **visit** ends after 30 minutes of inactivity. It takes its source,
  browser, country, etc. from its first pageview.
- A **bounce** is a visit with one pageview and no custom events.
- **Pages** and **events** count unique visitors, the other breakdowns count
  visits.

Bots, traffic from cloud providers, and referrer spam aren't counted. The
lists for these are downloaded on start and refreshed hourly, from
[crawler-user-agents][crawlers], [ipverse][networks], and [Matomo][spam]; see
`blocklist/`.

Everything is in one table, `events`, and the dashboard calculates from it at
query time.

[crawlers]: https://github.com/monperrus/crawler-user-agents
[networks]: https://github.com/ipverse/asn-ip
[spam]: https://github.com/matomo-org/referrer-spam-list


Development
-----------
You need Go 1.27 and Node.js 22.12, or newer.

    % cp .env.example .env
    % docker compose up -d oidc         # A mock login that accepts any username.
    % go run . migrate:fresh --seed     # 30 days of generated traffic.
    % laravel dev                       # The server and Vite, reloading on changes.

Without the [Laravel CLI](https://laravel.com/go/docs/installation), run
`go run . serve` and `npm run dev:vite` beside each other.

Build with `npm ci && npm run build` and `go build -o goatcounter .`, and test
with `go test ./...` and `npm test`.

`docker compose up` runs the whole thing with a local libSQL server instead;
add `-f compose.sample.yaml` for generated traffic.

Schema changes are migrations in `database/migrations`.


Licence
-------
GNU Affero General Public License, version 3; see [LICENSE](LICENSE). This
started as a fork of GoatCounter by Martin Tournoij, which is under the EUPL
1.2; that lists the AGPL v3 as a compatible licence.
