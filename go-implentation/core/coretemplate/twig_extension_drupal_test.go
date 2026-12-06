// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Template/TwigExtensionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package coretemplate_test

import (
	"testing"

	"context"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// fakeRenderer is the RendererInterface mock: render() checks its argument against want (when
// set, with assertEquals) and returns output.
type fakeRenderer struct {
	t      *testing.T
	want   *phparray.Array
	output crender.Markup
	calls  int
}

func (r *fakeRenderer) Render(ctx context.Context, elements *phparray.Array) (crender.Markup, error) {
	r.calls++
	if r.want != nil {
		assert.Equal(r.t, r.want, elements)
	}
	if r.output == nil {
		return render.CreateMarkup(""), nil
	}
	return r.output, nil
}

// fakeTheme is the ActiveTheme mock; fakeThemeManager counts getActiveTheme() calls.
type fakeTheme struct{ name, path string }

func (f fakeTheme) Name() string { return f.name }
func (f fakeTheme) Path() string { return f.path }

type fakeThemeManager struct {
	theme fakeTheme
	calls int
}

func (m *fakeThemeManager) ActiveTheme(ctx context.Context) coretemplate.ActiveTheme {
	m.calls++
	return m.theme
}

type fakeDateFormatter struct {
	calls int
	fn    func(timestamp int64) string
}

func (f *fakeDateFormatter) Format(ctx context.Context, timestamp int64, typ, format, timezone, langcode string) (string, error) {
	f.calls++
	return f.fn(timestamp), nil
}

type fakeFileURLGenerator struct {
	calls     int
	with, out string
	t         *testing.T
}

func (f *fakeFileURLGenerator) GenerateString(ctx context.Context, uri string) (string, error) {
	f.calls++
	assert.Equal(f.t, f.with, uri)
	return f.out, nil
}

// The system under test and its mocks, built by setUp.
var (
	twigExt          *coretemplate.TwigExtension
	extRenderer      *fakeRenderer
	extThemeManager  *fakeThemeManager
	extDateFormatter *fakeDateFormatter
	extFileURLs      *fakeFileURLGenerator
)

// twigEnv is `new Environment($loader, ['autoescape' => 'html'])` over templates held in memory,
// with the extension added.
func twigEnv(templates map[string]string) *twig.Environment {
	env := twig.NewEnvironment(twig.NewArrayLoader(templates), twig.Options{Autoescape: "html"})
	twigExt.Register(env)
	return env
}

// renderStringTemplate is StringLoader + render($template): the template's name is its code.
func renderStringTemplate(t *testing.T, template string, data *phparray.Array) string {
	t.Helper()
	out, err := twigEnv(map[string]string{template: template}).Render(template, data, "", false)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// twigExtensionTestString is TwigExtensionTestString: an object with __toString().
type twigExtensionTestString struct{ s string }

func (s twigExtensionTestString) PHPString() (string, error) { return s.s, nil }

// arrayObject is \ArrayObject: a Traversable over an array.
type arrayObject struct{ a *phparray.Array }

func (o arrayObject) Iterate() *phparray.Array { return o.a }

// renderable is a RenderableInterface prophecy whose toRenderable() returns build.
type renderable struct{ build *phparray.Array }

func (r renderable) ToRenderable() *phparray.Array { return r.build }

// fakeURL is the part of Url that getLink() uses: the options, merged with NestedArray::mergeDeep
// as Url::mergeOptions() does (Url itself is not ported yet).
type fakeURL struct{ options *phparray.Array }

func (u *fakeURL) CloneURL() coretemplate.LinkURL { return &fakeURL{options: u.options.Copy()} }
func (u *fakeURL) MergeOptions(o *phparray.Array) {
	u.options = utility.MergeDeep(u.options, o)
}

// providerValue converts a provider value, resolving the PHP expressions the providers use.
func providerValue(t *testing.T, v any) any {
	t.Helper()
	var resolve func(v any) any
	resolve = func(v any) any {
		switch x := v.(type) {
		case testkit.PHP:
			switch x.Source {
			case "Markup::create('my-class')":
				return render.CreateMarkup("my-class")
			case "Json::encode(['autoplay' => TRUE])":
				return `{"autoplay":true}`
			}
			t.Fatalf("unresolved PHP value %s", x.Source)
		case *phparray.Array:
			out := phparray.New()
			for k, e := range x.All() {
				out.Set(k, resolve(e))
			}
			return out
		}
		return v
	}
	return resolve(testkit.Array(v))
}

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
	extRenderer = &fakeRenderer{t: t}
	extThemeManager = &fakeThemeManager{}
	extDateFormatter = &fakeDateFormatter{}
	extFileURLs = &fakeFileURLGenerator{t: t}
	twigExt = &coretemplate.TwigExtension{
		Renderer:         extRenderer,
		ThemeManager:     extThemeManager,
		DateFormatter:    extDateFormatter,
		FileURLGenerator: extFileURLs,
	}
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
	env := twigEnv(nil)
	mod, err := env.Parse(&twig.Source{Code: a.Str(0), Name: "__string_template_test__"})
	if err != nil {
		t.Fatal(err)
	}
	first := mod.Body
	if nodes, ok := first.(*twig.Nodes); ok {
		first = nodes.List[0]
	}
	_, isFilter := first.(*twig.PrintNode).X.(*twig.FilterExpr)
	assert.Same(t, a.Bool(1), isFilter)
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
	// PHP checks the compiled source for escapeFilter( calls; Go compiles to no source. The
	// outputs show the override instead: Twig's own escaper would escape the Drupal Markup object
	// (it is not a Twig\Markup), Drupal's escapeFilter() prints it as it is.
	env := twigEnv(map[string]string{"test": a.Str(0)})
	out, err := env.Render("test", phparray.Of("text", "<b>", "markup", render.CreateMarkup("<b>")), "", false)
	assert.NoError(t, err)
	assert.Same(t, a.Str(1), out)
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
	extThemeManager.theme = fakeTheme{name: "test_theme"}
	result := renderStringTemplate(t, "{{ active_theme() }}", phparray.New())
	assert.Equal(t, "test_theme", result)
	assert.Equal(t, 1, extThemeManager.calls)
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
	extDateFormatter.fn = func(timestamp int64) string {
		return time.Unix(timestamp, 0).UTC().Format("2006-01-02")
	}
	timestamp := time.Date(1978, 11, 19, 0, 0, 0, 0, time.UTC).Unix()
	result := renderStringTemplate(t, `{{ time|format_date("html_date") }}`, phparray.Of("time", timestamp))
	assert.Equal(t, "1978-11-19", result)
	assert.Equal(t, 1, extDateFormatter.calls)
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
	extFileURLs.with, extFileURLs.out = "public://picture.jpg", "sites/default/files/picture.jpg"
	result := renderStringTemplate(t, "{{ file_url(file) }}", phparray.Of("file", "public://picture.jpg"))
	assert.Equal(t, "sites/default/files/picture.jpg", result)
	assert.Equal(t, 1, extFileURLs.calls)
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
	extThemeManager.theme = fakeTheme{path: "foo/bar"}
	result := renderStringTemplate(t, "{{ active_theme_path() }}", phparray.New())
	assert.Equal(t, "foo/bar", result)
	assert.Equal(t, 1, extThemeManager.calls)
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
	ctx := context.Background()

	// TwigExtension should return objects that implement MarkupInterface cast
	// to a string, but without any sanitization.
	html := "<div>Some text</div>"
	markupObject := render.CreateMarkup(html)
	out, err := twigExt.EscapeFilter(ctx, markupObject, "html", true)
	assert.NoError(t, err)
	assert.Same(t, html, out)

	// Ensure objects that do not implement MarkupInterface are escaped.
	stringObject := twigExtensionTestString{"<script>alert('here');</script>"}
	out, err = twigExt.EscapeFilter(ctx, stringObject, "html", true)
	assert.NoError(t, err)
	assert.Same(t, "&lt;script&gt;alert(&#039;here&#039;);&lt;/script&gt;", out)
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
	ctx := context.Background()
	extRenderer.want = phparray.Of("#markup", "<strong>will be rendered</strong>", "#printed", false)
	extRenderer.output = render.CreateMarkup("<strong>will be rendered</strong>")

	// Simulate t(): a MarkupInterface object.
	markup := render.CreateMarkup("<em>will be markup</em>")

	items := phparray.List(
		"<em>will be escaped</em>",
		markup,
		phparray.Of("#markup", "<strong>will be rendered</strong>"),
	)
	result, err := twigExt.SafeJoin(ctx, items, "<br/>")
	assert.NoError(t, err)
	assert.Equal(t, "&lt;em&gt;will be escaped&lt;/em&gt;<br/><em>will be markup</em><br/><strong>will be rendered</strong>", result)

	// Ensure safe_join Twig filter supports Traversable variables.
	result, err = twigExt.SafeJoin(ctx, arrayObject{items}, ", ")
	assert.NoError(t, err)
	assert.Equal(t, "&lt;em&gt;will be escaped&lt;/em&gt;, <em>will be markup</em>, <strong>will be rendered</strong>", result)

	// Ensure safe_join Twig filter supports empty variables.
	result, err = twigExt.SafeJoin(ctx, nil, "<br>")
	assert.NoError(t, err)
	assert.Equal(t, "", result)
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
	want := testkit.ToArray(a.Get(0, nil))
	want.Set("#printed", false)
	extRenderer.want = want
	extRenderer.output = render.CreateMarkup("Rendered output")
	// The provider's input is a RenderableInterface prophecy returning the same array.
	input := renderable{testkit.ToArray(a.Get(0, nil))}
	out, err := twigExt.RenderVar(context.Background(), input)
	assert.NoError(t, err)
	assert.Equal(t, "Rendered output", php.MustString(out))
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
	link := render.NewGeneratedLink()
	link.SetGeneratedLink(`<a href="http://example.com"></a>`)
	link.AddCacheTags("foo")
	link.AddAttachments(phparray.Of("library", phparray.List("system/base")))

	extRenderer.want = phparray.Of(
		"#cache", phparray.Of("contexts", phparray.New(), "tags", phparray.List("foo"), "max-age", int64(-1)),
		"#attached", phparray.Of("library", phparray.List("system/base")),
	)
	result, err := twigExt.EscapeFilter(context.Background(), link, "html", true)
	assert.NoError(t, err)
	assert.True(t, extRenderer.calls >= 1)
	assert.Equal(t, `<a href="http://example.com"></a>`, php.MustString(result))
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
	link := render.NewGeneratedLink()
	link.SetGeneratedLink(`<a href="http://example.com"></a>`)
	link.AddCacheTags("foo")
	link.AddAttachments(phparray.Of("library", phparray.List("system/base")))

	extRenderer.want = phparray.Of(
		"#cache", phparray.Of("contexts", phparray.New(), "tags", phparray.List("foo"), "max-age", int64(-1)),
		"#attached", phparray.Of("library", phparray.List("system/base")),
	)
	result, err := twigExt.RenderVar(context.Background(), link)
	assert.NoError(t, err)
	assert.True(t, extRenderer.calls >= 1)
	assert.Equal(t, `<a href="http://example.com"></a>`, php.MustString(result))
}

// TwigExtensionTest_testRenderVarEarlyReturn ports:
//
//	#[DataProvider('providerTestRenderVarEarlyReturn')]
//	public function testRenderVarEarlyReturn($expected, $input): void {
//	  $result = $this->systemUnderTest->renderVar($input);
//	  $this->assertSame($expected, $result);
//	}
func TwigExtensionTest_testRenderVarEarlyReturn(t *testing.T, a testkit.Args) {
	result, err := twigExt.RenderVar(context.Background(), providerValue(t, a.Get(1, nil)))
	assert.NoError(t, err)
	assert.Same(t, a.Get(0, nil), result)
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
	name := "__string_template_test_1__"
	env := twigEnv(map[string]string{name: "{% for iteration in iterations %}<div{{ create_attribute(iteration) }}></div>{% endfor %}"})
	iterations := phparray.List(
		phparray.Of("class", phparray.List("kittens"), "data-toggle", "modal", "data-lang", "es"),
		phparray.Of("id", "puppies", "data-value", "foo", "data-lang", "en"),
		phparray.New(),
		coretemplate.NewAttribute(nil),
	)
	result, err := env.Render(name, phparray.Of("iterations", iterations), "", false)
	assert.NoError(t, err)
	expected := `<div class="kittens" data-toggle="modal" data-lang="es"></div><div id="puppies" data-value="foo" data-lang="en"></div><div></div><div></div>`
	assert.Equal(t, expected, result)

	// Test default creation of empty attribute object and using its method.
	name = "__string_template_test_2__"
	env = twigEnv(map[string]string{name: "<div{{ create_attribute().addClass('meow') }}></div>"})
	result, err = env.Render(name, phparray.New(), "", false)
	assert.NoError(t, err)
	assert.Equal(t, `<div class="meow"></div>`, result)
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
	url := &fakeURL{options: phparray.Of("attributes", phparray.Of("class", phparray.List("foo")))}

	build, err := twigExt.GetLink("test", url, phparray.Of("class", phparray.List("bar")))
	assert.NoError(t, err)

	got := build.Value("#url").(*fakeURL).options.Value("attributes").(*phparray.Array).Value("class")
	assert.Equal[any](t, phparray.List("foo", "bar"), got)
	// getLink() works on a clone: the Url given is unchanged.
	assert.Equal[any](t, phparray.List("foo"), url.options.Value("attributes").(*phparray.Array).Value("class"))
}

// TwigExtensionTest_testTwigAddSuggestionFilter ports:
//
//	#[DataProvider('providerTestTwigAddSuggestionFilter')]
//	public function testTwigAddSuggestionFilter($original_render_array, $suggestion, $expected_render_array): void {
//	  $processed_render_array = $this->systemUnderTest->suggestThemeHook($original_render_array, $suggestion);
//	  $this->assertEquals($expected_render_array, $processed_render_array);
//	}
func TwigExtensionTest_testTwigAddSuggestionFilter(t *testing.T, a testkit.Args) {
	processed, err := coretemplate.SuggestThemeHook(providerValue(t, a.Get(0, nil)), a.Str(1))
	assert.NoError(t, err)
	assert.Equal(t, providerValue(t, a.Get(2, nil)), processed)
}

// TwigExtensionTest_testTwigAddClass ports:
//
//	#[DataProvider('providerTestTwigAddClass')]
//	public function testTwigAddClass($element, $classes, $expected_result): void {
//	  $processed = $this->systemUnderTest->addClass($element, $classes);
//	  $this->assertEquals($expected_result, $processed);
//	}
func TwigExtensionTest_testTwigAddClass(t *testing.T, a testkit.Args) {
	processed, err := coretemplate.AddClass(providerValue(t, a.Get(0, nil)), providerValue(t, a.Get(1, nil)))
	assert.NoError(t, err)
	assert.Equal[any](t, providerValue(t, a.Get(2, nil)), processed)
}

// TwigExtensionTest_testTwigSetAttribute ports:
//
//	#[DataProvider('providerTestTwigSetAttribute')]
//	public function testTwigSetAttribute($element, $key, $value, $expected_result): void {
//	  $processed = $this->systemUnderTest->setAttribute($element, $key, $value);
//	  $this->assertEquals($expected_result, $processed);
//	}
func TwigExtensionTest_testTwigSetAttribute(t *testing.T, a testkit.Args) {
	processed, err := coretemplate.SetAttribute(providerValue(t, a.Get(0, nil)), a.Str(1), providerValue(t, a.Get(2, nil)))
	assert.NoError(t, err)
	assert.Equal[any](t, providerValue(t, a.Get(3, nil)), processed)
}
