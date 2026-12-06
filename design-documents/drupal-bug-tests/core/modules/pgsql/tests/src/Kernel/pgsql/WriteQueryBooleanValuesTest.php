<?php

declare(strict_types=1);

namespace Drupal\Tests\pgsql\Kernel\pgsql;

use Drupal\KernelTests\Core\Database\DriverSpecificDatabaseTestBase;
use Drupal\pgsql\Driver\Database\pgsql\Connection;
use PHPUnit\Framework\Attributes\CoversClass;
use PHPUnit\Framework\Attributes\Group;
use PHPUnit\Framework\Attributes\RunTestsInSeparateProcesses;

/**
 * Tests boolean values in pgsql write queries.
 *
 * Connection::query() casts boolean arguments to integers, to work around
 * https://bugs.php.net/bug.php?id=48383: PDO binds FALSE as '', which
 * PostgreSQL rejects for an integer column. Select queries run through query()
 * and get the cast. Insert, Update, Upsert and Delete execute their statements
 * directly, so FALSE reaches PostgreSQL as '' and the query fails with
 * "invalid input syntax for type bigint".
 */
#[Group('Database')]
#[RunTestsInSeparateProcesses]
#[CoversClass(Connection::class)]
class WriteQueryBooleanValuesTest extends DriverSpecificDatabaseTestBase {

  /**
   * Tests FALSE as a select condition value: cast by query().
   */
  public function testSelectCondition(): void {
    $count = $this->connection->select('test')
      ->condition('age', FALSE)
      ->countQuery()
      ->execute()
      ->fetchField();
    $this->assertSame('0', $count);
  }

  /**
   * Tests FALSE as an inserted value.
   */
  public function testInsertValue(): void {
    $id = $this->connection->insert('test')
      ->fields(['name' => 'Bool', 'age' => FALSE])
      ->execute();
    $this->assertSame('0', $this->connection->query('SELECT [age] FROM {test} WHERE [id] = :id', [':id' => $id])->fetchField());
  }

  /**
   * Tests FALSE as an updated value.
   */
  public function testUpdateValue(): void {
    $updated = $this->connection->update('test')
      ->fields(['age' => FALSE])
      ->condition('name', 'John')
      ->execute();
    $this->assertSame(1, $updated);
  }

  /**
   * Tests FALSE as an update condition value.
   */
  public function testUpdateCondition(): void {
    $updated = $this->connection->update('test')
      ->fields(['job' => 'None'])
      ->condition('age', FALSE)
      ->execute();
    $this->assertSame(0, $updated);
  }

  /**
   * Tests FALSE as a delete condition value.
   */
  public function testDeleteCondition(): void {
    $deleted = $this->connection->delete('test')
      ->condition('age', FALSE)
      ->execute();
    $this->assertSame(0, $deleted);
  }

  /**
   * Tests FALSE as an upserted value.
   */
  public function testUpsertValue(): void {
    $this->connection->upsert('test')
      ->key('name')
      ->fields(['name', 'age'])
      ->values(['John', FALSE])
      ->execute();
    $this->assertSame('0', $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'John'])->fetchField());
  }

}
