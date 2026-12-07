<?php

declare(strict_types=1);

namespace Drupal\KernelTests\Core\Database;

use Drupal\Core\Database\Database;
use PHPUnit\Framework\Attributes\RunTestsInSeparateProcesses;

/**
 * Tests Database::getLog() called twice for the same logging key.
 *
 * getLog() returns the log and ends it, which removes the key from the Log
 * object. A second call finds the Log object and calls get() on the removed
 * key: "Undefined array key" warning, and NULL where an array is documented.
 *
 * @group Database
 */
#[RunTestsInSeparateProcesses]
class GetLogTwiceTest extends DatabaseTestBase {

  /**
   * A second getLog() must return an array, without a warning.
   */
  public function testGetLogTwice(): void {
    Database::startLog('bug_get_log_twice');
    $this->connection->query('SELECT 1');
    $this->assertCount(1, Database::getLog('bug_get_log_twice'));
    $this->assertSame([], Database::getLog('bug_get_log_twice'));
  }

  /**
   * Control: getLog() for a connection key that never logged returns [].
   */
  public function testGetLogNeverStarted(): void {
    $this->assertSame([], Database::getLog('bug_get_log_twice', 'no_such_connection'));
  }

}
