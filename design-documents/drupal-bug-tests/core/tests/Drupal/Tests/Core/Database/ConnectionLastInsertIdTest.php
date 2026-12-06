<?php

declare(strict_types=1);

namespace Drupal\Tests\Core\Database;

use Drupal\Core\Database\Connection;
use Drupal\Core\Database\DatabaseExceptionWrapper;
use Drupal\Tests\Core\Database\Stub\StubConnection;
use Drupal\Tests\Core\Database\Stub\StubPDO;
use Drupal\Tests\UnitTestCase;
use PHPUnit\Framework\Attributes\CoversClass;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Group;

/**
 * Tests the exception message of Connection::lastInsertId().
 *
 * The message is built as
 * "Could not determine last insert id" . $name === NULL ? '' : " for sequence $name"
 * which PHP parses as (("..." . $name) === NULL) ? ... : ..., so the main text
 * is lost.
 */
#[Group('Database')]
#[CoversClass(Connection::class)]
class ConnectionLastInsertIdTest extends UnitTestCase {

  /**
   * Data provider: sequence name and expected message.
   */
  public static function providerLastInsertIdFailure(): array {
    return [
      'no sequence' => [NULL, 'Could not determine last insert id'],
      'sequence' => ['node_nid_seq', 'Could not determine last insert id for sequence node_nid_seq'],
    ];
  }

  /**
   * Tests the message thrown when PDO cannot return the last insert ID.
   */
  #[DataProvider('providerLastInsertIdFailure')]
  public function testLastInsertIdFailureMessage(?string $name, string $expected): void {
    $pdo = $this->createMock(StubPDO::class);
    $pdo->method('lastInsertId')->willReturn(FALSE);
    $connection = new StubConnection($pdo, []);

    $this->expectException(DatabaseExceptionWrapper::class);
    $this->expectExceptionMessage($expected);
    $connection->lastInsertId($name);
  }

}
