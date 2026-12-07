// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Field/FieldFilteredMarkupTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package field_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FieldFilteredMarkupTest_testCreate ports:
//
//	#[DataProvider('providerTestCreate')]
//	public function testCreate($string, $expected, $instance_of_check): void {
//	  $filtered_string = FieldFilteredMarkup::create($string);
//
//	  if ($instance_of_check) {
//	    $this->assertInstanceOf(FieldFilteredMarkup::class, $filtered_string);
//	  }
//	  $this->assertSame($expected, (string) $filtered_string);
//	}
func FieldFilteredMarkupTest_testCreate(t *testing.T, a testkit.Args) {
	input := a.Get(0, nil)
	// adapt: the prophesized MarkupInterface is a fmt.Stringer returning the same string.
	if n, ok := input.(testkit.New); ok {
		input = markupStub(phparray.ScalarString(n.Calls[2].Args[0]))
	}
	filtered := field.CreateFieldFilteredMarkup(input)
	if a.Bool(2) {
		_, ok := filtered.(*field.FieldFilteredMarkup)
		assert.True(t, ok, "instance of FieldFilteredMarkup")
	}
	assert.Same(t, a.Str(1), phparray.ScalarString(filtered))
}

// FieldFilteredMarkupTest_testDisplayAllowedTags ports:
//
//	public function testDisplayAllowedTags(): void {
//	  $expected = '<a> <b> <big> <code> <del> <em> <i> <ins> <pre> <q> <small> <span> <strong> <sub> <sup> <tt> <ol> <ul> <li> <p> <br> <img>';
//
//	  $this->assertSame($expected, FieldFilteredMarkup::displayAllowedTags());
//	}
func FieldFilteredMarkupTest_testDisplayAllowedTags(t *testing.T) {
	expected := "<a> <b> <big> <code> <del> <em> <i> <ins> <pre> <q> <small> <span> <strong> <sub> <sup> <tt> <ol> <ul> <li> <p> <br> <img>"
	assert.Same(t, expected, field.FieldFilteredMarkupDisplayAllowedTags())
}

// markupStub is the prophesized MarkupInterface of providerTestCreate().
type markupStub string

func (m markupStub) String() string { return string(m) }
func (m markupStub) SafeMarkup()    {}
