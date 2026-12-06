package phparray

// Merge is array_merge(): integer keys are renumbered, string keys overwrite. The arrays are not
// changed; nested arrays are shared with the result.
func Merge(arrays ...*Array) *Array {
	out := New()
	for _, a := range arrays {
		for k, v := range a.All() {
			if _, isInt := k.(int64); isInt {
				out.Append(v)
			} else {
				out.Set(k, v)
			}
		}
	}
	return out
}

// MergeRecursive is array_merge_recursive(): like Merge, except that a string key present in
// both arrays collects the values: an existing non-array value becomes a list of itself (NULL too), an array
// value is merged into it recursively and any other value is appended. The arrays are not changed.
func MergeRecursive(arrays ...*Array) *Array {
	out := New()
	for _, a := range arrays {
		mergeRecursiveInto(out, a)
	}
	return out
}

func mergeRecursiveInto(dest, src *Array) {
	for k, v := range src.All() {
		if _, isInt := k.(int64); isInt {
			out := v
			if sub, ok := v.(*Array); ok {
				out = sub.Copy()
			}
			dest.Append(out)
			continue
		}
		existing, ok := dest.Get(k)
		if !ok {
			if sub, isArr := v.(*Array); isArr {
				v = sub.Copy()
			}
			dest.Set(k, v)
			continue
		}
		var target *Array
		switch e := existing.(type) {
		case *Array:
			target = e.Copy()
		default:
			target = List(e)
		}
		if sub, isArr := v.(*Array); isArr {
			mergeRecursiveInto(target, sub)
		} else {
			target.Append(v)
		}
		dest.Set(k, target)
	}
}
