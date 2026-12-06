<?php

declare(strict_types=1);

namespace Drupal\Tests\pgsql\Kernel\pgsql;

use Drupal\KernelTests\Core\Database\DriverSpecificDatabaseTestBase;
use Drupal\pgsql\Driver\Database\pgsql\Insert;
use PHPUnit\Framework\Attributes\CoversClass;
use PHPUnit\Framework\Attributes\Group;
use PHPUnit\Framework\Attributes\RunTestsInSeparateProcesses;

/**
 * Tests a multi-row insert with explicit values for the serial column.
 *
 * Insert::execute() moves the sequence past an explicit serial value with
 * "SELECT setval(seq, GREATEST(MAX(id), :serial_value))". It does so once per
 * row and before the statement runs, so MAX(id) never includes the rows being
 * inserted. When a later row has a lower value than an earlier one, the
 * sequence ends at the later, lower value, and nextval() goes on to hand out
 * ids that the insert has already used.
 */
#[Group('Database')]
#[RunTestsInSeparateProcesses]
#[CoversClass(Insert::class)]
class InsertMultipleSerialValuesTest extends DriverSpecificDatabaseTestBase {

  /**
   * Tests explicit serial values inserted one query at a time.
   */
  public function testSeparateInserts(): void {
    $this->connection->insert('test')->fields(['id' => 100, 'name' => 'A'])->execute();
    $this->connection->insert('test')->fields(['id' => 50, 'name' => 'B'])->execute();
    $id = $this->connection->insert('test')->fields(['name' => 'C'])->execute();
    $this->assertGreaterThan(100, (int) $id);
  }

  /**
   * Tests the same values inserted by one multi-row query.
   */
  public function testMultiRowInsert(): void {
    $this->connection->insert('test')
      ->fields(['id', 'name'])
      ->values([100, 'A'])
      ->values([50, 'B'])
      ->execute();
    // The sequence must not hand out an id at or below 100 again.
    $id = $this->connection->insert('test')->fields(['name' => 'C'])->execute();
    $this->assertGreaterThan(100, (int) $id);
  }

  /**
   * Tests that the low sequence leads to a duplicate key.
   */
  public function testMultiRowInsertCollides(): void {
    $this->connection->insert('test')
      ->fields(['id', 'name'])
      ->values([10, 'A'])
      ->values([9, 'B'])
      ->execute();
    // The next nextval() returns 10, the id of row A.
    $this->connection->insert('test')->fields(['name' => 'C'])->execute();
  }

}
