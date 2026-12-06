<?php
// Fails the image build if adding dev tooling changed any runtime package version
// (other than the allowed ones), so the reference site stays stock Drupal 11.4.14.
[$_, $before, $after] = $argv;
$allowed = ['sebastian/diff'];
$v = fn($f) => array_column(json_decode(file_get_contents($f), true)['packages'], 'version', 'name');
$b = $v($before); $a = $v($after); $bad = [];
foreach ($b as $name => $ver) {
  if (!in_array($name, $allowed, true) && ($a[$name] ?? 'removed') !== $ver) {
    $bad[] = "$name: $ver -> " . ($a[$name] ?? 'removed (moved to dev?)');
  }
}
if ($bad) { fwrite(STDERR, "Runtime packages changed:\n" . implode("\n", $bad) . "\n"); exit(1); }
printf("lock check OK: %d runtime packages unchanged (drupal/core %s, symfony/yaml %s, twig/twig %s)\n",
  count($b), $a['drupal/core'], $a['symfony/yaml'], $a['twig/twig']);
