package asset

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// AssetCollectionGrouper is AssetCollectionGrouperInterface.
type AssetCollectionGrouper interface {
	Group(assets *phparray.Array) *phparray.Array
}

// JSCollectionGrouper is Drupal\Core\Asset\JsCollectionGrouper.
type JSCollectionGrouper struct{}

// Group is group(): consecutive preprocessable file assets of the same group share a group;
// every external or non-preprocessed asset is a group of its own. Each group is the first
// item without data and weight, plus 'items'.
func (JSCollectionGrouper) Group(js *phparray.Array) *phparray.Array {
	groups := phparray.New()
	// groupKeys and currentGroupKeys are PHP arrays, FALSE or NULL (nil).
	var groupKeys, currentGroupKeys any
	i := int64(-1)
	for _, it := range js.All() {
		item, _ := it.(*phparray.Array)
		if item == nil {
			item = phparray.New()
		}
		switch item.Value("type") {
		case "file":
			if phparray.ToBool(item.Value("preprocess")) {
				groupKeys = phparray.List(item.Value("type"), item.Value("group"))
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
			group.Delete("data")
			group.Delete("weight")
			group.Set("items", phparray.New())
			groups.Set(i, group)
			if phparray.ToBool(groupKeys) {
				currentGroupKeys = groupKeys
			} else {
				currentGroupKeys = nil
			}
		}
		// A first item of another type (a setting) has no group yet: PHP's
		// $groups[-1]['items'][] creates one.
		if !groups.Has(i) {
			groups.Set(i, phparray.Of("items", phparray.New()))
		}
		groups.Value(i).(*phparray.Array).Value("items").(*phparray.Array).Append(item)
	}
	return groups
}
