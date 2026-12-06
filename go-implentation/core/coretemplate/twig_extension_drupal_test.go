// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Template/TwigExtensionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package coretemplate_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// TwigExtensionTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->renderer = $this->createMock('\Drupal\Core\Render\RendererInterface');
//	  $this->urlGenerator = $this->createMock('\Drupal\Core\Routing\UrlGeneratorInterface');
//	  $this->themeManager = $this->createMock('\Drupal\Core\Theme\ThemeManagerInterface');
//	  $this->dateFormatter = $this->createMock('\Drupal\Core\Datetime\DateFormatterInterface');
//	  $this->fileUrlGenerator = $this->createMock(FileUrlGeneratorInterface::class);
//
//	  $this->systemUnderTest = new TwigExtension($this->renderer, $this->urlGenerator, $this->themeManager, $this->dateFormatter, $this->fileUrlGenerator);
//	}
func TwigExtensionTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testEscaping ports:
//
//	#[DataProvider('providerTestEscaping')]
//	public function testEscaping($template, $expected): void {
//	  $loader = new FilesystemLoader();
//	  $twig = new Environment($loader, [
//	    'debug' => TRUE,
//	    'cache' => FALSE,
//	    'autoescape' => 'html',
//	    'optimizations' => 0,
//	  ]);
//	  $twig->addExtension($this->systemUnderTest);
//
//	  $name = '__string_template_test__';
//	  $nodes = $twig->parse($twig->tokenize(new Source($template, $name)));
//
//	  $this->assertSame($expected, $nodes->getNode('body')
//	    ->getNode('0')
//	    ->getNode('expr') instanceof FilterExpression);
//	}
func TwigExtensionTest_testEscaping(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// TwigExtensionTest_testEscapeFilterOverride ports:
//
//	#[DataProvider('providerTestEscapeFilterOverride')]
//	public function testEscapeFilterOverride(string $template, string $expected): void {
//	  $loader = new ArrayLoader(['test' => $template]);
//	  $twig = new Environment($loader, [
//	    'cache' => FALSE,
//	    'autoescape' => 'html',
//	  ]);
//	  $twig->addExtension($this->systemUnderTest);
//
//	  // Explicit and automatic escaping must both call our filter.
//	  $source = $twig->compileSource($loader->getSourceContext('test'));
//	  $this->assertStringContainsString(sprintf("\$this->extensions['%s']->escapeFilter(", TwigExtension::class), $source);
//
//	  $this->assertSame($expected, $twig->render('test', [
//	    'text' => '<b>',
//	    'markup' => Markup::create('<b>'),
//	  ]));
//	}
func TwigExtensionTest_testEscapeFilterOverride(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// TwigExtensionTest_testActiveTheme ports:
//
//	public function testActiveTheme(): void {
//	  $active_theme = $this->getMockBuilder('\Drupal\Core\Theme\ActiveTheme')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $active_theme->expects($this->once())
//	    ->method('getName')
//	    ->willReturn('test_theme');
//	  $this->themeManager->expects($this->once())
//	    ->method('getActiveTheme')
//	    ->willReturn($active_theme);
//
//	  $loader = new StringLoader();
//	  $twig = new Environment($loader);
//	  $twig->addExtension($this->systemUnderTest);
//	  $result = $twig->render('{{ active_theme() }}');
//	  $this->assertEquals('test_theme', $result);
//	}
func TwigExtensionTest_testActiveTheme(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testFormatDate ports:
//
//	public function testFormatDate(): void {
//	  $this->dateFormatter->expects($this->exactly(1))
//	    ->method('format')
//	    ->willReturnCallback(function ($timestamp) {
//	      return date('Y-m-d', $timestamp);
//	    });
//
//	  $loader = new StringLoader();
//	  $twig = new Environment($loader);
//	  $twig->addExtension($this->systemUnderTest);
//	  $timestamp = strtotime('1978-11-19');
//	  $result = $twig->render('{{ time|format_date("html_date") }}', ['time' => $timestamp]);
//	  $this->assertEquals('1978-11-19', $result);
//	}
func TwigExtensionTest_testFormatDate(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testFileUrl ports:
//
//	public function testFileUrl(): void {
//	  $this->fileUrlGenerator->expects($this->once())
//	    ->method('generateString')
//	    ->with('public://picture.jpg')
//	    ->willReturn('sites/default/files/picture.jpg');
//
//	  $loader = new StringLoader();
//	  $twig = new Environment($loader);
//	  $twig->addExtension($this->systemUnderTest);
//	  $result = $twig->render('{{ file_url(file) }}', ['file' => 'public://picture.jpg']);
//	  $this->assertEquals('sites/default/files/picture.jpg', $result);
//	}
func TwigExtensionTest_testFileUrl(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testActiveThemePath ports:
//
//	public function testActiveThemePath(): void {
//	  $active_theme = $this->getMockBuilder('\Drupal\Core\Theme\ActiveTheme')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $active_theme
//	    ->expects($this->once())
//	    ->method('getPath')
//	    ->willReturn('foo/bar');
//	  $this->themeManager->expects($this->once())
//	    ->method('getActiveTheme')
//	    ->willReturn($active_theme);
//
//	  $loader = new StringLoader();
//	  $twig = new Environment($loader);
//	  $twig->addExtension($this->systemUnderTest);
//	  $result = $twig->render('{{ active_theme_path() }}');
//	  $this->assertEquals('foo/bar', $result);
//	}
func TwigExtensionTest_testActiveThemePath(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testSafeStringEscaping ports:
//
//	public function testSafeStringEscaping(): void {
//	  $loader = new FilesystemLoader();
//	  $twig = new Environment($loader, [
//	    'debug' => TRUE,
//	    'cache' => FALSE,
//	    'autoescape' => 'html',
//	    'optimizations' => 0,
//	  ]);
//
//	  // TwigExtension should return objects that implement MarkupInterface cast
//	  // to a string, but without any sanitization.
//	  $html = '<div>Some text</div>';
//	  $markup_object = Markup::create($html);
//
//	  $this->assertSame($html, $this->systemUnderTest->escapeFilter($twig, $markup_object, 'html', 'UTF-8', TRUE));
//
//	  // Ensure objects that do not implement MarkupInterface are escaped.
//	  $string_object = new TwigExtensionTestString("<script>alert('here');</script>");
//	  $this->assertSame('&lt;script&gt;alert(&#039;here&#039;);&lt;/script&gt;', $this->systemUnderTest->escapeFilter($twig, $string_object, 'html', 'UTF-8', TRUE));
//	}
func TwigExtensionTest_testSafeStringEscaping(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testSafeJoin ports:
//
//	public function testSafeJoin(): void {
//	  $this->renderer->expects($this->any())
//	    ->method('render')
//	    ->with(['#markup' => '<strong>will be rendered</strong>', '#printed' => FALSE])
//	    ->willReturn('<strong>will be rendered</strong>');
//
//	  $twig_environment = $this->prophesize(TwigEnvironment::class);
//	  $twig_environment->getCharset()->willReturn('UTF-8');
//	  $twig_environment = $twig_environment->reveal();
//
//	  // Simulate t().
//	  $markup = $this->prophesize(TranslatableMarkup::class);
//	  $markup->__toString()->willReturn('<em>will be markup</em>');
//	  $markup = $markup->reveal();
//
//	  $items = [
//	    '<em>will be escaped</em>',
//	    $markup,
//	    ['#markup' => '<strong>will be rendered</strong>'],
//	  ];
//	  $result = $this->systemUnderTest->safeJoin($twig_environment, $items, '<br/>');
//	  $this->assertEquals('&lt;em&gt;will be escaped&lt;/em&gt;<br/><em>will be markup</em><br/><strong>will be rendered</strong>', $result);
//
//	  // Ensure safe_join Twig filter supports Traversable variables.
//	  $items = new \ArrayObject([
//	    '<em>will be escaped</em>',
//	    $markup,
//	    ['#markup' => '<strong>will be rendered</strong>'],
//	  ]);
//	  $result = $this->systemUnderTest->safeJoin($twig_environment, $items, ', ');
//	  $this->assertEquals('&lt;em&gt;will be escaped&lt;/em&gt;, <em>will be markup</em>, <strong>will be rendered</strong>', $result);
//
//	  // Ensure safe_join Twig filter supports empty variables.
//	  $items = NULL;
//	  $result = $this->systemUnderTest->safeJoin($twig_environment, $items, '<br>');
//	  $this->assertEmpty($result);
//	}
func TwigExtensionTest_testSafeJoin(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testRenderVar ports:
//
//	#[DataProvider('providerTestRenderVar')]
//	public function testRenderVar($result, $input): void {
//	  $this->renderer->expects($this->any())
//	    ->method('render')
//	    ->with($result += ['#printed' => FALSE])
//	    ->willReturn('Rendered output');
//
//	  $this->assertEquals('Rendered output', $this->systemUnderTest->renderVar($input));
//	}
func TwigExtensionTest_testRenderVar(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// TwigExtensionTest_testEscapeWithGeneratedLink ports:
//
//	public function testEscapeWithGeneratedLink(): void {
//	  $loader = new FilesystemLoader();
//	  $twig = new Environment($loader, [
//	    'debug' => TRUE,
//	    'cache' => FALSE,
//	    'autoescape' => 'html',
//	    'optimizations' => 0,
//	  ]);
//
//	  $twig->addExtension($this->systemUnderTest);
//	  $link = new GeneratedLink();
//	  $link->setGeneratedLink('<a href="http://example.com"></a>');
//	  $link->addCacheTags(['foo']);
//	  $link->addAttachments(['library' => ['system/base']]);
//
//	  $this->renderer->expects($this->atLeastOnce())
//	    ->method('render')
//	    ->with([
//	      "#cache" => [
//	        "contexts" => [],
//	        "tags" => ["foo"],
//	        "max-age" => -1,
//	      ],
//	      "#attached" => ['library' => ['system/base']],
//	    ]);
//	  $result = $this->systemUnderTest->escapeFilter($twig, $link, 'html', NULL, TRUE);
//	  $this->assertEquals('<a href="http://example.com"></a>', $result);
//	}
func TwigExtensionTest_testEscapeWithGeneratedLink(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testRenderVarWithGeneratedLink ports:
//
//	public function testRenderVarWithGeneratedLink(): void {
//	  $link = new GeneratedLink();
//	  $link->setGeneratedLink('<a href="http://example.com"></a>');
//	  $link->addCacheTags(['foo']);
//	  $link->addAttachments(['library' => ['system/base']]);
//
//	  $this->renderer->expects($this->atLeastOnce())
//	    ->method('render')
//	    ->with([
//	      "#cache" => [
//	        "contexts" => [],
//	        "tags" => ["foo"],
//	        "max-age" => -1,
//	      ],
//	      "#attached" => ['library' => ['system/base']],
//	    ]);
//	  $result = $this->systemUnderTest->renderVar($link);
//	  $this->assertEquals('<a href="http://example.com"></a>', $result);
//	}
func TwigExtensionTest_testRenderVarWithGeneratedLink(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testRenderVarEarlyReturn ports:
//
//	#[DataProvider('providerTestRenderVarEarlyReturn')]
//	public function testRenderVarEarlyReturn($expected, $input): void {
//	  $result = $this->systemUnderTest->renderVar($input);
//	  $this->assertSame($expected, $result);
//	}
func TwigExtensionTest_testRenderVarEarlyReturn(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// TwigExtensionTest_testCreateAttribute ports:
//
//	public function testCreateAttribute(): void {
//	  $name = '__string_template_test_1__';
//	  $loader = new ArrayLoader([$name => "{% for iteration in iterations %}<div{{ create_attribute(iteration) }}></div>{% endfor %}"]);
//	  $twig = new Environment($loader);
//	  $twig->addExtension($this->systemUnderTest);
//
//	  $iterations = [
//	    ['class' => ['kittens'], 'data-toggle' => 'modal', 'data-lang' => 'es'],
//	    ['id' => 'puppies', 'data-value' => 'foo', 'data-lang' => 'en'],
//	    [],
//	    new Attribute(),
//	  ];
//	  $result = $twig->render($name, ['iterations' => $iterations]);
//	  $expected = '<div class="kittens" data-toggle="modal" data-lang="es"></div><div id="puppies" data-value="foo" data-lang="en"></div><div></div><div></div>';
//	  $this->assertEquals($expected, $result);
//
//	  // Test default creation of empty attribute object and using its method.
//	  $name = '__string_template_test_2__';
//	  $loader = new ArrayLoader([$name => "<div{{ create_attribute().addClass('meow') }}></div>"]);
//	  $twig->setLoader($loader);
//	  $result = $twig->render($name);
//	  $expected = '<div class="meow"></div>';
//	  $this->assertEquals($expected, $result);
//	}
func TwigExtensionTest_testCreateAttribute(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testLinkWithOverriddenAttributes ports:
//
//	public function testLinkWithOverriddenAttributes(): void {
//	  $url = Url::fromRoute('<front>', [], ['attributes' => ['class' => ['foo']]]);
//
//	  $build = $this->systemUnderTest->getLink('test', $url, ['class' => ['bar']]);
//
//	  $this->assertEquals(['foo', 'bar'], $build['#url']->getOption('attributes')['class']);
//	}
func TwigExtensionTest_testLinkWithOverriddenAttributes(t *testing.T) {
	testkit.TODO(t)
}

// TwigExtensionTest_testTwigAddSuggestionFilter ports:
//
//	#[DataProvider('providerTestTwigAddSuggestionFilter')]
//	public function testTwigAddSuggestionFilter($original_render_array, $suggestion, $expected_render_array): void {
//	  $processed_render_array = $this->systemUnderTest->suggestThemeHook($original_render_array, $suggestion);
//	  $this->assertEquals($expected_render_array, $processed_render_array);
//	}
func TwigExtensionTest_testTwigAddSuggestionFilter(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// TwigExtensionTest_testTwigAddClass ports:
//
//	#[DataProvider('providerTestTwigAddClass')]
//	public function testTwigAddClass($element, $classes, $expected_result): void {
//	  $processed = $this->systemUnderTest->addClass($element, $classes);
//	  $this->assertEquals($expected_result, $processed);
//	}
func TwigExtensionTest_testTwigAddClass(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// TwigExtensionTest_testTwigSetAttribute ports:
//
//	#[DataProvider('providerTestTwigSetAttribute')]
//	public function testTwigSetAttribute($element, $key, $value, $expected_result): void {
//	  $processed = $this->systemUnderTest->setAttribute($element, $key, $value);
//	  $this->assertEquals($expected_result, $processed);
//	}
func TwigExtensionTest_testTwigSetAttribute(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
