<?php

// Bug 6: a pgsql multi-row insert with explicit serial values can leave the
// sequence below the values it inserted, so later inserts reuse their ids.
// Run with: drush php:script bug6-multi-row-serial.php (pgsql site).

use Drupal\Core\Database\Database;

$connection = Database::getConnection();
$schema = $connection->schema();
$spec = [
  'fields' => [
    'id' => ['type' => 'serial', 'not null' => TRUE],
    'name' => ['type' => 'varchar', 'length' => 20, 'not null' => TRUE],
  ],
  'primary key' => ['id'],
];

// Control: ids 100 and 50 inserted by two queries; the next id is 101.
$schema->dropTable('bug_repro_6');
$schema->createTable('bug_repro_6', $spec);
$connection->insert('bug_repro_6')->fields(['id' => 100, 'name' => 'A'])->execute();
$connection->insert('bug_repro_6')->fields(['id' => 50, 'name' => 'B'])->execute();
$id = $connection->insert('bug_repro_6')->fields(['name' => 'C'])->execute();
echo "Control (two queries): next id is $id\n";

// The bug: the same ids inserted by one query; the next id is 51.
$schema->dropTable('bug_repro_6');
$schema->createTable('bug_repro_6', $spec);
$connection->insert('bug_repro_6')->fields(['id', 'name'])->values([100, 'A'])->values([50, 'B'])->execute();
$id = $connection->insert('bug_repro_6')->fields(['name' => 'C'])->execute();
echo "Bug case (one query): next id is $id\n";

// With ids 10 and 9 the next insert collides at once.
$schema->dropTable('bug_repro_6');
$schema->createTable('bug_repro_6', $spec);
$connection->insert('bug_repro_6')->fields(['id', 'name'])->values([10, 'A'])->values([9, 'B'])->execute();
try {
  $connection->insert('bug_repro_6')->fields(['name' => 'C'])->execute();
  echo "Bug case (10, 9): OK\n";
}
catch (\Throwable $e) {
  echo 'Bug case (10, 9): ' . get_class($e) . ': ' . strtok($e->getMessage(), "\n") . "\n";
}
$schema->dropTable('bug_repro_6');
