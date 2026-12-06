// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/BubbleableMetadataTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// BubbleableMetadataTest_testApplyTo ports:
//
//	#[DataProvider('providerTestApplyTo')]
//	public function testApplyTo(BubbleableMetadata $metadata, array $render_array, array $expected): void {
//	  $this->assertNull($metadata->applyTo($render_array));
//	  $this->assertEquals($expected, $render_array);
//	}
func BubbleableMetadataTest_testApplyTo(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// BubbleableMetadataTest_testCreateFromRenderArray ports:
//
//	#[DataProvider('providerTestCreateFromRenderArray')]
//	public function testCreateFromRenderArray(array $render_array, BubbleableMetadata $expected): void {
//	  $this->assertEquals($expected, BubbleableMetadata::createFromRenderArray($render_array));
//	}
func BubbleableMetadataTest_testCreateFromRenderArray(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// BubbleableMetadataTest_testMergeAttachmentsHtmlHeadMerging ports:
//
//	#[DataProvider('providerTestMergeAttachmentsHtmlHeadMerging')]
//	public function testMergeAttachmentsHtmlHeadMerging($a, $b, $expected): void {
//	  $this->assertSame($expected, BubbleableMetadata::mergeAttachments($a, $b));
//	}
func BubbleableMetadataTest_testMergeAttachmentsHtmlHeadMerging(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// BubbleableMetadataTest_testMergeAttachmentsHtmlHeadLinkMerging ports:
//
//	#[DataProvider('providerTestMergeAttachmentsHtmlHeadLinkMerging')]
//	public function testMergeAttachmentsHtmlHeadLinkMerging($a, $b, $expected): void {
//	  $this->assertSame($expected, BubbleableMetadata::mergeAttachments($a, $b));
//	}
func BubbleableMetadataTest_testMergeAttachmentsHtmlHeadLinkMerging(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// BubbleableMetadataTest_testMergeAttachmentsHttpHeaderMerging ports:
//
//	#[DataProvider('providerTestMergeAttachmentsHttpHeaderMerging')]
//	public function testMergeAttachmentsHttpHeaderMerging($a, $b, $expected): void {
//	  $this->assertSame($expected, BubbleableMetadata::mergeAttachments($a, $b));
//	}
func BubbleableMetadataTest_testMergeAttachmentsHttpHeaderMerging(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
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
	testkit.TODO(t)
}
