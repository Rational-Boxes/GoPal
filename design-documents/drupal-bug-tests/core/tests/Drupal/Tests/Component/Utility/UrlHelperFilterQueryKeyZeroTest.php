<?php

declare(strict_types=1);

namespace Drupal\Tests\Component\Utility;

use Drupal\Component\Utility\UrlHelper;
use PHPUnit\Framework\TestCase;

/**
 * Tests UrlHelper::filterQueryParameters() under the top-level key 0.
 *
 * The recursion passes the parent key as $parent and tests it with
 * !$parent. A parent of 0 is falsy, so the nested call flips $exclude a
 * second time and builds child keys without the "0[...]" prefix.
 *
 * @group Utility
 */
class UrlHelperFilterQueryKeyZeroTest extends TestCase {

  /**
   * An exclusion under key 0 must remove the nested parameter.
   */
  public function testExcludeUnderKeyZero(): void {
    $result = UrlHelper::filterQueryParameters([0 => ['a' => 4, 'x' => 5]], ['0[a]']);
    $this->assertSame([0 => ['x' => 5]], $result);
  }

  /**
   * Control: the same exclusion under key 1 works.
   */
  public function testExcludeUnderKeyOne(): void {
    $result = UrlHelper::filterQueryParameters([1 => ['a' => 4, 'x' => 5]], ['1[a]']);
    $this->assertSame([1 => ['x' => 5]], $result);
  }

}
