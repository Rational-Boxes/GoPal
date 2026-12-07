// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/RouteCompilerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RouteCompilerTest_testGetFit ports:
//
//	#[DataProvider('providerTestGetFit')]
//	public function testGetFit($path, $expected): void {
//	  $route_compiler = new RouteCompiler();
//	  $result = $route_compiler->getFit($path);
//	  $this->assertSame($expected, $result);
//	}
func RouteCompilerTest_testGetFit(t *testing.T, a testkit.Args) {
	result := routing.Fit(a.Str(0))
	assert.Same(t, a.Int(1), int64(result))
}

// RouteCompilerTest_testCompilation ports:
//
//	public function testCompilation(): void {
//	  $route = new Route('/test/{something}/more');
//	  $route->setOption('compiler_class', RouteCompiler::class);
//	  $compiled = $route->compile();
//
//	  $this->assertEquals(5 /* That's 101 binary*/, $compiled->getFit(), 'The fit was incorrect.');
//	  $this->assertEquals('/test/%/more', $compiled->getPatternOutline(), 'The pattern outline was not correct.');
//	}
func RouteCompilerTest_testCompilation(t *testing.T) {
	route := routing.NewRoute("/test/{something}/more")
	route.SetOption("compiler_class", routing.RouteCompilerClass)
	compiled, err := route.Compile()
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 5 /* That's 101 binary*/, compiled.GetFit(), "The fit was incorrect.")
	assert.Equal(t, "/test/%/more", compiled.GetPatternOutline(), "The pattern outline was not correct.")
}

// RouteCompilerTest_testCompilationDefaultValue ports:
//
//	public function testCompilationDefaultValue(): void {
//	  // Because "here" has a default value, it should not factor into the outline
//	  // or the fitness.
//	  $route = new Route('/test/{something}/more/{here}', [
//	    'here' => 'there',
//	  ]);
//	  $route->setOption('compiler_class', RouteCompiler::class);
//	  $compiled = $route->compile();
//
//	  $this->assertEquals(5  /* That's 101 binary*/, $compiled->getFit(), 'The fit was not correct.');
//	  $this->assertEquals('/test/%/more', $compiled->getPatternOutline(), 'The pattern outline was not correct.');
//	}
func RouteCompilerTest_testCompilationDefaultValue(t *testing.T) {
	// Because "here" has a default value, it should not factor into the outline or the
	// fitness.
	route := routing.NewRoute("/test/{something}/more/{here}").AddDefaults(phparray.Of("here", "there"))
	route.SetOption("compiler_class", routing.RouteCompilerClass)
	compiled, err := route.Compile()
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 5 /* That's 101 binary*/, compiled.GetFit(), "The fit was not correct.")
	assert.Equal(t, "/test/%/more", compiled.GetPatternOutline(), "The pattern outline was not correct.")
}
