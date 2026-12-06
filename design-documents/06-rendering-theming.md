# 06: Rendering, theming, Twig, assets and forms

Owner decision: **existing Drupal Twig themes must work.** The Twig templates, `*.info.yml`, `*.libraries.yml`, `*.breakpoints.yml`, SDC `*.component.yml`, CSS and JS are used unchanged. PHP code inside themes is ported to Go (§4).

## 1. Render tree: `core/render`

PHP render arrays are ordered maps mixing `#properties` and children. Gopal uses a typed node that keeps order:

```go
type Element struct {
    Type, Theme       string                 // #type, #theme (Theme may be a suggestion list)
    ThemeWrappers     []Wrapper              // #theme_wrappers (with per-wrapper overrides)
    Markup            sdk.SafeHTML           // #markup (XSS-admin-filtered on set unless already safe)
    PlainText         *string                // #plain_text
    AllowedTags       []string
    Prefix, Suffix    sdk.SafeHTML
    Access            *sdk.AccessResult      // #access (bool or result)
    Weight            float64; Sorted, Printed bool
    Cache             cache.Props            // #cache keys/tags/contexts/max-age/bin (core/cache)
    Attached          Attachments            // library, drupalSettings, html_head, http_header, placeholders, feed…
    LazyBuilder       *LazyBuilder           // {Callback name, scalar Args}
    CreatePlaceholder *bool
    PreRender, PostRender []string           // named callbacks
    Props             *OrderedMap[string,any] // every other #prop: #node, #items, #attributes, #title, form props…
    Children          *OrderedMap[string,*Element]
}
```

- **Callbacks are names** registered with `r.Callback(...)`. This keeps elements serialisable for the render cache, the form cache and placeholder tokens.
- **Renderer:** a faithful port of the 13-step algorithm in `Renderer::doRender` (`core/lib/Drupal/Core/Render/Renderer.php`):
  - access check
  - render-cache get
  - lazy builder or placeholder
  - `#pre_render`
  - stable weight sort
  - theme call or child rendering
  - theme wrappers
  - `#post_render`
  - prefix and suffix
  - cache set (pre- versus post-bubbling, with VariationCache)
  - bubbling
- **RenderContext** is a per-request stack of `BubbleableMetadata`. Merge rules:
  - tags: union
  - contexts: union, then optimised
  - max-age: minimum
  - attachments: deep merge, with Drupal's special cases for `drupalSettings` and placeholders
- **Placeholders:**
  - Auto-placeholdering conditions: max-age 0, contexts `session`/`user`.
  - Strategies, in order: cached, then BigPipe, then single flush.
  - Rendered concurrently with goroutines, each in its own context, then substituted in document order. Status messages always go last.
- **Element types** (`#type`) are plugins with `Info()` defaults. Porting covers about 90 core elements: `html`, `page`, `container`, `link`, `table`, `pager`, `status_messages`, form elements, `inline_template`, `component`, and others.
- **Main content renderers** by `_wrapper_format`: `html`, `drupal_ajax`, `drupal_dialog`, `drupal_modal`, `drupal_dialog.off_canvas`, `drupal_htmx`. The AJAX command JSON shapes are identical to Drupal's, so `misc/ajax.js` runs unmodified.

## 2. Page assembly and caches

The `HtmlRenderer` flow from doc 01 is kept step for step:

1. Main content is rendered in its own context.
2. The page display variant runs (`block` module's BlockPageVariant).
3. Regions and the `page_attachments` hooks.
4. The `html` element with `page_top` and `page_bottom`.
5. Placeholders for CSS, JS and head are emitted.
6. The response is cached in the dynamic page cache *with* placeholders still in it.
7. Placeholder strategies run.
8. Attachments are processed.

| Cache | Equivalent |
|---|---|
| Page cache | `net/http` middleware at priority 200, anonymous users only. Key: URL + format. Policies are ported. Header `X-Drupal-Cache`. |
| Dynamic page cache | REQUEST listener at 27 and RESPONSE listener at 7. VariationCache keyed by route, request format and bubbled contexts. Header `X-Drupal-Dynamic-Cache`. |
| BigPipe | `http.Flusher` streaming in the same order and with the same script-tag protocol (`application/vnd.drupal-ajax`, `data-big-pipe-replacement-for-placeholder-id`), so `big_pipe.js` is reused. Only for requests with a session. A no-JS variant uses the `big_pipe_nojs` cookie. |

## 3. Twig: a native Go engine

### 3.1 Survey (2026-12-05)

No production-ready Twig implementation exists for Go:

| Project | State | Gaps for Drupal |
|---|---|---|
| `tyler-sommer/stick` | MIT, about 198 stars, active (last commit 2026-11-28), "mostly feature-complete" | Autoescaping, whitespace control, custom tags and operators, and the sandbox are all on its to-do list. Extension points (functions, filters, node visitors) exist. |
| `Zahgon/Twig` | A line-by-line port of the Twig 3.30 core with PHP value semantics, standard library only. BSD-3 (Twig's licence). 0 stars, a single commit (2026-10-23), `go.mod` names `github.com/twigphp/twig` | No public extension API (filters, functions, tests and tags are internal tables). No sandbox. **Measured in Spike B:** 97% of Twig's core fixtures; accepts all of Drupal core's template syntax. |

**Spike B result (2026-12-05, `go-implentation/spikes/twig/RESULTS.md`).** The base was chosen by measurement against Twig v3.31.1's own fixtures and all 942 Drupal core Twig files:

| | stick | Zahgon/Twig |
|---|---|---|
| Core-only fixture outputs | 22% | 97% |
| Process crashes | 7 (stack overflow) | 0 |
| Drupal core files whose core Twig syntax is accepted | 482 / 942 | 942 / 942 |

**Decision: fork Zahgon/Twig into `core/twig`.** The fork adds:
- a public extension API;
- fixes for two autoescape bugs that Spike B found;
- Drupal's sandbox method allow-list;
- a compiled-template cache.

The fork also needs a provenance and code review before adoption.
| `pongo2`, `gonja` (Jinja2/Django dialects) | Mature | A different dialect: `~`, `embed`, `apply`, `with`, `include … only`, `??`, `loop` semantics, `attribute()`, `trans`. |

### 3.2 Options considered

| Option | Description | Verdict |
|---|---|---|
| **A. Native Twig engine** | A Twig-3-compatible lexer, parser and runtime in Go, with Drupal semantics as extensions. `.html.twig` files are used as-is. | **Recommended** |
| B. Transpile Twig to another Go engine (pongo2/gonja, `html/template`, `templ`) with a standard migration procedure | Convert templates mechanically, then fix by hand | Rejected; see below |
| C. Embed PHP Twig (PHP-in-process or sidecar) | | Rejected: it brings PHP back, and Drupal's render-array semantics cross the process boundary on every print |

**Why not B.** It is attractive at first, because Twig and Jinja2 look alike. But:

1. A reliable transpiler needs a **complete Twig parser** anyway. That is most of the work of option A.
2. The hard part of Drupal templating is not syntax. It is **runtime semantics**, which any target engine would also have to reproduce:
   - every `{{ }}` goes through `render_var`, so render arrays are rendered and `SafeHTML` is not escaped again
   - dot access tries map key, then field, then method, over entities, fields and `Attribute`
   - `Attribute` objects
   - `|t` and `{% trans %}` with placeholders and plurals
   - `|without`, `|clean_class`, `|add_suggestion`, …
   - `@module/...` and `provider:component` template names
3. `html/template`'s contextual escaping would double-escape markup unless every value were wrapped. `{% extends %}`, `{% embed %}` and blocks do not map well onto it.
4. **Contributed and custom themes** would need a conversion step and manual fixes every time they update. That breaks the "themes keep working" requirement.

So with option A, *templates* need no migration procedure. The standard migration procedure applies only to the **PHP** that themes contain (§4). Doc 09 covers both.

### 3.3 Engine plan (`core/twig`)

1. **Spike (Phase 0): done.** Both engines were measured (see the Spike B result above), and the base is **Zahgon/Twig**. The default of a `stick` fork is withdrawn: stick fails on half of Drupal core's templates and crashes on block, embed and inheritance fixtures.
2. **Fill the gaps against Twig 3 semantics:**
   - autoescape strategies (`html`, `js`, `css`, `url`, `html_attr`)
   - whitespace control (`{%-`, `-%}`, `~`)
   - `embed`, `apply`, `with`, `include … with … only`, `ignore missing`, `macro`/`import`/`from`, `set` blocks
   - the `??` and `?:` operators
   - `loop.*`
   - custom tags and node visitors
   - a sandbox policy
   - error line mapping
   - compiled-template cache (AST precompile, keyed by file mtime and hash)
3. **Conformance corpus:**
   - (a) Twig's own fixture tests (`twigphp/Twig/tests/Fixtures`, BSD-3)
   - (b) all 927 Drupal core templates, rendered with recorded variables from a PHP reference site, compared as normalised DOM
   - (c) Olivero, Claro and Starterkit pages end-to-end through the differential harness
4. **Drupal extensions** (`core/twig/drupal`), ported from `TwigExtension`, `TwigNodeVisitor`, `TwigTransTokenParser` and `TwigSandboxPolicy`:
   - functions: `render_var`, `url`, `path`, `link`, `file_url`, `attach_library`, `active_theme`, `active_theme_path`, `create_attribute`, `icon`, `add_component_context`
   - filters: `t`/`trans`, `placeholder`, `drupal_escape`, `safe_join`, `without`, `clean_class`, `clean_id`, `clean_unique_id`, `add_class`, `set_attribute`, `render`, `format_date`, `add_suggestion`
   - the `{% trans %}…{% plural %}` tag
   - a print node visitor that wraps every print in `render_var` unless it is already escaped
   - the sandbox allow-list: methods on `Attribute`; `id`, `label`, `bundle`, `get`, `toString`; `get*`, `has*`, `is*`; and anything marked allowed
   - theme debug comments
5. **Values exposed to templates:**
   - `twig.Getter` (`GetAttr(name) (any, bool)`) and `twig.Caller` (sandboxed methods), implemented by `*entity.Entity`, `*field.ItemList`, `*render.Element`, `*sdk.Attribute`, `url.URL`
   - `Attribute` is ported with `addClass`, `removeClass`, `setAttribute`, `removeAttribute`, `hasAttribute`, `hasClass`, `toArray`, `merge` and the exact `String()` output (leading space, escaped values, deduplicated classes)
6. **Loaders:**
   - `@module/x.html.twig` from the module's FS
   - bare names through the theme registry
   - `provider:component` for SDC
   - strings for `inline_template`

## 4. Theme system: `core/theme`

- **Registry.** A port of `Registry::build`:
  - `hook_theme` definitions from module `r.ThemeHook` calls and `theme.Preprocess` implementations
  - the base theme chain
  - template discovery in theme directories, with `node--article.html.twig` mapping to `node__article`
  - suggestion entries completed from their base hook
  - preprocess ordering: initial, then `template_`, then global, then hook-specific from modules then themes
  - `theme_registry_alter`
  - one registry per theme, cached in the snapshot
- **ThemeManager.render:**
  - suggestion hooks (`theme_suggestions_HOOK`, `_alter`)
  - default variables (`attributes`, `title_attributes`, `content_attributes`, `directory`, `is_front`, `logged_in`, `is_admin`, `user`, …)
  - preprocess, with bubbling of `#attached` and `#cache` set in variables
  - render the template
- **Negotiation:** a chain of negotiators, ported: AJAX base page (with `theme_token`), admin theme for admin routes, batch, default.
- **SDC:** discovery of `components/**/*.component.yml`, JSON-schema prop validation (`santhosh-tekuri/jsonschema`), an auto-generated library per component, `replaces` overrides, the `#type component` element, and `include`/`embed` from Twig.

**Theme PHP → Go.** Ported with the procedure in doc 09 §6. Each theme with PHP becomes a Go plugin that registers preprocess functions, suggestion alters, form alters, `library_info_alter` and its theme-settings form.

| Theme | PHP lines to port | Plan |
|---|---|---|
| stark | 0 | Template-free reference; works immediately |
| stable9 | about 100 | Port (base theme for many contrib themes) |
| starterkit_theme | about 55 | Port, and port the `generate-theme` command |
| olivero | about 960 | Port (default front end) |
| claro | about 2,100 | Port (admin theme) |
| default_admin | about 4,000 | **Not ported.** Claro is the only admin theme (owner decision 2026-12-05) |

**Contributed themes.** A theme with no PHP works directly, and all of its non-PHP files are used unmodified (doc 14 Part A). A theme with PHP preprocess needs a port. It follows the procedural-code process in doc 14 §5–§6, which is mechanical for typical preprocess code: setting variables, adding classes and libraries. A later option is a scripting layer (Starlark or JS through goja) for simple preprocess. It is not planned for now.

## 5. Assets: `core/asset`

- `*.libraries.yml` parsing, ported:
  - CSS categories and weights: base -200, layout -100, component 0, state 100, theme 200
  - JS header/footer, attributes, external, minified, preprocess flags
  - `drupalSettings`
  - `dependencies`
  - `library_info_build` and `library_info_alter`
  - the theme's `libraries-override` and `libraries-extend`
- Dependency resolution and minimal-set computation. The `ajax_page_state` diff, so only libraries the page has not already loaded are sent.
- **Aggregation:** lazy, as in Drupal. URLs like `/sites/default/files/css/css_<hash>.css?delta=&language=&theme=&include=<compressed list>` are built on first request by an asset controller. Minification is done with `tdewolff/minify` instead of Drupal's CssOptimizer and JsOptimizer.
- **Core JavaScript** (`core/misc`, `core/assets/vendor` such as jQuery, once, CKEditor 5 build, htmx) is **shipped unchanged** as static files at the same URLs (`/core/misc/drupal.js`).

## 6. Form API: `core/form`

- `form.Form` interface: `ID()`, `Build(ctx, f *Form, st *State) error`, `Validate`, `Submit`. Base form IDs and config forms (`#config_target`) are supported. Confirm forms are a helper.
- **FormBuilder pipeline**, ported:
  - retrieve
  - prepare: `form_build_id`, `form_token` as a placeholder lazy builder, `form_id`, `#action` placeholder, alters `form_alter`, `form_BASE_ID_alter`, `form_ID_alter`
  - process: element defaults, `#parents`/`#name`/`#id`, value callbacks, triggering element detection, `#process`, `#after_build`
  - validate: token, `#required`, `#maxlength`, option validity, `#element_validate`, `#validate`, `#limit_validation_errors`
  - submit, redirect, rebuild and cache
- **Control flow:** PHP's `EnforcedResponseException` and `FormAjaxException` become a returned `form.Outcome`.
- **Form cache:** `key_value_expire` collections `form` and `form_state`, 6 hours. The form and its state are stored as JSON with named callbacks. Form objects are rebuilt from the registry by name plus serialised args.
- **AJAX:** `#ajax` callbacks return commands or elements. `UpdateBuildIdCommand` is added at the front. `#states` emits `data-drupal-states`. HTMX attributes are supported through the `Htmx` builder port.
- **Batch API:** a goroutine-backed job runner, exposing the same `/batch?id=&op=` progress protocol so `batch.js` works. Operations are named callbacks with a JSON `context`.

## 7. Other render-adjacent services

| Service | Port |
|---|---|
| Messenger | Session flash bag, rendered through a `status_messages` lazy builder |
| Pager | `?page=a,b` per element, cache context `url.query_args.pagers:N` |
| Breadcrumbs | Chained builders, path-based by default |
| Menus | `menu_tree` table with materialised path `p1..p9`; tree load, manipulators and build |
| Local tasks, actions, contextual links | From the `*.links.*.yml` files |
| Blocks | Plugins plus `block` config entities with visibility conditions; lazy builder per block |
| Layouts | `*.layouts.yml` plus plugins; `layout_discovery` templates |
| String translation | `t()` returns `TranslatableString` with `@`, `%` and `:` placeholders and plurals via the locale backend |
| XSS | `Xss::filter` and `filterAdmin` ported **exactly** (regex allow-list behaviour), with `Html::escape`, `getClass`, `getId` and `getUniqueId` (per request) |

The XSS filter is ported rather than built on bluemonday, because its output must match Drupal byte for byte.
