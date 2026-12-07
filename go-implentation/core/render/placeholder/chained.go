package placeholder

import (
	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// Strategy is PlaceholderStrategyInterface: it replaces the placeholders it can and returns
// them, keyed as given; the others it leaves out.
type Strategy interface {
	ProcessPlaceholders(ctx context.Context, placeholders *phparray.Array) (*phparray.Array, error)
}

// ClassNamer is a strategy that reports its PHP class name ($strategy::class), which a
// placeholder's #placeholder_strategy_denylist refers to. A strategy without it is denied
// by no placeholder.
type ClassNamer interface {
	ClassName() string
}

// Chained is ChainedPlaceholderStrategy: each strategy in turn gets the placeholders that are
// not replaced yet.
type Chained struct {
	strategies []Strategy
}

// AddPlaceholderStrategy is addPlaceholderStrategy().
func (c *Chained) AddPlaceholderStrategy(s Strategy) { c.strategies = append(c.strategies, s) }

// ProcessPlaceholders is processPlaceholders(). PHP's assert() failures are errors wrapping
// render.ErrAssertion.
func (c *Chained) ProcessPlaceholders(ctx context.Context, placeholders *phparray.Array) (*phparray.Array, error) {
	if placeholders == nil || placeholders.Len() == 0 {
		return phparray.New(), nil
	}
	if len(c.strategies) == 0 {
		return nil, fmt.Errorf("%w: At least one placeholder strategy must be present; by default the fallback strategy \\Drupal\\Core\\Render\\Placeholder\\SingleFlushStrategy is always present.", render.ErrAssertion)
	}
	placeholders = placeholders.Copy()
	newPlaceholders := phparray.New()
	for _, strategy := range c.strategies {
		class := ""
		if n, ok := strategy.(ClassNamer); ok {
			class = n.ClassName()
		}
		candidates := phparray.New()
		for key, p := range placeholders.All() {
			if !denied(p, class) {
				candidates.Set(key, p)
			}
		}
		processed, err := strategy.ProcessPlaceholders(ctx, candidates)
		if err != nil {
			return nil, err
		}
		if processed == nil {
			processed = phparray.New()
		}
		// array_intersect_key($processed, $placeholders) === $processed.
		for key := range processed.All() {
			if !placeholders.Has(key) {
				return nil, fmt.Errorf("%w: Processed placeholders must be a subset of all placeholders.", render.ErrAssertion)
			}
		}
		for key, v := range processed.All() {
			placeholders.Delete(key)
			if !newPlaceholders.Has(key) {
				newPlaceholders.Set(key, v)
			}
		}
		if placeholders.Len() == 0 {
			break
		}
	}
	if placeholders.Len() != 0 {
		return nil, fmt.Errorf("%w: It was not possible to replace all placeholders in ChainedPlaceholderStrategy::processPlaceholders()", render.ErrAssertion)
	}
	return newPlaceholders, nil
}

// denied is !empty($placeholder['#placeholder_strategy_denylist'][$strategy::class]).
func denied(placeholder any, class string) bool {
	p, ok := placeholder.(*phparray.Array)
	if !ok || class == "" {
		return false
	}
	list, ok := p.Value("#placeholder_strategy_denylist").(*phparray.Array)
	return ok && phparray.ToBool(list.Value(class))
}
