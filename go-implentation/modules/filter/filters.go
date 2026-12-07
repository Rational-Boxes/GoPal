package filter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	_ "image/gif"  // getimagesize() formats
	_ "image/jpeg" // getimagesize() formats
	_ "image/png"  // getimagesize() formats
	"net/url"
	"os"
	"regexp"
	"strings"

	"golang.org/x/net/html"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

func init() {
	RegisterFilter(Namespace, phparray.Of("id", "filter_html", "class", ClassFilterHTML,
		"title", "Limit allowed HTML tags and correct faulty HTML", "type", int64(TypeHTMLRestrictor), "weight", int64(-10),
		"settings", phparray.Of(
			"allowed_html", "<a href hreflang> <em> <strong> <cite> <blockquote cite> <code> <ul type> <ol start type='1 A I'> <li> <dl> <dt> <dd> <h2 id='jump-*'> <h3 id> <h4 id> <h5 id> <h6 id>",
			"filter_html_help", true,
			"filter_html_nofollow", false,
		)), NewFilterHTML)
	RegisterFilter(Namespace, phparray.Of("id", "filter_autop", "class", ClassFilterAutoP,
		"title", "Convert line breaks into HTML (i.e. <code>&lt;br&gt;</code> and <code>&lt;p&gt;</code>)", "type", int64(TypeMarkupLanguage)),
		func(_ *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error) {
			f := &FilterAutoP{}
			f.InitFilter(f, configuration, pluginID, definition)
			return f, nil
		})
	RegisterFilter(Namespace, phparray.Of("id", "filter_url", "class", ClassFilterURL,
		"title", "Convert URLs into links", "type", int64(TypeMarkupLanguage),
		"settings", phparray.Of("filter_url_length", int64(72))),
		func(_ *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error) {
			f := &FilterURL{Protocols: FilterProtocols}
			f.InitFilter(f, configuration, pluginID, definition)
			return f, nil
		})
	RegisterFilter(Namespace, phparray.Of("id", "filter_htmlcorrector", "class", ClassFilterHTMLCorrector,
		"title", "Correct faulty and chopped off HTML", "type", int64(TypeTransformIrreversible), "weight", int64(10)),
		func(_ *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error) {
			f := &FilterHTMLCorrector{}
			f.InitFilter(f, configuration, pluginID, definition)
			return f, nil
		})
	RegisterFilter(Namespace, phparray.Of("id", "filter_html_escape", "class", ClassFilterHTMLEscape,
		"title", "Display any HTML as plain text", "type", int64(TypeHTMLRestrictor), "weight", int64(-10)),
		func(_ *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error) {
			f := &FilterHTMLEscape{}
			f.InitFilter(f, configuration, pluginID, definition)
			return f, nil
		})
	RegisterFilter(Namespace, phparray.Of("id", "filter_html_image_secure", "class", ClassFilterHTMLImageSecure,
		"title", "Restrict images to this site",
		"description", "Disallows usage of &lt;img&gt; tag sources that are not hosted on this site by replacing them with a placeholder image.",
		"type", int64(TypeTransformIrreversible), "weight", int64(9)),
		func(c *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error) {
			f := &FilterHTMLImageSecure{c: c}
			f.InitFilter(f, configuration, pluginID, definition)
			return f, nil
		})
	RegisterFilter(Namespace, phparray.Of("id", "filter_align", "class", ClassFilterAlign,
		"title", "Align images",
		"description", "Uses a <code>data-align</code> attribute on <code>&lt;img&gt;</code> tags to align images.",
		"type", int64(TypeTransformReversible)),
		func(_ *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error) {
			f := &FilterAlign{}
			f.InitFilter(f, configuration, pluginID, definition)
			return f, nil
		})
	RegisterFilter(Namespace, phparray.Of("id", "filter_null", "class", ClassFilterNull,
		"title", "Provides a fallback for missing filters. Do not use.", "type", int64(TypeHTMLRestrictor), "weight", int64(-10)),
		func(c *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error) {
			f := &FilterNull{}
			// Once per filter, log that a filter plugin was missing.
			if c != nil && c.Logger != nil {
				c.Logger(context.Background(), "Missing filter plugin: %filter.", map[string]any{"%filter": pluginID})
			}
			f.InitFilter(f, configuration, pluginID, definition)
			return f, nil
		})
	RegisterFilter(Namespace, phparray.Of("id", "filter_image_lazy_load", "class", ClassFilterImageLazyLoad,
		"title", "Lazy load images",
		"description", "Instruct browsers to lazy load images if dimensions are specified. Use in conjunction with and place after the 'Track images uploaded via a Text Editor' filter that adds image dimensions required for lazy loading. Results can be overridden by <code>&lt;img loading=&quot;eager&quot;&gt;</code>.",
		"type", int64(TypeTransformReversible), "weight", int64(15)),
		NewFilterImageLazyLoad)
}

// FilterAutoP is FilterAutoP (filter_autop): line breaks become <br /> and <p>.
type FilterAutoP struct{ FilterBase }

const autopBlock = `(?:table|thead|tfoot|caption|col|colgroup|tbody|tr|td|th|div|dl|dd|dt|ul|ol|li|pre|select|option|form|map|area|blockquote|address|math|input|p|h[1-6]|fieldset|legend|hr|article|aside|details|figcaption|figure|footer|header|hgroup|menu|nav|section|summary)`

// pcreSpace is PCRE's \s without the u modifier.
const pcreSpace = `[\t\n\v\f\r ]`

var (
	autopSplit        = regexp.MustCompile(`(?i)(<!--.*?-->|</?(?:pre|script|style|object|iframe|drupal-media|svg|!--)[^>]*>)`)
	autopTagSplit     = regexp.MustCompile(`[ >]`)
	autopBrBr         = regexp.MustCompile(`<br />` + pcreSpace + `*<br />`)
	autopOpenBlock    = regexp.MustCompile(`(<` + autopBlock + `[^>]*>)`)
	autopCloseBlock   = regexp.MustCompile(`(</` + autopBlock + `>)`)
	autopNewlines     = regexp.MustCompile(`\n\n+`)
	autopTrim         = regexp.MustCompile(`^\n|\n` + pcreSpace + `*\n$`)
	autopParagraphs   = regexp.MustCompile(`\n` + pcreSpace + `*\n\n?(.)`)
	autopListItem     = regexp.MustCompile(`<p>(<li.+?)</p>`)
	autopBlockquote   = regexp.MustCompile(`(?i)<p><blockquote([^>]*)>`)
	autopEmptyP       = regexp.MustCompile(`<p>` + pcreSpace + `*</p>\n?`)
	autopPBlock       = regexp.MustCompile(`<p>` + pcreSpace + `*(</?` + autopBlock + `[^>]*>)`)
	autopBlockP       = regexp.MustCompile(`(</?` + autopBlock + `[^>]*>)` + pcreSpace + `*</p>`)
	autopBlockBr      = regexp.MustCompile(`(</?` + autopBlock + `[^>]*>)` + pcreSpace + `*<br />`)
	autopBrBeforeTags = regexp.MustCompile(`<br />(` + pcreSpace + `*</?(?:p|li|div|dl|dd|dt|th|pre|td|ul|ol)>)`)
)

// pregSplitDelim is preg_split($pattern, $text, -1, PREG_SPLIT_DELIM_CAPTURE) for a pattern
// whose first group is the whole delimiter.
func pregSplitDelim(re *regexp.Regexp, text string) []string {
	var out []string
	last := 0
	for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
		out = append(out, text[last:m[0]])
		if len(m) >= 4 && m[2] >= 0 {
			out = append(out, text[m[2]:m[3]])
		}
		last = m[1]
	}
	return append(out, text[last:])
}

// Process is process().
func (f *FilterAutoP) Process(_ context.Context, text, _ string) (*FilterProcessResult, error) {
	return NewFilterProcessResult(Autop(text)), nil
}

// Autop is FilterAutoP::process() on text.
func Autop(text string) string {
	chunks := pregSplitDelim(autopSplit, text)
	ignore := false
	ignoreTag := ""
	var output strings.Builder
	for i, chunk := range chunks {
		if i%2 == 1 {
			if strings.HasPrefix(chunk, "<!--") {
				// Nothing to do, this is a comment.
				output.WriteString(chunk)
				continue
			}
			// Opening or closing tag?
			open := chunk[1] != '/'
			start := 1
			if !open {
				start = 2
			}
			tag := autopTagSplit.Split(chunk[start:], 2)[0]
			if !ignore {
				if open {
					ignore = true
					ignoreTag = tag
				}
			} else if !open && ignoreTag == tag {
				// Only allow a matching tag to close it.
				ignore = false
				ignoreTag = ""
			}
		} else if !ignore {
			// Skip if the next chunk starts with Twig theme debug.
			if i+1 < len(chunks) && chunks[i+1] == "<!-- THEME DEBUG -->" {
				output.WriteString(strings.TrimRight(chunk, "\n"))
				continue
			}
			// Skip if the preceding chunk was the end of a Twig theme debug.
			if i > 0 && (strings.HasPrefix(chunks[i-1], "<!-- BEGIN OUTPUT from ") || strings.HasPrefix(chunks[i-1], "<!-- 💡 BEGIN CUSTOM TEMPLATE OUTPUT from ")) {
				output.WriteString(strings.TrimLeft(chunk, "\n"))
				continue
			}
			chunk = autopChunk(chunk)
		}
		output.WriteString(chunk)
	}
	return output.String()
}

func autopChunk(chunk string) string {
	// Just to make things a little easier, pad the end.
	chunk = strings.TrimRight(chunk, "\n") + "\n\n"
	chunk = autopBrBr.ReplaceAllString(chunk, "\n\n")
	// Space things out a little.
	chunk = autopOpenBlock.ReplaceAllString(chunk, "\n$1")
	chunk = autopCloseBlock.ReplaceAllString(chunk, "$1\n\n")
	// Take care of duplicates.
	chunk = autopNewlines.ReplaceAllString(chunk, "\n\n")
	chunk = autopTrim.ReplaceAllString(chunk, "")
	// Make paragraphs, including one at the end.
	chunk = "<p>" + autopParagraphs.ReplaceAllString(chunk, "</p>\n<p>$1") + "</p>\n"
	// Problem with nested lists.
	chunk = autopListItem.ReplaceAllString(chunk, "$1")
	chunk = autopBlockquote.ReplaceAllString(chunk, "<blockquote$1><p>")
	chunk = strings.ReplaceAll(chunk, "</blockquote></p>", "</p></blockquote>")
	// Under certain strange conditions it could create a P of entirely whitespace.
	chunk = autopEmptyP.ReplaceAllString(chunk, "")
	chunk = autopPBlock.ReplaceAllString(chunk, "$1")
	chunk = autopBlockP.ReplaceAllString(chunk, "$1")
	// Make line breaks.
	chunk = autopLineBreaks(chunk)
	chunk = autopBlockBr.ReplaceAllString(chunk, "$1")
	chunk = autopBrBeforeTags.ReplaceAllString(chunk, "$1")
	return autopAmpersands(chunk)
}

func isPCRESpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

// autopLineBreaks is preg_replace('|(?<!<br />)\s*\n|', "<br />\n", $chunk).
func autopLineBreaks(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if !(i >= 6 && s[i-6:i] == "<br />") {
			j := i
			for j < len(s) && isPCRESpace(s[j]) {
				j++
			}
			if q := strings.LastIndexByte(s[i:j], '\n'); q >= 0 {
				b.WriteString("<br />\n")
				i += q + 1
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func isASCIIAlnum(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// autopAmpersands is preg_replace('/&([^#])(?![A-Za-z0-9]{1,8};)/', '&amp;$1', $chunk).
func autopAmpersands(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '&' && i+1 < len(s) && s[i+1] != '#' {
			r := 0
			for i+2+r < len(s) && isASCIIAlnum(s[i+2+r]) {
				r++
			}
			entity := r >= 1 && r <= 8 && i+2+r < len(s) && s[i+2+r] == ';'
			if !entity {
				b.WriteString("&amp;")
				b.WriteByte(s[i+1])
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// Tips is tips().
func (f *FilterAutoP) Tips() any { return f.T("Lines and paragraphs break automatically.", nil) }

// FilterURL is FilterUrl (filter_url): URLs and email addresses become links.
type FilterURL struct {
	FilterBase
	// Protocols is the filter_protocols parameter.
	Protocols    []string
	htmlComments map[string]string
}

var (
	urlCommentsPCRE     = mustCompilePCRE(`(?s)<!--(.*?)-->`, false)
	urlCommentsBackPCRE = mustCompilePCRE(`<!--(.*?)-->`, false)
	urlTagSplitPCRE     = mustCompilePCRE(`(?s)(<.+?>)`, true)
	urlIgnoreTagOpen    = regexp.MustCompile(`(?i)<(a|script|style|code|pre)(?:` + pcreSpace + `|>)`)
)

// urlPatterns are process()'s three tasks for a protocol list: full links, email addresses
// and www domains.
func urlPatterns(protocolList []string) [3]*pcreRegexp {
	protocols := strings.Join(protocolList, ":(?://)?|") + ":(?://)?"
	validURLPathCharacters := `[\p{L}\p{M}\p{N}!\*\';:=\+,\.\$\/%#\[\]\-_~@&]`
	validURLBalancedParens := `\(` + validURLPathCharacters + `+\)`
	validURLEndingCharacters := `[\p{L}\p{M}\p{N}:_+~#=/]|(?:` + validURLBalancedParens + `)`
	validURLQueryChars := `[a-zA-Z0-9!?\*\'@\(\);:&=\+\$\/%#\[\]\-_\.,~|]`
	validURLQueryEndingChars := `[a-zA-Z0-9_&=#\/]`
	validURLPath := `(?:(?:` + validURLPathCharacters + `*(?:` + validURLBalancedParens + validURLPathCharacters + `*)*` + validURLEndingCharacters + `)|(?:@` + validURLPathCharacters + `+\/))`
	domain := `(?:[\p{L}\p{M}\p{N}._+-]+\.)?[\p{L}\p{M}]{2,64}\b`
	emailDomain := `(?:[\p{L}\p{M}\p{N}._+-]+\.)+[\p{L}\p{M}]{2,64}\b`
	ip := `(?:[0-9]{1,3}\.){3}[0-9]{1,3}`
	auth := `[\p{L}\p{M}\p{N}:%_+*~#?&=.,/;-]+@`
	trail := `(` + validURLPath + `*)?(\?` + validURLQueryChars + `*` + validURLQueryEndingChars + `)?`
	full := `((?:` + protocols + `)(?:(?:` + auth + `)?(?:` + domain + `|` + ip + `)/?(?:` + trail + `)?))`
	email := `([\p{L}\p{M}\p{N}._+-]{1,254}@(?:` + emailDomain + `))`
	partial := `(www\.(?:` + domain + `)/?(?:` + trail + `)?)`
	return [3]*pcreRegexp{mustCompilePCRE(full, false), mustCompilePCRE(email, false), mustCompilePCRE(partial, false)}
}

// Process is process(). A preg_* call that fails (PREG_BACKTRACK_LIMIT_ERROR) returns NULL
// in PHP; the same steps are taken here when the matcher hits the backtrack limit.
func (f *FilterURL) Process(_ context.Context, text, _ string) (*FilterProcessResult, error) {
	savedText := text
	patterns := urlPatterns(f.Protocols)
	callbacks := [3]func([]string) string{f.parseFullLinks, f.parseEmailLinks, f.parsePartialLinks}
	textNull := false
	for t, pattern := range patterns {
		f.htmlComments = map[string]string{}
		// HTML comments need to be handled separately, as they may contain HTML markup,
		// especially a '>'. Therefore, remove all comment contents and add them back later.
		if !textNull {
			escaped, err := urlCommentsPCRE.replaceAllFunc(text, func(m []string) string { return f.escapeComments(m[1]) })
			if err != nil {
				textNull, text = true, ""
			} else {
				text = escaped
			}
		}
		// Split at all tags; ensures that no tags or attributes are processed.
		chunks := []string{""}
		splitOK := true
		if !textNull {
			var err error
			if chunks, err = urlTagSplitPCRE.splitDelim(text); err != nil {
				splitOK = false
			}
		}
		// Do not attempt to convert links into URLs if preg_split() fails.
		if splitOK {
			chunkType := "text"
			openTag := ""
			for i := range chunks {
				if chunkType == "text" {
					// Only process this text if there are no unclosed $ignore_tags.
					if openTag == "" {
						replaced, err := pattern.replaceAllFunc(chunks[i], callbacks[t])
						if err != nil {
							replaced = "" // NULL
						}
						chunks[i] = replaced
					}
					chunkType = "tag"
				} else {
					if openTag == "" {
						if m := urlIgnoreTagOpen.FindStringSubmatch(chunks[i]); m != nil {
							openTag = m[1]
						}
					} else if regexp.MustCompile(`(?i)</` + regexp.QuoteMeta(openTag) + `>`).MatchString(chunks[i]) {
						openTag = ""
					}
					chunkType = "text"
				}
			}
			text = strings.Join(chunks, "")
			textNull = false
		}
		// Revert to the original comment contents.
		if text != "" && text != "0" {
			unescaped, err := urlCommentsBackPCRE.replaceAllFunc(text, func(m []string) string { return f.unescapeComments(m[1]) })
			if err != nil {
				textNull, text = true, ""
			} else {
				text = unescaped
			}
		}
	}
	// If there is no text at this point, revert to the previous text.
	if text == "" {
		text = savedText
	}
	return NewFilterProcessResult(text), nil
}

func (f *FilterURL) link(prefix, u string) string {
	u = utility.DecodeEntities(u)
	caption := utility.Escape(f.trimURL(u))
	return `<a href="` + prefix + utility.Escape(u) + `">` + caption + `</a>`
}

// parseFullLinks is parseFullLinks().
func (f *FilterURL) parseFullLinks(m []string) string { return f.link("", m[1]) }

// parseEmailLinks is parseEmailLinks().
func (f *FilterURL) parseEmailLinks(m []string) string { return f.link("mailto:", m[0]) }

// parsePartialLinks is parsePartialLinks().
func (f *FilterURL) parsePartialLinks(m []string) string { return f.link("http://", m[1]) }

// escapeComments is escapeComments().
func (f *FilterURL) escapeComments(content string) string {
	sum := sha256.Sum256([]byte(content))
	hash := hex.EncodeToString(sum[:])
	f.htmlComments[hash] = content
	return "<!-- " + hash + " -->"
}

// unescapeComments is unescapeComments().
func (f *FilterURL) unescapeComments(hash string) string {
	return "<!--" + f.htmlComments[strings.Trim(hash, " \t\n\r\x00\x0B")] + "-->"
}

// trimURL is trimUrl().
func (f *FilterURL) trimURL(u string) string {
	return utility.Truncate(u, int(phparray.ToInt(f.Setting("filter_url_length"))), false, true, 1)
}

// Tips is tips().
func (f *FilterURL) Tips() any {
	return f.T("Web page addresses and email addresses turn into links automatically.", nil)
}

// FilterHTMLCorrector is FilterHtmlCorrector (filter_htmlcorrector): Html::normalize().
type FilterHTMLCorrector struct{ FilterBase }

// Process is process().
func (f *FilterHTMLCorrector) Process(_ context.Context, text, _ string) (*FilterProcessResult, error) {
	return NewFilterProcessResult(utility.Normalize(text)), nil
}

// FilterHTMLEscape is FilterHtmlEscape (filter_html_escape): all HTML is escaped.
type FilterHTMLEscape struct{ FilterBase }

// Process is process().
func (f *FilterHTMLEscape) Process(_ context.Context, text, _ string) (*FilterProcessResult, error) {
	return NewFilterProcessResult(strings.Trim(utility.Escape(text), " \t\n\r\x00\x0B")), nil
}

// HTMLRestrictions is getHTMLRestrictions(): nothing is allowed.
func (f *FilterHTMLEscape) HTMLRestrictions() *phparray.Array {
	return phparray.Of("allowed", phparray.New())
}

// Tips is tips().
func (f *FilterHTMLEscape) Tips() any { return f.T("No HTML tags allowed.", nil) }

// FilterNull is FilterNull (filter_null): the fallback for missing filters, which removes
// all text.
type FilterNull struct{ FilterBase }

// Process is process().
func (f *FilterNull) Process(context.Context, string, string) (*FilterProcessResult, error) {
	return NewFilterProcessResult(""), nil
}

// HTMLRestrictions is getHTMLRestrictions(): nothing is allowed.
func (f *FilterNull) HTMLRestrictions() *phparray.Array {
	return phparray.Of("allowed", phparray.New())
}

// Tips is tips().
func (f *FilterNull) Tips() any { return f.T("Missing filter. All text is removed", nil) }

// FilterAlign is FilterAlign (filter_align): data-align becomes an align-* class.
type FilterAlign struct{ FilterBase }

// Process is process().
func (f *FilterAlign) Process(_ context.Context, text, _ string) (*FilterProcessResult, error) {
	result := NewFilterProcessResult(text)
	if !strings.Contains(strings.ToLower(text), "data-align") {
		return result, nil
	}
	doc := utility.Load(text)
	walkElements(doc, func(n *html.Node) {
		if !hasAttribute(n, "data-align") {
			return
		}
		align := getAttribute(n, "data-align")
		removeAttribute(n, "data-align")
		if align == "left" || align == "center" || align == "right" {
			classes := getAttribute(n, "class")
			var list []string
			if classes != "" {
				list = strings.Split(classes, " ")
			}
			list = append(list, "align-"+align)
			setAttribute(n, "class", strings.Join(list, " "))
		}
	})
	return result.SetProcessedText(utility.Serialize(doc)), nil
}

// Tips is tips().
func (f *FilterAlign) Tips() any {
	return f.T(`You can align images (<code>data-align="center"</code>), but also videos, blockquotes, and so on.`, nil)
}

// FilterImageLazyLoad is FilterImageLazyLoad (filter_image_lazy_load).
type FilterImageLazyLoad struct{ FilterBase }

// NewFilterImageLazyLoad is `new FilterImageLazyLoad($configuration, $plugin_id, $plugin_definition)`.
func NewFilterImageLazyLoad(_ *Container, configuration *phparray.Array, pluginID string, definition *phparray.Array) (FilterInterface, error) {
	f := &FilterImageLazyLoad{}
	f.InitFilter(f, configuration, pluginID, definition)
	return f, nil
}

// Process is process(): images with dimensions and no loading="eager" get loading="lazy".
func (f *FilterImageLazyLoad) Process(_ context.Context, text, _ string) (*FilterProcessResult, error) {
	result := NewFilterProcessResult(text)
	lower := strings.ToLower(text)
	if !strings.Contains(lower, "<img ") && !strings.Contains(lower, `data-entity-type="file"`) {
		return result, nil
	}
	doc := utility.Load(text)
	walkElements(doc, func(n *html.Node) {
		if n.Data == "img" && !(hasAttribute(n, "loading") && getAttribute(n, "loading") == "eager") && hasAttribute(n, "width") && hasAttribute(n, "height") {
			setAttribute(n, "loading", "lazy")
		}
	})
	return result.SetProcessedText(utility.Serialize(doc)), nil
}

// FilterHTMLImageSecure is FilterHtmlImageSecure (filter_html_image_secure): images not
// hosted on the site are replaced by hook_filter_secure_image_alter().
type FilterHTMLImageSecure struct {
	FilterBase
	c *Container
}

// Process is process().
func (f *FilterHTMLImageSecure) Process(ctx context.Context, text, _ string) (*FilterProcessResult, error) {
	basePath := f.c.BasePath
	if basePath == "" {
		basePath = "/"
	}
	localDir := f.c.Root + "/"
	doc := utility.Load(text)
	var images []*html.Node
	walkElements(doc, func(n *html.Node) {
		if n.Data == "img" {
			images = append(images, n)
		}
	})
	for _, image := range images {
		src := getAttribute(image, "src")
		if f.c.TransformRelative != nil {
			src = f.c.TransformRelative(src)
		}
		setAttribute(image, "src", src)
		src = getAttribute(image, "src")
		if mbSubstr(src, len([]rune(basePath))) == basePath {
			local := localDir + string([]rune(src)[len([]rune(basePath)):])
			if decoded, err := url.PathUnescape(strings.ReplaceAll(local, "+", "%2B")); err == nil {
				local = decoded
			}
			if imageSizeOK(local) {
				continue
			}
		}
		if f.c.ModuleHandler != nil {
			if err := f.c.ModuleHandler.Alter(ctx, "filter_secure_image", image, nil, nil); err != nil {
				return nil, err
			}
		}
	}
	return NewFilterProcessResult(utility.Serialize(doc)), nil
}

func mbSubstr(s string, n int) string {
	r := []rune(s)
	if n > len(r) {
		n = len(r)
	}
	return string(r[:n])
}

// imageSizeOK is @getimagesize($path) for the formats Go decodes.
func imageSizeOK(path string) bool {
	fh, err := os.Open(path)
	if err != nil {
		return false
	}
	defer fh.Close()
	_, _, err = image.DecodeConfig(fh)
	return err == nil
}

// Tips is tips().
func (f *FilterHTMLImageSecure) Tips() any {
	return f.T("Only images hosted on this site may be used in &lt;img&gt; tags.", nil)
}

// FilterSecureImageAlter is FilterHooks::filterSecureImageAlter(): an invalid image becomes
// an error indicator.
func FilterSecureImageAlter(basePath string, t func(s string) string) func(image *html.Node) {
	return func(image *html.Node) {
		setAttribute(image, "src", basePath+"core/misc/icons/e32700/error.svg")
		setAttribute(image, "alt", t("Image removed."))
		setAttribute(image, "title", t("This image has been removed. For security reasons, only images from the local domain are allowed."))
		setAttribute(image, "height", "16")
		setAttribute(image, "width", "16")
		class := ""
		if c := getAttribute(image, "class"); c != "" {
			class = strings.TrimSpace(c) + " "
		}
		setAttribute(image, "class", class+"filter-image-invalid")
	}
}
