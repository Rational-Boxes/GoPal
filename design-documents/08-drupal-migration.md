# 08: Migrating existing Drupal 10/11 sites

Owner decision: Gopal has its own schema, plus a migration path. This document defines `gopal migrate:drupal`. It is an importer that reads a Drupal 10 or 11 database and site directory **directly**. Drupal's migrate framework is not used.

## 1. Scope

- **Source:**
  - Drupal 10.x or 11.x database: MySQL/MariaDB, PostgreSQL or SQLite
  - the `settings.php` values, entered by the operator or parsed with a restricted parser that reads literal assignments only and never executes PHP
  - `sites/*/files` and the private files directory
  - the config sync directory, optionally
- **Not in scope:** Drupal 6/7. Those sites must first upgrade to Drupal 10/11 with Drupal's own tools.
- **Goal:** the result is equivalent at the level of content, users, configuration and URLs, and **preserves identifiers**: entity IDs, UUIDs, revision IDs, langcodes, file URIs and aliases. Headless clients (doc 11) and old links keep working.

## 2. Pipeline

```
1 inspect   → read core.extension, system.schema versions, entity type + field storage definitions
              (config table + key_value 'entity.definitions.installed'), list of enabled modules;
              report: supported / unsupported modules (contrib without a Gopal port), unknown field types
2 plan      → map every Drupal module → Gopal plugin; every field type → Gopal field type; abort or
              continue-with-gaps per operator flag; write plan.yaml for review
3 config    → unserialize every row of `config` (all collections), validate against Gopal config schema,
              write to Gopal active store (JSON). Drop config owned by unsupported modules (reported).
4 schema    → install Gopal with the mapped module set using the imported config (entity types, fields
              → tables per doc 04 §3)
5 content   → per entity type in dependency order (user → file → taxonomy_term → node → comment → media
              → block_content → menu_link_content → path_alias → …): stream rows from base/data/revision/
              field tables, re-assemble entities incl. all revisions & translations, write with Gopal
              storage in "syncing" mode (no presave side-effects that would change values; hooks flagged)
6 other     → users_data, file_usage, node_access (or rebuild), taxonomy_index (rebuild), comment
              statistics, menu_tree (rebuild), url aliases, watchdog (optional), queues (drop), flood/
              sessions/cache/router/cache_container (drop)
7 secrets   → hash_salt (settings.php), system.private_key (state) → Gopal settings/state, so CSRF-free
              HMACs (image itok, one-time links) stay valid
8 files     → copy or reference public://, private:// trees; verify file_managed URIs exist
9 verify    → counts per entity type/bundle/langcode/revision; sample-based field-by-field comparison;
              optional differential HTTP run (doc 11 §5) between the old Drupal site and the new Gopal site
```

The importer is **re-runnable**. It is incremental by `changed` timestamps, and table `gopal_migrate_map` records `(source_table, source_id) → (entity_type, id)`. This supports a cutover pattern:

1. Bulk import.
2. Freeze edits on the Drupal site.
3. Delta import.
4. Switch DNS.

## 3. Technical details

| Topic | Approach |
|---|---|
| PHP `serialize()` blobs (`config.data`, `key_value.value`, `users_data`, `watchdog.variables`, field `options`/`map` columns) | `elliotchance/phpserialize` (or a vendored, fuzz-tested decoder). Objects such as `TranslatableMarkup` occasionally appear inside serialized values and are reduced to their string form. Lives **only** in `migrate/drupal`. |
| Drupal's four entity table layouts | Read through a port of `DefaultTableMapping` (read-only), driven by the installed definitions from the source site. The 48-character table-name hashing rule is included. |
| Field values | Copied column for column into Gopal's `{t}__{field}` tables. Type conversions happen only where Gopal's schema differs. |
| Passwords | Hashes are copied as-is. Gopal verifies `$2y$`, argon2 and phpass `$S$`/`$P$`/`$H$`/`U$`, and rehashes on next login (doc 05 §7). |
| Sessions | Not migrated. Users log in again. |
| Views and other config entities | Imported as config. Views referencing handlers not yet ported are imported **disabled**, with a report. |
| Text formats and CKEditor config | Imported. `filter_html` allowed-tags strings are kept verbatim. |
| Contrib config | Kept in a quarantine collection (`gopal_unsupported`), so it can be activated when a port lands. |
| Theme | The active theme's directory is copied. If the theme has PHP and no Gopal port exists, the import warns and falls back to Olivero or Claro. |
| Module plugins | `r.DrupalMigration(mapper)` lets each Gopal module declare how its tables and config import (doc 03 §4). The importer is extended module by module, together with each port (doc 09 step 10). |

## 4. Verification is part of the product

`gopal migrate:drupal --verify` produces a report covering:

- per-bundle counts
- revision counts
- translation counts
- file existence
- alias resolution for a sample of URLs
- an optional HTML and JSON diff against the live Drupal site

Migration correctness is also tested in CI. The conformance fixture site (doc 10 §3) is imported on every run.
