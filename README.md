# Engineering Portfolio

A server-rendered engineering portfolio for a backend engineer. The final site will present independent products, backend projects, open-source work, architecture and data-flow diagrams, engineering decisions, and testing evidence.

**Current status: application foundation (PR1).** This repository provides the HTTP server, rendering pipeline, static asset management, health endpoints, and build tooling. The homepage is a deliberate placeholder; the visual design system, typography, content, project pages, and diagrams are later stages.

## Technology stack

| Technology | Version | Responsibility |
| --- | --- | --- |
| Go | 1.27.3 (`go.mod`) | Application, HTTP server, structured logging |
| [Chi](https://github.com/go-chi/chi) | v5.5.0 | Routing and middleware primitives |
| [Templ](https://templ.guide/) | v0.3.1118 | Type-safe server-side HTML generation |
| [HTMX](https://htmx.org/) | 2.0.11 (vendored) | Server-driven interactions, delivered locally |
| [Tailwind CSS](https://tailwindcss.com/) | 4.3.5 (`@tailwindcss/cli` 4.3.5) | Styling, compiled locally |
| Mermaid | Not yet installed | Planned for architecture and data-flow diagrams |

No frontend framework (React, Vue, Next.js, Alpine.js), database, authentication system, or CDN is used. Tailwind is compiled locally and HTMX is served from the application itself.

## Prerequisites

- Go **1.27.3** (matching `go.mod`). Templ is provided through the module's `tool` directive; a global `templ` installation is not required.
- Node.js **20+** and npm, used only for the Tailwind build and vendoring HTMX.
- GNU Make (or a compatible `make`).

## Quick start

```sh
make setup   # npm ci, generate Templ, compile CSS, vendor HTMX
make dev     # generate assets and run on http://localhost:8080
```

Verify the running application:

```sh
curl -i http://localhost:8080/health
curl -i http://localhost:8080/ready
curl -i http://localhost:8080/
```

`make dev` does not install a file watcher. To recompile while editing:

```sh
make css-watch                    # Tailwind watch mode in one terminal
go tool templ generate --watch    # regenerate Go from .templ in another
```

Then rerun `make dev` or restart the process when Go files change.

## Environment variables

All configuration is read once at startup by `internal/config`. Invalid values stop the process with an error rather than falling back silently.

| Variable | Default | Accepted values | Purpose |
| --- | --- | --- | --- |
| `HOST` | `0.0.0.0` | Any host/IP | Interface the HTTP listener binds to |
| `PORT` | `8080` | Integer 1–65535 | HTTP port |
| `APP_ENV` | `development` | `development`, `production` | Controls log format (`text`/`json`) and production-only HSTS |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` | Minimum structured log level |

Example: `PORT=9090 APP_ENV=production LOG_LEVEL=warn ./bin/web`

## Repository structure

```text
.
├── cmd/
│   └── web/
│       └── main.go                 # Entry point, signal handling, logger setup
├── internal/
│   ├── config/                     # Environment loading and validation
│   ├── handlers/                   # Thin HTTP handlers
│   ├── htmx/                       # HTMX header names and request detection
│   ├── middleware/                 # Request ID echo, request logging, recovery, security headers
│   ├── render/                     # Full-page vs. fragment rendering convention
│   └── server/                     # Router wiring, static handler, graceful shutdown
├── web/
│   ├── assets.go                   # Embedded static files and versioned asset URLs
│   ├── static/
│   │   ├── css/app.css             # Compiled, minified Tailwind (generated, committed)
│   │   ├── images/.gitkeep         # Future images
│   │   └── js/
│   │       ├── htmx.min.js         # Vendored htmx 2.0.11 (generated, committed)
│   │       └── htmx.LICENSE.txt    # htmx license
│   └── templates/
│       ├── components/             # Reusable Templ components (header, footer)
│       ├── layouts/                # Document shell (base.templ) and htmx config
│       └── pages/                  # Page content components (home, error)
├── assets/
│   └── css/app.css                 # Tailwind source (not served directly)
├── scripts/
│   └── vendor-htmx.mjs             # Copies pinned htmx from node_modules
├── go.mod / go.sum                 # Go dependencies; templ pinned as a Go tool
├── package.json / package-lock.json
├── Makefile
├── .gitignore
└── README.md
```

`*_templ.go` files are generated next to their `.templ` sources and committed.

## Make commands

| Command | What it does |
| --- | --- |
| `make setup` | `npm ci`, generate Templ, compile CSS, vendor HTMX |
| `make dev` | Generate Templ, compile CSS, and run `go run ./cmd/web` |
| `make build` | Generate assets and build the self-contained binary at `bin/web` |
| `make test` | Generate assets and run `go test ./...` |
| `make generate` | Run `go tool templ generate` |
| `make css` | Compile and minify `assets/css/app.css` into `web/static/css/app.css` |
| `make css-watch` | Run Tailwind in watch mode |
| `make vendor-js` | Copy the pinned htmx distribution into `web/static/js` |
| `make fmt` | Format Go files and `.templ` files |
| `make vet` | Run `go vet ./...` |
| `make check` | Check generated Templ/CSS and vendored htmx freshness without modifying files, verify `gofmt`, run `go vet`, and run tests |
| `make clean` | Remove `bin/` build outputs |

Every target runs with `sh` and fails on the first command error. `make clean` only removes `bin/`: generated Go and compiled CSS are committed source-of-truth artifacts, so removing them would break a fresh checkout.

### Generated files in Git

- `web/templates/**/*_templ.go` are committed so `go build`, `go test`, and `go vet` work immediately after cloning without running Templ.
- `web/static/css/app.css` is committed so the embedded asset is present for a plain `go build`.
- `web/static/js/htmx.min.js` and its license are committed so the deployed binary has no runtime download or Node dependency.
- `bin/` and `node_modules/` are ignored.

Regenerate after changing sources with `make generate` and `make css`. `make check` runs `templ generate -check`, compiles CSS to a temporary file for comparison, and verifies the vendored htmx files against the pinned package. It fails without rewriting tracked files when generated Templ/CSS output or vendored htmx is stale, including when a new `.templ` file has no generated Go file yet.

## Templ workflow

- `.templ` files under `web/templates/` are the source of truth. Never hand-edit `*_templ.go`.
- Templ is pinned in `go.mod` as a Go tool:

  ```go
  tool github.com/a-h/templ/cmd/templ
  ```

  Commands invoke it with `go tool templ ...`, so the version is reproducible from `go.mod`/`go.sum` and no separate install step is needed.
- `web/templates/layouts/base.templ` is the single document shell (`Base`). It takes the page title, description, content component, and an `assetURL` function so CSS and HTMX links are versioned consistently.
- `web/templates/pages/` contains page content components. `web/templates/components/` contains reusable fragments shared by pages.
- `make generate` regenerates Go code. Generated files are deterministic; running it twice leaves the working tree unchanged.

## HTMX and rendering conventions

### Request detection

All detection lives in `internal/htmx`:

- A request carrying `HX-Request: true` is treated as an HTMX request and receives an HTML **fragment**.
- A request carrying both `HX-Request: true` and `HX-History-Restore-Request: true` is a history restore, so it receives a **complete page** instead.
- `internal/render` sets `Vary: HX-Request, HX-History-Restore-Request` on every rendered response so caches do not mix fragments and full pages.

Handlers do not branch on these headers themselves.

### Handler rendering API

`internal/render` provides one presentation path for both full pages and fragments:

```go
type Page struct {
    Title       string
    Description string
    Content     templ.Component
}

renderer.Page(w, r, page)                    // HTTP 200
renderer.Status(w, r, status, page)          // explicit status code
renderer.Error(w, r, status, title, message) // standard error component
```

A handler renders a page exactly once:

```go
func (h *Handlers) Home(w http.ResponseWriter, r *http.Request) {
    h.renderer.Page(w, r, render.Page{
        Title:       "Engineering Portfolio",
        Description: "A backend engineering portfolio.",
        Content:     pages.HomePage(),
    })
}
```

- For a normal request, the renderer wraps `Content` in `layouts.Base(...)` and returns the complete document.
- For an HTMX request, it writes only `Content` as the fragment. The same Templ component serves both contexts, so markup and business decisions are never duplicated.
- Responses are rendered into a buffer before headers are written. A template failure returns a clean, uncacheable 500 and is logged instead of emitting a half-written page; htmx requests keep their retarget/swap error headers on that fallback too.

### Status codes and error handling

| Situation | Status | Response |
| --- | --- | --- |
| Page or fragment rendered successfully | `200 OK` | Complete page, or fragment for HTMX |
| Validation or form error | `422 Unprocessable Entity` | Error/form fragment for HTMX, complete page otherwise |
| Not found | `404 Not Found` | Standard error component |
| Method not allowed | `405 Method Not Allowed` | Standard error component |
| Unexpected server error | `500 Internal Server Error` | Standard error component (plain-text fallback if rendering itself fails); details are logged, not exposed |

Error responses (status ≥ 400) are sent with `Cache-Control: no-store`. For HTMX error responses, the renderer sets `HX-Reswap: innerHTML` and, when `HX-Target` is a safe element id, `HX-Retarget: #<id>` so the error replaces the content of the element that made the request. Unsafe target ids are ignored.

The base layout configures HTMX with `<meta name="htmx-config">`:

- `includeIndicatorStyles: false` — indicator styles come from the compiled Tailwind stylesheet instead of an injected `<style>` tag, so the strict CSP does not need `unsafe-inline`.
- `allowEval: false` — disables HTMX features that rely on `eval` (such as `hx-vars` and expression-based triggers/filters). Revisit this setting and the CSP together if a future feature needs them.
- `responseHandling` — swaps `2xx`, `422`, and other `4xx`/`5xx` responses so error fragments are visible; `204` and unknown responses are not swapped.

### Progressive enhancement

HTMX is an enhancement, not a requirement:

- Every URL that a future `hx-get`/`hx-post` calls should also work as a normal request that returns a complete page.
- Forms and links must remain usable without JavaScript by submitting to normal routes and following redirects or full-page error responses.
- Handlers decide outcomes and pass content to the renderer; they must not return `200` for failed validation just to make HTMX swap.

No interactive portfolio features are implemented in this stage. The conventions above are exercised by the placeholder homepage, the error handlers, and the renderer tests.

## Tailwind CSS

- Tailwind **4.3.5** is installed through npm with `@tailwindcss/cli` pinned to the same version in `package.json`; versions are locked in `package-lock.json`.
- Source: `assets/css/app.css`.
- Output: `web/static/css/app.css` (minified, committed).
- Source scanning is explicit. The source uses `@import "tailwindcss" source(none);` followed by `@source` globs for `web/templates/**/*.templ`, generated Go templates, `internal/**/*.go`, and `cmd/**/*.go`. This avoids relying on automatic detection or the current working directory.
- `npm run css` / `make css` compiles; `npm run css:watch` / `make css-watch` watches.
- The compiled CSS is embedded in the Go binary and served from `/static/css/app.css`; there is no Tailwind CDN.
- No web fonts are downloaded and no final typography or visual system is defined here. The placeholder page uses Tailwind's default system font stack and a few neutral utilities only.

## HTMX asset management

- `htmx.org` is pinned exactly to **2.0.11** in `package.json` (`devDependencies`) and in `package-lock.json`.
- The browser file is vendored at `web/static/js/htmx.min.js`, with its BSD license at `web/static/js/htmx.LICENSE.txt`.
- `npm run vendor:htmx` / `make vendor-js` (`scripts/vendor-htmx.mjs`) verifies the installed package version matches the pin, then copies the distribution. `node ./scripts/vendor-htmx.mjs --check` compares the vendored files without writing; `make check` runs it so stale `htmx.min.js` or `htmx.LICENSE.txt` fails locally and in CI. The result is committed.
- The base layout loads `/static/js/htmx.min.js` from the application origin with `defer`. No CDN or external network request is used.
- `make setup` and `make vendor-js` require `node_modules`; update procedure:

  ```sh
  npm install --save-dev --save-exact htmx.org@<version>
  npm run vendor:htmx
  make test
  ```

  Then review the diff to `package.json`, `package-lock.json`, `web/static/js/htmx.min.js`, and the license file.

## Static assets and deployment

Static files live under `web/static/`. `web/assets.go` embeds the tree with `//go:embed static`; the compiled binary does not depend on the working directory or a separate static file deployment.

- `web.Assets.URL("/static/...")` hashes each embedded file at startup (12 hex characters of SHA-256) and returns `/static/...?v=<hash>`. The base layout uses this for CSS and HTMX.
- `internal/server/static.go` serves `/static/*` from the embedded filesystem:
  - URLs whose `?v=` matches the embedded content hash receive `Cache-Control: public, max-age=31536000, immutable`;
  - missing or incorrect versions receive `Cache-Control: public, max-age=3600`;
  - directory requests, including `/static/` and `/static/css`, return `404` without redirects or listings;
  - `http.FileServer` determines MIME types from file extensions;
  - only `GET` and `HEAD` are allowed.
- Because asset URLs change when file contents change, browsers can cache versioned assets for a year without serving stale CSS or JS after a deploy.

Build and run:

```sh
make build
PORT=8080 APP_ENV=production ./bin/web
```

The process serves plain HTTP. In production, terminate TLS at a reverse proxy in front of it, set `APP_ENV=production` to enable HSTS and JSON logs, and configure proxy timeouts consistently with the server's read/write/idle timeouts. The HSTS header is `max-age=31536000; includeSubDomains`, so only enable production mode when this host **and every subdomain** are served over HTTPS; if some subdomains are HTTP-only, adjust the HSTS policy before enabling it. Browsers ignore HSTS on plain-HTTP responses, so TLS must terminate at the proxy. The application logs the direct peer address (`RemoteAddr`) and intentionally does not trust `X-Forwarded-For` without an explicitly configured proxy policy.

### HTTP server and lifecycle

- Built on `net/http` and Chi. Centralized composition lives in `internal/server`.
- Middleware order: request ID (fresh Chi generator value, ignoring client-supplied `X-Request-Id`, echoed in the response) → structured request logging → panic recovery → security headers. Recovered panics use the standard 500 page renderer.
- Security headers: strict `Content-Security-Policy` (same-origin scripts/styles/images/connections, no inline or eval), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`, and in production only `Strict-Transport-Security: max-age=31536000; includeSubDomains` (requires all subdomains to be HTTPS-ready).
- Timeouts: read header 5s, read 15s, write 30s, idle 60s, max header size 1 MiB, shutdown grace period 10s.
- Shutdown: the first `SIGINT`/`SIGTERM` cancels the root context; the server stops accepting connections and gives in-flight requests up to 10s to finish. A second `SIGINT`/`SIGTERM` during that window forces immediate termination.
- Request logs contain request ID, method, path (without query string), status, response bytes, duration, and peer address. 4xx responses log at `warn`, 5xx at `error`; an aborted request (`http.ErrAbortHandler`) is not reported as 200.
- `/health` returns `200 {"status":"ok"}`; `/ready` returns `200 {"status":"ready"}`. Both are `Cache-Control: no-store`. There are no databases or external dependencies, so no synthetic readiness checks are performed.

## Dependency notes

- **Chi v5.5.0** supplies routing, request IDs, and the response writer wrapper. Security headers, panic recovery, and slog-based logging are implemented locally because the built-in equivalents do not integrate with `log/slog` or the application's header policy.
- **Templ v0.3.1118** is required at build time (pinned as a Go tool) and at runtime (generated code imports its runtime).
- **Tailwind CSS 4.3.5 / @tailwindcss/cli 4.3.5** use CSS-first configuration and explicit `@source` scanning; no `tailwind.config.js` is needed.
- **htmx.org 2.0.11** is pinned in npm and vendored into the repository; the Go binary never depends on Node at runtime.
- The module path `github.com/tobechi-dev/about_me.git` is preserved from the existing repository, including its `.git` suffix. Builds and tests work with it; renaming the module later would require updating all internal imports.

## Verification and testing

```sh
make check    # stale Templ/CSS/htmx check, gofmt check, go vet, go test (no tracked-file rewrites)
make test     # go test ./...
make build    # produces bin/web
```

The Go tests cover:

- configuration defaults, overrides, and invalid values (`internal/config`);
- HTMX request and history-restore detection (`internal/htmx`);
- request ID regeneration, structured logging fields, panic recovery/fallback handling, and security headers (`internal/middleware`);
- complete-page, fragment, history-restore, error, no-store, retargeting, and render-failure fallback behavior (`internal/render`);
- JSON health/readiness responses and standard 500 page/fragment rendering (`internal/handlers`);
- route wiring, exact-version static caching, directory 404s, asset linking, local delivery of CSS/JS, 404/405 handling, production HSTS, and server shutdown on context cancellation (`internal/server`);
- embedded static files and versioned asset URLs (`web`).

Manual smoke checks:

```sh
curl -i http://localhost:8080/health
curl -i http://localhost:8080/ready
curl -i http://localhost:8080/
curl -i -H 'HX-Request: true' http://localhost:8080/
curl -i http://localhost:8080/static/css/app.css
curl -i http://localhost:8080/static/js/htmx.min.js
curl -i http://localhost:8080/does-not-exist
```

Send `SIGTERM` to a running binary to confirm it logs shutdown and exits with status 0.

## Known limitations and next stages

- The homepage is placeholder content. Design system, typography, colour, portfolio content, project listing/case studies, filtering, diagrams (Mermaid), architecture notes, About, contact, and SEO are out of scope for this stage.
- No browser/end-to-end test suite yet; verification uses Go HTTP tests plus manual `curl` and signal checks.
- The dev workflow has no integrated file watcher; use `make css-watch` and `go tool templ generate --watch` alongside `make dev`.
- `allowEval: false` intentionally rules out eval-dependent HTMX features; revisit CSP and htmx config together if one is needed later.
- TLS termination, proxy header trust, and any CDN/caching policy belong to deployment infrastructure and are not implemented in the process.
- A favicon and production social metadata are not yet included.
