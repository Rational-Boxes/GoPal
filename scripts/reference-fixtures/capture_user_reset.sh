#!/usr/bin/env bash
# Record the reference site's one-time login (password reset) flow into
# go-implentation/internal/site/testdata: the user.reset, user.reset.form and
# user.reset.login answers, the confirm pages and the messages of expired, used and invalid
# links.
#
# The pages are captured as the earlier ones were: Claro as the default theme and CSS/JS
# aggregation off. The script notes the theme and aggregation settings first and puts them
# back at the end. It also creates a user "resettest" that has never logged in (the "Set
# password" page and the "Another user" warning) and deletes it at the end.
#
# The flow uses the administrator's account (uid 1), so the administrator's last login time
# changes, which invalidates earlier one-time links.
#
#   scripts/reference-fixtures/capture_user_reset.sh
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
OUT="$ROOT/go-implentation/internal/site/testdata"
SITE="http://127.0.0.1:8088"
WORK="$(mktemp -d)"
FLOW="$OUT/user_reset_flow_php.txt"
cd "$ROOT/reference-env"

drush() { docker compose exec -T drupal drush "$@"; }

# The settings to restore.
old_theme="$(drush config:get system.theme default --format=string | tr -d '\r')"
old_css="$(drush config:get system.performance css.preprocess --format=string | tr -d '\r')"
old_js="$(drush config:get system.performance js.preprocess --format=string | tr -d '\r')"
echo "saved: theme=$old_theme css.preprocess=$old_css js.preprocess=$old_js"
restore() {
    drush user:cancel -y --delete-content resettest >/dev/null 2>&1 || true
    drush config:set -y system.theme default "$old_theme" >/dev/null
    drush config:set -y system.performance css.preprocess "$old_css" >/dev/null
    drush config:set -y system.performance js.preprocess "$old_js" >/dev/null
    drush cr >/dev/null
    rm -rf "$WORK"
    echo "restored: theme=$old_theme css.preprocess=$old_css js.preprocess=$old_js; resettest deleted"
}
trap restore EXIT

drush config:set -y system.theme default claro >/dev/null
drush config:set -y system.performance css.preprocess 0 >/dev/null
drush config:set -y system.performance js.preprocess 0 >/dev/null
drush cr >/dev/null

# A user that has never logged in.
drush user:create resettest --mail=resettest@example.com >/dev/null
tuid="$(drush user:information resettest --field=uid | tr -d '\r ')"
echo "resettest: uid $tuid"

# link UID: a one-time login URL (user.reset) for the account, generated now.
link() {
    drush php:eval "echo \Drupal::service(\Drupal\user\OneTimeAuthentication::class)->generateOneTimeLoginUrl(\Drupal\user\Entity\User::load($1))->toString();" --uri="$SITE" | tr -d '\r'
}

# step LABEL JAR URL [curl arguments…]: a request with the cookie jar; its status line and
# Location header go to the flow transcript, its body to WORK/last.html. The resettest uid
# is written as TUID.
step() {
    local label="$1" jar="$2" url="$3"
    shift 3
    echo "== $label" >> "$FLOW"
    curl -s -c "$jar" -b "$jar" -D "$WORK/last.headers" -o "$WORK/last.html" "$@" "$url"
    tr -d '\r' < "$WORK/last.headers" | grep -i '^HTTP/\|^location:' | sed -E "s#/user/reset/$tuid(/|\$)#/user/reset/TUID\1#" >> "$FLOW"
}

# location: the Location header of the last step.
location() { tr -d '\r' < "$WORK/last.headers" | sed -n 's/^[Ll]ocation: //p'; }

# keep NAME: the body of the last step to OUT/NAME.
keep() { cp "$WORK/last.html" "$OUT/$1"; }

: > "$FLOW"
now="$(date +%s)"

# Anonymous, the administrator's link: the redirect to user.reset.form, the confirm page,
# the confirm page again (the session values are gone), the login.
jar="$WORK/anon.jar"
l1="$(link 1)"
step "anonymous: link" "$jar" "$l1"
step "anonymous: confirm page" "$jar" "$SITE/user/reset/1"
keep user_reset_form_php.html
step "anonymous: confirm page again" "$jar" "$SITE/user/reset/1"
keep user_reset_form_again_php.html
bid="$(sed -n 's/.*name="form_build_id" value="\([^"]*\)".*/\1/p' "$OUT/user_reset_form_php.html" | head -1)"
step "anonymous: log in (form submission)" "$jar" "$l1/login" -X POST \
    --data-urlencode "form_build_id=$bid" --data-urlencode "form_id=user_pass_reset" --data-urlencode "op=Log in"
next="$(location)"
step "logged in: edit page" "$jar" "$next"
keep user_reset_login_next_php.html
step "logged in: user.reset.login again" "$jar" "$l1/login"
step "logged in: user.reset.form" "$jar" "$SITE/user/reset/1"
# The administrator's own link (still valid) while logged in: user_logout() and the same
# link again.
l2="$(link 1)"
step "logged in: own link" "$jar" "$l2"
step "logged out: own link again" "$jar" "$l2"
step "logged out: own link again (confirm page)" "$jar" "$SITE/user/reset/1"
# The used link: the login time changed, so the hash no longer matches.
step "anonymous: used link" "$jar" "$l1"
step "anonymous: used link (next page)" "$jar" "$SITE/user/password"
keep user_reset_used_next_php.html

# Expired, invalid and unknown links, each in a fresh session.
fresh() { rm -f "$WORK/fresh.jar"; echo "$WORK/fresh.jar"; }
jar="$(fresh)"
step "anonymous: expired link" "$jar" "$SITE/user/reset/1/$((now - 86401))/expiredhash"
step "anonymous: expired link (next page)" "$jar" "$SITE/user/password"
keep user_reset_expired_next_php.html
jar="$(fresh)"
step "anonymous: expired link, login" "$jar" "$SITE/user/reset/1/$((now - 86401))/expiredhash/login"
jar="$(fresh)"
step "anonymous: invalid hash" "$jar" "$SITE/user/reset/1/$now/invalidhash"
step "anonymous: invalid hash (next page)" "$jar" "$SITE/user/password"
keep user_reset_invalid_next_php.html
jar="$(fresh)"
step "anonymous: invalid hash, login" "$jar" "$SITE/user/reset/1/$now/invalidhash/login"
jar="$(fresh)"
step "anonymous: future timestamp" "$jar" "$SITE/user/reset/1/$((now + 3600))/invalidhash"
jar="$(fresh)"
step "anonymous: unknown user" "$jar" "$SITE/user/reset/999/$now/invalidhash"
keep user_reset_unknown_php.html
for p in "/user/reset/999/$now/invalidhash/login" "/user/reset/0/$now/invalidhash" "/user/reset/abc/$now/invalidhash" \
    "/user/reset/01/$now/invalidhash" "/user/reset/1" "/user/reset/1/abc/invalidhash" "/user/reset/1/12abc/invalidhash" \
    "/user/reset/1/1.5/invalidhash"; do
    jar="$(fresh)"
    step "anonymous: $p" "$jar" "$SITE$p"
done

# A user that has never logged in: the "Set password" page.
jar="$(fresh)"
l3="$(link "$tuid")"
step "anonymous: first login link" "$jar" "$l3"
step "anonymous: first login confirm page" "$jar" "$SITE/user/reset/$tuid"
keep user_reset_form_first_php.html

# Logged in as the administrator (drush uli is a user.reset.login link): another user's
# link, and an invalid link.
jar="$WORK/admin.jar"
step "drush uli" "$jar" "$(drush uli --uri="$SITE" --no-browser | tr -d '\r')"
step "admin: another user's link" "$jar" "$l3"
step "admin: another user's link (next page)" "$jar" "$SITE/user/password"
keep user_reset_other_user_next_php.html
step "admin: unknown user's link" "$jar" "$SITE/user/reset/999/$now/invalidhash"
step "admin: unknown user's link (next page)" "$jar" "$SITE/user/password"
keep user_reset_other_invalid_next_php.html
step "admin: another user's link, wrong hash" "$jar" "$SITE/user/reset/$tuid/$now/invalidhash"
step "admin: user.reset.login" "$jar" "$SITE/user/reset/$tuid/$now/invalidhash/login"
