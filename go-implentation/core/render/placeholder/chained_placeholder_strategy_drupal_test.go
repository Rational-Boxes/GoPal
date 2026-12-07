// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Placeholder/ChainedPlaceholderStrategyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package placeholder_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/placeholder"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// prophecyStrategy is a prophesized PlaceholderStrategyInterface: processPlaceholders() with
// an argument equal (==, as Prophecy's exact value token compares) to a promised one returns
// its willReturn() value, or fails the test for shouldNotBeCalled(). Any other call is
// Prophecy's UnexpectedCallException.
type prophecyStrategy struct {
	t        *testing.T
	promises []promise
}

type promise struct {
	args      *phparray.Array
	result    *phparray.Array
	forbidden bool
}

func (s *prophecyStrategy) ProcessPlaceholders(ctx context.Context, placeholders *phparray.Array) (*phparray.Array, error) {
	for _, p := range s.promises {
		if p.args.Equal(placeholders) {
			if p.forbidden {
				s.t.Errorf("processPlaceholders(%v) should not have been called", placeholders)
				return phparray.New(), nil
			}
			return p.result.Copy(), nil
		}
	}
	s.t.Errorf("unexpected call processPlaceholders(%v)", placeholders)
	return nil, fmt.Errorf("UnexpectedCallException")
}

// prophecy builds the strategy that a provider's `$prophet->prophesize(...)` chain describes
// (testkit.New with the method calls in order).
func prophecy(t *testing.T, v any) placeholder.Strategy {
	n, _ := v.(testkit.New)
	s := &prophecyStrategy{t: t}
	for _, c := range n.Calls {
		switch c.Method {
		case "processPlaceholders":
			s.promises = append(s.promises, promise{args: testkit.ToArray(c.Args.Get(0, nil))})
		case "willReturn":
			s.promises[len(s.promises)-1].result = testkit.ToArray(c.Args.Get(0, nil))
		case "shouldNotBeCalled":
			s.promises[len(s.promises)-1].forbidden = true
		}
	}
	return s
}

// ChainedPlaceholderStrategyTest_testProcessPlaceholders ports:
//
//	#[DataProvider('providerProcessPlaceholders')]
//	public function testProcessPlaceholders($strategies, $placeholders, $result): void {
//	  $chained_placeholder_strategy = new ChainedPlaceholderStrategy();
//
//	  foreach ($strategies as $strategy) {
//	    $chained_placeholder_strategy->addPlaceholderStrategy($strategy);
//	  }
//
//	  $this->assertEquals($result, $chained_placeholder_strategy->processPlaceholders($placeholders));
//	}
func ChainedPlaceholderStrategyTest_testProcessPlaceholders(t *testing.T, a testkit.Args) {
	chained := &placeholder.Chained{}
	for _, strategy := range a.List(0) {
		chained.AddPlaceholderStrategy(prophecy(t, strategy))
	}
	result := a.Get(2, nil)
	if p, ok := result.(testkit.PHP); ok && p.Source == "$esi_result + $normal_result" {
		// The provider's "mixed" data set: $esi_result + $normal_result.
		result = testkit.Map{
			{Key: int64(12345), Value: testkit.Map{{Key: "#markup", Value: `<esi:include src="/fragment/12345" />`}}},
			{Key: int64(67890), Value: testkit.Map{{Key: "#markup", Value: "special-placeholder"}}},
			{Key: "foo", Value: testkit.Map{{Key: "#markup", Value: "bar"}}},
		}
	}
	got, err := chained.ProcessPlaceholders(context.Background(), testkit.ToArray(a.Get(1, nil)))
	assert.NoError(t, err)
	assert.Equal[any](t, testkit.ToArray(result), got)
}

// ChainedPlaceholderStrategyTest_testProcessPlaceholdersNoStrategies ports:
//
//	public function testProcessPlaceholdersNoStrategies(): void {
//	  // Placeholders but no strategies defined.
//	  $placeholders = [
//	    'assert-me' => ['#markup' => 'I-am-a-llama-that-will-lead-to-an-assertion-by-the-chained-placeholder-strategy.'],
//	  ];
//
//	  $chained_placeholder_strategy = new ChainedPlaceholderStrategy();
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('At least one placeholder strategy must be present; by default the fallback strategy \Drupal\Core\Render\Placeholder\SingleFlushStrategy is always present.');
//	  $chained_placeholder_strategy->processPlaceholders($placeholders);
//	}
func ChainedPlaceholderStrategyTest_testProcessPlaceholdersNoStrategies(t *testing.T) {
	placeholders := phparray.Of(
		"assert-me", phparray.Of("#markup", "I-am-a-llama-that-will-lead-to-an-assertion-by-the-chained-placeholder-strategy."),
	)
	chained := &placeholder.Chained{}
	_, err := chained.ProcessPlaceholders(context.Background(), placeholders)
	// adapt: \AssertionError is the render.ErrAssertion sentinel.
	assert.ErrorIs(t, err, render.ErrAssertion)
	assert.ErrorContains(t, err, `At least one placeholder strategy must be present; by default the fallback strategy \Drupal\Core\Render\Placeholder\SingleFlushStrategy is always present.`)
}

// ChainedPlaceholderStrategyTest_testProcessPlaceholdersWithRoguePlaceholderStrategy ports:
//
//	public function testProcessPlaceholdersWithRoguePlaceholderStrategy(): void {
//	  // Placeholders but no strategies defined.
//	  $placeholders = [
//	    'assert-me' => ['#markup' => 'llama'],
//	  ];
//
//	  $result = [
//	    'assert-me' => ['#markup' => 'llama'],
//	    'new-placeholder' => ['#markup' => 'rogue llama'],
//	  ];
//
//	  $prophecy = $this->prophesize('\Drupal\Core\Render\Placeholder\PlaceholderStrategyInterface');
//	  $prophecy->processPlaceholders($placeholders)->willReturn($result);
//	  $rogue_strategy = $prophecy->reveal();
//
//	  $chained_placeholder_strategy = new ChainedPlaceholderStrategy();
//	  $chained_placeholder_strategy->addPlaceholderStrategy($rogue_strategy);
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('Processed placeholders must be a subset of all placeholders.');
//	  $chained_placeholder_strategy->processPlaceholders($placeholders);
//	}
func ChainedPlaceholderStrategyTest_testProcessPlaceholdersWithRoguePlaceholderStrategy(t *testing.T) {
	placeholders := phparray.Of("assert-me", phparray.Of("#markup", "llama"))
	result := phparray.Of(
		"assert-me", phparray.Of("#markup", "llama"),
		"new-placeholder", phparray.Of("#markup", "rogue llama"),
	)
	rogue := &prophecyStrategy{t: t, promises: []promise{{args: placeholders, result: result}}}
	chained := &placeholder.Chained{}
	chained.AddPlaceholderStrategy(rogue)
	_, err := chained.ProcessPlaceholders(context.Background(), placeholders)
	// adapt: \AssertionError is the render.ErrAssertion sentinel.
	assert.ErrorIs(t, err, render.ErrAssertion)
	assert.ErrorContains(t, err, "Processed placeholders must be a subset of all placeholders.")
}
