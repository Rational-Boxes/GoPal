package routing

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// ParamsArray is a match's raw parameters as an array.
func (m *Match) ParamsArray() *phparray.Array {
	out := phparray.New()
	for _, v := range m.Route.variables {
		out.Set(v, m.Parameters[v])
	}
	return out
}

// TitleResolver is Drupal\Core\Controller\TitleResolver: a route's _title_callback, or its
// _title.
type TitleResolver struct {
	// Callbacks are the _title_callback implementations by their PHP names.
	Callbacks map[string]func(ctx context.Context, match *Match) (any, error)
}

// Title is getTitle(): nil when the route has none.
func (t *TitleResolver) Title(ctx context.Context, match *Match) (any, error) {
	if cb := match.Route.Default("_title_callback"); cb != "" {
		if fn, ok := t.Callbacks[cb]; ok {
			return fn(ctx, match)
		}
		return nil, nil
	}
	if title := match.Route.Default("_title"); title != "" {
		return crender.NewFormattableMarkup(title, nil), nil
	}
	return nil, nil
}
