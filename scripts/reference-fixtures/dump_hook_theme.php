<?php

// Dumps hook_theme() of the given modules, in module order, as JSON.

$modules = ['system', 'block', 'user'];
$out = [];
foreach ($modules as $module) {
  $path = \Drupal::moduleHandler()->getModule($module)->getPath();
  $result = \Drupal::moduleHandler()->invoke($module, 'theme', [[], 'module', $module, $path]);
  $out[] = ['module' => $module, 'path' => $path, 'hooks' => $result];
}
print json_encode($out, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES);
