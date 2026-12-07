<?php

/**
 * @file
 * Bug 12: UrlHelper::filterQueryParameters() ignores exclusions under the
 * top-level key 0.
 *
 * Run with: php bug12-filter-query-key-zero.php
 * The require below is the reference site's Composer autoloader; adjust it
 * for another site. Changes nothing.
 */

require '/opt/drupal/vendor/autoload.php';

use Drupal\Component\Utility\UrlHelper;

$control = UrlHelper::filterQueryParameters([1 => ['a' => 4, 'x' => 5]], ['1[a]']);
$bug = UrlHelper::filterQueryParameters([0 => ['a' => 4, 'x' => 5]], ['0[a]']);

print 'control (key 1, exclude 1[a]): ' . json_encode($control) . "\n";
print 'bug (key 0, exclude 0[a]): ' . json_encode($bug) . "\n";
