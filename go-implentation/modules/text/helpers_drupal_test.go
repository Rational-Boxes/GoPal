// Helpers the translated text tests share (FieldKernelTestBase and EntityKernelTestBase
// methods).

package text_test

import (
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/text/texttest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// kernel is the test's kernel ($this->container).
var kernel *texttest.Kernel

// fieldItems is $entity->$name.
func fieldItems(t *testing.T, e entity.ContentEntityInterface, name string) field.FieldItemListInterface {
	t.Helper()
	items, err := e.Get(name)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

// markupString is (string) of a markup value.
func markupString(v any) string {
	if m, ok := v.(crender.Markup); ok {
		return m.String()
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// entityValidateAndSave ports FieldKernelTestBase:
//
//	protected function entityValidateAndSave(EntityInterface $entity) {
//	  $violations = $entity->validate();
//	  if ($violations->count()) {
//	    $this->fail((string) $violations);
//	  }
//	  else {
//	    $entity->save();
//	  }
//	}
func entityValidateAndSave(t *testing.T, e entity.ContentEntityInterface) {
	t.Helper()
	v, ok := e.(interface {
		Validate() (*entity.EntityConstraintViolationList, error)
	})
	if !ok {
		t.Fatalf("%T has no validate()", e)
	}
	violations, err := v.Validate()
	assert.NoError(t, err)
	if violations != nil && violations.Count() > 0 {
		t.Fatalf("%v", violations)
	}
	kernel.Save(e)
}

// keysOrValues is the values of a list array as strings.
func keysOrValues(a *phparray.Array) []string {
	out := []string{}
	for _, v := range a.Values() {
		out = append(out, phparray.ScalarString(v))
	}
	return out
}
