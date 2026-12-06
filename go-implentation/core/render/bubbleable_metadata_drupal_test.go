// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/BubbleableMetadataTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// bmObject builds a provider's object: a BubbleableMetadata or a CacheableMetadata, with its
// setter calls applied.
func bmObject(t *testing.T, v any) any {
	t.Helper()
	n, ok := v.(testkit.New)
	if !ok {
		t.Fatalf("not an object: %#v", v)
	}
	var c *cache.CacheableMetadata
	var b *render.BubbleableMetadata
	switch n.Class {
	case `Drupal\Core\Render\BubbleableMetadata`:
		b = render.NewBubbleableMetadata()
		c = b.CacheableMetadata
	case `Drupal\Core\Cache\CacheableMetadata`:
		c = cache.NewCacheableMetadata()
	default:
		t.Fatalf("class %s not handled", n.Class)
	}
	for _, call := range n.Calls {
		switch {
		case call.Method == "setCacheContexts":
			c.SetCacheContexts(call.Args.Strings(0))
		case call.Method == "setCacheTags":
			c.SetCacheTags(call.Args.Strings(0))
		case call.Method == "setCacheMaxAge":
			c.SetCacheMaxAge(int(call.Args.Int(0)))
		case call.Method == "setAttachments" && b != nil:
			b.SetAttachments(testkit.ToArray(call.Args.Get(0, nil)))
		default:
			t.Fatalf("%s::%s() not handled", n.Class, call.Method)
		}
	}
	if b != nil {
		return b
	}
	return c
}

func bubbleable(t *testing.T, v any) *render.BubbleableMetadata {
	t.Helper()
	b, ok := bmObject(t, v).(*render.BubbleableMetadata)
	if !ok {
		t.Fatalf("not a BubbleableMetadata: %#v", v)
	}
	return b
}

// assertBubbleable is assertEquals (or, canonicalizing, assertEqualsCanonicalizing) on two
// BubbleableMetadata objects: their cacheability and attachments.
func assertBubbleable(t *testing.T, want, got *render.BubbleableMetadata, canonicalizing bool) {
	t.Helper()
	norm := func(s []string) []string {
		if canonicalizing {
			s = slices.Clone(s)
			slices.Sort(s)
		}
		return s
	}
	assert.Equal(t, norm(want.CacheContexts()), norm(got.CacheContexts()), "cache contexts")
	assert.Equal(t, norm(want.CacheTags()), norm(got.CacheTags()), "cache tags")
	assert.Equal(t, want.CacheMaxAge(), got.CacheMaxAge(), "max-age")
	assert.Equal(t, want.Attachments(), got.Attachments(), "attachments")
}

// BubbleableMetadataTest_testMerge ports:
//
//	#[DataProvider('providerTestMerge')]
//	public function testMerge(BubbleableMetadata $a, CacheableMetadata $b, BubbleableMetadata $expected): void {
//	  // Verify that if the second operand is a CacheableMetadata object, not a
//	  // BubbleableMetadata object, that BubbleableMetadata::merge() doesn't
//	  // attempt to merge assets.
//	  if (!$b instanceof BubbleableMetadata) {
//	    $renderer = $this->getMockBuilder('Drupal\Core\Render\Renderer')
//	      ->disableOriginalConstructor()
//	      ->getMock();
//	  }
//	  // Otherwise, let the original ::mergeAttachments() method be executed.
//	  else {
//	    $renderer = $this->getMockBuilder('Drupal\Core\Render\Renderer')
//	      ->disableOriginalConstructor()
//	      ->onlyMethods([])
//	      ->getMock();
//	  }
//
//	  $cache_contexts_manager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $cache_contexts_manager->method('assertValidTokens')->willReturn(TRUE);
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  $container->set('renderer', $renderer);
//	  \Drupal::setContainer($container);
//
//	  $this->assertEqualsCanonicalizing($expected, $a->merge($b));
//	}
func BubbleableMetadataTest_testMerge(t *testing.T, a testkit.Args) {
	// adapt: the mocked renderer and cache_contexts_manager in the container are dropped: Go's
	// merge neither validates contexts nor goes through the renderer service. PHP's
	// merge(CacheableMetadata) is MergeCacheable() when the operand is not a BubbleableMetadata
	// (Go has no overloading).
	ma, expected := bubbleable(t, a.Get(0, nil)), bubbleable(t, a.Get(2, nil))
	var got *render.BubbleableMetadata
	switch b := bmObject(t, a.Get(1, nil)).(type) {
	case *render.BubbleableMetadata:
		got = ma.Merge(b)
	case *cache.CacheableMetadata:
		got = ma.MergeCacheable(b)
	}
	assertBubbleable(t, expected, got, true)
}

// BubbleableMetadataTest_testAddAttachments ports:
//
//	#[DataProvider('providerTestAddAttachments')]
//	public function testAddAttachments(BubbleableMetadata $initial, $attachments, BubbleableMetadata $expected): void {
//	  $test = $initial;
//	  $test->addAttachments($attachments);
//	  $this->assertEquals($expected, $test);
//	}
func BubbleableMetadataTest_testAddAttachments(t *testing.T, a testkit.Args) {
	test := bubbleable(t, a.Get(0, nil))
	test.AddAttachments(testkit.ToArray(a.Get(1, nil)))
	assertBubbleable(t, bubbleable(t, a.Get(2, nil)), test, false)
}

// BubbleableMetadataTest_testApplyTo ports:
//
//	#[DataProvider('providerTestApplyTo')]
//	public function testApplyTo(BubbleableMetadata $metadata, array $render_array, array $expected): void {
//	  $this->assertNull($metadata->applyTo($render_array));
//	  $this->assertEquals($expected, $render_array);
//	}
func BubbleableMetadataTest_testApplyTo(t *testing.T, a testkit.Args) {
	// adapt: applyTo() returns nothing in Go, so there is no NULL to assert.
	metadata, renderArray := bubbleable(t, a.Get(0, nil)), testkit.ToArray(a.Get(1, nil))
	metadata.ApplyTo(renderArray)
	assert.Equal(t, testkit.ToArray(a.Get(2, nil)), renderArray)
}

// BubbleableMetadataTest_testCreateFromRenderArray ports:
//
//	#[DataProvider('providerTestCreateFromRenderArray')]
//	public function testCreateFromRenderArray(array $render_array, BubbleableMetadata $expected): void {
//	  $this->assertEquals($expected, BubbleableMetadata::createFromRenderArray($render_array));
//	}
func BubbleableMetadataTest_testCreateFromRenderArray(t *testing.T, a testkit.Args) {
	assertBubbleable(t, bubbleable(t, a.Get(1, nil)), render.BubbleableMetadataFromRenderArray(testkit.ToArray(a.Get(0, nil))), false)
}

// BubbleableMetadataTest_testMergeAttachmentsLibraryMerging ports:
//
//	public function testMergeAttachmentsLibraryMerging(): void {
//	  $a['#attached'] = [
//	    'library' => [
//	      'core/drupal',
//	      'core/drupalSettings',
//	    ],
//	    'drupalSettings' => [
//	      'foo' => ['d'],
//	    ],
//	  ];
//	  $b['#attached'] = [
//	    'library' => [
//	      'core/jquery',
//	    ],
//	    'drupalSettings' => [
//	      'bar' => ['a', 'b', 'c'],
//	    ],
//	  ];
//	  $expected['#attached'] = [
//	    'library' => [
//	      'core/drupal',
//	      'core/drupalSettings',
//	      'core/jquery',
//	    ],
//	    'drupalSettings' => [
//	      'foo' => ['d'],
//	      'bar' => ['a', 'b', 'c'],
//	    ],
//	  ];
//	  $this->assertSame($expected['#attached'], BubbleableMetadata::mergeAttachments($a['#attached'], $b['#attached']), 'Attachments merged correctly.');
//
//	  // Merging in the opposite direction yields the opposite library order.
//	  $expected['#attached'] = [
//	    'library' => [
//	      'core/jquery',
//	      'core/drupal',
//	      'core/drupalSettings',
//	    ],
//	    'drupalSettings' => [
//	      'bar' => ['a', 'b', 'c'],
//	      'foo' => ['d'],
//	    ],
//	  ];
//	  $this->assertSame($expected['#attached'], BubbleableMetadata::mergeAttachments($b['#attached'], $a['#attached']), 'Attachments merged correctly; opposite merging yields opposite order.');
//
//	  // Merging with duplicates: duplicates are simply retained, it's up to the
//	  // rest of the system to handle duplicates.
//	  $b['#attached']['library'][] = 'core/drupalSettings';
//	  $expected['#attached'] = [
//	    'library' => [
//	      'core/drupal',
//	      'core/drupalSettings',
//	      'core/jquery',
//	      'core/drupalSettings',
//	    ],
//	    'drupalSettings' => [
//	      'foo' => ['d'],
//	      'bar' => ['a', 'b', 'c'],
//	    ],
//	  ];
//	  $this->assertSame($expected['#attached'], BubbleableMetadata::mergeAttachments($a['#attached'], $b['#attached']), 'Attachments merged correctly; duplicates are retained.');
//
//	  // Merging with duplicates (simple case).
//	  $b['#attached']['drupalSettings']['foo'] = ['a', 'b', 'c'];
//	  $expected['#attached'] = [
//	    'library' => [
//	      'core/drupal',
//	      'core/drupalSettings',
//	      'core/jquery',
//	      'core/drupalSettings',
//	    ],
//	    'drupalSettings' => [
//	      'foo' => ['a', 'b', 'c'],
//	      'bar' => ['a', 'b', 'c'],
//	    ],
//	  ];
//	  $this->assertSame($expected['#attached'], BubbleableMetadata::mergeAttachments($a['#attached'], $b['#attached']));
//
//	  // Merging with duplicates (simple case) in the opposite direction yields
//	  // the opposite JS setting asset order, but also opposite overriding order.
//	  $expected['#attached'] = [
//	    'library' => [
//	      'core/jquery',
//	      'core/drupalSettings',
//	      'core/drupal',
//	      'core/drupalSettings',
//	    ],
//	    'drupalSettings' => [
//	      'bar' => ['a', 'b', 'c'],
//	      'foo' => ['d', 'b', 'c'],
//	    ],
//	  ];
//	  $this->assertSame($expected['#attached'], BubbleableMetadata::mergeAttachments($b['#attached'], $a['#attached']));
//
//	  // Merging with duplicates: complex case.
//	  // Only the second of these two entries should appear in drupalSettings.
//	  $build = [];
//	  $build['a']['#attached']['drupalSettings']['commonTest'] = 'firstValue';
//	  $build['b']['#attached']['drupalSettings']['commonTest'] = 'secondValue';
//	  // Only the second of these entries should appear in drupalSettings.
//	  $build['a']['#attached']['drupalSettings']['commonTestJsArrayLiteral'] = ['firstValue'];
//	  $build['b']['#attached']['drupalSettings']['commonTestJsArrayLiteral'] = ['secondValue'];
//	  // Only the second of these two entries should appear in drupalSettings.
//	  $build['a']['#attached']['drupalSettings']['commonTestJsObjectLiteral'] = ['key' => 'firstValue'];
//	  $build['b']['#attached']['drupalSettings']['commonTestJsObjectLiteral'] = ['key' => 'secondValue'];
//	  // Real world test case: multiple elements in a render array are adding the
//	  // same (or nearly the same) JavaScript settings. When merged, they should
//	  // contain all settings and not duplicate some settings.
//	  $settings_one = [
//	    'moduleName' => [
//	      'ui' => ['button A', 'button B'],
//	      'magical flag' => 3.14159265359,
//	    ],
//	  ];
//	  $build['a']['#attached']['drupalSettings']['commonTestRealWorldIdentical'] = $settings_one;
//	  $build['b']['#attached']['drupalSettings']['commonTestRealWorldIdentical'] = $settings_one;
//	  $settings_two_a = [
//	    'moduleName' => [
//	      'ui' => [
//	        'button A',
//	        'button B',
//	        'button C',
//	      ],
//	      'magical flag' => 3.14159265359,
//	      'thingiesOnPage' => ['id1' => []],
//	    ],
//	  ];
//	  $build['a']['#attached']['drupalSettings']['commonTestRealWorldAlmostIdentical'] = $settings_two_a;
//	  $settings_two_b = [
//	    'moduleName' => [
//	      'ui' => ['button D', 'button E'],
//	      'magical flag' => 3.14,
//	      'thingiesOnPage' => ['id2' => []],
//	    ],
//	  ];
//	  $build['b']['#attached']['drupalSettings']['commonTestRealWorldAlmostIdentical'] = $settings_two_b;
//
//	  $merged = BubbleableMetadata::mergeAttachments($build['a']['#attached'], $build['b']['#attached']);
//
//	  // Test whether #attached can be used to override a previous setting.
//	  $this->assertSame('secondValue', $merged['drupalSettings']['commonTest']);
//
//	  // Test whether #attached can be used to add and override a JavaScript
//	  // array literal (an indexed PHP array) values.
//	  $this->assertSame('secondValue', $merged['drupalSettings']['commonTestJsArrayLiteral'][0]);
//
//	  // Test whether #attached can be used to add and override a JavaScript
//	  // object literal (an associate PHP array) values.
//	  $this->assertSame('secondValue', $merged['drupalSettings']['commonTestJsObjectLiteral']['key']);
//
//	  // Test whether the two real world cases are handled correctly: the first
//	  // adds the exact same settings twice and hence tests idempotency, the
//	  // second adds *almost* the same settings twice: the second time, some
//	  // values are altered, and some key-value pairs are added.
//	  $this->assertSame($settings_one, $merged['drupalSettings']['commonTestRealWorldIdentical']);
//	  $expected_settings_two = $settings_two_a;
//	  $expected_settings_two['moduleName']['thingiesOnPage']['id1'] = [];
//	  $expected_settings_two['moduleName']['ui'][0] = 'button D';
//	  $expected_settings_two['moduleName']['ui'][1] = 'button E';
//	  $expected_settings_two['moduleName']['ui'][2] = 'button C';
//	  $expected_settings_two['moduleName']['magical flag'] = 3.14;
//	  $expected_settings_two['moduleName']['thingiesOnPage']['id2'] = [];
//	  $this->assertSame($expected_settings_two, $merged['drupalSettings']['commonTestRealWorldAlmostIdentical']);
//	}
func BubbleableMetadataTest_testMergeAttachmentsLibraryMerging(t *testing.T) {
	l, o := phparray.List, phparray.Of
	a := o("#attached", o(
		"library", l("core/drupal", "core/drupalSettings"),
		"drupalSettings", o("foo", l("d")),
	))
	b := o("#attached", o(
		"library", l("core/jquery"),
		"drupalSettings", o("bar", l("a", "b", "c")),
	))
	aAttached := func() *phparray.Array { return a.Value("#attached").(*phparray.Array) }
	bAttached := func() *phparray.Array { return b.Value("#attached").(*phparray.Array) }
	expected := o(
		"library", l("core/drupal", "core/drupalSettings", "core/jquery"),
		"drupalSettings", o("foo", l("d"), "bar", l("a", "b", "c")),
	)
	assert.Same(t, expected, render.MergeAttachments(aAttached(), bAttached()), "Attachments merged correctly.")

	// Merging in the opposite direction yields the opposite library order.
	expected = o(
		"library", l("core/jquery", "core/drupal", "core/drupalSettings"),
		"drupalSettings", o("bar", l("a", "b", "c"), "foo", l("d")),
	)
	assert.Same(t, expected, render.MergeAttachments(bAttached(), aAttached()), "Attachments merged correctly; opposite merging yields opposite order.")

	// Merging with duplicates: duplicates are simply retained, it's up to the
	// rest of the system to handle duplicates.
	bAttached().Value("library").(*phparray.Array).Append("core/drupalSettings")
	expected = o(
		"library", l("core/drupal", "core/drupalSettings", "core/jquery", "core/drupalSettings"),
		"drupalSettings", o("foo", l("d"), "bar", l("a", "b", "c")),
	)
	assert.Same(t, expected, render.MergeAttachments(aAttached(), bAttached()), "Attachments merged correctly; duplicates are retained.")

	// Merging with duplicates (simple case).
	bAttached().Value("drupalSettings").(*phparray.Array).Set("foo", l("a", "b", "c"))
	expected = o(
		"library", l("core/drupal", "core/drupalSettings", "core/jquery", "core/drupalSettings"),
		"drupalSettings", o("foo", l("a", "b", "c"), "bar", l("a", "b", "c")),
	)
	assert.Same(t, expected, render.MergeAttachments(aAttached(), bAttached()))

	// Merging with duplicates (simple case) in the opposite direction yields
	// the opposite JS setting asset order, but also opposite overriding order.
	expected = o(
		"library", l("core/jquery", "core/drupalSettings", "core/drupal", "core/drupalSettings"),
		"drupalSettings", o("bar", l("a", "b", "c"), "foo", l("d", "b", "c")),
	)
	assert.Same(t, expected, render.MergeAttachments(bAttached(), aAttached()))

	// Merging with duplicates: complex case.
	// Only the second of these two entries should appear in drupalSettings.
	settingsA, settingsB := phparray.New(), phparray.New()
	settingsA.Set("commonTest", "firstValue")
	settingsB.Set("commonTest", "secondValue")
	// Only the second of these entries should appear in drupalSettings.
	settingsA.Set("commonTestJsArrayLiteral", l("firstValue"))
	settingsB.Set("commonTestJsArrayLiteral", l("secondValue"))
	// Only the second of these two entries should appear in drupalSettings.
	settingsA.Set("commonTestJsObjectLiteral", o("key", "firstValue"))
	settingsB.Set("commonTestJsObjectLiteral", o("key", "secondValue"))
	// Real world test case: multiple elements in a render array are adding the
	// same (or nearly the same) JavaScript settings. When merged, they should
	// contain all settings and not duplicate some settings.
	settingsOne := func() *phparray.Array {
		return o("moduleName", o(
			"ui", l("button A", "button B"),
			"magical flag", 3.14159265359,
		))
	}
	settingsA.Set("commonTestRealWorldIdentical", settingsOne())
	settingsB.Set("commonTestRealWorldIdentical", settingsOne())
	settingsTwoA := func() *phparray.Array {
		return o("moduleName", o(
			"ui", l("button A", "button B", "button C"),
			"magical flag", 3.14159265359,
			"thingiesOnPage", o("id1", l()),
		))
	}
	settingsA.Set("commonTestRealWorldAlmostIdentical", settingsTwoA())
	settingsTwoB := o("moduleName", o(
		"ui", l("button D", "button E"),
		"magical flag", 3.14,
		"thingiesOnPage", o("id2", l()),
	))
	settingsB.Set("commonTestRealWorldAlmostIdentical", settingsTwoB)

	merged := render.MergeAttachments(o("drupalSettings", settingsA), o("drupalSettings", settingsB))
	mergedSettings, _ := merged.Value("drupalSettings").(*phparray.Array)
	if !assert.True(t, mergedSettings != nil, "drupalSettings is an array") {
		return
	}
	at := func(v any, keys ...any) any {
		for _, k := range keys {
			arr, ok := v.(*phparray.Array)
			if !ok {
				return nil
			}
			v = arr.Value(k)
		}
		return v
	}

	// Test whether #attached can be used to override a previous setting.
	assert.Same(t, "secondValue", at(mergedSettings, "commonTest"))

	// Test whether #attached can be used to add and override a JavaScript
	// array literal (an indexed PHP array) values.
	assert.Same(t, "secondValue", at(mergedSettings, "commonTestJsArrayLiteral", int64(0)))

	// Test whether #attached can be used to add and override a JavaScript
	// object literal (an associate PHP array) values.
	assert.Same(t, "secondValue", at(mergedSettings, "commonTestJsObjectLiteral", "key"))

	// Test whether the two real world cases are handled correctly: the first
	// adds the exact same settings twice and hence tests idempotency, the
	// second adds *almost* the same settings twice: the second time, some
	// values are altered, and some key-value pairs are added.
	assert.Same(t, settingsOne(), at(mergedSettings, "commonTestRealWorldIdentical"))
	expectedSettingsTwo := settingsTwoA()
	module := expectedSettingsTwo.Value("moduleName").(*phparray.Array)
	module.Value("thingiesOnPage").(*phparray.Array).Set("id1", l())
	ui := module.Value("ui").(*phparray.Array)
	ui.Set(int64(0), "button D")
	ui.Set(int64(1), "button E")
	ui.Set(int64(2), "button C")
	module.Set("magical flag", 3.14)
	module.Value("thingiesOnPage").(*phparray.Array).Set("id2", l())
	assert.Same(t, expectedSettingsTwo, at(mergedSettings, "commonTestRealWorldAlmostIdentical"))
}

// BubbleableMetadataTest_testMergeAttachmentsPageRegionMergingWithRecursiveRenderArrays ports:
//
//	public function testMergeAttachmentsPageRegionMergingWithRecursiveRenderArrays(): void {
//	  $a = [
//	    'library' => [
//	      'core/drupal',
//	    ],
//	  ];
//	  $b = [
//	    'library' => [
//	      'core/jquery',
//	    ],
//	  ];
//
//	  foreach (['page_top', 'page_bottom'] as $page_region) {
//	    $a[$page_region]['node_preview'] = [
//	      '#markup' => 'Preview from a',
//	    ];
//	    $a[$page_region]['node_preview']['#attached'][$page_region]['node_preview'] = &$a[$page_region]['node_preview'];
//
//	    $b[$page_region]['node_preview'] = [
//	      '#markup' => 'Preview from b',
//	    ];
//	    $b[$page_region]['node_preview']['#attached'][$page_region]['node_preview'] = &$b[$page_region]['node_preview'];
//	  }
//
//	  $merged = BubbleableMetadata::mergeAttachments($a, $b);
//
//	  $this->assertSame(['core/drupal', 'core/jquery'], $merged['library']);
//	  $this->assertSame('Preview from b', $merged['page_top']['node_preview']['#markup']);
//	  $this->assertSame('Preview from b', $merged['page_bottom']['node_preview']['#markup']);
//	}
func BubbleableMetadataTest_testMergeAttachmentsPageRegionMergingWithRecursiveRenderArrays(t *testing.T) {
	a := phparray.Of("library", phparray.List("core/drupal"))
	b := phparray.Of("library", phparray.List("core/jquery"))

	for _, pageRegion := range []string{"page_top", "page_bottom"} {
		// adapt: PHP's reference (&$a[$page_region]['node_preview']) is the shared *phparray.Array
		// pointer, which makes the same cycle.
		aPreview := phparray.Of("#markup", "Preview from a")
		aPreview.Set("#attached", phparray.Of(pageRegion, phparray.Of("node_preview", aPreview)))
		a.Set(pageRegion, phparray.Of("node_preview", aPreview))

		bPreview := phparray.Of("#markup", "Preview from b")
		bPreview.Set("#attached", phparray.Of(pageRegion, phparray.Of("node_preview", bPreview)))
		b.Set(pageRegion, phparray.Of("node_preview", bPreview))
	}

	merged := render.MergeAttachments(a, b)

	markup := func(region string) any {
		r, _ := merged.Value(region).(*phparray.Array)
		if r == nil {
			return nil
		}
		np, _ := r.Value("node_preview").(*phparray.Array)
		if np == nil {
			return nil
		}
		return np.Value("#markup")
	}
	assert.Same(t, phparray.List("core/drupal", "core/jquery"), merged.Value("library"))
	assert.Same(t, "Preview from b", markup("page_top"))
	assert.Same(t, "Preview from b", markup("page_bottom"))
}

// BubbleableMetadataTest_testMergeAttachmentsHtmlHeadMerging ports:
//
//	#[DataProvider('providerTestMergeAttachmentsHtmlHeadMerging')]
//	public function testMergeAttachmentsHtmlHeadMerging($a, $b, $expected): void {
//	  $this->assertSame($expected, BubbleableMetadata::mergeAttachments($a, $b));
//	}
func BubbleableMetadataTest_testMergeAttachmentsHtmlHeadMerging(t *testing.T, a testkit.Args) {
	assert.Same(t, testkit.ToArray(a.Get(2, nil)), render.MergeAttachments(testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil))))
}

// BubbleableMetadataTest_testMergeAttachmentsHtmlHeadLinkMerging ports:
//
//	#[DataProvider('providerTestMergeAttachmentsHtmlHeadLinkMerging')]
//	public function testMergeAttachmentsHtmlHeadLinkMerging($a, $b, $expected): void {
//	  $this->assertSame($expected, BubbleableMetadata::mergeAttachments($a, $b));
//	}
func BubbleableMetadataTest_testMergeAttachmentsHtmlHeadLinkMerging(t *testing.T, a testkit.Args) {
	assert.Same(t, testkit.ToArray(a.Get(2, nil)), render.MergeAttachments(testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil))))
}

// BubbleableMetadataTest_testMergeAttachmentsHttpHeaderMerging ports:
//
//	#[DataProvider('providerTestMergeAttachmentsHttpHeaderMerging')]
//	public function testMergeAttachmentsHttpHeaderMerging($a, $b, $expected): void {
//	  $this->assertSame($expected, BubbleableMetadata::mergeAttachments($a, $b));
//	}
func BubbleableMetadataTest_testMergeAttachmentsHttpHeaderMerging(t *testing.T, a testkit.Args) {
	assert.Same(t, testkit.ToArray(a.Get(2, nil)), render.MergeAttachments(testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil))))
}

// BubbleableMetadataTest_testAddCacheableDependency ports:
//
//	#[DataProvider('providerTestMerge')]
//	public function testAddCacheableDependency(BubbleableMetadata $a, $b, BubbleableMetadata $expected): void {
//	  $cache_contexts_manager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $cache_contexts_manager->method('assertValidTokens')->willReturn(TRUE);
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($container);
//
//	  $this->assertEqualsCanonicalizing($expected, $a->addCacheableDependency($b));
//	}
func BubbleableMetadataTest_testAddCacheableDependency(t *testing.T, a testkit.Args) {
	// adapt: the mocked cache_contexts_manager in the container is dropped: Go's merge does
	// not validate contexts.
	ma, expected := bubbleable(t, a.Get(0, nil)), bubbleable(t, a.Get(2, nil))
	assertBubbleable(t, expected, ma.AddCacheableDependency(bmObject(t, a.Get(1, nil))), true)
}
