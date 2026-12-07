package element

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// tableTypes are the table, dropbutton and operations element types (Table, Dropbutton,
// Operations).
func tableTypes() map[string]render.ElementType {
	return map[string]render.ElementType{
		"table":      {Class: ns + "Table", Form: true, Info: tableInfo},
		"dropbutton": {Class: ns + "Dropbutton", Info: dropbuttonInfo},
		"operations": {Class: ns + "Operations", Info: operationsInfo},
	}
}

func tableInfo() *phparray.Array {
	return phparray.Of(
		"#header", phparray.New(),
		"#rows", phparray.New(),
		"#empty", "",
		// Properties for tableselect support.
		"#input", true,
		"#tree", true,
		"#tableselect", false,
		"#sticky", false,
		"#responsive", true,
		"#multiple", true,
		"#js_select", true,
		"#process", callables("Table", "processTable"),
		"#element_validate", callables("Table", "validateTable"),
		// Properties for tabledrag support.
		"#tabledrag", phparray.New(),
		// Render properties.
		"#pre_render", callables("Table", "preRenderTable"),
		"#theme", "table",
	)
}

func dropbuttonInfo() *phparray.Array {
	return phparray.Of(
		"#pre_render", callables("Dropbutton", "preRenderDropbutton"),
		"#theme", "links__dropbutton",
	)
}

// operationsInfo is Operations::getInfo(): ['#theme' => ...] + parent::getInfo(), the
// parent's callables named after the Operations class (static::class).
func operationsInfo() *phparray.Array {
	return phparray.Of(
		"#theme", "links__dropbutton__operations",
		"#pre_render", callables("Operations", "preRenderDropbutton"),
	)
}

// tableCallbacks are the callbacks of the table and dropbutton types.
func tableCallbacks(add func(class, method string, fn any)) {
	add("Table", "processTable", form.ProcessFunc(processTable))
	add("Table", "validateTable", form.ElementValidateFunc(validateTable))
	add("Table", "preRenderTable", render.PreRenderFunc(preRenderTable))
	add("Table", "valueCallback", form.ValueFunc(tableValue))
	for _, class := range []string{"Dropbutton", "Operations"} {
		add(class, "preRenderDropbutton", render.PreRenderFunc(preRenderDropbutton))
	}
}

// tableValue is Table::valueCallback(): only a tableselect with #multiple has a value here.
func tableValue(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	if !phparray.ToBool(element.Value("#tableselect")) || !phparray.ToBool(element.Value("#multiple")) {
		return nil, nil
	}
	if input == false {
		def, ok := element.Value("#default_value").(*phparray.Array)
		value := phparray.New()
		if ok {
			for k, v := range def.All() {
				if phparray.ToBool(v) {
					value.Set(k, k)
				}
			}
		}
		return value, nil
	}
	in, ok := input.(*phparray.Array)
	if !ok {
		return phparray.New(), nil
	}
	value := phparray.New()
	for _, v := range in.Values() {
		value.Set(v, v)
	}
	return value, nil
}

// processTable is Table::processTable(). The tableselect columns (checkboxes or radios per
// row) are not ported: those element types do not exist yet.
func processTable(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	if phparray.ToBool(element.Value("#tableselect")) {
		return nil, errNotPorted("#tableselect")
	}
	return element, nil
}

// validateTable is Table::validateTable().
func validateTable(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) error {
	trigger := state.TriggeringElement()
	if trigger == nil || !phparray.ToBool(trigger.Value("#tableselect")) {
		return nil
	}
	if phparray.ToBool(element.Value("#multiple")) {
		value, ok := element.Value("#value").(*phparray.Array)
		selected := false
		if ok {
			for _, v := range value.Values() {
				if phparray.ToBool(v) {
					selected = true
					break
				}
			}
		}
		if !selected {
			_, err := state.SetError(element, crender.NewFormattableMarkup("No items selected.", nil))
			return err
		}
		return nil
	}
	if v := element.Value("#value"); v == nil || v == "" {
		_, err := state.SetError(element, crender.NewFormattableMarkup("No item selected.", nil))
		return err
	}
	return nil
}

// preRenderTable is Table::preRenderTable(): children become rows, the ID an attribute, and
// the sticky and responsive behaviours are attached. #tabledrag (drupal_attach_tabledrag())
// is not ported.
func preRenderTable(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	children, err := render.Children(element, false)
	if err != nil {
		return nil, err
	}
	rows := ensure(element, "#rows")
	for _, first := range children {
		child, _ := element.Value(first).(*phparray.Array)
		if child == nil {
			continue
		}
		row := phparray.Of("data", phparray.New())
		// Apply attributes of first-level elements as table row attributes.
		if attrs, ok := child.Value("#attributes").(*phparray.Array); ok {
			for k, v := range attrs.All() {
				if !row.Has(k) {
					row.Set(k, v)
				}
			}
		}
		// Turn second-level elements into table row columns.
		cells, err := render.Children(child, false)
		if err != nil {
			return nil, err
		}
		data := row.Value("data").(*phparray.Array)
		for _, second := range cells {
			cell, _ := child.Value(second).(*phparray.Array)
			column := phparray.Of("data", cell)
			if cell != nil {
				if wrapper, ok := cell.Value("#wrapper_attributes").(*phparray.Array); ok {
					for k, v := range wrapper.All() {
						if !column.Has(k) {
							column.Set(k, v)
						}
					}
				}
			}
			data.Append(column)
		}
		rows.Append(row)
	}
	// Take over $element['#id'] as HTML ID attribute, if not already set.
	render.SetAttributes(element, phparray.List("id"))
	header, _ := element.Value("#header").(*phparray.Array)
	hasHeader := header != nil && header.Len() > 0
	if hasHeader && phparray.ToBool(element.Value("#sticky")) {
		ensure(ensure(element, "#attached"), "library").Append("core/drupal.tableheader")
		ensure(ensure(element, "#attributes"), "class").Append("sticky-header")
	}
	if hasHeader && phparray.ToBool(element.Value("#responsive")) {
		ensure(ensure(element, "#attached"), "library").Append("core/drupal.tableresponsive")
		// Add 'responsive-enabled' class to the table to identify it for JS.
		ensure(ensure(element, "#attributes"), "class").Append("responsive-enabled")
	}
	if tabledrag, ok := element.Value("#tabledrag").(*phparray.Array); ok && tabledrag.Len() > 0 {
		return nil, errNotPorted("#tabledrag")
	}
	return element, nil
}

// preRenderDropbutton is Dropbutton::preRenderDropbutton().
func preRenderDropbutton(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	ensure(ensure(element, "#attached"), "library").Append("core/drupal.dropbutton")
	classes := ensure(ensure(element, "#attributes"), "class")
	classes.Append("dropbutton")
	if t := element.Value("#dropbutton_type"); phparray.ToBool(t) {
		classes.Append("dropbutton--" + phparray.ScalarString(t))
	}
	wrappers, _ := element.Value("#theme_wrappers").(*phparray.Array)
	unshifted := phparray.List("dropbutton_wrapper")
	if wrappers != nil {
		for k, v := range wrappers.All() {
			if _, isInt := k.(int64); isInt {
				unshifted.Append(v)
			} else {
				unshifted.Set(k, v)
			}
		}
	}
	element.Set("#theme_wrappers", unshifted)
	// Enable targeted theming of specific dropbuttons (e.g., 'operations' or
	// 'operations__node').
	if subtype, ok := element.Get("#subtype"); ok && subtype != nil {
		element.Set("#theme", phparray.ScalarString(element.Value("#theme"))+"__"+phparray.ScalarString(subtype))
	}
	return element, nil
}
