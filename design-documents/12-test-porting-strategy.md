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

### 4.2 Status and conventions (Stage 1, 2026-12-05)

`gopal-testport` and `gopal-testgate` exist (`go-implentation/cmd/`), with `scripts/port-tests.sh <drupal test dir> <go dir>` as the driver. Group 1, Component, is generated:
- **Covered:** 51 generated classes with 1,479 tests and data sets. A cross-check against PHPUnit's own list (`scripts/check-ported-datasets.py`, fed by `phpunit --list-tests` in the reference container) matches every test and data-set name.
- **Translated (bodies written, awaiting review):** all 17 `Utility` classes, plus Graph, Version, Uuid, Json, Yaml, FrontMatter, FileSecurity, Transliteration, Diff, FileSystem, Render, Gettext, Discovery, Plugin (with Context and Discovery) and Datetime. Group 1 is fully translated. They fail against the zero-value API skeletons, as intended.
- **Triaged out:** 36 classes `skip` and 7 `replace`. Skipped are Doctrine annotations, `ProxyBuilder`, `PhpStorage`, `ClassFinder`, PHP attributes and reflection, `Inspector`, the Guzzle cookie shim, the PECL YAML backend and FileCache (a Go process parses once at boot). Replaced are the PHP-array DI container dumps (by snapshot tests in `core/di`), `SecuredRedirectResponse` and `DrupalComponentTest`. `DrupalComponentTest` became `component/boundary_test.go`, the first green class: it checks that `component/` imports nothing from the host. `TimeTest` and `TimeWithNoRequestTest` are green against a real `datetime.Time`, the first implementation written against ported tests.

Group 2, the core foundations, has started with its unit tests (kernel tests wait for `testkit.Kernel`, except the Database ones, which run on the database-only harness in `core/db/kernel`). Flood, Lock, Queue, Password and State are translated **and implemented**, and so are 11 of the 12 Cache classes, the cache contexts manager and the nine request and user cache contexts. `State` is built on `cache.Collector`, as Drupal's State is a CacheCollector. With `utility.Random`, implemented once `testkit.RandomMachineName` turned out to return `""` from its skeleton, 97 classes are green (including `CryptTest`, and `YamlTest` and `JsonTest` now that the serialization components are implemented; YAML is also checked against Drupal on a 35-document corpus). `core/password` is bcrypt with PHP's `$2y$` prefix and PHP 8.4's default cost 12; a compatibility test pins hashes made by PHP's `password_hash()`, and a Go-made hash was checked with `password_verify()` in the reference container. `DatabaseBackendFactoryTest` waits for `core/db`. `Core/Site` (`SettingsTest`) is done. `Core/Config` is built from the bottom up: the storage layer, the dependency manager, the storage comparer, the config objects and the config factory with its overrides, the schema `TypeResolver`, the checkpoint storage with its linear history, the install storages and the config action attributes (18 of 24 classes: all but `Config/Entity`); the Graph, NestedArray, FilterArray and Uuid components were implemented on the way. `Config` and `ImmutableConfig` are one Go type with an immutable flag; the factory is safe for concurrent use, so the immutable objects it hands out are frozen (overrides merged in advance) and a save replaces cached objects rather than changing them. Schema casting on save goes through `TypedConfigManager.CastData`, implemented with config schema. Checkpoints brought `kv.MemoryStore` and `lock.Null`. `config.FileStorage` (the sync directory) writes its `.htaccess` with `component/filesecurity`. `InstallStorage` and `ExtensionInstallStorage` are one Go type reading the extensions' embedded `fs.FS` through an `ExtensionLister` (what `ExtensionDiscovery::scan()` gives), which `core/extension` will provide; their order of files was checked with `drush php:script` on the reference site. The `Config/Entity` classes wait for `core/entity`. `Core/Extension` has started with `Dependency` and `ExtensionVersion`, on `component/version` (a port of PHP's `version_compare()`, pinned by a 45×45 matrix from PHP, and the Version component's `Constraint`). Info files' `core_version_requirement` is checked with Composer's `Semver::satisfies()`, so `component/semver` ports the part of composer/semver 3.4.4 it uses. Its patterns are PCRE; RE2 has no lookarounds or possessive quantifiers and its `\s` leaves out `\v`, so the AND-splitter is a hand-written search and every pattern was rewritten deliberately. Reading the PHP source is not enough to trust such a port, so a 18×54 version-by-constraint matrix from PHP (results and exception messages) pins it, with mutation checks to show the matrix catches mistakes. `component/utility` gained ports of `parse_url()` and `filter_var(FILTER_VALIDATE_URL)`, which `InfoParser` uses for `lifecycle_link`, pinned by a 65-URL corpus from PHP. `InfoParser` reads info files from an `fs.FS` rooted at Drupal's root (in the ported test an `fstest.MapFS` stands in for vfsStream, so `vfs://modules/x` becomes `modules/x`); it was compared with PHP's `InfoParserDynamic` on all 696 core info files, with identical results, and 22 crafted edge cases are pinned in `core/extension/testdata`. A comparison must feed both sides the same files: the drupal.org package adds `datestamp`, `project` and `version` lines that the reference container's Composer install lacks. `Extension` keeps PHP's dynamic properties as ordered `Get`/`Set` values and serializes to JSON without its root, which the caller supplies on decoding (PHP reads it from the container). `ModuleInfoTest`, `GenericTestExistsTest` and `DefaultConfigTest` check Drupal's shipped module tree and wait for Gopal's core modules; `DatabaseDriverListTest` waits for `core/db`. `ExtensionDiscovery` walks an `fs.FS`; PHP sorts its results with `array_multisort()`, whose last key is the `Extension` objects themselves, so ties break by pathname rather than by directory order, and profile weights are the keys of the profile directories (machine names, from `ModuleExtensionList`). It was compared with PHP on Drupal's whole tree in four configurations (with and without the info parser and tests, three sets of profile directories), with identical results and order, and a crafted tree with PHP's answers is pinned in `core/extension/testdata/discovery_edge.json`. PHP's process-wide static scan cache becomes a per-instance one, since a Gopal process runs for a long time. `ExtensionList` is `extension.List`: the abstract methods its subclasses override are hook fields, and the cache, state, info parser and module handler are narrow interfaces (`cache.Backend`, `StateStore`, `InfoParserInterface`, `Alterer`) that the PHP test's prophecy mocks become fakes of. `phpversion()` for info files' `php` key is `extension.PHPVersion`, the reference environment's 8.4.28. Mutation checks must report a mutant that does not compile separately from one that survives. `ThemeExtensionList` is `extension.ThemeList` on the list's `AfterList` and `AlterInfo` hooks; list defaults are deep-copied, as PHP copies arrays, so one theme's dependencies never leak into another's. `buildModuleDependencies()` is `extension.BuildModuleDependencies`, and `requires`/`required_by` hold `*Dependency` values in Drupal's order, which needed `component/graph` to keep ordered paths with edge values (`AddEdge`, `PathList`; a transitive path carries the last edge's value), pinned against PHP's Graph. The theme list was compared with PHP on Drupal's 82 core and test themes with no difference; the pinned fixture (`core/extension/testdata/theme_list.json`) adds crafted themes for engine inheritance, a base-theme loop and a missing base, and was produced by running PHP on exactly the fixture's files, so it does not depend on the reference site's tree. `ModuleHandler` is `extension.ModuleHandler`, with Drupal's hook lists and ordering operations in the new `core/hook` package. Hook implementations are known by the identifiers the hook collector records (a function name or `Class::method`), because Go functions cannot be compared; a `CallableResolver` turns an identifier into a listener, and an optional `FunctionResolver` provides `legacyInvoke()`'s `MODULE_HOOK()` fallback. Gopal loads no PHP files, so the test's `function_exists()` checks become "the module was loaded and the function is registered". Drupal's test hardly exercises `alter()`, so 21 crafted scenarios (several alter hooks combined, every ordering rule, `hook_module_implements_alter()`, duplicate listeners) were run through PHP and pinned in `core/extension/testdata/module_handler_alter.json`. They showed that PHP HTML-escapes the quotes in its duplicate-listener warning, and that an alter with one implemented hook skips ordering rules and `hook_module_implements_alter()`. The typed `sdk.Implement` API of doc 03 will sit on top of this handler. `ThemeHandler` is `extension.ThemeHandler` over a `ThemeLister` interface that `*ThemeList` implements. Go's lists hold `*Extension`, so PHP's `instanceof Theme` is "an extension of type theme". Its listing, `addTheme()` properties and `hasUi()` were compared with PHP on crafted themes (`core/extension/testdata/theme_handler.json`), including `hidden` given as `1`, `"1"`, `0` and `"0"`. The two uninstall validators return translatable markup, so Core/StringTranslation was ported next (`core/stringtranslation`), and the validators after it. In Go, `TranslatableMarkup` formats its translation through the newly exported `render.PlaceholderFormat`. A translator may query the database, so translation takes a context and `Render(ctx)` returns errors; `String()` cannot fail. Gopal has no global container, so a nil translation service renders source strings. The locale module's plural formula is an optional `PluralFormula` interface. `ByteSizeMarkup` needed PHP 8.4's `round()`, which corrects for decimal representation (0.285 rounds to 0.29): `utility.RoundPHP` is pinned bit for bit against PHP on 1,733 cases, and byte sizes and plural forms against PHP in `core/stringtranslation/testdata/php_markup.json`. One PHP quirk is kept: a translated plural string of `"0"` is falsy, so it is translated again. `validateConfigImport()`, which Drupal's test does not reach, was compared with PHP in `core/extension/testdata/uninstall_validators.json`. Core/Extension is now done apart from tests that need core modules or `core/db`. Core/Database has started with its unit tests in `core/db`. The query builder keeps Drupal's named placeholders (`:db_condition_placeholder_N`) and ordered argument arrays, so code that alters queries sees what PHP code sees; turning them into PostgreSQL's `$n` is the dialect's job when a statement is prepared. `Condition` was compared with PHP on the reference site's pgsql connection on 32 crafted cases (`core/db/testdata/condition_pgsql.json`). They showed that pgsql maps `LIKE` to `ILIKE` without an `ESCAPE` clause, while a lowercase `like` misses the driver's map and gets the generic `LIKE … ESCAPE`. PHP lets a driver subclass `Condition`; Go drivers customise it through `MapConditionOperator`. `Select` followed, compared on 49 queries (`select_pgsql.json`), and with it the pgsql dialect in `core/db/dialect/pgsql`. PHP drivers subclass `Select`; a Go dialect implements `db.SelectDialect` instead, which replaces `orderBy()`, `addExpression()` and `orderRandom()`. Two PHP details are now pinned. `Connection` seeds its escape cache with `"" => ""`, so `EXISTS` conditions have no field. pgsql's `orderBy()` never adds the ordered field to the selection, because `escapeField($field)` always differs from the field once it is quoted. Database URLs convert through a registry of compiled-in drivers. Drupal's `namespace` and `autoload` keys have no Go counterpart, and test drivers are registered by the tests that use them. All seven unit test classes are green, `ConnectionTest` included. `schema()` is abstract in Drupal, with each driver's connection making its own Schema class, so a Go driver provides it through `db.SchemaProvider`, not the driver-class registry. Drupal 11.4 refuses `getDriverClass('Schema')`. The pgsql `Schema` (`core/db/dialect/pgsql/schema.go`) was compared with Drupal on 101 operations run in order on the reference site: table creation with every field type, hashed long identifiers at the 63-character limit, `addField` with `initial` and `initial_from_field`, `changeField` across bytea, text, numeric and serial, keys, indexes, renames with their sequences, comments, introspection and every schema exception message. Catalog snapshots after each step are pinned in `core/db/dialect/pgsql/testdata/schema_php.json`. Drupal's pgsql connection wraps each statement of a transaction in a savepoint, so the probe's rolled-back transaction gives the same results as Go's autocommit. Mutation checks kill all non-equivalent mutants but one: the table-information cache reset after `addField`, which will become observable once Insert and Update, which read the cache, are ported. Two pgsql Schema bugs turned up (`changeField()` to a renamed serial, and to `text` with a length) and are reproduced, not fixed, in Go. They and the other defects are logged in `drupal-bug-log.md` with failing tests in `drupal-bug-tests/`. Transactions followed (`core/db/transaction.go`). PHP has one transaction manager per connection, which is one per request; a Gopal connection is a shared pool, so, as doc 04 has it, the manager travels in the context: `StartTransaction(ctx, name)` returns the context that carries the transaction, and the root transaction pins one pooled connection (`db.PinnedClient`, from the client's `Pin`) until the stack is empty again. PHP ends a transaction in its destructor; Go calls `Transaction.Close()`, so the PHP tests' `unset($transaction)` maps one-to-one. `Connection.Tx(ctx, fn)` and `OnCommit` are the doc 04 conveniences on top. pgsql's per-statement `mimic_implicit_commit` savepoint, which stops a failing statement from aborting the transaction, is the `db.StatementSavepointer` driver hook. Drupal's transaction tests are kernel tests and wait for `testkit.Kernel`, so their scenarios, with a few more (out-of-order commits, a new root before the old handle ends, `commitAll()`, a failing statement), were run through Drupal's manager on the reference site's `drupal_test` database and are replayed in Go with every result, stack dump and exception message (`core/db/dialect/pgsql/testdata/transaction_php.json`). Go tests cover what PHP has no counterpart for: connection pinning and release, independent contexts, `Tx`, `OnCommit`, and `Close` with a transaction left open. Mutation checks kill every mutant that pgsql can observe; the survivors touch only drivers without transactional DDL or a failed ROLLBACK. The write queries followed (`core/db/write.go`): Insert, Update, Delete, Truncate, Upsert and Merge, with their exceptions. PHP drivers subclass the queries; a Go driver implements hooks instead (`db.InsertDriver`, `UpdateDriver`, `UpsertDriver`, `ImplicitCommitDriver`), and pgsql's are in `core/db/dialect/pgsql/write.go`. pgsql's queries bind their values with `bindParam()` and run `execute(NULL)`, so they skip `query()`'s boolean-to-integer cast: FALSE goes to PostgreSQL as `''`, and Go does the same. Blob fields are bound as `PDO::PARAM_LOB`, which pdo_pgsql sends as an escaped bytea literal (`'\x…'`, checked on the reference site); a Go value of type `db.LOB` is bound that way. Execution runs in a `mimic_implicit_commit` savepoint inside a transaction, and errors are reported without arguments (`Array\n(\n)\n`), as pgsql does. PHP's `(int)` cast and `json_decode($json, TRUE)` became `phparray.ToInt` and `phparray.DecodeJSON`, both pinned against PHP. The Database kernel tests now have a harness: `core/db/kernel` ports the database part of `KernelTestBase` (a fresh test database with a `test12345678` prefix as the default connection, its context carrying the transaction manager) and `DatabaseTestBase` (the `database_test` module's tables, from its `hook_schema()` dumped on the reference site to `testdata/database_test_schema.json`, and the sample data). The kernel itself is not booted yet. On it, Drupal's own `InsertTest`, `InsertDefaultsTest`, `InsertLobTest`, `UpdateTest`, `UpdateComplexTest`, `UpdateLobTest`, `DeleteTruncateTest`, `MergeTest` and `UpsertTest` (65 methods) are translated and green. `TransactionTest` followed: 24 methods pass, the two that PHP itself skips on pgsql are skipped, and two have no Go counterpart (PHPUnit mocks of `Transaction`, and `unserialize()` of one). Drupal runs these tests with `failOnWarning`, so a warning from the Go manager fails them too. PHP's manager destructor asserts an empty stack; Go has no destructors, so `TransactionManager.Destruct()` returns that assertion as `db.ErrAssertion`. `Database::closeConnection()` commits the connection's transactions before dropping it; in Gopal the context's manager does that. Error messages, FALSE values, explicit serial values, LOBs, `INSERT … SELECT`, generated SQL and the queries inside committed and rolled-back transactions were run through Drupal on the reference site in 11 scenarios (135 steps), replayed in Go with every result, exception class and message (`core/db/kernel/testdata/write_php.json`). Mutation checks kill all 42 mutants of the write queries. The Schema survivor noted above, the cache reset after `addField`, is now killed too. Three more Drupal bugs turned up, all reproduced in Go for now: a multi-row insert with explicit serial values leaves the sequence below the values it inserted, an Upsert with fields but no values runs `VALUES ()`, and the write queries send FALSE as `''`. They are bugs 6 to 8 in `drupal-bug-log.md`, with failing tests. A driver provides a `db.Driver` (identifier quotes, name, namespace, dialect), which `pgsql.Dialect` implements. `getDriverClass()` looks classes up in a registry that drivers fill (`RegisterDriverClass`), not through autoloading. `findCallerFromDebugBacktrace()` turns Go's runtime frames into PHP-shaped ones: a Go frame names the running function, a PHP frame the called one, so each PHP frame takes its function from one Go frame and its file and line from the next. The class is the package path, or `package.Type` for a method. Fetch modes are `db.FetchAs`; Object and Associative rows are both ordered arrays, since Go has no `stdClass`. `expandArguments()` was compared with PHP (`expand_arguments.json`): `$args += …` keeps an existing `:a__0`, and an empty array leaves `IN ()`. The pgsql client (`pgsql.Open`, on `jackc/pgx/v5`) emulates PDO as Drupal's driver configures it, with emulated prepares and stringified fetches (decision 20, proposed). Placeholders are found by a port of PHP 8.4's pgsql SQL scanner and bound as quoted literals following `pdo_parse_params()`, and statements run over the simple query protocol. Values come back as PHP strings: booleans are `1`/`0`, floats use PHP's 14-digit precision, and bytea is raw bytes. Ninety queries were run through Drupal on the reference site and are replayed in Go (`core/db/dialect/pgsql/testdata/query_php.json`), covering results, placeholder edge cases and full error messages. PDO's SQLSTATE descriptions were collected from PHP for every PostgreSQL error code. libpq's `LINE n:` excerpt is not reproduced. A Drupal bug turned up: a class-23 SQLSTATE containing letters (`23P01`) makes `ExceptionHandler` throw a `TypeError`, while Go raises the integrity violation. Tests that need a database use `testkit/pgtest`. It starts a throwaway PostgreSQL cluster (initdb in a temporary directory, Unix socket only, fsync off, UTC) the first time a test asks for one, gives each test a fresh database, and is stopped by the package's `TestMain`. It never connects to the reference database. The Render component (`FormattableMarkup`, `HtmlEscapedText`, `PlainTextOutput`) is implemented too, on ports of PHP's `htmlspecialchars()`, `html_entity_decode()` (with the HTML 4.01 entity table generated from PHP) and `strip_tags()`; a 58-input corpus run through PHP 8.4.28 pins those and the UrlHelper protocol filters (`component/utility/testdata/php_html_corpus.json`). Helpers shared by tests of several packages go in a `…test` package next to the code (`core/config/configtest`). The cache contexts read the request scope, `sdk.Request` (doc 02 §5), from `context.Context` in place of Symfony's request stack and the `current_user` service; it holds only what ported code has needed so far. Services the PHP code takes from the container become explicit lookups (`cache.FactoryLookup`, `cachecontext.Lookup`) until `core/di` exists. A sub-package whose name would shadow a standard library package gets its parent's name as a prefix (`core/cache/cachecontext`).

`HtmlTest` is the worked example of a translated class. The mechanical rewrite table in §4.1 is not built yet; bodies are translated by hand or with AI assistance.

**What the generator does:**
- **Two files per class.**
  - `<name>_drupal_gen_test.go` is always regenerated. It holds one `TestXxxTest` with one subtest per PHP method and one sub-subtest per data set, named as PHPUnit names it (the key, or `#n`).
  - `<name>_drupal_test.go` holds the hand-written bodies, each under its PHP source in a comment. The tool only appends stubs to it. A stub fails with `testkit.TODO(t)`, and a provider that is not translated returns `nil`, which also fails.
- **Data providers.** Providers are evaluated into `[]testkit.Case` (values: `string`, `int64`, `float64`, `bool`, `nil`, `testkit.List`, `testkit.Map`, and `testkit.New{Class, Args}` for `new Class(…)`).
  - A small PHP interpreter runs provider code that only builds data. It handles assignments, `$a[]`/`$a[k]`, `+=` (array union), `.=`, `++`, `foreach`, `for`, `if`, `yield`, `return`, string interpolation, the common array and string functions, class constants read from the Drupal source, and calls to `self::`/`static::` helpers. It is capped at 100,000 steps.
  - Values the tool cannot evaluate stay as `testkit.PHP{Source}`.
  - Only providers with other logic become `<Class>_<provider>_manual()` in the hand file. When the generator later learns to evaluate one, the driver deletes the untranslated stub (`scripts/prune-provider-stubs.py`) and warns about translated ones.
- **PHP arrays.** Test values that are PHP arrays become `*phparray.Array` (`component/phparray`: ordered, PHP key normalisation, the PHP 8.3 append rule, `===` and `==`). `testkit.Array`/`ToArray` convert provider values. `assert.Same` and `assert.Equal` use PHP's `===` and `==` for them.
  - String keys in a data set map to parameter names, as PHP's named-argument spread does.
- **Inheritance.** `extends` is followed into the Drupal tree (PSR-4 rules). Inherited tests, providers and `setUp` are ported once per declaring class, as `<DeclaringClass>_<method>`. Their bodies get the concrete class from `testkit.Class(t)`.
  - Abstract classes are not generated.
  - A class that ends up with no tests fails, so it can never pass vacuously. The gate caught four such classes on the first run.
- **Triage.** Classes with `disposition` `skip` or `replace` are not generated.
- **Harness `setUp`.** A `setUp` inherited from a harness base class is a call into `testkit` (`UnitTestCase` → `testkit.UnitTestCaseSetUp`), not a stub per package.
- **Fluent provider objects.** `(new X())->setY(…)` and `$x->setY(…);` in a provider become `testkit.New{…, Calls: []testkit.Call{…}}`; the hand translation applies the calls.
- **`#[Depends]`.** Tests run in dependency order. A test another depends on returns `any`, which the runner keeps in a `results` map when the test passed; the dependent receives it as an extra parameter named after that test, and is skipped when it did not pass, as in PHPUnit. `#[Depends]` combined with a data provider is not supported yet and fails.

**Translation rules.** These come out of `HtmlTest`:
1. **API.** Add any missing API to the implementation package as a **stub that returns zero values**. Do not panic: a panic aborts every other test in the package binary. The test then fails on its assertion, and that is the `ported_failing` state.
2. **PHP static state becomes per-request Go state** (for example `Html::$seenIds` → `utility.HTMLIDs`). When a PHP test relies on static state surviving between data sets, the test file holds one shared value.
3. **`adapt` changes.** Mark them with an `// adapt:` comment, and set `disposition='adapt'` with a note:
   - PHP-only argument kinds (a `MarkupInterface` object becomes `String()`);
   - PHP classes (`\DOMDocument` becomes an `x/net/html` node);
   - exception classes (`\AssertionError` becomes the `ErrAssertion` sentinel, checked with `errors.Is`).
4. **Assertions and literals.** `assertSame` becomes `assert.Same`, which checks the type and the value. `assertEquals` becomes `assert.Equal`. `expectException` and `expectExceptionMessage` become `assert.ErrorIs` and `assert.ErrorContains`. Expected values stay literally as Drupal wrote them.
   - A data set that cannot exist under Go's types (a `NULL` or an object where Go takes a `string`) becomes `testkit.Skip` with the reason.
   - PHP's `vfsStream` becomes `t.TempDir()`.
   - A test helper that reads protected state by reflection uses an `export_test.go` accessor in the implementation package.
   - A PHP `trigger_error(E_USER_WARNING)` that a test turns into an exception becomes a `Warn` hook (default: `slog.Warn`) that the test captures; Go carries on as Drupal 11 does without the handler.
   - PHPUnit mocks become small recording or counting fakes in the test file. PHPUnit counts only the calls made after an expectation is set, so a fake is reset at that point; `expects($this->once())` and `never()` become checks in `t.Cleanup`. Mocks of services the Go API does not take (a cache or lock that a later package provides) are dropped, with an `adapt` note.
   - Fixture files are copied into the package's `testdata/`, because `drupal-latest/` is not in the repository or in CI.
5. **Review.** Every translated class needs a person's review before it counts. Record that in `drupal_tests.notes`.

**Gate:** `gopal-testgate sync` refuses DB rows triaged `skip`, or `replace` with their generated test name, that still set `go_test`. `gopal-testgate check ./...` runs in CI in place of `go test` for the main module. `gopal-testgate check -db ../project-memory.db -record` records classes that have turned green and rewrites `testkit/expect.yaml`. The first green class, the component boundary test, was recorded with it. Some data sets pass by coincidence against the zero-value skeletons (an expected `""`, `false` or `0`); the gate's per-class granularity keeps those from counting until the whole class passes.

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
