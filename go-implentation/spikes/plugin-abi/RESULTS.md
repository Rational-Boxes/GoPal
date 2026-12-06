# Spike A: Go stdlib plugins (Stage 0, doc 10)

**Date:** 2026-12-05. **Toolchain:** go1.27.4 (Homebrew on macOS; `golang:1.27.4-bookworm` for Linux).
**Verdict: green on all three target platforms.** 23 of 23 checks pass on each:

| Platform | How it ran | Result |
|---|---|---|
| darwin/arm64 | native | 23/23 |
| linux/arm64 | Docker, native arm64 | 23/23 |
| linux/amd64 | Docker, **emulated** on Apple silicon | 23/23 (repeat on real amd64 hardware in CI) |

Reproduce with `./run-spike.sh` (needs Go 1.27.4 and cgo). For Linux, run:
`docker run --rm --platform linux/amd64 -v "$PWD":/spike -w /spike -e GOFLAGS=-buildvcs=false golang:1.27.4-bookworm ./run-spike.sh`.

## What was built

| Piece | Stands in for |
|---|---|
| `sdk/` | `gopal/sdk`: typed hooks (`DefineHook`, `Implement`, `Each`), services (`Provide`, `Get`), named controllers, immutable `Kernel` snapshot, panic recovery that names the module |
| `modules/alpha` + `alpha/api` | A module that defines a hook and provides a service, with an `api` package other modules import |
| `modules/beta` | A module that implements alpha's hook and uses alpha's service through `alpha/api` |
| `modules/*/plugin/main.go` | The doc 03 §3 shim: `var GopalABI string` + `func GopalModule() sdk.Module` |
| `build.sh` | `gopal-build`: identical flags (`-trimpath`, cgo), ABI fingerprint, `-X` stamping, sidecar `<name>.module.json` |
| `host/` | The loader sequence of doc 03 §5 (manifest check → `plugin.Open` → stamp check → `GopalModule`), `atomic.Pointer[Kernel]` swaps, and a server that restarts by passing its listening socket to a new process |

The ABI fingerprint is `sha256` over:
- `go env GOVERSION`, GOOS/GOARCH, the build flags and tags
- `go list -m all`
- the content of every file in `sdk/` and `modules/*/api/`

## Results

| ID | Question | Observed |
|---|---|---|
| E1a/b | Can two plugins share an `api` package, and can a service created in one plugin be used through an interface in another? | **Yes.** beta type-asserts alpha's service to `api.Counter`, and the instance is shared. |
| E2a, c | Does the manifest check catch a plugin built from different SDK source, or with different build tags, **before** `plugin.Open`? | **Yes.** Refused with "ABI … does not match host ABI …; rebuild the module". |
| E2f | …built with a different Go patch release (go1.27.3 vs go1.27.4)? | **Yes.** Refused on the manifest's `go` field. |
| E2b, d, g | What does Go itself say if the check is skipped? | `plugin was built with a different version of package …/sdk` (or `… package runtime` for the toolchain case). The check is still needed: the error appears only after `dlopen`, and the library then stays mapped. |
| E2e | A stale manifest that claims the right ABI? | **Caught** by the `GopalABI` stamp after open. The code is mapped by then and cannot be unloaded, so the manifest check should stay the primary gate. |
| E3a–c | Are panics in hooks and controllers recovered? | **Yes.** They become `*sdk.PanicError` naming the module. Other implementations still run, and the process carries on. |
| E3d | A panic in a goroutine the module started itself? | **Not recoverable: the process exits (code 2).** This confirms the doc 03 §4 invariant 3: modules may start goroutines only through a host API that wraps them in `recover`. |
| E4a–c | Disable and re-enable without restarting? | **Yes.** Snapshot swaps work. A request pinned to the old snapshot still sees the old module set. Re-opening returns the same `*plugin.Plugin`, and the new snapshot gets fresh service instances. |
| E5a | Open a byte-identical copy of an already-loaded `.so` from a different path? | **Fails:** `plugin already loaded`. |
| E5b | Open a rebuilt (v2) module from a different path in the same process? | **Fails:** `plugin already loaded`. The plugin path Go assigns is the same across rebuilds of one module. |
| E5d | Replace the `.so` file at the **same** path (atomic rename), then open it again? | **No error, but the old code is returned.** `plugin.Open` caches by path, so this is a **silent stale load**. |
| E5c | Is the process healthy after a failed open? | **Yes.** |
| E6a | Graceful restart that upgrades a module? | **Yes.** On SIGHUP a new process inherits the socket, loads beta v2 and reports ready; the old one drains. **0 non-200 responses out of 250** requests sent during the switch. |
| E6b | Restart into a broken release? | The new process refuses the release (ABI mismatch) and exits. **The old process keeps serving v1.** |
| E6c | A request in flight during the restart? | A 2.5 s request started before the restart completed on the old process with the old code. |

**Measurements:**
- **Plugin size:** a trivial module is about 4.1 MB on darwin/arm64 and 4.8 MB on linux/amd64. Each `.so` carries its own copy of the runtime, reflection and type data. Expect the 75 core modules to need several hundred MB of disk. Memory has to be measured with real modules in the Stage 1 skeleton.
- **Load time:** loading two plugins and building a snapshot takes about 10 ms.

## Consequences for the design (applied to doc 03)

1. **Treat each module's file path as canonical.** A process must open each module from exactly one path. Never open copies, and never use versioned paths inside one process (E5a, E5b).
2. **Detect stale loads.** At open, the loader records the file's identity (device, inode, size, mtime) and its sha256. Before a cached handle is reused, it checks that identity again. If the file has changed, the result is "module upgraded on disk: restart required", never the stale code (E5d).
3. **Upgrade by release directory plus graceful restart.** Every upgrade uses the E6 pattern: release directories, a `current` link, socket hand-off, readiness signal, drain. **Roll back automatically if the new process cannot boot** (E6b). `tableflip` or systemd socket activation stay options, but the stdlib-only version is about 100 lines.
4. **Keep the manifest gate before `plugin.Open`.** Keep the stamp check after it as a second line of defence (E2).
5. **Wrap goroutines.** Ban the `go` statement in module code (`gopal-build vet`). The host offers `r.Background` and `sdk.Go(ctx, fn)`, which wrap `recover` (E3d).
6. **Mind the size overhead.** About 4–5 MB per module is acceptable for servers and containers. The static-link build (doc 03 §8) stays the answer for small or single-file deployments.

## Not covered here

- The static-link (`gopal_static`) build of the same modules.
- The race detector across plugins.
- A third-party dependency at mismatched versions. The fingerprint covers it through `go list -m all`, but it was not exercised.
- Linux amd64 on real hardware.
