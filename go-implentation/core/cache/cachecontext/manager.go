package cachecontext

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// ErrInvalidContext is the \LogicException validateTokens() throws for an unknown context.
var ErrInvalidContext = errors.New("invalid cache context")

// Lookup returns the context service for a context ID: a Context or a Calculated. PHP reads
// the "cache_context.<id>" service from the container.
type Lookup func(id string) (any, error)

// Manager is Drupal\Core\Cache\Context\CacheContextsManager. It is safe for concurrent use.
type Manager struct {
	lookup   Lookup
	contexts []string
	valid    map[string]bool
}

var _ cache.ContextsManager = (*Manager)(nil)

// NewManager is `new CacheContextsManager($container, $contexts)`; contexts are the IDs of
// the registered context services.
func NewManager(lookup Lookup, contexts []string) *Manager {
	valid := make(map[string]bool, len(contexts))
	for _, c := range contexts {
		valid[c] = true
	}
	return &Manager{lookup: lookup, contexts: contexts, valid: valid}
}

// All is getAll().
func (m *Manager) All() []string { return m.contexts }

// Labels is getLabels(): context ID to label, calculated contexts only when asked for.
func (m *Manager) Labels(includeCalculated bool) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range m.contexts {
		svc, err := m.lookup(id)
		if err != nil {
			return nil, err
		}
		switch s := svc.(type) {
		case Calculated:
			if includeCalculated {
				out[id] = s.Label()
			}
		case Context:
			out[id] = s.Label()
		default:
			return nil, fmt.Errorf("cache_context.%s is not a cache context", id)
		}
	}
	return out, nil
}

// Token is one parsed context token: the context ID and its parameter (nil without one).
type Token struct {
	ID        string
	Parameter *string
}

// ParseTokens is parseTokens(): "id" or "id:parameter".
func ParseTokens(tokens []string) []Token {
	out := make([]Token, 0, len(tokens))
	for _, t := range tokens {
		id, param, ok := strings.Cut(t, ":")
		if ok {
			p := param
			out = append(out, Token{ID: id, Parameter: &p})
		} else {
			out = append(out, Token{ID: id})
		}
	}
	return out
}

// contextValue calls getContext($parameter) on a context service.
func (m *Manager) contextValue(ctx context.Context, tok Token) (string, error) {
	svc, err := m.lookup(tok.ID)
	if err != nil {
		return "", err
	}
	switch s := svc.(type) {
	case Calculated:
		return s.Context(ctx, tok.Parameter)
	case Context:
		return s.Context(ctx)
	}
	return "", fmt.Errorf("cache_context.%s is not a cache context", tok.ID)
}

// metadata calls getCacheableMetadata($parameter) on a context service.
func (m *Manager) metadata(ctx context.Context, tok Token) (*cache.CacheableMetadata, error) {
	svc, err := m.lookup(tok.ID)
	if err != nil {
		return nil, err
	}
	switch s := svc.(type) {
	case Calculated:
		return s.CacheableMetadata(ctx, tok.Parameter)
	case Context:
		return s.CacheableMetadata(ctx)
	}
	return nil, fmt.Errorf("cache_context.%s is not a cache context", tok.ID)
}

// ConvertTokensToKeys is convertTokensToKeys(): the sorted "[token]=value" keys of the
// optimized tokens, with the cacheability of the tokens optimized away. Invalid tokens are an
// error wrapping utility.ErrAssertion (PHP's assert()).
func (m *Manager) ConvertTokensToKeys(ctx context.Context, tokens []string) (*cache.ContextCacheKeys, error) {
	if err := m.ValidateTokens(tokens); err != nil {
		return nil, fmt.Errorf("%w: %w", utility.ErrAssertion, err)
	}
	meta := cache.NewCacheableMetadata()
	optimized, err := m.OptimizeTokens(ctx, tokens)
	if err != nil {
		return nil, err
	}
	var removed []string
	for _, t := range tokens {
		if !slices.Contains(optimized, t) {
			removed = append(removed, t)
		}
	}
	for _, tok := range ParseTokens(removed) {
		md, err := m.metadata(ctx, tok)
		if err != nil {
			return nil, err
		}
		meta = meta.Merge(md)
	}
	sorted := slices.Clone(optimized)
	slices.Sort(sorted)
	keys := make([]string, 0, len(sorted))
	for i, tok := range ParseTokens(sorted) {
		v, err := m.contextValue(ctx, tok)
		if err != nil {
			return nil, err
		}
		keys = append(keys, "["+sorted[i]+"]="+v)
	}
	return cache.NewContextCacheKeys(keys).MergeMetadata(meta), nil
}

// OptimizeTokens is optimizeTokens(): drops tokens whose ancestor is also present ("user"
// covers "user.roles"), unless the token's cacheability has max-age 0.
func (m *Manager) OptimizeTokens(ctx context.Context, tokens []string) ([]string, error) {
	if len(tokens) <= 1 {
		return tokens, nil
	}
	lookup := map[string]bool{}
	for _, t := range tokens {
		lookup[t] = true
	}
	out := []string{}
	for _, t := range tokens {
		hasPeriod, hasColon := strings.Contains(t, "."), strings.Contains(t, ":")
		if !hasPeriod && !hasColon {
			out = append(out, t)
			continue
		}
		ancestor := t
		if hasColon {
			ancestor = strings.ReplaceAll(t, ":", ".")
		}
		found := false
		for {
			i := strings.LastIndex(ancestor, ".")
			if i < 0 {
				ancestor = ""
			} else {
				ancestor = ancestor[:i]
			}
			if lookup[ancestor] {
				found = true
				break
			}
			if !strings.Contains(ancestor, ".") {
				break
			}
		}
		if !found {
			out = append(out, t)
			continue
		}
		tok := Token{ID: t}
		if hasColon {
			tok = ParseTokens([]string{t})[0]
		}
		md, err := m.metadata(ctx, tok)
		if err != nil {
			return nil, err
		}
		if md.CacheMaxAge() == 0 {
			out = append(out, t)
		}
	}
	return out, nil
}

// ValidateTokens is validateTokens(): every token is a registered context ID, or one followed
// by ":parameter". The error wraps ErrInvalidContext with PHP's message.
func (m *Manager) ValidateTokens(tokens []string) error {
	for _, t := range tokens {
		id, _, _ := strings.Cut(t, ":")
		if !m.valid[t] && !m.valid[id] {
			return fmt.Errorf("%w: \"%s\" is not a valid cache context ID.", ErrInvalidContext, id)
		}
	}
	return nil
}

// AssertValidTokens is assertValidTokens().
func (m *Manager) AssertValidTokens(tokens []string) bool { return m.ValidateTokens(tokens) == nil }
