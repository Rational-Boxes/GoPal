#!/usr/bin/env bash
# Writes Gopal's Twig fork (core/twig) as a patch against the upstream Zahgon/Twig commit it
# was forked from, with import paths mapped back to upstream's, to core/twig/.upstream/fork.patch.
# See core/twig/FORK.md.
set -euo pipefail
cd "$(dirname "$0")/../go-implentation"
UPSTREAM_VERSION=v0.0.0-20261023063000-be8427e54f91
GOPAL=github.com/Rational-Boxes/GoPal/go-implentation/core/twig
OUT=core/twig/.upstream
src=$(GOFLAGS=-mod=mod go mod download -json "github.com/Zahgon/Twig@$UPSTREAM_VERSION" | sed -n 's/.*"Dir": "\(.*\)",/\1/p')
rm -rf "$OUT"
mkdir -p "$OUT/a" "$OUT/b/internal"
# a: upstream, limited to what the fork copied.
cp "$src"/*.go "$src/LICENSE" "$OUT/a/"
mkdir -p "$OUT/a/internal" "$OUT/a/cli" "$OUT/a/testdata"
cp -R "$src/internal/php" "$OUT/a/internal/php"
cp "$src"/cli/*.go "$OUT/a/cli/"
cp "$src"/testdata/* "$OUT/a/testdata/"
# b: the fork, laid out and imported as upstream is.
cp core/twig/*.go core/twig/LICENSE "$OUT/b/"
cp -R core/twig/php "$OUT/b/internal/php"
mkdir -p "$OUT/b/cli" "$OUT/b/testdata"
cp core/twig/cli/*.go "$OUT/b/cli/"
cp core/twig/testdata/* "$OUT/b/testdata/"
chmod -R u+w "$OUT"
find "$OUT/b" -name '*.go' -exec sed -i.bak \
    -e "s#\"$GOPAL/php\"#\"github.com/twigphp/twig/internal/php\"#" \
    -e "s#\"$GOPAL\"#\"github.com/twigphp/twig\"#" {} +
find "$OUT/b" -name '*.bak' -delete
(cd "$OUT" && diff -ruN a b > fork.patch) || true
echo "$OUT/fork.patch: $(grep -c '^+++ ' "$OUT/fork.patch") files changed against upstream $UPSTREAM_VERSION"
