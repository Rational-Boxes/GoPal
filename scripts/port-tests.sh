#!/usr/bin/env bash
# Generate (or refresh) Go test skeletons for a Drupal PHPUnit test tree (doc 12 §4).
#
#   scripts/port-tests.sh core/tests/Drupal/Tests/Component component
#
# Each directory under the source holding *Test.php files becomes the Go package
# go-implentation/<dest>/<lowercased sub-path>, package <last segment>_test. Generated files are
# overwritten; hand files only get new stubs. drupal_tests rows are updated and expect.yaml is
# resynced.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SRC="${1:?drupal test dir, relative to drupal-latest}"
DEST="${2:?destination, relative to go-implentation}"
DRUPAL="$ROOT/drupal-latest"
GO="$ROOT/go-implentation"
cd "$GO"
go build -o "$GO/.bin/gopal-testport" ./cmd/gopal-testport
go build -o "$GO/.bin/gopal-testgate" ./cmd/gopal-testgate
find "$DRUPAL/$SRC" -name '*Test.php' -exec dirname {} \; | sort -u | while read -r dir; do
    rel="${dir#"$DRUPAL/$SRC"}"; rel="${rel#/}"
    pkgdir="$DEST${rel:+/$rel}"
    pkgdir="$(echo "$pkgdir" | tr '[:upper:]' '[:lower:]')"
    name="$(basename "$pkgdir")"
    # A package must not shadow a standard library package the code base uses everywhere
    # (Drupal\Core\Cache\Context would be "context"): prefix the parent's name.
    case "$name" in
        context|errors|time|sort|strings|bytes|fmt|io|log|errgroup|sync|path|url|http|json|html|template|reflect)
            parent="$(basename "$(dirname "$pkgdir")")"
            name="$parent$name"
            pkgdir="$(dirname "$pkgdir")/$name" ;;
    esac
    mkdir -p "$pkgdir"
    if ! ls "$pkgdir"/*.go 2>/dev/null | grep -qv '_test.go$'; then
        # core/tests/Drupal/Tests/<Namespace path> holds the tests of Drupal\<Namespace path>.
        sub="${SRC#*/Tests/}${rel:+/$rel}"
        ns="Drupal\\${sub//\//\\}"
        [[ "$SRC" == */Tests/* ]] || ns="(see $SRC/$rel)"
        printf '// Package %s is %s (Drupal 11.4.14).\n// Its tests are ported from %s.\npackage %s\n' \
            "$name" "$ns" "$SRC${rel:+/$rel}" "$name" > "$pkgdir/doc.go"
    fi
    "$GO/.bin/gopal-testport" -out "$pkgdir" -pkg "${name}_test" -root "$DRUPAL" -db "$ROOT/project-memory.db" "$dir"/*Test.php
    # Every class here triaged as skip: drop the package again if it holds only our doc.go.
    if [[ "$(ls "$pkgdir")" == "doc.go" ]] && grep -q "^// Its tests are ported from" "$pkgdir/doc.go"; then
        rm -r "$pkgdir"
        rmdir -p "$(dirname "$pkgdir")" 2>/dev/null || true
    fi
done
# Hand-written providers that the generator now converts itself are dead code.
python3 -I "$ROOT/scripts/prune-provider-stubs.py" "$GO/$DEST"
"$GO/.bin/gopal-testgate" sync -db "$ROOT/project-memory.db" -out "$GO/testkit/expect.yaml"
