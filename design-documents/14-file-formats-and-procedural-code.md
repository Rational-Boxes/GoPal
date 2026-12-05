# 14: Non-PHP file format compatibility, and reimplementing `.module` logic

Requirements added 2026-12-05:

1. For templates, themes and modules, **compatibility of all non-PHP file formats is maintained.**
2. **A process is documented for reimplementing the logic in `.module` files.**

This document sets the compatibility contract (§1–§3) and the `.module` porting process (§4–§6). It extends the general porting procedure in doc 09 and the theme rules in doc 06.

---

## Part A: non-PHP file format compatibility

### 1. The rule

> Every file a Drupal module, theme, profile or recipe ships that is **not PHP** is consumed by Gopal **as-is**: same path conventions, same syntax, same semantics, byte-identical copy. Only PHP is reimplemented (in Go).

Consequences:

- **The files themselves are never edited or converted during a port.** If one misbehaves, that is a defect in a Gopal loader or engine, and it is fixed there. `gopal-build vet --drupal <src>` enforces byte identity (doc 09 Step 6).
- **A theme or module with no PHP works by dropping its folder into `themes/` or `modules/`.** This covers Twig, YAML, CSS, JS, images, fonts and SDC components.
- **Paths are kept:**
  - extension-relative URLs: `/core/misc/…`, `/core/modules/<m>/css/…`, `/themes/contrib/<t>/…`
  - `@module/…` and `@theme/…` Twig namespaces
  - `provider:component` SDC IDs
  - library names (`olivero/global-styling`)

### 2. Format inventory and how each is honoured

The counts are non-test files in Drupal 11.4.14 core modules, themes, profiles, recipes, `misc` and `assets`.

| Format | Count | Used for | Gopal consumer | Compatibility notes |
|---|---|---|---|---|
| `*.html.twig` (+ `*.twig`) | 927 + 15 | Templates | `core/twig` engine with Drupal extensions (doc 06 §3) | Template name → theme hook mapping (`node--article--teaser.html.twig` → `node__article__teaser`); suggestions; `{% trans %}`; `attach_library`; `render_var` print semantics; `@ns/` and `provider:component` includes; theme-debug comments |
| Help topics `help_topics/*.html.twig` | (in the above) | Admin help | `help` module | YAML **front matter** (`---\nlabel: …\nrelated: […]\n---`) parsed with a port of `Component/FrontMatter`; the body is Twig with `help_route_link`/`help_topic_link` functions |
| `*.info.yml` | 93 | Extension metadata | `core/ext` | All keys: `name`, `type`, `description`, `package`, `core_version_requirement` (semver; compared against Gopal's declared Drupal-compatibility version), `dependencies` (`project:module (>=x)`), `lifecycle`/`lifecycle_link`, `hidden`, `required`, `configure`, `version`. Themes add `base theme`, `regions`, `regions_hidden`, `libraries`, `libraries-override`, `libraries-extend`, `ckeditor5-stylesheets`, `logo`, `features`, `generator`, `starterkit`. Unknown keys are kept, not rejected. |
| `*.libraries.yml` | 48 | Asset libraries | `core/asset` | CSS categories and weights, JS options (`header`, `attributes`, `type: external`, `minified`, `preprocess`, `weight`), `drupalSettings`, `dependencies`, `license`, `remote`, `version: VERSION` |
| `*.routing.yml` | 45 | Routes | `core/routing` | Full format, including `route_callbacks`, `options.parameters`, `_auth`, `methods`, requirements. Callables are resolved by **original name** (doc 03 §4). |
| `*.services.yml` | 76 | Services and parameters | `core/di` | `parameters:` are honoured. `services:` entries are documentation only, because services are registered in Go. `gopal-build vet` checks that every service ID listed has a Go registration. |
| `*.permissions.yml` | 36 | Permissions | user module | `title`, `description`, `restrict access`, `dependencies`, `permission_callbacks` (resolved by name) |
| `*.links.menu/task/action/contextual.yml` | 38 / 32 / 20 / 12 | Menu links, tabs, actions, contextual links | `core/menu` | Full format, including `deriver` and `class` (resolved by name) |
| `config/install`, `config/optional` `*.yml` | about 700 | Default configuration | `core/config` | Exact Drupal config YAML. The **YAML emitter reproduces Drupal's output** on export: key order, quoting, multi-line strings, `~`, `''` (doc 04 §7). |
| `config/schema/*.schema.yml` | 89 | Config schema | `core/config/schema` | Wildcards, `[%parent…]`/`[%key]` resolution, `constraints`, `translatable`, `nullable`, `requiredKey` |
| `components/**/*.component.yml` (+ the component's twig, css and js) | 14 | Single Directory Components | `core/theme` SDC | JSON-schema props (incl. PHP class types such as `Drupal\Core\Template\Attribute`, mapped to Go types), slots, `libraryOverrides`, `replaces`, `status`, `$schema` |
| `*.breakpoints.yml` | 5 | Breakpoints | breakpoint module | Full format |
| `*.layouts.yml` | 4 | Layout plugins | `core/layout` | Full format, including `icon_map`, `regions`, `template`, `library`, `class` (by name) |
| `*.icons.yml` | 1 | Icon packs (11.1+) | `core/theme/icons` | Full format, including extractor plugins by ID |
| `*.link_relation_types.yml`, `*.field_type_categories.yml`, `*.config_translation.yml`, `*.ckeditor5.yml`, `*.starterkit.yml` | 5 / 2 / 2 / 1 / 1 | Plugin definitions | Respective modules | Full format; `class` keys resolve by name |
| `recipe.yml` + `recipes/*/config`, `content/` | 2 in this tree, 32 in `core/recipes` | Recipes, default content | `core/recipe`, `core/defaultcontent` | Full format, including config actions and `${input}` substitution |
| `*.migrate_drupal.yml`, `migrations/*.yml` | 32 + more | Drupal 6/7 migrations | Not consumed | Migration from Drupal 6/7 is out of scope (doc 08) |
| CSS (`*.css`) | 1,007 | Styles | Served and aggregated by `core/asset` | Served byte-identical when not aggregated. Aggregation concatenates and minifies, rewriting `url()` relative paths exactly as Drupal's CssOptimizer does. `*.pcss.css` (335 PostCSS sources in core themes) are build sources only; the compiled `.css` is what is served. |
| JS (`*.js`), source maps (`*.map`) | 2,791 / 27 | Behaviours, AJAX, vendor libraries (jQuery, once, CKEditor 5, htmx) | Served by `core/asset` | **Unchanged.** Server-side protocols the JS relies on are kept exactly: `drupalSettings` JSON, AJAX command JSON, `ajax_page_state`, BigPipe script tags, `data-drupal-*` attributes, `/session/token`, batch progress (doc 06). |
| Images, fonts, icons (`svg`, `png`, `jpg`, `gif`, `ico`, `woff2`, …) | about 720 | Theme and module assets | Static file serving | Unchanged |
| `*.po` | 9 (test or fixtures) | Interface translations | locale module | Gettext PO, including plural forms and the `\x03` plural delimiter |
| `*.csv`, `*.json`, `*.txt`, `*.md`, `*.html` | — | Demo content (Umami CSV), schemas, docs | As used by the porting module | Unchanged |
| `.htaccess`, `web.config`, `robots.txt` | — | Web-server config | Not consumed | Gopal does not run behind Apache rewrites. Its file-serving middleware applies the same protections: no PHP or `.yml` downloads, private files never served directly. |

### 3. Verification: the format corpus test

This test is part of Stage 1 (test port, doc 12) and runs in CI on every change.

1. **Parse everything.** Every non-PHP file in `drupal-latest/core` (including `core/recipes`) must load through its Gopal consumer without errors. The same goes for every file of each target site's themes and confirmed contrib modules (doc 10 §1a):
   - YAML → typed definitions
   - Twig → compiled AST
   - SDC schemas → validated
   - libraries → resolved dependency graph
   - config → schema-validated
2. **Round-trip config.** For each `config/install` and `config/optional` file: import, then export. The export must be **byte-identical**.
3. **Render templates.** Every core template renders with variables recorded from the reference PHP site, and the DOM is compared (doc 06 §3.3).
4. **Byte identity.** Every copied file in `go-implentation/{modules,themes}` must equal its source in `drupal-latest/` (or in the pinned contrib release).
5. **Theme drop-in.** Each target site's custom theme folder is installed unmodified on the conformance site, and its pages are diffed against the same theme on Drupal (doc 10 §3).

---

## Part B: reimplementing the logic in `.module` files

### 4. What is in `.module` files (and `.inc`, `.theme`, `theme-settings.php`)

`.module` is the PHP file Drupal always loads for an enabled module. Its contents changed over time, so the porting process has to handle both eras:

| Era | Typical contents |
|---|---|
| **Drupal 11.4 core** | Mostly **deprecated shims** kept for backwards compatibility. Of 368 functions in core `.module`/`.inc`/`.theme` files, **281 (76%) are `@deprecated`**. Most delegate to a service, e.g. `template_preprocess_node()` → `NodeThemeHooks::preprocessNode()`. The hook logic itself moved to `src/Hook/*` classes (`#[Hook]` attributes). |
| **Contrib and custom modules** (Drupal 8–10 style, still common) | Most of the module's behaviour lives here: procedural hook implementations (`mymodule_form_alter()`, `mymodule_node_presave()`), `hook_theme`, preprocess functions, form submit and validate callbacks referenced by name, batch operations, helper APIs that other modules call, and constants. |

`design-documents/tools/inventory_module.py` classifies every function and constant in these files into one of the following kinds (table `module_artifacts`):

| Kind | How it is detected | Default disposition |
|---|---|---|
| `deprecated_shim` | `@deprecated` in the docblock. The tool records the "Use … instead" target. | **skip**: port the target service or class instead |
| `proc_hook` | Docblock says `Implements hook_X()`, or the function has `#[LegacyHook]` | port → `sdk.Implement` |
| `preprocess` | `template_preprocess_*` or `<ext>_preprocess[_hook]` | port → `theme.Preprocess` |
| `suggestions` | `<ext>_theme_suggestions_*` | port → typed suggestion hook |
| `callback` | Its name appears as a quoted string anywhere in core or the module: code, config or YAML | port → `r.Callback("<exact php name>", fn)` |
| `api_function` | Called from other extensions | port → exported Go func in the module's `api` package |
| `helper` | Everything else | port → unexported Go func |
| `constant` | `const X =` or `define('X', …)` | port → Go `const` (exported in `api` if used elsewhere) |

Detection is a heuristic. The porter reviews every row (§5 step 2).

### 5. Process: porting a `.module` (or `.inc`, `.theme`) file

This runs inside doc 09 Step 5, after the tests are ported (doc 09 Step 3).

**Step 1: Inventory.** Run `inventory_module.py <name>` (or `--theme`, or `--module-dir` for contrib). List the procedural rows:

```sql
SELECT kind, symbol, notes FROM module_artifacts
 WHERE module='<name>'
   AND (source_path LIKE '%.module' OR source_path LIKE '%.inc' OR source_path LIKE '%.theme'
        OR source_path LIKE '%theme-settings.php')
 ORDER BY kind;
```

**Step 2: Review the classification.** For each row, confirm the kind. Look especially for **hidden callers**: places that call a function by its name in data rather than in code. Grep the module, its config and the target site's config export for the function name. Typical places:

- `#submit`, `#validate`, `#element_validate`, `#process`, `#after_build`, `#pre_render`, `#post_render`, `#value_callback`, `#ajax['callback']` in form and render arrays
- batch `operations` and `finished`
- `_title_callback` / `_custom_access` in routing YAML
- field storage settings `allowed_values_function` (the options module)
- `permission_callbacks`
- views `callback` options
- `hook_hook_info` groups
- `call_user_func`, `$function()` and `function_exists()` patterns

A function reached only by name is a `callback`, even if the tool said `helper`.

**Step 3: Dispose of deprecated shims.**
- Do not port the shim. Make sure its target is ported, usually a service, `src/Hook` class or entity method. Record the mapping in `notes`.
- **Exception:** a deprecated function still referenced by name in shipped config, templates or a target site's config is also registered under its old name as a thin `r.Callback` alias.

**Step 4: Port by kind.** The mapping recipes follow (§6). Rules:
- Keep behaviour, not structure.
- Remove the patterns from doc 01 §4: no globals, no `drupal_static`, no by-reference arrays.
- Copy user-visible strings exactly.

**Step 5: Ordering.**
- Procedural hooks run in module order: weight, then name. `hook_module_implements_alter` changes that order.
- Reproduce it with `sdk.Implement` ordering options (`First`, `Last`, `Before`, `After`).
- Check `core.extension` weights of the site being migrated (doc 08). Module weights are kept, so relative order survives.

**Step 6: Includes and loading.**
- `.inc` files loaded with `module_load_include()`, `require_once` or `hook_hook_info` groups need no counterpart. Their functions are ported like `.module` functions.
- The loading mechanism itself is dropped. The Go package is always fully linked.

**Step 7: Test and record.** The ported tests for the module must pass (doc 09 Step 8). Set `module_artifacts.status='done'` and `go_target=<file:symbol>` for every row. A skipped shim also records its target.

### 6. Mapping recipes, by kind

**6.1 Procedural hook implementation.** Typical contrib code:

```php
/**
 * Implements hook_form_FORM_ID_alter().
 */
function mymodule_form_node_article_form_alter(&$form, FormStateInterface $form_state, $form_id) {
  $form['field_teaser']['#access'] = \Drupal::currentUser()->hasPermission('edit teasers');
  $form['actions']['submit']['#submit'][] = 'mymodule_article_submit';
}

function mymodule_article_submit($form, FormStateInterface $form_state) {
  \Drupal::messenger()->addStatus(t('Saved %title.', ['%title' => $form_state->getValue('title')[0]['value']]));
}
```

```go
// hooks.go
func (m *Module) Register(r *sdk.Registrar) error {
    sdk.Implement(r, form.HookAlter.For("node_article_form"), alterArticleForm)
    r.Callback("mymodule_article_submit", articleSubmit) // exact PHP name: may be stored in cached form state
    return nil
}

func alterArticleForm(ctx context.Context, f *form.Form, st *form.State, formID string) error {
    acct := sdk.CurrentUser(ctx)
    f.Child("field_teaser").SetAccess(sdk.AccessIf(acct.HasPermission("edit teasers")).CachePerPermissions())
    f.Path("actions", "submit").AppendSubmit("mymodule_article_submit")
    return nil
}

func articleSubmit(ctx context.Context, f *form.Form, st *form.State) error {
    title := st.Values().Path("title", 0, "value").String()
    sdk.Messenger(ctx).AddStatus(sdk.T("Saved %title.", sdk.Args{"%title": title}))
    return nil
}
```

Notes:
- The typed hook for `hook_form_FORM_ID_alter` is `form.HookAlter.For(id)`.
- Access is expressed as an `AccessResult` with cacheability. A bare bool becomes `AccessIf`, and the porter adds the right cache context, which PHP got implicitly through `#access` bubbling.

**6.2 `hook_theme` and `template_preprocess_HOOK`.**

```php
function mymodule_theme() {
  return ['mymodule_card' => ['variables' => ['title' => NULL, 'items' => []]]];
}
function template_preprocess_mymodule_card(&$variables) {
  $variables['count'] = count($variables['items']);
  $variables['attributes']['class'][] = 'card';
}
```

```go
r.ThemeHook("mymodule_card", theme.HookDef{Variables: theme.Vars{"title": nil, "items": []any{}}}) // template mymodule-card.html.twig (verbatim)
sdk.Implement(r, theme.TemplatePreprocess.For("mymodule_card"), func(ctx context.Context, v *theme.Variables) error {
    v.Set("count", v.List("items").Len())
    v.Attr("attributes").AddClass("card")
    return nil
})
```

- `theme.TemplatePreprocess` runs at the "template_" position in the preprocess order (doc 06 §4).
- `MODULE_preprocess_HOOK` uses `theme.Preprocess.For(hook)` and runs at the module position.
- `MODULE_preprocess` (all hooks) uses `theme.Preprocess.All()`.

**6.3 Theme suggestions.** `mytheme_theme_suggestions_node_alter(array &$suggestions, array $variables)` becomes `sdk.Implement(r, theme.SuggestionsAlter.For("node"), fn)`, where `fn(ctx, s *theme.Suggestions, v *theme.Variables)`. The template files those suggestions point to are verbatim Twig.

**6.4 Callbacks referenced by name.** Register the Go function under the **exact PHP name**:
- a function `'mymodule_submit'`
- or a static method `'Drupal\mymodule\Foo::bar'`

The name can live in YAML, in stored config (`allowed_values_function: mymodule_allowed_values`), in cached form state, or in render-cache entries. Example from core: `options_allowed_values` is classified `callback`, so it gets `r.Callback("options_allowed_values", …)`.

**6.5 Public API functions.**
- Export them from the module's `api` package: `node.TitleList(...)`, `options.ValuesInUse(...)`. Record the PHP name in `go_target`, which serves as a name map for porters of dependent modules.
- A dependent module's PHP call `mymodule_foo()` becomes `mymoduleapi.Foo()`.
- Keep `api` minimal (doc 03 §6).

**6.6 Helpers and constants.** Helpers become unexported Go functions; for example, `_olivero_hex_to_hsl` becomes `hexToHSL` with table tests ported from any PHP test. Constants become Go `const`s, exported in `api` if other modules use them.

**6.7 Install-file functions** (`.install`):

| PHP | Go |
|---|---|
| `hook_schema` | `r.Schema` |
| `hook_install` / `hook_uninstall` | `sdk.Implement(r, ext.HookInstall, …)` |
| `hook_requirements` | `sdk.Implement(r, system.HookRequirements, …)` (status report and install checks) |
| `hook_update_N` / `post_update` | Not ported (doc 09 Step 2). Any data fix-up needed for imported sites goes into the module's `r.DrupalMigration` mapper. |

**6.8 Global state and service access:**

| PHP | Go |
|---|---|
| `drupal_static()` / `&drupal_static(__FUNCTION__)` | Request-scope cache `sdk.RequestCache[T](ctx, key)` |
| `static $cache` | A service field, if process-wide and safe to share; otherwise the request scope |
| `\Drupal::service('x')` | `sdk.Get[T](ctx, "x")` |
| `\Drupal::currentUser()` | `sdk.CurrentUser(ctx)` |
| `\Drupal::config('x')` | `sdk.Config(ctx, "x")` |
| `global $base_url` | `sdk.RequestScope(ctx).BaseURL()` |

**6.9 Theme files** (`*.theme`, `theme-settings.php`, theme `src/Hook`). These use the same kinds and recipes. Theme settings forms (`THEME_form_system_theme_settings_alter`) become `form.HookAlter.For("system_theme_settings")`, registered by the theme plugin. Olivero's inventory, for example, shows:
- 1 `proc_hook` (`olivero_form_system_theme_settings_alter`)
- 1 `helper` (`_olivero_hex_to_hsl`)
- 35 `src/Hook` implementations
- 71 verbatim templates and 202 verbatim assets

### 7. Definition of done for procedural code

Added to doc 09's checklist:

- [ ] Every `.module`, `.inc`, `.theme` and `theme-settings.php` row in `module_artifacts` is `done` (with `go_target`) or `skipped` (with its deprecated-shim target or another reason).
- [ ] A grep for every ported `callback` name in module config, YAML and the target sites' config exports finds a matching `r.Callback` registration (`gopal-build vet`).
- [ ] Hook ordering matches Drupal for every hook with more than one implementation in the target site's module set. Checked by `gopal hooks:list <hook>`, diffed against Drupal's ordering.
- [ ] No non-PHP file of the extension was modified (§3 step 4).
