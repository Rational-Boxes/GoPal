package cache

import "context"

// TagsChecksum is the reset() part of CacheTagsChecksumInterface.
type TagsChecksum interface {
	Reset()
}

// TagsPurger is CacheTagsPurgeInterface.
type TagsPurger interface {
	Purge(ctx context.Context) error
}

// TagsInvalidatorService is Drupal\Core\Cache\CacheTagsInvalidator, the cache_tags.invalidator
// service: it passes tag invalidations to every registered invalidator and every bin that
// invalidates tags itself.
type TagsInvalidatorService struct {
	invalidators []TagsInvalidator
	bins         []TagsInvalidator
}

var _ TagsInvalidator = (*TagsInvalidatorService)(nil)

// InvalidateTags is invalidateTags().
func (s *TagsInvalidatorService) InvalidateTags(ctx context.Context, tags []string) error {
	for _, i := range s.invalidators {
		if err := i.InvalidateTags(ctx, tags); err != nil {
			return err
		}
	}
	for _, b := range s.bins {
		if err := b.InvalidateTags(ctx, tags); err != nil {
			return err
		}
	}
	return nil
}

// ResetChecksums is resetChecksums().
func (s *TagsInvalidatorService) ResetChecksums() {
	for _, i := range s.invalidators {
		if c, ok := i.(TagsChecksum); ok {
			c.Reset()
		}
	}
}

// Purge is purge().
func (s *TagsInvalidatorService) Purge(ctx context.Context) error {
	for _, i := range s.invalidators {
		if p, ok := i.(TagsPurger); ok {
			if err := p.Purge(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

// AddInvalidator is addInvalidator().
func (s *TagsInvalidatorService) AddInvalidator(i TagsInvalidator) {
	s.invalidators = append(s.invalidators, i)
}

// AddBin is addBin(): bins that do not invalidate tags themselves are ignored.
func (s *TagsInvalidatorService) AddBin(bin Backend) {
	if i, ok := bin.(TagsInvalidator); ok {
		s.bins = append(s.bins, i)
	}
}
