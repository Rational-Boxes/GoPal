// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Database/ConditionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package db_test

import (
	"testing"

	"regexp"
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var escapeFieldPattern = regexp.MustCompile(`[^A-Za-z0-9_.]+`)

// prophesizedConnection is the prophecy Connection: escapeField() strips what PHP's
// preg_replace() strips (no quotes), and mapConditionOperator() returns its map's entry.
type prophesizedConnection struct{ operators map[string]*db.Operator }

func (p prophesizedConnection) EscapeField(field string) string {
	return escapeFieldPattern.ReplaceAllString(field, "")
}

func (p prophesizedConnection) MapConditionOperator(op string) *db.Operator { return p.operators[op] }

// counterPlaceholder is the prophecy PlaceholderInterface: placeholders count from 0 and
// the identifier is 4.
type counterPlaceholder struct{ next int }

func (c *counterPlaceholder) NextPlaceholder() int { n := c.next; c.next++; return n }

func (c *counterPlaceholder) UniqueIdentifier() string { return strconv.Itoa(4) }

// providerValue turns a provider value into the condition's: PHP lists become []any.
func providerValue(v any) any {
	if l, ok := v.(testkit.List); ok {
		return []any(l)
	}
	return v
}

// providerArguments turns a provider's expected arguments into a PHP array.
func providerArguments(v any) *phparray.Array {
	out := phparray.New()
	for _, p := range v.(testkit.Map) {
		out.Set(p.Key, p.Value)
	}
	return out
}

// ConditionTest_testSimpleCondition ports:
//
//	#[DataProvider('providerSimpleCondition')]
//	public function testSimpleCondition($expected, $field_name): void {
//	  $connection = $this->prophesize(Connection::class);
//	  $connection->escapeField($field_name)->will(function ($args) {
//	    return preg_replace('/[^A-Za-z0-9_.]+/', '', $args[0]);
//	  });
//	  $connection->mapConditionOperator('=')->willReturn(['operator' => '=']);
//	  $connection->condition('AND')->willReturn(new Condition('AND'));
//	  $connection = $connection->reveal();
//
//	  $query_placeholder = $this->prophesize(PlaceholderInterface::class);
//
//	  $counter = 0;
//	  $query_placeholder->nextPlaceholder()->will(function () use (&$counter) {
//	    return $counter++;
//	  });
//	  $query_placeholder->uniqueIdentifier()->willReturn(4);
//	  $query_placeholder = $query_placeholder->reveal();
//
//	  $condition = $connection->condition('AND');
//	  $condition->condition($field_name, 'value');
//	  $condition->compile($connection, $query_placeholder);
//
//	  $this->assertEquals($expected, $condition->__toString());
//	  $this->assertEquals([':db_condition_placeholder_0' => 'value'], $condition->arguments());
//	}
func ConditionTest_testSimpleCondition(t *testing.T, a testkit.Args) {
	connection := prophesizedConnection{operators: map[string]*db.Operator{"=": {Operator: "="}}}
	ph := &counterPlaceholder{}
	condition := db.NewCondition("AND")
	_, err := condition.Condition(a.Str(1), "value", "")
	assert.NoError(t, err)
	assert.NoError(t, condition.Compile(connection, ph))
	assert.Equal(t, a.Str(0), condition.String())
	assert.Same(t, phparray.Of(":db_condition_placeholder_0", "value"), condition.Arguments())
}

// ConditionTest_testCompileWithKnownOperators ports:
//
//	#[DataProvider('dataProviderTestCompileWithKnownOperators')]
//	public function testCompileWithKnownOperators($expected, $field, $value, $operator, $expected_arguments = NULL): void {
//	  $connection = $this->prophesize(Connection::class);
//	  $connection->escapeField(Argument::any())->will(function ($args) {
//	    return preg_replace('/[^A-Za-z0-9_.]+/', '', $args[0]);
//	  });
//	  $connection->mapConditionOperator(Argument::any())->willReturn(NULL);
//	  $connection->condition('AND')->willReturn(new Condition('AND'));
//	  $connection = $connection->reveal();
//
//	  $query_placeholder = $this->prophesize(PlaceholderInterface::class);
//
//	  $counter = 0;
//	  $query_placeholder->nextPlaceholder()->will(function () use (&$counter) {
//	    return $counter++;
//	  });
//	  $query_placeholder->uniqueIdentifier()->willReturn(4);
//	  $query_placeholder = $query_placeholder->reveal();
//
//	  $condition = $connection->condition('AND');
//	  $condition->condition($field, $value, $operator);
//	  $condition->compile($connection, $query_placeholder);
//
//	  $this->assertEquals($expected, $condition->__toString());
//	  if (isset($expected_arguments)) {
//	    $this->assertEquals($expected_arguments, $condition->arguments());
//	  }
//	}
func ConditionTest_testCompileWithKnownOperators(t *testing.T, a testkit.Args) {
	connection := prophesizedConnection{}
	ph := &counterPlaceholder{}
	condition := db.NewCondition("AND")
	_, err := condition.Condition(a.Str(1), providerValue(a[2]), a.Str(3))
	assert.NoError(t, err)
	assert.NoError(t, condition.Compile(connection, ph))
	assert.Equal(t, a.Str(0), condition.String())
	if a.Has(4) && a[4] != nil {
		assert.Same(t, providerArguments(a[4]), condition.Arguments())
	}
}

// ConditionTest_testCompileWithSqlInjectionForOperator ports:
//
//	#[DataProvider('providerTestCompileWithSqlInjectionForOperator')]
//	public function testCompileWithSqlInjectionForOperator($operator): void {
//	  $connection = $this->prophesize(Connection::class);
//	  $connection->escapeField(Argument::any())->will(function ($args) {
//	    return preg_replace('/[^A-Za-z0-9_.]+/', '', $args[0]);
//	  });
//	  $connection->mapConditionOperator(Argument::any())->willReturn(NULL);
//	  $connection->condition('AND')->willReturn(new Condition('AND'));
//	  $connection = $connection->reveal();
//
//	  $query_placeholder = $this->prophesize(PlaceholderInterface::class);
//
//	  $counter = 0;
//	  $query_placeholder->nextPlaceholder()->will(function () use (&$counter) {
//	    return $counter++;
//	  });
//	  $query_placeholder->uniqueIdentifier()->willReturn(4);
//	  $query_placeholder = $query_placeholder->reveal();
//
//	  $condition = $connection->condition('AND');
//	  $condition->condition('name', 'value', $operator);
//	  $this->expectException(InvalidQueryException::class);
//	  $this->expectExceptionMessage('Invalid characters in query operator:');
//	  $condition->compile($connection, $query_placeholder);
//	}
func ConditionTest_testCompileWithSqlInjectionForOperator(t *testing.T, a testkit.Args) {
	connection := prophesizedConnection{}
	ph := &counterPlaceholder{}
	condition := db.NewCondition("AND")
	_, err := condition.Condition("name", "value", a.Str(0))
	assert.NoError(t, err)
	err = condition.Compile(connection, ph)
	if assert.ErrorIs(t, err, db.ErrInvalidQuery) {
		assert.True(t, len(err.Error()) >= 37 && err.Error()[:37] == "Invalid characters in query operator:", err.Error())
	}
}

// ConditionTest_testContribCondition ports:
//
//	public function testContribCondition(): void {
//	  $connection = new StubConnection($this->createMock(StubPDO::class), [
//	    'namespace' => 'Drupal\mock\Driver\Database\mock',
//	    'prefix' => '',
//	  ]);
//	  $condition = $connection->condition('AND');
//	  $this->assertSame(StubCondition::class, get_class($condition));
//	}
func ConditionTest_testContribCondition(t *testing.T) {
	// replace: PHP lets a driver subclass Condition (StubCondition). Go has no subclassing;
	// a driver changes how conditions compile through its MapConditionOperator, as pgsql
	// maps LIKE to ILIKE.
	connection := prophesizedConnection{operators: map[string]*db.Operator{"LIKE": {Operator: "ILIKE", Postfix: ` ESCAPE '\\'`}}}
	condition := db.NewCondition("AND")
	_, _ = condition.Condition("name", "%a%", "LIKE")
	assert.NoError(t, condition.Compile(connection, &counterPlaceholder{}))
	assert.Equal(t, `name ILIKE :db_condition_placeholder_0 ESCAPE '\\'`, condition.String())
}
