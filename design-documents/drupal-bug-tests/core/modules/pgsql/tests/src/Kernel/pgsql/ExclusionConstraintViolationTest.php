<?php

declare(strict_types=1);

namespace Drupal\Tests\pgsql\Kernel\pgsql;

use Drupal\Core\Database\IntegrityConstraintViolationException;
use Drupal\KernelTests\Core\Database\DriverSpecificKernelTestBase;
use PHPUnit\Framework\Attributes\Group;
use PHPUnit\Framework\Attributes\RunTestsInSeparateProcesses;

/**
 * Tests that an exclusion constraint violation (SQLSTATE 23P01) is reported.
 *
 * Drupal\Core\Database\ExceptionHandler passes the string SQLSTATE "23P01" as
 * the int $code of IntegrityConstraintViolationException, which throws a
 * TypeError instead.
 */
#[Group('Database')]
#[RunTestsInSeparateProcesses]
class ExclusionConstraintViolationTest extends DriverSpecificKernelTestBase {

  /**
   * Tests inserting a row that violates an exclusion constraint.
   */
  public function testExclusionConstraintViolation(): void {
    // Range types have built-in GiST operator classes: no extension needed.
    $this->connection->query('CREATE TABLE {exclusion_test} (span int4range, EXCLUDE USING gist (span WITH &&))');
    // Range bounds are passed as arguments: a literal such as '[1,10)' would
    // be rewritten by the [identifier] quoting.
    $insert = 'INSERT INTO {exclusion_test} (span) VALUES (int4range(:lower, :upper))';
    $this->connection->query($insert, [':lower' => 1, ':upper' => 10]);

    $this->expectException(IntegrityConstraintViolationException::class);
    $this->connection->query($insert, [':lower' => 5, ':upper' => 15]);
  }

}
