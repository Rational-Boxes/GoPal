package serialization_test

// Not a ported Drupal test: checks YAMLDecode and YAMLEncode against what Drupal and Symfony
// YAML produce for the documents in testdata/symfony_yaml_corpus.json (see its _source).

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// canon mirrors the PHP canon() that produced the corpus.
func canon(v any) string {
	switch x := v.(type) {
	case serialization.TaggedValue:
		return "T!" + x.Tag + "(" + canon(x.Value) + ")"
	case *phparray.Array:
		var p []string
		for k, val := range x.All() {
			if i, ok := k.(int64); ok {
				p = append(p, fmt.Sprintf("i%d=>%s", i, canon(val)))
			} else {
				p = append(p, `s"`+k.(string)+`"=>`+canon(val))
			}
		}
		return "a{" + strings.Join(p, ",") + "}"
	case nil:
		return "N"
	case bool:
		if x {
			return "b1"
		}
		return "b0"
	case int64:
		return fmt.Sprintf("i%d", x)
	case float64:
		switch {
		case math.IsNaN(x):
			return "dNAN"
		case math.IsInf(x, 1):
			return "dINF"
		case math.IsInf(x, -1):
			return "d-INF"
		}
		return "d" + strconv.FormatFloat(x, 'g', -1, 64)
	case string:
		return `s"` + x + `"`
	}
	return fmt.Sprintf("?%T", v)
}

var reFloat = regexp.MustCompile(`d(-?[0-9.]+(?:e[-+]?[0-9]+)?)`)

// normFloats rewrites PHP's %.17g floats as Go's shortest form, so both sides compare.
func normFloats(s string) string {
	return reFloat.ReplaceAllStringFunc(s, func(m string) string {
		f, err := strconv.ParseFloat(m[1:], 64)
		if err != nil {
			return m
		}
		return "d" + strconv.FormatFloat(f, 'g', -1, 64)
	})
}

func TestSymfonyYAMLCorpus(t *testing.T) {
	raw, err := os.ReadFile("testdata/symfony_yaml_corpus.json")
	assert.NoError(t, err)
	var corpus struct {
		Cases []struct {
			In    string `json:"yaml_in"`
			Canon string `json:"canon"`
			Out   string `json:"yaml_out"`
		} `json:"cases"`
	}
	assert.NoError(t, json.Unmarshal(raw, &corpus))
	for i, c := range corpus.Cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			v, err := serialization.YAMLDecode(c.In)
			if c.Canon == "ERROR" {
				assert.ErrorIs(t, err, serialization.ErrInvalidDataType)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, normFloats(c.Canon), canon(v), c.In)
			out, err := serialization.YAMLEncode(v)
			assert.NoError(t, err)
			assert.Equal(t, c.Out, out, c.In)
		})
	}
}
