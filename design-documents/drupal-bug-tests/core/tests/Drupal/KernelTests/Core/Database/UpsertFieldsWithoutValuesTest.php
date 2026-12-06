<?php

declare(strict_types=1);

namespace Drupal\KernelTests\Core\Database;

use Drupal\Core\Database\Query\Upsert;
use PHPUnit\Framework\Attributes\CoversClass;
use PHPUnit\Framework\Attributes\Group;
use PHPUnit\Framework\Attributes\RunTestsInSeparateProcesses;

/**
 * Tests an upsert that names its fields but has no values.
 *
 * Upsert::preExecute() says "If no values have been added, silently ignore
 * this query", as Insert::preExecute() does. But it returns
 * isset($this->insertValues[0]) || $this->insertFields, which is TRUE when
 * fields are named and no values were added. The query then runs with an empty
 * VALUES list, which is a syntax error.
 */
#[Group('Database')]
#[RunTestsInSeparateProcesses]
#[CoversClass(Upsert::class)]
class UpsertFieldsWithoutValuesTest extends DatabaseTestBase {

  /**
   * Tests an insert with fields and no values: silently ignored.
   */
  public function testInsertFieldsWithoutValues(): void {
    $result = $this->connection->insert('test_people')->fields(['job'])->execute();
    $this->assertNull($result);
  }

  /**
   * Tests an upsert with fields and no values.
   */
  public function testUpsertFieldsWithoutValues(): void {
    $before = $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField();
    $result = $this->connection->upsert('test_people')
      ->key('job')
      ->fields(['job'])
      ->execute();
    $this->assertNull($result);
    $this->assertSame($before, $this->connection->query('SELECT COUNT(*) FROM {test_people}')->fetchField());
  }

}
