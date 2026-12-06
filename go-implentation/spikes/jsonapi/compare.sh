#!/usr/bin/env bash
# Spike C differential check (doc 11 §5): send the same requests to the reference Drupal site
# and to the Go port, then compare status, selected headers and the body byte for byte.
# Needs reference-env running (reference-env/install.sh). Exit 1 on any unexpected difference.
set -uo pipefail
cd "$(dirname "$0")"
DRUPAL=http://127.0.0.1:8088
GO_ADDR=127.0.0.1:8089
HOST=127.0.0.1:8088  # the Go port is asked with Drupal's Host header, so absolute links compare equal
OUT="$(mktemp -d)"; trap 'kill $SRV 2>/dev/null; rm -rf "$OUT"' EXIT
go build -o "$OUT/spike-c" . || exit 1
"$OUT/spike-c" -addr "$GO_ADDR" 2>"$OUT/server.log" & SRV=$!
for i in $(seq 50); do curl -s -o /dev/null "http://$GO_ADDR/" && break; sleep 0.1; done

# Headers that must match, and accepted differences (would live in conformance/allowlist.yaml).
COMPARED="content-type cache-control content-language x-content-type-options x-frame-options expires link"
ALLOWED="x-generator: product name, deliberately not 'Drupal 11' | x-drupal-cache, x-drupal-dynamic-cache: caches arrive in Stage 3"

uuids=$(docker exec gopal-reference-db-1 psql -U drupal drupal -At -c "SELECT uuid FROM node WHERE type='article' ORDER BY nid")
# Known gaps: expected to differ until the named stage. A gap that starts passing is reported,
# so this list is always kept current (the doc 12 expected-failures rule).
KNOWN_GAPS='?_format=json:route format negotiation (406, json/xml error bodies), doc 05, Stage 3'
FAIL=0; N=0; XFAIL=0
for path in $(for u in $uuids; do echo "/jsonapi/node/article/$u"; done) \
            /jsonapi/node/article/00000000-0000-4000-8000-000000000000 /jsonapi/node/article/not-a-uuid \
            $(for q in "foo=bar" "foo=1&bar=2" "zeta_x=1&alpha_y=2" "a_b=x%2Fy%20z&a_b=2" "resourceVersion=id%3A1" \
                       "fooBar=1&é_x=1" "_format=api_json" "_format=json" "x-=1" "page%5Blimit%5D=1&a_b%5B%5D=1&a_b%5B%5D=2"; do
                echo "/jsonapi/node/article/$(head -1 <<<"$uuids")?$q"; done); do
  N=$((N+1))
  curl -s -D "$OUT/d.h" -o "$OUT/d.b" "$DRUPAL$path"
  curl -s -D "$OUT/g.h" -o "$OUT/g.b" -H "Host: $HOST" "http://$GO_ADDR$path"
  problems=""
  ds=$(head -1 "$OUT/d.h" | cut -d' ' -f2); gs=$(head -1 "$OUT/g.h" | cut -d' ' -f2)
  [ "$ds" = "$gs" ] || problems+=" status ${ds} vs ${gs};"
  for h in $COMPARED; do
    dv=$(grep -i "^$h:" "$OUT/d.h" | tr -d '\r' | cut -d' ' -f2-); gv=$(grep -i "^$h:" "$OUT/g.h" | tr -d '\r' | cut -d' ' -f2-)
    [ "$dv" = "$gv" ] || problems+=" header ${h}: '${dv}' vs '${gv}';"
  done
  if ! cmp -s "$OUT/d.b" "$OUT/g.b"; then
    problems+=" body differs at byte $(cmp "$OUT/d.b" "$OUT/g.b" | grep -o 'byte [0-9]*' | cut -d' ' -f2);"
    python3 -I -c "
import sys; d=open(sys.argv[1],'rb').read(); g=open(sys.argv[2],'rb').read()
i=next((k for k in range(min(len(d),len(g))) if d[k]!=g[k]), min(len(d),len(g)))
print('      drupal:', d[max(0,i-80):i+80]); print('      go    :', g[max(0,i-80):i+80])" "$OUT/d.b" "$OUT/g.b"
  fi
  gap=""
  while IFS= read -r g; do [ -n "$g" ] && [[ "$path" == *"${g%%:*}" ]] && gap="${g#*:}"; done <<<"$KNOWN_GAPS"
  if [ -z "$problems" ] && [ -z "$gap" ]; then
    echo "PASS $ds $(wc -c <"$OUT/d.b" | tr -d ' ') bytes identical  $path"
  elif [ -z "$problems" ]; then
    echo "XPASS (known gap now passes: remove it from KNOWN_GAPS) $path"; FAIL=$((FAIL+1))
  elif [ -n "$gap" ]; then
    echo "XFAIL $path: known gap ($gap)"; XFAIL=$((XFAIL+1))
  else
    echo "FAIL $path:$problems"; FAIL=$((FAIL+1))
  fi
done
echo "accepted differences: $ALLOWED"
echo "== $((N-FAIL-XFAIL))/$N requests identical, $XFAIL known gap(s), $FAIL failure(s)"
[ "$FAIL" -eq 0 ]
