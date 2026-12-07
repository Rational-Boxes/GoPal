package theme

import (
	"context"
	"errors"
	"slices"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// Responsive priority classes (RESPONSIVE_PRIORITY_MEDIUM, RESPONSIVE_PRIORITY_LOW).
const (
	ResponsivePriorityMedium = "priority-medium"
	ResponsivePriorityLow    = "priority-low"
)

// errTableSortNotPorted reports a sortable header cell: TableSort is not ported yet.
var errTableSortNotPorted = errors.New("theme: sortable table headers (TableSort) are not ported")

// PreprocessTable is preprocessTable(). Sortable headers (cells with 'field', which need
// TableSort and the request's sort and order) are not ported and fail.
func (p *ThemePreprocess) PreprocessTable(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	// Format the table columns.
	if colgroups, ok := variables.Value("colgroups").(*phparray.Array); ok && colgroups.Len() > 0 {
		for key, colgroup := range colgroups.All() {
			group := arrayValue(colgroup)
			var cols any = group
			colgroupAttributes := phparray.New()
			if isset(group, "data") {
				cols = group.Value("data")
				colgroupAttributes = group.Copy()
				colgroupAttributes.Delete("data")
			}
			built := phparray.Of("attributes", coretemplate.NewAttribute(colgroupAttributes), "cols", phparray.New())
			if c, ok := cols.(*phparray.Array); ok && c.Len() > 0 {
				for colKey, col := range c.All() {
					built.Value("cols").(*phparray.Array).Set(colKey, phparray.Of("attributes", coretemplate.NewAttribute(arrayValue(col))))
				}
			}
			colgroups.Set(key, built)
		}
	}

	// Build an associative array of responsive classes keyed by column.
	responsiveClasses := map[int]string{}

	// Format the table header.
	headerColumns := int64(0)
	if header, ok := variables.Value("header").(*phparray.Array); ok && header.Len() > 0 {
		responsiveIndex := -1
		for colKey, cell := range header.Copy().All() {
			responsiveIndex++
			var content any
			var attributes *coretemplate.Attribute
			isHeader := true
			if c, ok := cell.(*phparray.Array); !ok {
				headerColumns++
				content = cell
				attributes = coretemplate.NewAttribute(nil)
			} else {
				c = c.Copy()
				if isset(c, "colspan") {
					headerColumns += phparray.ToInt(c.Value("colspan"))
				} else {
					headerColumns++
				}
				content = ""
				if isset(c, "data") {
					content = c.Value("data")
					c.Delete("data")
				}
				if v, ok := c.Get("header"); ok && v != nil {
					isHeader = phparray.ToBool(v)
				}
				c.Delete("header")
				if classes, ok := c.Value("class").(*phparray.Array); ok && classes.Len() > 0 {
					values := classes.Values()
					if slices.Contains(values, any(ResponsivePriorityMedium)) {
						responsiveClasses[responsiveIndex] = ResponsivePriorityMedium
					} else if slices.Contains(values, any(ResponsivePriorityLow)) {
						responsiveClasses[responsiveIndex] = ResponsivePriorityLow
					}
				}
				// TableSort::header() changes only cells with a 'field'.
				if isset(c, "field") {
					return errTableSortNotPorted
				}
				attributes = coretemplate.NewAttribute(c)
			}
			tag := "td"
			if isHeader {
				tag = "th"
			}
			header.Set(colKey, phparray.Of("tag", tag, "attributes", attributes, "content", content))
		}
	}
	variables.Set("header_columns", headerColumns)

	// Rows and footer have the same structure.
	for _, section := range []string{"rows", "footer"} {
		rows, ok := variables.Value(section).(*phparray.Array)
		if !ok || rows.Len() == 0 {
			continue
		}
		for rowKey, row := range rows.Copy().All() {
			var cells any = row
			rowAttributes := phparray.New()
			if r, ok := row.(*phparray.Array); ok && isset(r, "data") {
				cells = r.Value("data")
				variables.Set("no_striping", phparray.ToBool(r.Value("no_striping")))
				rowAttributes = r.Copy()
				rowAttributes.Delete("data")
				rowAttributes.Delete("no_striping")
			}
			builtCells := phparray.New()
			built := phparray.Of("attributes", coretemplate.NewAttribute(rowAttributes), "cells", builtCells)
			if c, ok := cells.(*phparray.Array); ok && c.Len() > 0 {
				responsiveIndex := -1
				for colKey, cell := range c.All() {
					responsiveIndex++
					var content any
					cellAttributes := phparray.New()
					isHeader := false
					if ca, ok := cell.(*phparray.Array); !ok {
						content = cell
					} else {
						ca = ca.Copy()
						content = ""
						if isset(ca, "data") {
							content = ca.Value("data")
							ca.Delete("data")
						}
						isHeader = phparray.ToBool(ca.Value("header"))
						ca.Delete("header")
						cellAttributes = ca
					}
					// The active table sort information needs TableSort; a header without
					// a 'field' (all that is ported) is never the active sort.
					if class, ok := responsiveClasses[responsiveIndex]; ok {
						ensureArray(cellAttributes, "class").Append(class)
					}
					tag := "td"
					if isHeader {
						tag = "th"
					}
					builtCells.Set(colKey, phparray.Of("tag", tag, "attributes", coretemplate.NewAttribute(cellAttributes), "content", content))
				}
			}
			rows.Set(rowKey, built)
		}
	}
	if !phparray.ToBool(variables.Value("no_striping")) {
		setAttributeKey(variables, "data-striping", int64(1))
	}
	return nil
}

// setAttributeKey is $variables['attributes'][$key] = $value, for an attributes array or
// an Attribute object.
func setAttributeKey(variables *phparray.Array, key string, value any) {
	switch attrs := variables.Value("attributes").(type) {
	case *coretemplate.Attribute:
		attrs.OffsetSet(key, value)
	case *phparray.Array:
		attrs.Set(key, value)
	default:
		variables.Set("attributes", phparray.Of(key, value))
	}
}

// PreprocessLinks is preprocessLinks(). Links with a 'language' option and Ajax links are
// not used by ported pages; a language gives no data-drupal-language attribute yet.
func (p *ThemePreprocess) PreprocessLinks(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	links, ok := variables.Value("links").(*phparray.Array)
	if !ok || links.Len() == 0 {
		return nil
	}
	// Prepend the heading to the list, if any.
	if heading := variables.Value("heading"); phparray.ToBool(heading) {
		h, isArray := heading.(*phparray.Array)
		if !isArray {
			h = phparray.Of("text", heading)
		} else {
			h = h.Copy()
		}
		if !h.Has("level") {
			h.Set("level", "h2")
		}
		if !h.Has("attributes") {
			h.Set("attributes", phparray.New())
		}
		h.Set("attributes", coretemplate.NewAttribute(arrayValue(h.Value("attributes"))))
		variables.Set("heading", h)
	}

	out := phparray.New()
	for key, l := range links.All() {
		link := arrayValue(l).Copy()
		for _, k := range []string{"ajax", "url"} {
			if !link.Has(k) {
				link.Set(k, nil)
			}
		}
		item := phparray.New()
		liAttributes := phparray.New()
		options := link.Copy()
		options.Delete("title")
		options.Delete("url")
		linkElement := phparray.Of(
			"#type", "link",
			"#title", link.Value("title"),
			"#options", options,
			"#url", link.Value("url"),
			"#ajax", link.Value("ajax"),
		)
		if url := link.Value("url"); url != nil {
			if phparray.ToBool(variables.Value("set_active_class")) {
				options.Set("set_active_class", true)
				if query, ok := link.Value("query").(*phparray.Array); ok && query.Len() > 0 {
					sorted := phparray.New()
					keys := query.Keys()
					sort.Slice(keys, func(i, j int) bool {
						return phparray.ScalarString(keys[i]) < phparray.ScalarString(keys[j])
					})
					for _, k := range keys {
						sorted.Set(k, query.Value(k))
					}
					encoded, err := serialization.JSONEncode(sorted)
					if err != nil {
						return err
					}
					liAttributes.Set("data-drupal-link-query", encoded)
				}
				if u, ok := url.(*routing.URL); ok && u.IsRouted() && p.InternalPath != nil {
					systemPath, err := p.InternalPath(ctx, u)
					if err != nil {
						return err
					}
					if systemPath == "" {
						systemPath = "<front>"
					}
					liAttributes.Set("data-drupal-link-system-path", systemPath)
				}
			}
			item.Set("link", linkElement)
		}
		// Handle title-only text items.
		item.Set("text", link.Value("title"))
		if attrs, ok := link.Value("attributes").(*phparray.Array); ok {
			item.Set("text_attributes", coretemplate.NewAttribute(attrs))
		}
		item.Set("attributes", coretemplate.NewAttribute(liAttributes))
		out.Set(key, item)
	}
	variables.Set("links", out)
	return nil
}
