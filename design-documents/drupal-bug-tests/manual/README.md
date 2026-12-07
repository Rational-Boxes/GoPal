# Manual reproductions

One plain script per entry of `../../drupal-bug-log.md`, for checking a bug by hand before reporting it. Each script prints a control case, which behaves correctly, and the bug case. The log entry gives the output with and without the bug.

| Bug | Script | Run with |
| --- | --- | --- |
| 1 | `bug1-exclusion-violation.php` | `drush php:script` (pgsql) |
| 2 | `bug2-last-insert-id-message.php` | `php` (no site needed) |
| 3 | `bug3-comment-cr.php` | `drush php:script` (pgsql) |
| 4 | `bug4-change-field-serial-rename.php` | `drush php:script` (pgsql) |
| 5 | `bug5-change-field-text-length.php` | `drush php:script` (pgsql) |
| 6 | `bug6-multi-row-serial.php` | `drush php:script` (pgsql) |
| 7 | `bug7-upsert-without-values.php` | `drush php:script` (any driver) |
| 8 | `bug8-write-query-false.php` | `drush php:script` (pgsql) |
| 9 | `bug9-twig-escape-filter-skip-flag.php` | `drush php:script` (any driver; changes no data) |
| 10 | `bug10-css-grouper-unknown-type.php` | `drush php:script` (changes no data) |
| 11 | `bug11-library-dependency-cycle.php` | `drush php:script` (changes no data; ends in a fatal memory error) |
| 12 | `bug12-filter-query-key-zero.php` | plain `php` (no site needed) |
| 13 | `bug13-get-log-twice.php` | `drush php:script` (any driver; changes no data) |

The database scripts use the site's default connection. They create their own `bug_repro_*` tables and drop them at the end, and touch nothing else.

On the reference site (`reference-env`):

```sh
cd reference-env
docker compose cp ../design-documents/drupal-bug-tests/manual drupal:/tmp/manual
docker compose exec -T drupal php /tmp/manual/bug2-last-insert-id-message.php
docker compose exec -T drupal sh -c 'cd /opt/drupal/web && ../vendor/bin/drush php:script /tmp/manual/bug6-multi-row-serial.php'
```

Verified 2026-12-06 on Drupal 11.4.14, PHP 8.4.28 and PostgreSQL 16.16: every script printed the "actual" output given in the log, and no `bug_repro_*` table was left behind.
