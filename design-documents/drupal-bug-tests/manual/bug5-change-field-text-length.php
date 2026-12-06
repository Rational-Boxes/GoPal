<?php

// Bug 5: pgsql Schema::changeField() emits "text(N)" for a text spec with a
// length, which PostgreSQL rejects; createTable() and addField() accept it.
// Run with: drush php:script bug5-change-field-text-length.php (pgsql site).

use Drupal\Core\Database\Database;

$schema = Database::getConnection()->schema();
$text_with_length = ['type' => 'text', 'length' => 100];

// Control: createTable() and addField() ignore the length on text.
$schema->dropTable('bug_repro_5');
$schema->createTable('bug_repro_5', ['fields' => ['t' => ['type' => 'varchar', 'length' => 50]]]);
$schema->addField('bug_repro_5', 't2', $text_with_length);
echo "Control (addField with the same spec): OK\n";

// The bug: changeField() with the same spec.
try {
  $schema->changeField('bug_repro_5', 't', 't', $text_with_length);
  echo "Bug case (changeField): OK\n";
}
catch (\Throwable $e) {
  echo 'Bug case (changeField): ' . get_class($e) . ': ' . str_replace("\n", ' ', $e->getMessage()) . "\n";
}
$schema->dropTable('bug_repro_5');
