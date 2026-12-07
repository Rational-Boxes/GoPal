// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Menu/MenuTreeParametersTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package menu_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MenuTreeParametersTest_testSetMinDepth ports:
//
//	#[DataProvider('providerTestSetMinDepth')]
//	public function testSetMinDepth($min_depth, $expected): void {
//	  $parameters = new MenuTreeParameters();
//	  $parameters->setMinDepth($min_depth);
//	  $this->assertEquals($expected, $parameters->minDepth);
//	}
func MenuTreeParametersTest_testSetMinDepth(t *testing.T, a testkit.Args) {
	parameters := menu.NewMenuTreeParameters()
	parameters.SetMinDepth(a.Get(0, nil))
	assert.Equal(t, a.Int(1), *parameters.MinDepth)
}

// MenuTreeParametersTest_testAddExpanded ports:
//
//	public function testAddExpanded(): void {
//	  $parameters = new MenuTreeParameters();
//
//	  // Verify default value.
//	  $this->assertEquals([], $parameters->expandedParents);
//
//	  // Add actual menu link plugin IDs to be expanded.
//	  $parameters->addExpandedParents(['foo', 'bar', 'baz']);
//	  $this->assertEquals(['foo', 'bar', 'baz'], $parameters->expandedParents);
//
//	  // Add additional menu link plugin IDs; they should be merged, not replacing
//	  // the old ones.
//	  $parameters->addExpandedParents(['qux', 'foobar']);
//	  $this->assertEquals(['foo', 'bar', 'baz', 'qux', 'foobar'], $parameters->expandedParents);
//
//	  // Add pre-existing menu link plugin IDs; they should not be added again;
//	  // this is a set.
//	  $parameters->addExpandedParents(['bar', 'foobar']);
//	  $this->assertEquals(['foo', 'bar', 'baz', 'qux', 'foobar'], $parameters->expandedParents);
//	}
func MenuTreeParametersTest_testAddExpanded(t *testing.T) {
	parameters := menu.NewMenuTreeParameters()

	// Verify default value.
	assert.Equal(t, []string{}, parameters.ExpandedParents)

	// Add actual menu link plugin IDs to be expanded.
	parameters.AddExpandedParents([]string{"foo", "bar", "baz"})
	assert.Equal(t, []string{"foo", "bar", "baz"}, parameters.ExpandedParents)

	// Add additional menu link plugin IDs; they should be merged, not replacing the old
	// ones.
	parameters.AddExpandedParents([]string{"qux", "foobar"})
	assert.Equal(t, []string{"foo", "bar", "baz", "qux", "foobar"}, parameters.ExpandedParents)

	// Add pre-existing menu link plugin IDs; they should not be added again; this is a set.
	parameters.AddExpandedParents([]string{"bar", "foobar"})
	assert.Equal(t, []string{"foo", "bar", "baz", "qux", "foobar"}, parameters.ExpandedParents)
}

// MenuTreeParametersTest_testAddCondition ports:
//
//	public function testAddCondition(): void {
//	  $parameters = new MenuTreeParameters();
//
//	  // Verify default value.
//	  $this->assertEquals([], $parameters->conditions);
//
//	  // Add a condition.
//	  $parameters->addCondition('expanded', 1);
//	  $this->assertEquals(['expanded' => 1], $parameters->conditions);
//
//	  // Add another condition.
//	  $parameters->addCondition('has_children', 0);
//	  $this->assertEquals(['expanded' => 1, 'has_children' => 0], $parameters->conditions);
//
//	  // Add a condition with an operator.
//	  $parameters->addCondition('provider', ['module1', 'module2'], 'IN');
//	  $this->assertEquals(['expanded' => 1, 'has_children' => 0, 'provider' => [['module1', 'module2'], 'IN']], $parameters->conditions);
//
//	  // Add another condition with an operator.
//	  $parameters->addCondition('id', 1337, '<');
//	  $this->assertEquals([
//	    'expanded' => 1,
//	    'has_children' => 0,
//	    'provider' => [['module1', 'module2'], 'IN'],
//	    'id' => [1337, '<'],
//	  ], $parameters->conditions);
//
//	  // It's impossible to add two conditions on the same field; in that case,
//	  // the old condition will be overwritten.
//	  $parameters->addCondition('provider', 'other_module');
//	  $this->assertEquals(['expanded' => 1, 'has_children' => 0, 'provider' => 'other_module', 'id' => [1337, '<']], $parameters->conditions);
//	}
func MenuTreeParametersTest_testAddCondition(t *testing.T) {
	parameters := menu.NewMenuTreeParameters()

	// Verify default value.
	assert.Equal(t, phparray.New(), parameters.Conditions)

	// Add a condition.
	parameters.AddCondition("expanded", int64(1), "")
	assert.Equal(t, phparray.Of("expanded", int64(1)), parameters.Conditions)

	// Add another condition.
	parameters.AddCondition("has_children", int64(0), "")
	assert.Equal(t, phparray.Of("expanded", int64(1), "has_children", int64(0)), parameters.Conditions)

	// Add a condition with an operator.
	parameters.AddCondition("provider", phparray.List("module1", "module2"), "IN")
	assert.Equal(t, phparray.Of("expanded", int64(1), "has_children", int64(0), "provider", phparray.List(phparray.List("module1", "module2"), "IN")), parameters.Conditions)

	// Add another condition with an operator.
	parameters.AddCondition("id", int64(1337), "<")
	assert.Equal(t, phparray.Of(
		"expanded", int64(1),
		"has_children", int64(0),
		"provider", phparray.List(phparray.List("module1", "module2"), "IN"),
		"id", phparray.List(int64(1337), "<"),
	), parameters.Conditions)

	// It's impossible to add two conditions on the same field; in that case, the old
	// condition will be overwritten.
	parameters.AddCondition("provider", "other_module", "")
	assert.Equal(t, phparray.Of("expanded", int64(1), "has_children", int64(0), "provider", "other_module", "id", phparray.List(int64(1337), "<")), parameters.Conditions)
}

// MenuTreeParametersTest_testOnlyEnabledLinks ports:
//
//	public function testOnlyEnabledLinks(): void {
//	  $parameters = new MenuTreeParameters();
//	  $parameters->onlyEnabledLinks();
//	  $this->assertEquals(1, $parameters->conditions['enabled']);
//	}
func MenuTreeParametersTest_testOnlyEnabledLinks(t *testing.T) {
	parameters := menu.NewMenuTreeParameters()
	parameters.OnlyEnabledLinks()
	assert.Equal(t, int64(1), phparray.ToInt(parameters.Conditions.Value("enabled")))
}

// MenuTreeParametersTest_testSetTopLevelOnly ports:
//
//	public function testSetTopLevelOnly(): void {
//	  $parameters = new MenuTreeParameters();
//	  $parameters->setTopLevelOnly();
//	  $this->assertEquals(1, $parameters->maxDepth);
//	}
func MenuTreeParametersTest_testSetTopLevelOnly(t *testing.T) {
	parameters := menu.NewMenuTreeParameters()
	parameters.SetTopLevelOnly()
	assert.Equal(t, int64(1), *parameters.MaxDepth)
}

// MenuTreeParametersTest_testExcludeRoot ports:
//
//	public function testExcludeRoot(): void {
//	  $parameters = new MenuTreeParameters();
//	  $parameters->excludeRoot();
//	  $this->assertEquals(1, $parameters->minDepth);
//	}
func MenuTreeParametersTest_testExcludeRoot(t *testing.T) {
	parameters := menu.NewMenuTreeParameters()
	parameters.ExcludeRoot()
	assert.Equal(t, int64(1), *parameters.MinDepth)
}

// MenuTreeParametersTest_testSerialize ports:
//
//	public function testSerialize(): void {
//	  $parameters = new MenuTreeParameters();
//	  $parameters->setRoot(1);
//	  $parameters->setMinDepth('2');
//	  $parameters->setMaxDepth('9');
//	  $parameters->addExpandedParents(['', 'foo']);
//	  $parameters->setActiveTrail(['', 'bar']);
//
//	  $after_serialize = unserialize(serialize($parameters));
//	  $this->assertSame('1', $after_serialize->root);
//	  $this->assertSame(2, $after_serialize->minDepth);
//	  $this->assertSame(9, $after_serialize->maxDepth);
//	  $this->assertSame(['', 'foo'], $after_serialize->expandedParents);
//	  $this->assertSame(['bar'], $after_serialize->activeTrail);
//	}
func MenuTreeParametersTest_testSerialize(t *testing.T) {
	parameters := menu.NewMenuTreeParameters()
	parameters.SetRoot(int64(1))
	parameters.SetMinDepth("2")
	parameters.SetMaxDepth("9")
	parameters.AddExpandedParents([]string{"", "foo"})
	parameters.SetActiveTrail([]string{"", "bar"})

	serialized, err := parameters.Serialize()
	if !assert.NoError(t, err) {
		return
	}
	afterSerialize, err := menu.UnserializeMenuTreeParameters(serialized)
	if !assert.NoError(t, err) {
		return
	}
	// adapt: Root is a Go string; PHP's assertSame('1', ...) checks the (string) cast.
	assert.Same(t, "1", afterSerialize.Root)
	assert.Same(t, int64(2), *afterSerialize.MinDepth)
	assert.Same(t, int64(9), *afterSerialize.MaxDepth)
	assert.Same(t, []string{"", "foo"}, afterSerialize.ExpandedParents)
	assert.Same(t, []string{"bar"}, afterSerialize.ActiveTrail)
}
