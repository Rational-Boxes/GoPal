#!/usr/bin/env bash
# Stand-in for gopal-build (doc 03 §5): builds host + plugins with identical flags,
# computes the ABI fingerprint, stamps it into the host and each plugin, and writes
# a sidecar manifest per module.
#
#   build.sh OUT [--only beta] [--beta-version v2] [--tags T] [--sdk-drift]
#                [--stamp-abi X] [--go goX.Y.Z]
#
# The source is copied to OUT/src first, so variants never touch the tree.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
OUT="$1"; shift
ONLY="" BETA_VERSION="" TAGS="" DRIFT="" STAMP="" GOVER=""
while [ $# -gt 0 ]; do
  case "$1" in
    --only) ONLY="$2"; shift 2 ;;
    --beta-version) BETA_VERSION="$2"; shift 2 ;;
    --tags) TAGS="$2"; shift 2 ;;
    --sdk-drift) DRIFT=1; shift ;;
    --stamp-abi) STAMP="$2"; shift 2 ;;
    --go) GOVER="$2"; shift 2 ;;
    *) echo "unknown option $1" >&2; exit 2 ;;
  esac
done
mkdir -p "$OUT"; OUT="$(cd "$OUT" && pwd)"
rm -rf "$OUT/src"; mkdir -p "$OUT/src"
( cd "$HERE" && tar --exclude='./out*' -cf - go.mod sdk modules host ) | tar -xf - -C "$OUT/src"
cd "$OUT/src"
[ -n "$BETA_VERSION" ] && sed -i.bak "s/const Version = \"v1\"/const Version = \"$BETA_VERSION\"/" modules/beta/version.go && rm modules/beta/version.go.bak
[ -n "$DRIFT" ] && printf 'package sdk\n\n// Drift simulates a host release whose SDK source differs.\nconst Drift = 1\n' > sdk/drift.go
if [ -n "$GOVER" ]; then export GOTOOLCHAIN="$GOVER"; fi
export CGO_ENABLED=1
export GOWORK=off  # the copied tree in OUT/src is its own module, not part of ../../go.work
FLAGS=(-trimpath)
[ -n "$TAGS" ] && FLAGS+=(-tags "$TAGS")

# The ABI fingerprint: toolchain, target, flags, dependency list, and the source of
# every package a module may share with the host (the SDK and the api packages).
GOV="$(go env GOVERSION)"
ABI="sha256:$( {
  echo "$GOV"; go env GOOS GOARCH; echo "flags=${FLAGS[*]}"
  go list -m all
  find sdk modules/*/api -name '*.go' | LC_ALL=C sort | while read -r f; do
    # every file is hashed; which build tags apply is covered by flags= above
    printf '%s ' "$f"; shasum -a 256 < "$f"
  done
} | shasum -a 256 | cut -d' ' -f1)"
PLUGIN_ABI="${STAMP:-$ABI}"

if [ -z "$ONLY" ]; then
  go build "${FLAGS[@]}" -ldflags "-X main.hostABI=$ABI" -o "$OUT/host" ./host
fi
for m in alpha beta; do
  [ -n "$ONLY" ] && [ "$ONLY" != "$m" ] && continue
  go build "${FLAGS[@]}" -buildmode=plugin -ldflags "-X main.GopalABI=$PLUGIN_ABI" -o "$OUT/$m.so" "./modules/$m/plugin"
  cat > "$OUT/$m.module.json" <<JSON
{ "name": "$m", "version": "${BETA_VERSION:-v1}", "abi": "$ABI", "go": "$GOV",
  "goos": "$(go env GOOS)", "goarch": "$(go env GOARCH)" }
JSON
done
echo "built $(basename "$OUT"): go=$GOV abi=${ABI:0:19}… ${ONLY:+only=$ONLY}${TAGS:+ tags=$TAGS}${DRIFT:+ sdk-drift}${STAMP:+ stamped=$STAMP}"
