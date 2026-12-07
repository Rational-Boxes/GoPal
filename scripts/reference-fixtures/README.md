# Reference fixtures

These scripts record what Drupal 11.4.14 does on the reference site (`reference-env/`), so that Go tests can compare against it. Each PHP script runs inside the `drupal` container with `drush php:script`, from `/opt/drupal/web`.

| Script | Output | Used by |
|---|---|---|
| `dump_registry.php` | Claro's theme registry as JSON | `go-implentation/themes/claro/testdata/registry_php.json` |
| `dump_hook_theme.php` | `hook_theme()` of system, block and user as JSON | input of `gen_hook_theme.py` |
| `gen_hook_theme.py HOOKS.json go-implentation/modules` | `modules/<name>/theme_hooks_gen.go` | the Go modules |
| `email_corpus.php` (plain `php`, no drush) | `EmailValidator::isValid()` over a fixed and a seeded random list of addresses | `go-implentation/component/utility/testdata/php_email_corpus.json` |
| `email_unicode_tables.php` (plain `php`, no drush) | PCRE's `[\p{S}\p{C}]` ranges and the polyfill-intl-idn mapping, as Go source | `go-implentation/component/utility/email_tables_gen.go` |
| `utility_corpus.php` (plain `php`, no drush) | Xss, `Html::normalize()`, Unicode, UrlHelper, UserAgent, Bytes, Color, Number and Image on tricky input | `go-implentation/component/utility/testdata/php_utility_corpus.json` |
| `mbcase_table.php` (plain `php`, no drush) | `mb_strtoupper()`/`mb_strtolower()` of every code point that changes | `go-implentation/component/utility/mbcase_php.txt` |
| `pcre_other_table.php` (plain `php`, no drush) | PCRE's `\p{C}` (UTF-8 mode) as code point ranges, as Go source | `go-implentation/component/utility/pcre_other_php.go` |
| `iconv_tables.php` (plain `php`, no drush) | What `iconv($name, 'utf-8', …)` does for every charset glibc lists, as Go source | `go-implentation/component/utility/unicode_convert_tables_gen.go` |
| `php_iconv_corpus.php` (plain `php`, no drush) | `Unicode::convertToUtf8()` on a broad set of inputs and charsets | `go-implentation/component/utility/testdata/php_iconv_corpus.json` |
| `capture_user_password.sh` (from the host, curl and `drush uli`) | `/user/password` pages, its validation errors and submissions, the response headers of the tested routes and a redirect page; Claro default and aggregation off during the run, restored after | `go-implentation/internal/site/testdata/user_password_*`, `response_headers_php.txt`, `redirect_user_php.html` |
| `capture_user_reset.sh` (from the host, curl and `drush php:eval`/`drush uli`) | The one-time login flow: status and Location of each user.reset, user.reset.form and user.reset.login request (anonymous, logged in, expired, used, invalid and malformed links), the confirm pages ("Reset password", and "Set password" for a user "resettest" created and deleted by the script) and the pages showing their messages; Claro default and aggregation off during the run, restored after. Changes the administrator's last login time | `go-implentation/internal/site/testdata/user_reset_*` |
| `fetch_duplicate_columns.php` | every fetch method of a pgsql statement on results whose columns share a name (two unnamed `encode()` columns, `x, x, y` and `x, y, x`) | `go-implentation/core/db/dialect/pgsql/testdata/fetch_duplicate_columns_php.json` |
| `filter_formats_corpus.php` | `check_markup()` of a fixed corpus (autop, allowed and disallowed tags, broken markup, URLs, Unicode) with basic_html, restricted_html and full_html, and those formats' filter configuration | `go-implentation/modules/filter/testdata/filter_formats_corpus_php.json` (`TestCompatFormatsCorpus`) |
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
