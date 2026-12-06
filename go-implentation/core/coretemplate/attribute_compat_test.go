package coretemplate_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestAttributePHP replays testdata/attribute_php.json: Attribute scenarios that Drupal's own
// tests leave open (empty and NULL values, escaping of names and class lists, Twig's offset and
// method lookup on an Attribute), with the output PHP gave. The probe, run with drush php:script
// on the reference site, reads the same scenarios:
//
//	foreach ($input['print'] as $scenario) {
//	  $output = (string) new Attribute($scenario['attributes']);
//	}
//	foreach ($input['twig'] as $scenario) {
//	  $twig = new Environment(new ArrayLoader(['t' => $scenario['template']]));
//	  $output = $twig->render('t', ['attributes' => new Attribute($scenario['attributes'])]);
//	}
func TestAttributePHP(t *testing.T) {
	data, err := os.ReadFile("testdata/attribute_php.json")
	if err != nil {
		t.Fatal(err)
	}
	type scenario struct {
		Name       string          `json:"name"`
		Template   string          `json:"template"`
		Attributes json.RawMessage `json:"attributes"`
		PHP        string          `json:"php"`
	}
	var in struct {
		Print []scenario `json:"print"`
		Twig  []scenario `json:"twig"`
	}
	if err := json.Unmarshal(data, &in); err != nil {
		t.Fatal(err)
	}
	attributes := func(t *testing.T, raw json.RawMessage) *coretemplate.Attribute {
		v, err := phparray.DecodeJSON(raw)
		if err != nil {
			t.Fatal(err)
		}
		a, _ := v.(*phparray.Array)
		return coretemplate.NewAttribute(a)
	}
	for _, s := range in.Print {
		t.Run("print/"+s.Name, func(t *testing.T) {
			assert.Equal(t, s.PHP, attributes(t, s.Attributes).String())
		})
	}
	for _, s := range in.Twig {
		t.Run("twig/"+s.Name, func(t *testing.T) {
			assert.Equal(t, s.PHP, renderString(t, s.Template, arr("attributes", attributes(t, s.Attributes))))
		})
	}
}
