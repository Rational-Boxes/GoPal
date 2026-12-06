// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/CssCollectionGrouperUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

var cssGrouper asset.CSSCollectionGrouper

// assertContainsEquals is assertContainsEquals(): some element == needle.
func assertContainsEquals(t *testing.T, needle any, haystack any) {
	t.Helper()
	for _, v := range haystack.(*phparray.Array).All() {
		if phparray.LooseEqual(needle, v) {
			return
		}
	}
	t.Errorf("assertContainsEquals: %v not in %v", needle, haystack)
}

// CssCollectionGrouperUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->grouper = new CssCollectionGrouper();
//	}
func CssCollectionGrouperUnitTest_setUp(t *testing.T) {
	cssGrouper = asset.CSSCollectionGrouper{}
}

// CssCollectionGrouperUnitTest_testGrouper ports:
//
//	public function testGrouper(): void {
//	  $css_assets = [
//	    'system.base.css' => [
//	      'group' => -100,
//	      'type' => 'file',
//	      'weight' => 0.012,
//	      'media' => 'all',
//	      'preprocess' => TRUE,
//	      'data' => 'core/modules/system/system.base.css',
//	      'basename' => 'system.base.css',
//	    ],
//	    'js.module.css' => [
//	      'group' => -100,
//	      'type' => 'file',
//	      'weight' => 0.013,
//	      'media' => 'all',
//	      'preprocess' => TRUE,
//	      'data' => 'core/modules/system/js.module.css',
//	      'basename' => 'js.module.css',
//	    ],
//	    'jquery.ui.core.css' => [
//	      'group' => -100,
//	      'type' => 'file',
//	      'weight' => 0.004,
//	      'media' => 'screen',
//	      'preprocess' => TRUE,
//	      'data' => 'core/misc/ui/themes/base/jquery.ui.core.css',
//	      'basename' => 'jquery.ui.core.css',
//	    ],
//	    'field.css' => [
//	      'group' => 0,
//	      'type' => 'file',
//	      'weight' => 0.011,
//	      'media' => 'all',
//	      'preprocess' => TRUE,
//	      'data' => 'core/modules/field/theme/field.css',
//	      'basename' => 'field.css',
//	    ],
//	    'external.css' => [
//	      'group' => 0,
//	      'type' => 'external',
//	      'weight' => 0.009,
//	      'media' => 'all',
//	      'preprocess' => TRUE,
//	      'data' => 'http://example.com/external.css',
//	      'basename' => 'external.css',
//	    ],
//	    'elements.css' => [
//	      'group' => 100,
//	      'media' => 'all',
//	      'type' => 'file',
//	      'weight' => 0.001,
//	      'preprocess' => TRUE,
//	      'data' => 'core/themes/example/css/base/elements.css',
//	      'basename' => 'elements.css',
//	    ],
//	    'print.css' => [
//	      'group' => 100,
//	      'media' => 'print',
//	      'type' => 'file',
//	      'weight' => 0.003,
//	      'preprocess' => TRUE,
//	      'data' => 'core/themes/example/css/print.css',
//	      'basename' => 'print.css',
//	    ],
//	  ];
//
//	  $groups = $this->grouper->group($css_assets);
//
//	  $this->assertCount(5, $groups, "5 groups created.");
//
//	  // Check group 1.
//	  $group = $groups[0];
//	  $this->assertSame(-100, $group['group']);
//	  $this->assertSame('file', $group['type']);
//	  $this->assertSame('all', $group['media']);
//	  $this->assertTrue($group['preprocess']);
//	  $this->assertCount(3, $group['items']);
//	  $this->assertContainsEquals($css_assets['system.base.css'], $group['items']);
//	  $this->assertContainsEquals($css_assets['js.module.css'], $group['items']);
//
//	  // Check group 2.
//	  $group = $groups[1];
//	  $this->assertSame(0, $group['group']);
//	  $this->assertSame('file', $group['type']);
//	  $this->assertSame('all', $group['media']);
//	  $this->assertTrue($group['preprocess']);
//	  $this->assertCount(1, $group['items']);
//	  $this->assertContainsEquals($css_assets['field.css'], $group['items']);
//
//	  // Check group 3.
//	  $group = $groups[2];
//	  $this->assertSame(0, $group['group']);
//	  $this->assertSame('external', $group['type']);
//	  $this->assertSame('all', $group['media']);
//	  $this->assertTrue($group['preprocess']);
//	  $this->assertCount(1, $group['items']);
//	  $this->assertContainsEquals($css_assets['external.css'], $group['items']);
//
//	  // Check group 4.
//	  $group = $groups[3];
//	  $this->assertSame(100, $group['group']);
//	  $this->assertSame('file', $group['type']);
//	  $this->assertSame('all', $group['media']);
//	  $this->assertTrue($group['preprocess']);
//	  $this->assertCount(1, $group['items']);
//	  $this->assertContainsEquals($css_assets['elements.css'], $group['items']);
//
//	  // Check group 5.
//	  $group = $groups[4];
//	  $this->assertSame(100, $group['group']);
//	  $this->assertSame('file', $group['type']);
//	  $this->assertSame('print', $group['media']);
//	  $this->assertTrue($group['preprocess']);
//	  $this->assertCount(1, $group['items']);
//	  $this->assertContainsEquals($css_assets['print.css'], $group['items']);
//	}
func CssCollectionGrouperUnitTest_testGrouper(t *testing.T) {
	item := func(group int64, typ string, weight float64, media, data, basename string) testkit.Map {
		return testkit.Map{{Key: "group", Value: group}, {Key: "type", Value: typ}, {Key: "weight", Value: weight}, {Key: "media", Value: media},
			{Key: "preprocess", Value: true}, {Key: "data", Value: data}, {Key: "basename", Value: basename}}
	}
	cssAssets := testkit.Parse(
		"system.base.css", item(-100, "file", 0.012, "all", "core/modules/system/system.base.css", "system.base.css"),
		"js.module.css", item(-100, "file", 0.013, "all", "core/modules/system/js.module.css", "js.module.css"),
		"jquery.ui.core.css", item(-100, "file", 0.004, "screen", "core/misc/ui/themes/base/jquery.ui.core.css", "jquery.ui.core.css"),
		"field.css", item(0, "file", 0.011, "all", "core/modules/field/theme/field.css", "field.css"),
		"external.css", item(0, "external", 0.009, "all", "http://example.com/external.css", "external.css"),
		"elements.css", item(100, "file", 0.001, "all", "core/themes/example/css/base/elements.css", "elements.css"),
		"print.css", item(100, "file", 0.003, "print", "core/themes/example/css/print.css", "print.css"),
	)
	groups := cssGrouper.Group(cssAssets)
	assertCount(t, 5, groups)
	check := func(i int, group int64, typ, media string, count int, members ...string) {
		t.Helper()
		g := groups.Value(i)
		assertSame(t, group, at(g, "group"))
		assertSame(t, typ, at(g, "type"))
		assertSame(t, media, at(g, "media"))
		assertSame(t, true, at(g, "preprocess"))
		assertCount(t, count, at(g, "items"))
		for _, m := range members {
			assertContainsEquals(t, cssAssets.Value(m), at(g, "items"))
		}
	}
	check(0, -100, "file", "all", 3, "system.base.css", "js.module.css")
	check(1, 0, "file", "all", 1, "field.css")
	check(2, 0, "external", "all", 1, "external.css")
	check(3, 100, "file", "all", 1, "elements.css")
	check(4, 100, "file", "print", 1, "print.css")
}
