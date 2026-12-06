<?php

// Bug 8: pgsql write queries send FALSE as '' (query()'s boolean-to-integer
// cast does not apply to them), so FALSE fails for an integer column.
// Run with: drush php:script bug8-write-query-false.php (pgsql site).

use Drupal\Core\Database\Database;

$connection = Database::getConnection();
$schema = $connection->schema();
$schema->dropTable('bug_repro_8');
$schema->createTable('bug_repro_8', [
  'fields' => [
    'name' => ['type' => 'varchar', 'length' => 20, 'not null' => TRUE],
    'flag' => ['type' => 'int', 'not null' => TRUE, 'default' => 0],
  ],
  'primary key' => ['name'],
]);
$connection->insert('bug_repro_8')->fields(['name' => 'a', 'flag' => 1])->execute();

$cases = [
  'Control: select with condition FALSE' => fn() => $connection->select('bug_repro_8')->condition('flag', FALSE)->countQuery()->execute()->fetchField(),
  'Control: query() with FALSE argument' => fn() => $connection->query('SELECT COUNT(*) FROM {bug_repro_8} WHERE [flag] = :f', [':f' => FALSE])->fetchField(),
  'Bug: insert with value FALSE' => fn() => $connection->insert('bug_repro_8')->fields(['name' => 'b', 'flag' => FALSE])->execute(),
  'Bug: update with value FALSE' => fn() => $connection->update('bug_repro_8')->fields(['flag' => FALSE])->condition('name', 'a')->execute(),
  'Bug: update with condition FALSE' => fn() => $connection->update('bug_repro_8')->fields(['flag' => 2])->condition('flag', FALSE)->execute(),
  'Bug: delete with condition FALSE' => fn() => $connection->delete('bug_repro_8')->condition('flag', FALSE)->execute(),
  'Bug: upsert with value FALSE' => fn() => $connection->upsert('bug_repro_8')->key('name')->fields(['name', 'flag'])->values(['a', FALSE])->execute(),
  'Bug: merge with value FALSE' => fn() => $connection->merge('bug_repro_8')->key('name', 'c')->fields(['flag' => FALSE])->execute(),
];
foreach ($cases as $label => $case) {
  try {
    echo $label . ': returned ' . var_export($case(), TRUE) . "\n";
  }
  catch (\Throwable $e) {
    echo $label . ': ' . get_class($e) . ': ' . strtok($e->getMessage(), "\n") . "\n";
  }
}
$schema->dropTable('bug_repro_8');
