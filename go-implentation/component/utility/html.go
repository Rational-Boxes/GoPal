package utility

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// Html is Drupal\Component\Utility\Html (Escape and DecodeEntities are in php_html.go). The PHP class keeps static state (seen IDs, the Ajax
// flag); in Gopal that state is per request, in HTMLIDs, so concurrent requests never share it.
//
// Normalize, Load, Serialize and TransformRootRelativeURLsToAbsolute are still skeletons: they
// need an HTML5 serializer that matches masterminds/html5's output.

// ErrAssertion corresponds to PHP's \AssertionError: a caller broke a documented precondition.
var ErrAssertion = errors.New("assertion failed")

// GetClass is Html::getClass(): prepares a string for use as a valid class name.
// PHP also accepts a MarkupInterface object; Go callers pass its String().
// PHP memoises the result in a static array; it is a pure function, so Go does not.
func GetClass(class string) string { return CleanCSSIdentifier(strings.ToLower(class)) }

// defaultCSSFilter is cleanCssIdentifier()'s default $filter.
var defaultCSSFilter = [][2]string{{" ", "-"}, {"_", "-"}, {"/", "-"}, {"[", "-"}, {"]", ""}}

var (
	cssInvalid     = regexp.MustCompile(`[^\x{002D}\x{0030}-\x{0039}\x{0041}-\x{005A}\x{005F}\x{0061}-\x{007A}\x{00A1}-\x{FFFF}]`)
	cssLeadDigit   = regexp.MustCompile(`^[0-9]`)
	cssLeadDashes  = regexp.MustCompile(`^(-[0-9])|^(--)`)
	idInvalid      = regexp.MustCompile(`[^A-Za-z0-9\-_]`)
	idRepeatedDash = regexp.MustCompile(`\-+`)
)

// CleanCSSIdentifier is Html::cleanCssIdentifier() with Drupal's default filter
// (' '→'-', '_'→'-', '/'→'-', '['→'-', ']'→”).
func CleanCSSIdentifier(identifier string) string {
	return CleanCSSIdentifierFilter(identifier, defaultCSSFilter)
}

// CleanCSSIdentifierFilter is Html::cleanCssIdentifier() with an explicit filter: ordered
// search/replace pairs, as PHP's array. An empty filter means no replacements.
func CleanCSSIdentifierFilter(identifier string, filter [][2]string) string {
	// Double underscores are kept (BEM) unless the filter replaces "__" itself.
	keepDouble := true
	for _, f := range filter {
		if f[0] == "__" {
			keepDouble = false
		}
	}
	replaced := false
	if keepDouble && strings.Contains(identifier, "__") {
		identifier = strings.ReplaceAll(identifier, "__", "##")
		replaced = true
	}
	// str_replace() with arrays applies each pair in turn to the result of the previous one.
	for _, f := range filter {
		if f[0] != "" {
			identifier = strings.ReplaceAll(identifier, f[0], f[1])
		}
	}
	if replaced {
		identifier = strings.ReplaceAll(identifier, "##", "__")
	}
	// preg_replace() with the u modifier returns NULL for invalid UTF-8, which (string) makes "".
	if !utf8.ValidString(identifier) {
		return ""
	}
	identifier = cssInvalid.ReplaceAllString(identifier, "")
	identifier = cssLeadDigit.ReplaceAllString(identifier, "_")
	return cssLeadDashes.ReplaceAllString(identifier, "__")
}

// GetID is Html::getId(): prepares a string for use as a valid HTML ID (not made unique).
func GetID(id string) string {
	id = strings.NewReplacer(" ", "-", "_", "-", "[", "-", "]", "").Replace(strings.ToLower(id))
	id = idInvalid.ReplaceAllString(id, "")
	return idRepeatedDash.ReplaceAllString(id, "-")
}

// HTMLIDs is the per-request state behind Html::getUniqueId(), setIsAjax() and resetSeenIds().
type HTMLIDs struct {
	seen map[string]int
	ajax bool
}

// NewHTMLIDs returns empty per-request ID state.
func NewHTMLIDs() *HTMLIDs { return &HTMLIDs{} }

// SetAjax is Html::setIsAjax(): on Ajax requests unique IDs get a random suffix.
func (h *HTMLIDs) SetAjax(ajax bool) { h.ajax = ajax }

// UniqueID is Html::getUniqueId().
func (h *HTMLIDs) UniqueID(id string) string {
	if h.ajax {
		return GetID(id) + "--" + RandomBytesBase64(8)
	}
	if h.seen == nil {
		h.seen = map[string]int{}
	}
	id = GetID(id)
	if n, ok := h.seen[id]; ok {
		n++
		h.seen[id] = n
		return id + "--" + strconv.Itoa(n)
	}
	h.seen[id] = 1
	return id
}

// Reset is Html::resetSeenIds().
func (h *HTMLIDs) Reset() { h.seen = nil }

// Normalize is Html::normalize(): parses and re-serializes an HTML fragment.
func Normalize(htmlText string) string { return Serialize(Load(htmlText)) }

// Load is Html::load(): parses an HTML fragment into a document whose body holds it.
// Drupal parses with masterminds/html5; Gopal uses golang.org/x/net/html, which follows the
// HTML5 parsing algorithm more closely, so badly formed markup can be repaired differently.
func Load(htmlText string) *html.Node {
	doc, err := html.Parse(strings.NewReader("<body>" + htmlText))
	if err != nil {
		// The parser only fails on reader errors, which a strings.Reader never returns.
		return &html.Node{Type: html.DocumentNode}
	}
	restoreFormattingAttrOrder(doc, "<body>"+htmlText)
	return doc
}

// formattingElements are the HTML formatting elements, whose attributes x/net/html sorts.
var formattingElements = setOf("a b big code em font i nobr s small strike strong tt u")

// restoreFormattingAttrOrder puts the attributes of formatting elements back in source order.
//
// adapt: x/net/html sorts the attributes of formatting elements in place (parser.go
// addFormattingElement(), for its Noah's Ark search), so <a x="1" class="c"> would serialize
// as <a class="c" x="1">; masterminds/html5 and the DOM keep source order, and Drupal's
// output (Html::normalize(), Xss tests) depends on it. The source is tokenized again and each
// formatting element takes the order of a start tag with the same name and the same
// attributes. Where several such tags list them in different orders, elements take them in
// document order (the last one repeating), which can misassign an order when the parser
// moved or cloned elements. Only the order changes, never the attributes themselves.
func restoreFormattingAttrOrder(doc *html.Node, source string) {
	orders := map[string][][]html.Attribute{}
	z := html.NewTokenizer(strings.NewReader(source))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			continue
		}
		tok := z.Token()
		if !formattingElements[tok.Data] || len(tok.Attr) < 2 {
			continue
		}
		key := attrSignature(tok.Data, tok.Attr)
		orders[key] = append(orders[key], tok.Attr)
	}
	if len(orders) == 0 {
		return
	}
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Namespace == "" && formattingElements[n.Data] && len(n.Attr) >= 2 {
			key := attrSignature(n.Data, n.Attr)
			if queue := orders[key]; len(queue) > 0 {
				n.Attr = slices.Clone(queue[0])
				if len(queue) > 1 {
					orders[key] = queue[1:]
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
}

// attrSignature identifies a tag name with a multiset of attributes.
func attrSignature(tag string, attrs []html.Attribute) string {
	sorted := slices.Clone(attrs)
	slices.SortFunc(sorted, func(a, b html.Attribute) int {
		return cmp.Or(strings.Compare(a.Namespace, b.Namespace), strings.Compare(a.Key, b.Key), strings.Compare(a.Val, b.Val))
	})
	var b strings.Builder
	b.WriteString(tag)
	for _, a := range sorted {
		b.WriteString("\x00" + a.Namespace + "\x00" + a.Key + "\x00" + a.Val)
	}
	return b.String()
}

// Serialize is Html::serialize(): the body's children, written with masterminds/html5's
// OutputRules as Drupal's HtmlSerializerRules changes them. Html::escapeCdataElement() is not
// needed: x/net/html never produces CDATA sections.
func Serialize(doc *html.Node) string {
	body := findElement(doc, "body")
	if body == nil {
		return ""
	}
	w := &htmlSerializer{mode: modeHTML}
	for c := body.FirstChild; c != nil; c = c.NextSibling {
		w.node(c)
	}
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(w.b.String())
}

func findElement(n *html.Node, tag string) *html.Node {
	if n == nil {
		return nil
	}
	if n.Type == html.ElementNode && n.Data == tag {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findElement(c, tag); found != nil {
			return found
		}
	}
	return nil
}

// The output modes of OutputRules.
const (
	modeHTML = iota
	modeSVG
	modeMathML
)

// serializerVoid and serializerRaw are masterminds/html5's VOID_TAG and TEXT_RAW elements.
var (
	serializerVoid = setOf("area base br col command embed hr img input keygen link meta param source track wbr basefont bgsound frame isindex")
	serializerRaw  = setOf("iframe script style noframes noembed")
)

func setOf(words string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(words) {
		m[w] = true
	}
	return m
}

type htmlSerializer struct {
	b    strings.Builder
	mode int
}

func (w *htmlSerializer) node(n *html.Node) {
	switch n.Type {
	case html.ElementNode:
		w.element(n)
	case html.TextNode:
		if p := n.Parent; p != nil && p.Type == html.ElementNode && serializerRaw[p.Data] {
			w.b.WriteString(n.Data)
		} else {
			w.b.WriteString(serializerEscape(n.Data, false))
		}
	case html.CommentNode:
		w.b.WriteString("<!--" + n.Data + "-->")
	}
}

// element is OutputRules::element().
func (w *htmlSerializer) element(n *html.Node) {
	name := n.Data
	switch name {
	case "svg":
		w.mode = modeSVG
	case "math":
		w.mode = modeMathML
	}
	hasChildren := n.FirstChild != nil
	// openTag()
	w.b.WriteString("<" + name)
	for _, a := range n.Attr {
		attrName := a.Key
		if a.Namespace != "" {
			attrName = a.Namespace + ":" + a.Key
		}
		w.b.WriteString(" " + attrName)
		val := serializerEscape(a.Val, true)
		// OutputRules::$nonBooleanAttributes keep ="" on empty attributes of elements in the
		// XHTML namespace; Html::load() parses with disable_html_ns, so none matches.
		if val != "" {
			w.b.WriteString(`="` + val + `"`)
		}
	}
	if w.mode == modeHTML || hasChildren {
		w.b.WriteString(">")
	} else {
		w.b.WriteString(" />")
	}
	handledAsVoid := w.mode != modeHTML && !hasChildren
	if serializerRaw[name] {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			switch c.Type {
			case html.TextNode, html.CommentNode:
				// DOMCharacterData: comments are written as their bare data too.
				w.b.WriteString(c.Data)
			case html.ElementNode:
				w.element(c)
			}
		}
	} else {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			w.node(c)
		}
		if name == "svg" || name == "math" {
			w.mode = modeHTML
		}
	}
	if !handledAsVoid && !serializerVoid[name] {
		// closeTag()
		if w.mode == modeHTML || hasChildren {
			w.b.WriteString("</" + name + ">")
		}
	}
}

// serializerEscape is HtmlSerializerRules::escape(): OutputRules::escape(), and < and > in
// attribute values too.
func serializerEscape(text string, attribute bool) string {
	if attribute {
		return strings.NewReplacer(`"`, "&quot;", "&", "&amp;", "\u00a0", "&nbsp;", "<", "&lt;", ">", "&gt;").Replace(text)
	}
	return strings.NewReplacer("<", "&lt;", ">", "&gt;", "&", "&amp;", "\u00a0", "&nbsp;").Replace(text)
}

// TransformRootRelativeURLsToAbsolute is Html::transformRootRelativeUrlsToAbsolute().
// schemeAndHost must be a scheme and host only (for example "https://example.com");
// anything else returns ErrAssertion, where PHP raises \AssertionError.
func TransformRootRelativeURLsToAbsolute(htmlText, schemeAndHost string) (string, error) {
	u, ok := ParseURLPHP(schemeAndHost)
	if !ok || u.HasUser || u.HasPass || u.HasPath || u.HasQuery || u.HasFragment {
		return "", fmt.Errorf("%w: $scheme_and_host contains scheme, host and port at most.", ErrAssertion)
	}
	if !u.HasScheme {
		return "", fmt.Errorf("%w: $scheme_and_host is absolute and hence has a scheme.", ErrAssertion)
	}
	if !u.HasHost {
		return "", fmt.Errorf("%w: $base_url is absolute and hence has a host.", ErrAssertion)
	}
	doc := Load(htmlText)
	var elements []*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			elements = append(elements, n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	attr := func(n *html.Node, name string) *html.Attribute {
		for i := range n.Attr {
			if n.Attr[i].Namespace == "" && n.Attr[i].Key == name {
				return &n.Attr[i]
			}
		}
		return nil
	}
	// //*[starts-with(@attr, '/') and not(starts-with(@attr, '//'))], attribute by attribute.
	for _, name := range uriAttributes {
		for _, n := range elements {
			if a := attr(n, name); a != nil && strings.HasPrefix(a.Val, "/") && !strings.HasPrefix(a.Val, "//") {
				a.Val = schemeAndHost + a.Val
			}
		}
	}
	for _, n := range elements {
		a := attr(n, "srcset")
		if a == nil {
			continue
		}
		var candidates []string
		for _, c := range strings.Split(a.Val, ",") {
			// array_filter(array_map('trim', …)) drops "" and "0".
			if c = strings.Trim(c, " \t\n\r\x00\x0B"); c != "" && c != "0" {
				candidates = append(candidates, c)
			}
		}
		for i, c := range candidates {
			if c[0] == '/' && (len(c) < 2 || c[1] != '/') {
				candidates[i] = schemeAndHost + c
			}
		}
		a.Val = strings.Join(candidates, ", ")
	}
	return Serialize(doc), nil
}

// uriAttributes is Html::$uriAttributes.
var uriAttributes = []string{"href", "poster", "src", "cite", "data", "action", "formaction", "srcset", "about"}
