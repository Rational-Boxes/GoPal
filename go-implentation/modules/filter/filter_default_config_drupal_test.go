// Ported from Drupal 11.4.14 core/modules/filter/tests/src/Kernel/FilterDefaultConfigTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filter_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FilterDefaultConfigTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Drupal\filter\FilterPermissions::permissions() builds a URL to output
//	  // a link in the description.
//
//	  $this->installEntitySchema('user');
//
//	  // Install filter_test module, which ships with custom default format.
//	  $this->installConfig(['user', 'filter_test']);
//	}
func FilterDefaultConfigTest_setUp(t *testing.T) {
	KernelTestBase_setUp(t) // parent::setUp()
	// adapt: installEntitySchema('user') is not needed (FilterPermissions::permissions()
	// builds the URL without routing here).
	// Install filter_test module, which ships with custom default format.
	kernel.InstallConfig("user", "filter_test")
}

// FilterDefaultConfigTest_testInstallation ports:
//
//	public function testInstallation(): void {
//	  // Verify that the format was installed correctly.
//	  $format = FilterFormat::load('filter_test');
//	  $this->assertTrue((bool) $format);
//	  $this->assertEquals('filter_test', $format->id());
//	  $this->assertEquals('Test format', $format->label());
//	  $this->assertEquals(2, $format->get('weight'));
//
//	  // Verify that format default property values have been added/injected.
//	  $this->assertNotEmpty($format->uuid());
//
//	  // Verify that the loaded format does not contain any roles.
//	  $this->assertNull($format->get('roles'));
//	  // Verify that the defined roles in the default config have been processed.
//	  $this->assertEquals([
//	    RoleInterface::ANONYMOUS_ID,
//	    RoleInterface::AUTHENTICATED_ID,
//	  ], array_keys($format->getRoles()));
//
//	  // Verify enabled filters.
//	  $filters = $format->get('filters');
//	  $this->assertEquals(1, $filters['filter_html_escape']['status']);
//	  $this->assertEquals(-10, $filters['filter_html_escape']['weight']);
//	  $this->assertEquals('filter', $filters['filter_html_escape']['provider']);
//	  $this->assertEquals([], $filters['filter_html_escape']['settings']);
//	  $this->assertEquals(1, $filters['filter_autop']['status']);
//	  $this->assertEquals(0, $filters['filter_autop']['weight']);
//	  $this->assertEquals('filter', $filters['filter_autop']['provider']);
//	  $this->assertEquals([], $filters['filter_autop']['settings']);
//	  $this->assertEquals(1, $filters['filter_url']['status']);
//	  $this->assertEquals(0, $filters['filter_url']['weight']);
//	  $this->assertEquals('filter', $filters['filter_url']['provider']);
//	  $this->assertEquals(['filter_url_length' => 72], $filters['filter_url']['settings']);
//	}
func FilterDefaultConfigTest_testInstallation(t *testing.T) {
	ctx := kernel.Ctx
	// Verify that the format was installed correctly.
	format := kernel.LoadFormat("filter_test")
	if !assert.True(t, format != nil) {
		return
	}
	assert.Equal[any](t, "filter_test", format.ID())
	assert.Equal(t, "Test format", phparray.ScalarString(format.Label()))
	assert.Equal(t, int64(2), phparray.ToInt(format.Get("weight")))

	// Verify that format default property values have been added/injected.
	assert.True(t, format.UUID() != "")

	// Verify that the loaded format does not contain any roles.
	assert.Nil(t, format.Get("roles"))
	// Verify that the defined roles in the default config have been processed.
	roles, err := format.Roles(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"anonymous", "authenticated"}, keys(roles))

	// Verify enabled filters.
	filters := format.Get("filters").(*phparray.Array)
	f := func(id, key string) any { return filters.Value(id).(*phparray.Array).Value(key) }
	assert.Equal(t, int64(1), phparray.ToInt(f("filter_html_escape", "status")))
	assert.Equal(t, int64(-10), phparray.ToInt(f("filter_html_escape", "weight")))
	assert.Equal[any](t, "filter", f("filter_html_escape", "provider"))
	assert.Equal(t, 0, f("filter_html_escape", "settings").(*phparray.Array).Len())
	assert.Equal(t, int64(1), phparray.ToInt(f("filter_autop", "status")))
	assert.Equal(t, int64(0), phparray.ToInt(f("filter_autop", "weight")))
	assert.Equal[any](t, "filter", f("filter_autop", "provider"))
	assert.Equal(t, 0, f("filter_autop", "settings").(*phparray.Array).Len())
	assert.Equal(t, int64(1), phparray.ToInt(f("filter_url", "status")))
	assert.Equal(t, int64(0), phparray.ToInt(f("filter_url", "weight")))
	assert.Equal[any](t, "filter", f("filter_url", "provider"))
	assert.True(t, phparray.Of("filter_url_length", int64(72)).Equal(f("filter_url", "settings")))
}

// FilterDefaultConfigTest_testUpdateRoles ports:
//
//	public function testUpdateRoles(): void {
//	  // Verify role permissions declared in default config.
//	  $format = FilterFormat::load('filter_test');
//	  $this->assertEquals([
//	    RoleInterface::ANONYMOUS_ID,
//	    RoleInterface::AUTHENTICATED_ID,
//	  ], array_keys($format->getRoles()));
//
//	  // Attempt to change roles.
//	  $format->set('roles', [
//	    RoleInterface::AUTHENTICATED_ID,
//	  ]);
//	  $format->save();
//
//	  // Verify that roles have not been updated.
//	  $format = FilterFormat::load('filter_test');
//	  $this->assertEquals([
//	    RoleInterface::ANONYMOUS_ID,
//	    RoleInterface::AUTHENTICATED_ID,
//	  ], array_keys($format->getRoles()));
//	}
func FilterDefaultConfigTest_testUpdateRoles(t *testing.T) {
	ctx := kernel.Ctx
	// Verify role permissions declared in default config.
	format := kernel.LoadFormat("filter_test")
	roles, err := format.Roles(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"anonymous", "authenticated"}, keys(roles))

	// Attempt to change roles.
	format.Set("roles", phparray.List("authenticated"))
	_, err = format.Save(ctx)
	assert.NoError(t, err)

	// Verify that roles have not been updated.
	format = kernel.LoadFormat("filter_test")
	roles, err = format.Roles(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"anonymous", "authenticated"}, keys(roles))
}
