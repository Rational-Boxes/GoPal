# Gopal's fork of Zahgon/Twig

- **Upstream:** https://github.com/Zahgon/Twig, commit `be8427e54f91` (pseudo-version `v0.0.0-20261023063000-be8427e54f91`; its `go.mod` declares `module github.com/twigphp/twig`). BSD-3 licence, kept in `LICENSE`.
- **Copied:** the root package, `internal/php` (here `php`, made public), `cli` and the test data. Not copied: `cmd/`, `extra/`, `tests/`, `doc/`.
- **Why a fork:** decision 5 in `project-memory.db`; measurements in `spikes/twig/RESULTS.md`.
- **Provenance review:** still owed before release (decision 5).

## Tracking changes

Every change to this directory gets an entry below, with one of two classes:

- **upstreamable:** a generic improvement or fix that is worth proposing upstream as-is.
- **gopal-only:** an adaptation to Gopal (value model, import paths) that upstream would not take.

Keep upstreamable changes in separate hunks from gopal-only ones where possible, so a proposal can be cut cleanly.

`scripts/twig-upstream-diff.sh` (repository root) writes the whole fork as a patch against the upstream commit, with import paths mapped back to upstream's, to `core/twig/.upstream/fork.patch` (git-ignored). Use it to prepare proposals and to rebase onto a newer upstream commit. `spikes/twig/run-spike.sh` measures the fork ("Gopal core/twig") against Twig's own fixtures next to upstream; the fork must not regress (baseline at the fork point: 262/290 output fixtures, 85/88 exceptions, 69 exact; identical case by case to upstream).

## Changes

| # | Date | Class | Files | Change |
|---|---|---|---|---|
| 1 | 2026-12-06 | gopal-only | all | Import paths moved to `github.com/Rational-Boxes/GoPal/go-implentation/core/twig`; `internal/php` became the public package `php`, so Gopal's Drupal extension can use the value types. |
| 2 | 2026-12-06 | upstreamable | `php/php_test.go` | `TestPHPCases` replays recorded PHP results with a fixed "now" (the recording day, 2026-10-25). Upstream passed `time.Now()`, so the two `date("1.5")` vectors (relative times) failed on any later day. |
| 3 | 2026-12-06 | gopal-only | `php/array.go`, callers | `php.Array` is an alias of Gopal's `phparray.Array`, giving one PHP value model across Gopal. The methods phparray lacks became functions: `php.Each`, `php.First`, `php.Last`, `php.ShallowCopy` (the old shallow `Copy`; phparray's `Copy` is deep). Behaviour difference: after a negative integer key the next index follows PHP 8.3+ (upstream followed PHP < 8.3). Fixture results unchanged, case by case. |
| 4 | 2026-12-06 | upstreamable | `ext.go` (new), `callables.go`, `env.go`, `parser.go`, `filters.go`, `functions.go`, `exec.go`, `errors.go`, `eval.go`, `php/value.go`, `ext_test.go` (new) | **Extension API**, the Go counterpart of Twig's `ExtensionInterface`, so any application can extend the engine without changing it. `AddFilter`/`AddFunction`/`AddTest` take a `CallableFunc` and `CallableOptions` (named parameters, variadic, `is_safe`, `pre_escape`). An application callable replaces a core one of the same name, auto-escaping included. `AddTag` takes a `TagParserFunc` with a `TagParser` (stream access, `Expression`, `Subparse`, `SyntaxError`); node constructors are `NewPrintNode`, `NewTextNode`, `NewNodes`, `NewConstExpr`, `NewNameExpr`, `NewArrayExpr`, `env.NewFunctionExpr`, `env.NewFilterExpr`. `AddNodeVisitor` uses Twig's priorities around the built-in escaper (0) and optimizer (255), with a generic traverser in Twig's order. `AttributeObject` (exported) and `php.Traversable` let application objects be read, printed and iterated. Errors from callables become RuntimeErrors that unwrap to the Go error (`php.Error.Cause`, `Error.Previous`). "Did you mean" suggestions include application names. |
| 5 | 2026-12-06 | upstreamable | `env.go`, `eval.go`, `template.go`, `exec.go`, `functions.go` | **Concurrent rendering:** one `Environment` can render from many goroutines. Template loading, the loader's caches and embedded-template construction are serialised by `Environment.mu`; construction loads used templates as the lock holder (a renderer marked `locked`). The parent caches filled during rendering are guarded by `Template.mu`, and the macro namespace is created with the template. Tested with `-race` over extends, include, use, embed and import (`TestConcurrentRendering`). |
| 6 | 2026-12-06 | upstreamable | `eval.go`, `ext.go`, `ext_test.go` | `Environment.RenderContext(ctx, …)` passes a Go `context.Context` through a render (includes, embeds and blocks included) to application callables as `Call.Ctx`, for request-scoped values. `Render` uses `context.Background()`. |
| 7 | 2026-12-06 | upstreamable | `getattr.go` | `object['item']` on an application object (`AttributeObject`) reads it as `\ArrayAccess`, both in the optimised array access (`is_array($v) \|\| $v instanceof ArrayAccess`, as Twig compiles it) and in `getAttribute`. Found by Gopal's Attribute compatibility test against PHP (`core/coretemplate/testdata/attribute_php.json`). |
| 8 | 2026-12-06 | upstreamable | `ext.go`, `compile.go`, `callables.go` | `CallableOptions.IsSafeFunc`: Twig's `is_safe_callback`, the safe strategies computed from the call's argument nodes (Drupal's `escape` override and `url()`/`path()` use it). Test: `TestIsSafeFunc`. |
| 9 | 2026-12-06 | upstreamable | `loader.go`, `env.go`, `eval.go`, `functions.go` | `Loader` interface (Twig's `LoaderInterface`: `SourceContext`, `CacheKey`, `Exists`), with `ArrayLoader`, `ChainLoader` and `NewLoaderError`; `NewEnvironment` takes any `Loader` and loads through `getCacheKey`/`getSourceContext` as Twig does (`source()` too). `Environment.Parse` exposes the parsed node tree. Tests: `TestArrayAndChainLoaders`, `TestParse`; conformance unchanged. |
