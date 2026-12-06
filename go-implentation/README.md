# go-implentation

Go source for GoPal. Layout and rules: `../design-documents/02-architecture.md` §3.

| Path | Contents | Stage |
|---|---|---|
| `cmd/gopal` | Host binary | skeleton |
| `sdk/` | Module contract (doc 03 §4) | Stage 1 API skeleton |
| `internal/buildinfo` | Values stamped at build time | skeleton |
| `spikes/plugin-abi` | Spike A: stdlib plugins ([RESULTS](spikes/plugin-abi/RESULTS.md)) | done |
| `spikes/jsonapi` | Spike C: one JSON:API GET vs Drupal | Stage 0 |
| `spikes/twig` | Spike B: Twig engine choice | Stage 0 |

```sh
go build ./... && go test ./...      # from this directory; the go.work file includes the spikes
spikes/plugin-abi/run-spike.sh       # needs cgo
```
