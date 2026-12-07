// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/PathProcessor/PathProcessorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package pathprocessor_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/pathprocessor"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	pathalias "github.com/Rational-Boxes/GoPal/go-implentation/modules/path_alias"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PathProcessorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Set up some languages to be used by the language-based path processor.
//	  $languages = [];
//	  foreach (['en', 'fr'] as $langcode) {
//	    $language = new Language(['id' => $langcode]);
//	    $languages[$langcode] = $language;
//	  }
//	  $this->languages = $languages;
//
//	  // Create a language manager stub.
//	  $language_manager = $this->getMockBuilder('Drupal\language\ConfigurableLanguageManagerInterface')
//	    ->getMock();
//	  $language_manager->expects($this->any())
//	    ->method('getCurrentLanguage')
//	    ->willReturn($languages['en']);
//	  $language_manager->expects($this->any())
//	    ->method('getLanguages')
//	    ->willReturn($this->languages);
//	  $language_manager->expects($this->any())
//	    ->method('getLanguageTypes')
//	    ->willReturn([LanguageInterface::TYPE_INTERFACE]);
//
//	  $this->languageManager = $language_manager;
//	}
func PathProcessorTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// Set up some languages to be used by the language-based path processor.
	// adapt: the language module is not ported; the languages are their IDs, and the
	// language manager stub is ppLanguages (getLanguages(); getCurrentLanguage() and
	// getLanguageTypes() are not used by the inbound path).
	ppLanguages = []string{"en", "fr"}
}

// PathProcessorTest_testProcessInbound ports:
//
//	public function testProcessInbound(): void {
//
//	  // Create an alias manager stub.
//	  $alias_manager = $this->getMockBuilder(AliasManager::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $system_path_map = [
//	    // Set up one proper alias that can be resolved to a system path.
//	    ['/foo', NULL, '/user/1'],
//	    // Passing in anything else should return the same string.
//	    ['/fr/foo', NULL, '/fr/foo'],
//	    ['/fr', NULL, '/fr'],
//	    ['/user/login', NULL, '/user/login'],
//	  ];
//
//	  $alias_manager->expects($this->any())
//	    ->method('getPathByAlias')
//	    ->willReturnMap($system_path_map);
//
//	  // Create a stub config factory with all config settings that will be
//	  // checked during this test.
//	  $config_factory_stub = $this->getConfigFactoryStub(
//	    [
//	      'system.site' => [
//	        'page.front' => '/user/login',
//	      ],
//	      'language.negotiation' => [
//	        'url' => [
//	          'prefixes' => ['fr' => 'fr'],
//	          'source' => LanguageNegotiationUrl::CONFIG_PATH_PREFIX,
//	        ],
//	      ],
//	    ]
//	  );
//
//	  // Create a language negotiator stub.
//	  $negotiator = $this->getMockBuilder('Drupal\language\LanguageNegotiatorInterface')
//	    ->getMock();
//	  $negotiator->expects($this->any())
//	    ->method('getNegotiationMethods')
//	    ->willReturn([
//	      LanguageNegotiationUrl::METHOD_ID => [
//	        'class' => 'Drupal\language\Plugin\LanguageNegotiation\LanguageNegotiationUrl',
//	        'weight' => 9,
//	      ],
//	    ]);
//	  $method = new LanguageNegotiationUrl();
//	  $method->setConfig($config_factory_stub);
//	  $method->setLanguageManager($this->languageManager);
//	  $negotiator->expects($this->any())
//	    ->method('getNegotiationMethodInstance')
//	    ->willReturn($method);
//
//	  // Create a user stub.
//	  $current_user = $this->getMockBuilder('Drupal\Core\Session\AccountInterface')
//	    ->getMock();
//
//	  // Create a config event subscriber stub.
//	  $config_subscriber = $this->getMockBuilder('Drupal\language\EventSubscriber\ConfigSubscriber')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  // Create the processors.
//	  $alias_processor = new AliasPathProcessor($alias_manager);
//	  $decode_processor = new PathProcessorDecode();
//	  $front_processor = new PathProcessorFront($config_factory_stub);
//	  $language_processor = new PathProcessorLanguage($config_factory_stub, $this->languageManager, $negotiator, $current_user, $config_subscriber);
//
//	  // First, test the processor manager with the processors in the incorrect
//	  // order. The alias processor will run before the language processor,
//	  // meaning aliases will not be found.
//	  $processor_manager = new PathProcessorManager([
//	    $alias_processor,
//	    $decode_processor,
//	    $front_processor,
//	    $language_processor,
//	  ]);
//
//	  // Test resolving the French homepage using the incorrect processor order.
//	  $test_path = '/fr';
//	  $request = Request::create($test_path);
//	  $processed = $processor_manager->processInbound($test_path, $request);
//	  $this->assertEquals('/', $processed, 'Processing in the incorrect order fails to resolve the system path from the empty path');
//
//	  // Test resolving an existing alias using the incorrect processor order.
//	  $test_path = '/fr/foo';
//	  $request = Request::create($test_path);
//	  $processed = $processor_manager->processInbound($test_path, $request);
//	  $this->assertEquals('/foo', $processed, 'Processing in the incorrect order fails to resolve the system path from an alias');
//
//	  // Now create a new processor manager with the processors in the correct
//	  // order.
//	  $processor_manager = new PathProcessorManager([
//	    $decode_processor,
//	    $language_processor,
//	    $front_processor,
//	    $alias_processor,
//	  ]);
//
//	  // Test resolving the French homepage using the correct processor order.
//	  $test_path = '/fr';
//	  $request = Request::create($test_path);
//	  $processed = $processor_manager->processInbound($test_path, $request);
//	  $this->assertEquals('/user/login', $processed, 'Processing in the correct order resolves the system path from the empty path.');
//
//	  // Test resolving an existing alias using the correct processor order.
//	  $test_path = '/fr/foo';
//	  $request = Request::create($test_path);
//	  $processed = $processor_manager->processInbound($test_path, $request);
//	  $this->assertEquals('/user/1', $processed, 'Processing in the correct order resolves the system path from an alias.');
//	}
func PathProcessorTest_testProcessInbound(t *testing.T) {
	ctx := context.Background()
	// Create an alias manager stub.
	aliasManager := ppAliasManager{
		// Set up one proper alias that can be resolved to a system path.
		"/foo": "/user/1",
		// Passing in anything else should return the same string.
		"/fr/foo":     "/fr/foo",
		"/fr":         "/fr",
		"/user/login": "/user/login",
	}

	// Create a stub config factory with all config settings that will be checked during
	// this test.
	site := config.NewConfig("system.site", config.Deps{})
	if err := site.SetData(phparray.Of("page", phparray.Of("front", "/user/login"))); err != nil {
		t.Fatal(err)
	}
	configFactoryStub := ppConfigFactory{"system.site": site}

	// adapt: the language negotiator, LanguageNegotiationUrl, the current user and the config
	// subscriber belong to the language module, which is not ported. ppLanguageProcessor
	// stands in for PathProcessorLanguage with the URL negotiation method configured as in
	// language.negotiation (source: path prefix, prefixes: fr => fr).
	languageProcessor := &ppLanguageProcessor{prefixes: map[string]string{"fr": "fr"}, languages: ppLanguages}

	// Create the processors.
	aliasProcessor := pathalias.NewAliasPathProcessor(aliasManager)
	decodeProcessor := pathprocessor.PathProcessorDecode{}
	frontProcessor := pathprocessor.NewPathProcessorFront(configFactoryStub)

	process := func(m *pathprocessor.PathProcessorManager, testPath string) string {
		t.Helper()
		request, err := routing.CreateRequest(testPath, "GET", nil)
		if err != nil {
			t.Fatal(err)
		}
		processed, err := m.ProcessInbound(ctx, testPath, request)
		assert.NoError(t, err)
		return processed
	}

	// First, test the processor manager with the processors in the incorrect order. The
	// alias processor will run before the language processor, meaning aliases will not be
	// found.
	processorManager := pathprocessor.NewPathProcessorManager([]pathprocessor.InboundPathProcessor{
		aliasProcessor,
		decodeProcessor,
		frontProcessor,
		languageProcessor,
	}, nil)

	// Test resolving the French homepage using the incorrect processor order.
	assert.Equal(t, "/", process(processorManager, "/fr"), "Processing in the incorrect order fails to resolve the system path from the empty path")

	// Test resolving an existing alias using the incorrect processor order.
	assert.Equal(t, "/foo", process(processorManager, "/fr/foo"), "Processing in the incorrect order fails to resolve the system path from an alias")

	// Now create a new processor manager with the processors in the correct order.
	processorManager = pathprocessor.NewPathProcessorManager([]pathprocessor.InboundPathProcessor{
		decodeProcessor,
		languageProcessor,
		frontProcessor,
		aliasProcessor,
	}, nil)

	// Test resolving the French homepage using the correct processor order.
	assert.Equal(t, "/user/login", process(processorManager, "/fr"), "Processing in the correct order resolves the system path from the empty path.")

	// Test resolving an existing alias using the correct processor order.
	assert.Equal(t, "/user/1", process(processorManager, "/fr/foo"), "Processing in the correct order resolves the system path from an alias.")
}

// ppLanguages are PathProcessorTest's $this->languages (their IDs).
var ppLanguages []string

// ppAliasManager is the alias manager stub: getPathByAlias() by willReturnMap(); an alias
// outside the map gives NULL, as PHPUnit's return map does.
type ppAliasManager map[string]string

func (m ppAliasManager) AliasByPath(_ context.Context, path, _ string) string { return path }

func (m ppAliasManager) PathByAlias(_ context.Context, alias, _ string) string { return m[alias] }

// ppConfigFactory is getConfigFactoryStub(): config objects by name.
type ppConfigFactory map[string]*config.Config

func (f ppConfigFactory) Get(_ context.Context, name string) (*config.Config, error) {
	if c, ok := f[name]; ok {
		return c, nil
	}
	return config.NewImmutableConfig(name, config.Deps{}), nil
}

// ppLanguageProcessor is PathProcessorLanguage::processInbound() running
// LanguageNegotiationUrl::processInbound() with the path prefix source.
type ppLanguageProcessor struct {
	prefixes  map[string]string
	languages []string
}

func (p *ppLanguageProcessor) ProcessInbound(_ context.Context, path string, _ *routing.Request) (string, error) {
	if path == "" || path == "0" {
		return path, nil
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	prefix := parts[0]
	// Search prefix within added languages.
	for _, langcode := range p.languages {
		if pre, ok := p.prefixes[langcode]; ok && pre == prefix {
			// Rebuild path with the language removed.
			return "/" + strings.Join(parts[1:], "/"), nil
		}
	}
	return path, nil
}
