# Spike B: choosing the Twig engine (Stage 0, doc 10)

**Date:** 2026-12-05. **Verdict: fork Zahgon/Twig, not stick.** This reverses the earlier proposal in doc 06 §3, which was based on a survey, not on measurements.

Run it: `./run-spike.sh`. It clones Twig v3.31.1's fixtures into `.cache/` and also checks `drupal-latest/` when that is present.

## What was measured

1. **Twig's own integration fixtures** (`tests/Fixtures`, 455 non-legacy files) from **twig/twig v3.31.1**, the version Drupal 11.4.14 locks. Each case renders `index.twig` and compares the result with the fixture's `--EXPECT--`. Error fixtures compare with `--EXCEPTION--`.
   - Fixture data is PHP. It is read as **literals only** (`phplit.go`); no PHP is evaluated. That rules out 75 data sets that build objects and 15 fixtures with a PHP `--CONDITION--`, leaving 378 runnable cases.
   - A further 22 cases use callables from Twig's *test* extension (`§`, `magic_call`, `template_from_string`, …). They are excluded from the "core-only" figure.
   - The harness reproduces a quirk of Twig's own harness: the last template of a fixture loses its trailing newline (PCRE `$`). Without that, include and embed fixtures fail for the wrong reason.
2. **Syntax of every Twig file in Drupal core:** 942 non-test files, templates and SDC components.
3. **Robustness:** each render runs in a child process. That matters, because one engine crashes the process.

## Results

| | stick v1.0.11 (MIT) | Zahgon/Twig be8427e (BSD-3) |
|---|---|---|
| Core-only output fixtures | 59 / 268 (**22%**) | 262 / 268 (**97%**) |
| All output fixtures, including test-extension ones | 59 / 290 | 262 / 290 |
| Error fixtures that raise an error | 64 / 88 | 85 / 88 |
| …with Twig's exact message (class aside) | 0 | 69 |
| Fatal crashes (`stack overflow`: cannot be recovered) | **7** (block/embed/inheritance fixtures) | 0 |
| Drupal core Twig files: core syntax accepted | 482 / 942; **460 fail on core Twig 3 syntax** (hash shorthand, trailing commas, arrow functions, `apply`, `with`, `include()` …) | **942 / 942**: 457 parse fully; the other 485 stop only at a Drupal extension (`trans`, `t`, `clean_class`, `without`, `attach_library`, `create_attribute`, …) |
| Public extension API (filters, functions, tests, tags, node visitors) | filters, functions, tests and visitors yes; **tags no** (fixed `switch`) | **none.** Callables and tags sit in internal tables, and `Render` takes an `internal/php` value. The only public entry is the CLI package. |
| Structure | Own design, Twig 1/2 era | Line-by-line port of Twig 3.30: PHP class names, PHP value semantics (`internal/php`), Twig's error texts |
| Provenance | 10 years, about 200 stars, maintained | One commit (2026-10-23), no stars, unknown author. `go.mod` says `module github.com/twigphp/twig` |

### Zahgon's six core-only failures

| Fixture | Problem | Matters for Drupal? |
|---|---|---|
| `tags/autoescape/import_alias_name_reused` | Output of an imported macro used under a reused alias is not escaped | **Yes, security.** Fix in the fork, with a regression test |
| `tags/autoescape/with_filters_arguments` | A filter's `preserves_safety` with arguments marks output safe when it should not | **Yes, security.** Fix in the fork |
| `filters/characters_trailing_newline`, `filters/convert_encoding` | `shuffle` and `convert_encoding` are not implemented | Low (not used by core templates) |
| `tags/for/loop_in_nested_sequence` | `loop` inside a nested sequence loses its parent | Medium |
| `tags/guard/discarded_branch` | The new `guard` tag evaluates a discarded branch | Low (Twig 3.15+, not used by core) |

## Decision and what the fork must add

**Fork Zahgon/Twig into `core/twig`**, keeping its BSD-3 notice. It is the only candidate that accepts all of Drupal core's template syntax and passes Twig's own conformance suite at a high rate. Its PHP value model (`internal/php`) is what Drupal's templates assume: loose comparison, numeric strings, PHP float printing and array semantics. stick would need most of a rewrite to reach the same point.

Work the fork carries, all within the Stage 3 Twig work (doc 06 §3):

1. **Extension API:** `AddFilter`, `AddFunction`, `AddTest`, `AddTokenParser`, `AddNodeVisitor`, globals, and a public value model (export `php.Array` or adapt Gopal's render values). Drupal's `TwigExtension` (`trans`/`plural`, `t`, `render_var` print wrapping, `attach_library`, `create_attribute`, `clean_class`, …) is built on it.
2. **Fix the two autoescape bugs** (above), then the loop and `guard` cases.
3. **Drupal's sandbox policy:** method access on objects is limited to Drupal's allow-list (`TwigSandboxPolicy`: `get*`, `has*`, `is*`, `id`, `label`, `bundle`, …). Zahgon omits the sandbox, so the policy lives in the attribute-access path.
4. **Compiled-template cache and performance:** not yet measured. The CLI re-parses every time. Benchmark render throughput against PHP Twig in Stage 3.
5. **Provenance review:** the code is a single anonymous drop. Before adopting it, a person reviews the fork for licence headers, correctness of the escaping functions and anything unexpected. That's about 17k lines.
6. **Track upstream Twig:** the code mirrors Twig's PHP structure file by file, so later Twig releases can be ported by diff.

## Not covered (next steps)

- **Exact vectors for the remaining fixtures.** Producing them needs the fixture data evaluated by PHP in the reference container (75 object-based data sets and the 15 conditional fixtures). That step was not run in this session; it needs the owner's go-ahead.
- **Rendering of 50 representative Drupal templates with recorded variables.** This needs the Drupal extension from item 1, so it moves to Stage 3. The differential method is doc 06 §3.3.
