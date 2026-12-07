package claro

import (
	"context"
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
)

// preprocessLinks is ClaroHooks::preprocessLinks(). Its first loop, which turns the system
// theme routes' links into action links, assigns to the foreach copy and changes nothing in
// PHP, so it is not ported. The link keys become classes.
func preprocessLinks(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	links, ok := variables.Value("links").(*phparray.Array)
	if !ok || links.Len() == 0 {
		return nil
	}
	for key, value := range links.All() {
		if isNumeric(key) {
			continue
		}
		item, _ := value.(*phparray.Array)
		if item == nil {
			continue
		}
		if attrs, ok := item.Value("attributes").(*coretemplate.Attribute); ok {
			attrs.AddClass(utility.GetClass(phparray.ScalarString(key)))
		}
	}
	return nil
}

// isNumeric is is_numeric() for an array key.
func isNumeric(key any) bool {
	switch k := key.(type) {
	case int64, int:
		return true
	case string:
		_, err := strconv.ParseFloat(k, 64)
		return err == nil
	}
	return false
}

// preprocessLinksDropbutton is ClaroHooks::preprocessLinksDropbutton().
func preprocessLinksDropbutton(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	links, _ := variables.Value("links").(*phparray.Array)
	if links != nil && links.Len() > 0 {
		class := "dropbutton--single"
		if links.Len() > 1 {
			class = "dropbutton--multiple"
		}
		addAttributeClass(variables, class)
	}
	if links == nil {
		return nil
	}
	for _, value := range links.All() {
		if item, ok := value.(*phparray.Array); ok {
			if attrs, ok := item.Value("attributes").(*coretemplate.Attribute); ok {
				attrs.AddClass("dropbutton__item")
			}
		}
	}
	return nil
}

// addAttributeClass is $variables['attributes']['class'][] = $class, for an attributes
// array or an Attribute object.
func addAttributeClass(variables *phparray.Array, class string) {
	switch attrs := variables.Value("attributes").(type) {
	case *coretemplate.Attribute:
		attrs.AddClass(class)
	case *phparray.Array:
		path(attrs, "class").Append(class)
	default:
		variables.Set("attributes", phparray.Of("class", phparray.List(class)))
	}
}

// preprocessTable is ClaroHooks::preprocessTable(). Sortable headers (Link content) do not
// reach here yet: ThemePreprocess::preprocessTable() refuses them.
func preprocessTable(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	rows, ok := variables.Value("rows").(*phparray.Array)
	if !ok || rows.Len() == 0 {
		return nil
	}
	// Mark the whole table and the first cells if rows are draggable.
	draggableRowFound := false
	for _, r := range rows.All() {
		row, _ := r.(*phparray.Array)
		if row == nil {
			continue
		}
		attrs, ok := row.Value("attributes").(*coretemplate.Attribute)
		if !ok || !attrs.HasClass("draggable") {
			continue
		}
		if !draggableRowFound {
			addAttributeClass(variables, "draggable-table")
			draggableRowFound = true
		}
		cells, _ := row.Value("cells").(*phparray.Array)
		if cells == nil || cells.Len() == 0 {
			continue
		}
		first, _ := cells.Value(cells.Keys()[0]).(*phparray.Array)
		if first == nil {
			continue
		}
		if a, ok := first.Value("attributes").(*coretemplate.Attribute); ok {
			a.AddClass("tabledrag-cell")
			if !phparray.ToBool(first.Value("content")) {
				a.AddClass("tabledrag-cell--only-drag")
			}
		}
	}
	return nil
}
