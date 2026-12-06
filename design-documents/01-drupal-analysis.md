# 01: Analysis of Drupal 11.4.14

The source is `drupal-latest/`, downloaded from `ftp.drupal.org` on 2026-12-05. Its MD5 (`afd71d0a…`) matches the value published in the release XML. Drupal 12.0.0-rc1 also exists. It was not used because it is a pre-release.

## 1. Size

| Item | Count |
|---|---|
| Non-test PHP in `core/` | 5,173 files, about 697,000 lines |
| `core/lib/Drupal/Core` + `Component` | 63 subsystems. The largest: Entity 39.9k lines, Component 26.4k, Config 17.4k, Field 15.5k, Render 13.4k, Database 12.5k, Form 9.5k, Extension 8.9k, Theme 8.1k, Menu 7.7k, Cache 7.7k |
| Core modules | 75. The largest: views 56.6k, system 18.0k, migrate 16.1k, user 15.7k, jsonapi 15.5k, layout_builder 12.2k, node 11.7k, ckeditor5 11.0k, file 10.2k |
| Services in `core.services.yml` | about 680 (including aliases) |
| Twig templates (non-test) | 927 |
| Config schema files | 93 |
| Non-test JS (`misc/`, modules, themes) | about 41,000 lines |
| Test PHP files | 6,097 (Unit 364, Kernel 1,232, Functional 1,383, FunctionalJavascript 189) |
| PHP in core themes | olivero about 960, claro about 2,100, default_admin about 4,000, stable9 about 100, starterkit about 55 lines |

Per-module line counts are stored in `project-memory.db`, table `modules`.

## 2. Architecture in one page

```
index.php ─► Symfony Runtime ─► DrupalKernel
  ├─ site discovery (sites.php) ─► settings.php ($settings, $databases, $config)
  ├─ DI container: compiled from core.services.yml + <module>.services.yml + ServiceProviders,
  │    with ~30 compiler passes (hooks, tagged collectors, middleware, access checks, cache bins…),
  │    dumped as a PHP array into the cache_container table
  ├─ middleware stack (priority): AjaxPageState 500 · Negotiation 400 · ReverseProxy 300 · CORS/ban 250 ·
  │    PageCache 200 · BigPipe 150 · ContentLength 140 · KernelPreHandle 100 · Session 50 · HttpKernel
  └─ HttpKernel events:
       REQUEST (auth 300, routing+access 32, dynamic page cache 27)
       → controller → VIEW (render array → MainContentRenderer by _wrapper_format)
       → RESPONSE (finish 16, dyn. page cache store 7, placeholders 5, BigPipe 3, attachments 0)
       → TERMINATE (destructable services: router rebuild, cache collectors, automated cron)
```

### Extension model

- A **module** is a directory containing `*.info.yml`, a set of YAML files, `config/{install,optional,schema}`, `src/` with PSR-4 classes, and `templates/`.
  - YAML files: `routing`, `services`, `permissions`, `libraries`, and `links.{menu,task,action,contextual}`.
  - Classes in `src/` include hooks, plugins, entities, forms and controllers.
- **Hooks** are PHP methods tagged with `#[Hook('name', order: …)]`, or legacy `module_hook()` functions. They are collected when the container is compiled. `alter` hooks mutate data by reference.
- **Plugins** are classes discovered by PHP attributes under `src/Plugin/<Type>/`, plus YAML-defined plugins.
  - There are 22 plugin managers in core and about 40 more in modules.
  - Supporting features: derivers, alter hooks, context, and caching in `cache_discovery`.
- **Events** use Symfony's EventDispatcher. Subscribers are registered by autoconfiguration.
- **Services** are defined in YAML. Tagged collectors (`service_collector`) wire in extension points such as route enhancers, access checks, cache contexts, path processors and placeholder strategies.

## 3. Subsystem summaries

Each subsystem is covered in detail in documents 04–06.

| Subsystem | Essence | Porting difficulty |
|---|---|---|
| Database API | Query builders, `{table}`/`[field]`/`:name` placeholders, nested transactions with savepoints, portable schema arrays, query tags with `hook_query_TAG_alter` | Medium |
| Entity API | Content entities (SQL, revisionable, translatable) and config entities. Pluggable handlers: storage, access, form, view, list, route provider. The table mapping has four layouts, plus per-field tables `{entity}__{field}` | High |
| Field API | Base fields in code and configurable fields in config (`field.storage.*`, `field.field.*`). About 30 field types, about 38 widgets, about 65 formatters, all as plugins | High |
| TypedData / Validation | An introspectable tree from entity to field to item to property. Symfony Validator with Drupal constraint plugins | Medium |
| Configuration | `config` table (serialized), YAML sync directory, schema with dynamic types (`[%parent.type]`), overrides, dependencies, importer state machine | Medium–High |
| Cache | Bins, cache tags (checksum counters), contexts, max-age, VariationCache redirects, chained fast backend | Medium |
| Routing | YAML + attribute routes, a `router` table with bitmask pattern outlines, enhancers, param converters, access checks per requirement key, inbound/outbound path processors | Medium |
| Render API | Render arrays, `#type` element plugins, `#lazy_builder`, placeholders, render cache, bubbling of cacheability and attachments | High |
| Theme / Twig | Theme registry, suggestions, preprocess chain, Twig with Drupal extensions (`render_var` on every print, `Attribute`, `trans`), SDC components | High (Twig engine) |
| Forms | Build → process → validate → submit → rebuild, form cache, CSRF token placeholder, `#ajax`, `#states`, Batch API | High |
| Assets | `*.libraries.yml`, dependency resolution, lazy aggregation, drupalSettings | Medium |
| BigPipe / page caches | Streaming placeholders over the AJAX command protocol. Anonymous full-page cache. Dynamic page cache that stores responses with placeholders still in them | Medium |
| Users / access | Roles as config, permissions YAML plus callbacks, AccessResult (allowed/neutral/forbidden) with cacheability, node grants, CSRF HMAC | Medium |
| Views | Config-defined listings: handlers, a SQL builder, displays, pagers, styles and rows. 56k lines | Very high |
| JSON:API / REST | Zero-config JSON:API with filter, sort, include and sparse fieldsets. REST resources | High |
| Migrate | A YAML source → process → destination pipeline. 168 migrations for Drupal 6 and 7 | Not ported; replaced (doc 08) |

## 4. PHP-dynamic patterns with no direct Go equivalent

These patterns shape the whole Go design. Doc 02 explains each answer.

| # | PHP pattern | Gopal answer |
|---|---|---|
| 1 | Class discovery by attribute or annotation (plugins, hooks, routes, entity types) | Explicit registration in each module's `Register()`, with optional `go generate` helpers |
| 2 | String callables stored in data (`'\Foo::bar'`, `'service:method'`, `'::submitForm'`, `_controller` in YAML) | **Named callable registry.** Keys keep the original PHP strings so the YAML stays unmodified |
| 3 | Alter hooks with by-reference arguments over untyped nested arrays (forms, render arrays, definitions) | Typed hooks that receive pointers to mutable structs (`*render.Element`, `*form.Form`) |
| 4 | Magic `__get`, `ArrayAccess` and `__toString` on entities, fields and Attribute, used by Twig dot-access | A `twig.Getter` interface implemented by entity, field and element proxies |
| 5 | PHP arrays as ordered maps with `+=` and `array_merge_recursive` semantics | An `OrderedMap` type, plus explicit `MergeDefaults` and `MergeDeep` helpers |
| 6 | `serialize()` stored in the database (config, key_value, cache, router, sessions, form state) | JSON everywhere. A PHP-unserialize reader exists **only** in the migration importer |
| 7 | Exceptions used as control flow (`EnforcedResponseException`, `FormAjaxException`) | Typed result values (`render.Result`, `form.Outcome`) |
| 8 | Share-nothing per-request bootstrap, with caches for the container, registry and routes | A long-lived process holding an immutable **kernel snapshot** that is swapped atomically |
| 9 | Fibers for placeholder rendering | Goroutines plus `errgroup`, merged in a deterministic order |
| 10 | Runtime installation of new code (enabling a module) | `plugin.Open` of the module's `.so`, then a snapshot rebuild (doc 03) |
| 11 | Global static accessors (`\Drupal::service()`, `drupal_static`) | `context.Context` carrying a per-request `*Request` scope, plus explicit dependencies |

## 5. Third-party libraries

| Drupal uses | Gopal uses |
|---|---|
| symfony/http-foundation, http-kernel, runtime | `net/http` and a custom event pipeline |
| symfony/routing | A custom trie matcher. Routes come from YAML into memory |
| symfony/dependency-injection | A Gopal service container: typed, lazy, built per snapshot |
| symfony/event-dispatcher | A typed event bus |
| symfony/serializer, validator | Custom normalizer and constraint registries |
| symfony/yaml | `go.yaml.in/yaml/v3` (the maintained home of `gopkg.in/yaml.v3`), node API only; Symfony's scalar, key, merge-key and tag rules and its Dumper are ported by hand (DB decision 19) |
| symfony/console | `spf13/cobra` |
| symfony/mailer, mime | `wneessen/go-mail` |
| twig/twig | **`gopal/twig`**, a fork of `tyler-sommer/stick` (doc 06) |
| guzzlehttp | `net/http` client |
| masterminds/html5 | `golang.org/x/net/html` |
| egulias/email-validator | `net/mail` plus extra checks |
| composer/semver | `Masterminds/semver/v3` |
| justinrainbow/json-schema | `santhosh-tekuri/jsonschema/v6` |
| asm89/stack-cors | `rs/cors` |
| pear/archive_tar | `archive/tar` |
| sebastian/diff | `pmezard/go-difflib` |
| PDO + drivers | `database/sql`, `jackc/pgx/v5`, `go-sql-driver/mysql`, `modernc.org/sqlite` |
| password_hash / phpass | `golang.org/x/crypto/{bcrypt,argon2}`, plus a phpass port |
| Not needed | package_manager, composer plugins, php-tuf, polyfills, revolt |
