// Package breadcrumb is Drupal\Core\Breadcrumb.
package breadcrumb

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
)

// Link is the part of Drupal\Core\Link a breadcrumb uses: its text and its URL as a string.
type Link interface {
	Text() any
	URLString(ctx context.Context) (string, error)
}

// Callables are BreadcrumbPreprocess's initial preprocess callbacks by their PHP names.
func Callables() map[string]theme.PreprocessFunc {
	return map[string]theme.PreprocessFunc{
		`Drupal\Core\Breadcrumb\BreadcrumbPreprocess:preprocessBreadcrumb`: PreprocessBreadcrumb,
	}
}

// PreprocessBreadcrumb is BreadcrumbPreprocess::preprocessBreadcrumb().
func PreprocessBreadcrumb(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	breadcrumb := phparray.New()
	links, _ := variables.Value("links").(*phparray.Array)
	if links != nil {
		for key, v := range links.All() {
			link, ok := v.(Link)
			if !ok {
				continue
			}
			url, err := link.URLString(ctx)
			if err != nil {
				return err
			}
			breadcrumb.Set(key, phparray.Of("text", link.Text(), "url", url))
		}
	}
	variables.Set("breadcrumb", breadcrumb)
	return nil
}
