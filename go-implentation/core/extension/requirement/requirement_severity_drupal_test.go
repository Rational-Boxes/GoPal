// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/Requirement/RequirementSeverityTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package requirement_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// RequirementSeverityTest_testConvertLegacySeverities ports:
//
//	#[IgnoreDeprecations]
//	public function testConvertLegacySeverities(): void {
//	  $requirements['foo'] = [
//	    'title' => new TranslatableMarkup('Foo'),
//	    'severity' => \REQUIREMENT_INFO,
//	  ];
//	  $requirements['bar'] = [
//	    'title' => new TranslatableMarkup('Bar'),
//	    'severity' => \REQUIREMENT_ERROR,
//	  ];
//	  $this->expectUserDeprecationMessage(
//	    'Calling ' . __METHOD__ . '() with an array of $requirements with \'severity\' with values not of type Drupal\Core\Extension\Requirement\RequirementSeverity enums is deprecated in drupal:11.2.0 and is required in drupal:12.0.0. See https://www.drupal.org/node/3410939'
//	  );
//	  RequirementSeverity::convertLegacyIntSeveritiesToEnums($requirements, __METHOD__);
//	  $this->assertEquals(
//	    RequirementSeverity::Info,
//	    $requirements['foo']['severity']
//	  );
//	  $this->assertEquals(
//	    RequirementSeverity::Error,
//	    $requirements['bar']['severity']
//	  );
//	}
func RequirementSeverityTest_testConvertLegacySeverities(t *testing.T) {
	testkit.TODO(t)
}

// RequirementSeverityTest_testGetMaxSeverity ports:
//
//	#[DataProvider('requirementProvider')]
//	public function testGetMaxSeverity(array $requirements, RequirementSeverity $expectedSeverity): void {
//	  $severity = RequirementSeverity::maxSeverityFromRequirements($requirements);
//	  $this->assertEquals($expectedSeverity, $severity);
//	}
func RequirementSeverityTest_testGetMaxSeverity(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
