// Package form is Drupal\Core\Form: the Form API.
package form

import (
	"context"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
)

// Preprocess is Drupal\Core\Form\FormPreprocess: the initial preprocess of the form theme
// hooks. Ported so far: form, form_element, form_element_label, input, select and details.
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
		class + "preprocessSelect":           p.PreprocessSelect,
		class + "preprocessDetails":          p.PreprocessDetails,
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

// PreprocessSelect is preprocessSelect().
func (p *Preprocess) PreprocessSelect(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element := arrayOf(variables.Value("element")).Copy()
	render.SetAttributes(element, phparray.List("id", "name", "size"))
	setElementClasses(element, "form-select")
	variables.Set("attributes", ensure(element, "#attributes"))
	variables.Set("options", SelectOptions(element, nil))
	return nil
}

// setElementClasses is RenderElementBase::setAttributes($element, $class).
func setElementClasses(element *phparray.Array, classes ...string) {
	if len(classes) > 0 {
		attrs := ensure(element, "#attributes")
		existing, ok := attrs.Value("class").(*phparray.Array)
		if !ok {
			existing = phparray.New()
		}
		list := phparray.New()
		for _, c := range classes {
			list.Append(c)
		}
		attrs.Set("class", phparray.Merge(existing, list))
	}
	if phparray.ToBool(element.Value("#required")) {
		attrs := ensure(element, "#attributes")
		ensure(attrs, "class").Append("required")
		attrs.Set("required", "required")
	}
	if isset(element, "#parents") && isset(element, "#errors") && phparray.ToBool(element.Value("#validated")) {
		attrs := ensure(element, "#attributes")
		ensure(attrs, "class").Append("error")
		attrs.Set("aria-invalid", "true")
	}
}

// SelectOptions is form_select_options($element, $choices): the options of a select
// element for select.html.twig, each with its type, value, label and whether it is
// selected; choices nil is the element's #options.
func SelectOptions(element *phparray.Array, choices *phparray.Array) *phparray.Array {
	var sortOptions bool
	var sortStart int64
	if choices == nil {
		c, _ := element.Value("#options").(*phparray.Array)
		if c == nil || c.Len() == 0 {
			return phparray.New()
		}
		choices = c
		sortOptions = phparray.ToBool(element.Value("#sort_options"))
		sortStart = phparray.ToInt(element.Value("#sort_start"))
	} else {
		// We are within an option group.
		sortOptions = phparray.ToBool(choices.Value("#sort_options"))
		sortStart = phparray.ToInt(choices.Value("#sort_start"))
		choices = choices.Copy()
		choices.Delete("#sort_options")
		choices.Delete("#sort_start")
	}
	// array_key_exists() accommodates the rare event where #value is NULL.
	valueValid := element.Has("#value")
	value := element.Value("#value")
	valueArray, valueIsArray := value.(*phparray.Array)
	// Check if the element is multiple select and no value has been selected.
	emptyValue := !phparray.ToBool(value) && phparray.ToBool(element.Value("#multiple"))
	options := phparray.New()
	for k, choice := range choices.All() {
		if group, ok := choice.(*phparray.Array); ok {
			options.Append(phparray.Of(
				"type", "optgroup",
				"label", k,
				"options", SelectOptions(element, group),
			))
			continue
		}
		key := phparray.ScalarString(k)
		emptyChoice := emptyValue && key == "_none"
		selected := false
		if valueValid {
			if !valueIsArray && phparray.ScalarString(value) == key {
				selected = true
			} else if valueIsArray {
				for _, v := range valueArray.Values() {
					if phparray.LooseEqual(key, v) {
						selected = true
						break
					}
				}
			}
		}
		if emptyChoice {
			selected = true
		}
		options.Append(phparray.Of(
			"selected", selected,
			"type", "option",
			"value", key,
			"label", choice,
		))
	}
	if sortOptions {
		list := options.Values()
		start := int(min(max(sortStart, 0), int64(len(list))))
		sorted := append([]any{}, list[start:]...)
		slices.SortStableFunc(sorted, func(a, b any) int {
			return strings.Compare(str(a.(*phparray.Array).Value("label")), str(b.(*phparray.Array).Value("label")))
		})
		options = phparray.List(append(append([]any{}, list[:start]...), sorted...)...)
	}
	return options
}

// PreprocessDetails is preprocessDetails().
func (p *Preprocess) PreprocessDetails(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element := arrayOf(variables.Value("element"))
	attrs, _ := element.Value("#attributes").(*phparray.Array)
	if attrs == nil {
		attrs = phparray.New()
	}
	variables.Set("attributes", attrs)
	summaryAttributes, _ := element.Value("#summary_attributes").(*phparray.Array)
	if summaryAttributes == nil {
		summaryAttributes = phparray.New()
	}
	summary := coretemplate.NewAttribute(summaryAttributes)
	variables.Set("summary_attributes", summary)
	if phparray.ToBool(element.Value("#title")) {
		summary.OffsetSet("role", "button")
		if id := attrs.Value("id"); phparray.ToBool(id) {
			summary.OffsetSet("aria-controls", id)
		}
		if phparray.ToBool(attrs.Value("open")) {
			summary.OffsetSet("aria-expanded", "true")
		} else {
			summary.OffsetSet("aria-expanded", "false")
		}
	}
	var title any = ""
	if t := element.Value("#title"); phparray.ToBool(t) {
		title = t
	}
	// If the element title is a string, wrap it a render array so that markup will not be
	// escaped (but XSS-filtered).
	if s, ok := title.(string); ok && s != "" {
		title = phparray.Of("#markup", s)
	}
	variables.Set("title", title)
	var description any = ""
	if d := element.Value("#description"); phparray.ToBool(d) {
		description = d
	}
	variables.Set("description", description)
	children := element.Value("#children")
	if children == nil {
		children = ""
	}
	variables.Set("children", children)
	value := element.Value("#value")
	if value == nil {
		value = ""
	}
	variables.Set("value", value)
	var required any
	if r := element.Value("#required"); phparray.ToBool(r) {
		required = r
	}
	variables.Set("required", required)
	// Suppress error messages.
	variables.Set("errors", nil)
	return nil
}
