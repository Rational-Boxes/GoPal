# Gopal: a Go reimplementation of Drupal (design set, draft for review)

**Status:** Draft v0.1, 2026-12-05. For review by the project owner.
**Reference source:** Drupal 11.4.14 (latest stable), unpacked in `../drupal-latest`.
**Project memory:** `../project-memory.db` (SQLite). It holds the requirements, decisions, open questions and per-module status.

## What this is

This set of documents plans how to build *Gopal*. Gopal is a content management system written in Go. It aims to provide the same functionality as Drupal core, while keeping the parts of Drupal that people already invest in:

- configuration YAML
- recipes
- Twig themes
- the information architecture

## Requirements these documents answer to

| # | Requirement | Where it is addressed |
|---|---|---|
| R1 | Analyze the latest Drupal source | [01-drupal-analysis.md](01-drupal-analysis.md) |
| R2 | Plan equivalent functionality in Go | 02–08, [10-roadmap.md](10-roadmap.md) |
| R3 | Reimplement Drupal modules with the Go plugin loading framework (stdlib `plugin`) | [03-module-plugin-system.md](03-module-plugin-system.md) |
| R4 | Document a standard procedure for reimplementing Drupal modules | [09-module-porting-procedure.md](09-module-porting-procedure.md) |
| R5 | Keep project memory in SQLite | `project-memory.db`, described in [10-roadmap.md §6](10-roadmap.md#6-project-memory-database) |
| R6 | Copy Drupal's REST APIs for a drop-in headless swap | [11-headless-api-compatibility.md](11-headless-api-compatibility.md) |
| R7 | First stage: port the Drupal unit and integration tests | [12-test-porting-strategy.md](12-test-porting-strategy.md), tables `drupal_tests` and `drupal_test_fixtures` |
| R8 | Capable pluggable middleware; multisite as an optional loadable middleware layer | [13-middleware-and-multisite.md](13-middleware-and-multisite.md) |
| R9 | Keep all non-PHP file formats compatible; document a process for reimplementing `.module` logic | [14-file-formats-and-procedural-code.md](14-file-formats-and-procedural-code.md) |

## Owner decisions already taken (2026-12-05)

1. **Module loading uses the standard library `plugin` package.** Each Drupal module becomes a `.so` file built with `-buildmode=plugin` and loaded with `plugin.Open`.
2. **Gopal has its own database schema, with a migration path.** Gopal does not share a database with a running Drupal site. An importer reads Drupal 10/11 databases.
3. **Existing Drupal Twig themes must keep working.** This covers `.html.twig`, `*.info.yml`, `*.libraries.yml` and SDC components. The PHP inside themes (preprocess functions) must be ported to Go.

## Reading order

1. [01-drupal-analysis.md](01-drupal-analysis.md): what Drupal 11.4 is made of, with sizes and the hard-to-port parts.
2. [02-architecture.md](02-architecture.md): Gopal's process model, package layout and request pipeline.
3. [03-module-plugin-system.md](03-module-plugin-system.md): **the module framework built on Go plugins.** This is the central design.
4. [04-data-layer.md](04-data-layer.md): database, schema, entities, fields, config and cache.
5. [05-http-routing-security.md](05-http-routing-security.md): routing, middleware, sessions, authentication, access and CSRF.
6. [06-rendering-theming.md](06-rendering-theming.md): render tree, Twig engine, theme compatibility, assets, forms and caching.
7. [07-module-catalog.md](07-module-catalog.md): all 75 core modules, with priority and porting notes.
8. [08-drupal-migration.md](08-drupal-migration.md): importing existing Drupal sites.
9. [09-module-porting-procedure.md](09-module-porting-procedure.md): **the standard procedure for porting a module**, with a worked example.
10. [10-roadmap.md](10-roadmap.md): stages, exit criteria, verification, risks, licensing and open questions.
11. [11-headless-api-compatibility.md](11-headless-api-compatibility.md): **wire-compatible JSON:API, REST and auth endpoints.**
12. [12-test-porting-strategy.md](12-test-porting-strategy.md): **Stage 1, porting Drupal's test suite.**
13. [13-middleware-and-multisite.md](13-middleware-and-multisite.md): **the two-tier pluggable middleware framework and the optional multisite plugin.**
14. [14-file-formats-and-procedural-code.md](14-file-formats-and-procedural-code.md): **the non-PHP format compatibility contract, and the process for reimplementing `.module` logic.**

Tool: [tools/inventory_module.py](tools/inventory_module.py) records a Drupal module's or theme's artifacts in the project DB (step 1 of doc 09). It also classifies `.module`, `.inc` and `.theme` functions (doc 14 §4).

```
python3 -I design-documents/tools/inventory_module.py node            # core module
python3 -I design-documents/tools/inventory_module.py olivero --theme # core theme
python3 -I design-documents/tools/inventory_module.py pathauto --module-dir path/to/pathauto   # contrib
```

4. **Delivery sequence:**
   1. Headless API (M-H).
   2. Administrative interface (M-A). M-H and M-A together make the first production release, R1.
   3. The remaining front-end CMS features (M-F).
5. **Licence:** GPL-2.0-or-later, the same as Drupal.
6. **Headless contributed modules** are a planned roadmap track (doc 10 §1a). It starts with an inventory of the target sites.
7. **Claro is the only admin theme.** `default_admin` is not ported.
8. **PostgreSQL first.** PostgreSQL is the only database until R1, test harness included. SQLite and MySQL follow.
9. **Multisite** is an optional, loadable middleware layer.
10. **Every non-PHP file** in a module, theme, profile or recipe is used unmodified. Only PHP is reimplemented.

## Decisions awaiting your review

Each of these is recorded as `proposed` in the `decisions` table of `project-memory.db`.

- **Twig (revised after Spike B).** Build a native Twig-3-compatible engine by forking **Zahgon/Twig**, not `stick`. Do not transpile templates into another Go template language. Measured on Twig's own fixtures: 97% against 22%. It accepts the syntax of all 942 Drupal core Twig files, against 482 for stick, and has no crashes, against 7. See 06 §3 and `go-implentation/spikes/twig/RESULTS.md`.
- **Static-link fallback.** The same module code can also be compiled into the main binary. This is for Windows, tests and the race detector. See 03 §8.
- **Entity storage layout.** Use a simplified, uniform version of Drupal's table layout. See 04 §3.
- **Middleware framework and multisite design** (doc 13): two tiers, phases and capabilities, middleware plugins, one PostgreSQL database per site by default, lazy site boot with idle eviction.
- **M-A scope.** The admin-interface scope table and the "conditional" modules (media, moderation, translation UIs) are in doc 10 §1, Stage 5.

The remaining open questions are listed in 10 §7.
