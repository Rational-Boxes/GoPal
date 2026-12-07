// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Validation/Plugin/Validation/Constraint/CountryCodeConstraintTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package constraint_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CountryCodeConstraintTest_testConstraintLoadsChoicesFromCountryManager ports:
//
//	public function testConstraintLoadsChoicesFromCountryManager(): void {
//	  $countries = [
//	    'US' => 'United States',
//	    'CA' => 'Canada',
//	    'MX' => 'Mexico',
//	  ];
//	  // The CountryCode constraint should call the country manager's getList()
//	  // method to compile a list of valid choices.
//	  $country_manager = $this->createMock(CountryManagerInterface::class);
//	  $country_manager->expects($this->atLeastOnce())
//	    ->method('getList')
//	    ->willReturn($countries);
//	  $container = new ContainerBuilder();
//	  $container->set(CountryManagerInterface::class, $country_manager);
//
//	  $constraint = CountryCodeConstraint::create($container, [], 'CountryCode', []);
//	  $this->assertInstanceOf(Choice::class, $constraint);
//	  $this->assertSame(array_keys($countries), $constraint->choices);
//	}
func CountryCodeConstraintTest_testConstraintLoadsChoicesFromCountryManager(t *testing.T) {
	countries := phparray.Of(
		"US", "United States",
		"CA", "Canada",
		"MX", "Mexico",
	)
	// The CountryCode constraint should call the country manager's getList() method to
	// compile a list of valid choices.
	countryManager := &ccCountryManager{list: countries}
	container := validation.ServiceMap{constraint.InterfaceCountryManager: countryManager}

	c, err := constraint.CreateCountryCodeConstraint(container, phparray.New(), "CountryCode", phparray.New())
	assert.NoError(t, err)
	assert.True(t, c.IsA(validation.ClassChoice))
	assert.True(t, phparray.List("US", "CA", "MX").Identical(c.Get("choices")))
	// ->expects($this->atLeastOnce())->method('getList')
	assert.True(t, countryManager.calls >= 1)
}

// ccCountryManager is the mocked CountryManagerInterface.
type ccCountryManager struct {
	list  *phparray.Array
	calls int
}

func (m *ccCountryManager) List() *phparray.Array {
	m.calls++
	return m.list
}
