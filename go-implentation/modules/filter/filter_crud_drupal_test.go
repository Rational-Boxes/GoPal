// Ported from Drupal 11.4.14 core/modules/filter/tests/src/Kernel/FilterCrudTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filter_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FilterCrudTest_testTextFormatCrud ports:
//
//	public function testTextFormatCrud(): void {
//	  // Add a text format with minimum data only.
//	  $format = FilterFormat::create([
//	    'format' => 'empty_format',
//	    'name' => 'Empty format',
//	  ]);
//	  $format->save();
//	  $this->verifyTextFormat($format);
//
//	  // Add another text format specifying all possible properties.
//	  $format = FilterFormat::create([
//	    'format' => 'custom_format',
//	    'name' => 'Custom format',
//	  ]);
//	  $format->setFilterConfig('filter_url', [
//	    'status' => 1,
//	    'settings' => [
//	      'filter_url_length' => 30,
//	    ],
//	  ]);
//	  $format->save();
//	  $this->verifyTextFormat($format);
//
//	  // Alter some text format properties and save again.
//	  $format->set('name', 'Altered format');
//	  $format->setFilterConfig('filter_url', [
//	    'status' => 0,
//	  ]);
//	  $format->setFilterConfig('filter_autop', [
//	    'status' => 1,
//	  ]);
//	  $format->save();
//	  $this->verifyTextFormat($format);
//
//	  // Add a filter_test_replace  filter and save again.
//	  $format->setFilterConfig('filter_test_replace', [
//	    'status' => 1,
//	  ]);
//	  $format->save();
//	  $this->verifyTextFormat($format);
//
//	  // Disable the text format.
//	  $format->disable()->save();
//
//	  $formats = \Drupal::service(FilterFormatRepositoryInterface::class)->getAllFormats();
//	  $this->assertTrue(!isset($formats[$format->id()]), 'Disabled text format no longer exists.');
//	}
func FilterCrudTest_testTextFormatCrud(t *testing.T) {
	ctx := kernel.Ctx
	// Add a text format with minimum data only.
	format := kernel.CreateFormat(phparray.Of("format", "empty_format", "name", "Empty format"))
	_, err := format.Save(ctx)
	assert.NoError(t, err)
	verifyTextFormat(t, format)

	// Add another text format specifying all possible properties.
	format = kernel.CreateFormat(phparray.Of("format", "custom_format", "name", "Custom format"))
	_, err = format.SetFilterConfig("filter_url", phparray.Of("status", int64(1), "settings", phparray.Of("filter_url_length", int64(30))))
	assert.NoError(t, err)
	_, err = format.Save(ctx)
	assert.NoError(t, err)
	verifyTextFormat(t, format)

	// Alter some text format properties and save again.
	format.Set("name", "Altered format")
	_, err = format.SetFilterConfig("filter_url", phparray.Of("status", int64(0)))
	assert.NoError(t, err)
	_, err = format.SetFilterConfig("filter_autop", phparray.Of("status", int64(1)))
	assert.NoError(t, err)
	_, err = format.Save(ctx)
	assert.NoError(t, err)
	verifyTextFormat(t, format)

	// Add a filter_test_replace  filter and save again.
	_, err = format.SetFilterConfig("filter_test_replace", phparray.Of("status", int64(1)))
	assert.NoError(t, err)
	_, err = format.Save(ctx)
	assert.NoError(t, err)
	verifyTextFormat(t, format)

	// Disable the text format.
	_, err = format.DisableCtx(ctx)
	assert.NoError(t, err)
	_, err = format.Save(ctx)
	assert.NoError(t, err)

	kernel.FormatRepository.Reset()
	formats, err := kernel.FormatRepository.AllFormats(ctx)
	assert.NoError(t, err)
	for _, f := range formats {
		assert.True(t, f.FormatID() != format.FormatID(), "Disabled text format no longer exists.")
	}
}

// FilterCrudTest_testDisableFallbackFormat ports:
//
//	public function testDisableFallbackFormat(): void {
//	  $this->installConfig(['filter']);
//	  $message = '\LogicException with message "The fallback text format \'plain_text\' cannot be disabled." was thrown.';
//	  try {
//	    FilterFormat::load('plain_text')->disable();
//	    $this->fail($message);
//	  }
//	  catch (\LogicException $e) {
//	    $this->assertSame("The fallback text format 'plain_text' cannot be disabled.", $e->getMessage(), $message);
//	  }
//	}
func FilterCrudTest_testDisableFallbackFormat(t *testing.T) {
	kernel.InstallConfig("filter")
	message := `\LogicException with message "The fallback text format 'plain_text' cannot be disabled." was thrown.`
	_, err := kernel.LoadFormat("plain_text").DisableCtx(kernel.Ctx)
	if assert.ErrorIs(t, err, entity.ErrLogic, message) {
		assert.Same(t, "The fallback text format 'plain_text' cannot be disabled.", errorMessage(err), message)
	}
}

// verifyTextFormat ports:
//
//	public function verifyTextFormat($format): void {
//	  $default_langcode = \Drupal::languageManager()->getDefaultLanguage()->getId();
//
//	  // Verify the loaded filter has all properties.
//	  $filter_format = FilterFormat::load($format->id());
//	  $format_label = $format->label();
//	  $this->assertEquals($format->id(), $filter_format->id(), "filter_format_load: Proper format id for text format $format_label.");
//	  $this->assertEquals($format->label(), $filter_format->label(), "filter_format_load: Proper title for text format $format_label.");
//	  $this->assertEquals($format->get('weight'), $filter_format->get('weight'), "filter_format_load: Proper weight for text format $format_label.");
//	  // Check that the filter was created in site default language.
//	  $this->assertEquals($default_langcode, $format->language()->getId(), "filter_format_load: Proper language code for text format $format_label.");
//
//	  // Verify the permission exists and has the correct dependencies.
//	  $permissions = \Drupal::service('user.permissions')->getPermissions();
//	  $this->assertTrue(isset($permissions[$format->getPermissionName()]));
//	  $this->assertEquals(['config' => [$format->getConfigDependencyName()]], $permissions[$format->getPermissionName()]['dependencies']);
//	}
func verifyTextFormat(t *testing.T, format *filter.FilterFormat) {
	t.Helper()
	ctx := kernel.Ctx
	defaultLangcode := kernel.Languages.DefaultLanguage().ID()

	// Verify the loaded filter has all properties.
	filterFormat := kernel.LoadFormat(format.FormatID())
	label := phparray.ScalarString(format.Label())
	assert.Equal(t, format.ID(), filterFormat.ID(), "filter_format_load: Proper format id for text format "+label+".")
	assert.Equal(t, label, phparray.ScalarString(filterFormat.Label()), "filter_format_load: Proper title for text format "+label+".")
	assert.Equal(t, phparray.ToInt(format.Get("weight")), phparray.ToInt(filterFormat.Get("weight")), "filter_format_load: Proper weight for text format "+label+".")
	// Check that the filter was created in site default language.
	assert.Equal(t, defaultLangcode, format.Language().ID(), "filter_format_load: Proper language code for text format "+label+".")

	// Verify the permission exists and has the correct dependencies.
	// adapt: user.permissions is not in the kernel; the filter module's
	// permission_callbacks (FilterPermissions::permissions()) is what it would collect for
	// text formats.
	permissions, err := filter.Permissions(ctx, kernel.EntityTypes, nil)
	assert.NoError(t, err)
	name, err := format.PermissionName(ctx)
	assert.NoError(t, err)
	if assert.True(t, permissions.Has(name)) {
		deps := permissions.Value(name).(*phparray.Array).Value("dependencies")
		assert.True(t, phparray.Of("config", phparray.List(format.ConfigDependencyName())).Equal(deps))
	}
}
