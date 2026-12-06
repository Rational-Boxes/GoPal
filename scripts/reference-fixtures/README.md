# Reference fixtures

These scripts record what Drupal 11.4.14 does on the reference site (`reference-env/`), so that Go tests can compare against it. Each PHP script runs inside the `drupal` container with `drush php:script`, from `/opt/drupal/web`.

| Script | Output | Used by |
|---|---|---|
| `dump_registry.php` | Claro's theme registry as JSON | `go-implentation/themes/claro/testdata/registry_php.json` |
| `dump_hook_theme.php` | `hook_theme()` of system, block and user as JSON | input of `gen_hook_theme.py` |
| `gen_hook_theme.py HOOKS.json go-implentation/modules` | `modules/<name>/theme_hooks_gen.go` | the Go modules |
| `render_scenarios.php` | the markup of each render array in `/tmp/render_scenarios.json`, rendered with Claro active | `go-implentation/themes/claro/testdata/render_php.json` |

Example, from `reference-env/`:

```sh
docker compose cp ../scripts/reference-fixtures/render_scenarios.php drupal:/tmp/render_scenarios.php
docker compose cp ../go-implentation/themes/claro/testdata/render_scenarios.json drupal:/tmp/render_scenarios.json
docker compose exec -T -w /opt/drupal/web drupal ../vendor/bin/drush php:script /tmp/render_scenarios.php > ../go-implentation/themes/claro/testdata/render_php.json
docker compose exec -T drupal rm -v /tmp/render_scenarios.php
docker compose exec -T drupal rm -v /tmp/render_scenarios.json
```

The scripts make Claro the active theme for their own run only; the site's configuration is not changed.
