package asset

import (
	"errors"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// ErrOptimize is the \Exception the optimizers throw for an asset they cannot optimize.
var ErrOptimize = errors.New("Exception")

// AssetOptimizer is Drupal\Core\Asset\AssetOptimizerInterface::optimize().
type AssetOptimizer interface {
	Optimize(asset *phparray.Array) (string, error)
}

// CSSOptimizer is Drupal\Core\Asset\CssOptimizer.
//
// Paths in assets are relative to the Drupal root, which PHP reads from its working
// directory; here they are read from Root. The statics of loadFile() ($_optimize,
// $base_path) are fields, so a CSSOptimizer must not be used by two goroutines at once.
type CSSOptimizer struct {
	// Root is the Drupal root.
	Root fs.FS
	// FileURL is FileUrlGeneratorInterface::generateString().
	FileURL FileURLFunc

	// RewriteFileURIBasePath is $rewriteFileURIBasePath.
	RewriteFileURIBasePath string

	optimize bool
	basePath string
}

// NewCSSOptimizer is new CssOptimizer($file_url_generator), reading files from root.
func NewCSSOptimizer(root fs.FS, fileURL FileURLFunc) *CSSOptimizer {
	return &CSSOptimizer{Root: root, FileURL: fileURL}
}

// Optimize is optimize().
func (o *CSSOptimizer) Optimize(cssAsset *phparray.Array) (string, error) {
	if !phparray.LooseEqual(cssAsset.Value("type"), "file") {
		return "", &assetError{ErrOptimize, "Only file CSS assets can be optimized."}
	}
	if !phparray.ToBool(cssAsset.Value("preprocess")) {
		return "", &assetError{ErrOptimize, "Only file CSS assets with preprocessing enabled can be optimized."}
	}
	return o.processFile(cssAsset), nil
}

var cssCharsetDeclaration = regexp.MustCompile(`(?i)\A@charset[\t\n\v\f\r ]+['"](\S*?)\b['"];`)

// Clean is clean(): drops a leading @charset declaration.
func (o *CSSOptimizer) Clean(contents string) string {
	return cssCharsetDeclaration.ReplaceAllString(contents, "")
}

// cssURLToAnchor is processFile()'s
// /url\(\s*['"]?(?![a-z]+:|\/+|#|%23)([^'")]+)['"]?\s*\)/i.
var cssURLToAnchor = pSeq(
	pLit("url(", true),
	pRep(pcreSpace, 0),
	pOpt(pClass(isQuote)),
	pNot(pAlt(
		pSeq(pRep(asciiLetter, 1), pLit(":", false)),
		pRep(func(c byte) bool { return c == '/' }, 1),
		pLit("#", false),
		pLit("%23", false),
	)),
	pCap(1, pRep(notIn(`'")`), 1)),
	pOpt(pClass(isQuote)),
	pRep(pcreSpace, 0),
	pLit(")", false),
)

func (o *CSSOptimizer) processFile(cssAsset *phparray.Array) string {
	data := phparray.ScalarString(cssAsset.Value("data"))
	contents := o.LoadFile(data, ptrTo(true), true)
	media := cssAsset.Value("media")
	if media != "print" && media != "all" {
		contents = "@media " + phparray.ScalarString(media) + "{" + contents + "}" + "\n"
	}
	contents = o.Clean(contents)

	// Get the parent directory of this file, relative to the Drupal root.
	cssBasePath := ""
	if n := strings.LastIndexByte(data, '/'); n >= 0 {
		cssBasePath = data[:n]
	}
	o.RewriteFileURIBasePath = cssBasePath + "/"

	return pReplaceCallback(cssURLToAnchor, 1, contents, o.RewriteFileURI)
}

var cssCharsetFallback = regexp.MustCompile(`\A@charset "([^"]+)";`)

// LoadFile is loadFile(): the stylesheet with its @import commands resolved. A nil
// optimize keeps the previous setting, as PHP's NULL does.
func (o *CSSOptimizer) LoadFile(file string, optimize *bool, resetBasePath bool) string {
	if resetBasePath {
		o.basePath = ""
	}
	if optimize != nil {
		o.optimize = *optimize
	}

	if o.basePath != "" && streamWrapperScheme(file) == "" {
		file = o.basePath + "/" + file
	}
	parentBasePath := o.basePath
	o.basePath = path.Dir(file)

	content := ""
	if contents := o.readFile(file); contents != "" && contents != "0" {
		if encoding := utility.EncodingFromBOM(contents); encoding != "" {
			converted, _ := utility.ConvertToUTF8(contents, encoding)
			contents = mbSubstrFrom1(converted)
		} else if m := cssCharsetFallback.FindStringSubmatch(contents); m != nil {
			if m[1] != "utf-8" && m[1] != "UTF-8" {
				contents = contents[len(m[0]):]
				contents, _ = utility.ConvertToUTF8(contents, m[1])
			}
		}
		content = o.processCss(contents, o.optimize)
	}

	o.basePath = parentBasePath
	return content
}

// readFile is @file_get_contents($file) relative to the Drupal root: "" when the file
// cannot be read.
func (o *CSSOptimizer) readFile(file string) string {
	if o.Root == nil || streamWrapperScheme(file) != "" {
		return ""
	}
	name := path.Clean(file)
	if !fs.ValidPath(name) {
		return ""
	}
	data, err := fs.ReadFile(o.Root, name)
	if err != nil {
		return ""
	}
	return string(data)
}

// cssNestedURL is loadNestedFile()'s
// /url\(\s*([\'"]?)(?![a-z]+:|\/+)([^\'")]+)([\'"]?)\s*\)/i.
var cssNestedURL = pSeq(
	pLit("url(", true),
	pRep(pcreSpace, 0),
	pCap(1, pOpt(pClass(isQuote))),
	pNot(pAlt(
		pSeq(pRep(asciiLetter, 1), pLit(":", false)),
		pRep(func(c byte) bool { return c == '/' }, 1),
	)),
	pCap(2, pRep(notIn(`'")`), 1)),
	pCap(3, pOpt(pClass(isQuote))),
	pRep(pcreSpace, 0),
	pLit(")", false),
)

func (o *CSSOptimizer) loadNestedFile(matches []string) string {
	filename := matches[1]
	file := o.LoadFile(filename, nil, false)

	directory := path.Dir(filename)
	if directory == "." {
		directory = ""
	} else {
		directory += "/"
	}

	return pReplaceCallback(cssNestedURL, 3, file, func(m []string) string {
		return "url(" + m[1] + directory + m[2] + m[3] + ")"
	})
}

const (
	cssDoubleQuot = `"[^"\\]*(?:\\.[^"\\]*)*"`
	cssSingleQuot = `'[^'\\]*(?:\\.[^'\\]*)*'`
	cssComment    = `/\*[^*]*\*+(?:[^/*][^*]*\*+)*/`
	pcreSpaceCls  = `[\t\n\v\f\r ]`
)

var (
	cssComments   = regexp.MustCompile(`(?s)(` + cssDoubleQuot + `|` + cssSingleQuot + `)|` + cssComment)
	cssWhitespace = regexp.MustCompile(`(?s)(` + cssDoubleQuot + `|` + cssSingleQuot + `)` +
		`|` + pcreSpaceCls + `*([@{};,])` + pcreSpaceCls + `*` +
		`|` + pcreSpaceCls + `+([\)])` +
		`|([\(:])` + pcreSpaceCls + `+`)
)

// cssImport is processCss()'s
// /@import\s*(?:url\(\s*)?[\'"]?(?![a-z]+:)(?!\/\/)([^\'"\()]+)[\'"]?\s*\)?\s*;/.
var cssImport = pSeq(
	pLit("@import", false),
	pRep(pcreSpace, 0),
	pOpt(pSeq(pLit("url(", false), pRep(pcreSpace, 0))),
	pOpt(pClass(isQuote)),
	pNot(pSeq(pRep(func(c byte) bool { return c >= 'a' && c <= 'z' }, 1), pLit(":", false))),
	pNot(pLit("//", false)),
	pCap(1, pRep(notIn(`'"()`), 1)),
	pOpt(pClass(isQuote)),
	pRep(pcreSpace, 0),
	pOpt(pLit(")", false)),
	pRep(pcreSpace, 0),
	pLit(";", false),
)

// processCss is processCss().
func (o *CSSOptimizer) processCss(contents string, optimize bool) string {
	contents = o.Clean(contents)

	if optimize {
		contents = cssComments.ReplaceAllString(contents, "${1}")
		contents = cssWhitespace.ReplaceAllString(contents, "${1}${2}${3}${4}")
		contents = strings.Trim(contents, " \t\n\r\x00\x0B")
		contents += "\n"
	}

	return pReplaceCallback(cssImport, 1, contents, o.loadNestedFile)
}

// RewriteFileURI is rewriteFileURI(): prefixes a url() path with the stylesheet's base
// path and removes '../' segments where possible.
func (o *CSSOptimizer) RewriteFileURI(matches []string) string {
	p := o.RewriteFileURIBasePath + matches[1]
	last := ""
	for p != last {
		last = p
		p = replaceDotDotSegment(p)
	}
	return "url(" + o.FileURL(p) + ")"
}

// replaceDotDotSegment is one preg_replace('`(^|/)(?!\.\./)([^/]+)/\.\./`', '$1', $path).
func replaceDotDotSegment(p string) string {
	return pReplaceCallback(pSeq(
		pCap(1, pAlt(pAnchorStart, pLit("/", false))),
		pNot(pLit("../", false)),
		pCap(2, pRep(notIn("/"), 1)),
		pLit("/../", false),
	), 2, p, func(m []string) string { return m[1] })
}

// pAnchorStart is ^ without the m modifier.
func pAnchorStart(s string, i int, caps []int, k func(int) bool) bool {
	return i == 0 && k(i)
}

// streamWrapperScheme is StreamWrapperManager::getScheme(): the scheme of a
// scheme://target URI, "data" for a data: URI, "" otherwise.
func streamWrapperScheme(uri string) string {
	if m := streamWrapperSchemeRe.FindStringSubmatch(uri); m != nil {
		if m[1] != "" {
			return m[1]
		}
		return m[2]
	}
	return ""
}

var streamWrapperSchemeRe = regexp.MustCompile(`^([\w\-]+)://|^(data):`)

// mbSubstrFrom1 is mb_substr($s, 1): s without its first UTF-8 character.
func mbSubstrFrom1(s string) string {
	if s == "" {
		return ""
	}
	_, n := utf8.DecodeRuneInString(s)
	return s[n:]
}

func ptrTo[T any](v T) *T { return &v }
