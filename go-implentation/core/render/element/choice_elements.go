package element

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// The checkbox, select and details element types (Drupal\Core\Render\Element\Checkbox,
// Select and Details), first used by the cron settings form.

func choiceTypes() map[string]render.ElementType {
	return map[string]render.ElementType{
		"checkbox": {Class: ns + "Checkbox", Form: true, Info: checkboxInfo},
		"select":   {Class: ns + "Select", Form: true, Info: selectInfo},
		"details":  {Class: ns + "Details", Info: detailsInfo},
	}
}

// checkboxInfo is Checkbox::getInfo().
func checkboxInfo() *phparray.Array {
	return phparray.Of(
		"#input", true,
		"#return_value", int64(1),
		"#process", callables("Checkbox", "processCheckbox", "processAjaxForm", "processGroup"),
		"#pre_render", callables("Checkbox", "preRenderCheckbox", "preRenderGroup"),
		"#theme", "input__checkbox",
		"#theme_wrappers", phparray.List("form_element"),
		"#title_display", "after",
	)
}

// selectInfo is Select::getInfo().
func selectInfo() *phparray.Array {
	return phparray.Of(
		"#input", true,
		"#multiple", false,
		"#sort_options", false,
		"#sort_start", nil,
		"#process", callables("Select", "processSelect", "processAjaxForm"),
		"#pre_render", callables("Select", "preRenderSelect"),
		"#theme", "select",
		"#theme_wrappers", phparray.List("form_element"),
		"#options", phparray.New(),
	)
}

// detailsInfo is Details::getInfo().
func detailsInfo() *phparray.Array {
	return phparray.Of(
		"#open", false,
		"#summary_attributes", phparray.New(),
		"#value", nil,
		"#process", callables("Details", "processGroup", "processAjaxForm"),
		"#pre_render", callables("Details", "preRenderDetails", "preRenderGroup"),
		"#theme_wrappers", phparray.List("details"),
	)
}

func choiceCallbacks(add func(class, method string, fn any)) {
	for _, class := range []string{"Checkbox", "Select", "Details"} {
		add(class, "processAjaxForm", form.ProcessFunc(processAjaxForm))
		add(class, "processGroup", form.ProcessFunc(processGroup))
		add(class, "preRenderGroup", render.PreRenderFunc(preRenderGroup))
	}
	add("Checkbox", "valueCallback", form.ValueFunc(checkboxValue))
	add("Checkbox", "processCheckbox", form.ProcessFunc(processCheckbox))
	add("Checkbox", "preRenderCheckbox", render.PreRenderFunc(preRenderCheckbox))
	add("Select", "valueCallback", form.ValueFunc(selectValue))
	add("Select", "processSelect", form.ProcessFunc(processSelect))
	add("Select", "preRenderSelect", render.PreRenderFunc(preRenderSelect))
	add("Details", "valueCallback", form.ValueFunc(nullValue))
	add("Details", "preRenderDetails", render.PreRenderFunc(preRenderDetails))
}

// checkboxValue is Checkbox::valueCallback(): without input the #default_value (NULL is
// 0); a checked checkbox is #return_value, an unchecked one (NULL input) integer 0.
func checkboxValue(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	if input == false {
		if d := element.Value("#default_value"); d != nil {
			return d, nil
		}
		return int64(0), nil
	}
	if input != nil {
		return element.Value("#return_value"), nil
	}
	return int64(0), nil
}

// processCheckbox is Checkbox::processCheckbox(): #checked from #value and #return_value.
func processCheckbox(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	value := element.Value("#value")
	switch v := value.(type) {
	case bool:
		element.Set("#checked", v)
	case int64:
		if v == 0 {
			element.Set("#checked", false)
			return element, nil
		}
		element.Set("#checked", phparray.ScalarString(value) == phparray.ScalarString(element.Value("#return_value")))
	case int:
		if v == 0 {
			element.Set("#checked", false)
			return element, nil
		}
		element.Set("#checked", phparray.ScalarString(value) == phparray.ScalarString(element.Value("#return_value")))
	default:
		// Compare as strings, so that 15 is not considered equal to '15foo', but 1 is
		// considered equal to '1'.
		element.Set("#checked", phparray.ScalarString(value) == phparray.ScalarString(element.Value("#return_value")))
	}
	return element, nil
}

// preRenderCheckbox is Checkbox::preRenderCheckbox().
func preRenderCheckbox(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	ensure(element, "#attributes").Set("type", "checkbox")
	render.SetAttributes(element, phparray.Of(int64(0), "id", int64(1), "name", "#return_value", "value"))
	// Unchecked checkbox has #value of integer 0.
	if phparray.ToBool(element.Value("#checked")) {
		ensure(element, "#attributes").Set("checked", "checked")
	}
	setAttributes(element, "form-checkbox")
	return element, nil
}

// processSelect is Select::processSelect(): a #multiple select's name, or the empty option
// of a required select without a default value (or with #empty_value / #empty_option).
func processSelect(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	if phparray.ToBool(element.Value("#multiple")) {
		attrs := ensure(element, "#attributes")
		attrs.Set("multiple", "multiple")
		attrs.Set("name", phparray.ScalarString(element.Value("#name"))+"[]")
	} else {
		required := phparray.ToBool(element.Value("#required"))
		if states, ok := element.Value("#states").(*phparray.Array); ok && isset(states, "required") {
			required = true
		}
		if (required && !isset(element, "#default_value")) || isset(element, "#empty_value") || isset(element, "#empty_option") {
			if !element.Has("#empty_value") {
				element.Set("#empty_value", "")
			}
			if !element.Has("#empty_option") {
				if required {
					element.Set("#empty_option", tr("- Select -", nil))
				} else {
					element.Set("#empty_option", tr("- None -", nil))
				}
			}
			// The empty option is prepended to #options and purposively not merged.
			options := phparray.Of(element.Value("#empty_value"), element.Value("#empty_option"))
			if existing, ok := element.Value("#options").(*phparray.Array); ok {
				for k, v := range existing.All() {
					if !options.Has(k) {
						options.Set(k, v)
					}
				}
			}
			element.Set("#options", options)
		}
	}
	// Provide the correct default value for #sort_start.
	if element.Value("#sort_start") == nil {
		if isset(element, "#empty_value") {
			element.Set("#sort_start", int64(1))
		} else {
			element.Set("#sort_start", int64(0))
		}
	}
	return element, nil
}

// selectValue is Select::valueCallback().
func selectValue(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	if input == false {
		return nil, nil
	}
	if phparray.ToBool(element.Value("#multiple")) {
		// If an enabled multi-select submits NULL, all items are unselected. A disabled
		// multi-select always submits NULL, and the default value is used.
		if !phparray.ToBool(element.Value("#disabled")) {
			out := phparray.New()
			if a, ok := input.(*phparray.Array); ok {
				for _, v := range a.Values() {
					out.Set(v, v)
				}
			}
			return out, nil
		}
		if d, ok := element.Value("#default_value").(*phparray.Array); ok {
			return d, nil
		}
		return phparray.New(), nil
	}
	if isset(element, "#empty_value") {
		if s, ok := input.(string); ok && s == phparray.ScalarString(element.Value("#empty_value")) {
			return element.Value("#empty_value"), nil
		}
	}
	return input, nil
}

// preRenderSelect is Select::preRenderSelect().
func preRenderSelect(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	render.SetAttributes(element, phparray.List("id", "name", "size"))
	setAttributes(element, "form-select")
	return element, nil
}

// preRenderDetails is Details::preRenderDetails().
func preRenderDetails(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	render.SetAttributes(element, phparray.List("id"))
	// The .js-form-wrapper class is required for #states to treat details like containers.
	setAttributes(element, "js-form-wrapper", "form-wrapper")
	// Collapsible details.
	ensure(ensure(element, "#attached"), "library").Append("core/drupal.collapse")
	// Open the detail if specified or if a child has an error.
	if phparray.ToBool(element.Value("#open")) || phparray.ToBool(element.Value("#children_errors")) {
		ensure(element, "#attributes").Set("open", "open")
	}
	// Do not render optional details elements if there are no children.
	if parents, ok := element.Value("#parents").(*phparray.Array); ok {
		var parts []string
		for _, p := range parents.Values() {
			parts = append(parts, phparray.ScalarString(p))
		}
		if phparray.ToBool(element.Value("#optional")) {
			groups, _ := element.Value("#groups").(*phparray.Array)
			var group *phparray.Array
			if groups != nil {
				group, _ = groups.Value(strings.Join(parts, "][")).(*phparray.Array)
			}
			if group == nil {
				group = phparray.New()
			}
			visible, err := render.VisibleChildren(group)
			if err != nil {
				return nil, err
			}
			if len(visible) == 0 {
				element.Set("#printed", true)
			}
		}
	}
	return element, nil
}
