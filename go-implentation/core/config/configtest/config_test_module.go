package configtest

import (
	"context"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// ClassConfigValidation is the config_test module's ConfigValidation class.
const ClassConfigValidation = `Drupal\config_test\ConfigValidation`

var (
	calledMu sync.Mutex
	// CalledValidators is ConfigValidation::$calledValidators.
	CalledValidators = map[string]int{}
)

func called(name string) {
	calledMu.Lock()
	defer calledMu.Unlock()
	CalledValidators[name]++
}

// ResetCalledValidators empties ConfigValidation::$calledValidators.
func ResetCalledValidators() {
	calledMu.Lock()
	defer calledMu.Unlock()
	CalledValidators = map[string]int{}
}

// typedConfigOf is \Drupal::service('config.typed') for the data being validated.
func typedConfigOf(context validation.ExecutionContextInterface) *schema.TypedConfigManager {
	if root, ok := context.Root().(typeddata.TypedDataInterface); ok {
		m, _ := root.TypedDataManager().(*schema.TypedConfigManager)
		return m
	}
	return nil
}

func init() {
	reg := func(method string, fn func(value any, context validation.ExecutionContextInterface)) {
		validation.RegisterStaticCallable(ClassConfigValidation, method, fn)
	}
	reg("validateLlama", func(value any, context validation.ExecutionContextInterface) {
		s, isString := value.(string)
		if !isString || (s != "llama" && s != "alpaca" && s != "guanaco" && s != "vicuña") {
			context.AddViolation("no valid llama", nil)
		}
	})
	reg("validateCats", func(value any, context validation.ExecutionContextInterface) {
		called("validateCats")
		found := false
		for _, c := range []string{"kitten", "cats", "nyans"} {
			found = found || phparray.LooseEqual(value, c)
		}
		if !found {
			context.AddViolation("no valid cat", nil)
		}
	})
	reg("validateCatCount", func(value any, context validation.ExecutionContextInterface) {
		called("validateCatCount")
		if phparray.Compare(value, int64(1)) <= 0 {
			context.AddViolation("no enough cats", nil)
		}
	})
	reg("validateGiraffes", func(value any, context validation.ExecutionContextInterface) {
		if !strings.HasPrefix(phparray.ScalarString(value), "hum") {
			context.AddViolation("Giraffes just hum", nil)
		}
	})
	reg("validateMapping", func(value any, context validation.ExecutionContextInterface) {
		called("validateMapping")
		m := typedConfigOf(context)
		mapping, _ := value.(*phparray.Array)
		if m == nil || mapping == nil {
			return
		}
		typed, err := m.Get(contextBackground(), "config_test.validation")
		if err != nil {
			return
		}
		schemaValue, _ := typed.Value().(*phparray.Array)
		var diff []string
		for _, k := range mapping.Keys() {
			if !schemaValue.Has(k) {
				diff = append(diff, phparray.ScalarString(k))
			}
		}
		if len(diff) > 0 {
			context.AddViolation("Unexpected keys: "+strings.Join(diff, ", "), nil)
		}
	})
	reg("validateSequence", func(value any, context validation.ExecutionContextInterface) {
		if s, ok := value.(*phparray.Array); ok && s.Value("invalid-key") != nil {
			context.AddViolation("Invalid giraffe key.", nil)
		}
	})
}

func contextBackground() context.Context { return context.Background() }
