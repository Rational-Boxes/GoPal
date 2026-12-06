// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/Requirement/RequirementSeverityTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package requirement_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension/requirement"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// severityOf resolves the provider's `RequirementSeverity::X` constants.
func severityOf(t *testing.T, v any) requirement.Severity {
	t.Helper()
	src := v.(testkit.PHP).Source
	for _, s := range []requirement.Severity{requirement.Info, requirement.OK, requirement.Warning, requirement.Error} {
		if src == "RequirementSeverity::"+s.String() {
			return s
		}
	}
	t.Fatalf("unknown severity %s", src)
	return 0
}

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
	// adapt: Go requirements carry a requirement.Severity, whose values are the legacy
	// REQUIREMENT_* integers, so there is nothing to convert and no deprecation. What stays is
	// that the legacy values map to the right severities.
	const requirementInfo, requirementError = -1, 2 // core/includes/install.inc
	foo, err := requirement.SeverityFrom(requirementInfo)
	assert.NoError(t, err)
	bar, err := requirement.SeverityFrom(requirementError)
	assert.NoError(t, err)
	assert.Equal(t, requirement.Info, foo)
	assert.Equal(t, requirement.Error, bar)
	_, err = requirement.SeverityFrom(3)
	assert.ErrorIs(t, err, requirement.ErrValue)
	if err != nil { // PHP 8.4's \ValueError message, checked in the reference container.
		assert.Same(t, "3 is not a valid backing value for enum Drupal\\Core\\Extension\\Requirement\\RequirementSeverity", err.Error())
	}
}

// RequirementSeverityTest_testGetMaxSeverity ports:
//
//	#[DataProvider('requirementProvider')]
//	public function testGetMaxSeverity(array $requirements, RequirementSeverity $expectedSeverity): void {
//	  $severity = RequirementSeverity::maxSeverityFromRequirements($requirements);
//	  $this->assertEquals($expectedSeverity, $severity);
//	}
func RequirementSeverityTest_testGetMaxSeverity(t *testing.T, a testkit.Args) {
	var requirements []requirement.Requirement
	for _, item := range a.Get(0, nil).(testkit.List) {
		var r requirement.Requirement
		for _, kv := range item.(testkit.Map) {
			switch kv.Key {
			case "title":
				r.Title = kv.Value.(string)
			case "severity":
				r.Severity = severityOf(t, kv.Value)
			}
		}
		requirements = append(requirements, r)
	}
	severity := requirement.MaxSeverity(requirements)
	assert.Equal(t, severityOf(t, a.Get(1, nil)), severity)
}
