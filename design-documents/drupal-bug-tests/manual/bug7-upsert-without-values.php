<?php

// Bug 7: an upsert that names its fields but gets no values runs
// "VALUES ()" instead of being silently ignored, as an insert is.
// Run with: drush php:script bug7-upsert-without-values.php (any driver).

use Drupal\Core\Database\Database;

$connection = Database::getConnection();
$schema = $connection->schema();
$schema->dropTable('bug_repro_7');
$schema->createTable('bug_repro_7', [
  'fields' => ['job' => ['type' => 'varchar', 'length' => 20, 'not null' => TRUE]],
  'primary key' => ['job'],
]);

// Control: the same with insert() is ignored and returns NULL.
$result = $connection->insert('bug_repro_7')->fields(['job'])->execute();
echo 'Control (insert): returned ' . var_export($result, TRUE) . "\n";

// The bug.
try {
  $result = $connection->upsert('bug_repro_7')->key('job')->fields(['job'])->execute();
  echo 'Bug case (upsert): returned ' . var_export($result, TRUE) . "\n";
}
catch (\Throwable $e) {
  echo 'Bug case (upsert): ' . get_class($e) . ': ' . strtok($e->getMessage(), "\n") . "\n";
}
$schema->dropTable('bug_repro_7');
