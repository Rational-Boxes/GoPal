#!/usr/bin/env bash
# Record the reference site's /user/password pages, its validation errors and the response
# headers of the routes the internal/site tests compare, into go-implentation/internal/site/testdata.
#
# The pages are captured as the earlier ones were: Claro as the default theme and CSS/JS
# aggregation off, with a cache rebuild before each page. The script notes the theme and
# aggregation settings first and puts them back at the end.
#
# The reference site has no sendmail, so submitting the form for the administrator only
# makes PHP's mail() fail; no mail leaves the container. Logged-in pages use `drush uli`.
#
#   scripts/reference-fixtures/capture_user_password.sh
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

# page NAME [curl arguments…]: the body to OUT/NAME, the headers to WORK/NAME.headers.
page() {
    local name="$1"
    shift
    drush cr >/dev/null
    curl -s -D "$WORK/$name.headers" -o "$OUT/$name" "$@"
}

# build_id FILE: the form build ID of the user_pass form in a captured page.
build_id() { sed -n 's/.*name="form_build_id" value="\([^"]*\)".*/\1/p' "$1" | head -1; }

# Anonymous.
page user_password_php.html "$SITE/user/password"
page user_password_name_query_php.html "$SITE/user/password?name=someone"
bid="$(build_id "$OUT/user_password_php.html")"
# Validation errors: an empty name, and one that is neither a username nor an email address.
page user_password_empty_php.html -X POST "$SITE/user/password" \
    --data-urlencode "name=" --data-urlencode "form_build_id=$bid" \
    --data-urlencode "form_id=user_pass" --data-urlencode "op=Submit"
page user_password_invalid_php.html -X POST "$SITE/user/password" \
    --data-urlencode "name=foo/bar" --data-urlencode "form_build_id=$bid" \
    --data-urlencode "form_id=user_pass" --data-urlencode "op=Submit"
# An unknown account: no mail is attempted; the status message is on the next page.
jar="$WORK/anon.jar"
curl -s -c "$jar" -b "$jar" -D "$OUT/user_password_unknown_post_php.txt" -o /dev/null -X POST "$SITE/user/password" \
    --data-urlencode "name=nobody-here" --data-urlencode "form_build_id=$bid" \
    --data-urlencode "form_id=user_pass" --data-urlencode "op=Submit"
curl -s -c "$jar" -b "$jar" -o "$OUT/user_password_unknown_next_php.html" "$SITE/user/login"
# The administrator's account (admin@example.com): mail() fails, as there is no sendmail.
rm -f "$jar"
curl -s -c "$jar" -b "$jar" -D "$OUT/user_password_admin_post_php.txt" -o /dev/null -X POST "$SITE/user/password" \
    --data-urlencode "name=admin" --data-urlencode "form_build_id=$bid" \
    --data-urlencode "form_id=user_pass" --data-urlencode "op=Submit"
curl -s -c "$jar" -b "$jar" -o "$OUT/user_password_admin_next_php.html" "$SITE/user/login"

# Logged in as the administrator.
jar="$WORK/admin.jar"
curl -s -c "$jar" -b "$jar" -o /dev/null "$(drush uli --uri="$SITE" --no-browser | tr -d '\r')"
page user_password_auth_php.html -c "$jar" -b "$jar" "$SITE/user/password"

# The response headers of each route, without the ones Apache and PHP add.
headers() {
    local label="$1"
    shift
    echo "== $label"
    curl -s -D - -o /dev/null "$@" | tr -d '\r' | grep -v -i '^\(date\|server\|x-powered-by\|content-length\|transfer-encoding\|vary\|set-cookie\):' | grep -v '^$'
}
{
    for p in /user/login /user/password /admin /user/0 /user/register /user/999 /nonexistent /user /user/logout /user/logout/confirm; do
        headers "GET $p" "$SITE$p"
    done
    headers "PUT /user/logout/confirm" -X PUT "$SITE/user/logout/confirm"
    for p in /user/1 /user/password /user/login /user/register /user/logout /user; do
        headers "GET $p (admin)" -c "$jar" -b "$jar" "$SITE$p"
    done
} > "$OUT/response_headers_php.txt"
# The body of a redirect (Symfony's RedirectResponse).
curl -s -o "$OUT/redirect_user_php.html" "$SITE/user"
