# Problems found in Drupal (and PHP) while porting

This log lists defects found in Drupal 11.4.14 and its PHP stack while porting Gopal and comparing it against the reference site (PHP 8.4.28, PostgreSQL 16.16). Each entry gives enough detail for an upstream bug report: where the problem is, a reproduction and what Gopal does instead. New findings are added as they turn up.

Failing tests for every entry are in `drupal-bug-tests/` (see its README).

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
- **Suggested fix:** remove `'text'` from the list, matching `createFieldSql()`.
- **Test:** `drupal-bug-tests/core/modules/pgsql/tests/src/Kernel/pgsql/ChangeFieldTextWithLengthTest.php` (kernel). The `changeField` case fails; the `createTable`/`addField` control passes.
- **Gopal:** the pgsql Schema port reproduces this for now (pinned in `core/db/dialect/pgsql/testdata/schema_php.json`).

---

## Worth checking (behaviour that may be intended)

- **`PluralTranslatableMarkup` translates again when the translation is `"0"`.** `render()` tests `if (!$this->translatedString)`, and the string `"0"` is falsy, so a plural translation of `"0"` is looked up again on every render. The output is the same; only the lookups are repeated. Gopal keeps the behaviour (`core/stringtranslation`).
- **`ModuleHandler::alter()` with exactly one implemented hook** skips the ordering rules and `hook_module_implements_alter()`. Probably an intended shortcut, but the result can differ from the multi-hook path. Pinned in `core/extension/testdata/module_handler_alter.json`.
- **`TransactionManagerBase` compares transaction ids loosely.** `commit()` loops `while (($i = array_key_last($this->stack())) != $id)`, and `rollback()` tests `$id != array_key_last(...)`. The ids are `bin2hex(random_bytes(12))`, and PHP 8 compares two numeric strings as numbers: two different ids of the form `0e` followed by 22 decimal digits are both 0 and compare equal (`var_dump("0e1111111111111111111111" != "0e2222222222222222222222")` gives `false` on 8.4.28). The chance is about 1.3·10⁻⁷ per id, and two such ids must meet, so this is theoretical; `!==` would remove it. Gopal compares ids exactly.
- **`prefixTables()` also rewrites `{` and `}` inside string literals.** A query like `SELECT '{"a": 1}'::jsonb` is corrupted to `'""a": 1"'`. Likewise, `quoteIdentifiers()` turns `ARRAY[1,2]` into `ARRAY"1,2"` unless `allow_square_brackets` is set. Drupal documents that values belong in arguments, so this is more a pitfall than a bug.
