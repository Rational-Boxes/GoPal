<?php

// Bug 1: an exclusion constraint violation (SQLSTATE 23P01) makes
// ExceptionHandler throw a TypeError instead of
// IntegrityConstraintViolationException.
// Run with: drush php:script bug1-exclusion-violation.php (pgsql site).

use Drupal\Core\Database\Database;

$connection = Database::getConnection();
$connection->query('DROP TABLE IF EXISTS {bug_repro_1}');
$connection->query('CREATE TABLE {bug_repro_1} (r int4range, EXCLUDE USING gist (r WITH &&))');

// Control: a unique violation (SQLSTATE 23505, all digits) is reported as
// IntegrityConstraintViolationException.
$connection->query('CREATE TABLE {bug_repro_1_control} (id int PRIMARY KEY)');
$connection->query('INSERT INTO {bug_repro_1_control} (id) VALUES (1)');
try {
  $connection->query('INSERT INTO {bug_repro_1_control} (id) VALUES (1)');
}
catch (\Throwable $e) {
  echo 'Control (23505): ' . get_class($e) . "\n";
}

// The bug: two overlapping ranges violate the exclusion constraint.
$connection->query('INSERT INTO {bug_repro_1} (r) VALUES (:r)', [':r' => '[1,10)']);
try {
  $connection->query('INSERT INTO {bug_repro_1} (r) VALUES (:r)', [':r' => '[5,15)']);
}
catch (\Throwable $e) {
  echo 'Bug (23P01): ' . get_class($e) . ': ' . $e->getMessage() . "\n";
}

$connection->query('DROP TABLE {bug_repro_1}');
$connection->query('DROP TABLE {bug_repro_1_control}');
