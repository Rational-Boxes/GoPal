package render

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

type htmlIDsKey struct{}

// WithHTMLIDs returns ctx carrying ids, the request's Html::getUniqueId() state (PHP keeps it in
// a static per request).
func WithHTMLIDs(ctx context.Context, ids *utility.HTMLIDs) context.Context {
	return context.WithValue(ctx, htmlIDsKey{}, ids)
}

// HTMLIDs returns the request's unique-ID state from ctx, or a new one when ctx has none.
func HTMLIDs(ctx context.Context) *utility.HTMLIDs {
	if ids, ok := ctx.Value(htmlIDsKey{}).(*utility.HTMLIDs); ok {
		return ids
	}
	return &utility.HTMLIDs{}
}
