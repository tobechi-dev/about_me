# Engineering Portfolio

A server-rendered engineering portfolio for a backend engineer. The homepage presents selected independent projects and open-source contributions, an engineering approach, technologies, a short introduction, and contact details. Dedicated case studies, architecture/data-flow diagrams, and deeper project write-ups are future stages.

**Current status: portfolio homepage (PR3).** The HTTP server, rendering pipeline, static asset management, health endpoints, and build tooling are complete. The visual layer provides self-hosted typography, semantic colour and spacing tokens, foundational Templ components, and a development-only reference page at `/__design-system`. The homepage now renders the portfolio content; dedicated case studies, diagrams, and later-stage features are not implemented yet.

## Technology stack

| Technology | Version | Responsibility |
| --- | --- | --- |
| Go | 1.27.3 (`go.mod`) | Application, HTTP server, structured logging |
| [Chi](https://github.com/go-chi/chi) | v5.5.0 | Routing and middleware primitives |
| [Templ](https://templ.guide/) | v0.3.1118 | Type-safe server-side HTML generation |
| [HTMX](https://htmx.org/) | 2.0.11 (vendored) | Server-driven interactions, delivered locally |
| [Tailwind CSS](https://tailwindcss.com/) | 4.3.5 (`@tailwindcss/cli` 4.3.5) | Styling, compiled locally |
| [Fraunces, Manrope, IBM Plex Mono](https://fontsource.org/) | Fontsource 5.3.2 | Self-hosted WOFF2 fonts (OFL-1.1) |
| Mermaid | Not yet installed | Planned for architecture and data-flow diagrams |

No frontend framework (React, Vue, Next.js, Alpine.js), database, authentication system, or CDN is used. Tailwind is compiled locally, and HTMX plus the small responsive-header script are served from the application itself.

## Prerequisites

- Go **1.27.3** (matching `go.mod`). Templ is provided through the module's `tool` directive; a global `templ` installation is not required.
- Node.js **20+** and npm, used only for the Tailwind build and vendoring fonts and HTMX.
- GNU Make (or a compatible `make`).

## Quick start

```sh
make setup   # npm ci, generate Templ, compile CSS, vendor fonts and HTMX
make dev     # generate assets and run on http://localhost:8080
```

In development, the design system reference is available at `http://localhost:8080/__design-system`. It is not registered when `APP_ENV=production`; that URL then returns the standard 404 page.

Verify the running application:

```sh
curl -i http://localhost:8080/health
curl -i http://localhost:8080/ready
curl -i http://localhost:8080/
curl -i http://localhost:8080/__design-system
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
| `APP_ENV` | `development` | `development`, `production` | Controls log format (`text`/`json`), production-only HSTS, and the design system preview route |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` | Minimum structured log level |

Example: `PORT=9090 APP_ENV=production LOG_LEVEL=warn ./bin/web`

## Repository structure

```text
.
├── cmd/
│   └── server/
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
│   │   ├── fonts/                  # Self-hosted WOFF2 subsets and OFL licences
│   │   ├── images/og-image.png     # Open Graph / Twitter share image (original PNG)
│   │   └── js/
│   │       ├── htmx.min.js         # Vendored htmx 2.0.11 (generated, committed)
│   │       ├── htmx.LICENSE.txt    # htmx license
│   │       └── nav.js              # Responsive header menu state (self-hosted)
│   └── templates/
│       ├── components/             # Header, footer, and foundational UI components
│       ├── layouts/                # Document shell (base.templ) and htmx config
│       └── pages/                  # Home (home.templ, home_content.go), error, preview
├── assets/
│   └── css/app.css                 # Tailwind source and design tokens (not served directly)
├── scripts/
│   ├── vendor-fonts.mjs            # Copies pinned font subsets and licences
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
| `make setup` | `npm ci`, generate Templ, compile CSS, vendor fonts and HTMX |
| `make dev` | Generate Templ, compile CSS, and run `go run ./cmd/server` |
| `make build` | Generate assets and build the self-contained binary at `bin/web` |
| `make test` | Generate assets and run `go test ./...` |
| `make generate` | Run `go tool templ generate` |
| `make css` | Compile and minify `assets/css/app.css` into `web/static/css/app.css` |
| `make css-watch` | Run Tailwind in watch mode |
| `make vendor-fonts` | Copy the pinned font subsets and licences into `web/static/fonts` |
| `make vendor-js` | Copy the pinned htmx distribution into `web/static/js` |
| `make fmt` | Format Go files and `.templ` files |
| `make vet` | Run `go vet ./...` |
| `make check` | Check generated Templ/CSS and vendored font/htmx freshness without modifying files, verify `gofmt`, run `go vet`, and run tests |
| `make clean` | Remove `bin/` build outputs |

Every target runs with `sh` and fails on the first command error. `make clean` only removes `bin/`: generated Go and compiled CSS are committed source-of-truth artifacts, so removing them would break a fresh checkout.

### Generated files in Git

- `web/templates/**/*_templ.go` are committed so `go build`, `go test`, and `go vet` work immediately after cloning without running Templ.
- `web/static/css/app.css` is committed so the embedded asset is present for a plain `go build`.
- `web/static/fonts/` and `web/static/js/htmx.min.js` are committed with their licences so the deployed binary has no runtime download or Node dependency.
- `bin/` and `node_modules/` are ignored.

Regenerate after changing sources with `make generate` and `make css`. `make check` runs `templ generate -check`, compiles CSS to a temporary file for comparison, and verifies the vendored font and htmx files against the pinned packages. It fails without rewriting tracked files when generated Templ/CSS output or vendored assets are stale, including when a new `.templ` file has no generated Go file yet.

## Templ workflow

- `.templ` files under `web/templates/` are the source of truth. Never hand-edit `*_templ.go`.
- Templ is pinned in `go.mod` as a Go tool:

  ```go
  tool github.com/a-h/templ/cmd/templ
  ```

  Commands invoke it with `go tool templ ...`, so the version is reproducible from `go.mod`/`go.sum` and no separate install step is needed.
- `web/templates/layouts/base.templ` is the single document shell (`Base`). It takes the page title, description, optional canonical path, content component, and an `assetURL` function so CSS, HTMX, navigation script, and share-image URLs are versioned consistently. The title and description feed the document `<title>`, meta description, and matching Open Graph and Twitter Card tags. When a canonical path is supplied, the shell also emits `<link rel="canonical">` and `og:url`. The canonical origin is `https://etobechi.vercel.app` (`web/templates/layouts/layout.go`); social image URLs are absolute so crawlers can fetch them. The shell also preloads the two variable fonts used above the fold.
- `web/templates/pages/` contains page content components. `web/templates/components/` contains reusable fragments shared by pages; `ui.templ` and `ui.go` hold the foundational design-system components. Homepage project, contribution, principle, and technology data live in `web/templates/pages/home_content.go`; `home.templ` owns their presentation.
- `make generate` regenerates Go code. Generated files are deterministic; running it twice leaves the working tree unchanged.

## Homepage

`web/templates/pages/home.templ` composes the homepage and `web/templates/pages/home_content.go` holds its list and project content. The page is server-rendered and works without JavaScript. Header navigation and hero calls to action use ordinary HTML anchor links.

### Page structure

| Order | Section | Anchor | Content |
| --- | --- | --- | --- |
| 1 | Hero | `#hero-title` | Backend Engineer positioning, supporting copy, and calls to action to `#work` and `#contact` |
| 2 | Selected work | `#work` | Two independent projects (PaidInk, PlugHub) and two open-source contributions (Yantra, Soter) |
| 3 | Engineering approach | `#approach` | Five numbered practices on an intentional dark surface, with a note that earlier projects were not all delivered in this sequence |
| 4 | Technologies | `#technologies` | Languages, backend, data and infrastructure, and engineering practices |
| 5 | About | `#about` | Short professional introduction |
| 6 | Contact | `#contact` | Invitation for opportunities, collaboration, and relevant project outreach with the verified GitHub profile link |

The shared header contains the typographic wordmark and primary navigation (`Work`, `Engineering approach`, `About`, `Contact`) using `/#<section>` links so the same links work from future routes. Above the `md` breakpoint (`48rem`), the navigation is an inline horizontal list. Below `md`, the wordmark stays on the left and a 44px disclosure button sits on the right; the same links open in a full-width dropdown panel. Header markup lives in `web/templates/components/header.templ`, and `headerNavLinks` is the single source for the labels and destinations. Header and footer use `container-page`, matching the page's `Container(ContainerWide)` width.

### Responsive header navigation

- The mobile toggle is a native `<button type="button">` with `aria-expanded`, `aria-controls="site-menu"`, and a label that changes between `Open menu` and `Close menu`. Its icon is decorative (`aria-hidden`), and its two lines transform into a close cross while `aria-expanded="true"`.
- `web/static/js/nav.js` is a small self-hosted script loaded from `<head>` so it can add `has-js` to `<html>` before first paint. It only toggles state, classes, `inert`, and focus; it does not animate or use inline scripts or styles. Without JavaScript, the toggle and script-enhanced panel stay hidden and the stacked mobile links remain visible in normal flow below the header. The desktop inline nav and mobile panel are mutually exclusive at `md` and above.
- The panel is absolutely positioned below the header so opening and closing never shift page layout. CSS transitions provide a 180–200ms fade and slight downward movement with a staggered link entrance; closing reverses from the current state, so rapid toggle and close/reopen interrupts settle cleanly. Link hover and focus colour/underline transitions are 180ms.
- Selecting a link closes the panel while the anchor navigation proceeds. Escape closes the panel and returns focus to the toggle; clicking outside closes it without forcing focus; the panel is `inert` while closed. There is no focus trap. Resizing to `md` closes an open panel.
- `@media (prefers-reduced-motion: reduce)` removes the header transitions, transforms, and stagger delays, leaving instant show/hide and icon state changes.

### Content conventions

- Keep project, contribution, principle, and technology entries in `home_content.go`; keep markup and layout in `home.templ`.
- Selected work shows at most four projects and always separates independent projects from contributions to existing open-source projects. Do not present a contribution as an independently built product.
- Describe the problem, the engineering scope, and the exact boundary of involvement. Do not invent metrics, adoption, outcomes, production-readiness, or completed-feature claims. State development status where relevant.
- Link only to verified project or pull-request destinations. Use ordinary anchors or the shared `Button` component; do not add placeholder `href="#"` links or links to routes that do not exist.
- Technology groups list only technologies the author has genuinely worked with, grouped by area rather than presented as a logo wall.
- Metadata stays on the existing `render.Page` / `layouts.Base` seam: set `Title`, `Description`, and `Content` in `internal/handlers/handlers.go`. `Base` emits `<title>`, the meta description, and matching `og:title` and `og:description` tags. Future case studies pass their own title and description through the same API. Do not add a canonical URL or social image until a real domain and asset exist.

### Adding a homepage section

1. Put repeated or list-based copy in `home_content.go` and compose it in `home.templ` inside a `<section id="..." aria-labelledby="...">` using `Container`, `SectionHeading`, and existing primitives and tokens.
2. If the section belongs in primary navigation, add the matching `/#<id>` link to the header and keep the section ID assertion in `internal/handlers/handlers_test.go` in sync.
3. Update the table above and the homepage test expectations, then run `make generate`, `make css`, and `make check`.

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
        Title:       "Tobechi | Backend Engineer",
        Description: "Backend engineer building backend systems, APIs, integrations, data workflows, and reusable infrastructure. Selected work, engineering approach, and contact.",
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

The homepage uses ordinary anchor links and makes no HTMX requests; HTMX remains loaded for future enhancements. The conventions above are exercised by full-page and fragment homepage responses, the error handlers, and the renderer tests.

## Tailwind CSS

- Tailwind **4.3.5** is installed through npm with `@tailwindcss/cli` pinned to the same version in `package.json`; versions are locked in `package-lock.json`.
- Source: `assets/css/app.css`.
- Output: `web/static/css/app.css` (minified, committed).
- Source scanning is explicit. The source uses `@import "tailwindcss" source(none);` followed by `@source` globs for `web/templates/**/*.templ`, generated Go templates, `internal/**/*.go`, and `cmd/**/*.go`. This avoids relying on automatic detection or the current working directory.
- `npm run css` / `make css` compiles; `npm run css:watch` / `make css-watch` watches.
- The compiled CSS is embedded in the Go binary and served from `/static/css/app.css`; there is no Tailwind CDN.
- Design tokens are declared in `@theme static`: palette and semantic colours, font families, the responsive type scale, spacing, container widths, radii, and breakpoints. `static` keeps the complete token set in the output even when a token is referenced only from hand-written component CSS or the development preview.
- `@layer base` sets the document typography, selection colour, visible focus outline, and reduced-motion behaviour. `@layer components` holds the small set of structural classes used by Templ components: containers, section spacing, technical labels, links, navigation links, buttons, badges, surfaces, the skip link, and the htmx indicator.
- Fonts are declared with local `@font-face` rules in the same source. No font file is fetched from Google Fonts or another CDN at runtime.

## Design system

The visual direction is editorial minimalism with technical precision: strong typographic hierarchy, controlled whitespace, restrained colour, hairline structure, and a light-first page with intentional dark surfaces. The system avoids decorative gradients, shadows, icon noise, and card-heavy layouts. It is implemented with the existing Tailwind/Templ architecture rather than a second styling framework.

### Fonts and licensing

All three families are self-hosted from `web/static/fonts/` and served from the application origin. Only Latin subsets are vendored.

| Family | Files | Weights | Responsibility |
| --- | --- | --- | --- |
| Fraunces | `fraunces-latin-wght-normal.woff2` (variable) | 100–900 | Display type, page titles, section headings |
| Manrope | `manrope-latin-wght-normal.woff2` (variable) | 200–800 | Body copy, interface labels, buttons |
| IBM Plex Mono | `ibm-plex-mono-latin-400-normal.woff2`, `ibm-plex-mono-latin-500-normal.woff2` | 400, 500 | Technical metadata, build labels, status text |

- Licences: **SIL Open Font License 1.1 (OFL-1.1)** for all three families. The full licence texts are vendored as `web/static/fonts/fraunces.LICENSE.txt`, `manrope.LICENSE.txt`, and `ibm-plex-mono.LICENSE.txt`.
- Fontsource packages are pinned exactly in `package.json` (`@fontsource-variable/fraunces` 5.3.2, `@fontsource-variable/manrope` 5.3.2, `@fontsource/ibm-plex-mono` 5.3.2). `make vendor-fonts` verifies the installed versions and copies the selected files; `make check` runs the same check without writing.
- The base layout preloads the Fraunces and Manrope WOFF2 files with `crossorigin` so they are fetched alongside the stylesheet. `font-display: swap` keeps text visible, and each family has a local serif, sans, or monospace fallback stack. The Latin-only subsets and preloads reduce transfer size and layout shift; residual fallback shift has not been measured in a real browser.
- Update procedure:

  ```sh
  npm install --save-dev --save-exact @fontsource-variable/fraunces@<version> \
    @fontsource-variable/manrope@<version> @fontsource/ibm-plex-mono@<version>
  make vendor-fonts
  make check
  ```

  Review `package.json`, `package-lock.json`, `web/static/fonts/`, and the `@font-face` declarations in `assets/css/app.css`.

### Palette and semantic colour

| Token | Value | Role |
| --- | --- | --- |
| `ink` | `#171715` | Primary text and dark surfaces |
| `paper` | `#F1EDE5` | Page background and light text on dark |
| `bronze` | `#B69B79` | Rules, underlines, and decorative accents |
| `sage` | `#777D69` | Quiet supporting tone |

Semantic tokens are defined once in `@theme static` and consumed through utilities such as `bg-background`, `text-muted`, `border-border`, and `text-accent-strong`:

| Token | Value | Use |
| --- | --- | --- |
| `background` | `#F1EDE5` | Default page surface |
| `foreground` | `#171715` | Primary text |
| `muted` | `#5C584E` | Secondary copy and labels |
| `subtle` | `#666157` | Tertiary copy |
| `surface` | `#F7F4EE` | Default panel |
| `surface-raised` | `#FBF9F5` | Stronger panel separation |
| `surface-sunken` | `#E7E1D6` | Recessed areas and examples |
| `surface-dark` | `#171715` | Base for intentional dark sections |
| `on-dark` / `on-dark-muted` | `#F1EDE5` / `#C9C3B7` | Primary / secondary text on dark |
| `border` | `#D5CFC3` | Hairline dividers |
| `border-strong` | `#857C6E` | Interactive control boundaries |
| `accent` | `#B69B79` | Decorative bronze |
| `accent-strong` | `#6E5128` | Text-safe bronze for links |
| `focus` | `#171715` | Keyboard focus outline; remapped on dark surfaces |
| `action` / `on-action` | `#171715` / `#F1EDE5` | Primary action surface and text |
| `action-hover` | `#2A2A26` | Primary action hover surface |
| `success` / `success-surface` | `#4D5D46` / `#E2E7DC` | Positive status text / badge tint |
| `warning` / `warning-surface` | `#7A5726` / `#EFE5D2` | Attention status text / badge tint |
| `error` / `error-surface` | `#8B3A33` / `#F0DDD9` | Failure status text / badge tint |

Contrast ratios against Paper are approximately: muted 6.07:1, subtle 5.27:1, accent-strong 6.27:1, success 6.06:1, warning 5.59:1, and error 6.54:1. Subtle remains 4.73:1 on the sunken surface. `border-strong` meets the 3:1 non-text threshold on every light surface, including the sunken surface at 3.16:1. Bronze (2.26:1) and Sage (3.65:1) are therefore never used for body copy. On `.surface-dark`, foreground, muted, subtle, accent-strong, status text, and control boundaries all retain at least 4.5:1 for text and 3:1 for non-text boundaries. These are calculated ratios; no browser accessibility audit has been run.

Dark surfaces are a treatment, not a theme switch. The `.surface-dark` class remaps the semantic variables—using the `surface-dark`, `on-dark`, and `on-dark-muted` tokens where applicable—so `text-foreground`, `text-muted`, `border-border`, `outline-focus`, buttons, links, and status badges keep their contrast inside the dark area.

### Typography scale

| Token | Size | Use |
| --- | --- | --- |
| `display` | `clamp(2.75rem, 7vw, 6rem)` | Homepage or major page title |
| `h1` | `clamp(2.25rem, 4.5vw, 4rem)` | Page title |
| `h2` | `clamp(1.75rem, 3vw, 2.75rem)` | Section heading |
| `h3` | `clamp(1.375rem, 2vw, 1.875rem)` | Subsection heading |
| `h4` | `clamp(1.125rem, 1.2vw, 1.375rem)` | Component heading |
| `body-lg` | `clamp(1.125rem, 1vw + 0.85rem, 1.375rem)` | Lead paragraphs |
| `body` | `clamp(1rem, 0.35vw + 0.92rem, 1.0625rem)` | Regular copy |
| `body-sm` | `0.9375rem` | Supporting copy and interface text |
| `caption` | `0.8125rem` | Captions and fine print |
| `meta` | `0.75rem` | Technical metadata; pair with `.technical-label` for uppercase tracking |

Body copy uses a comfortable line height and a maximum reading measure of `44rem`. Headings use `text-wrap: balance`; paragraphs use `text-wrap: pretty`.

### Spacing, layout, and shape

- Base rhythm: Tailwind's 4px spacing unit.
- Layout tokens: `gutter` `clamp(1.25rem, 4vw, 2.5rem)`, `section` `clamp(4.5rem, 9vw, 8rem)`, `section-sm` `clamp(2.5rem, 5vw, 4rem)`, `stack` `1.5rem`, and `stack-lg` `2.5rem`.
- Content widths: reading `44rem`, content `64rem`, wide `80rem`. The `Container` component applies the responsive gutter and one of these widths.
- Breakpoint tokens: `sm` `40rem`, `md` `48rem`, `lg` `64rem`, `xl` `80rem`, and `2xl` `96rem`. Mobile is the default; tablet layouts begin at `sm`/`md`, desktop columns begin at `lg`, and the wide container reaches its `80rem` maximum at `xl`. Templates use Tailwind's `sm:`, `md:`, `lg:`, and `xl:` variants; mobile is the default.
- Radii: `2px`, `4px`, `6px`, and `12px`, with a pill reserved for badges. Borders are a 1px hairline, or 1.5px for strong control boundaries.
- Layering is shallow: base `0`, header `10`, skip link `50`, overlay `100`. No decorative shadows are used.

### Component conventions

The foundational components live in `web/templates/components/ui.templ` with their types and helpers in `ui.go`:

| Component | API | Notes |
| --- | --- | --- |
| `Container` | `Container(width)` with children | Applies the shared gutter and reading/content/wide measure |
| `SectionHeading` | `SectionHeading(props)` | Optional label, description, ID, and level; defaults to `h2` |
| `Button` | `Button(props)` | `Href` renders an anchor; empty `Href` renders a native button. Primary and secondary variants |
| `TextLink` | `TextLink(href, label)` | Inline editorial link with a bronze underline |
| `TechnicalLabel` | `TechnicalLabel(text)` | Monospaced uppercase metadata |
| `Badge` | `Badge(tone, label)` | Neutral, success, warning, error; always includes written status text |
| `Divider` | `Divider()` | Hairline horizontal rule |
| `Surface` | `Surface(tone)` with children | Default, raised, sunken, or dark; padding is composed by the caller |
| `MetadataRow` | `MetadataRow(items)` | Semantic `dl` of label/value pairs |

Components use semantic HTML, visible `:focus-visible` outlines, and a minimum 44px target for buttons and navigation links. Status is communicated by text, with the coloured dot as a redundant decoration. The header uses `.nav-link` for the desktop links and `.nav-toggle`, `.site-nav-panel`, `.site-nav-list`, and `.site-nav-link` for the responsive disclosure menu, all defined in `@layer components`. Page templates compose these components; they do not repeat token hex values or rebuild button and badge styling.

### Token workflow

1. Change palette, semantic colour, type, spacing, container, radius, or breakpoint tokens in the `@theme static` block of `assets/css/app.css`.
2. Add or adjust structural component classes in `@layer components`; use semantic utilities in `.templ` files rather than hard-coded colours.
3. Run `make css` and commit the regenerated `web/static/css/app.css`.
4. Run `make check`; it fails when Templ, CSS, fonts, or htmx are stale.
5. Update the preview page and this README when a token or component convention changes.

### Development preview

`/__design-system` is registered only when `APP_ENV` is not `production`. It renders the actual components and complete token set in sections for typography, colour, layout, components, and responsive behaviour, including a dark-surface treatment. Swatch names and values sit beneath each colour block so labels stay legible regardless of the token colour. The route sends `Cache-Control: no-store`; production requests fall through to the standard 404 page and do not expose the preview markup.

```sh
make dev
curl -i http://localhost:8080/__design-system
```

The preview is not linked from production navigation. It is a development reference, not a public style guide.

### Accessibility notes

- Text and interface colours use semantic tokens; body copy is Ink, Muted, or Subtle, never Bronze or Sage.
- Focus is visible on all interactive elements through a 2px `:focus-visible` outline with offset; dark surfaces remap the focus token to Paper.
- The document shell includes a keyboard skip link to `main`, and `main` is programmatically focusable.
- The header uses a labelled `nav` landmark with a list of anchor links, and every navigation target exists on the homepage. The mobile toggle is a native button wired with `aria-expanded` and `aria-controls`; closed menu links are inert, Escape closes the menu and returns focus to the toggle, and no focus trap is imposed.
- Heading levels are hierarchical: one `h1` for the hero, `h2` for each major section, `h3` for subsections, principles, and technology groups, and `h4` for project names.
- Buttons and navigation links meet a 44px minimum target. Links inside body copy are exempt as inline text.
- `prefers-reduced-motion` disables smooth scrolling, header menu transitions/transforms/stagger, and collapses other transitions.
- Fluid type and gutters avoid fixed-width overflow; the preview exercises stacked and two-column layouts.
- Status badges pair colour with written labels and a decorative, `aria-hidden` dot.
- No automated axe scan or real-browser visual check has been run in this environment. The responsive header has not been visually inspected at mobile, tablet, and desktop widths, nor have its animations, keyboard flow, and reduced-motion behaviour been exercised in a real browser.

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

- `web.Assets.URL("/static/...")` hashes each embedded file at startup (12 hex characters of SHA-256) and returns `/static/...?v=<hash>`. The base layout uses this for CSS, HTMX, the navigation script, and the Open Graph / Twitter share image.
- `web/static/images/og-image.png` is the unmodified 1448×1086 PNG used for `og:image` and `twitter:image` (`summary_large_image`). Metadata declares its MIME type, dimensions, alt text, and the production canonical URL (`https://etobechi.vercel.app/`).
- `internal/server/static.go` serves `/static/*` from the embedded filesystem:
  - URLs whose `?v=` matches the embedded content hash receive `Cache-Control: public, max-age=31536000, immutable`;
  - missing or incorrect versions receive `Cache-Control: public, max-age=3600`;
  - directory requests, including `/static/` and `/static/css`, return `404` without redirects or listings;
  - WOFF2 files are served with an explicit `font/woff2` content type so delivery does not depend on the host MIME table; other files use `http.FileServer` extension detection;
  - only `GET` and `HEAD` are allowed.
- Because asset URLs change when file contents change, browsers can cache versioned CSS and JS for a year without serving stale files after a deploy.
- The font preloads use stable `/static/fonts/...` paths so they match the URLs in the stylesheet. Font requests therefore use the one-hour cache rather than the immutable versioned cache; the stylesheet that defines them is content-versioned.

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
- **@fontsource-variable/fraunces 5.3.2**, **@fontsource-variable/manrope 5.3.2**, and **@fontsource/ibm-plex-mono 5.3.2** are development dependencies used only to vendor the selected WOFF2 subsets and licences. The running Go binary serves the copied files and never depends on Node or Fontsource.
- **htmx.org 2.0.11** is pinned in npm and vendored into the repository; the Go binary never depends on Node at runtime.
- The module path `github.com/tobechi-dev/about_me.git` is preserved from the existing repository, including its `.git` suffix. Builds and tests work with it; renaming the module later would require updating all internal imports.

## Verification and testing

```sh
make check    # stale Templ/CSS/font/htmx check, gofmt check, go vet, go test (no tracked-file rewrites)
make test     # go test ./...
make build    # produces bin/web
```

The Go tests cover:

- configuration defaults, overrides, and invalid values (`internal/config`);
- HTMX request and history-restore detection (`internal/htmx`);
- request ID regeneration, structured logging fields, panic recovery/fallback handling, and security headers (`internal/middleware`);
- complete-page, fragment, history-restore, error, no-store, retargeting, and render-failure fallback behavior (`internal/render`);
- homepage content, heading count, matching title/description/canonical/Open Graph/Twitter metadata, navigation anchors, responsive header markup and ARIA wiring, and verified external destinations (`internal/handlers`);
- JSON health/readiness responses, standard 500 page/fragment rendering, and the design system preview response (`internal/handlers`);
- route wiring, development-only design system routing with a production 404, exact-version static caching, font MIME delivery, directory 404s, asset linking, local delivery of CSS/JS/fonts including the navigation script, 404/405 handling, production HSTS, and server shutdown on context cancellation (`internal/server`);
- embedded static files including font subsets, licences, the navigation script, and the share image, versioned asset URLs, and compiled CSS navigation/reduced-motion states (`web`).

Manual smoke checks:

```sh
curl -i http://localhost:8080/health
curl -i http://localhost:8080/ready
curl -i http://localhost:8080/
curl -i -H 'HX-Request: true' http://localhost:8080/
curl -i http://localhost:8080/__design-system
curl -i http://localhost:8080/static/css/app.css
curl -i http://localhost:8080/static/js/htmx.min.js
curl -i http://localhost:8080/static/js/nav.js
curl -i http://localhost:8080/static/images/og-image.png
curl -i http://localhost:8080/static/fonts/fraunces-latin-wght-normal.woff2
curl -i http://localhost:8080/does-not-exist
```

To verify the production gate, run a second process with `APP_ENV=production` and confirm `/__design-system` returns `404` with the standard error page:

```sh
APP_ENV=production PORT=8081 ./bin/web
curl -i http://localhost:8081/__design-system
```

Send `SIGTERM` to a running binary to confirm it logs shutdown and exits with status 0.

## Known limitations and next stages

- The homepage links to project sites and pull-request pages; dedicated case studies, architecture/data-flow diagrams, project filtering, a blog, and a contact form are not implemented yet.
- External destinations are maintained manually in `home_content.go`; there is no automated link checker. Recheck them when editing project entries.
- No browser/end-to-end test suite yet; verification uses Go HTTP tests plus manual `curl`, a Node state simulation of `nav.js`, and signal checks. The responsive header has not been inspected in a real browser at narrow mobile, tablet, and desktop widths, and its open/close transitions, breakpoint switch, keyboard operation, and `prefers-reduced-motion` rendering still need manual browser confirmation.
- Fonts are Latin subsets only. Fraunces is vendored as the weight-axis variable file, so italic and optical-size-axis variants are not available; add and document them if a future page needs those styles.
- The design system is light-first and does not provide user theme switching. Dark surfaces are intentional sections within a light page.
- Font requests use stable filenames with a one-hour cache; CSS and JS use content-versioned URLs. Revisit font URL versioning if long-lived font caching becomes important.
- The dev workflow has no integrated file watcher; use `make css-watch` and `go tool templ generate --watch` alongside `make dev`.
- `allowEval: false` intentionally rules out eval-dependent HTMX features; revisit CSP and htmx config together if one is needed later.
- TLS termination, proxy header trust, and any CDN/caching policy belong to deployment infrastructure and are not implemented in the process.
- A favicon is not included. The canonical origin is hard-coded to the production Vercel domain, so update `siteOrigin` in `web/templates/layouts/layout.go` if the primary domain changes. The share image is a 4:3 illustration; some social crawlers crop or letterbox images that are not close to 1.91:1.
