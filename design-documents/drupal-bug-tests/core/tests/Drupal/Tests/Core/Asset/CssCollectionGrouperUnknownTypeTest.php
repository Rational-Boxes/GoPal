<?php

declare(strict_types=1);

namespace Drupal\Tests\Core\Asset;

use Drupal\Core\Asset\CssCollectionGrouper;
use Drupal\Tests\UnitTestCase;

/**
 * Tests CssCollectionGrouper with a CSS asset whose type is not file/external.
 *
 * LibraryDiscoveryParser keeps any 'type' a library declares, but the
 * grouper's switch only sets $group_keys for 'file' and 'external'. Another
 * type reuses the previous asset's keys, so it is merged into that group.
 *
 * @group Asset
 */
class CssCollectionGrouperUnknownTypeTest extends UnitTestCase {

  /**
   * A CSS asset.
   */
  protected function asset(string $type, string $data): array {
    return [
      'type' => $type,
      'data' => $data,
      'group' => 0,
      'weight' => 0.0,
      'media' => 'all',
      'preprocess' => TRUE,
      'browsers' => [],
      'basename' => basename($data),
    ];
  }

  /**
   * An asset of another type must not join the preceding file group.
   */
  public function testUnknownTypeAfterFile(): void {
    $grouper = new CssCollectionGrouper();
    $groups = $grouper->group([
      $this->asset('file', 'core/a.css'),
      $this->asset('inline', 'body { color: red; }'),
    ]);
    $this->assertCount(2, $groups, 'The inline asset was put in the file group.');
  }

  /**
   * Control: an external asset after a file starts its own group.
   */
  public function testExternalAfterFile(): void {
    $grouper = new CssCollectionGrouper();
    $groups = $grouper->group([
      $this->asset('file', 'core/a.css'),
      $this->asset('external', 'https://example.com/b.css'),
    ]);
    $this->assertCount(2, $groups);
  }

}
