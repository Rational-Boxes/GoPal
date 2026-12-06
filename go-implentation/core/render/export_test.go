package render

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// SetPlaceholderCreatedHook makes rc call fn with each placeholder element its
// createPlaceholderAndRemember() creates, as RendererPlaceholdersTest's
// TestPlaceholderingRenderCache records them in $placeholderElements.
func SetPlaceholderCreatedHook(rc *PlaceholderingRenderCache, fn func(placeholder *phparray.Array)) {
	rc.created = fn
}
