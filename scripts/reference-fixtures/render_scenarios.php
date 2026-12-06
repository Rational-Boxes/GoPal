<?php

// Renders each scenario's render array with Claro as the active theme and prints
// {name: html} as JSON. Scenarios are read from /tmp/render_scenarios.json.

use Drupal\Component\Utility\Html;

$theme = \Drupal::service('theme.initialization')->getActiveThemeByName('claro');
\Drupal::theme()->setActiveTheme($theme);

$scenarios = json_decode(file_get_contents('/tmp/render_scenarios.json'), TRUE);
$renderer = \Drupal::service('renderer');
$results = [];
foreach ($scenarios as $scenario) {
  Html::resetSeenIds();
  $build = $scenario['build'];
  $results[$scenario['name']] = (string) $renderer->renderInIsolation($build);
}
print json_encode($results, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
