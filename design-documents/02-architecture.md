# 02: Gopal architecture

## 1. Goals and non-goals

**Goals**
- Functional parity with Drupal core: the MVP module set first, then the rest (doc 07).
- Keep Drupal's *data formats* as the public contract, so existing artifacts keep working:
  - `*.info.yml`, `*.routing.yml`, `*.permissions.yml`, `*.links.*.yml`, `*.libraries.yml`
  - config YAML with its schema
  - `recipe.yml`
  - default content YAML
  - `*.component.yml`
  - `.html.twig` templates
- Modules are separately built and loaded with the Go `plugin` package (doc 03).
- Run as one long-lived process per deployment, with optional horizontal scaling over a shared DB and cache.

**Non-goals**
- Running PHP code. Contributed PHP modules and theme PHP must be ported.
- Sharing a live database with a PHP Drupal site.
- Drupal 6/7 migration. Sites must first upgrade to Drupal 10/11 in PHP.
- Composer and package_manager.

## 2. Process model

```
gopal (host binary)
 ├─ boot: read gopal.settings.yaml (+ env) → open DB → read core.extension → open enabled module .so files
 ├─ build Kernel snapshot (immutable): services, hooks, events, routes, plugin defs, entity types,
 │      field types, theme registry, library defs, permissions, config schema
 ├─ atomic.Pointer[Kernel]  ◄── swapped on module install/uninstall, theme change, cache rebuild
 └─ net/http server: each request pins the current snapshot for its lifetime
```

PHP Drupal rebuilds or loads its container on every request. Gopal builds the **kernel snapshot** once and swaps it only when one of these changes:

- the set of enabled extensions
- the default or admin theme
- a `cr` (cache rebuild) command
- a config change that affects definitions, such as a new field storage or new routes from a view display

Requests that are already running finish on the snapshot they started with.

**Multisite.** Multisite is an **optional, loadable server-tier middleware plugin** (doc 13). When it is loaded, it resolves each request to a site and manages each site's kernel, DB pool and caches, with lazy boot and idle eviction. Without it, the built-in `singlesite` resolver binds every request to `sites/default`. Either way, all sites in a process share the loaded plugin code, and each site has its own enabled set.

## 3. Repository and package layout

The Go module path is `github.com/Rational-Boxes/GoPal/go-implentation`. `go.mod` lives in `go-implentation/`, and Go requires the path to match that location. Renaming the folder is an open question (doc 10 §7). Code samples in these documents abbreviate the path to `gopal/...`.

```
go-implentation/            (repository root; go.work lists the modules below)
  go.mod                    module github.com/Rational-Boxes/GoPal/go-implentation ← host + SDK, single version source of truth
  go.work                   this module + spikes/*
  cmd/gopal/                host binary: serve, install, cr, config:import|export, recipe, cron, queue:run, migrate:drupal, user:login, module:build
  cmd/gopal-build/          builds host + plugins with an identical toolchain and flags, stamps ABI fingerprints (doc 03 §5)
  cmd/gopal-testport/       PHPUnit class → Go test skeleton generator (doc 12 §4.1)
  cmd/gopal-testgate/       CI gate over ported tests and testkit/expect.yaml (doc 12 §4)
  sdk/                      THE module contract: interfaces + registration API (doc 03). Stable, semver'd.
  component/                Drupal\Component equivalents: utility/ (Html, Xss, UrlHelper, …), render/, gettext/, graph/, diff/, … — no dependency on core/
    phparray/               PHP array semantics (ordered, key normalisation, ===, ==) used by ported code and tests
  testkit/                  test harness for ported Drupal tests (+ assert/, expect.yaml) — doc 12 §3
  core/                     host-side subsystems (Drupal core/lib equivalents)
    kernel/   site/   settings/   ext/ (extension discovery, install state, dependency graph, plugin loader)
    di/       hook/   event/
    db/ (builder, dialect/pgsql — sqlite, mysql after R1 —, schema)   mw/ (two-tier middleware framework, built-ins, singlesite)   kv/   state/   cache/ (+ cachecontext/)   lock/   queue/   flood/   password/
    config/ (storage, schema resolver, typed config, overrides, importer, actions)   recipe/   defaultcontent/
    typeddata/   validation/   entity/ (types, storage, sql mapping, query)   field/ (API + core field types)
    routing/   access/   session/   auth/   csrf/   pathproc/   http/ (middleware, events, error pages)
    render/ (Element, renderer, placeholders, bubbling)   theme/ (registry, negotiation, preprocess)
    twig/ (engine — fork of Zahgon/Twig, proposed after Spike B) + twig/drupal (Drupal extensions)   asset/   form/   ajax/   htmx/
    menu/   block/ (plugin API)   layout/   plugin/ (generic plugin-manager helpers)   mail/   logger/
    i18n/ (t(), plural, translation lookup)   file/ (stream wrappers, FileSystem)   image/ (toolkit)
    cron/   batch/   install/   update/
  modules/<name>/           one Go package per Drupal module (+ plugin/ main shim) — doc 03, doc 09
  middleware/<name>/        server-tier middleware plugins: multisite, rate_limit, ip_filter, … — doc 13
  themes/<name>/            theme assets verbatim + optional Go plugin for preprocess (doc 06)
  migrate/drupal/           importer for Drupal 10/11 sites (doc 08)
  conformance/              differential test harness against a reference PHP Drupal (doc 10)
```

**Host versus module boundary.** Anything Drupal keeps in `core/lib` lives in the host (`core/...`). Anything in `core/modules/*` is a plugin, with one exception: the three database driver modules (`mysql`, `pgsql`, `sqlite`). Those are needed before any module can be loaded, so they live in `core/db/dialect`.

The always-required modules (`system`, `user`, `field`, `filter`, `path_alias`) are still plugins. They are marked `required: true` and are opened at every boot.

## 4. The request pipeline

The middleware is **two-tier**; the full framework is in doc 13.

```
net/http Server
 └─ SERVER TIER (gopal.server.yaml; built-ins + middleware plugins):
      edge: recover · request_id · real_ip (reverse proxy) · access_log · metrics · limits · compression
      security: optional plugins (rate_limit, ip_filter, …)
      resolve: site.resolver = multisite plugin | built-in singlesite
      dispatch: → the resolved site's kernel
 └─ SITE TIER (per site kernel snapshot; ordered by Drupal priorities, contributed by modules via sdk):
      500 ajax-page-state · 400 format negotiation · 250 CORS / ban
      200 page cache (anonymous; before session/auth, like Drupal)
      150 bigpipe-capable writer · 100 request scope (pins Kernel snapshot, request context, language)
       50 session (lazy)
 └─ kernel handler:
      REQUEST listeners: auth (300) → inbound path processing (alias, language prefix)
                         → route match → param conversion → access check (32)
                         → maintenance mode (30) → dynamic page cache lookup (27)
      controller (registered Go func) → Result (Response | render.Element | Redirect | Ajax commands)
      VIEW: main-content renderer by _wrapper_format (html, drupal_ajax, drupal_dialog, drupal_modal, drupal_htmx)
      RESPONSE listeners: finish headers (16) → dyn-page-cache store (7) → placeholder strategies (5)
                          → BigPipe switch (3) → attachments processing (0)
      EXCEPTION listeners: 4xx/5xx by format, custom 403/404 via internal sub-request
      TERMINATE: after-send queue (automated cron, cache-collector writes, flood GC)
```

Event names and priorities are kept from Drupal. That ordering carries meaning, for example "store in the dynamic page cache before placeholders are replaced". Keeping the names and priorities lets ported modules use the same numbers.

## 5. Cross-cutting value types

These live in the SDK and are used everywhere:

- `sdk.Cacheability{Tags []string; Contexts []string; MaxAge int}` with `Merge`. It is returned with every access result, render result, URL and config read.
- `sdk.AccessResult{State Allowed|Neutral|Forbidden; Reason string; Cacheability}` with `Or` and `And`.
- `sdk.SafeHTML` (a string marked safe) and `sdk.Markup` interface. They are the equivalent of `MarkupInterface`.
- `sdk.TranslatableString` (lazy `t()`) and `sdk.Formattable` (`@`, `%`, `:` placeholders).
- `*render.Element`, a typed render-array node with ordered children and a `Props` ordered map (doc 06).
- `*sdk.Request` scope, carried in `context.Context` (`sdk.NewContext`, `sdk.FromContext`). It holds the `*http.Request`, the error being rendered and the session, and:
  - the snapshot, site and DB handle
  - the current user
  - the language
  - the route match
  - the render context stack
  - the per-request static caches (the replacement for `drupal_static`)
  - the HTML ID registry

## 6. Configuration of the host itself

`settings.php` is replaced by `sites/<site>/gopal.settings.yaml`, loaded by `site.Load()` into an immutable per-site `*site.Settings` (there is no process-wide `Settings::getInstance()`). Environment variables can override it. Keys mirror `$settings` and `$databases`:

- `hash_salt`
- `config_sync_directory`
- `trusted_host_patterns`
- `file_public_path`, `file_private_path`, `file_temp_path`
- `reverse_proxy*`
- `cache.bins.*`
- `databases.default.default.{driver,dsn,prefix}`
- `deployment_identifier`
- `modules_path` (directories scanned for module `.so` files)
- `config` overrides (the equivalent of `$config[...]`)

The Drupal importer (doc 08) writes this file from a Drupal `settings.php`, after the user confirms the values.

## 7. Concurrency rules

- The kernel snapshot and every definition in it are immutable. Mutation creates a new snapshot.
- Per-request state lives only in the `*sdk.Request` scope.
- Never use package-level mutable variables in modules. The porting procedure enforces this (doc 09 §5.1).
- Services are created lazily per snapshot with `sync.Once`. A service must be safe for concurrent use, or it must be declared `request_scoped`, in which case it is created per request.
- Placeholders and BigPipe use goroutines. Each one gets its own render context. Results merge in document order.
