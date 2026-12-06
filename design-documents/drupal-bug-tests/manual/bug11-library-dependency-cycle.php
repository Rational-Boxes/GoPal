<?php

/**
 * @file
 * Bug 11: LibraryDependencyResolver never returns when two libraries depend
 * on each other.
 *
 * Run with: drush php:script bug11-library-dependency-cycle.php
 * Changes nothing on the site. The memory limit is lowered so that the bug
 * case fails in seconds instead of minutes.
 */

use Drupal\Core\Asset\LibraryDependencyResolver;
use Drupal\Core\Asset\LibraryDiscoveryInterface;

/**
 * A library discovery that knows only the libraries it is given.
 */
class Bug11Discovery implements LibraryDiscoveryInterface {

  public function __construct(protected array $libraries) {
  }

  public function getLibrariesByExtension($extension) {
    return [];
  }

  public function getLibraryByName($extension, $name) {
    return $this->libraries["$extension/$name"] ?? FALSE;
  }

  public function clearCachedDefinitions() {
  }

}

function resolve($libraries) {
  $resolver = new LibraryDependencyResolver(new Bug11Discovery($libraries));
  return implode(', ', $resolver->getLibrariesWithDependencies(['test/a']));
}

ini_set('memory_limit', '64M');

print 'control (a -> b): ' . resolve([
  'test/a' => ['dependencies' => ['test/b']],
  'test/b' => [],
]) . "\n";

print 'bug (a -> b -> a): ' . resolve([
  'test/a' => ['dependencies' => ['test/b']],
  'test/b' => ['dependencies' => ['test/a']],
]) . "\n";
