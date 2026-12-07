<?php

// Prints ElementInfoManager::getInfo() of the element types named on the command line, with
// Claro as the active theme (so Claro's hook_element_info_alter() applies), as JSON:
// {type: info}.
//
//   drush php:script /tmp/dump_element_info.php -- table operations dropbutton

$theme = \Drupal::service('theme.initialization')->getActiveThemeByName('claro');
\Drupal::theme()->setActiveTheme($theme);

$manager = \Drupal::service('plugin.manager.element_info');
$manager->clearCachedDefinitions();

$results = [];
foreach ($extra as $type) {
  $results[$type] = $manager->getInfo($type);
}
print json_encode($results, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
