<?php

/**
 * @file
 * Records how Drupal's pgsql statements (PDO) fetch result columns that share a name.
 *
 * Run with drush php:script; prints JSON. Each case runs its query afresh and calls one
 * fetch method. Values: a PHP array is {"array": [[key, value], ...]}, an object
 * {"object": class, "props": [[name, value], ...]}, an exception {"error": class,
 * "message": message}; scalars as they are.
 */

use Drupal\Core\Database\Statement\FetchAs;

$queries = [
  'encode' => "SELECT encode('a', 'escape'), encode('b', 'escape')",
  'x x y' => 'SELECT g AS x, g * 10 AS x, g * 100 AS y FROM generate_series(1, 2) g',
  'x y x' => 'SELECT g AS x, g * 10 AS y, g * 100 AS x FROM generate_series(1, 2) g',
];

$methods = [
  'fetch' => fn($s) => $s->fetch(),
  'fetch Associative' => fn($s) => $s->fetch(FetchAs::Associative),
  'fetch List' => fn($s) => $s->fetch(FetchAs::List),
  'fetch Object' => fn($s) => $s->fetch(FetchAs::Object),
  'fetch PDO::FETCH_NUM' => fn($s) => @$s->fetch(\PDO::FETCH_NUM),
  'setFetchMode Column 1, fetch' => function ($s) {
    $s->setFetchMode(FetchAs::Column, 1);
    return $s->fetch();
  },
  'setFetchMode Column 2, fetch' => function ($s) {
    $s->setFetchMode(FetchAs::Column, 2);
    return $s->fetch();
  },
  'fetchObject' => fn($s) => $s->fetchObject(),
  'fetchObject stdClass' => fn($s) => $s->fetchObject(\stdClass::class),
  'fetchAssoc' => fn($s) => $s->fetchAssoc(),
  'fetchField 0' => fn($s) => $s->fetchField(0),
  'fetchField 1' => fn($s) => $s->fetchField(1),
  'fetchField 2' => fn($s) => $s->fetchField(2),
  'fetchField 3' => fn($s) => $s->fetchField(3),
  'fetchCol 0' => fn($s) => $s->fetchCol(0),
  'fetchCol 1' => fn($s) => $s->fetchCol(1),
  'fetchCol 2' => fn($s) => $s->fetchCol(2),
  'fetchCol 3' => fn($s) => $s->fetchCol(3),
  'fetchAll' => fn($s) => $s->fetchAll(),
  'fetchAll Associative' => fn($s) => $s->fetchAll(FetchAs::Associative),
  'fetchAll List' => fn($s) => $s->fetchAll(FetchAs::List),
  'fetchAll Column 2' => fn($s) => $s->fetchAll(FetchAs::Column, 2),
  'fetchAll PDO::FETCH_NUM' => fn($s) => @$s->fetchAll(\PDO::FETCH_NUM),
  'fetchAllAssoc x' => fn($s) => $s->fetchAllAssoc('x'),
  'fetchAllAssoc x Associative' => fn($s) => $s->fetchAllAssoc('x', FetchAs::Associative),
  'fetchAllAssoc x List' => fn($s) => $s->fetchAllAssoc('x', FetchAs::List),
  'setFetchMode Column 1, fetchAllAssoc x Column' => function ($s) {
    $s->setFetchMode(FetchAs::Column, 1);
    return $s->fetchAllAssoc('x', FetchAs::Column);
  },
  'setFetchMode Column 2, fetchAllAssoc x Column' => function ($s) {
    $s->setFetchMode(FetchAs::Column, 2);
    return $s->fetchAllAssoc('x', FetchAs::Column);
  },
  'fetchAllAssoc encode' => fn($s) => $s->fetchAllAssoc('encode', FetchAs::Associative),
  'fetchAllKeyed 0 1' => fn($s) => $s->fetchAllKeyed(0, 1),
  'fetchAllKeyed 1 0' => fn($s) => $s->fetchAllKeyed(1, 0),
  'fetchAllKeyed 0 2' => fn($s) => $s->fetchAllKeyed(0, 2),
  'fetchAllKeyed 2 0' => fn($s) => $s->fetchAllKeyed(2, 0),
  'foreach' => function ($s) {
    $rows = [];
    foreach ($s as $k => $row) {
      $rows[$k] = $row;
    }
    return $rows;
  },
];

function fetch_dup_export($v) {
  if (is_array($v)) {
    $pairs = [];
    foreach ($v as $k => $x) {
      $pairs[] = [$k, fetch_dup_export($x)];
    }
    return ['array' => $pairs];
  }
  if (is_object($v)) {
    $pairs = [];
    foreach (get_object_vars($v) as $k => $x) {
      $pairs[] = [$k, fetch_dup_export($x)];
    }
    return ['object' => get_class($v), 'props' => $pairs];
  }
  return $v;
}

$out = [];
foreach ($queries as $qname => $query) {
  foreach ($methods as $mname => $method) {
    if ($qname === 'encode' && str_contains($mname, 'x')) {
      continue;
    }
    if ($qname !== 'encode' && str_contains($mname, 'encode')) {
      continue;
    }
    try {
      $result = fetch_dup_export($method(\Drupal::database()->query($query)));
    }
    catch (\Throwable $e) {
      $result = ['error' => get_class($e), 'message' => $e->getMessage()];
    }
    $out[] = ['query' => $query, 'method' => $mname, 'result' => $result];
  }
}
print json_encode($out, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE) . "\n";
