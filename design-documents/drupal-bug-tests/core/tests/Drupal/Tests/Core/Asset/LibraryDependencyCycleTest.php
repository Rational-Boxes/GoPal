<?php

declare(strict_types=1);

namespace Drupal\Tests\Core\Asset;

use Drupal\Core\Asset\LibraryDependencyResolver;
use Drupal\Core\Asset\LibraryDiscoveryInterface;
use Drupal\Tests\UnitTestCase;
use PHPUnit\Framework\Attributes\RunInSeparateProcess;

/**
 * Tests LibraryDependencyResolver with libraries that depend on each other.
 *
 * doGetDependencies() adds a library to the result only after resolving its
 * dependencies, so a cycle (a -> b -> a) recurses until PHP runs out of
 * memory or stack.
 *
 * @group Asset
 */
class LibraryDependencyCycleTest extends UnitTestCase {

  /**
   * A resolver over the given library definitions, keyed "extension/name".
   */
  protected function resolver(array $definitions): LibraryDependencyResolver {
    $discovery = $this->createMock(LibraryDiscoveryInterface::class);
    $discovery->method('getLibraryByName')
      ->willReturnCallback(fn ($extension, $name) => $definitions["$extension/$name"] ?? FALSE);
    return new LibraryDependencyResolver($discovery);
  }

  /**
   * A cycle must end; each library appears once.
   */
  #[RunInSeparateProcess]
  public function testCycle(): void {
    $resolver = $this->resolver([
      'test/a' => ['dependencies' => ['test/b']],
      'test/b' => ['dependencies' => ['test/a']],
    ]);
    $result = $resolver->getLibrariesWithDependencies(['test/a']);
    sort($result);
    $this->assertSame(['test/a', 'test/b'], $result);
  }

  /**
   * Control: a chain without a cycle.
   */
  public function testChain(): void {
    $resolver = $this->resolver([
      'test/a' => ['dependencies' => ['test/b']],
      'test/b' => [],
    ]);
    $this->assertSame(['test/b', 'test/a'], $resolver->getLibrariesWithDependencies(['test/a']));
  }

}
