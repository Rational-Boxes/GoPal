package text

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Path is the module's directory relative to the Drupal root.
const Path = "core/modules/text"

// Module is the text module as the host loads it (doc 03 §3).
type Module struct{ sdk.BaseModule }

// New is the module; the static registry and the plugin shim (plugin/main.go) both call it.
func New() sdk.Module { return &Module{sdk.BaseModule{ModName: "text", ModPath: Path}} }

// Register declares what text.services.yml declares in Drupal. The field types (TextItem,
// TextLongItem, TextWithSummaryItem) are registered by the package under the Drupal\text
// namespace; the host adds the namespace to the field type plugin manager.
func (m *Module) Register(r *sdk.Registrar) error {
	// Drupal\text\TextSummary.
	sdk.Provide(r, ServiceTextSummary, func(c *sdk.Container) (*TextSummary, error) {
		types, err := sdk.Get[entity.EntityTypeManagerInterface](c, "entity_type.manager")
		if err != nil {
			return nil, err
		}
		return &TextSummary{EntityTypes: types}, nil
	})
	return nil
}

// Summary is text_summary($text, $format, $size) (deprecated in Drupal 11.4): size nil reads
// text.settings:default_summary_length.
func Summary(ctx context.Context, s *TextSummary, cf *config.Factory, text string, format any, size *int) (string, error) {
	n := DefaultSummaryLength
	if size != nil {
		n = *size
	} else if cf != nil {
		c, err := cf.Get(ctx, "text.settings")
		if err != nil {
			return "", err
		}
		if v, ok := c.Get("default_summary_length").(int64); ok {
			n = int(v)
		}
	}
	return s.Generate(ctx, text, format, n)
}
