#!/usr/bin/env bash
# Re-create ./drupal-latest (the reference Drupal source; not tracked in git).
# The version is pinned in project-memory.db (meta.drupal_reference_version).
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="${1:-$(sqlite3 project-memory.db "SELECT value FROM meta WHERE key='drupal_reference_version'")}"
MD5_EXPECTED="${DRUPAL_MD5:-}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
curl -fsSL -o "$TMP/drupal.tar.gz" "https://ftp.drupal.org/files/projects/drupal-${VERSION}.tar.gz"
if [ -z "$MD5_EXPECTED" ]; then
  MD5_EXPECTED="$(curl -fsSL https://updates.drupal.org/release-history/drupal/current \
    | grep -oE "drupal-${VERSION}\.tar\.gz</url><archive_type>tar\.gz</archive_type><md5>[0-9a-f]+" | grep -oE '[0-9a-f]{32}$')"
fi
MD5_ACTUAL="$( (md5 -q "$TMP/drupal.tar.gz" 2>/dev/null) || md5sum "$TMP/drupal.tar.gz" | cut -d' ' -f1)"
[ "$MD5_ACTUAL" = "$MD5_EXPECTED" ] || { echo "MD5 mismatch: $MD5_ACTUAL != $MD5_EXPECTED" >&2; exit 1; }
rm -rf drupal-latest && mkdir drupal-latest
tar -xzf "$TMP/drupal.tar.gz" -C drupal-latest --strip-components=1
echo "drupal-latest/ = Drupal ${VERSION} (md5 ${MD5_ACTUAL})"
