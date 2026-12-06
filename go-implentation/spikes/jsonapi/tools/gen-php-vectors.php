<?php
// Generates test vectors for phpjson: each input encoded by Drupal's own Json::encode().
// Run inside the reference container: drush php:script gen-php-vectors.php > vectors.json
use Drupal\Component\Serialization\Json;

$strings = [
  '', 'plain', 'a/b', '<p>tag</p>', "it's", '"quoted"', 'a & b', "tab\tnl\ncr\rbs\\",
  "\x00\x01\x1f\x7f", 'é ü ß', '日本語', "emoji 🚀 here", "\u{2028}\u{2029}", '€', "\u{FEFF}bom",
  '{"json":true}', 'mixed <a href="/x?y=1&z=2">l</a>',
];
$values = [0, 1, -1, 1796522133, 2147483648, PHP_INT_MAX, 1.5, 0.1, 1.0, -0.0, 1e20, 1.0e-7, 123456789.125,
  1e14, 1e15, 1e16, 1e17, 1.5e17, 123456789012345678.0, 0.001, 0.0001, 0.00001, 1.5e-5, 0.3333333333333333, 2.5e-300, 1.7976931348623157e308, 100.0, 1234.5, true, false, null,
  [], [1, 2], ['a' => 1], ['a' => [], 'b' => new \stdClass()], ['nested' => ['x' => ['y' => null]]]];
$out = [];
foreach ($strings as $s) { $out[] = ['kind' => 'string', 'input' => base64_encode($s), 'php' => Json::encode($s)]; }
foreach ($values as $v) { $out[] = ['kind' => 'value', 'input' => json_encode($v, JSON_PRESERVE_ZERO_FRACTION), 'php' => Json::encode($v)]; }
echo json_encode($out, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE), "\n";
