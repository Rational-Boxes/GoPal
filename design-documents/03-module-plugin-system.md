# 03: The module system built on Go plugins

Requirement R3: Drupal modules are reimplemented as Go plugins loaded with the standard library `plugin` package. This document is the central design. Doc 09 turns it into a step-by-step porting procedure. §11 records what has been built so far and where it departs from this design.

## 1. What the stdlib `plugin` package gives us, and what it costs

| Property of `plugin` | Consequence for Gopal |
|---|---|
| Works only on Linux, FreeBSD and macOS, and requires cgo (`CGO_ENABLED=1`) | Production targets are Linux and macOS. Windows uses the static-link build (§8). Build images need a C toolchain. |
| The host and **every** plugin must use exactly the same Go toolchain version, build tags and relevant flags. Every package they share must be built from identical source. Otherwise `plugin.Open` fails with "plugin was built with a different version of package X", or the process crashes later. | Builds go in **lock-step**. A Gopal release is a toolchain, a dependency lock and a host build together. Modules are built against one exact release. `gopal-build` enforces this (§5). |
| The plugin's package must be `main`. Only exported package-level symbols can be looked up. | Each module is an ordinary library package (`gopal/modules/node`) plus a 5-line `plugin/main.go` shim that exports the entry symbols (§3). |
| `init()` runs once, the first time the plugin is opened. A plugin can never be closed or unloaded. | "Uninstall" removes the module from the kernel snapshot. Its code stays in memory until the process restarts. Modules must do no work in `init()`. |
| Opening the same path again returns the same handle. Opening a *rebuilt* plugin with the same plugin path fails with "plugin already loaded". | **Upgrading a module's code needs a process restart.** Gopal supports graceful restarts (§7). Enabling, disabling and re-enabling a module that is already loaded need no restart. |
| Types are shared by package identity. If modules A and B both import package `X`, the runtime loads `X` once. | Hosts and modules exchange real Go types and interfaces with no RPC or serialization. Modules can expose APIs to each other through small `api` subpackages (§6). |
| No isolation: a plugin runs in the host's address space. | A panic inside a module is recovered at each host→module call site and becomes an error that is logged. A fatal runtime error, such as a concurrent map write, kills the process. Only load trusted, signed `.so` files (§9). |
| The race detector and debuggers work poorly across plugin boundaries. | Development and CI run the **static-link build**. Plugin mode is for packaging and production (§8). |

**Spike A confirmed all of the above** on darwin/arm64, linux/arm64 and linux/amd64 (emulated) with go1.27.4: 23/23 checks on each. Results are in [`go-implentation/spikes/plugin-abi/RESULTS.md`](../go-implentation/spikes/plugin-abi/RESULTS.md). It also found two behaviours that the loader must handle (§5, steps 0 and 7):

- **A file replaced at the same path is a silent stale load.** `plugin.Open` caches by path, so it returns the old code with no error.
- **One path per module per process.** A second path, even for a byte-identical copy, fails with `plugin already loaded`.

Each plugin also carries about 4–5 MB of runtime and type data, so disk use is several hundred MB for all of core.

## 2. Concepts

- **Module:** the Go port of one Drupal module, with the same machine name (`node`, `taxonomy`). It is shipped as one `.so` file plus a sidecar manifest.
- **Host:** the `gopal` binary. It contains `sdk/` and all of `core/`. It owns the loader, the kernel snapshot builder and every core subsystem.
- **SDK:** the `gopal/sdk` package, the registration API and shared value types. In practice the *ABI surface* is every host package that a module imports (`gopal/sdk`, `gopal/core/entity`, `gopal/core/render`, …). That is why lock-step builds are mandatory, not just a good idea.
- **Kernel snapshot:** the immutable result of running `Register()` for every enabled module on top of the host's own registrations (doc 02 §2).

## 3. Anatomy of a module

```
modules/ban/
  ban.info.yml                    copied from Drupal (+ optional gopal: keys)
  ban.routing.yml                 copied verbatim
  ban.services.yml                parameters only (services are registered in Go)
  ban.permissions.yml             copied verbatim
  ban.links.menu.yml              copied verbatim
  config/{install,optional,schema}/  copied verbatim
  templates/  css/  js/  help_topics/  copied verbatim
  embed.go                        //go:embed of all the above → fs.FS
  module.go                       package ban: New() sdk.Module, Register()
  schema.go  manager.go  middleware.go  forms.go  hooks.go   ported logic
  api/                            (optional) types other modules may import
  plugin/main.go                  package main shim (below)
  ban_test.go  testdata/  conformance/
```

`plugin/main.go`. This file is identical for every module apart from the import:

```go
package main

import (
    "gopal/modules/ban"
    "gopal/sdk"
)

// Stamped by gopal-build via -ldflags "-X main.GopalABI=<fingerprint>".
var GopalABI string

// GopalModule is the single entry point the host looks up.
func GopalModule() sdk.Module { return ban.New() }
```

`module.go`:

```go
package ban

type Module struct{ sdk.BaseModule }

func New() sdk.Module { return &Module{sdk.BaseModule{ModName: "ban", Files: files}} } // files = embedded FS

func (m *Module) Register(r *sdk.Registrar) error {
    r.Schema(banIPTable)                                           // hook_schema
    sdk.Provide(r, "ban.ip_manager", newIPManager,                 // ban.services.yml
        sdk.BackendOverridable(), sdk.As[IPManager]())
    r.Middleware("ban.middleware", 250, newMiddleware)             // tag http_middleware, priority 250
    r.Form(`\Drupal\ban\Form\BanAdmin`, newBanAdminForm)           // _form: strings in ban.routing.yml
    r.Form(`\Drupal\ban\Form\BanDelete`, newBanDeleteForm)
    sdk.Implement(r, system.HookHelp, help)                        // #[Hook('help')]
    return nil
}
```

The host reads every YAML file it understands from the module's embedded FS on its own. Modules register code only, never data that a YAML file already declares.

## 4. Registration API: `gopal/sdk`

A Go interface cannot have generic methods. So typed registration uses package-level generic functions that take a `*sdk.Registrar`. Untyped registration uses ordinary methods.

| Drupal mechanism | Gopal registration | Notes |
|---|---|---|
| `*.services.yml` service | `sdk.Provide[T](r, id, ctor, opts...)` | Options: `Tag(name, prio)`, `As[I]()` (interface alias), `Decorates(id)`, `BackendOverridable()`, `RequestScoped()`, `Lazy()` (the default). Look up with `sdk.Get[T](c, id)` and `sdk.Tagged[T](c, tag)`. |
| Service parameters | `ban.services.yml` `parameters:` read from the FS | `sdk.Param[T](c, name)` |
| `#[Hook]` / procedural hook | `sdk.Implement[F](r, hook, fn, order...)` | `hook` is a typed `sdk.Hook[F]` that the defining package declares. Ordering options: `First()`, `Last()`, `Before(mods...)`, `After(mods...)`. Also `sdk.ReorderHook` and `sdk.RemoveHook`. |
| Dynamic hook names (`form_FORM_ID_alter`, `preprocess_HOOK`, `ENTITY_TYPE_presave`) | `form.HookAlter.For("user_login_form")` | One signature, keyed by suffix |
| Defining a new hook (`*.api.php`) | `var HookX = sdk.DefineHook[func(ctx, …)]("x")` in the module's `api` package | Other modules import `api` to implement it |
| Event subscriber | `sdk.Subscribe[E](r, priority, fn)` | Kernel events use the same names and priorities as Drupal |
| Middleware (`http_middleware`) | `r.Middleware(mw.Definition{Tier: mw.Site, ID, Priority, …})` | Site tier with Drupal priorities, plus before/after constraints, matchers, capabilities and interception helpers (doc 13 §2). Server-tier middleware is a separate plugin kind (doc 13 §4). |
| `_controller`, `_form`, `_title_callback`, `#lazy_builder`, `#pre_render`, `#submit`, `#ajax.callback` | `r.Controller(name, fn)`, `r.Form(name, factory)`, `r.Callback(name, fn)` | **The name is the original PHP string**, so copied YAML and config keep working |
| Route requirement checker (`access_check` tag) | `r.AccessCheck("_ban_custom", checker)` | |
| Param converter, path processor, route subscriber (alter) | `r.ParamConverter`, `r.PathProcessor(Inbound\|Outbound, prio, p)`, `sdk.Subscribe[routing.AlterEvent]` | |
| Entity type (`#[ContentEntityType]`) | `r.EntityType(entity.TypeDef{…})` | Handlers are constructor funcs |
| Field type, widget, formatter | `r.FieldType`, `r.Widget`, `r.Formatter` | |
| Other plugin types (block, condition, filter, views handlers…) | `sdk.RegisterPlugin[P](r, "block", def, factory)` | Derivers: `def.Deriver = func(ctx) []Def` |
| A new plugin type (plugin manager) | `sdk.DefinePluginType[P](r, id, opts)` | Alter hook and cache handled by host |
| `hook_schema` | `r.Schema(db.TableSpec…)` | |
| `hook_update_N` / post_update | `r.Update(n, fn)` / `r.PostUpdate(name, fn)` | Numbering starts fresh in Gopal (doc 09 §4.11) |
| `permission_callbacks` | `r.PermissionCallback(name, fn)` | Static permissions come from YAML |
| `hook_theme`, preprocess, suggestions | `r.ThemeHook(name, def)`, `sdk.Implement(r, theme.Preprocess.For("node"), fn)` | |
| Queue worker, cron, mail, config action | `r.QueueWorker`, `sdk.Implement(r, sdk.HookCron, fn)`, `r.Mail(key, fn)`, `r.ConfigAction` | Built: `r.QueueWorker` and `sdk.HookCron` (§11) |
| Migration from Drupal | `r.DrupalMigration(mapper)` | Doc 08 |

**Dispatch and safety.** The host invokes implementations with `hook.Each(ctx, func(fn F) error)`. It wraps every call in `recover()`. A panic is turned into an error that names the module.

**Invariants every module must follow.** These are checked by `gopal-build vet`.

1. No package-level mutable state. Keep it in services, or in the request scope from `sdk.FromContext(ctx)`.
2. No work in `init()`.
3. No bare `go` statements. Start goroutines only through `sdk.Go(ctx, fn)` (request-bound) or `r.Background(fn)` (cancelled when the snapshot is swapped out). Both wrap `recover`. A panic in an unwrapped module goroutine kills the whole process (Spike A, E3d).
4. Do not import another module's non-`api` package.

## 5. Build pipeline and ABI fingerprint (`gopal-build`)

```
gopal-build release      → builds host + all in-repo modules (plugins + manifests) into dist/
gopal-build module DIR   → builds one module against an installed Gopal release
gopal-build vet DIR      → module invariants (§4), unchanged-YAML check, manifest lint
gopal-build static       → single static binary with chosen modules linked in (§8)
```

1. **Pinned toolchain.** The Go version comes from the `toolchain` line in `go.mod`. Builds run inside `gopal/builder:<release>` (an OCI image), or on a host whose `go version` matches exactly.
2. **One dependency graph.** Every module is built inside a `go.work` that contains the host module.
   - `gopal-build` compares `go list -m all` for the module build with the host's recorded list. **Any shared dependency at a different version fails the build** with a readable message.
   - Without this check, Go's minimal version selection could silently raise a version that the host also uses.
3. **Fingerprint.** `sha256(go version, GOOS/GOARCH, build tags, -trimpath, gcflags, host module list with versions, content hash of the host's Go sources)`.
   - It is written into the host binary.
   - It is stamped into each plugin as `main.GopalABI`.
   - It is written into the sidecar manifest.
4. **Manifest** `ban.module.json`:

```json
{ "name": "ban", "version": "1.0.0", "drupal_equivalent": "ban@11.4.14",
  "abi": "sha256:…", "sdk_api": "1.0", "go": "go1.xx.y", "goos": "linux", "goarch": "amd64",
  "dependencies": [], "required": false, "signature": "ed25519:…" }
```

**Loader sequence.** This is in `core/ext/loader.go`.

1. Read the manifest.
2. Compare `abi` with the host's fingerprint. On a mismatch, refuse with an actionable error. Never call `plugin.Open` on a mismatched file, because a bad open can leave the process half-initialised.
3. Verify the signature if `module_signing` is on.
4. `plugin.Open`.
5. Look up `GopalABI` and compare it again, in case the manifest is stale.
6. Look up `GopalModule` and assert its type is `func() sdk.Module`.
7. Keep the handle in a process-wide table, keyed by module name. Record the file's canonical path and identity (device, inode, size, mtime, sha256).

Before reusing a cached handle (re-enable), the loader **re-checks the file identity** (step 0). If the file has changed on disk, it refuses with "module upgraded on disk: restart required". This rule exists because `plugin.Open` would silently return the old code (Spike A, E5d). The loader also never opens a module from a second path in one process (E5a/b).

## 6. Modules depending on modules

- Dependencies are declared as in Drupal (`dependencies: [drupal:text]` in `info.yml`). The host resolves them with a topological sort and loads `.so` files in dependency order.
- Cross-module Go APIs live in `modules/<name>/api`. Examples: the hook definitions `node.HookGrants` and `node.HookAccessRecords`, and the interfaces `taxonomy.TermStorage` and `file.UsageBackend`. A dependent module imports that package.
  - The `api` package ends up compiled into both `.so` files. Lock-step builds guarantee the two copies are identical, so the runtime treats them as one package.
- Keep `api` packages small. Every change to one changes the ABI fingerprint for the whole release.
- Optional integrations follow Drupal's "if module X is enabled" pattern. Write them as `sdk.Implement` calls on hooks defined in an `api` package. They run only when the defining module is enabled. Importing an `api` package does not load its module.

## 7. Lifecycle

| Operation | What happens | Restart needed? |
|---|---|---|
| Discover | Scan each configured `modules_path` for `*/<name>.module.json`. Parse the embedded or sidecar `info.yml`. Compute compatibility and dependencies. | No |
| **Install** (enable) | (1) Resolve dependencies and check each ABI. (2) Open the `.so` files in order. (3) Build a candidate snapshot that includes the modules. (4) In one transaction, where the dialect supports transactional DDL:<br>- `module_preinstall` hook<br>- create the tables from `r.Schema`<br>- install entity types and field storage<br>- install `config/install`, then the `config/optional` items whose dependencies are met<br>- record the schema version<br>- the `install` hook<br>(5) Write `core.extension` and swap in the new snapshot. (6) The `modules_installed` hook runs. | No |
| **Uninstall** | Run the uninstall validators. Then the `uninstall` hook. Delete config owned by the module and cascade dependent config. Drop its tables and fields. Swap in a snapshot without the module. The code stays mapped in memory. | No |
| **Upgrade** (new `.so` for an existing module) | Stage the new files. Restart gracefully, using release directories and a `current` link:

1. A new process inherits the listening socket. This can be stdlib fd passing, as proven in Spike A E6, or systemd socket activation or `cloudflare/tableflip`.
2. It boots with the new code, runs pending `r.Update` and `r.PostUpdate` (`gopal updb`), and signals ready.
3. The old process then drains in-flight requests.

**If the new process cannot boot, the old one keeps serving** (automatic rollback, E6b). Spike A measured 0 failed requests out of 250 during the switch. | **Yes** |
| Host upgrade | Every module must be rebuilt for the new fingerprint. A Gopal release ships rebuilt core modules. Contributed modules need a rebuild against it. | Yes |

**Several nodes.** `core.extension` and a `kernel_generation` counter in `key_value` are the single source of truth. Each node polls the counter, or receives a notification through the cache-tag channel. It then rebuilds its snapshot from the DB state. All nodes must have the same `.so` files on disk, for example from the same container image or a shared read-only volume.

## 8. Static-link mode

The same module packages can also be linked straight into the host:

```
gopal-build static --modules=system,user,node,…   # generates core/ext/static_gen.go (build tag gopal_static)
```

`static_gen.go` calls `ext.RegisterStatic("node", node.New)` for each module. When the loader resolves a module that has a static registration, it skips `plugin.Open`. Everything else is identical: the same `Register()`, the same snapshot and the same lifecycle except upgrades.

Static mode is used for:
- unit and integration tests, and the race detector
- debugging
- Windows
- single-file distribution

CI must build and test **both** modes.

## 9. Security

- A `.so` file is native code running with the full privileges of the host process.
- Load only from the configured `modules_path` directories. The host refuses group- or world-writable files and directories.
- Optionally, enforce ed25519 signatures in manifests against `trusted_module_keys` in settings.
- Unlike Drupal, Gopal never offers an "upload and enable a module from the browser" feature. Installing a module means putting files on disk, then installing it from the CLI or the admin UI.

## 10. Themes

A theme that contains only Twig, YAML and assets needs **no Go code and no `.so` file**. The host loads it straight from its directory (doc 06).

A theme with PHP logic (`*.theme` file, `src/Hook`, theme settings form) gets the same layout as a module: a library package plus a `plugin/main.go` shim. It registers preprocess functions, suggestion alters and a settings form. Claro (admin) and Olivero (front end) are ported this way. `default_admin` is not ported.

## 11. What is built (Stage 2, pilot module `ban`, 2026-12-06)

`ban` runs end to end in both modes. What exists, and where it departs from §3–§8:

**SDK (`go-implentation/sdk/module.go`).**

| Built | Departure from §4 |
|---|---|
| `sdk.Module` (`Name()`, `Path()`, `Register(*sdk.Registrar) error`), `sdk.BaseModule{ModName, ModPath}` | `Path()` is the module's directory **in the Drupal checkout**. The host reads the module's YAML from there, like the host modules' YAML, so there is no `embed.go` and no `Files` FS yet. |
| `sdk.Provide[T](r, id, ctor func(*Container) (T, error), opts...)`, options `Tag(name, prio)` and `BackendOverridable()`; `sdk.Get[T](c, id) (T, error)` | `Get` returns an error instead of panicking. All services are lazy; `As`, `Decorates`, `RequestScoped`, `Tagged`, `Param` are not built. The host's own services in the container: `database` (`*db.Connection`), `logger` (`*slog.Logger`), `url_generator` (`*routing.Generator`), and since cron `state`, `config.factory` (`*config.Factory`), `date.formatter` and `cron` (`cron.Interface`). |
| `r.Middleware(id, priority, factory)` | The doc 09 shape, not `mw.Definition` (doc 13). The factory returns `func(http.Handler) http.Handler`; the host orders by priority, then ID. |
| `r.Form(phpClass, factory)` | The factory returns `any`, which the host checks is a `form.Form`: `core/form` imports `sdk`, so `sdk` cannot name the type. A leading `\` in the class name is ignored, as in `_form`. |
| `sdk.DefineHook[F](name)`, `sdk.Implement(r, hook, fn)`, `sdk.Implementations(regs, hook)` | No ordering options yet. `help.Hook` (hook_help) is declared in `modules/help`, a host module, not in an `api` package. |
| `r.Schema(table, spec)` | `spec` is Drupal's Schema API array (`*phparray.Array`), what `core/db`'s `CreateTable` takes, not a `db.TableSpec`. |
| Permissions | Read by the host from `<name>.permissions.yml` (`site.Permissions`); no `r.PermissionCallback` yet. |
| `sdk.DefineEvent[E](name)`, `sdk.Subscribe(r, ev, id, priority, fn)`, `sdk.Subscribers(regs, ev)` (`sdk/events.go`, 2026-12-07) | The event is a typed value that the dispatching package declares (`eventsubscriber.KernelTerminate`), not a type parameter alone; `id` is Drupal's `service:method`. Listeners run by priority, then in module order. The host dispatches kernel.terminate after the response is sent (`automated_cron`). |
| `sdk.HookCron` (`sdk/cron.go`), `r.QueueWorker(definition, factory, deriver)` | hook_cron() is declared in `sdk`, not as `system.HookCron`: the host's `core/cron` runs it, and `modules/system` is a host module that sdk modules cannot import. The queue worker factory returns `any`, which the host checks is a `queue.Worker`. |
| `form.AlterHook(hook)` (`core/form/alter_hook.go`) | hook_form_alter(), hook_form_BASE_FORM_ID_alter() and hook_form_FORM_ID_alter() as one sdk hook per name: `form.AlterHook("form_system_cron_settings")` is `form_system_cron_settings_alter`. The host calls each module's implementations in module order. |
| `r.Container()`, `sdk.Recover(module, &err)`, `*sdk.PanicError` | A hook implementation keeps the container and looks services up when it runs. The host wraps `Register`, service constructors, form and middleware factories and hook calls in `Recover`. |

Routes and local tasks come from `<name>.routing.yml` and `<name>.links.task.yml` in `Path()`, as §3 says.

**Host (`internal/site/modules.go`, `internal/site/extensions.go`, `core/ext`, `core/extension`).**
- The module set is the host's own modules plus the installed sdk modules. The host's own are `system`, `user`, `block`, `help`, `path_alias` and `pgsql` (the database driver module, as Drupal has it); they are still wired by hand.
- **`core.extension` is the source of truth** (2026-12-07). It is written by `core/extension`'s `ModuleInstaller` and `ThemeInstaller`, ported from Drupal, with the module list sorted by `module_config_sort()` (weight, then name). A new site (`site.InstallWith`) runs what Drupal's installer runs without a profile: core's default configuration, then the `pgsql` driver module, `system`, the required modules, and `site.DefaultModules` with their dependencies, then Claro as both default and admin theme. The resulting `core.extension` has the same shape as the reference site's: `_core`, then `module`, then `theme`, no `profile` key, and the same `default_config_hash`.
- **Migration:** a site that still has the legacy `state` key `gopal.module_list` (a JSON list) and no `core.extension` is installed with that list. Its existing tables are kept, and the key is deleted. `site.EnabledModules` reads `core.extension` and falls back to the legacy key.
- Lists: `extension.list.module` (`ModuleList`), `extension.list.theme`, `extension.list.theme_engine` and `extension.list.profile` over the Drupal checkout. The module list holds only the modules Gopal can run: the host's, the compiled-in ones and the plugin directory's manifests. The theme list holds every theme in the checkout; Gopal still renders Claro.
- An installed sdk module is resolved **static first** (`ext.Static`, §8), then from the plugin directory (`ext.Load`). `site.New` runs every `Register`, checks that the registered tables exist, then builds routing, blocks, assets, forms, middleware and the help hooks from the registrations.
- `ext.Load` follows the §5 loader sequence: steps 0–2 and 4–7, plus the §9 refusal of group- or world-writable files. It keeps one handle per module and re-checks the file identity (inode, size, mtime, sha256) before reuse. Step 3 (signatures) is not built.
- A host without a stamped fingerprint (`buildinfo.ABI` = `unset`, so any `go build`/`go run`) loads no plugins. On platforms without plugin support (no cgo, Windows), `ext.PluginsSupported` is false and `Load` refuses.
- **Plugin layout:** `<plugin-dir>/<name>/<name>.so` and `<name>.module.json` (the default `-plugin-dir` is `dist/modules`).
- **Server-tier middleware plugins** (doc 13 §4, §7) share the loader: `ext.LoadMiddleware` runs the same sequence and looks up `GopalMiddleware() []mw.Definition`; `ext.RegisterStaticMiddleware` is their static registry. Their manifest has `"kind": "middleware"` (a module's has none, or `"module"`), and each loader refuses the other kind before `plugin.Open`. `gopal-build middleware DIR` builds one.

**Lifecycle (`core/extension/module_installer.go`, `theme_installer.go`).** Both installers follow Drupal step for step:
- Dependency resolution through `component/graph`, with `ModuleDependencyMessageTrait`'s messages.
- Name length and reserved names, obsolete and missing extensions.
- `ConfigInstaller::checkConfigurationToInstall` (pre-existing config, unmet dependencies).
- The `module_preinstall`, `install`, `modules_installed`, `module_preuninstall`, `uninstall` and `modules_uninstalled` hooks, as sdk hooks (`sdk/install_hooks.go`).
- `r.Schema` tables, the schema version in `key_value` (`system.schema`), and `config/install` and `config/optional` through `ConfigInstaller`, uninstall through `ConfigManager`.
- Router and menu rebuilds, and cache flushes.
- Uninstall validators: required modules, modules required by themes, the database driver, and a Gopal-only validator that refuses the host modules (`block`, `help`: "The @module module is part of the Gopal host").
- The CLI is `gopal module list|install|uninstall NAME` and `gopal theme list|install|uninstall NAME`. A config import (un)installs through the same installers. The importer's earlier adapts for this are removed.
- **Not built:**
  - entity type and field storage installation (decision 10) and cache bin removal;
  - kernel snapshot swapping: a running `gopal serve` picks up an install or uninstall only when it restarts;
  - one transaction around install;
  - `kernel_generation` for several nodes;
  - graceful restart (E6);
  - the container rebuild between install groups: the module handler and the extension lists are reset instead.

**Static mode.**
- `internal/staticmodules` registers the compiled-in sdk modules with `ext.RegisterStatic` from its `init`. It is hand-written; gopal-build does not generate it yet.
- `cmd/gopal` imports it **by default**: `cmd/gopal/static_modules.go` has the tag `!gopal_dynamic`. This inverts §8's opt-in `gopal_static` tag, so that `go build`, `go test` and the race detector stay static.
- `-tags gopal_dynamic` builds a host with no sdk module inside: every one is then loaded as a plugin.
- `internal/site` itself imports no sdk module. Its tests get `ban` through a blank import of `internal/staticmodules`.

**`gopal-build` (`cmd/gopal-build`, `internal/gopalbuild`).**
- `host [-o FILE]` builds `cmd/gopal` with `buildinfo.ABI` stamped.
- `module [-o DIR] modules/<name>` builds `modules/<name>/plugin` with `-buildmode=plugin`, stamps `main.GopalABI` and writes the manifest.
- `abi` prints the fingerprint.
- Flags shared by all three: `-tags`, `-trimpath` (default on), `-version`.
- **The fingerprint** is sha256 over:
  - `go env GOVERSION GOOS GOARCH`;
  - the tags and `-trimpath`;
  - `go list -m all`;
  - the sha256 of every Go file of this Go module that the host packages link (`go list -deps ./cmd/gopal` with the tags).
- A dynamic host does not link `ban`, so editing `ban` needs no host rebuild. Editing anything the host links changes the fingerprint. A shared dependency at another version changes `go list -m all`; there is no separate comparison step.
- `release`, `static`, `vet` and `new-module` are not built.

**Spike A caveats, as they apply here.**
- The host and its plugins must be built with the same toolchain, the same `-tags` and `-trimpath`, and the same sources and module versions. All of these are in the fingerprint; the manifest check refuses a mismatch before `plugin.Open`.
- cgo is required (`CGO_ENABLED=1`; gopal-build sets it).
- `ban.so` is about 16 MB on darwin/arm64 with `-trimpath` (Spike A's trivial module was 4 MB), because it carries its own copy of every core package it uses.
- A plugin cannot be unloaded, so uninstalling `ban` leaves its code mapped. Replacing `ban.so` on disk after it was opened is refused with "module upgraded on disk: restart required".
- `-race` and `-cover` test binaries cannot load plugins that were built without them.

**End-to-end test (`internal/site/plugintest`).**
- `TestBanAsPlugin` uses the test binary as the host. That binary links no sdk module.
- It builds `ban` as a plugin into a temporary directory. The fingerprint covers `./internal/site`, and the build has no `-trimpath`, because `go test` builds the host that way.
- It installs `ban` on a fresh site, serves the site with `ban` loaded from the `.so`, and runs the same checks as the static tests (`internal/site/sitetest`): admin pages byte-identical to Drupal's, ban and unban through the forms, the banned client's 403. It uninstalls and reinstalls the module between checks without a restart.
- It skips with a reason without plugin support, under `-race`, `-cover` or `-short`, and without the `go` command.
