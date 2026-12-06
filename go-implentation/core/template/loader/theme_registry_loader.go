package loader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
)

// Registry is the part of the theme registry the loader reads: a hook's entry, or nil.
type Registry interface {
	Get(hook string) *phparray.Array
}

// ThemeRegistryLoader is Drupal\Core\Template\Loader\ThemeRegistryLoader: a template named by
// its file name alone (block.html.twig) is the template of the theme hook of that name.
type ThemeRegistryLoader struct {
	// Root is the Drupal root, which registry paths are relative to.
	Root string
	// Registry is the active theme's registry; it is set once built, since building it needs
	// the Twig environment.
	Registry Registry
}

var _ twig.Loader = (*ThemeRegistryLoader)(nil)

// findTemplate is findTemplate(): the template's path from the Drupal root.
func (l *ThemeRegistryLoader) findTemplate(name string) (string, error) {
	hook := strings.Replace(strings.ReplaceAll(name, "-", "_"), ".html.twig", "", 1)
	if l.Registry != nil {
		if info := l.Registry.Get(hook); info != nil {
			var path string
			if p, ok := info.Get("path"); ok && p != nil {
				path = fmt.Sprint(p) + "/" + name
			} else if t, ok := info.Get("template"); ok && t != nil {
				path = fmt.Sprint(t) + ".html.twig"
			}
			if path != "" {
				if st, err := os.Stat(filepath.Join(l.Root, path)); err == nil && st.Mode().IsRegular() {
					return path, nil
				}
			}
		}
	}
	return "", twig.NewLoaderError(fmt.Sprintf(`Unable to find template "%s" in the Drupal theme registry.`, name))
}

// Exists is exists().
func (l *ThemeRegistryLoader) Exists(name string) bool {
	_, err := l.findTemplate(name)
	return err == nil
}

// SourceContext is getSourceContext().
func (l *ThemeRegistryLoader) SourceContext(name string) (*twig.Source, error) {
	path, err := l.findTemplate(name)
	if err != nil {
		return nil, err
	}
	code, err := os.ReadFile(filepath.Join(l.Root, path))
	if err != nil {
		return nil, twig.NewLoaderError(fmt.Sprintf(`Unable to find template "%s".`, name))
	}
	return &twig.Source{Code: string(code), Name: name, Path: path}, nil
}

// CacheKey is getCacheKey(): the template's path.
func (l *ThemeRegistryLoader) CacheKey(name string) (string, error) {
	return l.findTemplate(name)
}
