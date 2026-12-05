# 07: Module catalogue (75 core modules)

**Source of truth:** `project-memory.db`, table `modules`. This document is a snapshot taken on 2026-12-05.

**Columns:**
- **PHP:** non-test PHP lines in the module.
- **Tests:** concrete test classes and methods to port, from table `drupal_tests`, skip rows excluded.

Every module is ported with the procedure in doc 09 and shipped as a Go plugin (doc 03). The only exception is the DB driver modules, which are folded into `core/db/dialect`.

**Delivery milestones** (owner decision 2026-12-05) are stored in `modules.milestone`:

| Milestone | Meaning |
|---|---|
| `M-H` | Headless API |
| `M-A` | Administrative interface; R1 = M-H + M-A |
| `M-F` | Front-end CMS features |
| `later` / `skip` | |

The priority tiers below show size and importance. The milestone decides *when* a module ships. For example, `field_ui` and `views_ui` are M-A, and `big_pipe` and `comment` are M-F.

```sql
SELECT milestone, origin, group_concat(name, ', ') FROM modules GROUP BY milestone, origin;
```

## MVP: a usable CMS plus headless API parity

| Module | PHP | Tests (classes / methods) | Porting notes |
|---|---|---|---|
| system | 17,973 | 279 / 616 | Large but mostly admin forms, site settings, the status report, cron and file-download controllers, and the theme/module admin UIs. Split the port: runtime parts first, admin UI second. |
| user | 15,729 | 127 / 231 | Entity, roles, permissions, login/logout/reset/register (HTML and JSON), cancel methods, flood, `PermissionHandler`, access policies. Doc 05. |
| node | 11,708 | 120 / 187 | Entity and bundles, the grants system with the `node_access` query alter, revisions UI, preview, admin content view. |
| views | 56,648 | 242 / 701 | The largest port. **MVP subset:** displays page, block, default, feed, entity_reference and rest_export; core field, filter, sort and argument handlers; standard and entity-reverse relationships; pagers; styles default, table, html_list and serializer; rows entity and fields; tag cache; `node_access`. Phase 2: exposed AJAX forms, aggregation, attachments. Existing `views.view.*` YAML must load unchanged. |
| jsonapi | 15,450 | 82 / 173 | **Headless contract** (doc 11). Built on entity query and serialization. |
| rest | 3,789 | 32 / 40 | Headless contract. `rest.resource.*` config gives dynamic routes. The 288 `Functional/Rest` test classes in other modules belong to this area. |
| serialization | 2,647 | 27 / 100 | Normaliser and encoder registry; JSON (XML in phase 2). |
| basic_auth | 248 | 2 / 7 | Auth provider plus flood. |
| file | 10,188 | 78 / 178 | `file_managed`/`file_usage`, stream wrappers (`public`, `private`, `temporary`), uploads with extension munging, private download access, REST/JSON:API upload. |
| image | 6,116 | 38 / 82 | Image styles and effects, on-demand derivatives with `itok`, a lock per derivative. Toolkit: `disintegration/imaging`; libvips (`govips`) is optional for WebP/AVIF. |
| field | 6,363 | 97 / 206 | Configurable field storage and instances, purge, field type plugin wiring. |
| field_ui | 6,957 | 23 / 76 | Admin UI for fields, form display and view display. Needed for site building. |
| taxonomy | 7,791 | 77 / 109 | Vocabularies, terms, the hierarchy (`taxonomy_term__parent`), tree loading, `taxonomy_index`, term pages. |
| filter | 5,845 | 29 / 58 | Text formats; filters `filter_html` (ported allow-list), `autop`, `url`, `htmlcorrector`, `html_escape`, `caption`, `align`, `image_lazy_load`. |
| text, link, options, datetime | 7,561 | 62 / 126 | Field types, widgets and formatters. |
| block | 4,909 | 45 / 105 | Block config entities, placement and visibility conditions, BlockPageVariant. |
| menu_link_content, menu_ui | 4,255 | 32 / 50 | Menu links as content, the menu admin UI, plus the core `menu_tree`. |
| path, path_alias | 2,324 | 27 / 40 | Alias entity, `path` field, inbound and outbound processing. |
| config | 1,548 | 40 / 51 | Config sync admin UI (import/export, single-item, diff). The CLI comes first. |
| dblog | 1,411 | 9 / 19 | `watchdog` slog handler and report UI. |
| page_cache, dynamic_page_cache, big_pipe | 2,668 | 17 / 25 | Doc 06 §2. |
| automated_cron | 120 | 3 / 2 | A ticker goroutine instead of terminate-time cron. |
| breakpoint, layout_discovery, sdc | 588 | 5 / 12 | Mostly YAML and templates. |
| phpass | 63 | 2 / 6 | Folded into `core/password` (doc 05 §7). Still a plugin, so "is phpass enabled" semantics hold. |
| sqlite, pgsql, mysql | 6,837 | 45 / 62 | **Not plugins.** They become `core/db/dialect/*`, and their tests port as dialect tests. **PostgreSQL only until R1.** SQLite and MySQL come after R1. |

## Phase 2

| Module | PHP | Tests | Notes |
|---|---|---|---|
| language | 8,042 | 66 / 92 | Negotiation chain (URL prefix or domain, session, browser via `x/text/language`, user, selected). |
| locale | 9,083 | 40 / 101 | `locales_*` tables, PO import (Gettext parser), plural formulas, JS translations, config translation import. |
| content_translation | 5,089 | 35 / 50 | Translation metadata fields, dynamic routes and permissions. |
| comment | 9,322 | 79 / 95 | Threading vancodes (ported exactly), statistics, comment field type. |
| block_content | 3,004 | 49 / 53 | Reusable and inline content blocks. |
| media | 9,410 | 73 / 117 | Sources (file, image, audio, video, oEmbed), thumbnails queue, oEmbed provider repository and iframe route. |
| editor, ckeditor5 | 13,241 | 73 / 149 | Server side only: config, `HTMLRestrictions` sync with `filter_html`, upload and metadata endpoints. The CKEditor 5 JS build ships unchanged. |
| workflows, content_moderation | 9,419 | 70 / 206 | State machine, moderation state entity, forward revisions. Requires the default-revision support designed in doc 04. |
| search | 7,111 | 48 / 67 | Option: port the `search_index` SQL design, or back the same plugin API with PostgreSQL FTS or Bleve. Decide in phase 2. |
| views_ui | 7,509 | 57 / 110 | The heaviest admin UI. Consider a simpler editor first. |
| responsive_image, datetime_range, telephone, ban, inline_form_errors, contextual, toolbar, help | 6,820 | 64 / 101 | Small modules. |

## Later

| Module | PHP | Tests | Notes |
|---|---|---|---|
| layout_builder | 12,187 | 80 / 209 | Section storage, tempstore, block-based UI, per-entity overrides. |
| workspaces (+ui) | 8,335 | 44 / 92 | Needs entity preload hooks and query rewriting (designed in doc 04). |
| media_library | 4,517 | 24 / 48 | UI only. |
| config_translation | 4,407 | 19 / 72 | A UI over language config overrides. |
| navigation | 3,733 | 24 / 37 | New admin navigation. Decide whether Gopal's admin UI uses it or the toolbar. |
| shortcut, contact, history, field_layout, syslog | 6,778 | 82 / 87 | `contact` and `history` are marked deprecated in Drupal 11.4. They may never be needed. |
| migrate | 16,145 | none ported | The framework is replaced by `migrate/drupal` (doc 08). Revisit only if a generic ETL pipeline is wanted. |

## Skip

| Module | Reason |
|---|---|
| package_manager, update | Composer-based. Gopal releases replace binaries; an update-status check may come later. |
| migrate_drupal, migrate_drupal_ui | Drupal 6/7 sources. Users upgrade to Drupal 10/11 first. |
| mysqli | Alternative PHP MySQL driver. |
| announcements_feed, settings_tray | Low value. |

## Contributed modules

Contributed modules are out of scope for core parity. Modules required by the headless drop-in goal (doc 11 §6) will be added to the `modules` table with `notes='contrib'` once the target sites have been inventoried.
