--TEST--
PDO PgSQL: emulated prepares end a -- comment at \r as PostgreSQL does
--EXTENSIONS--
pdo_pgsql
--SKIPIF--
<?php
require __DIR__ . '/config.inc';
require dirname(__DIR__, 2) . '/pdo/tests/pdo_test.inc';
PDOTest::skip();
?>
--FILE--
<?php
require __DIR__ . '/config.inc';
require dirname(__DIR__, 2) . '/pdo/tests/pdo_test.inc';
$db = PDOTest::test_factory(__DIR__ . '/common.phpt');
$db->setAttribute(PDO::ATTR_ERRMODE, PDO::ERRMODE_EXCEPTION);
$db->setAttribute(PDO::ATTR_EMULATE_PREPARES, true);

// PostgreSQL ends a "--" comment at "\n" or "\r"; the placeholder after the
// "\r" is SQL and must be bound.
foreach (["\n", "\r", "\r\n"] as $eol) {
    $stmt = $db->prepare("SELECT :x AS a -- comment{$eol}, :x AS b");
    $stmt->execute([':x' => 'p']);
    var_dump($stmt->fetch(PDO::FETCH_ASSOC));
}
?>
--EXPECT--
array(2) {
  ["a"]=>
  string(1) "p"
  ["b"]=>
  string(1) "p"
}
array(2) {
  ["a"]=>
  string(1) "p"
  ["b"]=>
  string(1) "p"
}
array(2) {
  ["a"]=>
  string(1) "p"
  ["b"]=>
  string(1) "p"
}
