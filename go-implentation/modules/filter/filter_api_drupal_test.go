// Ported from Drupal 11.4.14 core/modules/filter/tests/src/Kernel/FilterAPITest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filter_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FilterAPITest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->installConfig(['system', 'filter', 'filter_test']);
//	}
func FilterAPITest_setUp(t *testing.T) {
	KernelTestBase_setUp(t) // parent::setUp()
	kernel.InstallConfig("system", "filter", "filter_test")
}

// FilterAPITest_testFormatFilterOrder ports:
//
//	public function testFormatFilterOrder(): void {
//	  // Create crazy HTML format.
//	  $crazy_format = FilterFormat::create([
//	    'format' => 'crazy',
//	    'name' => 'Crazy',
//	    'weight' => 1,
//	    'filters' => [
//	      'filter_html_escape' => [
//	        'weight' => 10,
//	        'status' => 1,
//	      ],
//	      'filter_html' => [
//	        'weight' => -10,
//	        'status' => 1,
//	        'settings' => [
//	          'allowed_html' => '<p>',
//	        ],
//	      ],
//	    ],
//	  ]);
//	  $crazy_format->save();
//
//	  $text = "<p>Llamas are <not> awesome!</p>";
//	  $expected_filtered_text = "&lt;p&gt;Llamas are  awesome!&lt;/p&gt;";
//
//	  $this->assertEquals($expected_filtered_text, $this->processText($text, 'crazy'), 'Filters applied in correct order.');
//	}
func FilterAPITest_testFormatFilterOrder(t *testing.T) {
	// Create crazy HTML format.
	crazyFormat := kernel.CreateFormat(phparray.Of(
		"format", "crazy",
		"name", "Crazy",
		"weight", int64(1),
		"filters", phparray.Of(
			"filter_html_escape", phparray.Of("weight", int64(10), "status", int64(1)),
			"filter_html", phparray.Of("weight", int64(-10), "status", int64(1), "settings", phparray.Of("allowed_html", "<p>")),
		),
	))
	_, err := crazyFormat.Save(kernel.Ctx)
	assert.NoError(t, err)

	text := "<p>Llamas are <not> awesome!</p>"
	expectedFilteredText := "&lt;p&gt;Llamas are  awesome!&lt;/p&gt;"
	assert.Equal(t, expectedFilteredText, processText(t, text, "crazy", "", nil), "Filters applied in correct order.")
}

// FilterAPITest_testFormatFilterSubset ports:
//
//	public function testFormatFilterSubset(): void {
//	  $text = "Text with <marquee>evil content and</marquee> a URL: https://www.drupal.org!";
//	  $expected_filtered_text = "Text with evil content and a URL: <a href=\"https://www.drupal.org\">https://www.drupal.org</a>!";
//	  $expected_filter_text_without_html_generators = "Text with evil content and a URL: https://www.drupal.org!";
//
//	  $actual_filtered_text = $this->processText($text, 'filtered_html');
//	  $this->assertSame($expected_filtered_text, (string) $actual_filtered_text, 'Expected filter result.');
//
//	  $actual_filtered_text_without_html_generators = $this->processText($text, 'filtered_html', filterTypesToSkip: [FilterInterface::TYPE_MARKUP_LANGUAGE]);
//	  $this->assertSame($expected_filter_text_without_html_generators, (string) $actual_filtered_text_without_html_generators, 'Expected filter result when skipping FilterInterface::TYPE_MARKUP_LANGUAGE filters.');
//	  // Related to @see FilterSecurityTest.php/testSkipSecurityFilters(), but
//	  // this check focuses on the ability to filter multiple filter types at
//	  // once. Drupal core only ships with these two types of filters, so this is
//	  // the most extensive test possible.
//	  $actual_filtered_text_without_html_generators = $this->processText($text, 'filtered_html', filterTypesToSkip: [
//	    FilterInterface::TYPE_HTML_RESTRICTOR,
//	    FilterInterface::TYPE_MARKUP_LANGUAGE,
//	  ]);
//	  $this->assertSame($expected_filter_text_without_html_generators, (string) $actual_filtered_text_without_html_generators, 'Expected filter result when skipping FilterInterface::TYPE_MARKUP_LANGUAGE filters, even when trying to disable filters of the FilterInterface::TYPE_HTML_RESTRICTOR type.');
//	}
func FilterAPITest_testFormatFilterSubset(t *testing.T) {
	text := "Text with <marquee>evil content and</marquee> a URL: https://www.drupal.org!"
	expectedFilteredText := "Text with evil content and a URL: <a href=\"https://www.drupal.org\">https://www.drupal.org</a>!"
	expectedFilterTextWithoutHTMLGenerators := "Text with evil content and a URL: https://www.drupal.org!"

	assert.Same(t, expectedFilteredText, processText(t, text, "filtered_html", "", nil), "Expected filter result.")
	assert.Same(t, expectedFilterTextWithoutHTMLGenerators, processText(t, text, "filtered_html", "", []int{filter.TypeMarkupLanguage}), "Expected filter result when skipping FilterInterface::TYPE_MARKUP_LANGUAGE filters.")
	// Related to FilterSecurityTest::testSkipSecurityFilters(), but this check focuses on
	// the ability to filter multiple filter types at once.
	assert.Same(t, expectedFilterTextWithoutHTMLGenerators, processText(t, text, "filtered_html", "", []int{filter.TypeHTMLRestrictor, filter.TypeMarkupLanguage}), "Expected filter result when skipping FilterInterface::TYPE_MARKUP_LANGUAGE filters, even when trying to disable filters of the FilterInterface::TYPE_HTML_RESTRICTOR type.")
}

// FilterAPITest_testFilterFormatAPI ports:
//
//	public function testFilterFormatAPI(): void {
//	  // Test on filtered_html.
//	  $filtered_html_format = FilterFormat::load('filtered_html');
//	  $this->assertSame(
//	    $filtered_html_format->getHtmlRestrictions(),
//	    [
//	      'allowed' => [
//	        'p' => FALSE,
//	        'br' => FALSE,
//	        'strong' => FALSE,
//	        'a' => ['href' => TRUE, 'hreflang' => TRUE],
//	        '*' => ['style' => FALSE, 'on*' => FALSE, 'lang' => TRUE, 'dir' => ['ltr' => TRUE, 'rtl' => TRUE]],
//	      ],
//	    ],
//	    'FilterFormatInterface::getHtmlRestrictions() works as expected for the filtered_html format.'
//	  );
//	  $this->assertSame(
//	    $filtered_html_format->getFilterTypes(),
//	    [FilterInterface::TYPE_HTML_RESTRICTOR, FilterInterface::TYPE_MARKUP_LANGUAGE],
//	    'FilterFormatInterface::getFilterTypes() works as expected for the filtered_html format.'
//	  );
//
//	  // Test on full_html.
//	  $full_html_format = FilterFormat::load('full_html');
//	  $this->assertSame(
//	    $full_html_format->getHtmlRestrictions(),
//	    // Every tag is allowed.
//	    FALSE,
//	    'FilterFormatInterface::getHtmlRestrictions() works as expected for the full_html format.'
//	  );
//	  $this->assertSame(
//	    $full_html_format->getFilterTypes(),
//	    [],
//	    'FilterFormatInterface::getFilterTypes() works as expected for the full_html format.'
//	  );
//
//	  // Test on stupid_filtered_html, where nothing is allowed.
//	  $stupid_filtered_html_format = FilterFormat::create([
//	    'format' => 'stupid_filtered_html',
//	    'name' => 'Stupid Filtered HTML',
//	    'filters' => [
//	      'filter_html' => [
//	        'status' => 1,
//	        'settings' => [
//	          // Nothing is allowed.
//	          'allowed_html' => '',
//	        ],
//	      ],
//	    ],
//	  ]);
//	  $stupid_filtered_html_format->save();
//	  $this->assertSame(
//	    $stupid_filtered_html_format->getHtmlRestrictions(),
//	    [
//	      'allowed' => [
//	        '*' => ['style' => FALSE, 'on*' => FALSE, 'lang' => TRUE, 'dir' => ['ltr' => TRUE, 'rtl' => TRUE]],
//	      ],
//	    ],
//	    'FilterFormatInterface::getHtmlRestrictions() works as expected for the stupid_filtered_html format.'
//	  );
//	  $this->assertSame(
//	    $stupid_filtered_html_format->getFilterTypes(),
//	    [FilterInterface::TYPE_HTML_RESTRICTOR],
//	    'FilterFormatInterface::getFilterTypes() works as expected for the stupid_filtered_html format.'
//	  );
//
//	  // Test on very_restricted_html, where there's two different filters of the
//	  // FilterInterface::TYPE_HTML_RESTRICTOR type, each restricting in different
//	  // ways.
//	  $very_restricted_html_format = FilterFormat::create([
//	    'format' => 'very_restricted_html',
//	    'name' => 'Very Restricted HTML',
//	    'filters' => [
//	      'filter_html' => [
//	        'status' => 1,
//	        'settings' => [
//	          'allowed_html' => '<p> <br> <a href> <strong>',
//	        ],
//	      ],
//	      'filter_test_restrict_tags_and_attributes' => [
//	        'status' => 1,
//	        'settings' => [
//	          'restrictions' => [
//	            'allowed' => [
//	              'p' => TRUE,
//	              'br' => FALSE,
//	              'a' => ['href' => TRUE],
//	              'em' => TRUE,
//	            ],
//	          ],
//	        ],
//	      ],
//	    ],
//	  ]);
//	  $very_restricted_html_format->save();
//	  $this->assertSame(
//	    $very_restricted_html_format->getHtmlRestrictions(),
//	    [
//	      'allowed' => [
//	        'p' => FALSE,
//	        'br' => FALSE,
//	        'a' => ['href' => TRUE],
//	        '*' => ['style' => FALSE, 'on*' => FALSE, 'lang' => TRUE, 'dir' => ['ltr' => TRUE, 'rtl' => TRUE]],
//	      ],
//	    ],
//	    'FilterFormatInterface::getHtmlRestrictions() works as expected for the very_restricted_html format.'
//	  );
//	  $this->assertSame(
//	    $very_restricted_html_format->getFilterTypes(),
//	    [FilterInterface::TYPE_HTML_RESTRICTOR],
//	    'FilterFormatInterface::getFilterTypes() works as expected for the very_restricted_html format.'
//	  );
//
//	  // Test on nonsensical_restricted_html, where the allowed attribute values
//	  // contain asterisks, which do not have any meaning, but which we also
//	  // cannot prevent because configuration can be modified outside of forms.
//	  $nonsensical_restricted_html = FilterFormat::create([
//	    'format' => 'nonsensical_restricted_html',
//	    'name' => 'Nonsensical Restricted HTML',
//	    'filters' => [
//	      'filter_html' => [
//	        'status' => 1,
//	        'settings' => [
//	          'allowed_html' => '<a> <b class> <c class="*"> <d class="foo bar-* *"> <e *>',
//	        ],
//	      ],
//	    ],
//	  ]);
//	  $nonsensical_restricted_html->save();
//	  $this->assertSame(
//	    $nonsensical_restricted_html->getHtmlRestrictions(),
//	    [
//	      'allowed' => [
//	        'a' => FALSE,
//	        'b' => ['class' => TRUE],
//	        'c' => ['class' => TRUE],
//	        'd' => ['class' => ['foo' => TRUE, 'bar-*' => TRUE]],
//	        'e' => ['*' => TRUE],
//	        '*' => ['style' => FALSE, 'on*' => FALSE, 'lang' => TRUE, 'dir' => ['ltr' => TRUE, 'rtl' => TRUE]],
//	      ],
//	    ],
//	    'FilterFormatInterface::getHtmlRestrictions() works as expected for the nonsensical_restricted_html format.'
//	  );
//	  $this->assertSame(
//	    $very_restricted_html_format->getFilterTypes(),
//	    [FilterInterface::TYPE_HTML_RESTRICTOR],
//	    'FilterFormatInterface::getFilterTypes() works as expected for the very_restricted_html format.'
//	  );
//	}
func FilterAPITest_testFilterFormatAPI(t *testing.T) {
	ctx := kernel.Ctx
	star := func() *phparray.Array {
		return phparray.Of("style", false, "on*", false, "lang", true, "dir", phparray.Of("ltr", true, "rtl", true))
	}
	restrictions := func(f *filter.FilterFormat) *phparray.Array {
		r, err := f.HTMLRestrictions()
		assert.NoError(t, err)
		return r
	}
	types := func(f *filter.FilterFormat) []int {
		r, err := f.FilterTypes()
		assert.NoError(t, err)
		return r
	}
	save := func(values *phparray.Array) *filter.FilterFormat {
		f := kernel.CreateFormat(values)
		_, err := f.Save(ctx)
		assert.NoError(t, err)
		return f
	}

	// Test on filtered_html.
	filteredHTMLFormat := kernel.LoadFormat("filtered_html")
	assertIdentical(t, phparray.Of("allowed", phparray.Of(
		"p", false,
		"br", false,
		"strong", false,
		"a", phparray.Of("href", true, "hreflang", true),
		"*", star(),
	)), restrictions(filteredHTMLFormat), "FilterFormatInterface::getHtmlRestrictions() works as expected for the filtered_html format.")
	assert.Equal(t, []int{filter.TypeHTMLRestrictor, filter.TypeMarkupLanguage}, types(filteredHTMLFormat), "FilterFormatInterface::getFilterTypes() works as expected for the filtered_html format.")

	// Test on full_html.
	fullHTMLFormat := kernel.LoadFormat("full_html")
	// Every tag is allowed.
	assert.True(t, restrictions(fullHTMLFormat) == nil, "FilterFormatInterface::getHtmlRestrictions() works as expected for the full_html format.")
	assert.Equal(t, []int{}, types(fullHTMLFormat), "FilterFormatInterface::getFilterTypes() works as expected for the full_html format.")

	// Test on stupid_filtered_html, where nothing is allowed.
	stupid := save(phparray.Of(
		"format", "stupid_filtered_html",
		"name", "Stupid Filtered HTML",
		"filters", phparray.Of("filter_html", phparray.Of("status", int64(1), "settings", phparray.Of(
			// Nothing is allowed.
			"allowed_html", "",
		))),
	))
	assertIdentical(t, phparray.Of("allowed", phparray.Of("*", star())), restrictions(stupid), "FilterFormatInterface::getHtmlRestrictions() works as expected for the stupid_filtered_html format.")
	assert.Equal(t, []int{filter.TypeHTMLRestrictor}, types(stupid), "FilterFormatInterface::getFilterTypes() works as expected for the stupid_filtered_html format.")

	// Test on very_restricted_html, where there's two different filters of the
	// FilterInterface::TYPE_HTML_RESTRICTOR type, each restricting in different ways.
	veryRestricted := save(phparray.Of(
		"format", "very_restricted_html",
		"name", "Very Restricted HTML",
		"filters", phparray.Of(
			"filter_html", phparray.Of("status", int64(1), "settings", phparray.Of("allowed_html", "<p> <br> <a href> <strong>")),
			"filter_test_restrict_tags_and_attributes", phparray.Of("status", int64(1), "settings", phparray.Of(
				"restrictions", phparray.Of("allowed", phparray.Of(
					"p", true,
					"br", false,
					"a", phparray.Of("href", true),
					"em", true,
				)),
			)),
		),
	))
	assertIdentical(t, phparray.Of("allowed", phparray.Of(
		"p", false,
		"br", false,
		"a", phparray.Of("href", true),
		"*", star(),
	)), restrictions(veryRestricted), "FilterFormatInterface::getHtmlRestrictions() works as expected for the very_restricted_html format.")
	assert.Equal(t, []int{filter.TypeHTMLRestrictor}, types(veryRestricted), "FilterFormatInterface::getFilterTypes() works as expected for the very_restricted_html format.")

	// Test on nonsensical_restricted_html, where the allowed attribute values contain
	// asterisks, which do not have any meaning, but which we also cannot prevent because
	// configuration can be modified outside of forms.
	nonsensical := save(phparray.Of(
		"format", "nonsensical_restricted_html",
		"name", "Nonsensical Restricted HTML",
		"filters", phparray.Of("filter_html", phparray.Of("status", int64(1), "settings", phparray.Of(
			"allowed_html", `<a> <b class> <c class="*"> <d class="foo bar-* *"> <e *>`,
		))),
	))
	assertIdentical(t, phparray.Of("allowed", phparray.Of(
		"a", false,
		"b", phparray.Of("class", true),
		"c", phparray.Of("class", true),
		"d", phparray.Of("class", phparray.Of("foo", true, "bar-*", true)),
		"e", phparray.Of("*", true),
		"*", star(),
	)), restrictions(nonsensical), "FilterFormatInterface::getHtmlRestrictions() works as expected for the nonsensical_restricted_html format.")
	assert.Equal(t, []int{filter.TypeHTMLRestrictor}, types(veryRestricted), "FilterFormatInterface::getFilterTypes() works as expected for the very_restricted_html format.")
}

// FilterAPITest_testProcessedTextElement ports:
//
//	public function testProcessedTextElement(): void {
//	  FilterFormat::create([
//	    'format' => 'element_test',
//	    'name' => 'processed_text element test format',
//	    'filters' => [
//	      'filter_test_assets' => [
//	        'weight' => -1,
//	        'status' => TRUE,
//	      ],
//	      'filter_test_cache_tags' => [
//	        'weight' => 0,
//	        'status' => TRUE,
//	      ],
//	      'filter_test_cache_contexts' => [
//	        'weight' => 0,
//	        'status' => TRUE,
//	      ],
//	      'filter_test_cache_merge' => [
//	        'weight' => 0,
//	        'status' => TRUE,
//	      ],
//	      'filter_test_placeholders' => [
//	        'weight' => 1,
//	        'status' => TRUE,
//	      ],
//	      // Run the HTML corrector filter last, because it has the potential to
//	      // break the placeholders added by the filter_test_placeholders filter.
//	      'filter_htmlcorrector' => [
//	        'weight' => 10,
//	        'status' => TRUE,
//	      ],
//	    ],
//	  ])->save();
//
//	  $build = [
//	    '#type' => 'processed_text',
//	    '#text' => '<p>Hello, world!</p>',
//	    '#format' => 'element_test',
//	  ];
//	  \Drupal::service('renderer')->renderRoot($build);
//
//	  // Verify the attachments and cacheability metadata.
//	  $expected_attachments = [
//	    // The assets attached by the filter_test_assets filter.
//	    'library' => [
//	      'filter/caption',
//	    ],
//	    // The placeholders attached that still need to be processed.
//	    'placeholders' => [],
//	  ];
//	  $this->assertEquals($expected_attachments, $build['#attached'], 'Expected attachments present');
//	  $expected_cache_tags = [
//	    // The cache tag set by the processed_text element itself.
//	    'config:filter.format.element_test',
//	    // The cache tags set by the filter_test_cache_tags filter.
//	    'foo:bar',
//	    'foo:baz',
//	    // The cache tags set by the filter_test_cache_merge filter.
//	    'merge:tag',
//	  ];
//	  $this->assertEqualsCanonicalizing($expected_cache_tags, $build['#cache']['tags'], 'Expected cache tags present.');
//	  $expected_cache_contexts = [
//	    // The cache context set by the filter_test_cache_contexts filter.
//	    'languages:' . LanguageInterface::TYPE_CONTENT,
//	    // The default cache contexts for Renderer.
//	    'languages:' . LanguageInterface::TYPE_INTERFACE,
//	    'theme',
//	    // The cache tags set by the filter_test_cache_merge filter.
//	    'user.permissions',
//	  ];
//	  $this->assertEqualsCanonicalizing($expected_cache_contexts, $build['#cache']['contexts'], 'Expected cache contexts present.');
//	  $expected_markup = '<p>Hello, world!</p><p>This is a dynamic llama.</p><p>This is a static llama.</p>';
//	  $this->assertSame($expected_markup, (string) $build['#markup'], 'Expected #lazy_builder callback has been applied.');
//	}
func FilterAPITest_testProcessedTextElement(t *testing.T) {
	_, err := kernel.CreateFormat(phparray.Of(
		"format", "element_test",
		"name", "processed_text element test format",
		"filters", phparray.Of(
			"filter_test_assets", phparray.Of("weight", int64(-1), "status", true),
			"filter_test_cache_tags", phparray.Of("weight", int64(0), "status", true),
			"filter_test_cache_contexts", phparray.Of("weight", int64(0), "status", true),
			"filter_test_cache_merge", phparray.Of("weight", int64(0), "status", true),
			"filter_test_placeholders", phparray.Of("weight", int64(1), "status", true),
			// Run the HTML corrector filter last, because it has the potential to break the
			// placeholders added by the filter_test_placeholders filter.
			"filter_htmlcorrector", phparray.Of("weight", int64(10), "status", true),
		),
	)).Save(kernel.Ctx)
	assert.NoError(t, err)

	build := phparray.Of(
		"#type", "processed_text",
		"#text", "<p>Hello, world!</p>",
		"#format", "element_test",
	)
	_, err = kernel.Renderer.RenderRoot(kernel.Ctx, build)
	assert.NoError(t, err)

	// Verify the attachments and cacheability metadata.
	expectedAttachments := phparray.Of(
		// The assets attached by the filter_test_assets filter.
		"library", phparray.List("filter/caption"),
		// The placeholders attached that still need to be processed.
		"placeholders", phparray.New(),
	)
	assert.True(t, expectedAttachments.Equal(build.Value("#attached")), "Expected attachments present", build.Value("#attached"))
	cacheProps := build.Value("#cache").(*phparray.Array)
	expectedCacheTags := []string{
		// The cache tag set by the processed_text element itself.
		"config:filter.format.element_test",
		// The cache tags set by the filter_test_cache_tags filter.
		"foo:bar",
		"foo:baz",
		// The cache tags set by the filter_test_cache_merge filter.
		"merge:tag",
	}
	assertEqualsCanonicalizing(t, expectedCacheTags, keysOrValues(cacheProps.Value("tags")), "Expected cache tags present.")
	expectedCacheContexts := []string{
		// The cache context set by the filter_test_cache_contexts filter.
		"languages:" + language.TypeContent,
		// The default cache contexts for Renderer.
		"languages:" + language.TypeInterface,
		"theme",
		// The cache tags set by the filter_test_cache_merge filter.
		"user.permissions",
	}
	assertEqualsCanonicalizing(t, expectedCacheContexts, keysOrValues(cacheProps.Value("contexts")), "Expected cache contexts present.")
	expectedMarkup := "<p>Hello, world!</p><p>This is a dynamic llama.</p><p>This is a static llama.</p>"
	assert.Same(t, expectedMarkup, phparray.ScalarString(build.Value("#markup")), "Expected #lazy_builder callback has been applied.")
}

// FilterAPITest_testTypedDataAPI ports:
//
//	public function testTypedDataAPI(): void {
//	  $definition = DataDefinition::create('filter_format');
//	  $data = \Drupal::typedDataManager()->create($definition);
//
//	  $this->assertInstanceOf(OptionsProviderInterface::class, $data);
//
//	  $filtered_html_user = $this->createUser(
//	    [FilterFormat::load('filtered_html')->getPermissionName()],
//	    NULL,
//	    FALSE,
//	    ['uid' => 2]
//	  );
//
//	  // Test with anonymous user.
//	  $user = new AnonymousUserSession();
//	  \Drupal::currentUser()->setAccount($user);
//
//	  $expected_available_options = [
//	    'filtered_html' => 'Filtered HTML',
//	    'full_html' => 'Full HTML',
//	    'filter_test' => 'Test format',
//	    'plain_text' => 'Plain text',
//	  ];
//
//	  $available_values = $data->getPossibleValues();
//	  $this->assertEquals(array_keys($expected_available_options), $available_values);
//	  $available_options = $data->getPossibleOptions();
//	  $this->assertEquals($expected_available_options, $available_options);
//
//	  $allowed_values = $data->getSettableValues($user);
//	  $this->assertEquals(['plain_text'], $allowed_values);
//	  $allowed_options = $data->getSettableOptions($user);
//	  $this->assertEquals(['plain_text' => 'Plain text'], $allowed_options);
//
//	  $data->setValue('foo');
//	  $violations = $data->validate();
//	  $this->assertFilterFormatViolation($violations, 'foo');
//
//	  // Make sure the information provided by a violation is correct.
//	  $violation = $violations[0];
//	  $this->assertEquals($data, $violation->getRoot(), 'Violation root is filter format.');
//	  $this->assertEquals('', $violation->getPropertyPath(), 'Violation property path is correct.');
//	  $this->assertEquals('foo', $violation->getInvalidValue(), 'Violation contains invalid value.');
//
//	  $data->setValue('plain_text');
//	  $violations = $data->validate();
//	  $this->assertCount(0, $violations, "No validation violation for format 'plain_text' found");
//
//	  // Anonymous doesn't have access to the 'filtered_html' format.
//	  $data->setValue('filtered_html');
//	  $violations = $data->validate();
//	  $this->assertFilterFormatViolation($violations, 'filtered_html');
//
//	  // Set user with access to 'filtered_html' format.
//	  \Drupal::currentUser()->setAccount($filtered_html_user);
//	  $violations = $data->validate();
//	  $this->assertCount(0, $violations, "No validation violation for accessible format 'filtered_html' found.");
//
//	  $allowed_values = $data->getSettableValues($filtered_html_user);
//	  $this->assertEquals(['filtered_html', 'plain_text'], $allowed_values);
//	  $allowed_options = $data->getSettableOptions($filtered_html_user);
//	  $expected_allowed_options = [
//	    'filtered_html' => 'Filtered HTML',
//	    'plain_text' => 'Plain text',
//	  ];
//	  $this->assertEquals($expected_allowed_options, $allowed_options);
//	}
func FilterAPITest_testTypedDataAPI(t *testing.T) {
	testkit.Skip(t, "the filter_format data type (an OptionsProvider over FilterFormatRepository) is not registered: it needs createUser() with role permissions, current_user switching and the AllowedValues validator against user entities, which wait for the user entity port")
}

// FilterAPITest_testFilterFormatPreSave ports:
//
//	public function testFilterFormatPreSave(): void {
//	  /** @var \Drupal\filter\FilterFormatInterface $crazy_format */
//	  $crazy_format = FilterFormat::create([
//	    'format' => 'crazy',
//	    'name' => 'Crazy',
//	    'weight' => 1,
//	    'filters' => [
//	      'filter_html_escape' => [
//	        'weight' => 10,
//	        'status' => 1,
//	      ],
//	      'filter_html' => [
//	        'weight' => -10,
//	        'status' => 1,
//	        'settings' => [
//	          'allowed_html' => '<p>',
//	        ],
//	      ],
//	    ],
//	  ]);
//	  $crazy_format->save();
//	  // Use config to directly load the configuration and check that only enabled
//	  // or customized plugins are saved to configuration.
//	  $filters = $this->config('filter.format.crazy')->get('filters');
//	  $this->assertEquals(['filter_html', 'filter_html_escape'], array_keys($filters));
//
//	  // Disable a plugin to ensure that disabled plugins with custom settings are
//	  // stored in configuration.
//	  $crazy_format->setFilterConfig('filter_html_escape', ['status' => FALSE]);
//	  $crazy_format->save();
//	  $filters = $this->config('filter.format.crazy')->get('filters');
//	  $this->assertEquals(['filter_html', 'filter_html_escape'], array_keys($filters));
//
//	  // Set the settings as per default to ensure that disable plugins in this
//	  // state are not stored in configuration.
//	  $crazy_format->setFilterConfig('filter_html_escape', ['weight' => -10]);
//	  $crazy_format->save();
//	  $filters = $this->config('filter.format.crazy')->get('filters');
//	  $this->assertEquals(['filter_html'], array_keys($filters));
//	}
func FilterAPITest_testFilterFormatPreSave(t *testing.T) {
	ctx := kernel.Ctx
	crazyFormat := kernel.CreateFormat(phparray.Of(
		"format", "crazy",
		"name", "Crazy",
		"weight", int64(1),
		"filters", phparray.Of(
			"filter_html_escape", phparray.Of("weight", int64(10), "status", int64(1)),
			"filter_html", phparray.Of("weight", int64(-10), "status", int64(1), "settings", phparray.Of("allowed_html", "<p>")),
		),
	))
	_, err := crazyFormat.Save(ctx)
	assert.NoError(t, err)
	filterKeys := func() []string {
		c, err := kernel.ConfigFactory.Get(ctx, "filter.format.crazy")
		assert.NoError(t, err)
		return keys(c.Get("filters").(*phparray.Array))
	}
	// Use config to directly load the configuration and check that only enabled or
	// customized plugins are saved to configuration.
	assert.Equal(t, []string{"filter_html", "filter_html_escape"}, filterKeys())

	// Disable a plugin to ensure that disabled plugins with custom settings are stored
	// in configuration.
	_, err = crazyFormat.SetFilterConfig("filter_html_escape", phparray.Of("status", false))
	assert.NoError(t, err)
	_, err = crazyFormat.Save(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"filter_html", "filter_html_escape"}, filterKeys())

	// Set the settings as per default to ensure that disable plugins in this state are
	// not stored in configuration.
	_, err = crazyFormat.SetFilterConfig("filter_html_escape", phparray.Of("weight", int64(-10)))
	assert.NoError(t, err)
	_, err = crazyFormat.Save(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"filter_html"}, filterKeys())
}

// FilterAPITest_testDependencyRemoval ports:
//
//	public function testDependencyRemoval(): void {
//	  $this->installSchema('user', ['users_data']);
//	  $filter_format = FilterFormat::load('filtered_html');
//
//	  // Disable the filter_test_restrict_tags_and_attributes filter plugin but
//	  // have custom configuration so that the filter plugin is still configured
//	  // in filtered_html the filter format.
//	  $filter_config = [
//	    'weight' => 20,
//	    'status' => 0,
//	  ];
//	  $filter_format->setFilterConfig('filter_test_restrict_tags_and_attributes', $filter_config)->save();
//	  // Use the get method to match the assert after the module has been
//	  // uninstalled.
//	  $filters = $filter_format->get('filters');
//	  $this->assertTrue(isset($filters['filter_test_restrict_tags_and_attributes']), 'The filter plugin filter_test_restrict_tags_and_attributes is configured by the filtered_html filter format.');
//
//	  $module_data = \Drupal::service('extension.list.module')->getList();
//	  $this->assertFalse(isset($module_data['filter_test']->info['required']), 'The filter_test module is required.');
//
//	  // Verify that a dependency exists on the module that provides the filter
//	  // plugin since it has configuration for the disabled plugin.
//	  $this->assertEquals(['module' => ['filter_test']], $filter_format->getDependencies());
//
//	  // Uninstall the module.
//	  \Drupal::service('module_installer')->uninstall(['filter_test']);
//
//	  // Verify the filter format still exists but the dependency and filter is
//	  // gone.
//	  \Drupal::entityTypeManager()->getStorage('filter_format')->resetCache();
//	  $filter_format = FilterFormat::load('filtered_html');
//	  $this->assertEquals([], $filter_format->getDependencies());
//	  // Use the get method since the FilterFormat::filters() method only returns
//	  // existing plugins.
//	  $filters = $filter_format->get('filters');
//	  $this->assertFalse(isset($filters['filter_test_restrict_tags_and_attributes']), 'The filter plugin filter_test_restrict_tags_and_attributes is not configured by the filtered_html filter format.');
//	}
func FilterAPITest_testDependencyRemoval(t *testing.T) {
	testkit.Skip(t, "uninstalls filter_test through module_installer: the ModuleInstaller (extension lists, core.extension, the kernel update) is not available in the entity test kernel")
}

// FilterAPITest_testSleep ports:
//
//	public function testSleep(): void {
//	  $filter_format = FilterFormat::load('filtered_html');
//
//	  $this->assertNull($filter_format->get('filterCollection'));
//	  $vars = $filter_format->__sleep();
//	  $this->assertContains('filters', $vars);
//	  $this->assertNotContains('filterCollection', $vars);
//	}
func FilterAPITest_testSleep(t *testing.T) {
	filterFormat := kernel.LoadFormat("filtered_html")
	// adapt: the plugin collection is a Go field, not an entity property, so get() never
	// returns it; __sleep()'s list is the config export (ToArray), which names filters but
	// not filterCollection.
	assert.Nil(t, filterFormat.Get("filterCollection"))
	vars, err := filterFormat.ToArray()
	assert.NoError(t, err)
	assert.True(t, vars.Has("filters"))
	assert.False(t, vars.Has("filterCollection"))
}
