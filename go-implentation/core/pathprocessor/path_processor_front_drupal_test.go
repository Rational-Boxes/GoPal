// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/PathProcessor/PathProcessorFrontTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package pathprocessor_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/pathprocessor"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PathProcessorFrontTest_testProcessInbound ports:
//
//	#[DataProvider('providerProcessInbound')]
//	public function testProcessInbound($frontpage_path, $path, $expected, array $expected_query = [], array $request_query = []): void {
//	  $config_factory = $this->prophesize(ConfigFactoryInterface::class);
//	  $config = $this->prophesize(ImmutableConfig::class);
//	  $config_factory->get('system.site')
//	    ->willReturn($config->reveal());
//	  $config->get('page.front')
//	    ->willReturn($frontpage_path);
//	  $processor = new PathProcessorFront($config_factory->reveal());
//	  $request = new Request();
//	  $request->query->replace($request_query);
//	  $this->assertEquals($expected, $processor->processInbound($path, $request));
//	  $this->assertEquals($expected_query, $request->query->all());
//	}
func PathProcessorFrontTest_testProcessInbound(t *testing.T, a testkit.Args) {
	frontpagePath, path, expected := a.Str(0), a.Str(1), a.Str(2)
	expectedQuery := testkit.ToArray(a.Get(3, testkit.List{}))
	requestQuery := testkit.ToArray(a.Get(4, testkit.List{}))
	processor := pathprocessor.NewPathProcessorFront(ppfConfigFactory(t, frontpagePath))
	request := routing.NewRequest()
	request.Query = requestQuery
	processed, err := processor.ProcessInbound(context.Background(), path, request)
	assert.NoError(t, err)
	assert.Equal(t, expected, processed)
	assert.Equal(t, expectedQuery, request.Query)
}

// PathProcessorFrontTest_testProcessInboundBadConfig ports:
//
//	public function testProcessInboundBadConfig(): void {
//	  $config_factory = $this->prophesize(ConfigFactoryInterface::class);
//	  $config = $this->prophesize(ImmutableConfig::class);
//	  $config_factory->get('system.site')
//	    ->willReturn($config->reveal());
//	  $config->get('page.front')
//	    ->willReturn('');
//	  $processor = new PathProcessorFront($config_factory->reveal());
//	  $this->expectException(NotFoundHttpException::class);
//	  $processor->processInbound('/', new Request());
//	}
func PathProcessorFrontTest_testProcessInboundBadConfig(t *testing.T) {
	processor := pathprocessor.NewPathProcessorFront(ppfConfigFactory(t, ""))
	_, err := processor.ProcessInbound(context.Background(), "/", routing.NewRequest())
	assert.ErrorIs(t, err, pathprocessor.ErrNotFoundHTTP)
}

// ppfFactory is the prophesized config factory: system.site, with page.front set by
// ppfConfigFactory (a real Config stands in for the prophesized ImmutableConfig).
type ppfFactory struct{ site *config.Config }

func (f ppfFactory) Get(_ context.Context, name string) (*config.Config, error) {
	if name != "system.site" {
		return config.NewImmutableConfig(name, config.Deps{}), nil
	}
	return f.site, nil
}

func ppfConfigFactory(t *testing.T, front string) pathprocessor.ConfigFactory {
	site := config.NewConfig("system.site", config.Deps{})
	if err := site.SetData(phparray.Of("page", phparray.Of("front", front))); err != nil {
		t.Fatal(err)
	}
	return ppfFactory{site: site}
}
