package asset

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// CSSCollectionGrouper is Drupal\Core\Asset\CssCollectionGrouper.
type CSSCollectionGrouper struct{}

// Group is group(): consecutive preprocessable file assets of the same group and print-ness
// share a group; every external or non-preprocessed asset is a group of its own. Each group
// is the first item without data, weight and basename, media 'all' unless 'print', plus
// 'items'.
func (CSSCollectionGrouper) Group(css *phparray.Array) *phparray.Array {
	groups := phparray.New()
	// groupKeys and currentGroupKeys are PHP arrays, FALSE or NULL (nil).
	var groupKeys, currentGroupKeys any
	i := int64(-1)
	for _, it := range css.All() {
		item, _ := it.(*phparray.Array)
		switch item.Value("type") {
		case "file":
			if phparray.ToBool(item.Value("preprocess")) {
				groupKeys = phparray.List(item.Value("type"), item.Value("group"), item.Value("media") == "print")
			} else {
				groupKeys = false
			}
		case "external":
			groupKeys = false
			// Any other type keeps the previous item's keys, as PHP's switch does.
		}
		if !phparray.Identical(groupKeys, currentGroupKeys) {
			i++
			group := item.Copy()
			if group.Value("media") != "print" {
				group.Set("media", "all")
			}
			group.Delete("data")
			group.Delete("weight")
			group.Delete("basename")
			group.Set("items", phparray.New())
			groups.Set(i, group)
			if phparray.ToBool(groupKeys) {
				currentGroupKeys = groupKeys
			} else {
				currentGroupKeys = nil
			}
		}
		groups.Value(i).(*phparray.Array).Value("items").(*phparray.Array).Append(item)
	}
	return groups
}
