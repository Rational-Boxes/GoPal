<?php

declare(strict_types=1);

namespace Drupal\Tests\pgsql\Kernel\pgsql;

use Drupal\KernelTests\Core\Database\DriverSpecificKernelTestBase;
use Drupal\pgsql\Driver\Database\pgsql\Schema;
use PHPUnit\Framework\Attributes\CoversClass;
use PHPUnit\Framework\Attributes\Group;
use PHPUnit\Framework\Attributes\RunTestsInSeparateProcesses;

/**
 * Tests Schema::changeField() to a text field whose spec has a length.
 *
 * createFieldSql() applies 'length' only to varchar and character, so
 * createTable() and addField() accept a text spec with a length. changeField()
 * also applies it to text and emits "TYPE text(N)", which PostgreSQL rejects:
 * "type modifier is not allowed for type "text"".
 */
#[Group('Database')]
#[RunTestsInSeparateProcesses]
#[CoversClass(Schema::class)]
class ChangeFieldTextWithLengthTest extends DriverSpecificKernelTestBase {

  /**
   * The text spec with a length: accepted by createTable() and addField().
   */
  protected const SPEC = ['type' => 'text', 'length' => 100];

  /**
   * Tests that createTable() and addField() accept the spec.
   */
  public function testCreateAndAddTextWithLength(): void {
    $schema = $this->connection->schema();
    $schema->createTable('text_length_test', ['fields' => ['t' => static::SPEC]]);
    $schema->addField('text_length_test', 't2', static::SPEC);
    $this->assertTrue($schema->fieldExists('text_length_test', 't2'));
  }

  /**
   * Tests changeField() with the same spec.
   */
  public function testChangeFieldTextWithLength(): void {
    $schema = $this->connection->schema();
    $schema->createTable('text_length_test', [
      'fields' => ['t' => ['type' => 'varchar', 'length' => 50]],
    ]);
    $this->connection->insert('text_length_test')->fields(['t' => 'value'])->execute();

    $schema->changeField('text_length_test', 't', 't', static::SPEC);

    $this->assertSame('value', $this->connection->query('SELECT [t] FROM {text_length_test}')->fetchField());
  }

}
