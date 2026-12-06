# 11: Headless API compatibility (drop-in swap)

Requirement added 2026-12-05: Gopal must copy Drupal's REST APIs closely enough that a system using Drupal as a headless back end can switch to Gopal **without client changes**.

This document sets the compatibility contract and how it will be verified. It overrides the earlier priorities: `jsonapi`, `rest`, `serialization` and `basic_auth` are now **MVP**.

## 1. Compatibility contract

"Drop-in" means a client sends the same requests and gets equivalent responses. In practice that means all of the following are identical, modulo the normalisation rules in §5:

1. **Paths**, including path aliases and language prefixes (`/fr/jsonapi/...`).
2. **Methods, query syntax and request bodies.**
3. **Status codes.**
4. **Response documents:** members, member order where clients might depend on it, `links`, `meta`, `included`, and error objects.
5. **Headers** that clients read:
   - `Content-Type` (`application/vnd.api+json`, `application/json`, `application/hal+json` is not in core)
   - `Allow`
   - `Location`
   - `WWW-Authenticate`
   - `Cache-Control`
   - `Vary`
   - `ETag` / `Last-Modified` where Drupal sends them
   - `X-Drupal-Cache`, `X-Drupal-Dynamic-Cache`
   - `Retry-After` in maintenance mode
6. **Identifiers.** Entity IDs (`nid`, `tid`, `uid`, `fid`…), **UUIDs**, revision IDs, langcodes and file URLs survive migration unchanged (doc 08). JSON:API addresses resources by UUID, so this rule is required, not optional.
7. **Authentication behaviour.** That covers cookie sessions, basic auth, CSRF token rules and flood limits.
8. **Config-driven API surface.** These are imported from the Drupal site's config and must have the same effect:
   - `rest.resource.*` (methods, formats, auth)
   - `jsonapi.settings` (`read_only`)
   - `jsonapi.resource_config.*`, if jsonapi_extras is used (§6)
   - field and bundle definitions
   - Views REST export displays

## 2. Endpoint inventory (Drupal 11.4.14 core)

### 2.1 JSON:API (`jsonapi` module), base path `/jsonapi`

| Route | Methods | Notes |
|---|---|---|
| `/jsonapi` | GET | Entry point. `links` to every resource type, `meta.links.me` for the current user |
| `/jsonapi/{entity_type}/{bundle}` | GET, POST | Collection. `filter`, `sort`, `page[offset\|limit]` (limit max 50), `include`, `fields[type]` |
| `/jsonapi/{entity_type}/{bundle}/{uuid}` | GET, PATCH, DELETE | `?resourceVersion=id:N\|rel:latest-version\|rel:working-copy` |
| `/jsonapi/{type}/{bundle}/{uuid}/{related}` | GET | Related resources |
| `/jsonapi/{type}/{bundle}/{uuid}/relationships/{field}` | GET, POST, PATCH, DELETE | Relationship linkage |
| `/jsonapi/{type}/{bundle}/{field}` and `/{uuid}/{field}` | POST | File upload: binary body with `Content-Disposition` |

Behaviour that must be reproduced exactly:

- **Resource type names** are `{entity_type}--{bundle}`. Public field names follow the internal names; jsonapi_extras can change both (§6).
- **Each field** is classified as an attribute or a relationship. Entity references and files are relationships, with `meta` (`alt`, `title`, `width`, `height`, `drupal_internal__target_id`).
- **ID fields** are renamed to `drupal_internal__nid` and similar. Field items are normalised with the main-property collapsing rules: a single-property item becomes a scalar, a cardinality of 1 becomes an object instead of a list.
- **Filtering:** shorthand `filter[field]=v`, plus conditions, groups and `memberOf`. Operators: `= <> > >= < <= STARTS_WITH CONTAINS ENDS_WITH IN NOT IN BETWEEN NOT BETWEEN IS NULL IS NOT NULL`. Paths can be dotted across relationships (`uid.name`).
- **Access-aware filtering:** forbidden items are left out and reported in `meta.omitted`. The temporary query guard limits which filters are allowed.
- **Includes:** `include=a.b,c`. Inaccessible includes are reported the same way as in Drupal.
- **Errors:** `errors[]` objects with `title`, `status`, `detail`, `source.pointer` and `links.via` / `links.info`, matching Drupal's exception mapping. The 403 for the read-only mode uses its exact message text.
- **Write rules:** `read_only: true` by default blocks writes. A `Content-Type` other than the JSON:API media type gets a 415. The request validator rejects unknown query parameters with Drupal's error text.
- **Translations** are reached through the language path prefix.
- **Revisions** use the `resourceVersion` negotiation shown in the table above.
- **Caching:** normalisations are cached, and the cacheability headers match Drupal's.

### 2.2 REST (`rest` module), driven by `rest.resource.*` config

| Resource plugin | Paths | Methods |
|---|---|---|
| `entity:{type}` | `/{type}/{id}?_format=json` (canonical link template, e.g. `/node/1`), `/entity/{type}/{id}`, create at `/{type}` or `/entity/{type}` | GET, POST, PATCH, DELETE, according to config |
| `file:upload` | `/file/upload/{entity_type_id}/{bundle}/{field_name}?_format=json` | POST (binary) |
| `user_registration` | `/user/register?_format=json` | POST |
| Views REST export displays | The path set in each view config | GET |

**Wire format.** Entities are normalised by `serialization` into the "every field is a list of item maps" shape. Entity-reference items gain `target_type`, `target_uuid` and `url`. Timestamps are RFC 3339 `{value, format}`. Text fields gain `processed`. Image fields gain `url`. Paths gain `alias`, `pid` and `langcode`.

**Request rules:**
- Format negotiation goes through `?_format=` or Accept. A missing format gets a 406, with Drupal's text.
- Unsafe methods on cookie auth require `X-CSRF-Token`.
- PATCH applies only the fields that were sent. Changing a field the user cannot edit gets a 403 with the field name in the message.
- Validation errors are a 422 with `message` listing `field: violation` lines.

### 2.3 User and session endpoints (user, system modules)

| Route | Method | Purpose |
|---|---|---|
| `/user/login?_format=json` | POST `{name, pass}` | Response: `current_user{uid, name, roles}`, `csrf_token`, `logout_token`. Flood-limited |
| `/user/login_status?_format=json` | GET | Returns `1` or `0` |
| `/user/logout?_format=json&token=…` | POST | Requires the logout token |
| `/user/password?_format=json` | POST `{name}` or `{mail}` | Requests a password reset |
| `/session/token` | GET | Returns a CSRF token as `text/plain` |

### 2.4 Shared plumbing that is part of the contract

- Path alias resolution on inbound API paths, for example `/my-alias?_format=json`.
- The page cache and dynamic page cache headers and their behaviour for anonymous API reads.
- CORS: the `cors.config` container parameter (`allowedHeaders`, `allowedOrigins`, …) is imported from `services.yml` and applied by `rs/cors` with the same semantics.
- Image style derivative URLs inside responses, including the `itok` token. Old tokens stay valid only if the importer carries over `hash_salt` and the private key (doc 08 §3).
- File URLs (`/sites/default/files/...`). The public files directory path is kept as-is.

## 3. Gopal design for the API layer

```
modules/serialization   normalizer registry: (Go type | typed-data kind, format) → Normalizer, priority-ordered;
                        encoders json (+ xml phase 2); JSON-schema helpers
modules/rest            RestResourceConfig entities → dynamic routes per method/format;
                        resource plugins (entity:*, file:upload, user_registration) via sdk.RegisterPlugin;
                        views display "rest_export" + style "serializer" + rows data_entity/data_field
modules/jsonapi         ResourceTypeRepository (built from entity/field definitions in the kernel snapshot,
                        event hook for renames/disables), routes, document model (ResourceObject, Relationship,
                        LinkCollection, ErrorCollection, OmittedData), query parsers (Filter, Sort, OffsetPage,
                        Include, Fieldsets), FieldResolver → entity query paths, access-guarded filtering,
                        normalisers, version negotiators, file upload, normalisation cache
modules/basic_auth      auth provider (priority 100) + flood + page-cache deny policy
modules/user            JSON login/logout/status/password controllers
```

Design rules:

1. **Order in JSON output.** Drupal emits members in a fixed order and some clients and snapshot tests depend on it. Gopal uses ordered structs and ordered maps for every document member, never `map[string]any` in encoding paths.
2. **Numbers and types.** PHP output has quirks: string versus integer IDs in some places, `"1"` for booleans in some legacy REST fields, float formatting.
   - JSON:API casts with typed-data rules.
   - The REST serializer emits the stored primitive types.
   - Gopal copies **whatever Drupal 11.4 actually emits**. The golden tests (§5) decide every case, not the PHP source alone.
3. **Error texts** are copied word for word, because some clients match on them. They live in one catalogue file per module (`errors.go`), each with a reference to the PHP source line it came from.
4. **The entity query is the only data path.** JSON:API filtering compiles to Gopal's entity query (doc 04 §5). That query must support Drupal's dotted relationship paths, `langcode` conditions and access tags (`node_access`, `<type>_access`).
5. **One wire encoder: `phpjson`.** `encoding/json` is never used for responses. Drupal's `Json::encode` writes `\/`, uppercase `\u003C`-style escapes for `< > & ' "`, and `\uxxxx` for all non-ASCII. Floats follow PHP's `serialize_precision=-1` rules. The Spike C package `phpjson` is promoted into `core/serialization` and verified against vectors generated by PHP itself.
6. **Links use Symfony's normalised request URI.** The query is re-parsed PHP-style (last duplicate wins, `a[]` → `a[0]`), top-level keys are sorted, and it is re-encoded per RFC 3986. `core/http` provides one `RequestURI()` that does this.
7. **Field access shapes the document.** A field the user cannot view is **omitted**, not set to null (for example `revision_log` for anonymous users). Empty fields stay as `null`, or `[]` for multi-value relationships.

These rules come from Spike C (`go-implentation/spikes/jsonapi/RESULTS.md`). Spike C served `/jsonapi/node/article/{uuid}` byte-identical to Drupal 11.4.14 for 13 of 14 probe requests. The 14th is a router concern.

## 4. Dependencies: the headless milestone needs no theme layer

The API stack depends on the following:

- kernel, routing and middleware
- auth, sessions, access and CSRF
- config and schema
- entity, field and typed data
- validation
- cache tags and the page caches
- files and image styles (for URLs)
- path aliases
- language negotiation (for prefixes)
- the Views query engine (only for REST export)

It does **not** depend on the Twig engine, the theme registry or the Form API. That leaves out the most uncertain work in the project (doc 06).

**Decided (2026-12-05):** the **Headless milestone (M-H)** is completed and verified first. The **administrative interface (M-A)** follows it. Editors need the admin UI from day one, so the first production release (R1) is M-H plus M-A. Front-end CMS features come after R1. Doc 10 §1 has the sequencing.

## 5. Verification: differential conformance

1. **Reference site.** Drupal 11.4.14 installed from the `standard` recipe plus a fixed default-content fixture. It is built by `reference-env/` (Docker, PHP 8.4, PostgreSQL 16). In 11.4 the content types are separate recipes (`page_content_type`, `article_content_type`, `article_tags`, `article_comment`), so `install.sh` applies them after `standard`. It must cover every core field type, translations, revisions, a moderation workflow, files and images, and anonymous, authenticated and admin users.
2. **Gopal site.** The *same* Drupal database, imported with `gopal migrate:drupal` (doc 08). This also tests the importer.
3. **Request corpus:**
   - (a) Generated from the 61 `jsonapi/tests/src/Functional` and 288 `*/tests/src/Functional/Rest/*` test classes. Their `getExpectedDocument()` / `getExpectedNormalizedEntity()` methods are ready-made golden data.
   - (b) A combinatorial sweep of filter, sort, include and fields per resource type.
   - (c) **Recorded traffic from the user's real headless consumers.** This is a replay log, ideally captured from production with secrets removed.
4. **Comparison.** Send each request to both sites and normalise:
   - `Date` and timestamps
   - CSRF and session tokens
   - absolute host names
   - `meta` cache debug values

   Then compare status, selected headers and the JSON document by structure, and by member order where §3 rule 1 applies.
   - Any difference fails CI.
   - An accepted difference must be recorded with a reason in `conformance/allowlist.yaml`.
   - A known gap (not yet implemented, with a target stage) is an expected failure. If it starts passing, CI fails until it is removed from the list. Spike C's `compare.sh` is the prototype of this mechanism.
5. **Write requests** (POST, PATCH, DELETE, uploads) are replayed against fresh copies of both databases. Afterwards the entity state is compared through GET on both sides.

## 6. Contributed modules commonly found in headless stacks

These are **outside Drupal core** and outside the current scope. A real drop-in swap often needs some of them, so they must be inventoried for each target site (open question in the project DB):

| Contrib module | Function | Port effort (rough) |
|---|---|---|
| `simple_oauth` (+ `consumers`) | OAuth2 bearer tokens (client credentials, password, auth code) | Medium–high; very common |
| `jsonapi_extras` | Renames resources and fields, disables them, field enhancers, path prefix change | Medium; extends the ResourceTypeRepository build event |
| `decoupled_router` | `/router/translate-path?path=` → entity + JSON:API URL | Low |
| `subrequests` | Batched requests | Low–medium |
| `jsonapi_menu_items`, `jsonapi_views`, `jsonapi_resources`, `jsonapi_include` | Extra endpoints and shapes | Low each |
| `graphql` (v4) | GraphQL schema plugins | High; separate decision |
| `restui` | Admin UI for `rest.resource.*` | Not needed (config only) |

These modules are scheduled as the **contributed-module track** in doc 10 §1a:
- Stage 0: an inventory of the target sites.
- Tier 1 (`simple_oauth`/`consumers`, `decoupled_router`, `jsonapi_extras`, `token`) in M-H.
- Tier 2 as confirmed.
- `graphql` as a separate decision.

Each is ported with the standard procedure (doc 09) and tracked in the `modules` table with `origin='contrib'`.
