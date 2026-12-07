<?php

/**
 * @file
 * Bug 13: Database::getLog() warns and returns NULL when called a second
 * time for the same logging key.
 *
 * Run with: drush php:script bug13-get-log-twice.php
 * Runs one SELECT 1 and changes nothing.
 */

use Drupal\Core\Database\Database;

Database::startLog('bug13');
Database::getConnection()->query('SELECT 1');

$first = Database::getLog('bug13');
print 'first getLog(): ' . gettype($first) . ' with ' . count($first) . " entries\n";

$second = Database::getLog('bug13');
print 'second getLog(): ' . var_export($second, TRUE) . "\n";
