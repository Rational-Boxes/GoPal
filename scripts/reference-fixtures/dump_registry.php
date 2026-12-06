<?php

// Dumps Claro's theme registry entries as JSON. Callables become strings.

$theme = \Drupal::service('theme.initialization')->getActiveThemeByName('claro');
\Drupal::theme()->setActiveTheme($theme);
$registry = \Drupal::service('theme.registry')->get();

function describe($value) {
  if (is_object($value)) {
    return 'object:' . get_class($value);
  }
  if (is_array($value)) {
    $out = [];
    foreach ($value as $key => $item) {
      $out[$key] = describe($item);
    }
    return $out;
  }
  return $value;
}

$out = [];
foreach ($registry as $hook => $info) {
  $out[$hook] = describe($info);
}
$modules = array_keys(\Drupal::moduleHandler()->getModuleList());
print json_encode(['modules' => $modules, 'registry' => $out], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES);
