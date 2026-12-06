# go-implentation

Go source for GoPal. Layout and rules: `../design-documents/02-architecture.md` §3.

| Path | Contents | Stage |
|---|---|---|
| `cmd/gopal` | Host binary | skeleton |
| `sdk/` | Module contract (doc 03 §4) | Stage 1 API skeleton |
| `internal/buildinfo` | Values stamped at build time | skeleton |
| `component/` | `Drupal\Component` equivalents with their ported tests (red until Stage 2) | Stage 1 |
| `testkit/` | Harness for ported Drupal tests; `expect.yaml` is the expected-failure list | Stage 1 |
| `cmd/gopal-testport` | PHPUnit class → Go test skeleton (doc 12 §4) | Stage 1 |
| `cmd/gopal-testgate` | CI gate over ported tests | Stage 1 |
| `spikes/plugin-abi` | Spike A: stdlib plugins ([RESULTS](spikes/plugin-abi/RESULTS.md)) | done |
| `spikes/jsonapi` | Spike C: one JSON:API GET vs Drupal ([RESULTS](spikes/jsonapi/RESULTS.md)) | done |
| `spikes/twig` | Spike B: Twig engine choice ([RESULTS](spikes/twig/RESULTS.md)) | done |

```sh
go build ./...                                   # from this directory; go.work includes the spikes
go run ./cmd/gopal-testgate check ./...          # tests: ported Drupal tests are expected red until implemented
../scripts/port-tests.sh core/tests/Drupal/Tests/Component component   # (re)generate ported tests
spikes/plugin-abi/run-spike.sh       # needs cgo
```
