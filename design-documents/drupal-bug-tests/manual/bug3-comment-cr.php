<?php

// Bug 3 (PHP, pdo_pgsql): with emulated prepares, PDO's SQL scanner ends a
// "--" comment only at "\n", while PostgreSQL also ends it at "\r". A
// placeholder after "-- …\r" is not bound.
// Run with: drush php:script bug3-comment-cr.php (pgsql site; Drupal's
// connection uses emulated prepares).

use Drupal\Core\Database\Database;

$pdo = Database::getConnection()->getClientConnection();
foreach (["\n" => 'LF (control)', "\r\n" => 'CRLF (control)', "\r" => 'CR (bug)'] as $newline => $label) {
  $statement = $pdo->prepare("SELECT :x AS a -- comment{$newline}, :x AS b");
  try {
    $statement->execute([':x' => 'p']);
    echo $label . ': ' . json_encode($statement->fetch(\PDO::FETCH_ASSOC)) . "\n";
  }
  catch (\Throwable $e) {
    echo $label . ': ' . get_class($e) . ': ' . str_replace("\n", ' ', $e->getMessage()) . "\n";
  }
}
