// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Database/ConnectionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package db_test

import (
	"testing"

	"reflect"
	"regexp"
	"runtime"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// stubQuotes is StubConnection's $identifier_quotes argument at position i, or the
// test's default of double quotes.
func stubQuotes(a testkit.Args, i int) db.Identifiers {
	if !a.Has(i) {
		return db.Identifiers{Start: `"`, End: `"`}
	}
	q := a.Strings(i)
	return db.Identifiers{Start: q[0], End: q[1]}
}

// ConnectionTest_testPrefixRoundTrip ports:
//
//	#[DataProvider('providerPrefixRoundTrip')]
//	public function testPrefixRoundTrip($expected, $prefix_info): void {
//	  $mock_pdo = $this->createMock('Drupal\Tests\Core\Database\Stub\StubPDO');
//	  $connection = new StubConnection($mock_pdo, []);
//
//	  // setPrefix() is protected, so we make it accessible with reflection.
//	  $reflection = new \ReflectionClass('Drupal\Tests\Core\Database\Stub\StubConnection');
//	  $set_prefix = $reflection->getMethod('setPrefix');
//
//	  // Set the prefix data.
//	  $set_prefix->invokeArgs($connection, [$prefix_info]);
//	  // Check the round-trip.
//	  foreach ($expected as $prefix) {
//	    $this->assertEquals($prefix, $connection->getPrefix());
//	  }
//	}
func ConnectionTest_testPrefixRoundTrip(t *testing.T, a testkit.Args) {
	connection := newStubConnection(nil)
	connection.SetPrefix(a.Str(1))
	for _, p := range a.Map(0) {
		assert.Equal(t, testkit.ToStr(p.Value), connection.Prefix())
	}
}

// ConnectionTest_testPrefixTables ports:
//
//	#[DataProvider('providerTestPrefixTables')]
//	public function testPrefixTables($expected, $prefix_info, $query, array $quote_identifier = ['"', '"']): void {
//	  $mock_pdo = $this->createMock('Drupal\Tests\Core\Database\Stub\StubPDO');
//	  $connection = new StubConnection($mock_pdo, ['prefix' => $prefix_info], $quote_identifier);
//	  $this->assertEquals($expected, $connection->prefixTables($query));
//	}
func ConnectionTest_testPrefixTables(t *testing.T, a testkit.Args) {
	assert.Equal(t, a.Str(0), stubQuotes(a, 3).PrefixTables(a.Str(1), a.Str(2)))
}

// ConnectionTest_testGetDriverClass ports:
//
//	#[DataProvider('providerGetDriverClass')]
//	#[IgnoreDeprecations]
//	public function testGetDriverClass($expected, $namespace, $class): void {
//	  $additional_class_loader = new ClassLoader();
//	  $additional_class_loader->addPsr4("Drupal\\core_fake\\Driver\\Database\\CoreFake\\", __DIR__ . "/../../../../../tests/fixtures/database_drivers/module/core_fake/src/Driver/Database/CoreFake");
//	  $additional_class_loader->addPsr4("Drupal\\core_fake\\Driver\\Database\\CoreFakeWithAllCustomClasses\\", __DIR__ . "/../../../../../tests/fixtures/database_drivers/module/core_fake/src/Driver/Database/CoreFakeWithAllCustomClasses");
//	  $additional_class_loader->register(TRUE);
//
//	  $mock_pdo = $this->createMock('Drupal\Tests\Core\Database\Stub\StubPDO');
//	  $connection = new StubConnection($mock_pdo, ['namespace' => $namespace]);
//	  match($class) {
//	    'Install\\Tasks',
//	    'ExceptionHandler',
//	    'Select',
//	    'Insert',
//	    'Merge',
//	    'Upsert',
//	    'Update',
//	    'Delete',
//	    'Truncate',
//	    'Schema',
//	    'Condition',
//	    'Transaction' => $this->expectExceptionMessage('Calling Drupal\\Core\\Database\\Connection::getDriverClass() for \'' . $class . '\' is not supported. Use standard autoloading in the methods that return database operations. See https://www.drupal.org/node/3217534'),
//	    default => NULL,
//	  };
//	  $this->assertEquals($expected, $connection->getDriverClass($class));
//	}
func ConnectionTest_testGetDriverClass(t *testing.T, a testkit.Args) {
	registerStubDriverClasses(t)
	options := phparray.New()
	if !a.IsNull(1) {
		options.Set("namespace", a.Str(1))
	}
	connection := newStubConnection(options)
	class := a.Str(2)
	got, err := connection.DriverClass(class)
	switch class {
	case `Install\Tasks`, "ExceptionHandler", "Select", "Insert", "Merge", "Upsert", "Update", "Delete", "Truncate", "Schema", "Condition", "Transaction":
		assert.ErrorIs(t, err, db.ErrInvalidQuery)
		assert.ErrorContains(t, err, "Calling Drupal\\Core\\Database\\Connection::getDriverClass() for '"+class+"' is not supported. Use standard autoloading in the methods that return database operations. See https://www.drupal.org/node/3217534")
		return
	}
	assert.NoError(t, err)
	assert.Equal(t, a.Str(0), got)
}

// ConnectionTest_testSchema ports:
//
//	#[DataProvider('providerSchema')]
//	public function testSchema($expected, $driver, $namespace): void {
//	  $mock_pdo = $this->createMock('Drupal\Tests\Core\Database\Stub\StubPDO');
//	  $connection = new StubConnection($mock_pdo, ['namespace' => $namespace]);
//	  $connection->driver = $driver;
//	  $this->assertInstanceOf($expected, $connection->schema());
//	}
func ConnectionTest_testSchema(t *testing.T, a testkit.Args) {
	// schema() is abstract: StubConnection makes its Driver\Schema (a.Str(0)) itself, so the
	// driver name and namespace do not choose the class.
	assert.Equal(t, stubNamespace+`\Driver\Schema`, a.Str(0))
	connection := newStubConnection(phparray.Of("namespace", a.Str(2)))
	schema := connection.Schema()
	got, ok := schema.(*stubDriverSchema)
	if assert.True(t, ok, "schema() is ", schema) {
		assert.True(t, got.conn == connection, "the schema's connection")
		assert.True(t, connection.Schema() == schema, "schema() is made once")
	}
}

// ConnectionTest_testMakeComments ports:
//
//	#[DataProvider('providerMakeComments')]
//	public function testMakeComments($expected, $comment_array): void {
//	  $mock_pdo = $this->createMock('Drupal\Tests\Core\Database\Stub\StubPDO');
//	  $connection = new StubConnection($mock_pdo, []);
//	  $this->assertEquals($expected, $connection->makeComment($comment_array));
//	}
func ConnectionTest_testMakeComments(t *testing.T, a testkit.Args) {
	assert.Equal(t, a.Str(0), db.MakeComment(a.Strings(1)))
}

// ConnectionTest_testFilterComments ports:
//
//	#[DataProvider('providerFilterComments')]
//	public function testFilterComments($expected, $comment): void {
//	  $mock_pdo = $this->createMock('Drupal\Tests\Core\Database\Stub\StubPDO');
//	  $connection = new StubConnection($mock_pdo, []);
//
//	  // filterComment() is protected, so we make it accessible with reflection.
//	  $reflection = new \ReflectionClass('Drupal\Tests\Core\Database\Stub\StubConnection');
//	  $filter_comment = $reflection->getMethod('filterComment');
//
//	  $this->assertEquals(
//	    $expected,
//	    $filter_comment->invokeArgs($connection, [$comment])
//	  );
//	}
func ConnectionTest_testFilterComments(t *testing.T, a testkit.Args) {
	assert.Equal(t, a.Str(0), db.FilterComment(a.Str(1)))
}

// ConnectionTest_testEscapeTable ports:
//
//	#[DataProvider('providerEscapeTables')]
//	public function testEscapeTable($expected, $name, array $identifier_quote = ['"', '"']): void {
//	  $mock_pdo = $this->createMock(StubPDO::class);
//	  $connection = new StubConnection($mock_pdo, [], $identifier_quote);
//
//	  $this->assertEquals($expected, $connection->escapeTable($name));
//	}
func ConnectionTest_testEscapeTable(t *testing.T, a testkit.Args) {
	assert.Equal(t, a.Str(0), stubQuotes(a, 2).EscapeTable(a.Str(1)))
}

// ConnectionTest_testEscapeAlias ports:
//
//	#[DataProvider('providerEscapeAlias')]
//	public function testEscapeAlias($expected, $name, array $identifier_quote = ['"', '"']): void {
//	  $mock_pdo = $this->createMock(StubPDO::class);
//	  $connection = new StubConnection($mock_pdo, [], $identifier_quote);
//
//	  $this->assertEquals($expected, $connection->escapeAlias($name));
//	}
func ConnectionTest_testEscapeAlias(t *testing.T, a testkit.Args) {
	assert.Equal(t, a.Str(0), stubQuotes(a, 2).EscapeAlias(a.Str(1)))
}

// ConnectionTest_testEscapeField ports:
//
//	#[DataProvider('providerEscapeFields')]
//	public function testEscapeField($expected, $name, array $identifier_quote = ['"', '"']): void {
//	  $mock_pdo = $this->createMock(StubPDO::class);
//	  $connection = new StubConnection($mock_pdo, [], $identifier_quote);
//
//	  $this->assertEquals($expected, $connection->escapeField($name));
//	}
func ConnectionTest_testEscapeField(t *testing.T, a testkit.Args) {
	assert.Equal(t, a.Str(0), stubQuotes(a, 2).EscapeField(a.Str(1)))
}

// ConnectionTest_testEscapeDatabase ports:
//
//	#[DataProvider('providerEscapeDatabase')]
//	public function testEscapeDatabase($expected, $name, array $identifier_quote = ['"', '"']): void {
//	  $mock_pdo = $this->createMock(StubPDO::class);
//	  $connection = new StubConnection($mock_pdo, [], $identifier_quote);
//
//	  $this->assertEquals($expected, $connection->escapeDatabase($name));
//	}
func ConnectionTest_testEscapeDatabase(t *testing.T, a testkit.Args) {
	assert.Equal(t, a.Str(0), stubQuotes(a, 2).EscapeDatabase(a.Str(1)))
}

// ConnectionTest_testIdentifierQuotesAssertCount ports:
//
//	public function testIdentifierQuotesAssertCount(): void {
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('\Drupal\Core\Database\Connection::$identifierQuotes must contain 2 string values');
//	  $mock_pdo = $this->createMock(StubPDO::class);
//	  new StubConnection($mock_pdo, [], ['"']);
//	}
func ConnectionTest_testIdentifierQuotesAssertCount(t *testing.T) {
	// Adapted: Go's type system makes the quotes exactly two strings (db.Identifiers'
	// Start and End), so PHP's runtime assertion has nothing left to reject.
	typ := reflect.TypeOf(db.Identifiers{})
	assert.Equal(t, 2, typ.NumField())
}

// ConnectionTest_testIdentifierQuotesAssertString ports:
//
//	public function testIdentifierQuotesAssertString(): void {
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('\Drupal\Core\Database\Connection::$identifierQuotes must contain 2 string values');
//	  $mock_pdo = $this->createMock(StubPDO::class);
//	  new StubConnection($mock_pdo, [], [0, '1']);
//	}
func ConnectionTest_testIdentifierQuotesAssertString(t *testing.T) {
	// Adapted: see testIdentifierQuotesAssertCount; both quotes are typed strings.
	typ := reflect.TypeOf(db.Identifiers{})
	for i := 0; i < typ.NumField(); i++ {
		assert.Equal(t, reflect.String, typ.Field(i).Type.Kind())
	}
}

// ConnectionTest_testNamespaceDefault ports:
//
//	public function testNamespaceDefault(): void {
//	  $mock_pdo = $this->createMock(StubPDO::class);
//	  $connection = new StubConnection($mock_pdo, []);
//	  $this->assertSame('Drupal\Tests\Core\Database\Stub', $connection->getConnectionOptions()['namespace']);
//	}
func ConnectionTest_testNamespaceDefault(t *testing.T) {
	connection := newStubConnection(nil)
	assert.Same(t, stubNamespace, connection.ConnectionOptions().Value("namespace"))
}

// ConnectionTest_testQueryTrim ports:
//
//	#[DataProvider('provideQueriesToTrim')]
//	public function testQueryTrim($expected, $query, $options): void {
//	  $mock_pdo = $this->getMockBuilder(StubPdo::class)->getMock();
//	  $connection = new StubConnection($mock_pdo, []);
//
//	  $preprocess_method = new \ReflectionMethod($connection, 'preprocessStatement');
//	  $this->assertSame($expected, $preprocess_method->invoke($connection, $query, $options));
//	}
func ConnectionTest_testQueryTrim(t *testing.T, a testkit.Args) {
	var opts db.StatementOptions
	if m, ok := a[2].(testkit.Map); ok {
		for _, p := range m {
			if p.Key == "allow_delimiter_in_query" {
				opts.AllowDelimiterInQuery = testkit.ToBool(p.Value)
			}
		}
	}
	got, err := db.Identifiers{}.PreprocessStatement("", a.Str(1), opts)
	assert.NoError(t, err)
	assert.Same(t, a.Str(0), got)
}

// ConnectionTest_testFindCallerFromDebugBacktrace ports:
//
//	public function testFindCallerFromDebugBacktrace(): void {
//	  Database::addConnectionInfo('default', 'default', [
//	    'driver' => 'test',
//	    'namespace' => 'Drupal\Tests\Core\Database\Stub',
//	  ]);
//	  $connection = new StubConnection($this->createMock(StubPDO::class), []);
//	  $result = $connection->findCallerFromDebugBacktrace();
//	  $this->assertSame([
//	    'file' => __FILE__,
//	    'line' => __LINE__ - 3,
//	    'function' => 'testFindCallerFromDebugBacktrace',
//	    'class' => 'Drupal\Tests\Core\Database\ConnectionTest',
//	    'type' => '->',
//	    'args' => [],
//	  ], $result);
//	}
func ConnectionTest_testFindCallerFromDebugBacktrace(t *testing.T) {
	connection := newStubConnection(nil)
	result, ok := connection.FindCallerFromDebugBacktrace()
	_, file, line, _ := runtime.Caller(0)
	assert.True(t, ok)
	assert.Equal(t, db.Frame{
		File:     file,
		Line:     line - 1,
		Function: "ConnectionTest_testFindCallerFromDebugBacktrace",
		Class:    "github.com/Rational-Boxes/GoPal/go-implentation/core/db_test",
		Args:     []any{},
	}, result)
}

// ConnectionTest_testFindCallerFromDebugBacktraceWithMockedBacktrace ports:
//
//	#[DataProvider('providerMockedBacktrace')]
//	#[IgnoreDeprecations]
//	public function testFindCallerFromDebugBacktraceWithMockedBacktrace(string $driver_namespace, array $stack, array $expected_entry): void {
//	  $mock_builder = $this->getMockBuilder(StubConnection::class);
//	  $connection = $mock_builder
//	    ->onlyMethods(['getDebugBacktrace', 'getConnectionOptions'])
//	    ->setConstructorArgs([$this->createMock(StubPDO::class), []])
//	    ->getMock();
//	  $connection->expects($this->once())
//	    ->method('getConnectionOptions')
//	    ->willReturn([
//	      'driver' => 'test',
//	      'namespace' => $driver_namespace,
//	    ]);
//	  $connection->expects($this->once())
//	    ->method('getDebugBacktrace')
//	    ->willReturn($stack);
//
//	  $result = $connection->findCallerFromDebugBacktrace();
//	  $this->assertEquals($expected_entry, $result);
//	}
func ConnectionTest_testFindCallerFromDebugBacktraceWithMockedBacktrace(t *testing.T, a testkit.Args) {
	var stack []db.Frame
	for _, m := range a.List(1) {
		stack = append(stack, frame(testkit.ToMap(m)))
	}
	result, ok := db.CallerFromBacktrace(db.RemoveDatabaseEntriesFromDebugBacktrace(stack, `Drupal\Core\Database`, a.Str(0)))
	assert.True(t, ok)
	assert.Equal(t, frame(a.Map(2)), result)
}

// ConnectionTest_testSupportedLegacyFetchModes ports:
//
//	#[IgnoreDeprecations]
//	#[DataProvider('providerSupportedLegacyFetchModes')]
//	public function testSupportedLegacyFetchModes(int $mode): void {
//	  $this->expectUserDeprecationMessage("Passing the \$mode argument as an integer to setFetchMode() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $mockPdo = $this->createMock(StubPDO::class);
//	  $mockConnection = new StubConnection($mockPdo, []);
//	  $statement = new StatementPrefetchIterator($mockPdo, $mockConnection, '');
//	  $this->assertInstanceOf(StatementPrefetchIterator::class, $statement);
//	  $statement->setFetchMode($mode);
//	}
func ConnectionTest_testSupportedLegacyFetchModes(t *testing.T, a testkit.Args) {
	// PHP's deprecation notice for integer modes has no Go counterpart.
	statement := db.NewStatement(newStubConnection(nil), "", false)
	assert.NoError(t, statement.SetFetchModePDO(pdoMode(t, a, 0), nil, nil))
}

// ConnectionTest_testSupportedFetchModes ports:
//
//	#[DataProvider('providerSupportedFetchModes')]
//	public function testSupportedFetchModes(FetchAs $mode): void {
//	  $mockPdo = $this->createMock(StubPDO::class);
//	  $mockConnection = new StubConnection($mockPdo, []);
//	  $statement = new StatementPrefetchIterator($mockPdo, $mockConnection, '');
//	  $this->assertInstanceOf(StatementPrefetchIterator::class, $statement);
//	  $statement->setFetchMode($mode);
//	}
func ConnectionTest_testSupportedFetchModes(t *testing.T, a testkit.Args) {
	statement := db.NewStatement(newStubConnection(nil), "", false)
	mode := fetchAs(t, a, 0)
	statement.SetFetchMode(mode, nil, nil)
	assert.Equal(t, mode, statement.FetchMode())
}

// ConnectionTest_testUnsupportedFetchModes ports:
//
//	#[IgnoreDeprecations]
//	#[DataProvider('providerUnsupportedFetchModes')]
//	public function testUnsupportedFetchModes(int $mode): void {
//	  $this->expectUserDeprecationMessage("Passing the \$mode argument as an integer to setFetchMode() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use a case of \Drupal\Core\Database\Statement\FetchAs enum instead. See https://www.drupal.org/node/3488338");
//	  $this->expectException(\RuntimeException::class);
//	  $this->expectExceptionMessageMatches("/^Fetch mode FETCH_.* is not supported\\. Use supported modes only/");
//	  $mockPdo = $this->createMock(StubPDO::class);
//	  $mockConnection = new StubConnection($mockPdo, []);
//	  $statement = new StatementPrefetchIterator($mockPdo, $mockConnection, '');
//	  $this->assertInstanceOf(StatementPrefetchIterator::class, $statement);
//	  $statement->setFetchMode($mode);
//	}
func ConnectionTest_testUnsupportedFetchModes(t *testing.T, a testkit.Args) {
	statement := db.NewStatement(newStubConnection(nil), "", false)
	err := statement.SetFetchModePDO(pdoMode(t, a, 0), nil, nil)
	assert.ErrorIs(t, err, db.ErrFetchMode)
	if assert.Error(t, err) {
		pattern := `^Fetch mode FETCH_.* is not supported\. Use supported modes only`
		assert.Match(t, regexp.MustCompile(pattern).MatchString(err.Error()), pattern, err.Error())
	}
}
