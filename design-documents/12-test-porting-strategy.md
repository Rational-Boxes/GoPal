# 12: Test porting strategy (Stage 1)

Requirement added 2026-12-05: **the first stage of the reimplementation is porting Drupal's unit and integration tests.** The ported tests become Gopal's executable specification. Every later stage is measured by how many of them pass.

## 1. What was pulled and catalogued

The tests ship inside the Drupal 11.4.14 release, so they are already in `drupal-latest/`:

- `core/tests/Drupal/{Tests,KernelTests,FunctionalTests,FunctionalJavascriptTests,BuildTests,Nightwatch,TestSite,TestTools}`
- `core/{modules,themes,profiles}/*/tests/src/{Unit,Kernel,Functional,FunctionalJavascript}`
- fixture extensions in `*/tests/modules` and `*/tests/themes`

A script catalogued every test class into `project-memory.db`:

| Table | Contents |
|---|---|
| `drupal_tests` | One row per test class: path, owner (module or `core`), subsystem, type, class, base class, abstract flag, number of test methods and data providers, groups, required `$modules`, lines. Tracking columns: `disposition`, `go_test`, `status`. |
| `drupal_test_fixtures` | One row per fixture module or theme: path, owner, PHP lines, status. |

| Type | Classes | Test methods | Disposition after initial triage |
|---|---|---|---|
| Unit | 915 | 3,873 | 782 todo · 118 skip |
| Kernel (integration) | 1,767 | 3,956 | 1,267 todo · 438 skip |
| Functional (HTTP) | 1,632 | 2,387 | 1,442 todo · 80 skip |
| FunctionalJavascript | 253 | 413 | 230 todo · 7 skip |
| Build | 20 | 51 | all skip |
| **Fixtures** | 442 modules (61.5k PHP lines) + 77 themes | | |

Initial skip rules:
- migrate, migrate_drupal and migrate_drupal_ui; the importer replaces them (doc 08)
- update-path tests for PHP schema upgrades
- Composer and build tooling
- package_manager, update, announcements_feed and settings_tray
- tests of PHP-runtime mechanics: class loading, PhpStorage, proxy building, annotations

Useful queries:

```sql
SELECT owner, type, count(*), sum(test_methods) FROM drupal_tests
 WHERE abstract=0 AND disposition!='skip' GROUP BY owner, type;
SELECT status, count(*) FROM drupal_tests GROUP BY status;       -- progress
```

**Running the PHP suite.** PHP and Composer are not installed. The release also does not bundle the PHPUnit dev dependencies (`drupal/core-dev`). Running the original tests as a reference oracle (§6) needs a separate PHP 8.3+ environment, ideally a container: `composer create-project drupal/recommended-project:11.4.14`, then `composer require --dev drupal/core-dev:11.4.14`.

## 2. Principle: port the specification, not the PHP API

Drupal tests call PHP APIs directly, for example:

```php
$this->container->get('entity_type.manager')->getStorage('node')->create([...])
```

A Go test cannot call those. Each test is therefore ported **against Gopal's Go API**, which is designed in docs 03–06. The test keeps the same scenario, data, assertions and expected values.

So Stage 1 has three parts:

1. **API skeleton.** Package layout, exported types, interfaces and function signatures for every subsystem a ported test touches. Bodies return `sdk.ErrNotImplemented`. The skeleton is the API design, written as code.
2. **Test harness.** `gopal/testkit` (§3).
3. **The test port itself.** Tests start **red** (compiling, failing) and turn green as later stages implement the code.

## 3. Test harness: `gopal/testkit`

Each Drupal base class gets a Go equivalent. All of them run in static-link mode (doc 03 §8), so `go test -race` works.

| Drupal base | Gopal equivalent | What it provides |
|---|---|---|
| `UnitTestCase` | Plain `testing` + `testkit/assert` | Table tests. Data providers become `[]struct{…}` cases with `t.Run(name, …)`. Mocks: hand-written fakes for the interfaces. |
| `KernelTestBase` | `testkit.Kernel(t, testkit.Modules("node","user",…), testkit.Schema(…), testkit.Config(…))` | A throwaway PostgreSQL database per test (a shared PostgreSQL instance, started with `fergusstrange/embedded-postgres` or a CI service container; each test gets `CREATE DATABASE … TEMPLATE` from a pre-installed template, so it is fast), a kernel snapshot with only the listed modules, `InstallEntitySchema`, `InstallConfig`, `InstallSchema`, `SetCurrentUser`, a `Container()` accessor. Mirrors `$modules`, `installEntitySchema()`, `installConfig()`. |
| `BrowserTestBase` | `testkit.Site(t, testkit.Profile("testing"\|"standard"), testkit.Modules(…), testkit.Theme("stark"))` | A full install in a temp dir plus an `httptest.Server`. A `Browser` with `Get`, `Post`, `SubmitForm(values, button)`, `ClickLink`, `Login(user)`, `Logout`, cookie jar. `Assert()` gives `StatusCodeEquals`, `PageTextContains`, `ElementExists(css)`, `FieldValueEquals`, `ResponseHeaderEquals`, `AddressEquals`, using goquery. Helpers: `CreateUser(perms…)`, `CreateNode`, `CreateContentType`, `PlaceBlock`. |
| `WebDriverTestBase` (FunctionalJavascript) | `testkit.BrowserJS(t, …)` on `chromedp` | Same site harness plus a headless Chrome. **Ported last** (§5). |
| Nightwatch | Unchanged | Pointed at a Gopal test site. Needs Node.js. |
| REST/JSON:API `ResourceTestBase` | `testkit/apitest` | Expected-document builders plus a per-entity-type matrix of formats, auth providers and methods. These tests are the main spec for doc 11. |

**Fixture modules.** The 442 test modules are ported as Go modules under `go-implentation/testmodules/<name>`. They follow the standard procedure (doc 09) in a reduced form: only what the tests use. They are built **statically only** and never shipped. Port each fixture the first time a ported test needs it, not in bulk. Track it in `drupal_test_fixtures.status`.

## 4. The porting workflow for one test class

1. **Pick** the next class: by subsystem order (§5), then by fewest unported fixtures.
2. **Triage** it and set `disposition`:
   - `port`: the scenario carries over directly.
   - `adapt`: it carries over, but asserts PHP-specific details, such as class names, exception classes or the `#theme` key spelling. Rewrite those asserts to the Go equivalent and keep the behaviour.
   - `replace`: what it tests is PHP-internal, but there is an equivalent Go concern. Example: container compilation tests become snapshot-build tests. Write a new test and link it in `notes`.
   - `skip`: not applicable. Give the reason in `notes`.
3. **Generate a skeleton** with `gopal-testport` (§4.1). It produces `*_test.go` with one subtest per PHP test method, the original PHP body in a comment block, and data providers converted where they are literal arrays.
4. **Translate** the bodies to the testkit API. Keep the original method name in the subtest name: `t.Run("testNodeAccessBasic", …)`. Keep expected values literal, so it is clear they came from Drupal.
5. **Add API to the skeleton** for anything the test needs that is missing, as a stub. Never weaken an assertion to make it compile.
6. **Record** it: `go_test` = Go file and test name, `status` = `ported_failing`. Later, a CI job flips it to `passing`.
7. **Expected failures.** Red tests are kept out of the "must pass" CI gate through `testkit/expect.yaml`, generated from `drupal_tests.status`. CI fails if:
   - a test listed as passing fails, or
   - a test listed as failing starts passing without the list being updated.

   That way progress is always recorded.

### 4.1 `gopal-testport` (tool to build in Stage 1)

- Parses PHP with a Go PHP parser (`github.com/VKCOM/php-parser` or a successor).
- Emits test function skeletons, data-provider tables (literal arrays to Go literals), a `// PHP:` comment with the original source, and the `$modules` list as `testkit.Modules(...)`.
- Applies a table of mechanical rewrites:

| PHP | Go |
|---|---|
| `assertEquals`, `assertSame` | `assert.Equal` |
| `assertTrue` | `assert.True` |
| `assertCount` | `assert.Len` |
| `$this->drupalGet($p)` | `b.Get(p)` |
| `$this->assertSession()->statusCodeEquals(200)` | `b.Assert().StatusCodeEquals(200)` |
| `$this->drupalCreateUser([...])` | `s.CreateUser(...)` |
| `$this->container->get('x')` | `sdk.Get[...]` (TODO marker) |

- **Deterministic and idempotent:** rerunning it never overwrites hand-edited bodies (marker comments).
- An AI-assisted pass can then translate bodies in bulk. **Every translated test is reviewed by a person** before it counts as ported.

## 5. Order of porting

This follows the dependency order of the implementation, so tests for foundations exist before the code above them is written:

1. **Component** (pure functions, the best ROI): `Utility` (Html, Xss, UrlHelper, Unicode, NestedArray, SortArray, Crypt, Number, Random), `Render/FormattableMarkup`, `Gettext`, `Graph`, `Diff`, `Transliteration`, `Uuid`, `Datetime`, `Serialization/Yaml`, `FrontMatter`. These are mostly unit tests with data providers and give quick, exact vectors.
2. **Core foundations:** middleware framework and site resolution (doc 13 §6), Database (Kernel tests on PostgreSQL), Cache, KeyValue, State, Lock, Queue, Flood, Config (+ schema), Extension and hooks, Routing, Access, Session, Password, Path processing.
3. **Entity, field and typed data:** Entity CRUD, revisions, translations, query, validation, field types (`core/tests/Drupal/KernelTests/Core/Entity` and `Field`), plus the `field` and `text` modules.
4. **Headless API set** (doc 11): serialization, rest (including the 288 `*/Functional/Rest/*` classes), jsonapi, basic_auth, user JSON endpoints, file upload. These carry the **highest priority after the foundations**, because they are the drop-in contract.
5. **Render, theme, Twig, forms, assets:** `Core/Render`, `Core/Theme`, `Core/Template`, `Core/Form`, `Core/Asset`. Twig conformance also uses Twig's own fixture tests (doc 06 §3).
6. **M-H module tests** (`modules.milestone='M-H'`), including the contrib Tier 1 tests.
7. **M-A (admin interface) module tests**, Functional included, together with the **FunctionalJavascript tests of admin features**: field_ui, ckeditor5, media_library, views_ui, block placement, `#states`/AJAX forms. Port these to chromedp during M-A, not at the end.
8. **M-F, then later modules**, in the order of doc 07 and doc 10 §1.

**Format corpus test.** This also belongs to Stage 1 (doc 14 §3). Every non-PHP file in Drupal core must parse through its Gopal consumer, and config must round-trip byte-identically. Its parse half runs from the start, against the API skeleton's loaders.

**Stage 1 exit criteria:**
- `testkit` is complete.
- `gopal-testport` works.
- The API skeleton compiles.
- Groups 1–4 are fully ported (status `ported_failing` or better).
- Group 5 is ported for `Core/Render` and `Core/Form`.
- Every remaining class is triaged.

Groups 5–8 can keep being ported in parallel with implementation in later stages. **No module's implementation starts before its tests are ported** (doc 09 step 3).

## 6. Two complementary oracles

| Oracle | Strength | Weakness |
|---|---|---|
| Ported PHPUnit tests (this document) | Precise, fast, runs in `go test`, shows intent | Only what Drupal thought to test, and the translation can drift |
| Differential harness (doc 11 §5, doc 10 §3) | Compares real behaviour, including untested details such as JSON member order and headers | Needs a PHP reference environment, and the output needs normalising |

Both are needed. When a ported test and the differential harness disagree, the **observed behaviour of Drupal 11.4.14** wins. The test is fixed and the fix is noted in `drupal_tests.notes`.

## 7. Effort and staffing signal

There are about 9,400 test methods to port, plus fixture modules as needed. Measuring the actual per-class porting rate (with tooling and AI assistance) during the first 2–3 weeks is an explicit Stage 1 deliverable. The roadmap (doc 10) is re-planned from that measured rate, not from guesses.
