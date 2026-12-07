# go-implentation

Go source for GoPal. Layout and rules: `../design-documents/02-architecture.md` §3. A guide to the packages and the files to read first: [STRUCTURE.md](STRUCTURE.md).

| Path | Contents | Stage |
|---|---|---|
| `cmd/gopal` | Host binary: `install`, `serve` | login demo |
| `internal/site` | Site assembly and HTTP handler for the ported modules and Claro | login demo |
| `core/`, `modules/`, `themes/claro` | `Drupal\Core`, modules (block, help, system, user) and Claro, ported so far | Stage 2 |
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

## Demo: a page and the administrator login

Gopal serves Drupal's login page (byte-identical to Drupal 11's with Claro), logs the
administrator in and out, and shows the account page and `/admin`. It needs PostgreSQL and a
Drupal 11 checkout, whose templates, CSS, JavaScript and YAML files it uses
(`../drupal-latest`, see `../scripts/`).

```sh
go build -o .bin/gopal ./cmd/gopal
# An empty database; with the reference environment: 127.0.0.1:55432, user drupal.
psql -h 127.0.0.1 -p 55432 -U drupal -d drupal -c 'CREATE DATABASE gopal'
.bin/gopal install -db-port 55432 -db-user drupal -db-password drupal -admin-pass 'choose one'
.bin/gopal serve   -db-port 55432 -db-user drupal -db-password drupal -addr 127.0.0.1:8090
```

Then open http://127.0.0.1:8090/user/login and log in as `admin`. Pages Gopal does not have yet
answer 501. `go test ./internal/site` runs the same flow against a throwaway PostgreSQL and
compares the login page with the reference site's (`internal/site/testdata`).
