package filter

import (
	"context"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/net/html"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// The filter classes, under the names their definitions give.
const (
	ClassFilterHTML            = `Drupal\filter\Plugin\Filter\FilterHtml`
	ClassFilterAutoP           = `Drupal\filter\Plugin\Filter\FilterAutoP`
	ClassFilterURL             = `Drupal\filter\Plugin\Filter\FilterUrl`
	ClassFilterHTMLCorrector   = `Drupal\filter\Plugin\Filter\FilterHtmlCorrector`
	ClassFilterHTMLEscape      = `Drupal\filter\Plugin\Filter\FilterHtmlEscape`
	ClassFilterHTMLImageSecure = `Drupal\filter\Plugin\Filter\FilterHtmlImageSecure`
	ClassFilterAlign           = `Drupal\filter\Plugin\Filter\FilterAlign`
	ClassFilterNull            = `Drupal\filter\Plugin\Filter\FilterNull`
	ClassFilterImageLazyLoad   = `Drupal\filter\Plugin\Filter\FilterImageLazyLoad`
)

// FilterHTML is FilterHtml (filter_html): only the allowed tags and attributes are kept.
type FilterHTML struct {
	FilterBase
	restrictions *phparray.Array
}

// NewFilterHTML is the filter_html constructor.
func NewFilterHTML(_ *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error) {
	f := &FilterHTML{}
	f.InitFilter(f, configuration, pluginID, definition)
	return f, nil
}

var whitespaceRun = regexp.MustCompile(`[\t\n\v\f\r ]+`)

// SetConfiguration is setConfiguration(): allowed_html's whitespace is collapsed, and the
// restrictions are calculated again.
func (f *FilterHTML) SetConfiguration(configuration *phparray.Array) {
	if configuration != nil {
		if settings, ok := configuration.Value("settings").(*phparray.Array); ok {
			if v := settings.Value("allowed_html"); v != nil {
				configuration = configuration.Copy()
				settings = settings.Copy()
				settings.Set("allowed_html", whitespaceRun.ReplaceAllString(phparray.ScalarString(v), " "))
				configuration.Set("settings", settings)
			}
		}
	}
	f.FilterBase.SetConfiguration(configuration)
	f.restrictions = nil
}

// Process is process(): Xss::filter() with the allowed tags, then the attribute filtering.
func (f *FilterHTML) Process(_ context.Context, text, _ string) (*FilterProcessResult, error) {
	restrictions := f.HTMLRestrictions()
	allowed, _ := restrictions.Value("allowed").(*phparray.Array)
	tags := []string{}
	for _, k := range allowed.Keys() {
		if t := phparray.ScalarString(k); t != "*" {
			tags = append(tags, t)
		}
	}
	text = utility.XssFilter(text, tags, FilterProtocols)
	return NewFilterProcessResult(f.FilterAttributes(text)), nil
}

// allowedAttributes is filterAttributes()' ['exact' => [], 'prefix' => []] list; a value is
// true, false or another allowedAttributes (the allowed attribute values).
type allowedAttributes struct {
	exact  map[string]any
	prefix []prefixValue
}

type prefixValue struct {
	prefix string
	value  any
}

// isEmptyAllowed is empty($allowed_value).
func isEmptyAllowed(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case bool:
		return !x
	case *allowedAttributes:
		return len(x.exact) == 0 && len(x.prefix) == 0
	}
	return false
}

// findAllowedValue is findAllowedValue(): nil is FALSE.
func findAllowedValue(allowed *allowedAttributes, name string) any {
	if v, ok := allowed.exact[name]; ok && v != nil {
		return v
	}
	for _, p := range allowed.prefix {
		if strings.HasPrefix(name, p.prefix) {
			return p.value
		}
	}
	return nil
}

// prepareAttributeValues is prepareAttributeValues().
func prepareAttributeValues(values any) any {
	if b, ok := values.(bool); ok {
		return b
	}
	a, ok := values.(*phparray.Array)
	if !ok {
		return values
	}
	result := &allowedAttributes{exact: map[string]any{}}
	prefixes := map[string]any{}
	for k, allowed := range a.All() {
		name := phparray.ScalarString(k)
		if strings.HasSuffix(name, "*") && !strings.HasPrefix(name, "*") {
			prefixes[strings.ReplaceAll(name, "*", "")] = allowed
		} else {
			result.exact[name] = allowed
		}
	}
	result.prefix = krsortPrefixes(prefixes)
	return result
}

// krsortPrefixes is krsort() of the prefix list (string keys, compared as PHP compares
// them: numerically when both are numeric).
func krsortPrefixes(m map[string]any) []prefixValue {
	out := make([]prefixValue, 0, len(m))
	for k, v := range m {
		out = append(out, prefixValue{prefix: k, value: v})
	}
	sort.SliceStable(out, func(i, j int) bool { return phparray.Compare(out[i].prefix, out[j].prefix) > 0 })
	return out
}

// FilterAttributes is filterAttributes(): attributes and attribute values that are not
// allowed are removed, and rel="nofollow" is added to links when configured.
func (f *FilterHTML) FilterAttributes(text string) string {
	restrictions := f.HTMLRestrictions()
	allowedTags, _ := restrictions.Value("allowed").(*phparray.Array)
	global := map[string]any{}
	var globalOrder []string
	if g, ok := allowedTags.Value("*").(*phparray.Array); ok {
		for k, v := range g.All() {
			if phparray.ToBool(v) {
				name := phparray.ScalarString(k)
				global[name] = v
				globalOrder = append(globalOrder, name)
			}
		}
	}
	doc := utility.Load(text)
	for _, k := range allowedTags.Keys() {
		tag := phparray.ScalarString(k)
		if tag == "*" {
			continue
		}
		tagAttributes, _ := allowedTags.Value(k).(*phparray.Array)
		// $global_allowed_attributes + $tag_attributes.
		allowed := &allowedAttributes{exact: map[string]any{}}
		prefixes := map[string]any{}
		add := func(name string, values any) {
			if strings.HasSuffix(name, "*") && !strings.HasPrefix(name, "*") {
				prefixes[strings.ReplaceAll(name, "*", "")] = prepareAttributeValues(values)
			} else {
				allowed.exact[name] = prepareAttributeValues(values)
			}
		}
		seen := map[string]bool{}
		for _, name := range globalOrder {
			seen[name] = true
			add(name, global[name])
		}
		if tagAttributes != nil {
			for ak, av := range tagAttributes.All() {
				name := phparray.ScalarString(ak)
				if !seen[name] {
					add(name, av)
				}
			}
		}
		allowed.prefix = krsortPrefixes(prefixes)
		walkElements(doc, func(n *html.Node) {
			if n.Data == tag && len(n.Attr) > 0 {
				filterElementAttributes(n, allowed)
			}
		})
	}
	if phparray.ToBool(f.Setting("filter_html_nofollow")) {
		walkElements(doc, func(n *html.Node) {
			if n.Data == "a" {
				setAttribute(n, "rel", "nofollow")
			}
		})
	}
	return strings.TrimSpace(utility.Serialize(doc))
}

// filterElementAttributes is filterElementAttributes().
func filterElementAttributes(n *html.Node, allowed *allowedAttributes) {
	type change struct {
		name   string
		values []string
	}
	var changes []change
	for _, a := range n.Attr {
		value := findAllowedValue(allowed, a.Key)
		if isEmptyAllowed(value) {
			changes = append(changes, change{name: a.Key})
			continue
		}
		if b, ok := value.(bool); ok && b {
			continue
		}
		values, ok := value.(*allowedAttributes)
		if !ok {
			continue
		}
		kept := []string{}
		for _, v := range strings.Fields(a.Val) {
			if phparray.ToBool(findAllowedValueAny(values, v)) {
				kept = append(kept, v)
			}
		}
		changes = append(changes, change{name: a.Key, values: kept})
	}
	for _, c := range changes {
		if len(c.values) > 0 {
			setAttribute(n, c.name, strings.Join(c.values, " "))
		} else {
			removeAttribute(n, c.name)
		}
	}
}

func findAllowedValueAny(allowed *allowedAttributes, name string) any {
	v := findAllowedValue(allowed, name)
	if v == nil {
		return false
	}
	return v
}

// walkElements calls fn on every element of the document, in document order.
func walkElements(n *html.Node, fn func(*html.Node)) {
	if n.Type == html.ElementNode {
		fn(n)
	}
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		walkElements(c, fn)
		c = next
	}
}

// getAttribute is DOMElement::getAttribute().
func getAttribute(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == name {
			return a.Val
		}
	}
	return ""
}

// hasAttribute is DOMElement::hasAttribute().
func hasAttribute(n *html.Node, name string) bool {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == name {
			return true
		}
	}
	return false
}

// setAttribute is DOMElement::setAttribute(): an existing attribute keeps its place.
func setAttribute(n *html.Node, name, value string) {
	for i, a := range n.Attr {
		if a.Namespace == "" && a.Key == name {
			n.Attr[i].Val = value
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: name, Val: value})
}

// removeAttribute is DOMElement::removeAttribute().
func removeAttribute(n *html.Node, name string) {
	for i, a := range n.Attr {
		if a.Namespace == "" && a.Key == name {
			n.Attr = append(n.Attr[:i], n.Attr[i+1:]...)
			return
		}
	}
}

// starProtector protects trailing * characters in attribute names and values.
const starProtector = "__zqh6vxfbk3cg__"

// HTMLRestrictions is getHTMLRestrictions(): the allowed tags and attributes parsed from
// allowed_html, with the global '*' restrictions.
func (f *FilterHTML) HTMLRestrictions() *phparray.Array {
	if f.restrictions != nil {
		return f.restrictions.Copy()
	}
	allowed := phparray.New()
	source := strings.ReplaceAll(phparray.ScalarString(f.Setting("allowed_html")), "*", starProtector)
	for _, tag := range parseAllowedHTML(source) {
		name := tag.name
		if current, ok := allowed.Value(name).(bool); ok && current {
			continue
		}
		if len(tag.attrs) > 0 {
			if v, exists := allowed.Get(name); !exists || v == false {
				allowed.Set(name, phparray.New())
			}
			attrs, _ := allowed.Value(name).(*phparray.Array)
			for _, a := range tag.attrs {
				if cur, ok := attrs.Value(a.name).(bool); ok && cur {
					continue
				}
				attrName := strings.ReplaceAll(a.name, starProtector, "*")
				var values []string
				for _, v := range strings.Fields(strings.ReplaceAll(a.value, starProtector, "*")) {
					if v != "*" {
						values = append(values, v)
					}
				}
				if len(values) == 0 {
					attrs.Set(attrName, true)
					continue
				}
				list, _ := attrs.Value(attrName).(*phparray.Array)
				if list == nil {
					list = phparray.New()
				}
				for _, v := range values {
					list.Set(v, true)
				}
				attrs.Set(attrName, list)
			}
		}
		if v := allowed.Value(name); !phparray.ToBool(v) {
			allowed.Set(name, false)
		}
	}
	allowed.Set("*", phparray.Of(
		"style", false,
		"on*", false,
		"lang", true,
		"dir", phparray.Of("ltr", true, "rtl", true),
	))
	f.restrictions = phparray.Of("allowed", allowed)
	return f.restrictions.Copy()
}

type allowedTag struct {
	name  string
	attrs []allowedAttr
}

type allowedAttr struct{ name, value string }

// parseAllowedHTML lists the start tags of allowed_html in document order, as
// getHTMLRestrictions() reads them from the masterminds/html5 parse of '<body>'.$html with a
// tokenizer that never enters text mode: tag and attribute names in lower case, the first
// of duplicate attributes, attributes without a value as "".
func parseAllowedHTML(s string) []allowedTag {
	var out []allowedTag
	i := 0
	isSpace := func(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r' }
	isAlpha := func(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
	for i < len(s) {
		if s[i] != '<' {
			i++
			continue
		}
		// Comments and other markup declarations.
		if strings.HasPrefix(s[i:], "<!--") {
			if end := strings.Index(s[i+4:], "-->"); end >= 0 {
				i += 4 + end + 3
			} else {
				i = len(s)
			}
			continue
		}
		if i+1 < len(s) && (s[i+1] == '!' || s[i+1] == '?') {
			if end := strings.IndexByte(s[i:], '>'); end >= 0 {
				i += end + 1
			} else {
				i = len(s)
			}
			continue
		}
		closing := false
		j := i + 1
		if j < len(s) && s[j] == '/' {
			closing = true
			j++
		}
		if j >= len(s) || !isAlpha(s[j]) {
			i++
			continue
		}
		k := j
		for k < len(s) && !isSpace(s[k]) && s[k] != '/' && s[k] != '>' {
			k++
		}
		tag := allowedTag{name: strings.ToLower(s[j:k])}
		seen := map[string]bool{}
		// Attributes.
		for k < len(s) && s[k] != '>' {
			if isSpace(s[k]) || s[k] == '/' {
				k++
				continue
			}
			n := k
			for n < len(s) && !isSpace(s[n]) && s[n] != '/' && s[n] != '>' && s[n] != '=' {
				n++
			}
			if n == k {
				n++ // a stray '=' starts an attribute name
				for n < len(s) && !isSpace(s[n]) && s[n] != '/' && s[n] != '>' && s[n] != '=' {
					n++
				}
			}
			name := strings.ToLower(s[k:n])
			k = n
			for k < len(s) && isSpace(s[k]) {
				k++
			}
			value := ""
			if k < len(s) && s[k] == '=' {
				k++
				for k < len(s) && isSpace(s[k]) {
					k++
				}
				if k < len(s) && (s[k] == '"' || s[k] == '\'') {
					q := s[k]
					end := strings.IndexByte(s[k+1:], q)
					if end < 0 {
						value = s[k+1:]
						k = len(s)
					} else {
						value = s[k+1 : k+1+end]
						k += end + 2
					}
				} else {
					v := k
					for k < len(s) && !isSpace(s[k]) && s[k] != '>' {
						k++
					}
					value = s[v:k]
				}
			}
			if !seen[name] {
				seen[name] = true
				tag.attrs = append(tag.attrs, allowedAttr{name: name, value: utility.DecodeEntities(value)})
			}
		}
		if k < len(s) {
			k++
		}
		i = k
		if !closing && tag.name != "body" && tag.name != "html" && tag.name != "head" {
			out = append(out, tag)
		}
	}
	return out
}

// Tips is tips(): the allowed tags.
func (f *FilterHTML) Tips() any {
	allowedHTML := phparray.ScalarString(f.Setting("allowed_html"))
	if allowedHTML == "" {
		return nil
	}
	return f.T("Allowed HTML tags: @tags", map[string]any{"@tags": allowedHTML})
}
