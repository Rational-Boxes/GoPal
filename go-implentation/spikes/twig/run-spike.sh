#!/usr/bin/env bash
# Spike B: fetch Twig v3.31.1's integration fixtures (the version Drupal 11.4.14 locks) and
# measure both candidate engines. The Drupal corpus check runs when ../../../drupal-latest exists.
set -euo pipefail
cd "$(dirname "$0")"
if [ ! -d .cache/Twig/tests/Fixtures ]; then
  rm -rf .cache/Twig
  git clone -q --depth 1 --branch v3.31.1 https://github.com/twigphp/Twig .cache/Twig
fi
ARGS=(-fixtures .cache/Twig/tests/Fixtures -out .cache/results.json)
[ -d ../../../drupal-latest/core ] && ARGS+=(-drupal ../../../drupal-latest/core)
go build -o .cache/spike-b .
.cache/spike-b "${ARGS[@]}"
