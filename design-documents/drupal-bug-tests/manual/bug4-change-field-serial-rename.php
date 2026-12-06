<?php

// Bug 4: pgsql Schema::changeField() fails when it renames a field and makes
// it serial in the same call.
// Run with: drush php:script bug4-change-field-serial-rename.php (pgsql site).

use Drupal\Core\Database\Database;

$schema = Database::getConnection()->schema();
$spec = ['fields' => ['id' => ['type' => 'int', 'not null' => TRUE]]];
$serial = ['type' => 'serial', 'not null' => TRUE];

// Control: making the field serial without renaming it works.
$schema->dropTable('bug_repro_4');
$schema->createTable('bug_repro_4', $spec);
$schema->changeField('bug_repro_4', 'id', 'id', $serial);
echo "Control (no rename): OK\n";

// The bug: the same change with a new name.
$schema->dropTable('bug_repro_4');
$schema->createTable('bug_repro_4', $spec);
try {
  $schema->changeField('bug_repro_4', 'id', 'new_id', $serial);
  echo "Bug case (rename): OK\n";
}
catch (\Throwable $e) {
  echo 'Bug case (rename): ' . get_class($e) . ': ' . str_replace("\n", ' ', $e->getMessage()) . "\n";
}
$schema->dropTable('bug_repro_4');
