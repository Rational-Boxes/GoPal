# Spike C: one JSON:API GET, byte for byte (Stage 0, doc 10)

**Date:** 2026-12-05. **Verdict: green.** 13 of 14 requests are byte-identical to Drupal 11.4.14: status, compared headers and body. The 14th is a known gap that belongs to the router (Stage 3), and the harness tracks it as an expected failure.

Run it:

```sh
reference-env/install.sh                     # once: Drupal 11.4.14 + PostgreSQL 16 in Docker
go-implentation/spikes/jsonapi/compare.sh    # builds the Go port, sends every request to both
```

## What was built

| Piece | What it does |
|---|---|
| `reference-env/` | Docker reference environment (doc 10 Stage 0). Drupal 11.4.14 on PHP 8.4 and PostgreSQL 16, with Drush and `drupal/core-dev` (PHPUnit 11.5.58) for the test oracle. The build fails if adding the dev tools changed any of the 68 runtime packages Drupal ships. `install.sh` installs the standard recipe plus the page/article/tags/comment recipes, enables the headless modules and seeds fixed content. |
| `phpjson/` | Byte-exact port of Drupal's `Json::encode()`. Checked against 51 vectors produced by PHP itself in the reference container (`tools/gen-php-vectors.php`). |
| `main.go` | The route `GET /jsonapi/node/article/{uuid}` for anonymous users. It reads the reference database directly. |
| `query.go` | `JsonApiRequestValidator` (custom query parameter rules), and Symfony's `Request::getUri()` query normalisation. |
| `compare.sh` | The differential harness of doc 11 §5 in miniature: same request to both sides, compare status, headers and body. It has an allowlist and a known-gaps list (XFAIL/XPASS), as in doc 12 §4. |

## Request corpus and result

| Case | Result |
|---|---|
| Article with alias, tags, body and a comment (3,791 bytes) | identical |
| Article with non-ASCII title (`Ünïcode — 日本語 🚀 <tag> & "quotes"`), no alias, no tags, no body, comments closed | identical |
| Unknown UUID, malformed UUID (404 error documents) | identical |
| Invalid custom query parameters `?foo=bar`, `?foo=1&bar=2`, `?x-=1` (400) | identical, including the `Link` header |
| `?_format=api_json` (400 with Drupal's special message, including emoji) | identical |
| Valid custom parameters, unsorted, repeated, non-ASCII, bracketed (`page[limit]`, `a_b[]`) | identical, including the re-sorted `self` link |
| `?_format=json` | **known gap:** 406 from route format negotiation (JSON or XML body chosen by `_format`). Belongs to doc 05, Stage 3. |

**Accepted differences:** `X-Generator` is GoPal's own product name, not "Drupal 11". `X-Drupal-Cache` and `X-Drupal-Dynamic-Cache` will be added with the caches in Stage 3.

## Findings: compatibility details the harness surfaced

These are easy to get wrong and are now pinned by tests. Each one goes into doc 11.

1. **JSON encoding is not Go's.** Drupal writes:
   - `\/` for `/`;
   - **uppercase** `< > & ' "` for `< > & ' "`;
   - **lowercase** `\uxxxx` for every non-ASCII character, with surrogate pairs for emoji;
   - DEL (0x7f) raw.

   Floats use PHP's `serialize_precision=-1` rules: `1.0` is written `1`, `-0.0` is written `-0`, and scientific notation (`1.0e+17`, `1.0e-5`) applies at 1e17 and above or below 1e-4. Malformed UTF-8 is an error. `encoding/json` cannot be used for any wire response. Gopal needs `phpjson` (or a writer with the same rules) everywhere Drupal uses `Json::encode` or the serializer's JSON encoder.
2. **Links use Symfony's normalised URI.** In `links.self` and `errors[].links.via`, the query string is re-parsed the PHP way: a repeated key keeps the **last** value, `a[]` becomes `a[0]`, `a[1]`. The top-level keys are then **sorted** and the query is re-encoded per RFC 3986 (`%20`, not `+`). A client that compares self links will notice any difference.
3. **Query parameters are validated** before routing to the resource. A custom parameter must be a valid member name containing at least one character outside `a-z`. Errors list the parameters in request order. `_format` gets its own message, with emoji, and a `Link` header.
4. **Field access changes the shape of the document.** `revision_log` is **absent** for anonymous users, not null. Access-driven omission must come from the field-access system, not from serialisation.
5. **Empty fields are kept.** An empty single-value field is `null` (`field_image.data`, `body`, `path.alias`/`pid`). An empty multi-value relationship is `[]`.
6. **Comment statistics are integers, not timestamps.** `comment.last_comment_timestamp` is a raw integer, not RFC 3339, because the comment field's normalizer differs from the timestamp normalizer. Each field type needs its own normalizer.
7. **Drupal 11.4 install facts that affect the reference fixtures** (doc 11 §5.1):
   - The `standard` profile and recipe no longer create content types. The article, page, tags and comment types come from separate core recipes.
   - The official `drupal:11.4.14` image defaults to PHP 8.5. The reference pins `php8.4`.
   - `drupal/core-dev` needs `sebastian/diff` ^6, down from 7.0.1.
8. **Headers on errors.** A 406 caused by `_format` returns `Content-Type: application/json` (or XML), not `application/vnd.api+json`. Format negotiation happens in the router, before JSON:API.

## Shortcuts taken (each becomes later-stage work)

| Shortcut | Proper solution | Stage |
|---|---|---|
| Reads Drupal's tables directly | Gopal schema filled by `gopal migrate:drupal` (doc 08). The harness then compares the imported site. | 2–3 |
| Field list, order and access for `node--article` written by hand | Derived from entity and field definitions, field access and the normalizer chain | 4 |
| `body.processed` is the stored value | Text-format filter pipeline (`basic_html`: filter_html, filter_align, and so on). This seed content round-trips unchanged; other content will not. | 4 |
| `working-copy` link always emitted | Content-moderation-aware latest-revision logic | 4 |
| No page cache or dynamic page cache | doc 05 / doc 06 caching | 3 |
| Anonymous only | Authentication providers (cookie, basic_auth, OAuth) and per-user access | 3–4 |
| `ksort` compares keys as strings | PHP 8 compares numeric-string keys numerically | 3 |
