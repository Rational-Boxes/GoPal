<?php

// Bug 9: an escape filter outside a print (here in a {% set %}) stops the
// next print from being wrapped in render_var(), so a render array printed
// there comes out as "Array".
// Run with: drush php:script bug9-twig-escape-filter-skip-flag.php

use Drupal\Core\Render\RenderContext;
use Twig\Loader\ArrayLoader;
use Twig\Loader\ChainLoader;

$twig = \Drupal::service('twig');
$renderer = \Drupal::service('renderer');

// A comment unique to this run makes Twig compile each template now instead
// of taking it from its cache.
$run = '{# ' . bin2hex(random_bytes(8)) . ' #}';
$templates = [
  'control' => $run . '<a href="{{ url(\'<front>\') }}">Home</a>',
  'bug_same_template' => $run . '{% set label = name|e %}<a href="{{ url(\'<front>\') }}">{{ label|raw }}</a>',
  'bug_first' => $run . '{% set label = name|e %}',
  'bug_next_template' => $run . '<a href="{{ url(\'<front>\') }}">Home</a>{# next #}',
];
$twig->setLoader(new ChainLoader([new ArrayLoader($templates), $twig->getLoader()]));

foreach (['control', 'bug_same_template', 'bug_first', 'bug_next_template'] as $name) {
  $output = $renderer->executeInRenderContext(new RenderContext(), function () use ($twig, $name) {
    return (string) $twig->render($name, ['name' => 'Tom & Jerry']);
  });
  if ($name !== 'bug_first') {
    echo $name . ': ' . $output . "\n";
  }
}
