# Failing tests for the bugs in `../drupal-bug-log.md`

Each file sits at the path it would have in a patch against its project:

- `core/…` for Drupal 11.x
- `php-src/…` for PHP

Every test fails on Drupal 11.4.14 / PHP 8.4.28. A fixed version should make it pass. Each test also includes a case that already passes, to show that the failure is specific to the bug.

| Bug | Test | Fails with |
| --- | --- | --- |
| 1. SQLSTATE `23P01` → TypeError | `core/tests/Drupal/Tests/Core/Database/ExceptionHandlerSqlStateTest.php` (unit) | `TypeError: Exception::__construct(): Argument #2 ($code) must be of type int, string given` (the `23P01` case only) |
| 1. (same, real constraint) | `core/modules/pgsql/tests/src/Kernel/pgsql/ExclusionConstraintViolationTest.php` (kernel, pgsql) | the same TypeError instead of `IntegrityConstraintViolationException` |
| 2. `lastInsertId()` message | `core/tests/Drupal/Tests/Core/Database/ConnectionLastInsertIdTest.php` (unit) | message `' for sequence '` / `' for sequence node_nid_seq'` |
| 3. PDO pgsql `--` comment and `\r` | `php-src/ext/pdo_pgsql/tests/emulated_prepares_comment_cr.phpt` | `SQLSTATE[42601]: Syntax error … LINE 2: , :x AS b` (the `"\r"` case only) |
| 4. `changeField()` to serial with a rename | `core/modules/pgsql/tests/src/Kernel/pgsql/ChangeFieldToSerialWithRenameTest.php` (kernel, pgsql) | `SQLSTATE[42703] … column "new_id" … does not exist: CREATE SEQUENCE … OWNED BY …"new_id"`; the no-rename case passes |
| 5. `changeField()` to text with a length | `core/modules/pgsql/tests/src/Kernel/pgsql/ChangeFieldTextWithLengthTest.php` (kernel, pgsql) | `SQLSTATE[42601] … type modifier is not allowed for type "text"`; the createTable/addField control passes |
| 6. Multi-row insert with explicit serial values | `core/modules/pgsql/tests/src/Kernel/pgsql/InsertMultipleSerialValuesTest.php` (kernel, pgsql) | `Failed asserting that 51 is greater than 100.` and `duplicate key … Key (id)=(10) already exists.`; the separate-inserts control passes |
| 7. Upsert with fields but no values | `core/tests/Drupal/KernelTests/Core/Database/UpsertFieldsWithoutValuesTest.php` (kernel) | `SQLSTATE[42601] … syntax error at or near ")"` (`VALUES ()`); the insert control passes |
| 8. FALSE in pgsql write queries | `core/modules/pgsql/tests/src/Kernel/pgsql/WriteQueryBooleanValuesTest.php` (kernel, pgsql) | `SQLSTATE[22P02] … invalid input syntax for type bigint: ""` in the insert, update, update-condition, delete and upsert cases; the select control passes |
| 9. Twig escape filter skip flag | `core/tests/Drupal/Tests/Core/Template/TwigNodeVisitorSkipFlagTest.php` (unit) | `The print of arr\|raw is not wrapped in render_var().` in the set, if, for and next-template cases; the two controls pass |
| 10. CSS asset of another type joins the previous group | `core/tests/Drupal/Tests/Core/Asset/CssCollectionGrouperUnknownTypeTest.php` (unit) | `The inline asset was put in the file group. Failed asserting that actual size 1 matches expected size 2.`; the external control passes |
| 11. Library dependency cycle | `core/tests/Drupal/Tests/Core/Asset/LibraryDependencyCycleTest.php` (unit) | `Test was run in child process and ended unexpectedly` (memory exhausted after about 73 s); the chain control passes |
| 12. `filterQueryParameters()` under key 0 | `core/tests/Drupal/Tests/Component/Utility/UrlHelperFilterQueryKeyZeroTest.php` (unit) | `testExcludeUnderKeyZero`: the result still holds `'a' => 4`; the key-1 control passes |
| 13. `getLog()` twice | `core/tests/Drupal/KernelTests/Core/Database/GetLogTwiceTest.php` (kernel) | `Failed asserting that null is identical to Array &0 [].` and `Undefined array key` at `Log.php:82`; the never-started control passes |

Each bug also has a standalone script for checking it by hand, in `manual/` (see `manual/README.md`); the steps and the expected and actual output are in the log entry.

## Running them on the reference site

The `drupal` container sets `SIMPLETEST_DB=pgsql://drupal:drupal@db:5432/drupal_test`, so kernel tests use a separate database. Copy a test into the Drupal tree, run it, then delete it:

```sh
cd reference-env
docker compose cp ../design-documents/drupal-bug-tests/core/tests/Drupal/Tests/Core/Database/ConnectionLastInsertIdTest.php \
  drupal:/opt/drupal/web/core/tests/Drupal/Tests/Core/Database/
docker compose exec -T drupal sh -c 'cd /opt/drupal && vendor/bin/phpunit -c web/core \
  web/core/tests/Drupal/Tests/Core/Database/ConnectionLastInsertIdTest.php'
docker compose exec -T drupal rm -v /opt/drupal/web/core/tests/Drupal/Tests/Core/Database/ConnectionLastInsertIdTest.php
```

The `.phpt` runs under php-src's `run-tests.php`, with `PDO_PGSQL_TEST_DSN` set, in a php-src checkout. It was checked here by running its `--FILE--` body against `drupal_test`, with a plain `new PDO('pgsql:host=db;dbname=drupal_test', …)`.

Verified 2026-12-06: every test above failed as listed, and every control case passed (bug 9's test was added and checked the same day; bugs 10 to 13 later the same day).
