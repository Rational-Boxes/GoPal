<?php

declare(strict_types=1);

namespace Drupal\Tests\pgsql\Kernel\pgsql;

use Drupal\KernelTests\Core\Database\DriverSpecificKernelTestBase;
use Drupal\pgsql\Driver\Database\pgsql\Schema;
use PHPUnit\Framework\Attributes\CoversClass;
use PHPUnit\Framework\Attributes\Group;
use PHPUnit\Framework\Attributes\RunTestsInSeparateProcesses;

/**
 * Tests Schema::changeField() renaming a field while making it serial.
 *
 * changeField() runs "CREATE SEQUENCE ... OWNED BY {table}.[field_new]" before
 * it renames [field] to [field_new], so the column does not exist yet and the
 * statement fails with SQLSTATE 42703.
 */
#[Group('Database')]
#[RunTestsInSeparateProcesses]
#[CoversClass(Schema::class)]
class ChangeFieldToSerialWithRenameTest extends DriverSpecificKernelTestBase {

  /**
   * Tests changing an int field into a renamed serial field.
   */
  public function testChangeFieldToSerialWithRename(): void {
    $schema = $this->connection->schema();
    $schema->createTable('change_serial_test', [
      'fields' => [
        'id' => ['type' => 'int', 'not null' => TRUE],
      ],
    ]);
    $this->connection->insert('change_serial_test')->fields(['id' => 5])->execute();

    $schema->changeField('change_serial_test', 'id', 'new_id', [
      'type' => 'serial',
      'not null' => TRUE,
    ]);

    $this->assertFalse($schema->fieldExists('change_serial_test', 'id'));
    $this->assertTrue($schema->fieldExists('change_serial_test', 'new_id'));
    // The sequence continues after the existing values.
    $this->connection->query('INSERT INTO {change_serial_test} DEFAULT VALUES');
    $ids = $this->connection->query('SELECT [new_id] FROM {change_serial_test} ORDER BY [new_id]')->fetchCol();
    $this->assertSame(['5', '6'], $ids);
  }

  /**
   * Tests the same change without a rename, which works.
   */
  public function testChangeFieldToSerialWithoutRename(): void {
    $schema = $this->connection->schema();
    $schema->createTable('change_serial_test', [
      'fields' => [
        'id' => ['type' => 'int', 'not null' => TRUE],
      ],
    ]);
    $this->connection->insert('change_serial_test')->fields(['id' => 5])->execute();

    $schema->changeField('change_serial_test', 'id', 'id', [
      'type' => 'serial',
      'not null' => TRUE,
    ]);

    $this->connection->query('INSERT INTO {change_serial_test} DEFAULT VALUES');
    $ids = $this->connection->query('SELECT [id] FROM {change_serial_test} ORDER BY [id]')->fetchCol();
    $this->assertSame(['5', '6'], $ids);
  }

}
