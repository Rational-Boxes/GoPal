#!/usr/bin/env bash
# Record the reference site's cron pages and responses into
# go-implentation/internal/site/testdata:
#
#   cron_settings_php.html        /admin/config/system/cron, logged in (drush uli)
#   cron_settings_run_php.txt     the response headers of its "Run cron" button
#   cron_settings_run_next_php.html  the page that redirect leads to (with the message)
#   cron_key_valid_php.txt        the response headers of /cron/{system.cron_key} (204)
#   cron_key_invalid_php.html     /cron/not-the-key (403), body
#   cron_key_invalid_php.txt      its response headers
#   cron_watchdog_php.txt         the cron channel's log messages of one `drush cron`
#
# Pages are captured as the earlier ones were: Claro as the default theme and CSS/JS
# aggregation off, with a cache rebuild before each page. The script notes the theme and
# aggregation settings first and puts them back at the end.
#
# Running cron is what cron is for: the "Run cron" button, /cron/{key} and `drush cron`
# each run it once on the reference site. The watchdog messages are read with
# `drush watchdog:show` (read-only).
#
#   scripts/reference-fixtures/capture_cron.sh
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
OUT="$ROOT/go-implentation/internal/site/testdata"
SITE="http://127.0.0.1:8088"
WORK="$(mktemp -d)"
cd "$ROOT/reference-env"

drush() { docker compose exec -T drupal drush "$@"; }

# The settings to restore.
old_theme="$(drush config:get system.theme default --format=string | tr -d '\r')"
old_css="$(drush config:get system.performance css.preprocess --format=string | tr -d '\r')"
old_js="$(drush config:get system.performance js.preprocess --format=string | tr -d '\r')"
echo "saved: theme=$old_theme css.preprocess=$old_css js.preprocess=$old_js"
restore() {
    drush config:set -y system.theme default "$old_theme" >/dev/null
    drush config:set -y system.performance css.preprocess "$old_css" >/dev/null
    drush config:set -y system.performance js.preprocess "$old_js" >/dev/null
    drush cr >/dev/null
    rm -rf "$WORK"
    echo "restored: theme=$old_theme css.preprocess=$old_css js.preprocess=$old_js"
}
trap restore EXIT

drush config:set -y system.theme default claro >/dev/null
drush config:set -y system.performance css.preprocess 0 >/dev/null
drush config:set -y system.performance js.preprocess 0 >/dev/null

# Logged in as the administrator.
jar="$WORK/admin.jar"
curl -s -c "$jar" -b "$jar" -o /dev/null "$(drush uli --uri="$SITE" --no-browser | tr -d '\r')"

drush cr >/dev/null
curl -s -c "$jar" -b "$jar" -o "$OUT/cron_settings_php.html" "$SITE/admin/config/system/cron"

# The "Run cron" button: the form's build ID and token come from the page just captured.
bid="$(sed -n 's/.*name="form_build_id" value="\([^"]*\)".*/\1/p' "$OUT/cron_settings_php.html" | head -1)"
token="$(sed -n 's/.*name="form_token" value="\([^"]*\)".*/\1/p' "$OUT/cron_settings_php.html" | head -1)"
curl -s -c "$jar" -b "$jar" -D "$OUT/cron_settings_run_php.txt" -o /dev/null -X POST "$SITE/admin/config/system/cron" \
    --data-urlencode "form_build_id=$bid" --data-urlencode "form_token=$token" \
    --data-urlencode "form_id=system_cron_settings" --data-urlencode "op=Run cron" \
    --data-urlencode "logging=1" --data-urlencode "interval=10800"
curl -s -c "$jar" -b "$jar" -o "$OUT/cron_settings_run_next_php.html" "$SITE/admin/config/system/cron"

# /cron/{key}, anonymous.
key="$(drush state:get system.cron_key | tr -d '\r\n')"
curl -s -D "$OUT/cron_key_valid_php.txt" -o "$WORK/valid.body" "$SITE/cron/$key"
if [ -s "$WORK/valid.body" ]; then echo "warning: /cron/{key} has a body"; fi
drush cr >/dev/null
curl -s -D "$OUT/cron_key_invalid_php.txt" -o "$OUT/cron_key_invalid_php.html" "$SITE/cron/not-the-key"

# One `drush cron` and the cron channel's messages it logged, oldest first.
last="$(drush sql:query "SELECT COALESCE(MAX(wid), 0) FROM watchdog" | tr -d '\r\n ')"
drush cron 2>&1 | sed 's/^/drush cron: /'
drush sql:query "SELECT type, severity, message, variables FROM watchdog WHERE wid > $last ORDER BY wid" \
    > "$OUT/cron_watchdog_php.txt"
drush watchdog:show --type=cron --count=20 >"$WORK/watchdog.txt"
cat "$WORK/watchdog.txt"
