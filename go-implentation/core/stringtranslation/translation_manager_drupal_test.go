// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/StringTranslation/TranslationManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package stringtranslation_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// toArgs turns a provider's placeholder array into render.Args.
func toArgs(v any) render.Args {
	args := render.Args{}
	if m, ok := v.(testkit.Map); ok {
		for _, p := range m {
			args[p.Key.(string)] = p.Value
		}
	}
	return args
}

// toOptions turns a provider's options array into Options.
func toOptions(v any) stringtranslation.Options {
	opts := stringtranslation.Options{}
	if m, ok := v.(testkit.Map); ok {
		for _, p := range m {
			opts[p.Key.(string)] = p.Value
		}
	}
	return opts
}

// mockTranslator is the mocked TranslatorInterface: getStringTranslation() must be called
// once, with the expected langcode, and returns the string.
type mockTranslator struct {
	t        *testing.T
	langcode string
	calls    int
}

func (m *mockTranslator) StringTranslation(_ context.Context, langcode, s, _ string) (string, bool, error) {
	m.calls++
	assert.Equal(m.t, m.langcode, langcode, "langcode")
	return s, true, nil
}

func (m *mockTranslator) Reset() {}

// translationManager is TranslationManagerTest's $this->translationManager.
var translationManager *stringtranslation.TranslationManager

// TranslationManagerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->translationManager = new TestTranslationManager();
//	}
func TranslationManagerTest_setUp(t *testing.T) {
	// TestTranslationManager skips the constructor: no default language.
	translationManager = stringtranslation.NewTranslationManager("")
}

// TranslationManagerTest_testFormatPlural ports:
//
//	#[DataProvider('providerTestFormatPlural')]
//	public function testFormatPlural($count, $singular, $plural, array $args, array $options, $expected): void {
//	  $langcode = empty($options['langcode']) ? 'fr' : $options['langcode'];
//	  $translator = $this->createMock('\Drupal\Core\StringTranslation\Translator\TranslatorInterface');
//	  $translator->expects($this->once())
//	    ->method('getStringTranslation')
//	    ->with($langcode, $this->anything(), $this->anything())
//	    ->willReturnCallback(function ($langcode, $string, $context) {
//	      return $string;
//	    });
//	  $this->translationManager->setDefaultLangcode('fr');
//	  $this->translationManager->addTranslator($translator);
//	  $result = $this->translationManager->formatPlural($count, $singular, $plural, $args, $options);
//	  $this->assertEquals($expected, $result);
//	  $this->assertInstanceOf(MarkupInterface::class, $result);
//	}
func TranslationManagerTest_testFormatPlural(t *testing.T, a testkit.Args) {
	opts := toOptions(a[4])
	langcode := "fr"
	if l, ok := opts["langcode"].(string); ok && l != "" {
		langcode = l
	}
	translator := &mockTranslator{t: t, langcode: langcode}
	translationManager.SetDefaultLangcode("fr")
	translationManager.AddTranslator(translator, 0)
	result := translationManager.FormatPlural(a[0], a.Str(1), a.Str(2), toArgs(a[3]), opts)
	assert.Equal(t, a.Str(5), result.String())
	var _ render.Markup = result
	assert.Equal(t, 1, translator.calls, "getStringTranslation() once")
}

// TranslationManagerTest_testTranslatePlaceholder ports:
//
//	#[DataProvider('providerTestTranslatePlaceholder')]
//	public function testTranslatePlaceholder($string, array $args, $expected_string): void {
//	  $actual = $this->translationManager->translate($string, $args);
//	  $this->assertInstanceOf(MarkupInterface::class, $actual);
//	  $this->assertEquals($expected_string, (string) $actual);
//	}
func TranslationManagerTest_testTranslatePlaceholder(t *testing.T, a testkit.Args) {
	actual := translationManager.Translate(a.Str(0), toArgs(a[1]), nil)
	var _ render.Markup = actual
	assert.Equal(t, a.Str(2), actual.String())
}
