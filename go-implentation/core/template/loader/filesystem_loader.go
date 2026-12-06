package loader

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
)

// DefaultAllowedFileExtensions are FilesystemLoader::$allowedFileExtensions.
var DefaultAllowedFileExtensions = []string{"css", "html", "js", "svg", "twig"}

// Namespace is one extension's Twig namespace: @Name finds templates in Path/templates, then
// in Path.
type Namespace struct {
	Name string
	Path string
}

// FilesystemLoader is Drupal\Core\Template\Loader\FilesystemLoader: Twig's filesystem loader
// rooted at the Drupal root, with a namespace per module and theme, a check of the template's
// file extension and @namespace/../ names rewritten.
type FilesystemLoader struct {
	*twig.FilesystemLoader
	AllowedFileExtensions []string
}

var _ twig.Loader = (*FilesystemLoader)(nil)

// NewFilesystemLoader is new FilesystemLoader(root, ...): the main namespace is root, and each
// namespace gets its templates directory and its directory (where they exist).
func NewFilesystemLoader(root string, namespaces []Namespace) (*FilesystemLoader, error) {
	l := &FilesystemLoader{FilesystemLoader: twig.NewFilesystemLoader(root), AllowedFileExtensions: DefaultAllowedFileExtensions}
	if err := l.AddPath(root, "__main__"); err != nil {
		return nil, err
	}
	for _, ns := range namespaces {
		// Twig refuses a missing directory; Drupal's addPath() does not check, and a module
		// without templates is common.
		_ = l.AddPath(ns.Path+"/templates", ns.Name)
		_ = l.AddPath(ns.Path, ns.Name)
	}
	return l, nil
}

var namespaceParent = regexp.MustCompile(`^(@[^/]+/)\.\./(.*)`)

// check is findTemplate()'s extension check and name rewrite.
func (l *FilesystemLoader) check(name string) (string, error) {
	ext := strings.TrimPrefix(path.Ext(name), ".")
	if !slices.Contains(l.AllowedFileExtensions, ext) {
		extensions := slices.Clone(l.AllowedFileExtensions)
		if i := slices.Index(extensions, ""); i >= 0 {
			extensions = append(slices.Delete(extensions, i, i+1), "or no file extension")
		}
		if ext == "" {
			ext = "no file extension"
		}
		return "", twig.NewLoaderError(fmt.Sprintf("Template %s has an invalid file extension (%s). Only templates ending in one of %s are allowed. Set the twig.config.allowed_file_extensions container parameter to customize the allowed file extensions", name, ext, strings.Join(extensions, ", ")))
	}
	if m := namespaceParent.FindStringSubmatch(name); m != nil {
		name = m[1] + m[2]
	}
	return name, nil
}

// Exists is exists().
func (l *FilesystemLoader) Exists(name string) bool {
	name, err := l.check(name)
	return err == nil && l.FilesystemLoader.Exists(name)
}

// SourceContext is getSourceContext(). The source keeps the name it was asked for.
func (l *FilesystemLoader) SourceContext(name string) (*twig.Source, error) {
	found, err := l.check(name)
	if err != nil {
		return nil, err
	}
	src, err := l.FilesystemLoader.SourceContext(found)
	if err != nil {
		return nil, err
	}
	src.Name = name
	return src, nil
}

// CacheKey is getCacheKey().
func (l *FilesystemLoader) CacheKey(name string) (string, error) {
	found, err := l.check(name)
	if err != nil {
		return "", err
	}
	return l.FilesystemLoader.CacheKey(found)
}
