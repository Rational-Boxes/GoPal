<?php

// Bug 2: Connection::lastInsertId() builds its error message with
//   "Could not determine last insert id" . $name === NULL ? '' : " for sequence $name"
// which PHP reads as ("…" . $name) === NULL ? … : …, so the start of the
// message is lost. This script evaluates the same expression.
// Run with: php bug2-last-insert-id-message.php (no Drupal needed).

foreach ([NULL, 'node_nid_seq'] as $name) {
  $as_written = "Could not determine last insert id" . $name === NULL ? '' : " for sequence $name";
  $intended = "Could not determine last insert id" . ($name === NULL ? '' : " for sequence $name");
  echo 'name ' . var_export($name, TRUE) . "\n";
  echo '  as written: ' . var_export($as_written, TRUE) . "\n";
  echo '  intended:   ' . var_export($intended, TRUE) . "\n";
}
