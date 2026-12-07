# 09: Standard procedure for reimplementing a Drupal module in Go

Requirement R4. This is the procedure every port follows: core modules, theme PHP, test fixture modules and, later, contributed modules. It assumes the module framework in doc 03 and the test-first stage in doc 12.

**Inputs:** a Drupal module directory under `drupal-latest/core/modules/<name>`. A contributed module's source works too.
**Output:** `go-implentation/modules/<name>/`. It builds as a Go plugin (`<name>.so` plus `<name>.module.json`) and also links statically. Its ported tests pass, and it is recorded as `ported` in `project-memory.db`.

---

## Step 0: Preconditions

```sql
SELECT name, priority, status, depends_on FROM modules WHERE name = '<name>';
```

- Every module in `dependencies:` of `<name>.info.yml` has status `ported` or `verified`, except dependencies that appear only in tests.
- The host subsystems the module uses exist, at least as the Stage 1 API skeleton.
- Open a tracking issue named `port: <name>`.

## Step 1: Inventory

```bash
python3 -I design-documents/tools/inventory_module.py <name>
sqlite3 project-memory.db "SELECT kind, disposition, count(*) FROM module_artifacts WHERE module='<name>' GROUP BY 1,2"
```

The tool records every artifact in `module_artifacts`: YAML files, config, templates, assets, `hook_schema`, update hooks, hook implementations, hooks the module defines (`*.api.php`), plugins, plugin types, entity types, forms, controllers, subscribers, access checks, service classes and migrations. Tests are already tracked in `drupal_tests`.

**Read the module by hand as well:**
- `*.api.php`: the hooks it *defines*, which other modules call.
- `<name>.services.yml`: tags, priorities, decorators and `backend_overridable`.
- `src/Hook/*`: ordering attributes (`order:`, `ReorderHook`, `RemoveHook`).

Record anything the tool missed with a manual `INSERT`.

## Step 2: Classify each artifact

Set `disposition` and `go_target` for each row using this table:

| Drupal artifact | Disposition | Gopal target |
|---|---|---|
| `*.info.yml` | reuse_verbatim | Copied. Add `gopal:` keys only if needed. |
| `*.routing.yml` | reuse_verbatim | Copied. Each `_controller`, `_form`, `_title_callback` and `_custom_access` string must have a registered callable (Step 6). |
| `*.permissions.yml`, `*.links.*.yml`, `*.libraries.yml`, `*.breakpoints.yml`, `*.layouts.yml` | reuse_verbatim | Copied. Callbacks named in them are registered in Go. |
| `config/install`, `config/optional`, `config/schema` | reuse_verbatim | Copied. Must validate with Gopal's schema loader. |
| `templates/*.html.twig`, `css/`, `js/`, images, `help_topics/` | reuse_verbatim | Copied unchanged. A template that fails to render is an **engine bug** (doc 06 §3). Never edit the template. |
| `*.services.yml` services | port | `sdk.Provide` (+ tags). Parameters stay in YAML. |
| `hook_schema` | port | `db.TableSpec` in `schema.go` |
| `hook_update_N`, `post_update` | skip | Gopal versions start fresh. Equivalent data fixes go into the importer (doc 08). |
| Hook implementation (`#[Hook]` or procedural) | port | `sdk.Implement(r, <typed hook>, fn, order…)` in `hooks.go` |
| Hook definition (`*.api.php`) | port | `sdk.DefineHook[...]` in `modules/<name>/api` |
| Plugin (`src/Plugin/<Type>/X.php`) | port | `sdk.RegisterPlugin`, or a typed shortcut (`r.FieldType`, `r.Formatter`, …) |
| Plugin manager (a new plugin type) | port | `sdk.DefinePluginType` in `api` |
| Entity type | port | `r.EntityType(entity.TypeDef{…})` + base fields + handlers |
| Form, controller | port | `r.Form` / `r.Controller`, keyed by the original PHP FQCN string |
| Event subscriber | port | `sdk.Subscribe` with the same priority |
| Access check service | port | `r.AccessCheck(key, …)` |
| Middleware (`http_middleware`) | port | `r.Middleware(id, priority, …)` |
| Other service classes, helpers | port | Plain Go types in the module package |
| Procedural code in `.module`, `.inc`, `.theme`, `theme-settings.php` (kinds `proc_hook`, `preprocess`, `suggestions`, `callback`, `api_function`, `helper`, `constant`, `deprecated_shim`) | port or skip | **Follow doc 14 §5–§6.** Deprecated shims are skipped in favour of their target. Name-referenced callbacks keep their exact PHP names. |
| Any other non-PHP file (`*.component.yml`, `*.icons.yml`, fonts, images, `*.po`, …) | reuse_verbatim | Doc 14 §2 format table |
| Migrations (`migrations/`, `Plugin/migrate`) | skip | Replaced by `r.DrupalMigration` (Step 10) |
| Deprecated or BC-only code (`@deprecated`, `Legacy*`) | skip | Port it only if a non-deprecated caller needs it |

## Step 3: Port the tests first

1. `SELECT path, type, test_methods FROM drupal_tests WHERE owner='<name>' AND disposition!='skip';`
2. Port every test class following doc 12 §4, using `gopal-testport` and `testkit`.
3. Port the fixture modules those tests need, the `drupal_test_fixtures` rows for `<name>`. Each fixture goes through this same procedure, reduced to what the tests use.
4. Commit the tests while they still fail (`status = ported_failing`). **Do not start the implementation until this step is done.** The tests define "done" for every later step.

## Step 4: Scaffold

```bash
gopal-build new-module <name>     # creates the skeleton below and copies all reuse_verbatim artifacts
```

```
modules/<name>/
  <name>.info.yml  <name>.*.yml  config/  templates/  css/  js/  help_topics/   (copied verbatim)
  embed.go         //go:embed <name>.*.yml config templates css js help_topics
  module.go        New(), Register()
  api/             only if the module defines hooks, plugin types, or services other modules use
  plugin/main.go   GopalABI + GopalModule() shim (doc 03 §3)
  *_test.go  testdata/  (from Step 3)
```

## Step 5: Port the code, in this order

Each sub-step leaves the module buildable. Run `go test ./modules/<name>/...` after each one.

1. **Rules for all code:**
   - No package-level mutable state; no work in `init()`.
   - Take `context.Context` as the first argument.
   - Get the request scope through `sdk.FromContext(ctx)`.
   - Return errors; never use panics for control flow.
   - Keep user-visible strings identical, wrapped in `sdk.T("…")` so translation lookups still match.
2. **Schema** (`schema.go`): convert `hook_schema` arrays field by field. Keep table and column names.
3. **API package** (`api/`): define the hooks from `*.api.php` with precise Go signatures. Alter hooks take pointers. A hook whose PHP results are merged returns a typed value and declares its merge function. Define plugin types and the public interfaces of the module's services.
4. **Services:** port each service class. Constructor dependencies come from `sdk.Get[T](c, id)` and keep the same service IDs, so other modules and the YAML stay valid. Decorators and `backend_overridable` map to `sdk.Decorates` and `sdk.BackendOverridable`.
5. **Entity types and field types:** definitions, base fields, handlers (storage, access, view builder, list builder, forms, route provider), bundle entity type and link templates. Use the generated accessors (`go generate`) for base fields.
6. **Plugins:** one Go file per plugin, or per small group. Keep the plugin IDs and the definition keys (`admin_label`, `category`, `deriver`, …) identical, because config refers to them.
7. **Hooks:** one `sdk.Implement` per `#[Hook]`, with the same ordering options. Everything in `.module`, `.inc` and `.theme` files follows the **procedural-code process in doc 14 §5**: procedural hooks, preprocess, callbacks, API functions and deprecated shims.
8. **Controllers, forms, access checks, middleware, subscribers:** register each under its PHP name.
   - Form element arrays become `*render.Element` builders.
   - `#submit` and `#validate` callbacks become named callbacks.
   - `::method` references resolve to methods on the form type.
9. **Theme layer:** `r.ThemeHook` for each `hook_theme` entry (variables, render element, template, base hook). Preprocess functions and suggestion hooks become `sdk.Implement(r, theme.Preprocess.For(hook), fn)`.
10. **Strings and messages:** port `t()`, `formatPlural` and Messenger calls with identical source strings, placeholders and contexts.

## Step 6: Wire-up checks

```bash
gopal-build vet modules/<name>
```

This checks:
- that every callable name referenced by the module's YAML and config has a registration
- that every service ID referenced exists
- that copied files are byte-identical to the Drupal source (`--drupal drupal-latest`)
- that the invariants from doc 03 §4 hold
- that the manifest is valid

## Step 7: Build both ways and load

```bash
# static mode: add the module to internal/staticmodules, then
go test -race ./modules/<name>/... ./internal/site     # tests and the race detector (static is the default)
# plugin mode: a host with no sdk module compiled in, and the module as a plugin
gopal-build host   -tags gopal_dynamic -o gopal                    # stamps the ABI fingerprint
gopal-build module -tags gopal_dynamic modules/<name>              # → dist/modules/<name>/<name>.so + <name>.module.json
./gopal install && ./gopal module install <name> && ./gopal serve  # -plugin-dir defaults to dist/modules
./gopal module uninstall <name>                                    # drops its tables
```

The module needs `module.go` (`New`, `Register`), the `plugin/main.go` shim and a line in
`internal/staticmodules`. A plugin built with other `-tags` or `-trimpath` than its host, or
from other host sources, is refused before `plugin.Open` (doc 03 §5, §11).

The plugin-mode install must also pass on a fresh site and on a site that already has data:
- install
- uninstall (config and tables removed)
- reinstall without a restart

## Step 8: Make the tests pass

1. Iterate until every ported test for `<name>` passes in static mode.
2. Run the plugin-mode smoke subset: `testkit` can run a `Site` test against `.so` modules with `-gopal.plugins`.
3. CI updates `drupal_tests.status` to `passing`, and refreshes `expect.yaml`.

## Step 9: Differential conformance

Add the module's routes and API surfaces to the conformance corpus (doc 10 §3 and doc 11 §5):
- HTML pages, normalised as DOM
- JSON and JSON:API responses
- the DB state after writes

Diffs must be zero, or listed in `conformance/allowlist.yaml` with a reason.

## Step 10: Migration mapping

Implement `r.DrupalMigration(mapper)` for the module's tables and config (doc 08 §3):
- which source tables and config prefixes it owns
- any transformations
- verification counters

Extend the importer fixture so CI covers it.

## Step 11: Record and close

```sql
UPDATE module_artifacts SET status='done', go_target='<file:symbol>' WHERE module='<name>' AND ...;
UPDATE modules SET status='ported', go_package='gopal/modules/<name>', updated=datetime('now') WHERE name='<name>';
-- after conformance (step 9) is green:
UPDATE modules SET status='verified' WHERE name='<name>';
INSERT INTO notes(topic, body) VALUES ('port:<name>', '<deviations, allow-listed diffs, follow-ups>');
```

### Definition of done

- [ ] All `module_artifacts` rows are `done` or `skipped` with a reason.
- [ ] All non-skipped `drupal_tests` for the module are `passing`.
- [ ] `gopal-build vet` is clean, and verbatim files match Drupal.
- [ ] The plugin builds with the release fingerprint. Install, uninstall and reinstall work without a restart.
- [ ] The conformance corpus for the module shows no unexplained diffs.
- [ ] The importer maps the module's data, and the importer fixture passes.
- [ ] `project-memory.db` is updated (Step 11).
- [ ] The procedural-code checklist in doc 14 §7 is complete.

---

## Worked example: `ban`

**Inventory result** (actual output of Step 1, 17 artifacts):

| Kind | Source | Disposition | Gopal target |
|---|---|---|---|
| info, routing, permissions, links | `ban.info.yml`, `ban.routing.yml`, `ban.permissions.yml`, `ban.links.menu.yml` | reuse_verbatim | Copied |
| help_topic | `help_topics/ban.banning_ips.html.twig` | reuse_verbatim | Copied |
| services | `ban.services.yml` | port | `module.go` (keep `parameters: ban.skip_procedural_hook_scan` out; not meaningful in Go) |
| schema | `ban.install: ban_schema` | port | `schema.go` |
| service_class | `BanIpManager`, `BanIpManagerInterface` | port | `manager.go`: `IPManager` interface + SQL implementation |
| service_class | `BanMiddleware` | port | `middleware.go` |
| form | `BanAdmin`, `BanDelete` | port | `forms.go` |
| hook_impl | `BanHooks::help` | port | `hooks.go` |
| migration | 4 files | skip | `r.DrupalMigration`: table `ban_ip` copied as-is |

**Tests:** 4 classes, 6 methods (`SELECT path FROM drupal_tests WHERE owner='ban'`). They include the IP ban functional test (form submit, then a banned IP gets a 403), the kernel test for `BanIpManager`, and the middleware unit test. Port them first.

**Schema** (`schema.go`):

```go
var banIPTable = db.TableSpec{
    Name: "ban_ip", Description: "Stores banned IP addresses.",
    Fields: []db.FieldSpec{
        {Name: "iid", Type: db.Serial, Unsigned: true, NotNull: true},
        {Name: "ip", Type: db.VarcharASCII, Length: 40, NotNull: true, Default: ""},
    },
    PrimaryKey: []string{"iid"},
    Indexes:    map[string][]db.IndexCol{"ip": {{Name: "ip"}}},
}
```

**Service** (`manager.go`):

```go
type IPManager interface {
    IsBanned(ctx context.Context, ip string) (bool, error)
    FindAll(ctx context.Context) ([]Ban, error)
    BanIP(ctx context.Context, ip string) error
    UnbanIP(ctx context.Context, id int64) error
    FindByID(ctx context.Context, id int64) (string, bool, error)
}

type sqlIPManager struct{ conn *db.Conn }

func newIPManager(c *sdk.Container) (IPManager, error) {
    return &sqlIPManager{conn: sdk.Get[*db.Conn](c, "database")}, nil
}

func (m *sqlIPManager) IsBanned(ctx context.Context, ip string) (bool, error) {
    return m.conn.Select("ban_ip").Fields("iid").Where("ip", ip).Range(0, 1).Exists(ctx)
}

func (m *sqlIPManager) BanIP(ctx context.Context, ip string) error { // Drupal: merge('ban_ip')->key('ip', $ip)
    return m.conn.Merge("ban_ip").Key("ip", ip).Execute(ctx)
}
// … UnbanIP, FindAll, FindByID
```

**Middleware** (`middleware.go`). The message text and the 403 status match Drupal:

```go
func newMiddleware(c *sdk.Container) sdk.Middleware {
    mgr := sdk.Get[IPManager](c, "ban.ip_manager")
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ip := sdk.ClientIP(r) // honours reverse_proxy settings like Request::getClientIp()
            if banned, err := mgr.IsBanned(r.Context(), ip); err == nil && banned {
                w.Header().Set("Content-Type", "text/html; charset=UTF-8")
                w.WriteHeader(http.StatusForbidden)
                io.WriteString(w, sdk.Format("@ip has been banned", sdk.Args{"@ip": ip}).String())
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

**Registration** (`module.go`). This mirrors `ban.services.yml`, with the middleware at priority 250, before the page cache. As built (2026-12-06), abridged; the constructors are closures that look their dependencies up with `sdk.Get`:

```go
func (m *Module) Register(r *sdk.Registrar) error {
    r.Schema("ban_ip", Schema()["ban_ip"])                           // Schema API array
    sdk.Provide(r, "ban.ip_manager", newIPManager, sdk.BackendOverridable())
    r.Middleware("ban.middleware", 250, newMiddleware)               // returns func(http.Handler) http.Handler
    r.Form(`\Drupal\ban\Form\BanAdmin`, newBanAdminForm)             // returns any (a form.Form)
    r.Form(`\Drupal\ban\Form\BanDelete`, newBanDeleteForm)
    sdk.Implement(r, help.Hook, helpText)                            // url_generator looked up at call time
    return nil
}
```

`r.DrupalMigration` is not built yet (Step 10). **Status:** `ban` builds and runs both ways. Its static tests are `internal/site/ban_test.go` and `modules/ban`. The plugin-mode test, `internal/site/plugintest`, builds `ban.so`, installs it, runs the same checks against the plugin-loaded site, and uninstalls and reinstalls it without a restart.

**Forms** (`forms.go`). `BanAdmin` builds a textfield `ip` (default from the route parameter `default_ip`), a submit button and a table of bans. `validateForm` checks the following, with Drupal's exact messages:
- IP syntax (`net.ParseIP`)
- not already banned
- not your own IP

`submitForm` calls `BanIP`, adds the status message `The IP address %ip has been banned.`, and redirects to `ban.admin_page`. `BanDelete` is a confirm form.

**Close:** Steps 6–11. `ban` is the recommended **pilot port**. It exercises schema, services, middleware, routing with forms, permissions, menu links, help, the importer, and the plugin build and load cycle in under 600 lines of Drupal PHP.

---

## Appendix: porting theme PHP (`*.theme`, `src/Hook` in themes)

Themes follow the same steps, with these differences:

- **Templates, CSS, JS, `*.info.yml`, `*.libraries.yml`, `*.breakpoints.yml` and `components/`** are always reuse_verbatim. A theme with no PHP needs no Go package at all (doc 03 §10).
- **Theme PHP typically contains:**
  - preprocess functions (`THEME_preprocess_HOOK`, or `#[Hook('preprocess_HOOK')]` in `src/Hook`)
  - `theme_suggestions_HOOK_alter`
  - `form_alter` / `form_FORM_ID_alter`
  - `library_info_alter`, `page_attachments_alter`, `element_info_alter`
  - `theme-settings.php` (the settings form)
  - pre-render callbacks (`ClaroPreRender`)
- **Mapping:** each becomes `sdk.Implement(r, theme.Preprocess.For("<hook>"), fn)` or the matching typed hook. The function receives `*theme.Variables`, an ordered map with typed helpers: `Attr("attributes")`, `Set`, `Get`, `Element("content")`.
- **Verification:** render the theme's pages on the conformance site and compare the DOM with the PHP site. Preprocess bugs show up as attribute and class diffs.
- **Order:** stable9, then claro (needed for the admin interface, M-A), then olivero (front end, M-F). default_admin is not ported.
