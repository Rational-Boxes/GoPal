package claro

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// preprocessAdminBlock is preprocessAdminBlock(): the panel class on the block's content.
func preprocessAdminBlock(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	block, ok := variables.Value("block").(*phparray.Array)
	if !ok || !phparray.ToBool(nonEmpty(block.Value("content"))) {
		return nil
	}
	block = block.Copy()
	path(block, "content", "#attributes", "class").Append("admin-list--panel")
	variables.Set("block", block)
	return nil
}

// preprocessAdminBlockContent is preprocessAdminBlockContent(): the items' links get the
// admin-item__link class and become Link objects; empty descriptions are removed.
func preprocessAdminBlockContent(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	content, ok := variables.Value("content").(*phparray.Array)
	if !ok {
		return nil
	}
	content = content.Copy()
	for key, v := range content.All() {
		item, ok := v.(*phparray.Array)
		if !ok {
			continue
		}
		u, ok := item.Value("url").(*routing.URL)
		if !ok {
			continue
		}
		// The URL object is shared, as in PHP.
		attributes, _ := u.Option("attributes").(*phparray.Array)
		if attributes == nil {
			attributes = phparray.New()
		} else {
			attributes = attributes.Copy()
		}
		path(attributes, "class").Append("admin-item__link")
		u.SetOption("attributes", attributes)
		item.Set("link", routing.LinkFromTextAndURL(item.Value("title"), u))
		description := item.Value("description")
		if !phparray.ToBool(nonEmpty(description)) || !phparray.ToBool(nonEmpty(arrayOf(description).Value("#markup"))) {
			item.Delete("description")
		}
		content.Set(key, item)
	}
	variables.Set("content", content)
	return nil
}

// nonEmpty is the value for empty(): an empty array is falsy.
func nonEmpty(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Len() > 0
	}
	return v
}
