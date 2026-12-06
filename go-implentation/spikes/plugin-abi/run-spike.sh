#!/usr/bin/env bash
# Runs Spike A (doc 10 Stage 0) end to end on the current platform.
# Output: a PASS/FAIL line per experiment. Exit status 1 if any check failed.
set -uo pipefail
cd "$(dirname "$0")"
O="out/$(go env GOOS)-$(go env GOARCH)"
rm -rf "$O"; mkdir -p "$O"
FAILS=0
pass() { printf 'PASS %-4s %s\n      %s\n' "$1" "$2" "$3"; }
fail() { printf 'FAIL %-4s %s\n      %s\n' "$1" "$2" "$3"; FAILS=$((FAILS+1)); }
expect() { # id, description, output, grep-pattern
  if grep -qE "$4" <<<"$3"; then pass "$1" "$2" "$(head -c 400 <<<"$3")"; else fail "$1" "$2" "$(head -c 400 <<<"$3")"; fi
}

echo "== platform: $(go env GOOS)/$(go env GOARCH), $(go version | cut -d' ' -f3)"
echo "== builds"
./build.sh "$O/v1" || exit 1
./build.sh "$O/v2" --beta-version v2 || exit 1
./build.sh "$O/drift" --only beta --sdk-drift || exit 1
./build.sh "$O/tags" --only beta --tags gopal_spike_extra || exit 1
./build.sh "$O/stale" --only beta --stamp-abi sha256:stale-stamp || exit 1
# the stale variant: honest code, but its manifest claims the host's ABI
sed -i.bak "s/\"abi\": \"[^\"]*\"/\"abi\": \"$(sed -n 's/.*"abi": "\([^"]*\)".*/\1/p' "$O/v1/beta.module.json")\"/" "$O/stale/beta.module.json" && rm "$O/stale/beta.module.json.bak"
OLDGO="${SPIKE_OLD_GO:-go1.27.3}"
if ./build.sh "$O/oldgo" --only beta --go "$OLDGO" >/dev/null 2>&1; then GOTEST=1; else GOTEST=0; echo "(could not fetch $OLDGO; skipping toolchain-mismatch case)"; fi
for d in drift tags stale oldgo; do [ -d "$O/$d" ] && cp "$O/v1/alpha.so" "$O/v1/alpha.module.json" "$O/$d/"; done
H="$O/v1/host"

echo; echo "== E1, E3, E4, E5: in-process scenario"
"$H" scenario "$O/v1" "$O/v2" || FAILS=$((FAILS+1))

out="$("$H" same-path "$O/v1" "$O/v2" 2>&1)"
expect E5d "rebuilt .so atomically replaced at the SAME path (fresh process): plugin.Open returns the old cached code, no error" "$out" "version=v1 err=<nil>; after replacing the file: same handle=true version=v1 err=<nil>"

echo; echo "== E2: mismatched builds"
out="$("$H" load "$O/drift" alpha beta 2>&1)"
expect E2a "SDK source differs: refused by the manifest check, before plugin.Open" "$out" "refused before plugin.Open: ABI"
out="$("$H" open-raw "$O/v1/alpha.so" "$O/drift/beta.so" 2>&1)"
expect E2b "same drifted .so opened WITHOUT the check: Go's own error" "$out" "beta.so: err=.*different version of package"
out="$("$H" load "$O/tags" alpha beta 2>&1)"
expect E2c "different build tags: refused before plugin.Open" "$out" "refused before plugin.Open: ABI"
out="$("$H" open-raw "$O/v1/alpha.so" "$O/tags/beta.so" 2>&1)"
expect E2d "tag-built .so opened WITHOUT the check" "$out" "beta.so: err=.*different version of package"
out="$("$H" load "$O/stale" alpha beta 2>&1)"
expect E2e "stale manifest (claims the right ABI): caught by the GopalABI stamp after open" "$out" "stale manifest"
if [ "$GOTEST" = 1 ]; then
  out="$("$H" load "$O/oldgo" alpha beta 2>&1)"
  expect E2f "built with $OLDGO: refused before plugin.Open" "$out" "refused before plugin.Open: built for .* with $OLDGO"
  out="$("$H" open-raw "$O/v1/alpha.so" "$O/oldgo/beta.so" 2>&1)"
  expect E2g "$OLDGO .so opened WITHOUT the check" "$out" "beta.so: err=.*(different version|built with a different)"
fi

echo; echo "== E3d: panic in a goroutine started by a module"
out="$("$H" call "$O/v1" beta.goroutine_panic x 2>&1)"; code=$?
expect E3d "a goroutine panic is NOT recoverable by the host: the process dies" "exit code=$code; $out" "^exit code=2; panic: panic in a module goroutine"

echo; echo "== E6: graceful restart that upgrades a module"
REL="$O/releases"; mkdir -p "$REL"; cp -R "$O/v1" "$REL/v1"; cp -R "$O/v2" "$REL/v2"; mkdir -p "$REL/broken"
cp "$O/v1/alpha.so" "$O/v1/alpha.module.json" "$O/drift/beta.so" "$O/drift/beta.module.json" "$REL/broken/"
ln -sfn v1 "$REL/current"
PORT=$((20000 + RANDOM % 20000))
"$REL/v1/host" serve "$REL/current" "127.0.0.1:$PORT" 2>"$O/serve.log" &
for i in $(seq 50); do curl -fs "127.0.0.1:$PORT/version" >/dev/null 2>&1 && break; sleep 0.1; done
PID1="$(cat "$REL/current.pid")"
# continuous load: one request every 20 ms, recording every status code
( for i in $(seq 250); do curl -s -o /dev/null -w '%{http_code}\n' "127.0.0.1:$PORT/version"; sleep 0.02; done ) >"$O/codes.txt" &
LOAD=$!
curl -s "127.0.0.1:$PORT/slow?arg=2500" >"$O/slow.txt" &
SLOW=$!
sleep 0.5
# E6b first: a broken release must not take the site down
ln -sfn broken "$REL/current"; kill -HUP "$PID1"; sleep 1.5
v_after_broken="$(curl -s "127.0.0.1:$PORT/version")"
# E6a: the real upgrade
ln -sfn v2 "$REL/current"; kill -HUP "$PID1"
wait "$SLOW"; wait "$LOAD"
v_after="$(curl -s "127.0.0.1:$PORT/version")"
PID2="$(cat "$REL/current.pid")"
kill -TERM "$PID2" 2>/dev/null; sleep 0.5
non200="$(grep -vc '^200$' "$O/codes.txt")"
expect E6a "SIGHUP → new process loads beta v2, inherits the socket; old process drains" \
  "before: pid $PID1 v1; after: $v_after; non-200 responses during restart: $non200 of $(wc -l <"$O/codes.txt" | tr -d ' ')" \
  "v2.*non-200 responses during restart: 0 of"
expect E6b "a broken release (ABI mismatch) fails to boot; the old process keeps serving" \
  "after HUP to broken release: $v_after_broken | $(grep -m1 'cannot boot' "$O/serve.log")" "pid=$PID1 v1.*cannot boot release broken"
expect E6c "an in-flight request (2.5 s) started before the restart completes on the old code" "$(cat "$O/slow.txt")" "pid=$PID1 slept 2500ms in v1"

echo; echo "== $FAILS failed group(s)"
[ "$FAILS" -eq 0 ]
