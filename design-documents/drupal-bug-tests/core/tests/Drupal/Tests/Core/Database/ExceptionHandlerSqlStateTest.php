<?php

declare(strict_types=1);

namespace Drupal\Tests\Core\Database;

use Drupal\Core\Database\DatabaseExceptionWrapper;
use Drupal\Core\Database\ExceptionHandler;
use Drupal\Core\Database\IntegrityConstraintViolationException;
use Drupal\Core\Database\StatementInterface;
use Drupal\Tests\UnitTestCase;
use PHPUnit\Framework\Attributes\CoversClass;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Group;

/**
 * Tests ExceptionHandler with SQLSTATE codes that contain letters.
 *
 * PDOException::getCode() returns the SQLSTATE as a string. SQLSTATEs such as
 * PostgreSQL's 23P01 (exclusion_violation) are not numeric, and passing them
 * as the int $code of an exception throws a TypeError.
 */
#[Group('Database')]
#[CoversClass(ExceptionHandler::class)]
class ExceptionHandlerSqlStateTest extends UnitTestCase {

  /**
   * Data provider: SQLSTATE and the exception class it must produce.
   */
  public static function providerSqlState(): array {
    return [
      'unique_violation (numeric)' => ['23505', IntegrityConstraintViolationException::class],
      'exclusion_violation (PostgreSQL)' => ['23P01', IntegrityConstraintViolationException::class],
      'undefined_column (numeric)' => ['42703', DatabaseExceptionWrapper::class],
      'undefined_table (letters)' => ['42P01', DatabaseExceptionWrapper::class],
    ];
  }

  /**
   * Tests that every SQLSTATE is wrapped in a Drupal database exception.
   */
  #[DataProvider('providerSqlState')]
  public function testHandleExecutionException(string $sql_state, string $expected_class): void {
    $pdo_exception = new \PDOException("SQLSTATE[$sql_state]: test");
    // PDO sets the protected $code property to the SQLSTATE string.
    $code = new \ReflectionProperty(\PDOException::class, 'code');
    $code->setValue($pdo_exception, $sql_state);

    $statement = $this->createMock(StatementInterface::class);
    $statement->method('getQueryString')->willReturn('SELECT 1');

    try {
      (new ExceptionHandler())->handleExecutionException($pdo_exception, $statement);
      $this->fail('No exception was thrown.');
    }
    catch (\Throwable $e) {
      $this->assertInstanceOf($expected_class, $e, get_class($e) . ': ' . $e->getMessage());
      $this->assertSame($pdo_exception, $e->getPrevious());
    }
  }

}
