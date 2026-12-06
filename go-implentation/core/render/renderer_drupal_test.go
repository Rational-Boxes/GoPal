// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/RendererTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"sort"
	"testing"

	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// testAccessResult is AccessResult::allowed() / forbidden(), with cacheability (core/access is
// not ported yet).
type testAccessResult struct {
	allowed  bool
	contexts []string
	tags     []string
}

func (a testAccessResult) IsAllowed() bool         { return a.allowed }
func (a testAccessResult) CacheContexts() []string { return a.contexts }
func (a testAccessResult) CacheTags() []string     { return a.tags }
func (a testAccessResult) CacheMaxAge() int        { return cache.Permanent }

var _ cache.Dependency = testAccessResult{}

// preRenderPrinted is TestCallables::preRenderPrinted().
func preRenderPrinted(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
	elements.Set("#printed", true)
	return elements, nil
}

// lazyBuilder is TestCallables::lazyBuilder().
func lazyBuilder(ctx context.Context, args []any) (*phparray.Array, error) {
	build := phparray.Of("content", phparray.Of("#markup", "Content"))
	if args[0] == true {
		build.Set("#type", "details")
	}
	return build, nil
}

// accessValue resolves providerAccessValues()'s values.
func accessValue(v any) any {
	if p, ok := v.(testkit.PHP); ok {
		return testAccessResult{allowed: p.Source == "AccessResult::allowed()"}
	}
	return v
}

// assertAccess is RendererTest::assertAccess().
func assertAccess(t *testing.T, build *phparray.Array, access any) {
	t.Helper()
	sensitiveContent := testkit.RandomMachineName(t, 8)
	build.Set("#markup", sensitiveContent)
	out := renderRoot(t, build)
	if a, ok := access.(render.AccessResult); (ok && a.IsAllowed()) || access == true {
		assert.Same(t, sensitiveContent, out)
	} else {
		assert.Same(t, "", out)
	}
}

func renderRoot(t *testing.T, build *phparray.Array) string {
	t.Helper()
	out, err := renderer.RenderRoot(context.Background(), build)
	if err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// containerTheme is the mocks' container: '<div' . new Attribute($vars['#attributes']) . '>' .
// $vars['#children'] . "</div>\n".
func containerTheme(vars *phparray.Array) string {
	attrs, _ := vars.Value("#attributes").(*phparray.Array)
	return "<div" + coretemplate.NewAttribute(attrs).String() + ">" + str(vars.Value("#children")) + "</div>\n"
}

func str(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case interface{ String() string }:
		return x.String()
	}
	return phparray.ScalarString(v)
}

// renderBasicSetup is the setup closure of providerTestRenderBasic()'s case name, and a value
// that replaces the expected output (” when it is the provider's).
func renderBasicSetup(t *testing.T, name string) string {
	switch name {
	case "#28":
		themeManager.expect = 2
		themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
			if hook == "container" {
				return containerTheme(vars), true
			}
			return str(vars.Value("#foo")) + str(vars.Value("#bar")), true
		}
	case "#29", "#30":
		themeManager.expect = 2
		themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
			if hook == "container" {
				return containerTheme(vars), true
			}
			attrs := phparray.Of("href", vars.Value("#url"))
			if a, ok := vars.Value("#attributes").(*phparray.Array); ok {
				for k, v := range a.All() {
					if !attrs.Has(k) {
						attrs.Set(k, v)
					}
				}
			}
			return "<a" + coretemplate.NewAttribute(attrs).String() + ">" + str(vars.Value("#title")) + "</a>", true
		}
	case "#31":
		themeManager.expect = 2
		themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
			assert.Equal[any](t, "container", hook)
			return containerTheme(vars), true
		}
	case "#32":
		themeManager.expect = 1
		themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
			assert.Equal[any](t, phparray.List("container"), hook)
			return containerTheme(vars), true
		}
	case "#33", "#34":
		themeManager.expect = 1
		themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
			assert.Equal[any](t, phparray.List("suggestion_not_implemented"), hook)
			return nil, false
		}
	case "#35", "#36":
		out := testkit.RandomMachineName(t, 8)
		themeManager.expect = 1
		themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
			assert.Equal[any](t, phparray.List("common_test_empty"), hook)
			return out, true
		}
		return out
	case "#37":
		themeManager.expect = 1
		themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
			assert.Equal[any](t, "common_test_foo", hook)
			return "foobar", true
		}
	case "#38", "#39", "#40":
		themeManager.expect = 0
	}
	return ""
}

// renderBasicBuild converts providerTestRenderBasic()'s build, resolving its PHP values.
func renderBasicBuild(t *testing.T, v any) any {
	appendScript := func(key string) render.PreRenderFunc {
		return func(ctx context.Context, el *phparray.Array) (*phparray.Array, error) {
			el.Set(key, str(el.Value(key))+`<script>alert("bar");</script>`)
			return el, nil
		}
	}
	var resolve func(v any) any
	resolve = func(v any) any {
		switch x := v.(type) {
		case testkit.PHP:
			switch {
			case x.Source == "Markup::create('<em>foo</em>')":
				return render.CreateMarkup("<em>foo</em>")
			case strings.Contains(x.Source, "$elements['#markup'] .="):
				return appendScript("#markup")
			case strings.Contains(x.Source, "$elements['#plain_text'] .="):
				return appendScript("#plain_text")
			}
			t.Fatalf("unresolved PHP value %s", x.Source)
		case testkit.List:
			if len(x) == 2 {
				if n, ok := x[0].(testkit.New); ok && n.Class == `Drupal\Tests\Core\Render\TestCallables` && x[1] == "preRenderPrinted" {
					return render.PreRenderFunc(preRenderPrinted)
				}
			}
			out := phparray.New()
			for _, e := range x {
				out.Append(resolve(e))
			}
			return out
		case testkit.Map:
			out := phparray.New()
			for _, p := range x {
				out.Set(testkit.Array(p.Key), resolve(p.Value))
			}
			return out
		}
		return v
	}
	return resolve(v)
}

var _ crender.Markup = (*render.Markup)(nil)

// RendererTest_testRenderBasic ports:
//
//	#[DataProvider('providerTestRenderBasic')]
//	public function testRenderBasic($build, $expected, ?callable $setup_code = NULL): void {
//	  if (isset($setup_code)) {
//	    $setup_code = $setup_code->bindTo($this);
//	    $setup_code($this->themeManager, $this);
//	  }
//
//	  if (isset($build['#markup'])) {
//	    $this->assertNotInstanceOf(MarkupInterface::class, $build['#markup']);
//	  }
//	  $render_output = $this->renderer->renderRoot($build);
//	  $this->assertSame($expected, (string) $render_output);
//	  if ($render_output !== '') {
//	    $this->assertInstanceOf(MarkupInterface::class, $render_output);
//	    $this->assertInstanceOf(MarkupInterface::class, $build['#markup']);
//	  }
//	}
func RendererTest_testRenderBasic(t *testing.T, a testkit.Args) {
	expected := a.Get(1, nil)
	if a.Has(2) {
		if out := renderBasicSetup(t, t.Name()[strings.LastIndex(t.Name(), "/")+1:]); out != "" {
			expected = out
		}
	}
	build, _ := renderBasicBuild(t, a.Get(0, nil)).(*phparray.Array)
	if build == nil {
		// NULL and '' render as ''.
		assert.Same(t, expected, "")
		return
	}
	if m, ok := build.Get("#markup"); ok && m != nil {
		_, isMarkup := m.(crender.Markup)
		assert.False(t, isMarkup)
	}
	out, err := renderer.RenderRoot(context.Background(), build)
	assert.NoError(t, err)
	assert.Same(t, expected, out.String())
	if out.String() != "" {
		_, isMarkup := build.Value("#markup").(crender.Markup)
		assert.True(t, isMarkup)
	}
}

// RendererTest_testRenderSorting ports:
//
//	public function testRenderSorting(): void {
//	  $first = $this->randomMachineName();
//	  $second = $this->randomMachineName();
//	  // Build an array with '#weight' set for each element.
//	  $elements = [
//	    'second' => [
//	      '#weight' => 10,
//	      '#markup' => $second,
//	    ],
//	    'first' => [
//	      '#weight' => 0,
//	      '#markup' => $first,
//	    ],
//	  ];
//	  $output = (string) $this->renderer->renderRoot($elements);
//
//	  // The lowest weight element should appear last in $output.
//	  $this->assertGreaterThan(strpos($output, $first), strpos($output, $second));
//
//	  // Confirm that the $elements array has '#sorted' set to TRUE.
//	  $this->assertTrue($elements['#sorted'], "'#sorted' => TRUE was added to the array");
//
//	  // Pass $elements through \Drupal\Core\Render\Element::children() and
//	  // ensure it remains sorted in the correct order.
//	  // \Drupal::service('renderer')->render() will return an empty string if
//	  // used on the same array in the same request.
//	  $children = Element::children($elements);
//	  $this->assertSame('first', array_shift($children), 'Child found in the correct order.');
//	  $this->assertSame('second', array_shift($children), 'Child found in the correct order.');
//	}
func RendererTest_testRenderSorting(t *testing.T) {
	first, second := testkit.RandomMachineName(t, 8), testkit.RandomMachineName(t, 8)
	elements := phparray.Of(
		"second", phparray.Of("#weight", int64(10), "#markup", second),
		"first", phparray.Of("#weight", int64(0), "#markup", first),
	)
	output := renderRoot(t, elements)

	// The lowest weight element should appear last in $output.
	assert.True(t, strings.Index(output, second) > strings.Index(output, first))

	// Confirm that the $elements array has '#sorted' set to TRUE.
	assert.Same(t, true, elements.Value("#sorted"), "'#sorted' => TRUE was added to the array")

	children, err := render.Children(elements, false)
	assert.NoError(t, err)
	assert.Same(t, "first", children[0], "Child found in the correct order.")
	assert.Same(t, "second", children[1], "Child found in the correct order.")
}

// RendererTest_testRenderSortingWithSetHashSorted ports:
//
//	public function testRenderSortingWithSetHashSorted(): void {
//	  $first = $this->randomMachineName();
//	  $second = $this->randomMachineName();
//	  // The same array structure again, but with #sorted set to TRUE.
//	  $elements = [
//	    'second' => [
//	      '#weight' => 10,
//	      '#markup' => $second,
//	    ],
//	    'first' => [
//	      '#weight' => 0,
//	      '#markup' => $first,
//	    ],
//	    '#sorted' => TRUE,
//	  ];
//	  $output = (string) $this->renderer->renderRoot($elements);
//
//	  // The elements should appear in output in the same order as the array.
//	  $this->assertLessThan(strpos($output, $first), strpos($output, $second));
//	}
func RendererTest_testRenderSortingWithSetHashSorted(t *testing.T) {
	first, second := testkit.RandomMachineName(t, 8), testkit.RandomMachineName(t, 8)
	elements := phparray.Of(
		"second", phparray.Of("#weight", int64(10), "#markup", second),
		"first", phparray.Of("#weight", int64(0), "#markup", first),
		"#sorted", true,
	)
	output := renderRoot(t, elements)

	// The elements should appear in output in the same order as the array.
	assert.True(t, strings.Index(output, second) < strings.Index(output, first))
}

// RendererTest_testElementDefaultsAdded ports:
//
//	public function testElementDefaultsAdded(): void {
//	  $build = ['#type' => 'details'];
//	  $this->renderer->renderInIsolation($build);
//	  $this->assertTrue($build['#defaults_loaded'], "An element with a type had said type's defaults loaded.");
//
//	  $build = [
//	    '#lazy_builder' => [
//	      'Drupal\Tests\Core\Render\TestCallables::lazyBuilder',
//	      [FALSE],
//	    ],
//	    '#create_placeholder' => FALSE,
//	  ];
//
//	  $this->renderer->renderInIsolation($build);
//	  $this->assertArrayNotHasKey('#defaults_loaded', $build, "A lazy builder that did not set a type had no type defaults loaded.");
//
//	  $build = [
//	    '#lazy_builder' => [
//	      'Drupal\Tests\Core\Render\TestCallables::lazyBuilder',
//	      [TRUE],
//	    ],
//	    '#create_placeholder' => FALSE,
//	  ];
//
//	  $this->renderer->renderInIsolation($build);
//	  $this->assertTrue($build['#defaults_loaded'], "A lazy builder that set a type had said type's defaults loaded.");
//	}
func RendererTest_testElementDefaultsAdded(t *testing.T) {
	ctx := context.Background()
	themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) { return "", true }
	build := phparray.Of("#type", "details")
	_, err := renderer.RenderInIsolation(ctx, build)
	assert.NoError(t, err)
	assert.Same(t, true, build.Value("#defaults_loaded"), "An element with a type had said type's defaults loaded.")

	build = phparray.Of("#lazy_builder", phparray.List(render.LazyBuilderFunc(lazyBuilder), phparray.List(false)), "#create_placeholder", false)
	_, err = renderer.RenderInIsolation(ctx, build)
	assert.NoError(t, err)
	assert.False(t, build.Has("#defaults_loaded"), "A lazy builder that did not set a type had no type defaults loaded.")

	build = phparray.Of("#lazy_builder", phparray.List(render.LazyBuilderFunc(lazyBuilder), phparray.List(true)), "#create_placeholder", false)
	_, err = renderer.RenderInIsolation(ctx, build)
	assert.NoError(t, err)
	assert.Same(t, true, build.Value("#defaults_loaded"), "A lazy builder that set a type had said type's defaults loaded.")
}

// RendererTest_testRenderWithPresetAccess ports:
//
//	#[DataProvider('providerAccessValues')]
//	public function testRenderWithPresetAccess($access): void {
//	  $build = [
//	    '#access' => $access,
//	  ];
//
//	  $this->assertAccess($build, $access);
//	}
func RendererTest_testRenderWithPresetAccess(t *testing.T, a testkit.Args) {
	access := accessValue(a.Get(0, nil))
	assertAccess(t, phparray.Of("#access", access), access)
}

// RendererTest_testRenderWithAccessCallbackCallable ports:
//
//	#[DataProvider('providerAccessValues')]
//	public function testRenderWithAccessCallbackCallable($access): void {
//	  $build = [
//	    '#access_callback' => function () use ($access) {
//	      return $access;
//	    },
//	  ];
//
//	  $this->assertAccess($build, $access);
//	}
func RendererTest_testRenderWithAccessCallbackCallable(t *testing.T, a testkit.Args) {
	access := accessValue(a.Get(0, nil))
	build := phparray.Of("#access_callback", render.AccessCallbackFunc(func(ctx context.Context, el *phparray.Array) (any, error) {
		return access, nil
	}))
	assertAccess(t, build, access)
}

// RendererTest_testRenderWithAccessPropertyAndCallback ports:
//
//	#[DataProvider('providerAccessValues')]
//	public function testRenderWithAccessPropertyAndCallback($access): void {
//	  $build = [
//	    '#access' => $access,
//	    '#access_callback' => function () {
//	      return TRUE;
//	    },
//	  ];
//
//	  $this->assertAccess($build, $access);
//	}
func RendererTest_testRenderWithAccessPropertyAndCallback(t *testing.T, a testkit.Args) {
	access := accessValue(a.Get(0, nil))
	build := phparray.Of("#access", access, "#access_callback", render.AccessCallbackFunc(func(ctx context.Context, el *phparray.Array) (any, error) {
		return true, nil
	}))
	assertAccess(t, build, access)
}

// RendererTest_testRenderWithAccessControllerResolved ports:
//
//	#[DataProvider('providerAccessValues')]
//	public function testRenderWithAccessControllerResolved($access): void {
//
//	  switch ($access) {
//	    case AccessResult::allowed():
//	      $method = 'accessResultAllowed';
//	      break;
//
//	    case AccessResult::forbidden():
//	      $method = 'accessResultForbidden';
//	      break;
//
//	    case FALSE:
//	      $method = 'accessFalse';
//	      break;
//
//	    case TRUE:
//	      $method = 'accessTrue';
//	      break;
//	  }
//
//	  $build = [
//	    '#access_callback' => 'Drupal\Tests\Core\Render\TestAccessClass::' . $method,
//	  ];
//
//	  $this->assertAccess($build, $access);
//	}
func RendererTest_testRenderWithAccessControllerResolved(t *testing.T, a testkit.Args) {
	access := accessValue(a.Get(0, nil))
	var method string
	switch v := access.(type) {
	case testAccessResult:
		method = map[bool]string{true: "accessResultAllowed", false: "accessResultForbidden"}[v.allowed]
	case bool:
		method = map[bool]string{true: "accessTrue", false: "accessFalse"}[v]
	}
	// TestAccessClass's methods, named as PHP callables.
	renderer.Callbacks = map[string]any{}
	for name, result := range map[string]any{
		"accessTrue": true, "accessFalse": false,
		"accessResultAllowed": testAccessResult{allowed: true}, "accessResultForbidden": testAccessResult{allowed: false},
	} {
		result := result
		renderer.Callbacks[`Drupal\Tests\Core\Render\TestAccessClass::`+name] = render.AccessCallbackFunc(func(ctx context.Context, el *phparray.Array) (any, error) {
			return result, nil
		})
	}
	build := phparray.Of("#access_callback", `Drupal\Tests\Core\Render\TestAccessClass::`+method)
	assertAccess(t, build, access)
}

// RendererTest_testRenderAccessCacheabilityDependencyInheritance ports:
//
//	public function testRenderAccessCacheabilityDependencyInheritance(): void {
//	  $build = [
//	    '#access' => AccessResult::allowed()->addCacheContexts(['user']),
//	  ];
//
//	  $this->renderer->renderInIsolation($build);
//
//	  $this->assertEqualsCanonicalizing(['languages:language_interface', 'theme', 'user'], $build['#cache']['contexts']);
//	}
func RendererTest_testRenderAccessCacheabilityDependencyInheritance(t *testing.T) {
	build := phparray.Of("#access", testAccessResult{allowed: true, contexts: []string{"user"}})
	_, err := renderer.RenderInIsolation(context.Background(), build)
	assert.NoError(t, err)
	var contexts []string
	for _, v := range build.Value("#cache").(*phparray.Array).Value("contexts").(*phparray.Array).Values() {
		contexts = append(contexts, str(v))
	}
	sort.Strings(contexts)
	assert.Equal(t, []string{"languages:language_interface", "theme", "user"}, contexts)
}

// RendererTest_testRenderTwice ports:
//
//	#[DataProvider('providerRenderTwice')]
//	public function testRenderTwice($build): void {
//	  $this->assertEquals('kittens', $this->renderer->renderRoot($build));
//	  $this->assertEquals('kittens', $build['#markup']);
//	  $this->assertEquals(['kittens-147'], $build['#cache']['tags']);
//	  $this->assertTrue($build['#printed']);
//
//	  // We don't want to reprint already printed render arrays.
//	  $this->assertEquals('', $this->renderer->renderRoot($build));
//	}
func RendererTest_testRenderTwice(t *testing.T, a testkit.Args) {
	build := testkit.ToArray(a.Get(0, nil))
	assert.Equal(t, "kittens", renderRoot(t, build))
	assert.Equal(t, "kittens", str(build.Value("#markup")))
	assert.Equal[any](t, phparray.List("kittens-147"), build.Value("#cache").(*phparray.Array).Value("tags"))
	assert.Same(t, true, build.Value("#printed"))

	// We don't want to reprint already printed render arrays.
	assert.Equal(t, "", renderRoot(t, build))
}

// RendererTest_testRenderChildrenAccess ports:
//
//	public function testRenderChildrenAccess(): void {
//	  $build = [
//	    '#access' => FALSE,
//	    '#render_children' => TRUE,
//	    'child' => [
//	      '#markup' => 'kittens',
//	    ],
//	  ];
//
//	  $this->assertEquals('', $this->renderer->renderRoot($build));
//	}
func RendererTest_testRenderChildrenAccess(t *testing.T) {
	build := phparray.Of(
		"#access", false,
		"#render_children", true,
		"child", phparray.Of("#markup", "kittens"),
	)
	assert.Equal(t, "", renderRoot(t, build))
}

// RendererTest_testRenderWithoutThemeArguments ports:
//
//	public function testRenderWithoutThemeArguments(): void {
//	  $element = [
//	    '#theme' => 'common_test_foo',
//	  ];
//
//	  $this->themeManager->expects($this->once())
//	    ->method('render')
//	    ->with('common_test_foo', $this->defaultThemeVars + $element)
//	    ->willReturn('foobar');
//
//	  // Test that defaults work.
//	  $this->assertEquals('foobar', $this->renderer->renderRoot($element), 'Defaults work');
//	}
func RendererTest_testRenderWithoutThemeArguments(t *testing.T) {
	element := phparray.Of("#theme", "common_test_foo")
	want := defaultThemeVars()
	for k, v := range element.All() {
		want.Set(k, v)
	}
	themeManager.expect = 1
	themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
		assert.Equal[any](t, "common_test_foo", hook)
		assert.Equal(t, want, vars)
		return "foobar", true
	}

	// Test that defaults work.
	assert.Equal(t, "foobar", renderRoot(t, element), "Defaults work")
}

// RendererTest_testRenderWithThemeArguments ports:
//
//	public function testRenderWithThemeArguments(): void {
//	  $element = [
//	    '#theme' => 'common_test_foo',
//	    '#foo' => $this->randomMachineName(),
//	    '#bar' => $this->randomMachineName(),
//	  ];
//
//	  $this->themeManager->expects($this->once())
//	    ->method('render')
//	    ->with('common_test_foo', $this->defaultThemeVars + $element)
//	    ->willReturnCallback(function ($hook, $vars) {
//	      return $vars['#foo'] . $vars['#bar'];
//	    });
//
//	  // Tests that passing arguments to the theme function works.
//	  $this->assertEquals($this->renderer->renderRoot($element), $element['#foo'] . $element['#bar'], 'Passing arguments to theme functions works');
//	}
func RendererTest_testRenderWithThemeArguments(t *testing.T) {
	element := phparray.Of("#theme", "common_test_foo", "#foo", testkit.RandomMachineName(t, 8), "#bar", testkit.RandomMachineName(t, 8))
	want := defaultThemeVars()
	for k, v := range element.All() {
		want.Set(k, v)
	}
	themeManager.expect = 1
	themeManager.fn = func(hook any, vars *phparray.Array) (any, bool) {
		assert.Equal[any](t, "common_test_foo", hook)
		assert.Equal(t, want, vars)
		return str(vars.Value("#foo")) + str(vars.Value("#bar")), true
	}

	// Tests that passing arguments to the theme function works.
	foo, bar := str(element.Value("#foo")), str(element.Value("#bar"))
	assert.Equal(t, renderRoot(t, element), foo+bar, "Passing arguments to theme functions works")
}

// RendererTest_testRenderCache ports:
//
//	#[DataProvider('providerRenderCache')]
//	public function testRenderCache($child_access, $expected_tags): void {
//	  $this->setUpRequest();
//	  $this->setUpMemoryCache();
//
//	  // Create an empty element.
//	  $test_element = [
//	    '#cache' => [
//	      'keys' => ['render_cache_test'],
//	      'tags' => ['render_cache_tag'],
//	    ],
//	    '#markup' => '',
//	    'child' => [
//	      '#access' => $child_access,
//	      '#cache' => [
//	        'keys' => ['render_cache_test_child'],
//	        'tags' => ['render_cache_tag_child:1', 'render_cache_tag_child:2'],
//	      ],
//	      '#markup' => '',
//	    ],
//	  ];
//
//	  // Render the element and confirm that it goes through the rendering
//	  // process (which will set $element['#printed']).
//	  $element = $test_element;
//	  $this->renderer->renderRoot($element);
//	  $this->assertTrue(isset($element['#printed']), 'No cache hit');
//
//	  // Render the element again and confirm that it is retrieved from the cache
//	  // instead (so $element['#printed'] will not be set).
//	  $element = $test_element;
//	  $this->renderer->renderRoot($element);
//	  $this->assertFalse(isset($element['#printed']), 'Cache hit');
//
//	  // Test that cache tags are correctly collected from the render element,
//	  // including the ones from its subchild.
//	  $this->assertEquals($expected_tags, $element['#cache']['tags'], 'Cache tags were collected from the element and its subchild.');
//
//	  // The cache item also has a 'rendered' cache tag.
//	  $cache_item = $this->cacheFactory->get('render')->get(['render_cache_test'], CacheableMetadata::createFromRenderArray($element));
//	  $this->assertSame(Cache::mergeTags($expected_tags, ['rendered']), $cache_item->tags);
//	}
func RendererTest_testRenderCache(t *testing.T, a testkit.Args) {
	// providerRenderCache()'s PHP value is AccessResult::forbidden()->addCacheTags([…]).
	var childAccess any
	if p, ok := a.Get(0, nil).(testkit.PHP); ok {
		if !strings.HasPrefix(p.Source, "AccessResult::forbidden()") {
			t.Fatalf("unresolved PHP value %s", p.Source)
		}
		childAccess = testAccessResult{allowed: false, tags: []string{"render_cache_tag_child_access:1", "render_cache_tag_child_access:2"}}
	}
	expectedTags := testkit.ToArray(a.Get(1, nil))
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)

	// Create an empty element.
	testElement := phparray.Of(
		"#cache", phparray.Of(
			"keys", phparray.List("render_cache_test"),
			"tags", phparray.List("render_cache_tag"),
		),
		"#markup", "",
		"child", phparray.Of(
			"#access", childAccess,
			"#cache", phparray.Of(
				"keys", phparray.List("render_cache_test_child"),
				"tags", phparray.List("render_cache_tag_child:1", "render_cache_tag_child:2"),
			),
			"#markup", "",
		),
	)

	// Render the element and confirm that it goes through the rendering
	// process (which will set $element['#printed']).
	element := testElement.Copy()
	_, err := renderer.RenderRoot(testCtx, element)
	assert.NoError(t, err)
	assert.True(t, element.Has("#printed") && element.Value("#printed") != nil, "No cache hit")

	// Render the element again and confirm that it is retrieved from the cache
	// instead (so $element['#printed'] will not be set).
	element = testElement.Copy()
	_, err = renderer.RenderRoot(testCtx, element)
	assert.NoError(t, err)
	assert.False(t, element.Has("#printed") && element.Value("#printed") != nil, "Cache hit")

	// Test that cache tags are correctly collected from the render element,
	// including the ones from its subchild.
	assert.Equal[any](t, expectedTags, element.Value("#cache").(*phparray.Array).Value("tags"), "Cache tags were collected from the element and its subchild.")

	// The cache item also has a 'rendered' cache tag.
	cacheItem, err := cacheFactory.get("render").Get(testCtx, []string{"render_cache_test"}, metadataFromRenderArray(element))
	assert.NoError(t, err)
	if cacheItem == nil {
		t.Fatal("render_cache_test is not cached")
	}
	assert.Same(t, cache.MergeTags(stringList(expectedTags), []string{"rendered"}), cacheItem.Tags)
}

// RendererTest_testRenderCacheMaxAge ports:
//
//	#[DataProvider('providerTestRenderCacheMaxAge')]
//	public function testRenderCacheMaxAge($max_age, $is_render_cached, $render_cache_item_expire): void {
//	  $this->setUpRequest();
//	  $this->setUpMemoryCache();
//
//	  $element = [
//	    '#cache' => [
//	      'keys' => ['render_cache_test'],
//	      'max-age' => $max_age,
//	    ],
//	    '#markup' => '',
//	  ];
//	  $this->renderer->renderRoot($element);
//
//	  $cache_item = $this->cacheFactory->get('render')->get(['render_cache_test'], CacheableMetadata::createFromRenderArray($element));
//	  if (!$is_render_cached) {
//	    $this->assertFalse($cache_item);
//	  }
//	  else {
//	    $this->assertNotFalse($cache_item);
//	    $this->assertSame($render_cache_item_expire, $cache_item->expire);
//	  }
//	}
func RendererTest_testRenderCacheMaxAge(t *testing.T, a testkit.Args) {
	maxAge := a.Get(0, nil)
	isRenderCached := a.Bool(1)
	renderCacheItemExpire := a.Get(2, nil)
	if p, ok := renderCacheItemExpire.(testkit.PHP); ok {
		if p.Source != "(int) $_SERVER['REQUEST_TIME'] + 60" {
			t.Fatalf("unresolved PHP value %s", p.Source)
		}
		renderCacheItemExpire = requestTime{}.RequestTime() + 60
	}
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)

	element := phparray.Of(
		"#cache", phparray.Of(
			"keys", phparray.List("render_cache_test"),
			"max-age", maxAge,
		),
		"#markup", "",
	)
	_, err := renderer.RenderRoot(testCtx, element)
	assert.NoError(t, err)

	cacheItem, err := cacheFactory.get("render").Get(testCtx, []string{"render_cache_test"}, metadataFromRenderArray(element))
	assert.NoError(t, err)
	if !isRenderCached {
		assert.Nil(t, cacheItem)
	} else {
		if cacheItem == nil {
			t.Fatal("render_cache_test is not cached")
		}
		assert.Same(t, renderCacheItemExpire, cacheItem.Expire)
	}
}

// RendererTest_testRenderCacheProperties ports:
//
//	#[DataProvider('providerTestRenderCacheProperties')]
//	public function testRenderCacheProperties(array $expected_results): void {
//	  $this->setUpRequest();
//	  $this->setUpMemoryCache();
//
//	  $element = $original = [
//	    '#cache' => [
//	      'keys' => ['render_cache_test'],
//	    ],
//	    // Collect expected property names.
//	    '#cache_properties' => array_keys(array_filter($expected_results)),
//	    'child1' => ['#markup' => Markup::create('1')],
//	    'child2' => ['#markup' => Markup::create('2')],
//	    // Mark the value as safe.
//	    '#custom_property' => Markup::create('custom_value'),
//	    '#custom_property_array' => ['custom value'],
//	  ];
//
//	  $this->renderer->renderRoot($element);
//
//	  $cache = $this->cacheFactory->get('render');
//	  $data = $cache->get(['render_cache_test'], CacheableMetadata::createFromRenderArray($element))->data;
//
//	  // Check that parent markup is ignored when caching children's markup.
//	  $this->assertEquals($data['#markup'] === '', (bool) Element::children($data));
//
//	  // Check that the element properties are cached as specified.
//	  foreach ($expected_results as $property => $expected) {
//	    $cached = !empty($data[$property]);
//	    $this->assertEquals($cached, (bool) $expected);
//	    // Check that only the #markup key is preserved for children.
//	    if ($cached) {
//	      $this->assertEquals($data[$property], $original[$property]);
//	    }
//	  }
//	  // #custom_property_array can not be a safe_cache_property.
//	  $safe_cache_properties = array_diff(Element::properties(array_filter($expected_results)), ['#custom_property_array']);
//	  foreach ($safe_cache_properties as $cache_property) {
//	    $this->assertInstanceOf(MarkupInterface::class, $data[$cache_property]);
//	  }
//	}
func RendererTest_testRenderCacheProperties(t *testing.T, a testkit.Args) {
	expectedResults := testkit.ToArray(a.Get(0, nil))
	RendererTestBase_setUpRequest(t, "GET")
	RendererTestBase_setUpMemoryCache(t)

	// Collect expected property names.
	cacheProperties := phparray.New()
	for k, v := range expectedResults.All() {
		if phparray.ToBool(v) {
			cacheProperties.Append(k)
		}
	}
	original := phparray.Of(
		"#cache", phparray.Of("keys", phparray.List("render_cache_test")),
		"#cache_properties", cacheProperties,
		"child1", phparray.Of("#markup", render.CreateMarkup("1")),
		"child2", phparray.Of("#markup", render.CreateMarkup("2")),
		// Mark the value as safe.
		"#custom_property", render.CreateMarkup("custom_value"),
		"#custom_property_array", phparray.List("custom value"),
	)
	element := original.Copy()

	_, err := renderer.RenderRoot(testCtx, element)
	assert.NoError(t, err)

	item, err := cacheFactory.get("render").Get(testCtx, []string{"render_cache_test"}, metadataFromRenderArray(element))
	assert.NoError(t, err)
	if item == nil {
		t.Fatal("render_cache_test is not cached")
	}
	data := item.Data.(*phparray.Array)

	// Check that parent markup is ignored when caching children's markup.
	// adapt: Markup::create('') is the string '' in PHP; Go keeps an empty Markup, so the
	// check compares the markup's string.
	children, err := render.Children(data, false)
	assert.NoError(t, err)
	assert.Equal(t, str(data.Value("#markup")) == "", len(children) > 0)

	// Check that the element properties are cached as specified.
	for property, expected := range expectedResults.All() {
		cached := phparray.ToBool(data.Value(property))
		assert.Equal(t, cached, phparray.ToBool(expected))
		// Check that only the #markup key is preserved for children.
		if cached && !looselyEqual(data.Value(property), original.Value(property)) {
			t.Errorf("cached %v is %s, want %s", property, dump(data.Value(property)), dump(original.Value(property)))
		}
	}
	// #custom_property_array can not be a safe_cache_property.
	for property, expected := range expectedResults.All() {
		name, _ := property.(string)
		if !phparray.ToBool(expected) || !strings.HasPrefix(name, "#") || name == "#custom_property_array" {
			continue
		}
		_, isMarkup := data.Value(name).(crender.Markup)
		assert.True(t, isMarkup, name+" is markup")
	}
}

// RendererTest_testAddCacheableDependency ports:
//
//	#[DataProvider('providerTestAddCacheableDependency')]
//	public function testAddCacheableDependency(array $build, $object, array $expected): void {
//	  $this->renderer->addCacheableDependency($build, $object);
//	  $this->assertEquals($build, $expected);
//	}
func RendererTest_testAddCacheableDependency(t *testing.T, a testkit.Args) {
	build := testkit.ToArray(a.Get(0, nil))
	expected := testkit.ToArray(a.Get(2, nil))
	var object any
	switch o := a.Get(1, nil).(type) {
	case testkit.New:
		switch o.Class {
		case `Drupal\Tests\Core\Render\TestCacheableDependency`:
			object = testCacheableDependency{contexts: testkit.ToStrings(o.Args[0]), tags: testkit.ToStrings(o.Args[1]), maxAge: int(testkit.ToInt(o.Args[2]))}
		case `Drupal\Core\Cache\CacheableMetadata`:
			m := cache.NewCacheableMetadata()
			for _, call := range o.Calls {
				if call.Method != "setCacheMaxAge" {
					t.Fatalf("unsupported call %s", call.Method)
				}
				m.SetCacheMaxAge(int(testkit.ToInt(call.Args[0])))
			}
			object = m
		default:
			t.Fatalf("unsupported class %s", o.Class)
		}
	default:
		t.Fatalf("unsupported object %T", o)
	}
	renderer.AddCacheableDependency(build, object)
	assert.Equal(t, build, expected)
}

// RendererTest_testHasRenderContext ports:
//
//	public function testHasRenderContext(): void {
//	  // Tests with no render context.
//	  $this->assertFalse($this->renderer->hasRenderContext());
//
//	  // Tests in a render context.
//	  $this->renderer->executeInRenderContext(new RenderContext(), function (): void {
//	    $this->assertTrue($this->renderer->hasRenderContext());
//	  });
//
//	  // Test that the method works with no current request.
//	  $this->requestStack->pop();
//	  $this->assertFalse($this->renderer->hasRenderContext());
//	}
func RendererTest_testHasRenderContext(t *testing.T) {
	ctx := context.Background()
	assert.False(t, renderer.HasRenderContext(ctx))

	// Tests in a render context.
	err := renderer.ExecuteInRenderContext(ctx, render.NewRenderContext(), func(ctx context.Context) error {
		assert.True(t, renderer.HasRenderContext(ctx))
		return nil
	})
	assert.NoError(t, err)

	// PHP then checks with no current request; Go keeps the context in ctx, which has none.
	assert.False(t, renderer.HasRenderContext(ctx))
}

// RendererTest_testExecuteInRenderContext ports:
//
//	public function testExecuteInRenderContext(): void {
//	  $return = $this->renderer->executeInRenderContext(new RenderContext(), function () {
//	    $fiber_callback = function () {
//
//	      // Create a #pre_render callback that renders a render array in
//	      // isolation. This has its own #pre_render callback that calls
//	      // Fiber::suspend(). This ensures that suspending a Fiber within
//	      // multiple nested calls to ::executeInRenderContext() doesn't
//	      // allow render context to get out of sync. This simulates similar
//	      // conditions to BigPipe placeholder rendering.
//	      $fiber_suspend_pre_render = function ($elements) {
//	        $fiber_suspend = function ($elements) {
//	          \Fiber::suspend();
//	          return $elements;
//	        };
//	        $build = [
//	          'foo' => [
//	            '#markup' => 'foo',
//	            '#pre_render' => [$fiber_suspend],
//	          ],
//	        ];
//	        $markup = $this->renderer->renderInIsolation($build);
//	        $elements['#markup'] = $markup;
//	        return $elements;
//	      };
//	      $build = [
//	        'foo' => [
//	          '#pre_render' => [$fiber_suspend_pre_render],
//	        ],
//	      ];
//	      return $this->renderer->render($build);
//	    };
//
//	    // Build an array of two fibers that executes the code defined above. This
//	    // ensures that Fiber::suspend() is called from within two
//	    // ::renderInIsolation() calls without either having been completed.
//	    $fibers = [];
//	    foreach ([0, 1] as $key) {
//	      $fibers[] = new \Fiber(static fn () => $fiber_callback());
//	    }
//	    while ($fibers) {
//	      foreach ($fibers as $key => $fiber) {
//	        if ($fiber->isTerminated()) {
//	          unset($fibers[$key]);
//	          continue;
//	        }
//	        if ($fiber->isSuspended()) {
//	          $fiber->resume();
//	        }
//	        else {
//	          $fiber->start();
//	        }
//	      }
//	    }
//	    return $fiber->getReturn();
//	  });
//	  $this->assertEquals(Markup::create('foo'), $return);
//	}
func RendererTest_testExecuteInRenderContext(t *testing.T) {
	// adapt: PHP's Fibers become goroutines that hand control back and forth, so only one
	// runs at a time as with fibers; Fiber::suspend() is the suspend function the fiber's
	// context carries.
	var ret crender.Markup
	err := renderer.ExecuteInRenderContext(context.Background(), render.NewRenderContext(), func(ctx context.Context) error {
		fiberCallback := func(ctx context.Context) (crender.Markup, error) {
			// Create a #pre_render callback that renders a render array in
			// isolation. This has its own #pre_render callback that calls
			// Fiber::suspend(). This ensures that suspending a Fiber within
			// multiple nested calls to ::executeInRenderContext() doesn't
			// allow render context to get out of sync. This simulates similar
			// conditions to BigPipe placeholder rendering.
			fiberSuspendPreRender := render.PreRenderFunc(func(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
				fiberSuspend := render.PreRenderFunc(func(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
					fiberSuspendFrom(ctx)()
					return elements, nil
				})
				build := phparray.Of(
					"foo", phparray.Of(
						"#markup", "foo",
						"#pre_render", phparray.List(fiberSuspend),
					),
				)
				markup, err := renderer.RenderInIsolation(ctx, build)
				if err != nil {
					return nil, err
				}
				elements.Set("#markup", markup)
				return elements, nil
			})
			build := phparray.Of(
				"foo", phparray.Of(
					"#pre_render", phparray.List(fiberSuspendPreRender),
				),
			)
			return renderer.Render(ctx, build)
		}

		// Build an array of two fibers that executes the code defined above. This
		// ensures that Fiber::suspend() is called from within two
		// ::renderInIsolation() calls without either having been completed.
		fibers := []*testFiber{}
		for range 2 {
			fibers = append(fibers, newTestFiber(ctx, fiberCallback))
		}
		var fiber *testFiber
		for len(fibers) > 0 {
			var remaining []*testFiber
			for _, fiber = range fibers {
				if fiber.terminated {
					continue
				}
				remaining = append(remaining, fiber)
				if fiber.started {
					fiber.resume()
				} else {
					fiber.start()
				}
			}
			fibers = remaining
		}
		ret = fiber.ret
		return fiber.err
	})
	assert.NoError(t, err)
	if ret == nil {
		t.Fatal("no markup returned")
	}
	assert.Equal(t, render.CreateMarkup("foo").String(), ret.String())
	_, isMarkup := ret.(crender.Markup)
	assert.True(t, isMarkup)
}

// RendererTest_testDeprecatedAccess ports:
//
//	#[IgnoreDeprecations]
//	public function testDeprecatedAccess(): void {
//	  $build = [
//	    '#markup' => 'foo',
//	    '#access' => 'bar',
//	  ];
//
//	  $this->expectUserDeprecationMessage('Using a #access value other than a boolean or an AccessResultInterface object is deprecated in drupal:11.4.0 and is removed from drupal:13.0.0. See https://www.drupal.org/node/3549344');
//	  $this->renderer->renderRoot($build);
//	}
func RendererTest_testDeprecatedAccess(t *testing.T) {
	build := phparray.Of(
		"#markup", "foo",
		"#access", "bar",
	)

	// adapt: Gopal has no E_USER_DEPRECATED notices; the deprecated #access value is
	// ignored and the element rendered, as Drupal 11 does after the notice.
	assert.Equal(t, "foo", renderRoot(t, build))
}

// testCacheableDependency is TestCacheableDependency.
type testCacheableDependency struct {
	contexts []string
	tags     []string
	maxAge   int
}

func (d testCacheableDependency) CacheContexts() []string { return d.contexts }
func (d testCacheableDependency) CacheTags() []string     { return d.tags }
func (d testCacheableDependency) CacheMaxAge() int        { return d.maxAge }

// metadataFromRenderArray is CacheableMetadata::createFromRenderArray($element).
func metadataFromRenderArray(element *phparray.Array) *cache.CacheableMetadata {
	m := cache.NewCacheableMetadata()
	c, _ := element.Value("#cache").(*phparray.Array)
	if c == nil {
		return m
	}
	m.SetCacheContexts(stringList(c.Value("contexts"))).SetCacheTags(stringList(c.Value("tags")))
	if v, ok := c.Get("max-age"); ok && v != nil {
		m.SetCacheMaxAge(int(phparray.ToInt(v)))
	}
	return m
}

type testFiberSuspendKey struct{}

// fiberSuspendFrom is Fiber::suspend() for the fiber running with ctx.
func fiberSuspendFrom(ctx context.Context) func() {
	f, _ := ctx.Value(testFiberSuspendKey{}).(*testFiber)
	if f == nil {
		return func() {}
	}
	return f.suspend
}

// testFiber is a PHP \Fiber: a goroutine that runs only between start()/resume() and the
// next suspend() or its end.
type testFiber struct {
	fn                  func(ctx context.Context) (crender.Markup, error)
	ctx                 context.Context
	toFiber, toCaller   chan struct{}
	started, terminated bool
	ret                 crender.Markup
	err                 error
}

func newTestFiber(ctx context.Context, fn func(ctx context.Context) (crender.Markup, error)) *testFiber {
	f := &testFiber{fn: fn, toFiber: make(chan struct{}), toCaller: make(chan struct{})}
	f.ctx = context.WithValue(ctx, testFiberSuspendKey{}, f)
	return f
}

func (f *testFiber) start() {
	f.started = true
	go func() {
		<-f.toFiber
		f.ret, f.err = f.fn(f.ctx)
		f.terminated = true
		f.toCaller <- struct{}{}
	}()
	f.toFiber <- struct{}{}
	<-f.toCaller
}

func (f *testFiber) resume() {
	f.toFiber <- struct{}{}
	<-f.toCaller
}

func (f *testFiber) suspend() {
	f.toCaller <- struct{}{}
	<-f.toFiber
}
