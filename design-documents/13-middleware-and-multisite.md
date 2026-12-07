# 13: Pluggable middleware framework and optional multisite

Requirements added 2026-12-05:

- Gopal needs a **capable, pluggable middleware** framework.
- **Multisite is an optional, loadable middleware layer.** A deployment that does not load it runs a single site with no multisite overhead.

**Status:** the framework, both tiers, the built-in server-tier middleware, the `metrics` collector and `singlesite` are built (Stage 2, 2026-12-07; §7). Multisite and prometheus are not (Stage 4). The decisions "Middleware framework" and "Multisite" are recorded in `project-memory.db`.

## 1. Why the framework needs two tiers

In Drupal, everything runs *after* `settings.php` is chosen. Site resolution (`DrupalKernel::findSitePath`) is hard-wired, and the middleware stack belongs to a site's container.

Gopal runs one long-lived process, which can host many sites. So middleware runs at two levels:

```
                       ┌──────────────────────── SERVER TIER (process-wide, before a site is known) ───────────────────────┐
net/http ─► [edge] recover · request_id · real_ip · access_log · metrics · body limits · timeouts · compression
            [security] rate_limit · ip_filter · waf hooks …                       (optional plugins)
            [resolve]  site.resolver   ◄── multisite plugin, or the built-in single-site resolver
            [dispatch] site handler ─────────────────────────────────────────────────────────────────────────────┐
                       └──────────────────────────────────────────────────────────────────────────────────────────┘ │
                       ┌──────────────────────── SITE TIER (per site kernel snapshot; Drupal-compatible) ◄───────────┘
                       │ 500 ajax_page_state · 400 negotiation · 250 cors / ban · 200 page_cache · 150 big_pipe ·
                       │ 140 content_length · 100 request scope · 50 session  ─► kernel events (doc 02 §4)
                       └─────────────────────────────────────────────────────────────────────────────────────────
```

| | Server tier | Site tier |
|---|---|---|
| Configured in | `gopal.server.yaml` (operator) | Enabled modules of each site (`r.Middleware`, plus site settings) |
| Ordering | Phase (`edge`, `security`, `resolve`, `dispatch`), then constraints, then priority | Drupal priority numbers, with before/after constraints |
| Loaded from | Built-ins and **middleware plugins** (`.so`, §4) | Module plugins (doc 03) |
| Sees | The raw request | The request with the site, kernel snapshot, user (after auth) and language |
| Changes when | The server config is reloaded | A module is installed or uninstalled (snapshot swap) |

Drupal's `ReverseProxyMiddleware` (priority 300) moves to the server tier as `real_ip`. Client IP and scheme must be known before a site is chosen. Every other Drupal middleware stays on the site tier at its original priority.

## 2. The middleware contract: `gopal/sdk/mw`

```go
package mw

type Tier uint8   // Server | Site
type Phase string // server tier: "edge" | "security" | "resolve" | "dispatch"; site tier: "site"
type Capability string

// Definition describes a middleware; the framework builds instances from it.
type Definition struct {
    ID          string       // unique, e.g. "multisite", "ban.middleware"
    Tier        Tier
    Phase       Phase
    Priority    int          // within phase; higher = outer (Drupal convention)
    Before      []string     // ordering constraints by ID (applied after phase, before priority)
    After       []string
    Provides    []Capability // e.g. "site.resolver", "request.id", "client.ip"
    Requires    []Capability // e.g. multisite requires "client.ip"
    Exclusive   []Capability // at most one provider allowed (site.resolver is exclusive AND mandatory)
    Match       Matcher      // optional: wrap only matching requests (others bypass at zero cost)
    ConfigType  any          // pointer to a zero config struct; YAML is decoded + validated into a copy
    New         func(b BuildContext) (Middleware, error)
}

type Middleware interface {
    Wrap(next http.Handler) http.Handler
}

// Optional lifecycle interfaces, detected by type assertion.
type Starter interface{ Start(ctx context.Context) error }
type Stopper interface{ Stop(ctx context.Context) error }           // called after the chain is swapped out and drained
type Reconfigurer interface{ Reconfigure(cfg any) error }          // in-place config update without rebuild
type HealthReporter interface{ Health(ctx context.Context) error } // aggregated into /_gopal/health

type BuildContext interface {
    Config() any                      // the validated config struct
    Logger() *slog.Logger             // tagged with middleware ID
    Metrics() Metrics                 // counters/histograms namespaced by ID
    Server() ServerInfo               // version, plugin paths, node ID
    Sites() SiteDirectory             // site tier: the current site; server tier: registry (if provided)
}
```

**Matchers.** These are built from composable values: `HostGlob`, `PathPrefix`, `Method`, `Header`, `Site(ids…)`, `Not`, `Any` and `All`. Matching runs before `Wrap`'s handler, so a middleware that does not match adds only one branch. Matchers can also be set from config (`match:` keys), so operators can scope a middleware without code changes.

**Request-scoped values.** These are typed accessors over `context.Context`, never string keys:

- `mw.RequestID(ctx)`
- `mw.ClientIP(ctx)`
- `mw.Scheme(ctx)`
- `mw.Site(ctx) *site.Handle` (after the `resolve` phase)
- `mw.Trace(ctx)`

On the site tier, `sdk.FromContext(ctx)` gives the full request scope (doc 02 §5).

**Streaming-safe response interception.** Cache, compression, security-header and BigPipe-related middleware must look at or change responses without breaking streaming. That means not losing `http.Flusher`, `http.Hijacker` or `io.ReaderFrom`. They do this through one helper:

```go
w2 := mw.Intercept(w, mw.Hooks{
    BeforeHeader: func(status int, h http.Header) int { … }, // last chance to change status/headers
    OnWrite:      func(p []byte) ([]byte, error) { … },       // transform (compression) or tee (cache)
    OnFlush:      func() { … },
    Buffer:       mw.BufferUpTo(8 << 20),                     // opt-in buffering for e.g. page_cache store
})
```

The wrapper keeps every optional interface the underlying writer implements, using the approach of `felixge/httpsnoop`. Buffering is opt-in and capped. When a response exceeds the cap or calls `Flush` (BigPipe), the middleware is told the response is uncacheable, and it streams through.

**Errors.** A middleware either returns a response itself, or calls `mw.Fail(w, r, err)`. Error rendering depends on the tier:

- On the server tier, a minimal plain or JSON error is written. The status comes from the error type: 400, 403, 404, 413, 421, 429, 503.
- On the site tier, the site's format-aware error handling runs (doc 05 §10).

`mw.Recover` at the outer edge turns panics into a 500 and logs them with the request ID.

**Observability.** Every wrapped middleware gets automatic duration histograms and short-circuit counters, plus optional OpenTelemetry spans. `gopal mw:list [--site=id]` prints the effective chain per tier, with the phase, priority and constraint that placed each entry. It also shows the config source and matcher.

## 3. Chain compilation and hot reconfiguration

1. **Collect definitions.** These come from host built-ins, server-tier plugins listed in `gopal.server.yaml`, and, for the site tier, the site's kernel snapshot.
2. **Validate:**
   - IDs are unique.
   - Every `Requires` capability is provided by something earlier in the chain.
   - `Exclusive` capabilities have at most one provider.
   - `site.resolver` has exactly one provider. If none is configured, the built-in `singlesite` is added.
   - Each config decodes into `ConfigType` and passes its `Validate() error`, if one is defined.
3. **Order:** by phase, then a topological sort on `Before`/`After`, then priority (descending), then ID (ascending, for determinism). Cycles and contradictions fail with a readable explanation.
4. **Build** instances, run `Start`, and compose them into one immutable `http.Handler`.
5. **Swap:**
   - The server tier holds the chain in an `atomic.Pointer`. Reloads come from `SIGHUP`, `gopal server:reload`, or a change to a watched config file.
   - Reload steps: build the new chain, swap it in, let in-flight requests finish on the old chain, then `Stop` the old instances.
   - If a definition's config changed and the instance implements `Reconfigurer`, it is updated in place.
   - The site tier is rebuilt with the site's kernel snapshot (doc 02 §2).
6. **Code changes still need a restart.** Plugin code cannot be unloaded (doc 03 §1). Adding a *new* server-tier middleware plugin at runtime is allowed, because it is a fresh `plugin.Open`. Replacing the code of an already-loaded middleware requires a graceful restart.

## 4. Middleware plugins (server tier)

Server-tier middleware is packaged with the same mechanism as modules (doc 03): the same lock-step build, ABI fingerprint, manifest, optional signature and static-link fallback.

```
middleware/multisite/
  multisite.go  registry*.go  resolver.go  manager.go  …   package multisite
  plugin/main.go                                           package main shim
  multisite.module.json                                    manifest with "kind": "middleware"
```

```go
// plugin/main.go
package main

import ("gopal/middleware/multisite"; "gopal/sdk/mw")

var GopalABI string
func GopalMiddleware() []mw.Definition { return multisite.Definitions() }
```

`gopal.server.yaml`:

```yaml
listen: [":8080"]
plugin_paths: [/opt/gopal/plugins]          # modules + middleware plugins
middleware:
  recover: {}
  request_id: {}
  real_ip: { trusted_proxies: [10.0.0.0/8, 192.168.0.0/16], headers: [X-Forwarded-For, X-Forwarded-Proto] }
  access_log: { format: json }
  compression: { min_size: 1024, types: [text/html, application/json, application/vnd.api+json, text/css] }
  rate_limit:                               # optional plugin
    plugin: rate_limit
    match: { path_prefix: [/user/login, /jsonapi] }
    config: { per_ip: 20/s, burst: 40 }
  multisite:                                # remove this block for single-site deployments
    plugin: multisite
    config: { registry: { file: /etc/gopal/sites.yaml }, boot: { lazy: true, max_active_sites: 200, idle_evict: 30m } }
  prometheus:                               # optional standard plugin: monitoring endpoint
    plugin: prometheus
    config: { listen: "127.0.0.1:9464", path: /metrics }   # or serve on the main listener with allow: [10.0.0.0/8]
```

**Built-in server-tier middleware.** These ship in the host and are enabled by default unless marked otherwise:

| Middleware | Notes |
|---|---|
| `recover` | |
| `request_id` | |
| `real_ip` | Drupal `reverse_proxy*` semantics |
| `access_log` | |
| `metrics` | Collects only: request counts and durations, middleware timings and the counters that code registers through `Metrics()`. It exports nothing; an exporter plugin such as `prometheus` publishes them. |
| `max_body` | |
| `timeout` | |
| `compression` | Disabled for BigPipe responses until their first flush |
| `static_assets` | Serves `/core/misc`, `/core/assets`, module, theme and public-file paths with ETags. Bypassed on hosts that front Gopal with a web server or CDN. |
| `health` | `/_gopal/health`, `/_gopal/ready`; never routed to a site |
| `singlesite` | The default `site.resolver` |

**Planned optional plugins:**

| Plugin | Notes |
|---|---|
| `multisite` | §5. **The first middleware plugin**, and so the pilot that proves server-tier plugin loading (manifest, ABI check, static fallback, config block). |
| `rate_limit` | Memory or Redis |
| `ip_filter` | Server-wide CIDR allow and deny lists, complementing the per-site `ban` module |
| `security_headers` | |
| `maintenance_gate` | Server-wide maintenance with `Retry-After` |
| `prometheus` | **Standard monitoring option and the second middleware plugin, right after `multisite`** (owner decisions 2026-12-06). Ships with Gopal, loaded only when its block is in `gopal.server.yaml`; without it there is no endpoint and no exporter overhead. It publishes the `metrics` collector's data in the Prometheus text format: requests and latency per route and site, middleware durations, database pool and query timings, cache hits and misses per bin, render-cache and placeholder statistics, cron and queue runs, and Go runtime and process metrics. By default it serves `/metrics` on a separate listen address; on the main listener it requires an allow-list, because Drupal has no permission for it. Never routed to a site. |

**Exporters are plugins.** Monitoring follows the same rule as multisite: the host only collects, and what leaves the process is an optional plugin. Other exporters (OpenTelemetry, StatsD) can be written against the same collector interface without host changes.

**Site-tier middleware from modules.** `r.Middleware(...)` from doc 03 §4 becomes `r.Middleware(mw.Definition{Tier: mw.Site, …})`. It gains the same constraints, matchers, capabilities and interception helpers. Its priority numbers stay Drupal's, so ported modules keep their ordering semantics. For example, `ban` stays at 250, before the page cache at 200.

## 5. Multisite (optional `multisite` plugin)

### 5.1 Responsibilities

- Provide the `site.resolver` capability: map a request to a **site**.
- Manage **site runtimes**: kernel snapshot, DB pool, caches and background work for each site, booted lazily and evicted when idle.
- Supply site-aware operations: `gopal site:*` commands, cron and queue scheduling across sites.

Without the plugin, `singlesite` binds every request to `sites/default`. Only `trusted_host_patterns` is checked.

### 5.2 Site registry

There are two interchangeable backends behind one interface: `Lookup`, `List`, `Get(id)`, `Watch(ctx) <-chan Change`.

**File backend** (`sites.yaml`):

```yaml
default: main                         # optional; without it, unknown hosts get 421 Misdirected Request
sites:
  - id: main
    hosts: [example.com, www.example.com]
    dir: sites/main                   # contains gopal.settings.yaml (DB DSN, hash_salt, files paths, …)
  - id: blog
    hosts: [example.com]
    path_prefix: /blog                # sub-directory site (Drupal: sites/example.com.blog)
    dir: sites/blog
  - id: customers
    hosts: ["*.customers.example.net"] # wildcard; {sub} available to settings templates
    dir: sites/customers
    settings_template: true           # one settings file, per-subdomain DB name via ${sub}
  - id: legacy
    drupal_sites_php: true            # also accept Drupal dotted dir names (8080.example.com.legacy)
    dir: sites/legacy
```

**Control-database backend.** Table `gopal_sites` lives in a separate PostgreSQL "control" database. Changes are pushed to every node with `LISTEN/NOTIFY`. This suits large numbers of sites that are provisioned programmatically.

### 5.3 Resolution algorithm

Drupal-compatible, with explicit extensions:

1. Normalise the host: lowercase, IDNA to ASCII, strip a trailing dot. Keep the port for port-specific rules. Use `mw.Scheme`/`real_ip` for the proxied scheme and host.
2. Validate against the site's `trusted_host_patterns`. Failure gives 400, as in Drupal's `ValidateHostname`.
3. Pick the most specific candidate:
   1. exact host + longest `path_prefix`
   2. exact host
   3. port-specific host
   4. wildcard host (most labels first)
   5. Drupal `sites.php`-style dotted fallback, for sites with `drupal_sites_php: true`. This uses `findSitePath`'s order: port.host.path pieces, dropping host labels from the left and path parts from the right.
   6. the `default` site
4. For a `path_prefix` site, strip the prefix from the request path and set the site's **base path**. URL generation, cookies (`Path=`) and asset URLs then include the prefix, matching Drupal sub-directory sites.
5. Cache the result in an LRU keyed by (host, first path segment). The cache is invalidated by registry `Watch` events.

The resolution and hostname-validation behaviour is pinned by ported tests: `Core/DrupalKernel/DrupalKernelSiteTest`, `ValidateHostnameTest`, `Http/TrustedHostsRequestFactoryTest` and `system/Functional/System/TrustedHostsTest` (from `drupal_tests`). New tests cover wildcards, path prefixes and the control-DB backend.

### 5.4 Site runtime manager

```
registered ──first request──► booting ──ok──► active ──idle > idle_evict──► draining ──► evicted (memory freed)
                                  └──error──► failed (503 + Retry-After for that site only; retried with backoff)
```

- **Boot:** read `gopal.settings.yaml`, open the PostgreSQL pool, read `core.extension`, check that every enabled module's plugin is present and ABI-compatible, then build the kernel snapshot (doc 02 §2).
  - Boots are single-flighted per site, with a global `max_concurrent_boots`.
  - A `warm:` list keeps chosen sites always active.
- **Eviction:** an LRU over idle sites, bounded by `max_active_sites`, frees the kernel snapshot, DB pool and in-memory caches. Plugin code stays loaded, because it is shared by all sites.
- **Modules are per site.** All sites share the process's loaded plugins. Each site enables its own subset. A site whose `core.extension` names a module missing from `plugin_paths` fails to boot with an explicit error, and no other site is affected.
- **Dispatch:** the `dispatch` phase calls `site.Handle.Kernel().ServeHTTP`, which runs that site's site-tier chain and kernel.

### 5.5 Isolation per site

| Resource | Default | Options and notes |
|---|---|---|
| Database | **A separate PostgreSQL database per site** | Schema-per-site within one database (`search_path` set on connection acquire) for many small sites. A per-site pool cap plus a global connection budget. |
| Caches | Inside the site's kernel (memory tiers) | A shared Redis backend uses a `site:{id}:` key prefix. Tag invalidation is per site. |
| Files | `sites/<dir>/files`, private and temp paths per site settings | Stream wrappers are per site. |
| Secrets | `hash_salt` and `system.private_key` per site | |
| Sessions | Cookie name derived from the site's host and base path, as in Drupal | Path-prefix sites get `Path=/prefix` |
| Config sync | `config_sync_directory` per site | |
| Cron and queues | A per-site schedule | The server-wide scheduler round-robins active sites. Inactive sites are booted briefly when their cron is due (configurable: `cron: always \| when_active \| external`). A per-site lock (`semaphore` in that site's DB). |
| Resource fairness | Optional per-site concurrency limit (an in-flight request semaphore) | Requests over the limit get a 503 with `Retry-After`. |

**Trust boundary.** All sites run in one process, so multisite isolates *configuration and data*. It does not isolate against hostile code. Every site runs the same operator-installed plugins. For tenants who must not trust each other, run separate Gopal processes or containers per tenant group, behind a router. The `multisite` plugin can still serve the routing table.

### 5.6 Operations

| Command | Purpose |
|---|---|
| `gopal site:list` | Sites, state, active modules, DB, last boot error |
| `gopal site:add <id> --host … [--path-prefix …] --recipe=standard` | Creates the PostgreSQL database (or schema), writes `gopal.settings.yaml`, installs the site, registers it |
| `gopal site:remove <id> [--drop-database --delete-files]` | |
| `gopal site:import-drupal <drupal_root>` | Parses `sites/sites.php` and every `sites/*/settings.php` with the restricted parser from doc 08, generates `sites.yaml` and per-site settings, then runs `migrate:drupal` per site |
| `--site=<id>` | Accepted by every existing command (`cr`, `config:*`, `cron`, `queue:run`, `module:install`, `migrate:drupal`) |

### 5.7 Several nodes

- Every node loads the same plugins and the same registry: a shared file, or the control DB with `LISTEN/NOTIFY`.
- Site kernels are local to each node.
- Per-site kernel generation counters (doc 03 §7) propagate module installs.
- Sticky routing is not required. A request can land on any node, which boots the site lazily if needed.

## 6. Placement in the roadmap

| Stage | Work |
|---|---|
| Stage 1 (tests) | Port the `StackMiddleware`, `DrupalKernel` and trusted-host tests listed in §5.3. Add new tests for the mw framework: ordering, capabilities, interception with Flusher/Hijacker, reload drain. |
| Stage 2 (foundations) | **The mw framework, both tiers**, the built-in server-tier middleware (including the `metrics` collector) and `singlesite`. Every later stage depends on it. |
| Stage 4 (M-H) | **The `multisite` plugin, the first middleware module** (and the pilot for §4 loading), built early because it shapes the settings, DB, cache-key and cron design. It ships as optional. Plus `site:import-drupal` for Drupal multisite installs. **Then `prometheus`, the second middleware module**, on the `metrics` collector from Stage 2. |
| Stage 5 and later | Optional middleware plugins (`rate_limit`, `ip_filter`, `security_headers`, `maintenance_gate`) as needed. |

## 7. What is built (Stage 2, 2026-12-07)

**Where it lives.**

| Path | Contents |
|---|---|
| `sdk/mw` | The contract (§2): `Definition`, `Middleware` (and `mw.Func`), `Starter`/`Stopper`/`Reconfigurer`/`HealthReporter`, `BuildContext`, `ServerInfo`, `SiteHandle`, `SiteDirectory`, `TrustedHosts`; the matchers and `MatchConfig` (the `match:` block); the request scope; `Intercept`; `Fail` and `mw.Error`; the metrics interfaces. |
| `internal/server` | The server tier: `gopal.server.yaml` (`config.go`), chain compilation, ordering, validation and composition (`chain.go`), the `Server` with its atomic chain, reload and drain (`server.go`), the built-ins (`builtins.go`, `realip.go`, `compression.go`, `singlesite.go`). |
| `internal/metrics` | The exporter-neutral collector: `Registry` (counters, gauges, histograms; `Gather`) and `Namespaced`. |
| `core/ext` | `RegisterStaticMiddleware`/`StaticMiddleware` and `LoadMiddleware`, on the module loader's sequence (doc 03 §5, §11): same manifest, toolchain, ABI, permission and file-identity checks. A manifest has `"kind": "middleware"`; each loader refuses the other kind before `plugin.Open`. |
| `internal/gopalbuild`, `cmd/gopal-build` | `BuildMiddleware` / `gopal-build middleware DIR`: builds `DIR/plugin` like a module, with a manifest of kind `middleware`. |
| `cmd/gopal` | `gopal serve -config gopal.server.yaml` (`GOPAL_SERVER_CONFIG`), `gopal mw:list -config FILE`. |
| `internal/server/servertest/testmw` | A test-only plugin that proves static and `.so` loading. |

**The tiers compose as §1 draws them:** `net/http` → `server.Server` (edge → security → resolve → dispatch) → `singlesite` binds the request to the site → the dispatcher calls the site handle's `Kernel()`, which is `site.Site.ServeHTTP` → the site tier (`internal/site/middleware.go`: `ban` at 250, the request sanitizer at 100, Drupal priorities) → the kernel. The site reports its matched route to the server tier with `mw.SetRoute` (`internal/site/handler.go`), for metrics and the access log.

**Built-ins, outermost first** (`gopal mw:list` with no configuration file):

| ID | Phase, priority | Default | Notes |
|---|---|---|---|
| `recover` | edge 1000 | | Panic → 500 through `mw.Fail` if nothing was sent; logged with the request ID and stack. `http.ErrAbortHandler` is re-panicked. |
| `request_id` | edge 900 | `header: X-Request-Id`, `trust_incoming: false` | Provides `request.id`; sets the response header. |
| `real_ip` | edge 800 | `trusted_proxies: []`, `headers:` all five | Drupal's `reverse_proxy*`: with no trusted proxies the headers are ignored. Behind a trusted peer, the client IP is Symfony's `getClientIp()` over `X-Forwarded-For` (or `Forwarded: for=`); proto, host and port are applied. The request is rewritten for the site: `RemoteAddr` is the client's, `Host` the forwarded host, and a forwarded https request has a non-nil (empty) `r.TLS`. Provides `client.ip`. |
| `health` | edge 750 | | `/_gopal/health` aggregates `HealthReporter`s (503 with the failures); `/_gopal/ready` is 503 once shutdown begins. Never reaches a site. |
| `access_log` | edge 700 | `format: text` (or `json`) | One slog line per request: request ID, client IP, method, host, path, status, bytes, duration, site, route, user agent. Requires `request.id`. |
| `metrics` | edge 600 | | Provides `metrics`. Records `gopal_http_requests_total{site,route,method,status}`, `gopal_http_request_duration_seconds{site,route,method}` and `gopal_http_requests_in_flight`. A no-op when collection is off (below). |
| `max_body` | edge 500 | `limit: 32MiB` (sizes: bytes, KB/MB/GB, KiB/MiB/GiB) | 413 for a larger declared body; `http.MaxBytesReader` for the rest. `0` disables. |
| `timeout` | edge 400 | `request: 60s` | A deadline on the request context. `0` disables. |
| `compression` | edge 300 | `min_size: 1024`, `types:` HTML, JSON, JSON:API, CSS, JS, SVG, plain text, XML; `level: -1` | gzip. Holds the first `min_size` bytes to decide; adds `Vary: Accept-Encoding`, weakens a strong `ETag`; skips HEAD, ranges, 204/206/304, `no-transform` and encoded responses. |
| `singlesite` | resolve 0 | `site:` (the only site), `trusted_host_patterns: []` | The default `site.resolver` (§5.1). Only checks `trusted_host_patterns` (its own plus the site handle's `mw.TrustedHosts`): Symfony's `isHostValid()` and `{pattern}i` matching; failure is `DrupalKernel::handleException()`'s 400, `text/plain`, "The provided host name is not valid for this server." |
| (dispatch) | end | | `mw.Site(ctx).Kernel()`, or 421 without a site. |

**`gopal.server.yaml`.** A missing file is the defaults. Unknown keys are errors, at the top level and in every config struct.

```yaml
listen: ["127.0.0.1:8080"]            # empty: serve's -addr
plugin_paths: [/opt/gopal/plugins]    # middleware plugins; the first is also the module plugin dir unless -plugin-dir is given
middleware:
  real_ip: { trusted_proxies: [10.0.0.0/8, 192.168.0.1], headers: [X-Forwarded-For, X-Forwarded-Proto] }
  access_log: { format: json }
  compression: false                  # or { enabled: false }: leave a built-in out
  singlesite: { trusted_host_patterns: ['^www\.example\.com$'] }
  rate_limit:                         # a plugin's block: the key is the Definition ID
    plugin: rate_limit                # compiled in (ext.RegisterStaticMiddleware) first, then plugin_paths/<name>/<name>.so
    match: { path_prefix: [/user/login], method: [POST] }   # also host, header, site, not
    config: { per_ip: 20/s }
```

A built-in's settings may sit directly in its block; a plugin's go under `config:`. The framework keys are `plugin`, `match`, `enabled` and `config`.

**Adding a server-tier plugin.**
1. Write a package with `func Definitions() []mw.Definition` (Tier `mw.TierServer`, a phase, a priority, a `ConfigType` pointer whose field values are the defaults and with an optional `Validate() error`, and `New`).
2. **Compiled in:** call `ext.RegisterStaticMiddleware("name", pkg.Definitions)` from an `init` the host links (as `internal/staticmodules` does for modules).
3. **As a `.so`:** add `plugin/main.go` (`package main`; `var GopalABI string`; `func GopalMiddleware() []mw.Definition`; an empty `main`), run `gopal-build middleware path/to/pkg -o /opt/gopal/plugins`, and run a host built by `gopal-build host` with the same options.
4. Name it in `gopal.server.yaml` with `plugin: name`. Static wins over `.so`, as for modules.

**Compilation (§3).** Collect (built-ins minus disabled ones, plus each configured plugin's definition with the block's ID; `singlesite` is dropped when another middleware provides `site.resolver`); decode each config into a copy of `*ConfigType` and `Validate()` it; check `Exclusive` (and `site.resolver`, exclusive and mandatory); order by phase, a topological sort on `Before`/`After` (unknown IDs ignored; a constraint against the phase order, or a cycle, is an error naming the constraints), priority descending, then ID; check that every `Requires` is provided by an outer middleware; build with `New`, run `Start`, and compose. The `Placed` column of `gopal mw:list` says whether the phase and priority or a constraint placed an entry.

**Reload.** `SIGHUP` (or `Server.Reload`) re-reads the file, builds the new chain, swaps it in (`atomic.Pointer`), waits until the old chain's in-flight requests finish, then stops the old instances. An instance whose definition implements `Reconfigurer` is kept and, if its config changed, reconfigured instead of rebuilt. A broken configuration leaves the current chain in place. `SIGINT`/`SIGTERM` shut down gracefully: ready turns 503, the listeners drain, then the middleware stops.

**The metrics collector.** `mw.Metrics` (`Counter`, `Gauge`, `Histogram(name, help, buckets, labels…)`) is the recording side; `mw.Gatherer` (`Gather() []mw.Family`) the reading side for exporters; `mw.Noop` the default. The chain uses the in-memory `metrics.Registry` only when a middleware **requires** the `metrics` capability, which is what an exporter such as `prometheus` declares; otherwise every recorder is a no-op and the per-middleware timing wrappers are not added. With a collector, every server-tier middleware gets `gopal_middleware_duration_seconds{middleware}` (its own time, without what it wraps) and `gopal_middleware_short_circuits_total{middleware}`. `BuildContext.Metrics()` prefixes names with `gopal_mw_<id>_` and implements `Gatherer` over the whole registry. Site code records with `mw.MetricsOf(ctx)`. Names follow Prometheus conventions, but nothing in the interface is Prometheus-specific.

**Tests.**
- `sdk/mw`: `Intercept` keeps exactly the writer's `Flusher`/`Hijacker`/`ReaderFrom` (and works with `http.ResponseController`); hooks; capped buffering, overflow and flush; matchers and `MatchConfig`; the request scope; `Fail`.
- `internal/server`: ordering, constraints, cycles and contradictions; capabilities; the default chain; each built-in; config errors; `real_ip`'s client-IP algorithm; trusted hosts; the access log; testmw **compiled in** (config, matcher, short circuit, health, metrics, reload with `Reconfigure`, removal with `Stop`, a broken reload); metrics off by default. `TestSiteBehindServerTier` serves a real site through the default server tier: the ban admin pages stay byte-identical to Drupal's (gzip on the wire), a client forwarded by a trusted proxy is banned by `ban` on the site tier with Drupal's 403, and the site's routes reach the metrics.
- `internal/server/plugintest`: testmw built by `gopalbuild.BuildMiddleware` and **loaded from the `.so`**, refused for another ABI and by the module loader; skips like `internal/site/plugintest` (no cgo, `-race`, `-cover`, `-short`, no `go`).

**Departures from §1–§4.**
- **Names:** the tiers are `mw.TierServer`/`mw.TierSite`, and the `Site(ids…)` matcher is `mw.SiteIs`, because `mw.Site(ctx)` is the accessor. `mw.Site(ctx)` returns the `mw.SiteHandle` interface (`ID`, `BasePath`, `Kernel`), not `*site.Handle`: `sdk` cannot import the host.
- **Not built:** `mw.Trace(ctx)` and OpenTelemetry spans; `gopal server:reload` and config-file watching (`SIGHUP` only); `gopal mw:list --site` (the server tier only); plugin signatures (as for modules).
- **The site tier is not migrated to `mw.Definition`.** `r.Middleware(id, priority, factory)` and `internal/site/middleware.go` are unchanged (Drupal priorities, then ID), so ported modules and the byte-identical tests are untouched. Sites do not yet install a `mw.WithFailHandler`, so `mw.Fail` inside a site renders the server tier's plain error.
- **`static_assets` stays in the site.** `site.Site.ServeHTTP` still serves `/core` files and CSS/JS aggregates before its site tier. Moving it needs each site's directories in the server tier, which comes with multisite's site handles (Stage 4).
- **`compression`** is gzip only. Instead of "disabled for BigPipe until the first flush", a flush ends the `min_size` holding and flushes the gzip stream too (sync flush), so streamed chunks still reach the client at once.
- **`timeout`** sets a context deadline instead of `http.TimeoutHandler`, which would buffer and break streaming; a handler that ignores its context is not cut off, and no 503 is written.
- **The `metrics` middleware** is always in the chain but collects only when a middleware requires `metrics` (an exporter), so a deployment without an exporter pays nothing. Exporters read through a `Gatherer` type assertion on `BuildContext.Metrics()`, so `BuildContext` keeps §2's shape. Database, cache, render-cache, cron and queue metrics are not recorded yet; those subsystems will use `mw.MetricsOf(ctx)` or their own `Metrics`.
- **`singlesite`** binds requests to the host's one site handle (ID `default`), since Gopal has no `sites/` directory yet. `trusted_host_patterns` comes from its block (Gopal has no `settings.php` equivalent yet) plus `mw.TrustedHosts` on the site handle. The `DrupalKernelSiteTest`/`ValidateHostnameTest`/`TrustedHostsRequestFactoryTest`/`TrustedHostsTest` ports (§5.3) are not done; they come with multisite.
- **Configuration syntax:** the block key is the definition's ID; built-in settings may be inline; `enabled: false` (or `false`) disables a built-in; `listen` defaults to `-addr`; the first `plugin_paths` entry is the module plugin directory unless `-plugin-dir`/`GOPAL_PLUGIN_DIR` is set.
- **Defaults chosen here** (the doc names none): `max_body` 32 MiB, `timeout` 60 s, `request_id` on `X-Request-Id` (added to every response), compression `min_size` 1024 and the type list above. `access_log` requires `request.id`.
