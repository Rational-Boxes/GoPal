// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Placeholder/ChainedPlaceholderStrategyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package placeholder_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
