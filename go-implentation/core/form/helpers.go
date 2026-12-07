package form

import (
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// ---- FormElementHelper ---------------------------------------------------------------------

// GetElementByName is FormElementHelper::getElementByName(): the element of form whose
// #parents joined by "][" are name, or an empty array.
func GetElementByName(name string, form *phparray.Array) *phparray.Array {
	children, _ := render.Children(form, false)
	for _, key := range children {
		child := arrayOf(form.Value(key))
		var parts []string
		for _, p := range keysOf(child.Value("#parents")) {
			parts = append(parts, phparray.ScalarString(p))
		}
		if strings.Join(parts, "][") == name {
			return child
		}
		if element := GetElementByName(name, child); element.Len() > 0 {
			return element
		}
	}
	return phparray.New()
}

// GetElementTitle is FormElementHelper::getElementTitle(): the element's #title, or the
// first title among its children; "" when there is none.
func GetElementTitle(element *phparray.Array) any {
	var title any = ""
	if isset(element, "#title") {
		return element.Value("#title")
	}
	children, _ := render.Children(element, false)
	for _, key := range children {
		if title = GetElementTitle(arrayOf(element.Value(key))); phparray.ToBool(title) {
			break
		}
	}
	return title
}

// ---- FormHelper ----------------------------------------------------------------------------

// RewriteStatesSelector is FormHelper::rewriteStatesSelector(): replaces search with replace
// in the #states selectors of elements and their children.
func RewriteStatesSelector(elements *phparray.Array, search, replace string) {
	if states, ok := elements.Value("#states").(*phparray.Array); ok && states.Len() > 0 {
		for _, state := range states.Keys() {
			if conditions, ok := states.Value(state).(*phparray.Array); ok {
				processStatesArray(conditions, search, replace)
			}
		}
	}
	children, _ := render.Children(elements, false)
	for _, key := range children {
		if child, ok := elements.Value(key).(*phparray.Array); ok {
			RewriteStatesSelector(child, search, replace)
		}
	}
}

// processStatesArray is FormHelper::processStatesArray(): renames the keys of conditions in
// place, keeping their order.
func processStatesArray(conditions *phparray.Array, search, replace string) {
	keys := conditions.Keys()
	updateKeys := false
	for i, id := range keys {
		sid := phparray.ScalarString(id)
		if strings.Contains(sid, search) {
			updateKeys = true
			keys[i] = strings.ReplaceAll(sid, search, replace)
		} else if values, ok := conditions.Value(id).(*phparray.Array); ok {
			processStatesArray(values, search, replace)
		}
	}
	// Updates the states conditions keys if necessary: array_combine($keys, array_values()).
	if updateKeys {
		values := conditions.Values()
		combined := phparray.New()
		for i, k := range keys {
			combined.Set(k, values[i])
		}
		replaceContents(conditions, combined)
	}
}

// ProcessStates is FormHelper::processStates(): attaches the #states JavaScript and puts the
// states on the element's attributes as data-drupal-states.
func ProcessStates(elements *phparray.Array) error {
	ensure(ensure(elements, "#attached"), "library").Append("core/drupal.states")
	// Elements that are actual form input elements use #attributes; others like 'item',
	// or those with child elements, use #wrapper_attributes.
	key := "#attributes"
	if markup, ok := elements.Get("#markup"); ok && markup == "" {
		if input, ok := elements.Get("#input"); ok && input == true {
			key = "#wrapper_attributes"
		}
	}
	encoded, err := serialization.JSONEncode(elements.Value("#states"))
	if err != nil {
		return err
	}
	ensure(elements, key).Set("data-drupal-states", encoded)
	return nil
}

// ---- OptGroup ------------------------------------------------------------------------------

// OptionObject is an object in #options with an "option" property (a stdClass in PHP, as
// taxonomy builds them); Option nil is an object without it.
type OptionObject struct {
	Option *phparray.Array
}

// FlattenOptions is OptGroup::flattenOptions(): the options of nested option groups as one
// array.
func FlattenOptions(array *phparray.Array) *phparray.Array {
	options := phparray.New()
	doFlattenOptions(array, options)
	return options
}

func doFlattenOptions(array, options *phparray.Array) {
	for key, value := range array.All() {
		if o, ok := value.(*OptionObject); ok && o.Option != nil {
			doFlattenOptions(o.Option, options)
		} else if a, ok := value.(*phparray.Array); ok {
			doFlattenOptions(a, options)
		} else {
			options.Set(key, value)
		}
	}
}

// ---- ConfirmFormHelper ---------------------------------------------------------------------

// ConfirmForm is ConfirmFormInterface.
type ConfirmForm interface {
	Form
	Question() any
	CancelURL() *routing.URL
	Description() any
	ConfirmText() any
	CancelText() any
	FormName() string
}

// PathValidator is the path.validator service's getUrlIfValidWithoutAccessCheck(): the URL
// of a valid internal path (without a leading slash), or nil.
type PathValidator interface {
	URLIfValidWithoutAccessCheck(path string) *routing.URL
}

// BuildCancelLink is ConfirmFormHelper::buildCancelLink(): the cancel link render array of a
// confirmation form. PHP takes the path validator from the container; Go takes it as an
// argument.
func BuildCancelLink(form ConfirmForm, request *http.Request, pathValidator PathValidator) *phparray.Array {
	var url *routing.URL
	// If a destination is specified, that serves as the cancel link.
	query := request.URL.Query()
	if query.Has("destination") {
		options := utility.ParseURL(query.Get("destination"))
		url = fromUserInput("/"+strings.TrimLeft(options.Path, "/"), options, pathValidator)
	}
	// Check for a route-based cancel link.
	if url == nil {
		url = form.CancelURL()
	}
	return phparray.Of(
		"#type", "link",
		"#title", form.CancelText(),
		"#attributes", phparray.Of("class", phparray.List("button", "dialog-cancel")),
		"#url", url,
		"#cache", phparray.Of("contexts", phparray.List("url.query_args:destination")),
	)
}

// fromUserInput is Url::fromUserInput($input, $options) for an internal path: the path
// validator's URL for the path, with options added. A path the validator does not know
// becomes a 'base:' URL in PHP; unrouted URLs are not ported, so it gives nil (the cancel
// link then falls back to the form's cancel URL, as PHP does for an invalid input).
func fromUserInput(input string, parts utility.URLParts, pathValidator PathValidator) *routing.URL {
	path := input
	switch {
	case path == "":
		path = "<none>"
	case path == "/":
		path = "<front>"
	default:
		path = path[1:]
		if utility.IsExternal(path) {
			// \InvalidArgumentException: the cancel link falls back to the form's URL.
			return nil
		}
	}
	if pathValidator == nil {
		return nil
	}
	url := pathValidator.URLIfValidWithoutAccessCheck(path)
	if url == nil {
		return nil
	}
	// Allow specifying additional options: $url->setOptions($options + $url->getOptions()).
	query := parts.Query
	if query == nil {
		query = phparray.New()
	}
	options := phparray.Of("path", parts.Path, "query", query, "fragment", parts.Fragment)
	addDefaults(options, url.Options())
	url.SetOptions(options)
	return url
}
