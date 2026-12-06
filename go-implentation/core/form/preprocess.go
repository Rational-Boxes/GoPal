// Package form is Drupal\Core\Form: the Form API.
package form

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
)

// Preprocess is Drupal\Core\Form\FormPreprocess: the initial preprocess of the form theme
// hooks. Ported so far: form, form_element, form_element_label and input.
type Preprocess struct {
	// HTML5Validation is Settings::get('enable_html5_validation', TRUE).
	HTML5Validation bool
}

// Callables are the initial preprocess callbacks by their PHP names.
func (p *Preprocess) Callables() map[string]theme.PreprocessFunc {
	const class = `Drupal\Core\Form\FormPreprocess:`
	return map[string]theme.PreprocessFunc{
		class + "preprocessForm":             p.PreprocessForm,
		class + "preprocessFormElement":      p.PreprocessFormElement,
		class + "preprocessFormElementLabel": p.PreprocessFormElementLabel,
		class + "preprocessInput":            p.PreprocessInput,
	}
}

func arrayOf(v any) *phparray.Array {
	if a, ok := v.(*phparray.Array); ok {
		return a
	}
	return phparray.New()
}

// ensure returns a[key] as an array, making it one.
func ensure(a *phparray.Array, key any) *phparray.Array {
	if v, ok := a.Value(key).(*phparray.Array); ok {
		return v
	}
	v := phparray.New()
	a.Set(key, v)
	return v
}

func isset(a *phparray.Array, key any) bool {
	v, ok := a.Get(key)
	return ok && v != nil
}

func str(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}

// PreprocessForm is preprocessForm().
func (p *Preprocess) PreprocessForm(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element := arrayOf(variables.Value("element")).Copy()
	if isset(element, "#action") {
		ensure(element, "#attributes").Set("action", utility.StripDangerousProtocols(str(element.Value("#action")), nil))
	}
	render.SetAttributes(element, phparray.List("method", "id"))
	attrs := ensure(element, "#attributes")
	if !phparray.ToBool(attrs.Value("accept-charset")) {
		attrs.Set("accept-charset", "UTF-8")
	}
	if !p.HTML5Validation {
		attrs.Set("novalidate", true)
	}
	variables.Set("attributes", attrs)
	variables.Set("children", element.Value("#children"))
	return nil
}

// PreprocessFormElement is preprocessFormElement().
func (p *Preprocess) PreprocessFormElement(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element := ensure(variables, "element")
	for _, d := range []struct {
		key string
		val any
	}{{"#title_display", "before"}, {"#wrapper_attributes", phparray.New()}, {"#label_attributes", phparray.New()}, {"#label_for", nil}} {
		if !element.Has(d.key) {
			element.Set(d.key, d.val)
		}
	}
	attributes := element.Value("#wrapper_attributes")
	if a, ok := attributes.(*phparray.Array); ok {
		attributes = a.Copy()
	}
	variables.Set("attributes", attributes)
	if isset(element, "#markup") && phparray.ToBool(element.Value("#id")) {
		theme.SetAttribute(variables, "attributes", "id", element.Value("#id"))
	}
	if t := element.Value("#type"); phparray.ToBool(t) {
		variables.Set("type", t)
	}
	if n := element.Value("#name"); phparray.ToBool(n) {
		variables.Set("name", n)
	}
	var disabled any
	if d := arrayOf(element.Value("#attributes")).Value("disabled"); phparray.ToBool(d) {
		disabled = d
	}
	variables.Set("disabled", disabled)
	variables.Set("errors", nil)
	if !isset(element, "#title") {
		element.Set("#title_display", "none")
	}
	variables.Set("title_display", element.Value("#title_display"))
	variables.Set("prefix", element.Value("#field_prefix"))
	variables.Set("suffix", element.Value("#field_suffix"))
	variables.Set("description", nil)
	if phparray.ToBool(element.Value("#description")) {
		variables.Set("description_display", element.Value("#description_display"))
		descriptionAttributes := phparray.New()
		if id := element.Value("#id"); phparray.ToBool(id) {
			descriptionAttributes.Set("id", str(id)+"--description")
		}
		variables.Set("description", phparray.Of(
			"attributes", coretemplate.NewAttribute(descriptionAttributes),
			"content", element.Value("#description"),
		))
	}
	variables.Set("label_display", element.Value("#title_display"))
	label := phparray.Of("#theme", "form_element_label")
	for _, key := range []string{"#id", "#required", "#title", "#title_display"} {
		if v, ok := element.Get(key); ok {
			label.Set(key, v)
		}
	}
	labelAttributes := element.Value("#label_attributes")
	if a, ok := labelAttributes.(*phparray.Array); ok {
		labelAttributes = a.Copy()
	}
	label.Set("#attributes", labelAttributes)
	if f := element.Value("#label_for"); phparray.ToBool(f) {
		label.Set("#for", f)
		if id := element.Value("#id"); phparray.ToBool(id) {
			label.Set("#id", str(id)+"--label")
		}
	}
	variables.Set("label", label)
	variables.Set("children", element.Value("#children"))
	return nil
}

// PreprocessFormElementLabel is preprocessFormElementLabel().
func (p *Preprocess) PreprocessFormElementLabel(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element := arrayOf(variables.Value("element"))
	if t, ok := element.Get("#title"); ok && t != nil && t != "" {
		variables.Set("title", phparray.Of("#markup", t))
	}
	variables.Set("title_display", element.Value("#title_display"))
	if f := element.Value("#for"); phparray.ToBool(f) {
		theme.SetAttribute(variables, "attributes", "for", f)
		if id := element.Value("#id"); phparray.ToBool(id) {
			theme.SetAttribute(variables, "attributes", "id", id)
		}
	} else if id := element.Value("#id"); phparray.ToBool(id) {
		theme.SetAttribute(variables, "attributes", "for", id)
	}
	var required any
	if r := element.Value("#required"); phparray.ToBool(r) {
		required = r
	}
	variables.Set("required", required)
	return nil
}

// PreprocessInput is preprocessInput().
func (p *Preprocess) PreprocessInput(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element := arrayOf(variables.Value("element"))
	if name, ok := theme.AttributeValue(variables, "attributes", "name"); ok && str(name) == "" {
		switch a := variables.Value("attributes").(type) {
		case *phparray.Array:
			a.Delete("name")
		case *coretemplate.Attribute:
			a.RemoveAttribute("name")
		}
	}
	variables.Set("children", element.Value("#children"))
	return nil
}
