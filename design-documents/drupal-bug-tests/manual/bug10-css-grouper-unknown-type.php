<?php

/**
 * @file
 * Bug 10: CssCollectionGrouper puts a CSS asset of another type in the group
 * of the file before it.
 *
 * Run with: drush php:script bug10-css-grouper-unknown-type.php
 * Changes nothing on the site.
 */

use Drupal\Core\Asset\CssCollectionGrouper;

function css_asset($type, $data) {
  return [
    'type' => $type,
    'data' => $data,
    'group' => 0,
    'weight' => 0.0,
    'media' => 'all',
    'preprocess' => TRUE,
    'browsers' => [],
  ];
}

function count_groups($assets) {
  $grouper = new CssCollectionGrouper();
  $groups = $grouper->group($assets);
  return count($groups);
}

$control = [css_asset('file', 'core/a.css'), css_asset('external', 'https://example.com/b.css')];
$bug = [css_asset('file', 'core/a.css'), css_asset('inline', 'body { color: red; }')];

print 'control (file, external): ' . count_groups($control) . " groups\n";
print 'bug (file, inline): ' . count_groups($bug) . " groups\n";
