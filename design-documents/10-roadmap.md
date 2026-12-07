# 10: Roadmap, verification, risks and open questions

## 1. Stages

Each stage has exit criteria. Durations are deliberately not estimated yet. Stage 1 measures the real test-porting and implementation rate (doc 12 §7), and the plan is re-baselined from that measurement.

### Stage 0: Groundwork and risk spikes

- **Site inventory of target headless sites:** enabled modules, contrib versions, recorded API traffic (§1a step 1).
- Install the pinned Go toolchain and the builder image. **Done 2026-12-05:** go1.27.4 is installed and pinned. Linux builds use `golang:1.27.4-bookworm` until a Gopal builder image exists.
- Repository skeleton (`go-implentation/`, `go.work`, CI).
- A PHP 8.3 + Composer reference environment with Drupal 11.4.14 and `drupal/core-dev`, able to run the original PHPUnit suite and serve the reference site. **Done 2026-12-05:** `reference-env/` (Docker), on PHP 8.4, because the official 11.4.14 images offer 8.4 and 8.5, plus PostgreSQL 16. PHPUnit runs against PostgreSQL: `ban` kernel tests, 3 tests and 18 assertions, pass.
- Repository skeleton: **done** (`go-implentation/go.mod` + `go.work`, `cmd/gopal`, CI in `.github/workflows/ci.yml`).
- **Spike A, plugins:**
  - host plus two `.so` modules that share an `api` package, on Linux amd64/arm64 and macOS arm64
  - deliberately mismatched builds, to confirm the manifest check catches them before `plugin.Open`
  - a panic inside a plugin, recovered
  - enable, disable and re-enable without a restart
  - a graceful restart that upgrades a module
  - **Status: green on 2026-12-05** (darwin/arm64, linux/arm64, linux/amd64 emulated; 23/23 checks each). See `go-implentation/spikes/plugin-abi/RESULTS.md`; the findings are folded into doc 03 §1, §4 and §5.
- **Spike B, Twig:** run the Twig fixtures and 50 representative Drupal templates on a `stick` fork and on `Zahgon/Twig`. Choose a base.
  - **Status 2026-12-05:** fixtures and the syntax of all 942 core Twig files measured. Zahgon/Twig is proposed as the base (97% against 22%; see `go-implentation/spikes/twig/RESULTS.md`). Rendering 50 templates needs the Drupal extension, so it moves to Stage 3.
- **Spike C, headless:** hand-port one JSON:API GET (`/jsonapi/node/article/{uuid}`) on a minimal kernel and compare it byte for byte with Drupal. This validates the doc 11 approach early.
  - **Status: green on 2026-12-05.** 13/14 probe requests are byte-identical, and the remaining one is a router gap. See `go-implentation/spikes/jsonapi/RESULTS.md`; the rules are folded into doc 11 §3.

**Exit:** all three spikes are green or have documented mitigations. The decisions in the project DB move from `proposed` to `accepted` or `rejected`.

### Stage 1: Test port (owner requirement; doc 12)

- `testkit`, `gopal-testport`, and the API skeleton (compiling stubs) for every subsystem the ported tests touch.
- Port the test groups in order: Component, core foundations, entity/field/typed data, then the headless API set. Then Render and Form.
- Triage all remaining classes. Port fixture modules as needed.
- The **format corpus test** (doc 14 §3): every non-PHP file in Drupal core parses through its Gopal consumer, and config round-trips byte-identically.

**Exit:** doc 12 §5 criteria. An expected-failure list exists, and the "red → green" dashboard comes from `drupal_tests.status`.

**Status on 2026-12-05 (Stage 1 in progress):**
- **Done:**
  - the unit-test layer of `testkit` (cases, args, `assert`, `phparray`-backed PHP arrays);
  - `gopal-testport` (with a provider interpreter) and `gopal-testgate`, and the expected-failure list `testkit/expect.yaml`, gated in CI;
  - group 1, Component, **fully translated**: 48 generated classes with 1,475 tests and data sets, every name matching PHPUnit's own list, against API skeletons in `component/`. 36 classes are triaged `skip` and 7 `replace`. All translations await human review;
  - the first implementation written against ported tests, `datetime.Time`;
  - group 2, core foundations, started with its unit tests: Flood, Lock, Queue, Password and State translated and implemented (Password checked against PHP's `password_hash()`), 11 of 12 Cache classes, the cache contexts manager and nine cache contexts (on the first `sdk.Request`); State runs on the cache collector. 97 classes are green (including `CryptTest`, `YamlTest`, `JsonTest`, `SettingsTest`, `FileSecurityTest`, the three Render component classes, and every Config class outside `Config/Entity`, 18 of 24: storages, dependency manager, storage comparer, config objects and factory, type resolver, checkpoints, install storage and config action attributes). `Core/Extension` has started: `DependencyTest`, `ExtensionVersionTest`, `InfoParserUnitTest`, `RequirementSeverityTest`, `ExtensionSerializationTest`, `ExtensionDiscoveryTest`, `ExtensionListTest`, `ThemeExtensionListTest`, `ModuleHandlerTest`, `ThemeHandlerTest`, the two uninstall validators, the Core/StringTranslation tests, six of the seven Core/Database unit test classes (the query builder's `Condition` and `Select`, URL conversion, the driver list, statement events; `ConnectionTest` is green; the pgsql `Schema` is ported and checked against Drupal on 101 schema operations; transactions with savepoints are ported and checked against Drupal on 27 scenarios covering every case of its transaction kernel test; queries run on PostgreSQL through the pgx client, checked against Drupal on 90 queries, and tests get throwaway databases from `testkit/pgtest`; the write queries (Insert, Update, Delete, Truncate, Upsert, Merge) are ported and checked against Drupal on 135 steps, and the first ten Database kernel test classes, the write queries' own and `TransactionTest`, run green on a database-only kernel harness in `core/db/kernel`) and the Version component's `ConstraintTest` pass.
- **Next:**
  - human review of the Component translations;
  - the rest of group 2's unit tests, continuing with the remaining Stage 1 group 2 classes;
  - group 2's kernel tests, which need `testkit.Kernel` on PostgreSQL;
  - the format corpus test.
- **Not built yet:**
  - the `testkit` Kernel and Site layers;
  - the §4.1 mechanical rewrite table;
  - mapping `$modules` to `testkit.Modules(...)`;
  - recognising the PHP 8.4 syntax in the 4 test files the parser rejects.

  The parser handles PHP 8.1; it parses 4,445 of 4,449 core test files.

### Stage 2: Kernel foundations

`core/db` (**PostgreSQL only** until R1), kv/state/lock/queue/flood, cache (tags, contexts, VariationCache), config (storage, schema, overrides, YAML emitter), extension discovery and the **plugin loader** (doc 03), DI, hooks, events, routing, sessions, auth, access, CSRF, passwords, logger and cron. Also the **two-tier pluggable middleware framework**, with its built-in server-tier middleware and the `singlesite` resolver (doc 13).

**Exit:** the Component and foundation test groups pass. The pilot module `ban` is ported end to end with the doc 09 procedure, in both static and plugin mode.

**Status on 2026-12-07 (Stage 2 in progress):**
- **Done:** the two-tier middleware framework (doc 13 §7): `sdk/mw`, the server tier with its built-in middleware and the exporter-neutral `metrics` collector, the `singlesite` resolver, `gopal.server.yaml`, and server-tier plugins compiled in or loaded as `.so` through `core/ext` (proved with a test-only plugin). The plugin loader and `ban` in both modes (doc 03 §11).
- **Done (cron, 2026-12-07):** `core/cron` (Drupal\Core\Cron: the `cron` lock, the anonymous account switch with session saving off, hook_cron() per module with Drupal's log lines, queue processing with lease, suspend, delay and requeue, `system.cron_last`); `core/queue` (Memory, DatabaseQueue, QueueFactory, QueueWorkerManager with derivers); `lock.Database`; the system module's `system_cron()` (flood, cache bins, queue garbage collection), `/cron/{key}`, `/admin/reports/status/run-cron` and the cron settings form (byte-identical to the reference site); the kernel.terminate stage and the `automated_cron` sdk module; `gopal cron`. CronTest, CronSuspendQueueDelayTest, QueueTest, CronQueueTest and AutomatedCronTest pass. Not ported: the expirable key/value store's garbage collection, the .htaccess writer, security advisories, field purging, and `file_cron()` (no file module).
- **Not built yet:** DI beyond the sdk container; the other items are tracked in `project-memory.db`.

### Stage 3: Entity, field and configuration completeness

Entity API (storage mapping, revisions, translations, query, validation), field API and core field types, config entities, the config importer and exporter, recipes and default content, the CLI (`install`, `config:*`, `recipe`, `cr`).

**Exit:** entity/field/config tests pass. `gopal install --recipe=standard` produces config that matches a Drupal install of the `standard` recipe after a config export diff.

### Milestone sequence (owner decision, 2026-12-05)

```
M-H  Headless API  ──►  M-A  Administrative interface  ══►  Release R1 (first production release = M-H + M-A)
                                                              ──►  M-F  Front-end CMS features  ──►  later modules
```

Editors need the admin interface from day one, so **R1 ships only when M-H and M-A are both complete**. M-H is still finished and verified first, as an internal milestone: it is the drop-in contract, and it does not depend on the theme layer.

Each module's milestone is in `project-memory.db`, `modules.milestone`.

**Parallel work.** The Twig engine (doc 06 §3) and the Render/Form/Theme foundations are on M-A's critical path. They are built **in parallel with Stage 4**, starting right after Stage 1, so M-A can follow M-H without a gap.

### Stage 4: Headless API (M-H)

- **Core modules:** system (runtime parts), user (including JSON endpoints), node, taxonomy, field, file, image, path/path_alias, text/link/options/datetime, filter, config (CLI and API), serialization, rest, jsonapi, basic_auth, language (negotiation and prefixes), menu_link_content, breakpoint, page_cache, dynamic_page_cache, dblog, automated_cron, phpass, and the DB dialects.
- **Also:** the Views query engine for REST export displays, and `migrate:drupal` v1.
- **The first two middleware modules, in this order** (owner decision 2026-12-06): the optional `multisite` plugin with `site:import-drupal` (doc 13 §5), built here because it shapes the settings, DB, cache-key and cron design, and the pilot for loading middleware plugins; then the `prometheus` monitoring plugin (doc 13 §4), which serves `/metrics` from the Stage 2 `metrics` collector. Both load from `gopal.server.yaml` in static and plugin mode.
- **Contrib Tier 1**, for the modules the site inventory confirms (§1a).

**Exit:**
- The ported REST, JSON:API and serialization tests pass.
- The differential harness against the reference site shows zero unexplained diffs, including the Tier 1 contrib endpoints in use.
- A real Drupal 10/11 site imports and serves its recorded headless traffic identically.

### Stage 5: Administrative interface (M-A), completing Release R1

The goal is everything an editor or site builder does in Drupal's admin UI, rendered with **Claro**. This is the only admin theme; `default_admin` is not ported (owner decision).

| Area | Scope |
|---|---|
| Foundations | Render API, Twig engine with the Drupal extensions, theme registry and negotiation (admin theme on admin routes), assets and libraries, Form API (+ AJAX, `#states`, HTMX), Batch API, messenger, pager, local tasks/actions, breadcrumbs, the `toolbar` or `navigation` admin chrome, contextual links, `inline_form_errors`, `help` |
| Content editing | Entity forms and field widgets for all M-H field types; `editor` + `ckeditor5` (server side; JS build reused); text formats; file and image upload widgets; revisions UI; preview; path alias field; menu settings on nodes |
| Content administration | `/admin/content` and other admin listings (Views HTML displays used by admin: content, people, files, taxonomy, media, blocks); bulk operations (actions) |
| Structure | Content types; `field_ui` (manage fields, form display, view display); taxonomy vocabularies and terms; menus (`menu_ui`); block layout (`block`, `block_content`); `views_ui` (or a simplified editor first) |
| People | Users, roles, permissions matrix, account settings, cancel methods |
| Configuration | Site information, performance, logging, file system, text formats, image styles, regional/date formats, cron, maintenance mode, config sync UI (`config`), REST/JSON:API settings |
| Reports | Status report, recent log messages (`dblog`) |
| Conditional (include if the site inventory shows them in use) | `media` + `media_library`; `workflows` + `content_moderation`; `language`/`content_translation`/`locale`/`config_translation` UIs; `responsive_image`; `datetime_range`; `telephone`; `shortcut`; `ban` |
| Contrib | `pathauto` and other admin-side contrib confirmed by the inventory (§1a) |

**Exit:**
- All ported Functional tests for M-A modules pass.
- Claro admin pages show no unexplained DOM diffs against the reference.
- An editor and a site builder complete a scripted acceptance run entirely in Gopal: create content with media, manage fields, manage users and roles, and import/export config.
- Then **cut Release R1.**

### Stage 6: Front-end CMS features (M-F)

- Olivero and stable9/starterkit, with full front-end theme compatibility for contrib themes.
- Front-end block placement and regions.
- BigPipe.
- Views HTML displays for public pages (front page, taxonomy term pages, RSS feeds).
- comment, search, contact, history, layout_builder, field_layout, syslog.
- Workspaces, if needed.
- The remaining FunctionalJavascript test port (chromedp).
- After R1: the SQLite dialect (development and small sites) and MySQL/MariaDB (if target sites need it). Each comes with its own conformance run.

**Exit:** all ported tests for M-F modules pass. Olivero and the target site's own theme render without unexplained DOM diffs.

### Stage 7: Later modules

The remaining "later" modules in doc 07, contrib Tier 3, a re-baseline on Drupal 12.x, and performance work.

### Beyond parity (queued features)

Features Drupal does not have, built only after the parity milestones. Each is a `requirements` row with status `queued` in `project-memory.db`.

- **Prometheus monitoring** is scheduled in Stage 4 as the second middleware module, right after `multisite` (owner decision 2026-12-06; doc 13 §4). Listed here because it is not a Drupal feature.

## 1a. Contributed-module track (headless)

Contributed modules are not part of Drupal core. A drop-in swap still needs whichever of them the target sites use. Each one is ported with the standard procedure (doc 09). Run the inventory tool with `--module-dir` pointing at the contrib checkout, and pin the contrib release to the version the sites run. All are tracked in `modules` with `origin='contrib'`.

| Step | When | What |
|---|---|---|
| 1. Site inventory | Stage 0 | For each target Drupal site, export `core.extension` (enabled modules), contrib versions from `composer.lock`, and a sample of real API traffic. Record the confirmed contrib set in the DB (`notes` → "confirmed on <site>"). |
| 2. Tier 1 | Stage 4 (M-H) | `simple_oauth` + `consumers` (OAuth2 bearer tokens: client credentials, password, authorization code, refresh; keys and scopes), `decoupled_router`, `jsonapi_extras`, plus `token`. These are common and have a direct API impact. |
| 3. Tier 2 | Stage 4, as confirmed | `subrequests`, `jsonapi_menu_items`, `jsonapi_views`, `jsonapi_resources`, `jsonapi_include`, `redirect`, `metatag` |
| 4. Admin-side contrib | Stage 5 (M-A) | `pathauto`, plus whatever the inventory shows editors rely on |
| 5. Tier 3 | Stage 7, separate decision | `graphql` (v4): a large port, only if a consumer uses it |

Rules for contrib:

- **Tests:** contrib modules come with PHPUnit tests. Catalogue them into `drupal_tests` the same way as core tests (`owner` = the contrib module), and port them first, as doc 12 requires.
- **Conformance:** the reference Drupal environment (Stage 0) also installs the confirmed contrib modules, so the differential harness covers their endpoints.
- **Licence:** contrib modules on drupal.org are GPL-2.0-or-later. Their ports keep that licence (§5).

## 2. Work breakdown by size

Effort scales with lines of PHP to port, not lines of Go to write. Many PHP lines are docblocks or deprecated BC code.

| Group | Drupal PHP lines (non-test) | Note |
|---|---|---|
| core/lib (all subsystems) | about 300k | About 20% is BC, deprecation or PHP-runtime code that is not ported |
| MVP modules | about 205k | views alone is 57k |
| Phase 2 modules | about 95k | |
| Later modules | about 60k | |
| Theme PHP | about 3.2k | olivero, claro, stable9, starterkit (default_admin, about 4k, is not ported) |
| Test methods to port | about 9,400 | Plus fixture modules as needed (442 available, 61.5k PHP lines) |

## 3. Verification strategy

1. **Ported Drupal tests** (doc 12). They are the primary spec and the progress metric.
2. **Differential conformance harness** (`conformance/`):
   - A reference Drupal 11.4.14 and Gopal, both built from the same recipe and fixture content. Gopal's database is imported from the reference database with `migrate:drupal`, so the importer is tested on every run.
   - Request corpora:
     - generated from routes
     - JSON:API/REST matrices
     - recorded client traffic (doc 11 §5)
     - Twig template renders with recorded variables
   - Normalisers for tokens, dates and hosts. HTML is compared through DOM normalisation with goquery.
   - An allow-list file with a reason for each accepted diff.
3. **Go-native quality gates:**
   - `go test -race` in static mode
   - plugin-mode smoke tests on Linux and macOS
   - `gopal-build vet`
   - fuzzing for parsers: Twig, YAML emitter, PHP unserialize, XSS filter, path/query parsers
   - benchmarks for render, routing, entity load and JSON:API collection
4. **Security:**
   - port the security-relevant Drupal tests first (XSS filter, access, CSRF, flood, file munging, session handling)
   - add `govulncheck` to CI
   - commission an external review before the first production deployment

## 4. Risks

| Risk | Impact | Mitigation |
|---|---|---|
| **Go `plugin` operational fragility**: lock-step toolchain and dependencies, no unload, no Windows, crashes on mismatch | High: build complexity, especially for third-party modules | `gopal-build` enforces the fingerprint and dependency set. The manifest is checked before `plugin.Open`. A static-link fallback exists. Spike A comes first. |
| **Twig engine fidelity**: no mature Go Twig exists | High: theme compatibility is an owner requirement | Spike B. Twig's own fixtures plus Drupal's 927 templates as the corpus. Headless delivery does not depend on it. |
| Render and cache semantics (bubbling, VariationCache, placeholders) are subtle | Medium–high | Port the code literally, port Drupal's Render and Cache tests, and run the differential harness with cache headers compared. |
| Views size and complexity | High | MVP handler subset. YAML compatibility. The views kernel tests use fixed datasets. |
| Headless wire-compatibility details (member order, types, error texts) | Medium | Ordered encoders, golden documents from Drupal's ResourceTestBase, and recorded traffic. |
| Contributed modules that target sites depend on | Unknown until inventoried | Site inventory in Stage 0. Tiered contrib track (§1a). Port with doc 09. |
| The R1 scope is large: headless and the full admin UI together | High: time to first production release | Render, Form and Twig work runs in parallel with M-H. Conditional M-A modules are included only if the inventory shows them in use. A simplified Views editor comes before the full `views_ui` port. |
| Size of the test port (about 9,400 methods) | Medium: schedule | Tooling, AI-assisted translation with human review, and porting in dependency order. The rate is measured in Stage 1. |
| Drupal keeps moving (Drupal 12 is at rc1) | Medium | Pin to 11.4.14. Re-baseline on 12.x after Release R1 by diffing upstream changes per module (this is why `module_artifacts` records sources). |
| Licensing (next section) | High if ignored | Decide before any public release. |

## 5. Licensing (decided 2026-12-05)

**Gopal is licensed GPL-2.0-or-later, the same licence as Drupal.**

- Gopal reuses Drupal's JS, CSS, Twig templates, YAML config, recipes and themes verbatim, and ports much of the logic closely from the PHP source.
- Every source file carries an SPDX header `// SPDX-License-Identifier: GPL-2.0-or-later`.
- `COPYING` holds the GPL text, and `COPYRIGHT.txt` credits Drupal's contributors, as Drupal's own `core/COPYRIGHT.txt` does.
- The licence also covers modules loaded as plugins into the same process, including ported contrib modules.

Third-party Go dependencies must be GPL-compatible. The planned ones are MIT, BSD or Apache-2.0, and all of these are compatible with GPL-3.0. Apache-2.0 is generally considered incompatible with GPL-2.0-only, which is another reason to choose "or later".

Using the "Drupal" trademark in the project's name or marketing needs care. "Gopal" itself does not use it.

## 6. Project memory database

`project-memory.db` (SQLite, at the project root):

| Table | Purpose |
|---|---|
| `meta` | Project constants: reference version, directories |
| `requirements` | Owner requirements in the order given |
| `decisions` | Proposed, accepted, rejected or superseded decisions with rationale |
| `open_questions` | Questions for the owner and their answers |
| `modules` | 75 core modules: PHP lines, priority, status, Go package, notes |
| `module_artifacts` | Per-module artifact inventory and porting status (doc 09 Step 1) |
| `drupal_tests` | 4,591 test classes with disposition and porting status (doc 12) |
| `drupal_test_fixtures` | 519 fixture modules and themes |
| `notes` | Dated findings |
| `documents` | This design set and its review status |

Conventions:
- Every session starts by reading open questions and recent decisions.
- Every decision, requirement or status change is written there.
- Documents refer to the DB instead of duplicating fast-changing status.

## 7. Open questions for the owner

These are mirrored in `open_questions`:

Answered 2026-12-05:
- Headless first: **yes**.
- Licence: **GPL-2.0-or-later**.
- Contrib modules: **documented as a roadmap track** (§1a). The per-site inventory is a Stage 0 task.
- Admin UI on day one: **yes**. R1 = M-H + M-A, followed by front-end features.
- Admin theme: **Claro only**.
- Database: **PostgreSQL first**, including the test harness. SQLite and MySQL come after R1.
- Multisite: **an optional, loadable middleware layer** on a pluggable middleware framework (doc 13).

Still open:

5. **Go module folder:** the repository is `github.com/Rational-Boxes/GoPal`. Because `go.mod` sits in `go-implentation/`, the module path is `github.com/Rational-Boxes/GoPal/go-implentation`, and the misspelled folder name is in every import path. Rename the folder (for example to `go/`) or move `go.mod` to the repository root, while that is still cheap?
9. **Entity storage layout:** accept the uniform layout in doc 04 §3?
10. **Drupal 12:** stay on 11.4.14 until Release R1, then re-baseline?
11. **Twig fixture data through PHP:** Twig's fixtures hold their data as PHP expressions. Exact vectors for the 90 Spike B cases that are not plain literals need those expressions evaluated by PHP in the reference container, as Twig's own test harness does. May the tooling do that?
12. **Twig engine base:** accept the switch from a `stick` fork to a **Zahgon/Twig** fork (doc 06 §3, Spike B)?
