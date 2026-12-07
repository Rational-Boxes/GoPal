# Problems found in Drupal (and PHP) while porting

This log lists defects found in Drupal 11.4.14 and its PHP stack while porting Gopal and comparing it against the reference site (PHP 8.4.28, PostgreSQL 16.16). Each entry gives enough detail for an upstream bug report: where the problem is, a reproduction and what Gopal does instead. New findings are added as they turn up.

Failing tests for every entry are in `drupal-bug-tests/` (see its README). Each entry also has numbered manual reproduction steps, with a standalone script in `drupal-bug-tests/manual/` and its output with and without the bug. Every script was run on the reference site; outputs "without the bug" are what Drupal's code intends, and where a script could show it (bugs 6 and 8), they come from a run with the bug avoided.

Status values: **confirmed** (reproduced on the reference site), **suspected** (seen in the source, not yet reproduced), **reported** (an upstream issue exists; add its link).

---

## 1. `ExceptionHandler` throws a `TypeError` on SQLSTATE `23P01` (exclusion constraint violations)

- **Status:** confirmed
- **Project:** Drupal core, Database API
- **Where:** `core/lib/Drupal/Core/Database/ExceptionHandler.php`, `handleExecutionException()`:

  ```php
  if (substr($exception->getCode(), -6, -3) == '23') {
    throw new IntegrityConstraintViolationException($message, $exception->getCode(), $exception);
  }
  ```

- **Problem:** `PDOException::getCode()` returns the SQLSTATE as a string. `Exception::__construct()` requires an `int` `$code`. A numeric SQLSTATE such as `"23505"` is coerced silently, but a SQLSTATE with letters is not. PostgreSQL's `23P01` (`exclusion_violation`) is one. So instead of an `IntegrityConstraintViolationException`, the caller gets:

  ```
  TypeError: Exception::__construct(): Argument #2 ($code) must be of type int, string given
  in core/lib/Drupal/Core/Database/ExceptionHandler.php on line 64
  ```

  As a result, code that catches `IntegrityConstraintViolationException`, or `DatabaseException`, misses an exclusion constraint violation entirely.
- **Reproduce** (pgsql, with `drush php:script`):

  ```php
  <?php
  use Drupal\Core\Database\Database;
  Database::getConnection()->query(
    "DO $$ BEGIN RAISE EXCEPTION 'x' USING ERRCODE = '23P01'; END $$",
    [],
    ['allow_delimiter_in_query' => TRUE]
  );
  ```

  A real exclusion constraint does the same, for example `CREATE TABLE t (r int4range, EXCLUDE USING gist (r WITH &&))` with two overlapping rows inserted (this needs the `btree_gist` extension, or a range type as here).
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug1-exclusion-violation.php`):
  1. Use a Drupal 11.4.14 site using PostgreSQL (the pgsql driver), with Drush.
  2. Copy the script into the site, for example to `/tmp/bug1-exclusion-violation.php`.
  3. Run `drush php:script /tmp/bug1-exclusion-violation.php` from the site's web root. The script creates and drops its own `bug_repro_*` tables.
  4. Without the bug, the output would be:

     ```
     Control (23505): Drupal\Core\Database\IntegrityConstraintViolationException
     Bug (23P01): Drupal\Core\Database\IntegrityConstraintViolationException: SQLSTATE[23P01]: Exclusion violation: …
     ```

     On Drupal 11.4.14 / PHP 8.4.28 / PostgreSQL 16.16 it is:

     ```
     Control (23505): Drupal\Core\Database\IntegrityConstraintViolationException
     Bug (23P01): TypeError: Exception::__construct(): Argument #2 ($code) must be of type int, string given
     ```
- **Suggested fix:** pass `(int) $exception->getCode()` or `0`, and keep the SQLSTATE elsewhere. Alternatively, give `IntegrityConstraintViolationException` a string SQLSTATE property.
- **Tests:** `drupal-bug-tests/core/tests/Drupal/Tests/Core/Database/ExceptionHandlerSqlStateTest.php` (unit) and `drupal-bug-tests/core/modules/pgsql/tests/src/Kernel/pgsql/ExclusionConstraintViolationTest.php` (kernel; a real `EXCLUDE USING gist` on `int4range`). Both fail with the TypeError.
- **Gopal:** raises `ErrIntegrityConstraintViolation` with the SQLSTATE in `DatabaseError.Code`.

## 2. `Connection::lastInsertId()` loses its error message (operator precedence)

- **Status:** confirmed. A unit test with a PDO mock whose `lastInsertId()` returns FALSE gets the messages `' for sequence '` and `' for sequence node_nid_seq'`.
- **Project:** Drupal core, Database API
- **Where:** `core/lib/Drupal/Core/Database/Connection.php`, line 852:

  ```php
  throw new DatabaseExceptionWrapper("Could not determine last insert id" . $name === NULL ? '' : " for sequence $name");
  ```

- **Problem:** `.` binds tighter than `===`, and `===` tighter than `?:`. The condition is therefore `("Could not determine last insert id" . $name) === NULL`, which is always FALSE. The message is just `" for sequence $name"`, and `" for sequence "` when `$name` is NULL.
- **Reproduce:**

  ```php
  $name = 'seq';
  var_dump("Could not determine last insert id" . $name === NULL ? '' : " for sequence $name");
  // string(17) " for sequence seq"
  ```

- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug2-last-insert-id-message.php`):
  1. Use PHP 8 on the command line (no Drupal site needed).
  2. Copy the script into the site, for example to `/tmp/bug2-last-insert-id-message.php`.
  3. Run `php /tmp/bug2-last-insert-id-message.php`. It touches no database.
  4. Without the bug, the output would be:

     ```
     name NULL
       as written: 'Could not determine last insert id'
       intended:   'Could not determine last insert id'
     name 'node_nid_seq'
       as written: 'Could not determine last insert id for sequence node_nid_seq'
       intended:   'Could not determine last insert id for sequence node_nid_seq'
     ```

     On Drupal 11.4.14 / PHP 8.4.28 / PostgreSQL 16.16 it is:

     ```
     name NULL
       as written: ' for sequence '
       intended:   'Could not determine last insert id'
     name 'node_nid_seq'
       as written: ' for sequence node_nid_seq'
       intended:   'Could not determine last insert id for sequence node_nid_seq'
     ```

  The script evaluates the expression from `lastInsertId()` ("as written") next to the parenthesised one. To see it in Drupal itself, the unit test below makes `lastInsertId()` fail through a PDO mock.
- **Suggested fix:** `"Could not determine last insert id" . ($name === NULL ? '' : " for sequence $name")`.
- **Test:** `drupal-bug-tests/core/tests/Drupal/Tests/Core/Database/ConnectionLastInsertIdTest.php` (unit).
- **Gopal:** not ported yet. The intended message will be used.

## 3. PHP: pdo_pgsql's SQL scanner does not end a `--` comment at `\r`

- **Status:** confirmed
- **Project:** PHP (php-src), `ext/pdo_pgsql` SQL parser (PHP 8.4). This affects Drupal because Drupal's pgsql driver enables `PDO::ATTR_EMULATE_PREPARES`.
- **Problem:** PDO's placeholder scanner treats a `--` comment as running to the next `\n` only. PostgreSQL ends a `--` comment at `\r` as well. A placeholder on a line that follows a `\r` is therefore skipped by PDO, while the server reads it as SQL. In the reproduction below, the server receives `SELECT 'p' AS a -- c\r, :x AS b`: the second `:x` is never bound, and the query fails with a syntax error.
- **Reproduce:**

  ```php
  Database::getConnection()->query("SELECT :x AS a -- c\r, :x AS b", [':x' => 'p']);
  // SQLSTATE[42601]: Syntax error: 7 ERROR:  syntax error at or near ":"  LINE 2: , :x AS b
  ```

- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug3-comment-cr.php`):
  1. Use a Drupal 11.4.14 site using PostgreSQL (the pgsql driver), with Drush.
  2. Copy the script into the site, for example to `/tmp/bug3-comment-cr.php`.
  3. Run `drush php:script /tmp/bug3-comment-cr.php` from the site's web root. The script creates and drops its own `bug_repro_*` tables.
  4. Without the bug, the output would be:

     ```
     LF (control): {"a":"p","b":"p"}
     CRLF (control): {"a":"p","b":"p"}
     CR (bug): {"a":"p","b":"p"}
     ```

     On Drupal 11.4.14 / PHP 8.4.28 / PostgreSQL 16.16 it is:

     ```
     LF (control): {"a":"p","b":"p"}
     CRLF (control): {"a":"p","b":"p"}
     CR (bug): PDOException: SQLSTATE[42601]: Syntax error: 7 ERROR:  syntax error at or near ":" LINE 2: , :x AS b           ^
     ```

  The script uses Drupal's PDO connection only because it has emulated prepares on; any `new PDO('pgsql:…')` with `PDO::ATTR_EMULATE_PREPARES => TRUE` shows the same.
- **Test:** `drupal-bug-tests/php-src/ext/pdo_pgsql/tests/emulated_prepares_comment_cr.phpt`. Its `\n` and `\r\n` cases pass; the `\r` case fails.
- **Gopal:** matches PHP, so results stay identical to Drupal (`core/db/dialect/pgsql/pdo.go`).

## 4. pgsql `Schema::changeField()` fails when renaming a field and making it serial

- **Status:** confirmed
- **Project:** Drupal core, pgsql driver
- **Where:** `core/modules/pgsql/src/Driver/Database/pgsql/Schema.php`, `changeField()`:

  ```php
  if (in_array($spec['pgsql_type'], ['serial', 'bigserial'])) {
    $seq = $this->connection->makeSequenceName($table, $field_new);
    $this->executeDdlStatement("CREATE SEQUENCE " . $seq . " OWNED BY {" . $table . "}.[" . $field_new . ']');
    ...
  }
  if ($field != $field_new) {
    $this->executeDdlStatement('ALTER TABLE {' . $table . '} RENAME [' . $field . '] TO [' . $field_new . ']');
  }
  ```

- **Problem:** the sequence is created `OWNED BY` the new column name before the column is renamed. Any `changeField($table, 'a', 'b', ['type' => 'serial', …])` with `a != b` therefore fails:

  ```
  SQLSTATE[42703]: Undefined column: 7 ERROR:  column "new_id" of relation "…change_serial_test" does not exist:
  CREATE SEQUENCE …change_serial_test_new_id_seq OWNED BY "…change_serial_test"."new_id"
  ```

  Outside a transaction, the earlier statements of the change have already run: the column has lost its default and its check constraints, and its type has been altered. The table is left half-changed.
- **Reproduce:** create a table with `'id' => ['type' => 'int', 'not null' => TRUE]`, then call `$schema->changeField('t', 'id', 'new_id', ['type' => 'serial', 'not null' => TRUE])`. The same call with `'id'` as the new name works.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug4-change-field-serial-rename.php`):
  1. Use a Drupal 11.4.14 site using PostgreSQL (the pgsql driver), with Drush.
  2. Copy the script into the site, for example to `/tmp/bug4-change-field-serial-rename.php`.
  3. Run `drush php:script /tmp/bug4-change-field-serial-rename.php` from the site's web root. The script creates and drops its own `bug_repro_*` tables.
  4. Without the bug, the output would be:

     ```
     Control (no rename): OK
     Bug case (rename): OK
     ```

     On Drupal 11.4.14 / PHP 8.4.28 / PostgreSQL 16.16 it is:

     ```
     Control (no rename): OK
     Bug case (rename): Drupal\Core\Database\DatabaseExceptionWrapper: SQLSTATE[42703]: Undefined column: 7 ERROR:  column "new_id" of relation "bug_repro_4" does not exist: CREATE SEQUENCE bug_repro_4_new_id_seq OWNED BY "bug_repro_4"."new_id"; Array ( )
     ```
- **Suggested fix:** use `OWNED BY {table}.[field]`. The later `RENAME` carries the ownership. Alternatively, move the serial block after the rename and use `[field_new]` throughout, including in `setval()` and `SET DEFAULT`.
- **Test:** `drupal-bug-tests/core/modules/pgsql/tests/src/Kernel/pgsql/ChangeFieldToSerialWithRenameTest.php` (kernel). The rename case fails; the no-rename control passes.
- **Gopal:** the pgsql Schema port reproduces this for now. It will follow the upstream fix, or the suggested fix if the project decides to diverge.

## 5. pgsql `Schema::changeField()` emits `text(N)` for a text spec with a length

- **Status:** confirmed
- **Project:** Drupal core, pgsql driver
- **Where:** `core/modules/pgsql/src/Driver/Database/pgsql/Schema.php`, `changeField()`:

  ```php
  if (in_array($spec['pgsql_type'], ['varchar', 'character', 'text']) && isset($spec['length'])) {
    $field_def .= '(' . $spec['length'] . ')';
  }
  ```

- **Problem:** PostgreSQL's `text` takes no length. `ALTER … TYPE text(100) USING "t"::text(100)` fails with `SQLSTATE[42601]: … type modifier is not allowed for type "text"`. `createFieldSql()` applies the length only to `varchar` and `character`, so `createTable()` and `addField()` accept the same spec. Only `changeField()` fails, for example when a `varchar` field with a length is converted to `text` without dropping `length` from the spec. MySQL ignores a length on `text`, so specs written against MySQL can include one.
- **Reproduce:** create a table with `'t' => ['type' => 'varchar', 'length' => 50]`, then call `$schema->changeField('t_table', 't', 't', ['type' => 'text', 'length' => 100])`.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug5-change-field-text-length.php`):
  1. Use a Drupal 11.4.14 site using PostgreSQL (the pgsql driver), with Drush.
  2. Copy the script into the site, for example to `/tmp/bug5-change-field-text-length.php`.
  3. Run `drush php:script /tmp/bug5-change-field-text-length.php` from the site's web root. The script creates and drops its own `bug_repro_*` tables.
  4. Without the bug, the output would be:

     ```
     Control (addField with the same spec): OK
     Bug case (changeField): OK
     ```

     On Drupal 11.4.14 / PHP 8.4.28 / PostgreSQL 16.16 it is:

     ```
     Control (addField with the same spec): OK
     Bug case (changeField): Drupal\Core\Database\DatabaseExceptionWrapper: SQLSTATE[42601]: Syntax error: 7 ERROR:  type modifier is not allowed for type "text" LINE 1: … ALTER TABLE "bug_repro_5" ALTER "t" TYPE text(100) USING "t"::text(100); Array ( )
     ```
- **Suggested fix:** remove `'text'` from the list, matching `createFieldSql()`.
- **Test:** `drupal-bug-tests/core/modules/pgsql/tests/src/Kernel/pgsql/ChangeFieldTextWithLengthTest.php` (kernel). The `changeField` case fails; the `createTable`/`addField` control passes.
- **Gopal:** the pgsql Schema port reproduces this for now (pinned in `core/db/dialect/pgsql/testdata/schema_php.json`).

## 6. pgsql `Insert` sets the sequence below an explicit serial value in a multi-row insert

- **Status:** confirmed
- **Project:** Drupal core, pgsql driver
- **Where:** `core/modules/pgsql/src/Driver/Database/pgsql/Insert.php`, `execute()` (`Upsert::execute()` has the same loop):

  ```php
  foreach ($this->insertValues as $insert_values) {
    ...
    $this->connection->query("SELECT setval('" . $table_information->sequences[$index] . "', GREATEST(MAX(" . $serial_field . "), :serial_value)) FROM {" . $this->table . "}", [':serial_value' => (int) $serial_value]);
  }
  ...
  $stmt->execute(NULL, $this->queryOptions);
  ```

- **Problem:** the comment says the sequence is set to "the bigger value of either the passed value or the max value of the column". `setval()` runs once per row, and every call runs before the statement inserts anything. So `MAX()` never includes the rows of this query, and each call overwrites the previous one. When a later row has a lower serial value than an earlier row, the sequence ends at the later value. `nextval()` then hands out ids that this insert has already used. The first insert to reach one fails with a duplicate key.
- **Reproduce:**

  ```php
  $connection->insert('test')->fields(['id', 'name'])
    ->values([10, 'A'])
    ->values([9, 'B'])
    ->execute();
  // nextval() gives 10:
  $connection->insert('test')->fields(['name' => 'C'])->execute();
  // IntegrityConstraintViolationException: … duplicate key … Key (id)=(10) already exists.
  ```

  The same values inserted by two single-row queries work, since each `setval()` then sees the earlier row in `MAX()`.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug6-multi-row-serial.php`):
  1. Use a Drupal 11.4.14 site using PostgreSQL (the pgsql driver), with Drush.
  2. Copy the script into the site, for example to `/tmp/bug6-multi-row-serial.php`.
  3. Run `drush php:script /tmp/bug6-multi-row-serial.php` from the site's web root. The script creates and drops its own `bug_repro_*` tables.
  4. Without the bug, the output would be:

     ```
     Control (two queries): next id is 101
     Bug case (one query): next id is 101
     Bug case (10, 9): OK
     ```

     (This is what the script prints with each multi-row insert's rows in ascending id order, which the current code already handles.) On Drupal 11.4.14 / PHP 8.4.28 / PostgreSQL 16.16 it is:

     ```
     Control (two queries): next id is 101
     Bug case (one query): next id is 51
     Bug case (10, 9): Drupal\Core\Database\IntegrityConstraintViolationException: SQLSTATE[23505]: Unique violation: 7 ERROR:  duplicate key value violates unique constraint "bug_repro_6____pkey"
     ```
- **Suggested fix:** compute the largest explicit value over all rows and call `setval()` once, or call it once after the statement with `GREATEST(MAX(field), :largest)`.
- **Test:** `drupal-bug-tests/core/modules/pgsql/tests/src/Kernel/pgsql/InsertMultipleSerialValuesTest.php` (kernel). The multi-row cases fail (`Failed asserting that 51 is greater than 100.`, and the duplicate key above); the separate-inserts control passes.
- **Gopal:** the pgsql Insert port reproduces this for now (pinned in `go-implentation/core/db/kernel/testdata/write_php.json`, scenario `serials`).

## 7. `Upsert` with fields but no values runs `VALUES ()`

- **Status:** confirmed
- **Project:** Drupal core, Database API
- **Where:** `core/lib/Drupal/Core/Database/Query/Upsert.php`, `preExecute()`:

  ```php
  // If no values have been added, silently ignore this query. This can happen
  // if values are added conditionally, so we don't want to throw an
  // exception.
  return isset($this->insertValues[0]) || $this->insertFields;
  ```

- **Problem:** the comment matches `Insert::preExecute()`, which returns FALSE when fields are named but no values were added. `Upsert` returns TRUE in exactly that case, because `$this->insertFields` is non-empty. The driver then builds `INSERT INTO … ("job") VALUES () ON CONFLICT …`, a syntax error on PostgreSQL. MySQL and SQLite also reject an empty `VALUES` list when columns are named. Values added conditionally, as the comment describes, thus fail when none get added.
- **Reproduce:** `$connection->upsert('test_people')->key('job')->fields(['job'])->execute();` fails with `SQLSTATE[42601]: Syntax error … syntax error at or near ")"`. The same `insert()` returns NULL.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug7-upsert-without-values.php`):
  1. Use a Drupal 11.4.14 site with Drush (any database driver; seen on PostgreSQL).
  2. Copy the script into the site, for example to `/tmp/bug7-upsert-without-values.php`.
  3. Run `drush php:script /tmp/bug7-upsert-without-values.php` from the site's web root. The script creates and drops its own `bug_repro_*` tables.
  4. Without the bug, the output would be:

     ```
     Control (insert): returned NULL
     Bug case (upsert): returned NULL
     ```

     On Drupal 11.4.14 / PHP 8.4.28 / PostgreSQL 16.16 it is:

     ```
     Control (insert): returned NULL
     Bug case (upsert): Drupal\Core\Database\DatabaseExceptionWrapper: SQLSTATE[42601]: Syntax error: 7 ERROR:  syntax error at or near ")"
     ```
- **Suggested fix:** use `Insert`'s test: return FALSE when `!isset($this->insertValues[0]) && count($this->insertFields) > 0`.
- **Test:** `drupal-bug-tests/core/tests/Drupal/KernelTests/Core/Database/UpsertFieldsWithoutValuesTest.php` (kernel, any driver). The upsert case fails; the insert control passes.
- **Gopal:** reproduced for now (pinned in `write_php.json`, scenario `upsert`).

## 8. pgsql write queries send FALSE as `''` (the `query()` boolean workaround is bypassed)

- **Status:** confirmed
- **Project:** Drupal core, pgsql driver
- **Where:** `core/modules/pgsql/src/Driver/Database/pgsql/Connection.php`, `query()`, casts booleans to integers:

  ```php
  // The PDO PostgreSQL driver has a bug which doesn't type cast booleans
  // correctly when parameters are bound using associative arrays.
  // @see http://bugs.php.net/bug.php?id=48383
  foreach ($args as &$value) {
    if (is_bool($value)) {
      $value = (int) $value;
    }
  }
  ```

  pgsql's `Insert`, `Update` and `Upsert` bind their values with `bindParam()` and call `$stmt->execute(NULL)`. The generic `Delete` and `Truncate` call `$stmt->execute($values)`. None of them goes through `query()`.
- **Problem:** in Insert, Update, Upsert, Merge and Delete, FALSE (as a value or as a condition value) reaches PostgreSQL as `''`. For an integer column the query fails: `SQLSTATE[22P02]: Invalid text representation: 7 ERROR:  invalid input syntax for type bigint: ""`. TRUE is sent as `'1'` and works. A select with the same condition succeeds, because Select runs through `query()`. So `->condition('status', FALSE)` works in a select and fails in an update or delete on the same table.
- **Reproduce:** `$connection->update('test')->fields(['age' => FALSE])->condition('name', 'John')->execute();`, or `$connection->delete('test')->condition('age', FALSE)->execute();`.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug8-write-query-false.php`):
  1. Use a Drupal 11.4.14 site using PostgreSQL (the pgsql driver), with Drush.
  2. Copy the script into the site, for example to `/tmp/bug8-write-query-false.php`.
  3. Run `drush php:script /tmp/bug8-write-query-false.php` from the site's web root. The script creates and drops its own `bug_repro_*` tables.
  4. Without the bug, the output would be:

     ```
     Control: select with condition FALSE: returned '0'
     Control: query() with FALSE argument: returned '0'
     Bug: insert with value FALSE: returned NULL
     Bug: update with value FALSE: returned 1
     Bug: update with condition FALSE: returned 2
     Bug: delete with condition FALSE: returned 0
     Bug: upsert with value FALSE: returned 1
     Bug: merge with value FALSE: returned 1
     ```

     (This is the script's output with each FALSE replaced by `0`, which is what `query()`'s cast would send.) On Drupal 11.4.14 / PHP 8.4.28 / PostgreSQL 16.16 it is:

     ```
     Control: select with condition FALSE: returned '0'
     Control: query() with FALSE argument: returned '0'
     Bug: insert with value FALSE: Drupal\Core\Database\DatabaseExceptionWrapper: SQLSTATE[22P02]: Invalid text representation: 7 ERROR:  invalid input syntax for type integer: ""
     Bug: update with value FALSE: (the same error)
     Bug: update with condition FALSE: (the same error)
     Bug: delete with condition FALSE: (the same error)
     Bug: upsert with value FALSE: (the same error)
     Bug: merge with value FALSE: (the same error)
     ```
- **Suggested fix:** apply the same cast to the values the write queries bind, for example in a shared helper used by `Insert`, `Update` and `Upsert`, and by `Delete` through `query()` or the same helper.
- **Test:** `drupal-bug-tests/core/modules/pgsql/tests/src/Kernel/pgsql/WriteQueryBooleanValuesTest.php` (kernel). The insert, update, update-condition, delete and upsert cases fail; the select control passes.
- **Gopal:** reproduced for now (pinned in `write_php.json`, scenarios `insert_values`, `update`, `upsert`, `merge`, `delete_truncate`).

## 9. Twig: an escape filter outside a print stops the next print from using `render_var()`

- **Status:** confirmed
- **Project:** Drupal core, Template (Twig integration)
- **Where:** `core/lib/Drupal/Core/Template/TwigNodeVisitor.php`, `leaveNode()`:

  ```php
  if ($node instanceof PrintNode) {
    if (!empty($this->skipRenderVarFunction)) {
      // No need to add the callback, we have escape active already.
      unset($this->skipRenderVarFunction);
      return $node;
    }
    // … wrap the print's expression in render_var() …
  }
  elseif ($node instanceof FilterExpression) {
    $name = $node->getAttribute('twig_callable')->getName();
    if (in_array($name, ['escape', 'e', 'drupal_escape'], TRUE)) {
      // Use our own escape filter that is MarkupInterface aware.
      $this->skipRenderVarFunction = TRUE;
    }
  }
  ```

- **Problem:** the flag is meant to exempt a print whose expression already ends in an escape filter (which renders render arrays itself). But any escape filter sets it, also one outside a print: in `{% set %}`, `{% if %}`, `{% for %}`, a macro argument, and so on. The flag then stays set until the next print the visitor sees. That print is not wrapped in `render_var()`, wherever it is: later in the same template, or in the next template the environment compiles, since the visitor object is shared. Auto-escaped prints are unaffected in output, because Drupal's escape filter also renders arrays. A print that is not auto-escaped breaks: `{{ x|raw }}`, a safe function such as `{{ url('<front>') }}` (which returns a render array), or another `is_safe` filter. A render array printed there comes out as `Array`, with an "Array to string conversion" warning. Which template is hit can depend on the order templates happen to be compiled in, and so on the cache state.
- **Reproduce:** `{% set label = name|e %}<a href="{{ url('<front>') }}">…</a>` renders `<a href="Array">`. Without the `set`, it renders the front page URL.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug9-twig-escape-filter-skip-flag.php`):
  1. Use a Drupal 11.4.14 site with Drush.
  2. Copy the script into the site, for example to `/tmp/bug9-twig-escape-filter-skip-flag.php`.
  3. Run `drush php:script /tmp/bug9-twig-escape-filter-skip-flag.php` from the site's web root. The script renders templates it defines itself, through the site's Twig service. It changes nothing on the site; its templates are compiled into Twig's cache as any template is.
  4. Without the bug, the output would be (the host depends on the site):

     ```
     control: <a href="http://default/">Home</a>
     bug_same_template: <a href="http://default/">Tom &amp; Jerry</a>
     bug_next_template: <a href="http://default/">Home</a>
     ```

     On Drupal 11.4.14 / PHP 8.4.28 it is:

     ```
     control: <a href="http://default/">Home</a>
     bug_same_template: <a href="Array">Tom &amp; Jerry</a>
     bug_next_template: <a href="Array">Home</a>
     ```

     with a `[warning] Array to string conversion` for each of the two bug lines. `bug_next_template` is the control's markup in a separate template, compiled right after a template whose only content is `{% set label = name|e %}`.
- **Suggested fix:** decide per print, not with a flag carried between nodes: in `leaveNode()` for a `PrintNode`, skip the wrapping only when the print's own expression is a `FilterExpression` named `escape`, `e` or `drupal_escape`, and drop the `elseif` branch.
- **Test:** `drupal-bug-tests/core/tests/Drupal/Tests/Core/Template/TwigNodeVisitorSkipFlagTest.php` (unit). It compiles templates with Drupal's extension and checks that `{{ arr|raw }}` calls `renderVar()`. The set, if, for and next-template cases fail with "The print of arr|raw is not wrapped in render_var()."; the two controls pass.
- **Gopal:** reproduced for now (`core/coretemplate`, `renderVarVisitor`; pinned in `core/coretemplate/testdata/twig_extension_php.json`, the two "skip flag leaks" scenarios).

---

## 10. `CssCollectionGrouper` puts a CSS asset of another type in the previous asset's group

- **Status:** confirmed
- **Project:** Drupal core, Asset API
- **Where:** `core/lib/Drupal/Core/Asset/CssCollectionGrouper.php`, `group()`:

  ```php
  switch ($item['type']) {
    case 'file':
      $group_keys = $item['preprocess'] ? [$item['type'], $item['group'], $item['media'] === 'print'] : FALSE;
      break;

    case 'external':
      $group_keys = FALSE;
      break;
  }
  if ($group_keys !== $current_group_keys) {
  ```

- **Problem:** `$group_keys` is set only for `file` and `external`. `LibraryDiscoveryParser` keeps whatever `type` a library declares (it defaults a missing type to `file` and treats only `external` specially), and `hook_css_alter()` can set any type. For any other type, such as a leftover Drupal 7 `type: inline`, the switch leaves `$group_keys` as it was:
  - after a preprocessed file, the asset gets that file's keys and joins its aggregate group;
  - as the first asset, `$group_keys` is undefined, with a "Undefined variable $group_keys" warning.
- **Reproduce:** group `[file core/a.css (preprocess), inline "body { color: red; }"]` with `CssCollectionGrouper::group()`. It returns 1 group; with an `external` asset in second place it returns 2.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug10-css-grouper-unknown-type.php`):
  1. Use a Drupal 11.4.14 site with Drush.
  2. Copy the script into the site, for example to `/tmp/bug10-css-grouper-unknown-type.php`.
  3. Run `drush php:script /tmp/bug10-css-grouper-unknown-type.php` from the site's web root. It only calls the grouper and changes nothing on the site.
  4. Without the bug, the output would be:

     ```
     control (file, external): 2 groups
     bug (file, inline): 2 groups
     ```

     On Drupal 11.4.14 / PHP 8.4.28 it is:

     ```
     control (file, external): 2 groups
     bug (file, inline): 1 groups
     ```

- **Suggested fix:** add `default: $group_keys = FALSE;` to the switch, so an asset of another type is a group of its own, as an external one is. Alternatively, reject unknown CSS types in `LibraryDiscoveryParser`.
- **Test:** `drupal-bug-tests/core/tests/Drupal/Tests/Core/Asset/CssCollectionGrouperUnknownTypeTest.php` (unit). `testUnknownTypeAfterFile` fails with "The inline asset was put in the file group. Failed asserting that actual size 1 matches expected size 2."; the external control passes.
- **Gopal:** reproduced for now (`core/asset/css_collection_grouper.go`).

---

## 11. `LibraryDependencyResolver` recurses without end on a dependency cycle

- **Status:** confirmed
- **Project:** Drupal core, Asset API
- **Where:** `core/lib/Drupal/Core/Asset/LibraryDependencyResolver.php`, `doGetDependencies()`:

  ```php
  foreach ($libraries_with_unresolved_dependencies as $library) {
    if (!isset($final_libraries[$library])) {
      [$extension, $name] = explode('/', $library, 2);
      $definition = $this->libraryDiscovery->getLibraryByName($extension, $name);
      if (!empty($definition['dependencies'])) {
        $final_libraries = $this->doGetDependencies($definition['dependencies'], $final_libraries);
      }
      $final_libraries[$library] = $library;
    }
  }
  ```

- **Problem:** a library is added to `$final_libraries` only after its dependencies are resolved, and nothing records the libraries being resolved. If two libraries depend on each other (directly or through others), the recursion never ends. PHP exhausts its memory: with the reference site's settings, a PHPUnit child process ran for 73 seconds before it died. Nothing names the libraries involved. A cycle is a configuration mistake (in a module's or theme's `*.libraries.yml`, or added by `hook_library_info_alter()` or `libraries-extend`), but it takes down every page that attaches one of the libraries, and finding the cause means bisecting library definitions.
- **Reproduce:** with `test/a` depending on `test/b` and `test/b` depending on `test/a`, `getLibrariesWithDependencies(['test/a'])` never returns.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug11-library-dependency-cycle.php`):
  1. Use a Drupal 11.4.14 site with Drush.
  2. Copy the script into the site, for example to `/tmp/bug11-library-dependency-cycle.php`.
  3. Run `drush php:script /tmp/bug11-library-dependency-cycle.php` from the site's web root. It defines its own libraries through a small `LibraryDiscoveryInterface` class and changes nothing on the site. It lowers `memory_limit` to 64M so that the bug case fails in under a second.
  4. Without the bug, the output would be:

     ```
     control (a -> b): test/b, test/a
     bug (a -> b -> a): test/b, test/a
     ```

     (or an exception naming the cycle, if Drupal chose to reject cycles). On Drupal 11.4.14 / PHP 8.4.28 it is:

     ```
     control (a -> b): test/b, test/a

     Fatal error: Allowed memory size of 67108864 bytes exhausted (tried to allocate 2097152 bytes) in …/core/lib/Drupal/Core/Asset/LibraryDependencyResolver.php on line 67
     ```

- **Suggested fix:** keep the set of libraries being resolved; when a dependency is already in it, either skip it (what Gopal does) or throw an exception that names the cycle, which is easier to debug.
- **Test:** `drupal-bug-tests/core/tests/Drupal/Tests/Core/Asset/LibraryDependencyCycleTest.php` (unit). `testCycle` runs in a separate process, which ends with "Test was run in child process and ended unexpectedly"; the chain control passes.
- **Gopal:** deviates on purpose: `core/asset/library_dependency_resolver.go` stops at a library already being resolved.

---

## 12. `UrlHelper::filterQueryParameters()` ignores exclusions under the top-level key `0`

- **Status:** confirmed
- **Project:** Drupal core, Utility component
- **Where:** `core/lib/Drupal/Component/Utility/UrlHelper.php`, `filterQueryParameters()`:

  ```php
  elseif (!$parent) {
    $exclude = array_flip($exclude);
  }
  …
  $string_key = ($parent ? $parent . '[' . $key . ']' : $key);
  …
  $params[$key] = static::filterQueryParameters($value, $exclude, $string_key);
  ```

- **Problem:** the recursion passes the parent key as `$parent`, and both checks test it for truthiness. Under the top-level key `0` the parent is the integer `0`, which is falsy. The nested call then flips `$exclude` a second time, so the excluded names become values, and builds the child keys without the `0[…]` prefix. Any exclusion under key `0` is silently ignored. Query strings with a numeric top-level key are unusual (`?0[a]=…`), so the impact is small, but the function's contract is broken for them.
- **Reproduce:** `UrlHelper::filterQueryParameters([0 => ['a' => 4, 'x' => 5]], ['0[a]'])` returns `[0 => ['a' => 4, 'x' => 5]]`. With key `1` and `['1[a]']`, `a` is removed.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug12-filter-query-key-zero.php`):
  1. Use any Drupal 11.4.14 code base; no site or database is needed.
  2. Copy the script into it, for example to `/tmp/bug12-filter-query-key-zero.php`, and point its `require` at the code base's `vendor/autoload.php`.
  3. Run `php /tmp/bug12-filter-query-key-zero.php`.
  4. Without the bug, the output would be:

     ```
     control (key 1, exclude 1[a]): {"1":{"x":5}}
     bug (key 0, exclude 0[a]): [{"x":5}]
     ```

     On Drupal 11.4.14 / PHP 8.4.28 it is:

     ```
     control (key 1, exclude 1[a]): {"1":{"x":5}}
     bug (key 0, exclude 0[a]): [{"a":4,"x":5}]
     ```

- **Suggested fix:** test the parent against the empty string, not for truthiness: `elseif ($parent === '')` and `$string_key = ($parent !== '' ? $parent . '[' . $key . ']' : $key);` (the recursion passes `(string) $string_key`).
- **Test:** `drupal-bug-tests/core/tests/Drupal/Tests/Component/Utility/UrlHelperFilterQueryKeyZeroTest.php` (unit). `testExcludeUnderKeyZero` fails (the result still has `'a' => 4`); the key-1 control passes.
- **Gopal:** reproduced for now (`component/utility/url_helper.go`, `FilterQueryParameters`).

---

## 13. `Database::getLog()` warns and returns NULL when called twice for one key

- **Status:** confirmed
- **Project:** Drupal core, Database API
- **Where:** `core/lib/Drupal/Core/Database/Database.php`, `getLog()`, and `core/lib/Drupal/Core/Database/Log.php`, `get()`:

  ```php
  final public static function getLog($logging_key, $key = 'default') {
    if (empty(self::$logs[$key])) {
      return [];
    }
    $queries = self::$logs[$key]->get($logging_key);
    self::$logs[$key]->end($logging_key);
    return $queries;
  }

  public function get($logging_key) {
    return $this->queryLog[$logging_key];
  }
  ```

- **Problem:** `getLog()` returns the log and ends it, which unsets the key in the `Log` object. A second `getLog()` for the same key finds the connection's `Log` object, so it calls `get()` on the removed key: an "Undefined array key" warning, and `NULL` where `getLog()` and `Log::get()` document an array. Callers that count or loop over the result get a `TypeError` or a second warning. Test code that reads a log twice, or reads a log that `end()` already closed, hits it; under PHPUnit with `failOnWarning` the warning fails the test.
- **Reproduce:** `Database::startLog('a'); …query…; Database::getLog('a'); Database::getLog('a');` gives `Warning: Undefined array key "a" in …/Log.php on line 82` and returns `NULL`.
- **Manual reproduction** (the script is `drupal-bug-tests/manual/bug13-get-log-twice.php`):
  1. Use a Drupal 11.4.14 site with Drush.
  2. Copy the script into the site, for example to `/tmp/bug13-get-log-twice.php`.
  3. Run `drush php:script /tmp/bug13-get-log-twice.php` from the site's web root. It runs one `SELECT 1` and changes nothing.
  4. Without the bug, the output would be:

     ```
     first getLog(): array with 1 entries
     second getLog(): array (
     )
     ```

     On Drupal 11.4.14 / PHP 8.4.28 it is:

     ```
     first getLog(): array with 1 entries
     second getLog(): NULL
      [warning] Undefined array key "bug13" Log.php:82
     ```

- **Suggested fix:** `return $this->queryLog[$logging_key] ?? [];` in `Log::get()`.
- **Test:** `drupal-bug-tests/core/tests/Drupal/KernelTests/Core/Database/GetLogTwiceTest.php` (kernel). `testGetLogTwice` fails with "Failed asserting that null is identical to Array &0 []." and the warning; the never-started control passes.
- **Gopal:** deviates: `db.Database.GetLog` returns an empty list.

---

## Worth checking (behaviour that may be intended)

- **A multi-row insert on pgsql returns the first row's id.** pgsql's `Insert::execute()` returns `$stmt->fetchField()` of `… RETURNING id`, which is the first row. The generic `Insert::execute()` runs one statement per row and returns the last `lastInsertId()`. MySQL's `LAST_INSERT_ID()` also gives the first row's id of a multi-row insert, so this may be intended. The return value is documented only as "the last insert ID". Gopal returns the first, as pgsql does.
- **`PluralTranslatableMarkup` translates again when the translation is `"0"`.** `render()` tests `if (!$this->translatedString)`, and the string `"0"` is falsy, so a plural translation of `"0"` is looked up again on every render. The output is the same; only the lookups are repeated. Gopal keeps the behaviour (`core/stringtranslation`).
- **`ModuleHandler::alter()` with exactly one implemented hook** skips the ordering rules and `hook_module_implements_alter()`. Probably an intended shortcut, but the result can differ from the multi-hook path. Pinned in `core/extension/testdata/module_handler_alter.json`.
- **`TransactionManagerBase` compares transaction ids loosely.** `commit()` loops `while (($i = array_key_last($this->stack())) != $id)`, and `rollback()` tests `$id != array_key_last(...)`. The ids are `bin2hex(random_bytes(12))`, and PHP 8 compares two numeric strings as numbers: two different ids of the form `0e` followed by 22 decimal digits are both 0 and compare equal (`var_dump("0e1111111111111111111111" != "0e2222222222222222222222")` gives `false` on 8.4.28). The chance is about 1.3·10⁻⁷ per id, and two such ids must meet, so this is theoretical; `!==` would remove it. Gopal compares ids exactly.
- **`prefixTables()` also rewrites `{` and `}` inside string literals.** A query like `SELECT '{"a": 1}'::jsonb` is corrupted to `'""a": 1"'`. Likewise, `quoteIdentifiers()` turns `ARRAY[1,2]` into `ARRAY"1,2"` unless `allow_square_brackets` is set. Drupal documents that values belong in arguments, so this is more a pitfall than a bug.
- **`LibraryDiscoveryParserTest::testLibraryWithDataTypes` does not test what it sets up.** It calls `setFileValidUri('public://test.css', TRUE)` and `setFileValidUri('example://test2.css', FALSE)`. These set values for `TestLibraryDiscoveryParser::fileValidUri()`, which `LibraryDiscoveryParser` no longer calls (it uses `StreamWrapperManager::isValidUri()`). That mock is set to return TRUE for every URI, so `example://test2.css`, meant as an invalid stream wrapper, is accepted as a stream wrapper URI, and the test asserts only four of the five assets, never the fifth. A test-only problem: the parser may be right, but a regression in the invalid-wrapper branch would pass. A fix: drop `fileValidUri()`/`setFileValidUri()`, make the `isValidUri` mock return per URI, and assert `css[4]`.
- **Two Drupal tests check less than they say.** `RendererPlaceholdersTest::testCacheableParentWithPostRequest` ends with `assertPlaceholderRenderCache(FALSE, [])`; with no placeholders, that loop asserts nothing, though the comment says the render cache item must not exist. `UrlGeneratorTest::testUrlGenerationWithDisabledPathProcessing` gives a path processor `shouldNotBeCalled()` and builds a local `$generator` with it, but generates with `$this->generator`, so the expectation is never exercised. Test-only problems; Gopal's translations keep them as written.
- **`FormCache::loadCachedFormState()` checks an include file relative to the working directory but loads it relative to the Drupal root.** For a `files` entry that is a path string, it tests `file_exists($file)` and then runs `require_once $this->root . '/' . $file`. The two agree only when the process's working directory is the Drupal root, which holds for web requests through `index.php` but not for Drush or other entry points run from elsewhere; then the file is skipped silently, or a file of the same name under the working directory decides. Path strings are a legacy form (`FormState::loadInclude()` records arrays), so this rarely matters. Gopal does not load PHP include files at all.
- **`FormBuilder::valueCallableIsSafe()` misses inherited value callbacks.** `$safeCoreValueCallables` lists `Drupal\Core\Render\Element\FormElementBase::valueCallback`, but `ElementInfoManager::buildInfo()` names the callback after the element's own class (`[Hidden::class, 'valueCallback']`), so elements that inherit the base method are treated as unsafe on an invalid form token. Possibly intended (unlisted means unsafe).
- **pgsql query events and logs show arguments as strings.** pgsql's `Connection::query()` loops `foreach ($args as &$value)`, leaving every argument a PHP reference; PDO's emulated prepare then converts them in place, so the arguments in `StatementExecutionStartEvent`/`EndEvent` and in the query log read `":age" => "20"` (and `"1"` for TRUE) rather than what the caller passed. Cosmetic, but surprising when debugging. Gopal reproduces it (`core/db/kernel/testdata/events_php.json`).
- **`CssOptimizer::processCss()` can drop CSS after an unquoted `@import`.** In the `@import` pattern, `([^'"\()]+)` is greedy and also matches `;`, newlines and braces, so `@import foo.css;\n.a{color:red;}\n.b{background:url(x)}` loses the `.a` rule. `@import` requires a string or `url()`, so the input is invalid CSS and the impact is low. Pinned as case 4 of `core/asset/testdata/css_optimizer_php_corpus.json`.
- **More Drupal tests that check less than they say.** `FormStateDecoratorBaseTest::testSetMethod` feeds `setMethod()` the booleans of `providerSingleBooleanArgument` instead of HTTP method strings. `ConfigFormBaseTraitTest::testConfigFactoryExceptionInvalidProperty` is identical to `testConfigFactoryException`, so the invalid-property case is never tested. Three `FormStateTest::providerTestGetRedirect` cases expect `NULL` where `getRedirect()` returns `FALSE`, and pass only because `assertEquals` compares loosely.
- **egulias/email-validator 4 (a Drupal dependency, not core).** Found while porting `EmailValidator`: it rejects a 63-character label after a dot (`a@b.<63×a>.com`) while accepting the same label first (`a@<63×a>.com`); it accepts a NUL byte in the local part, an unquoted backslash (`a\@example.com`), NBSP and other separators, and `a@1.2.3.4`; and `DomainPart.php` line 323 raises "Trying to access array offset on null" for IDN labels over 255 code points (`'a@'.str_repeat('a',300).'ü.com'`). To report upstream to egulias rather than Drupal; pinned in `component/utility/testdata/php_email_corpus.json`.
- **`AssetControllerBase::deliver()` can redirect an aggregate URL to itself.** On a hash mismatch it answers `301` to `str_replace($file_name, $expected_filename, $request->getRequestUri())` (`core/modules/system/src/Controller/AssetControllerBase.php`, the `RedirectResponse` near the end of `deliver()`). `$file_name` is the decoded route parameter, `getRequestUri()` is raw, so when the file name is percent-encoded in the URL nothing is replaced and the redirect points at the same URL, with `Cache-Control: public, max-age=3600`: a redirect loop that proxies may cache. Confirmed on the reference site: `curl -sI 'http://127.0.0.1:8088/sites/default/files/css/css_a%62c.css?delta=0&language=en&theme=claro&include=eJwlyUEOgCAMBMAPibxpxQ0hqW2z4EFf78G5TjMoarc4YGWux4b3rYVYT90J28XJVZBJCN74p4cu2Hj5ASOKGNg'` gives `301` with `Location:` the request URI unchanged (the correct name, which `css_abc.css` gets, is `css_Sf3ACp9p_iX9AM_7a9hqYkl8Qh3PEPi2JrszpVWfcH0.css` with the reference site's public test salt). Replacing only in the path (or building the URL from the route) would fix it. Gopal reproduces it (`modules/system/asset_controller.go`).

## Queued for review (found 2026-12-06, not yet written up with tests)

Reported by the porting agents. "Confirmed" means the behaviour was seen on the reference site; none has a failing PHP test or manual script yet. Each needs the usual write-up before it is reported.

- **Confirmed: `AccessGroupAnd::access()` ignores its first dependency** (`core/lib/Drupal/Core/Access/AccessGroupAnd.php`). It starts from `AccessResult::neutral()` and loops over `array_slice($this->dependencies, 1)`, so a group can never be allowed: `[allowed]`, `[allowed, allowed]` and `[forbidden, allowed]` all give neutral. Drupal's test only covers cases where neutral or forbidden is right. Gopal reproduces it (`core/access/group_and_php_test.go`).
- **Confirmed: a non-numeric ban ID is a 500 on PostgreSQL.** `ban.routing.yml` (`/admin/config/people/ban/delete/{ban_id}`) has no `\d+` requirement, and `BanIpManager::findById()` passes the string to an integer column: `GET /admin/config/people/ban/delete/abc` as admin gives `SQLSTATE[22P02] invalid input syntax for type integer` instead of a 404. Gopal reproduces it.
- **`LoggerChannel::log()` leaks its recursion depth when a logger throws** (from reading the code): `callDepth++` and `callDepth--` have no try/finally, so after five caught exceptions the channel drops every later message for the life of the process.
- **`ClaroHooks::preprocessLinks()` loop does nothing** (`core/themes/claro/src/Hook/ClaroHooks.php:392`): `foreach ($variables['links'] as $links_item)` is by value, so the `convertLinkToActionLink()` results are discarded.
- **`PoHeader::evaluatePlural()` can loop forever**: `$limit` is never decremented, so `(new PoHeader())->parsePluralForms("nplurals=2; plural=n?1;")` hangs.
- **`PoStreamReader::readLine()` uses an undefined `$log_vars`** at EOF inside an entry (a `.po` file ending in `msgid "dangling"`), so `FormattableMarkup` throws a `TypeError`.
- **`StaticDiscoveryDecorator::getDefinitions()` adds an array to NULL** (line 56) unless `setDefinition()` ran first: `(new StaticDiscoveryDecorator(new StaticDiscovery()))->getDefinitions()` throws "Unsupported operand types".
- **`SharedTempStore::delete()`'s exception message** does not quote the collection name, unlike `set()` and `PrivateTempStore::delete()` (cosmetic).
- **Test bug: `RouteMatchTestBase::testGetParameter()` / `testGetRawParameter()`** (lines 110 and 137) loop over `array_diff_key(...)` values instead of keys, so the filtered parameters are never asserted NULL.
- **php-src, not Drupal: `filter_var()` with `FILTER_FLAG_NO_RES_RANGE`** rewrites every IPv6 address with an embedded IPv4 part to `::ffff:a.b.c.d` (`ext/filter/logical_filters.c`, `fixup_ip`), so `1:2:3:4:5:6:1.2.3.4` is rejected with the flag and accepted without it; ban's form rejects such addresses.
- **Dynamic page cache serves the first 404's body class on every later 404.** The 4xx subrequest response is cached under `system.404`/`system.403` without a `url.path` cache context, but `ThemePreprocess::preprocessHtml()` takes `root_path` from the current path, so after one 404 every other URL's 404 carries `<body class="path-…">` of the first (after a cache rebuild, `/user/12345` showed `path-zzzq`). Seen on the reference site.
- **`CsrfExceptionSubscriber::on403()` redirects on any 403** of a `_csrf_token` route with `_csrf_confirm_form_route`, even when the token was valid and another check refused; for `user.logout` this is hidden only because `AccessDeniedSubscriber` (priority 75) answers first for anonymous users. From reading the code.
- **Confirmed: the password reset form reveals which accounts exist when mail fails.** `UserPasswordForm` shows the same status message for known and unknown accounts on purpose, but when sending fails `MailManager` adds "Unable to send email. Contact the site administrator if the problem persists." only for accounts that exist, so on a site with broken mail anyone can enumerate names and addresses. Seen on the reference site (no sendmail): "nobody-here" gets the status message only, "admin" also gets the error (`go-implentation/internal/site/testdata/user_password_unknown_next_php.html` vs `user_password_admin_next_php.html`). Possibly a security-team report rather than a public issue.
- **Confirmed: a non-numeric timestamp in a one-time login link is a 500.** `user.reset` and `user.reset.login` (`/user/reset/{uid}/{timestamp}/{hash}[/login]`) have no requirement on `{timestamp}`, and `UserController::determineErrorRedirect()` declares `int $timestamp`, so `GET /user/reset/1/abc/x` (or `…/12abc/x`) throws `TypeError` and answers `500` instead of the "no longer valid" redirect or a 404. A float string (`1.5`) is accepted with a deprecation. Gopal reproduces it (`internal/site/testdata/user_reset_flow_php.txt`).
- **First-login links do expire, though Drupal says they do not** (from reading the code). `determineErrorRedirect()` skips the expiry check when the account has never logged in ("No time out for first time login."), and `UserPasswordResetForm` then shows no expiry date, but it passes `password_reset_timeout` to `OneTimeAuthentication::verifyHmac()`, which rejects links older than the timeout anyway. After a day such a link gives "…has either been used or is no longer valid" rather than working. Relatedly, at exactly `password_reset_timeout` seconds the expiry check (`$current - $timestamp > $timeout`) passes while `verifyHmac()` (`< $timeout`) fails, so the user gets the "used" message instead of "expired". Gopal reproduces both.
- **`ContentEntityBase::onChange()` can leave a stale langcode cache** (from reading the code). `setDefaultLangcode()` (lines 787–792) always caches the langcode in `translatableEntityKeys['langcode']`, while `getEntityKey('langcode')` caches it in `entityKeys` when the langcode field is not translatable; `onChange()` (lines 834–839) clears with `if … elseif`, so after `getEntityKey('langcode')` then `set('langcode', 'de')` on an entity type whose langcode field is not translatable, `language()` keeps the old value. Core's langcode base fields are translatable, which hides it.
- **Menu system defects** (from reading the code while porting `core/menu`): `MenuTreeStorage::menuNameInUse()` always returns TRUE; `MenuLinkManager::menuNameInUse()` has no `return`; `MenuTreeStorage::getRootPathIds()` throws a `TypeError` for an unknown ID; `deleteLinksInMenu()` computes `$affected_menus` and never uses it; `MenuLinkManager::updateLink()` sets `$overrides['menu_name']` to no effect; `StaticMenuLinkOverrides::saveOverride()` encodes the ID twice before `loadOverride()` (harmless). Each needs checking on the reference site.
- **`fetchAllAssoc()` is inconsistent with the other fetch methods, and `fetchAllKeyed()` depends on the driver** (seen on the reference site, `scripts/reference-fixtures/fetch_duplicate_columns.php`). `fetchAllAssoc()` converts the name-merged row, so on `SELECT x, x, y` `fetchAllAssoc('x', FetchAs::List)` gives two values per row while `fetchAll(FetchAs::List)` gives three, and `fetchAllAssoc('x', FetchAs::Column)` after `setFetchMode(Column, 2)` throws `ValueError` although `fetchCol(2)` works. With a column index the row does not have, `fetchAllKeyed()` warns and returns `'' => NULL` entries on pgsql/mysql (`PdoResult`) but `[]` on sqlite (`PrefetchedResult`), which also derives column indexes from the merged row.
- **The admin menu tree can be served stale** (from reading the code). `SystemManager` loads the admin tree with a NULL menu name, so it is cached under `tree-data::…` with the tag `config:system.menu.`; `MenuTreeStorage::save()`/`delete()` only invalidate `config:system.menu.<name>`, so that tree is not invalidated until a full rebuild.
- **The first cache tag invalidation is lost when `cachetags` does not exist.** `DatabaseCacheTagsChecksum::doInvalidateTags()` creates the table after the merge fails but does not retry, so that invalidation's increments are lost (`DatabaseBackend::setMultiple()` does retry). Gopal's site test hit it on first start.
- **Config storage quirks:** `DatabaseStorage::listAll()`/`deleteAll()` use an unescaped `prefix%` LIKE, so `_` and `%` in a prefix are wildcards; on PostgreSQL `listAll()` is case-insensitive while `FileStorage`'s is case-sensitive (acknowledged @todo, node/2666954); `ConfigEntityStorage::importDelete()` calls `setSyncing()` on NULL when the entity does not exist; `ConfigStorageTestBase::testInvalidStorage()` has a `$this->fail()` inside `catch (\Exception)` that can never fail.
- **Confirmed: `module_config_sort()` sorts negative weights by absolute value.** It sorts on a sign flag plus the zero-padded absolute weight, so -5 comes before -10. Checked with PHP in the reference container; Gopal reproduces it.
- **`Cron::processQueues()` truncates the wait for a suspended queue to whole seconds** (from reading the code while porting `core/cron`). It sleeps `$this->usleep((int) round($process_from - $this->time->getCurrentMicroTime(), 3) * 1000000)`: the `(int)` cast applies to the rounded seconds before the multiplication, so a remaining delay of 0.5 s sleeps 0 µs and 2.75 s sleeps 2 s; the intended expression is `(int) (round(…, 3) * 1000000)`. The effect is a busy re-check of a suspended queue rather than a wrong result. `CronSuspendQueueDelayTest` only uses whole-second delays, so it does not notice. Gopal reproduces it (`core/cron/cron.go`, `processQueues`).
- **Deleting a field storage or field does not invalidate the list cache tags** (from reading the code while porting `modules/field`). `FieldStorageConfig::postDelete()` (`core/modules/field/src/Entity/FieldStorageConfig.php:466`) and `FieldConfigBase::postDelete()` (`core/lib/Drupal/Core/Field/FieldConfigBase.php:295`) do not call `parent::postDelete()`, so `EntityBase::invalidateTagsOnDelete()` never runs and `config:field_storage_config_list` / `config:field_config_list` stay valid after `FieldStorageConfig::load('entity_test.x')->delete()`. Only the config object's own tag is invalidated, by `Config::delete()`. Gopal reproduces it.
- **Test bugs in `FieldAttachStorageTest`** (core/modules/field/tests/src/Kernel). `testEntityDeleteBundle()` creates its fields on `entity_test_rev` but asserts `FieldConfig::load('entity_test.<bundle>.<field>')` is NULL, IDs that never existed, so the assertions pass even without `deleteBundle()`. `testFieldAttachDelete()` checks the revisions `[0, 1, 2]` rather than `$vids` (1, 2, 3), so the last revision's deletion is never checked. Gopal keeps both as written.
- **`UniqueFieldConstraintTestHooks::queryEntityTestAccessAlter()` names the wrong table** (`core/modules/system/tests/modules/unique_field_constraint_test/src/Hook/UniqueFieldConstraintTestHooks.php`). It adds a condition on `entity_test.id`, but entity queries alias the base table `base_table`, so the query fails (SQLSTATE 42P01) whenever the hook fires. It is hidden because `UniqueFieldValueValidator` uses `accessCheck(FALSE)`; with `accessCheck(TRUE)`, `UniqueFieldConstraintTest::testViolationDespiteNoAccess` errors.
- **Confirmed: on PostgreSQL, users are found by email address only in the stored case, but `UserMailUnique` ignores case** (found while porting the user entity, 2026-12-07). The email field's `value` property has no `case_sensitive` setting, so `Sql\Condition::translateCondition()` keeps `=` and `loadByProperties(['mail' => 'ADMIN@example.com'])` finds nothing on PostgreSQL (checked with `drush php:eval` on the reference site: `[]` for the upper-cased address of uid 1), while MySQL's case-insensitive collation finds the account. `UserPasswordForm` therefore sends no reset mail for the address in another case on PostgreSQL. `UniqueFieldValueValidator` (the parent of `UserMailUnique`, `caseSensitive` FALSE) compares with `LIKE`, so the same address in another case is refused as taken. Gopal follows the reference site (`internal/site/password_form_test.go`).
- **Rehashing a password on login logs the user out everywhere else** (from reading the code). `UserAuth::authenticateAccount()` calls `$account->setPassword($password)->save()` when `needsRehash()`; the new hash differs from the stored one, so `User::postSave()` treats it as a password change and calls `UserSessionRepositoryInterface::deleteAll()` for the account (and clears its flood entries). After a hash cost change every user loses their other sessions at their next login. Probably acceptable, but surprising. Gopal reproduces it (`modules/user/user_entity.go`, PostSave).
- **Test bug: `UserEntityTest::testGetLastAccessedTime()`** (core/modules/user/tests/src/Kernel/UserEntityTest.php) loads `User::load($id)` with `$id = $user->save()`, which is `SAVED_NEW` (1), not the user ID; it passes only because the first user created gets uid 1. Gopal keeps it as written.
