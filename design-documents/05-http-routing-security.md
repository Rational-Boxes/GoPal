# 05: HTTP, routing and security

## 1. Routing: `core/routing`

**Sources.** Routes are collected when a snapshot is built:

1. `*.routing.yml` from each module's embedded FS (unchanged Drupal format), including `route_callbacks:`.
2. Routes that modules register in Go: `r.Routes(func(b *routing.Builder))`. This replaces attribute routes and `route_callbacks`.
3. Dynamic routes:
   - entity route providers (`canonical`, `edit-form`, `delete-form`, `collection`, `add-page`, …, derived from link templates)
   - Views page displays
   - REST resources
   - JSON:API
   - image styles
   - field_ui
4. The alter phase (`routing.AlterEvent` subscribers), as in Drupal's `RouteSubscriberBase`.

**Matching.** All routes live in memory. Drupal's `router` table, pattern outlines and bitmask fit are not needed in a long-lived process. The matcher:

- builds a segment trie per HTTP method family, with static segments preferred over `{param}` segments, which follows Drupal's "fit" ordering
- applies per-parameter regex requirements
- runs filters: method → 405, `Content-Type` → 415, `_format` → 406
- runs enhancers: param conversion (`entity:node` loads Node 1; a missing entity gives 404), `_form`, `_entity_form`, `_entity_view`, `_entity_list` and revision enhancers

**Controllers.** `_controller` strings are resolved through the named callable registry (doc 03 §4). The handler signature is:

```go
type Controller func(ctx context.Context, rm *routing.Match) (Result, error)
// Result: *http.Response-ish | *render.Element | Redirect | ajax.Commands | streaming body
```

Typed parameters are fetched with `routing.Param[*entity.Entity](rm, "node")`.

**Outbound.** URL generation is `url.FromRoute(name, params, opts)`. It passes through route processors (`<current>`, CSRF), then outbound path processors (alias, language prefix, base path), and returns `GeneratedURL{String, Cacheability}`. Unrouted forms are supported: `internal:`, `entity:`, `route:` and `base:` URIs, as in Drupal's `Url::fromUri`.

## 2. Path processing

| Direction | Processors (priority) |
|---|---|
| Inbound | decode (1000), image style derivative paths (300), front page `/` → `system.site:page.front` (200), private files (200), language prefix strip (language module), alias → system path (100, path_alias module) |
| Outbound | alias (300), language prefix |

Alias lookup has the following parts:

- `path_alias` entities
- a prefix set of first path segments that have any alias, to skip lookups for other paths
- a per-request preload, plus an LRU cache
- language preference: exact language, then `und`, then highest id

## 3. Access: `core/access`

- **`AccessResult`** is three-valued. `Or`: forbidden beats allowed, which beats neutral. `And`: any non-allowed result wins. It carries cacheability, reason and `cachePerPermissions` / `cachePerUser` helpers.
- **Route requirements** map to registered checkers:
  - `_permission` (`,` means AND, `+` means OR)
  - `_role`
  - `_access` (`'TRUE'`)
  - `_entity_access` (`node.update`), `_entity_create_access`, `_entity_create_any_access`, `_entity_delete_multiple_access`
  - `_custom_access` (named callable)
  - `_csrf_token`, `_csrf_request_header_token`
  - `_user_is_logged_in`
  - `_format`
  - `_module_dependencies`
  - `_access_theme`
- All checks on a route are AND-combined. A denial produces a 403 (cacheable), and the result is stored in the request scope.
- **Entity access handlers.** Each entity type has one. Node adds the grants system (doc 07, node):
  - The `node_access` table keeps Drupal's columns.
  - `GrantProvider` implementations supply `Records(node)` and `UserGrants(account, op)`.
  - Tagged list queries (`node_access`) get an `EXISTS` subquery through the query-alter hook.

## 4. Users, permissions and roles

- Accounts are `user` entities. Roles are config entities `user.role.*` with `permissions[]` and `is_admin`. `anonymous` and `authenticated` are always present.
- **Permissions** come from `*.permissions.yml` plus permission callbacks registered in Go. Examples: node per bundle, taxonomy per vocabulary, filter per format, media per type, moderation per transition, REST per resource.
- **Access policy pipeline.** `UserRolesAccessPolicy`, then `SuperUserAccessPolicy` (uid 1 has all permissions; this can be disabled with `security.enable_super_user`), then `CalculatedPermissions`.
- The calculation is cached per **sorted role set**. The hash of that role set is the `user.permissions` cache context.
- `AccountSwitcher` provides scoped impersonation, used for cron and the access-checking previews. Session writes are disabled while switched.

## 5. Sessions: `core/session`

| Aspect | Drupal behaviour, kept in Gopal |
|---|---|
| Cookie name | `SESS` (or `SSESS` on HTTPS) + `hex(sha256(name))[:32]`. `name` is `cookie_domain` if set, otherwise host + base path. |
| Storage | Table `sessions`. `sid` = base64url(sha256(cookie value)), so raw IDs are never stored. Data is JSON. |
| Lifecycle | Lazy: no cookie or row for anonymous users until something is written. This keeps the page cache effective. The ID is regenerated on login. `DeleteAllForUser(uid)` on password change or block. |
| Lifetimes | Defaults `gc_maxlifetime` 200000 s, `cookie_lifetime` 2000000 s, `SameSite=Lax`, `HttpOnly`. All configurable. |
| Metadata | The CSRF seed and timestamps, as Drupal's MetadataBag. |

Existing PHP sessions are **not** migrated. Users log in again after the cutover (doc 08).

## 6. Authentication

Providers run in priority order: basic_auth (100), then cookie (0, global). Routes can restrict them with `options._auth: [cookie, basic_auth]`. Each provider implements `Applies(r)`, `Authenticate(r) (Account, error)` and `Challenge(r) error` (401 with `WWW-Authenticate`). OAuth2 (`simple_oauth`) would be another provider (doc 11 §6).

## 7. Passwords: `core/password`

| Hash | Verification |
|---|---|
| `$2y$` (bcrypt) | `golang.org/x/crypto/bcrypt`. The password is **truncated to 72 bytes** first, matching PHP. The maximum input length is 512 bytes, as in Drupal. |
| `$argon2i$` / `$argon2id$` | Parse the PHC string and compare with `x/crypto/argon2`. |
| `$S$` (Drupal 7 phpass SHA-512) | Ported phpass: `sha512(salt+pw)`, then `2^count` rounds of `sha512(h+pw)`, encoded with phpass base64 (`./0-9A-Za-z`), compared on the first 55 characters. |
| `$P$`, `$H$` (MD5 phpass) | As above, with MD5. |
| `U$` prefix | Drupal 6 upgraded hash: hash `md5hex(pw)` with the inner scheme. |

New hashes are bcrypt, or argon2id if configured. **Rehash on login** whenever `needsRehash` is true, as Drupal does. Imported users keep working without a password reset.

## 8. CSRF and HMAC tokens

- `hmacBase64(data, key)` is HMAC-SHA256, base64url without padding. It is used throughout.
- CSRF token: `hmacBase64(value, seed + private_key + hash_salt)`, with the per-session seed. Value conventions:
  - route path for `_csrf_token` routes (`?token=`)
  - `'X-CSRF-Token request header'` for the header check
  - form ID for forms
- **Secrets.** `hash_salt` lives in the settings file. The private key lives in state `system.private_key`. Both are generated at install, or carried over by the importer. Carrying them over keeps image `itok` tokens and other HMAC-derived URLs valid (doc 08).
- **One-time login links:** `hmacBase64("{ts}:{lastLogin}:{uid}:{mail}", hash_salt + passHash)`, with the same validity rules.

## 9. Flood control and ban

- **Flood:** the `flood` table API (`Register`, `IsAllowed`, `Clear`, `GC`) with Drupal's event names (`user.failed_login_ip`, `user.failed_login_user`, `user.http_login`, `basic_auth.*`, `contact`) and `user.flood` config thresholds.
- **ban:** middleware at priority 250 (before the page cache) with an in-memory set refreshed on change. It is the worked example in doc 09.

## 10. Error handling

- Exceptions become typed errors: `httperr.NotFound`, `Forbidden(AccessResult)`, `MethodNotAllowed`, `NotAcceptable`, `Unprocessable(violations)`, `ServiceUnavailable`.
- They are rendered per format:
  - HTML: a sub-request to the custom 403/404 page from `system.site:page.403|404`, or the system routes
  - JSON: `{"message": …}`
  - JSON:API: an error document
- `fast_404` config, error logging to watchdog and `system.logging:error_level` display rules are ported.
