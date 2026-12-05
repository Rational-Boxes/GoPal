# GoPal

GoPal is a reimplementation of the [Drupal](https://www.drupal.org) CMS in Go.

- Modules are Go plugins, loaded with the standard library `plugin` package.
- Drupal's non-PHP formats (Twig themes, YAML config, recipes, libraries, components) are kept compatible.
- The REST and JSON:API surface is wire-compatible, so GoPal can replace Drupal as a headless back end.

**Status:** design phase. Start with [`design-documents/00-README.md`](design-documents/00-README.md).

## Repository layout

| Path | Contents |
|---|---|
| `design-documents/` | Design set and tooling (`tools/inventory_module.py`) |
| `go-implentation/` | Go source (not started) |
| `project-memory.db` | SQLite project memory: requirements, decisions, open questions, module and test catalogues |
| `scripts/fetch-drupal-reference.sh` | Re-creates `drupal-latest/`, the reference Drupal source. It is not tracked in git. |

```sh
scripts/fetch-drupal-reference.sh          # pinned version from project-memory.db (currently 11.4.14)
sqlite3 project-memory.db "SELECT * FROM open_questions WHERE status='open'"
```

## Licence

GPL-2.0-or-later, the same licence as Drupal. See [LICENSE.txt](LICENSE.txt).
GoPal reuses Drupal's templates, assets and configuration formats, and ports Drupal's logic.
Drupal is © its contributors (https://www.drupal.org/about/credits).
